// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/seanb4t/engram/internal/scope"
	"github.com/seanb4t/engram/internal/telemetry"
)

// moveScopeFacetStart is the first limit of the scope listing. The listing
// doubles it while the answer is full. A var, so a test can make the
// doubling run with few scopes.
var moveScopeFacetStart uint64 = 1024

// The stages at which MoveScope calls moveScopeHook.
const (
	// moveScopeStageScrolled is after the read of the records with a list
	// of one scope, before their writes.
	moveScopeStageScrolled = "scrolled"
	// moveScopeStageWritten is after every write, before the second counts.
	moveScopeStageWritten = "written"
)

// moveScopeHook is a test-only seam, nil in production. A test sets it to
// place a write of another caller at one stage of a move.
var moveScopeHook func(stage string)

// formerScopesRecordCeiling is the per-record byte allowance of
// formerScopesView: a short list of scopes with its framing. The batch-of-1
// fallback of scrollAllPoints covers a record that needs more.
const formerScopesRecordCeiling = 1024

// formerScopesView reads only former_scopes. It is not safe for a caller
// that decodes a whole record.
func formerScopesView() readView {
	return readView{
		selector:       qdrant.NewWithPayloadInclude(formerScopesKey),
		maxRecordBytes: formerScopesRecordCeiling,
	}
}

// ScopeMove is one scope of a repository and its target.
type ScopeMove struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Records and TargetRecords are the counts of From and To before the
	// move.
	Records       uint64 `json:"records"`
	TargetRecords uint64 `json:"target_records"`
	// Moved is the number of records that the run put into To, read from
	// the target side. Remaining is the count of From after the writes.
	// Both are 0 in a preview.
	Moved     uint64 `json:"moved"`
	Remaining uint64 `json:"remaining"`
}

// MoveScopeResult is the answer of MoveScope. Scopes holds one entry for
// each scope of the old repository id that held a record before the writes
// or holds one after them, the spine first, then the overlays, the rule
// scope and the discovery scope.
type MoveScopeResult struct {
	Scopes []ScopeMove
	// WriteSent is true once the run sent a write to the store. A write
	// that failed can still be applied, and a write that succeeded can
	// match no record, so true means that records may have moved.
	WriteSent bool
}

// MoveScope moves the records of the repository oldID to the repository
// newID, for every owner: each record in "repo:<old>", in a
// "repo:<old>:ws:<name>", in "rule:repo:<old>" and in "discovery:repo:<old>"
// gets the same shape of newID as its scope, and the scope that it leaves at
// the end of its former_scopes. It changes no other key, creates no record
// and deletes none. With apply false it writes nothing and returns the
// counts.
//
// It takes no lock, because a server in another process holds the
// per-record locks. Each write is filtered on the old scope, so a record
// that left the scope in between is not written, and the second count gives
// each record that another write put there during the run. IF a call fails
// after a write was sent, THEN the result comes back with the error and with
// WriteSent set. Its Moved and Remaining counts are not valid then.
func (s *Store) MoveScope(ctx context.Context, oldID, newID string, apply bool) (res MoveScopeResult, err error) {
	ctx, span := tracer.Start(ctx, "store.MoveScope")
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "MoveScope", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		} else {
			span.SetAttributes(attribute.Int("engram.result_count", len(res.Scopes)))
		}
	}()

	switch {
	case oldID == "" || strings.Contains(oldID, ":"):
		return res, fmt.Errorf("move scope: old repository id %q: %w", oldID, ErrInvalidArgument)
	case newID == "" || strings.Contains(newID, ":"):
		return res, fmt.Errorf("move scope: new repository id %q: %w", newID, ErrInvalidArgument)
	case oldID == newID:
		return res, fmt.Errorf("move scope: the two repository ids are the same: %w", ErrInvalidArgument)
	}

	counts, err := s.scopeCounts(ctx)
	if err != nil {
		return res, err
	}
	for _, src := range repoScopesOf(counts, oldID) {
		to := src.WithID(newID).String()
		res.Scopes = append(res.Scopes, ScopeMove{From: src.String(), To: to, Records: counts[src.String()], TargetRecords: counts[to]})
	}
	if !apply {
		return res, nil
	}

	arrivedBefore := make([]uint64, len(res.Scopes))
	for i, m := range res.Scopes {
		if arrivedBefore[i], err = s.countArrived(ctx, m); err != nil {
			return res, err
		}
		if err = s.moveScopeRecords(ctx, m, &res.WriteSent); err != nil {
			return res, err
		}
	}
	if moveScopeHook != nil {
		moveScopeHook(moveScopeStageWritten)
	}
	after, err := s.scopeCounts(ctx)
	if err != nil {
		return res, err
	}
	for i := range res.Scopes {
		m := &res.Scopes[i]
		m.Remaining = after[m.From]
		arrived, cerr := s.countArrived(ctx, *m)
		if cerr != nil {
			return res, cerr
		}
		if arrived > arrivedBefore[i] {
			m.Moved = arrived - arrivedBefore[i]
		}
	}
	// A scope of the old id that held no record at the first listing can
	// hold one now. It gets a row of its own, so its records count as
	// remaining.
	for _, src := range repoScopesOf(after, oldID) {
		from := src.String()
		if _, listed := counts[from]; !listed {
			res.Scopes = append(res.Scopes, ScopeMove{From: from, To: src.WithID(newID).String(), TargetRecords: counts[src.WithID(newID).String()], Remaining: after[from]})
		}
	}
	slices.SortFunc(res.Scopes, func(a, b ScopeMove) int {
		fa, _ := scope.ParseRepoScope(a.From)
		fb, _ := scope.ParseRepoScope(b.From)
		return cmp.Or(cmp.Compare(fa.Family, fb.Family), cmp.Compare(a.From, b.From))
	})
	return res, nil
}

// repoScopesOf returns the scopes of counts that are a scope of the
// repository id, by family and then by text.
func repoScopesOf(counts map[string]uint64, id string) []scope.RepoScope {
	var out []scope.RepoScope
	for text := range counts {
		if shape, ok := scope.ParseRepoScope(text); ok && shape.ID == id {
			out = append(out, shape)
		}
	}
	slices.SortFunc(out, func(a, b scope.RepoScope) int {
		return cmp.Or(cmp.Compare(a.Family, b.Family), cmp.Compare(a.String(), b.String()))
	})
	return out
}

// scopeCounts returns every scope of the collection with its exact count,
// for every owner. A facet answer that is as long as its limit can be cut,
// so the limit doubles until the answer is shorter.
func (s *Store) scopeCounts(ctx context.Context) (map[string]uint64, error) {
	for limit := moveScopeFacetStart; ; limit *= 2 {
		hits, err := s.client.Facet(ctx, &qdrant.FacetCounts{
			CollectionName: s.collection,
			Key:            "scope",
			Exact:          qdrant.PtrOf(true),
			Limit:          qdrant.PtrOf(limit),
		})
		if err != nil {
			return nil, err
		}
		if uint64(len(hits)) >= limit {
			continue
		}
		counts := make(map[string]uint64, len(hits))
		for _, h := range hits {
			counts[h.GetValue().GetStringValue()] = h.GetCount()
		}
		return counts, nil
	}
}

func inScope(text string) *qdrant.Condition { return qdrant.NewMatch("scope", text) }

func (s *Store) countFiltered(ctx context.Context, must ...*qdrant.Condition) (uint64, error) {
	return s.client.Count(ctx, &qdrant.CountPoints{
		CollectionName: s.collection, Filter: &qdrant.Filter{Must: must}, Exact: qdrant.PtrOf(true),
	})
}

// countArrived counts the records in m.To whose former_scopes holds m.From.
func (s *Store) countArrived(ctx context.Context, m ScopeMove) (uint64, error) {
	return s.countFiltered(ctx, inScope(m.To), qdrant.NewMatch(formerScopesKey, m.From))
}

// keptFormerScopes returns the former scopes that a replace by id of fresh
// keeps. It is the stored list when to names a repository that the record
// is in or was in, and no list for every other scope. So a client cannot
// carry the list of a move into a scope of its choice.
func keptFormerScopes(fresh Memory, to string) []string {
	target, _, ok := scope.RepoID(to)
	if !ok {
		return nil
	}
	for _, s := range append([]string{fresh.Scope}, fresh.FormerScopes...) {
		if id, _, ok := scope.RepoID(s); ok && id == target {
			return fresh.FormerScopes
		}
	}
	return nil
}

// moveScopeRecords writes the records of one scope into its target. It sets
// *sent before the first write goes to the store.
func (s *Store) moveScopeRecords(ctx context.Context, m ScopeMove, sent *bool) error {
	write := func(former []string, selector ...*qdrant.Condition) error {
		list := make([]any, 0, len(former)+1)
		for _, f := range former {
			list = append(list, f)
		}
		*sent = true
		_, err := s.client.SetPayload(ctx, &qdrant.SetPayloadPoints{
			CollectionName: s.collection, Wait: qdrant.PtrOf(true),
			Payload: qdrant.NewValueMap(map[string]any{"scope": m.To, formerScopesKey: append(list, m.From)}),
			PointsSelector: qdrant.NewPointsSelectorFilter(&qdrant.Filter{
				Must: append([]*qdrant.Condition{inScope(m.From)}, selector...),
			}),
		})
		return err
	}

	// Records with no list: one filtered write, as RemapOwner writes.
	if err := write(nil, qdrant.NewIsEmpty(formerScopesKey)); err != nil {
		return err
	}

	// Records with a list: each group of records that share a list gets one
	// payload, in writes of at most qdrantPayloadOpBatchSize ids.
	type group struct {
		former []string
		ids    []*qdrant.PointId
	}
	groups := map[string]*group{}
	var order []string
	err := s.scrollAllPoints(ctx, s.collection, &qdrant.Filter{Must: []*qdrant.Condition{inScope(m.From)}}, formerScopesView(),
		func(p *qdrant.RetrievedPoint) error {
			var former []string
			if v, ok := p.GetPayload()[formerScopesKey]; ok {
				former = stringsFromPayload(v)
			}
			key := fmt.Sprintf("%q", former)
			g, ok := groups[key]
			if !ok {
				g = &group{former: former}
				groups[key] = g
				order = append(order, key)
			}
			g.ids = append(g.ids, p.GetId())
			return nil
		})
	if err != nil {
		return err
	}
	if moveScopeHook != nil {
		moveScopeHook(moveScopeStageScrolled)
	}
	for _, key := range order {
		g := groups[key]
		for ids := range slices.Chunk(g.ids, qdrantPayloadOpBatchSize) {
			if err := write(g.former, qdrant.NewHasID(ids...)); err != nil {
				return err
			}
		}
	}
	return nil
}
