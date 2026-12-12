// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/seanb4t/engram/internal/shortid"
	"github.com/seanb4t/engram/internal/store"
)

// spyCall records one invocation on spyStore: the method name, the caller's
// resolved owner (empty for anonymous/unset), and a minimal args value (the
// subject/id/scope the call concerned) — enough for the 17-05 delegation
// parity test to prove the MCP and Connect lanes hit the SAME deps.* method
// for the same subject, without reimplementing full store authz. The real
// Qdrant isolation suite (testDeps-backed tests) remains the authz gate; this
// spy is a scripted recorder, not a second authorization implementation.
type spyCall struct {
	Method string
	Owner  string
	Args   any
}

// spyStore is a scripted-spy memStore: a map-backed fake that records every
// invoked method + owner + key args and returns the minimal behavior the
// test scenarios need (create/fetch/update/delete/list/search over an
// in-memory map), never reimplementing the real store's full Qdrant filter
// semantics. It exists so Connect/MCP handler tests can run without a live
// Qdrant while still proving delegation (17-05) and exercising the six write
// handlers (17-04) end-to-end.
type spyStore struct {
	mu         sync.Mutex
	records    map[string]store.Memory
	shortIndex map[string]string // shortid.Canonical(short_id) -> id
	calls      []spyCall
	// migrateStatus is the SCRIPTED result MigrateStatus returns (07-06) —
	// this fake never derives a histogram from s.records, unlike every
	// other method here; a test sets this field directly before exercising
	// a handler.
	migrateStatus store.MigrateStatusResult
	// related is the SCRIPTED result RelatedMemories returns (milestone
	// 2026-09-25.01 Phase 3) — this fake never derives a neighbourhood from
	// s.records, mirroring migrateStatus's precedent; a test sets this field
	// directly before exercising a handler.
	related store.RelatedResult
	// tags/tagsMore are the SCRIPTED result ListTags returns (milestone
	// 2026-09-25.01 Phase 3) — this fake never derives tag counts from
	// s.records, mirroring migrateStatus/related's precedent; a test sets
	// these fields directly before exercising a handler.
	tags     []store.TagCount
	tagsMore bool
}

var _ memStore = (*spyStore)(nil)

func newSpyStore() *spyStore {
	return &spyStore{
		records:    map[string]store.Memory{},
		shortIndex: map[string]string{},
	}
}

// newSpyDeps builds a deps backed by a spyStore and the non-nil fake embedder
// (tools_test.go's fakeEmbedder) — so a valid StoreMemory/StoreDiscovery/
// ScheduleMemory call reaches d.em.Embed without a nil-pointer panic (review
// HIGH). Returns the spy too, for tests that assert on recorded calls.
func newSpyDeps() (*deps, *spyStore) {
	sp := newSpyStore()
	return &deps{st: sp, em: fakeEmbedder{}}, sp
}

// callLog returns a snapshot copy of the recorded calls (safe to range over
// without racing further store activity).
func (s *spyStore) callLog() []spyCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]spyCall, len(s.calls))
	copy(out, s.calls)
	return out
}

// ownerOfSubject mirrors store.go's unexported ownerOf: a nil Subject (a
// discarded-extraction-error edge case) reports "" rather than panicking on
// Owner() (which panics only on a genuinely nil Subject, by design).
func ownerOfSubject(subj store.Subject) string {
	if subj == nil {
		return ""
	}
	return subj.Owner()
}

// readableBy mirrors store.go's GetReadable authz shape: the owner, or any
// authenticated (non-empty-owner) caller when the record is shared.
func readableBy(m store.Memory, owner string) bool {
	if m.Owner == owner {
		return true
	}
	return m.Visibility == "shared" && owner != ""
}

func hasAllTags(have, want []string) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}

func (s *spyStore) record(method, owner string, args any) {
	s.calls = append(s.calls, spyCall{Method: method, Owner: owner, Args: args})
}

// checkReplace mirrors the store's decision on a replace by id.
func (s *spyStore) checkReplace(cur, m store.Memory) error {
	switch {
	case cur.Owner != m.Owner:
		return fmt.Errorf("%w: %s", store.ErrNotFound, m.ID)
	case m.Category == "rule" && cur.Origin == store.OriginExternal:
		return store.ErrExternalOriginRule
	case cur.Category != m.Category:
		return store.ErrReplaceCategory
	}
	return nil
}

func (s *spyStore) Replace(ctx context.Context, m store.Memory, vec []float32) error {
	s.mu.Lock()
	cur, ok := s.records[m.ID]
	s.mu.Unlock()
	if ok {
		if err := s.checkReplace(cur, m); err != nil {
			return err
		}
		m.Supersedes, m.SupersededBy = cur.Supersedes, cur.SupersededBy
	}
	return s.Upsert(ctx, m, vec)
}

func (s *spyStore) UpsertRule(ctx context.Context, m store.Memory, vec []float32) error {
	s.mu.Lock()
	cur, ok := s.records[m.ID]
	s.mu.Unlock()
	if ok {
		if err := s.checkReplace(cur, m); err != nil {
			return err
		}
	}
	return s.Upsert(ctx, m, vec)
}

func (s *spyStore) Upsert(_ context.Context, m store.Memory, _ []float32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("Upsert", m.Owner, m.ID)
	s.records[m.ID] = m
	if m.ShortID != "" {
		s.shortIndex[shortid.Canonical(m.ShortID)] = m.ID
	}
	return nil
}

func (s *spyStore) Get(_ context.Context, id string) (store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("Get", "", id)
	m, ok := s.records[id]
	if !ok {
		return store.Memory{}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	return m, nil
}

func (s *spyStore) GetReadable(_ context.Context, id string, subj store.Subject) (store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("GetReadable", owner, id)
	m, ok := s.records[id]
	if !ok || !readableBy(m, owner) {
		return store.Memory{}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	return m, nil
}

func (s *spyStore) FetchForUpdate(_ context.Context, id string, subj store.Subject) (store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("FetchForUpdate", owner, id)
	m, ok := s.records[id]
	if !ok || m.Owner != owner {
		return store.Memory{}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	return m, nil
}

func (s *spyStore) ResolvePointID(_ context.Context, idOrShort string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("ResolvePointID", "", idOrShort)
	t := strings.TrimSpace(idOrShort)
	if t == "" {
		return "", fmt.Errorf("%w: empty id", store.ErrInvalidArgument)
	}
	// Fast path mirrors store.go:1207 — any well-formed UUID canonicalizes and
	// returns WITHOUT an existence check.
	if u, err := uuid.Parse(t); err == nil {
		return u.String(), nil
	}
	id, ok := s.shortIndex[shortid.Canonical(t)]
	if !ok {
		return "", fmt.Errorf("%w: %s", store.ErrNotFound, idOrShort)
	}
	return id, nil
}

func (s *spyStore) OwnedOrAbsent(_ context.Context, id string, subj store.Subject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("OwnedOrAbsent", owner, id)
	m, ok := s.records[id]
	if !ok {
		return nil // absent: a fresh id, permitted
	}
	if m.Owner != owner {
		return fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	return nil
}

func (s *spyStore) SetVisibility(_ context.Context, id string, subj store.Subject, shared bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("SetVisibility", owner, id)
	m, ok := s.records[id]
	if !ok || m.Owner != owner {
		return fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	if shared {
		m.Visibility = "shared"
	} else {
		m.Visibility = ""
	}
	s.records[id] = m
	return nil
}

// Supersede mirrors Store.Supersede's shape, generalized to a target SET
// (phase 03.1): owner-only write gate PER TARGET, single-hop already-
// superseded rejection PER TARGET, create the new record, then back-stamp
// every target's SupersededBy — same ordering (new record first, back-stamp
// second) and same ErrNotFound ownership-gate semantics the real store uses
// (store.go). Every gate loops over the FULL targets slice — this is
// deliberate, not incidental: a version that only inspected targets[0]
// would let every multi-target authz test in later plans pass while proving
// nothing (TestSpyStoreSupersedeGatesEverySetMember pins this).
func (s *spyStore) Supersede(_ context.Context, newMem store.Memory, _ []float32, targets []string, subj store.Subject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	for _, target := range targets {
		s.record("Supersede", owner, target)
	}
	for _, target := range targets {
		targetRec, ok := s.records[target]
		if !ok || targetRec.Owner != owner {
			return fmt.Errorf("%w: %s", store.ErrNotFound, target)
		}
	}
	for _, target := range targets {
		targetRec := s.records[target]
		if targetRec.SupersededBy != nil && *targetRec.SupersededBy != "" {
			return fmt.Errorf("%w: %s", store.ErrAlreadySuperseded, target)
		}
	}
	s.records[newMem.ID] = newMem
	if newMem.ShortID != "" {
		s.shortIndex[shortid.Canonical(newMem.ShortID)] = newMem.ID
	}
	for _, target := range targets {
		targetRec := s.records[target]
		targetRec.SupersededBy = &newMem.ID
		s.records[target] = targetRec
	}
	return nil
}

func (s *spyStore) Update(_ context.Context, cur store.Memory, content string, shared *bool, tags *[]string, summary *string, _ bool, _ []float32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("Update", cur.Owner, cur.ID)
	m, ok := s.records[cur.ID]
	if !ok {
		return fmt.Errorf("%w: %s", store.ErrNotFound, cur.ID)
	}
	m.Content = content
	if shared != nil {
		if *shared {
			m.Visibility = "shared"
		} else {
			m.Visibility = ""
		}
	}
	if tags != nil {
		m.Tags = *tags
	}
	if summary != nil {
		m.Summary = *summary
	}
	s.records[cur.ID] = m
	return nil
}

func (s *spyStore) UpdatePayload(_ context.Context, cur store.Memory, shared *bool, summary *string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("UpdatePayload", cur.Owner, cur.ID)
	m, ok := s.records[cur.ID]
	if !ok {
		return fmt.Errorf("%w: %s", store.ErrNotFound, cur.ID)
	}
	if shared != nil {
		if *shared {
			m.Visibility = "shared"
		} else {
			m.Visibility = ""
		}
	}
	if summary != nil {
		m.Summary = *summary
	}
	s.records[cur.ID] = m
	return nil
}

// ArchiveAs mirrors store.Store.ArchiveAs's owner-gate and outcome
// semantics (milestone 2026-09-25.01 Phase 3, D-16): absent or not-owned ->
// ArchiveOutcomeNotFound plus an ErrNotFound-wrapping error; already
// archived -> ArchiveOutcomeAlready, no mutation; otherwise stamps
// ArchivedAt and reports ArchiveOutcomeChanged.
func (s *spyStore) ArchiveAs(_ context.Context, id string, subj store.Subject) (store.ArchiveResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("ArchiveAs", owner, id)
	m, ok := s.records[id]
	if !ok || m.Owner != owner {
		return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeNotFound}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	if m.ArchivedAt != nil {
		return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeAlready}, nil
	}
	now := time.Now().UTC()
	m.ArchivedAt = &now
	s.records[id] = m
	return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeChanged}, nil
}

// RestoreAs mirrors store.Store.RestoreAs, the exact inverse of ArchiveAs
// above.
func (s *spyStore) RestoreAs(_ context.Context, id string, subj store.Subject) (store.ArchiveResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("RestoreAs", owner, id)
	m, ok := s.records[id]
	if !ok || m.Owner != owner {
		return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeNotFound}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	if m.ArchivedAt == nil {
		return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeAlready}, nil
	}
	m.ArchivedAt = nil
	s.records[id] = m
	return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeChanged}, nil
}

func (s *spyStore) Delete(_ context.Context, id string, subj store.Subject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("Delete", owner, id)
	m, ok := s.records[id]
	if !ok || m.Owner != owner {
		return fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	delete(s.records, id)
	if m.ShortID != "" {
		delete(s.shortIndex, shortid.Canonical(m.ShortID))
	}
	return nil
}

func (s *spyStore) DeleteAll(_ context.Context, scope string, subj store.Subject) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("DeleteAll", owner, scope)
	for id, m := range s.records {
		if m.Scope == scope && m.Owner == owner {
			delete(s.records, id)
			if m.ShortID != "" {
				delete(s.shortIndex, shortid.Canonical(m.ShortID))
			}
		}
	}
	return nil
}

// The previews mirror the fake writes above without mutating or recording, so
// call-log assertions keep seeing only the writes.
func (s *spyStore) PreviewArchive(_ context.Context, id string, subj store.Subject) (store.ArchiveResult, store.Memory, error) {
	return s.previewArchiveState(id, subj, func(m store.Memory) bool { return m.ArchivedAt == nil })
}

func (s *spyStore) PreviewRestore(_ context.Context, id string, subj store.Subject) (store.ArchiveResult, store.Memory, error) {
	return s.previewArchiveState(id, subj, func(m store.Memory) bool { return m.ArchivedAt != nil })
}

func (s *spyStore) previewArchiveState(id string, subj store.Subject, changes func(store.Memory) bool) (store.ArchiveResult, store.Memory, error) {
	m, err := s.PreviewDelete(context.Background(), id, subj)
	if err != nil {
		return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeNotFound}, store.Memory{}, err
	}
	if !changes(m) {
		return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeAlready}, m, nil
	}
	return store.ArchiveResult{ID: id, Outcome: store.ArchiveOutcomeChanged}, m, nil
}

func (s *spyStore) PreviewDelete(_ context.Context, id string, subj store.Subject) (store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.records[id]
	if !ok || m.Owner != ownerOfSubject(subj) {
		return store.Memory{}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	return m, nil
}

func (s *spyStore) PreviewDeleteAll(_ context.Context, scope string, subj store.Subject) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ids []string
	for id, m := range s.records {
		if m.Scope == scope && m.Owner == ownerOfSubject(subj) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *spyStore) List(_ context.Context, scope string, subj store.Subject, opts store.ListOptions) ([]store.Memory, uint64, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("List", owner, scope)
	var matched []store.Memory
	for _, m := range s.records {
		if m.Scope != scope || !readableBy(m, owner) {
			continue
		}
		if len(opts.Categories) > 0 && !slices.Contains(opts.Categories, m.Category) {
			continue
		}
		switch opts.Visibility {
		case "shared":
			if m.Visibility != "shared" {
				continue
			}
		case "private":
			if m.Visibility == "shared" {
				continue
			}
		}
		if !hasAllTags(m.Tags, opts.Tags) {
			continue
		}
		if !opts.CreatedAfter.IsZero() && m.CreatedAt.Before(opts.CreatedAfter) {
			continue
		}
		if !opts.CreatedBefore.IsZero() && !m.CreatedAt.Before(opts.CreatedBefore) {
			continue
		}
		matched = append(matched, m)
	}
	sort.Slice(matched, func(i, j int) bool {
		if opts.Ascending {
			return matched[i].CreatedAt.Before(matched[j].CreatedAt)
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := uint64(len(matched))
	start := opts.Offset
	if start > total {
		start = total
	}
	end := total // Limit==0 means "all" (store.go:873-874, round-4 finding-7)
	if opts.Limit > 0 && start+opts.Limit < end {
		end = start + opts.Limit
	}
	page := append([]store.Memory{}, matched[start:end]...)
	return page, total, "", nil
}

// ListScheduled treats an empty scope as spanning every scope (owner filter
// kept — deferred reveal stays owner-only, milestone 2026-09-25.01 Phase 3
// D-11), sorts matches by CreatedAt descending then ID for a deterministic
// page order, and pages with a decimal-offset cursor: opts.Cursor is the
// starting index into the sorted match set ("" means 0), a non-numeric or
// negative token is rejected as store.ErrInvalidArgument, and the returned
// next cursor is the decimal offset of the first unreturned match ("" once
// the match set is exhausted).
func (s *spyStore) ListScheduled(_ context.Context, scope string, subj store.Subject, state store.ScheduledState, opts store.ListOptions) ([]store.Memory, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("ListScheduled", owner, scope)
	now := time.Now().UTC()
	var matched []store.Memory
	for _, m := range s.records {
		if scope != "" && m.Scope != scope {
			continue
		}
		if m.Owner != owner {
			continue
		}
		pending := m.NotBefore != nil && now.Before(*m.NotBefore)
		expired := m.NotAfter != nil && !now.Before(*m.NotAfter)
		switch state {
		case store.ScheduledPending:
			if !pending {
				continue
			}
		case store.ScheduledExpired:
			if !expired {
				continue
			}
		case store.ScheduledAll:
			if !pending && !expired {
				continue
			}
		}
		matched = append(matched, m)
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].CreatedAt.Equal(matched[j].CreatedAt) {
			return matched[i].ID < matched[j].ID
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	start := 0
	if opts.Cursor != "" {
		n, cErr := strconv.Atoi(opts.Cursor)
		if cErr != nil || n < 0 {
			return nil, "", store.ErrInvalidArgument
		}
		start = n
	}
	if start > len(matched) {
		start = len(matched)
	}
	limit := opts.Limit
	if limit == 0 {
		limit = 20
	}
	end := start + int(limit)
	if end > len(matched) {
		end = len(matched)
	}
	page := append([]store.Memory{}, matched[start:end]...)
	next := ""
	if end < len(matched) {
		next = strconv.Itoa(end)
	}
	return page, next, nil
}

// ListScopes sorts its result by scope (the real store does — Qdrant's
// bucket enumeration returns them in a deterministic order and downstream
// coverage assertions rely on it), so a coverage test can assert
// searched_scopes verbatim rather than sorting it itself.
func (s *spyStore) ListScopes(_ context.Context, subj store.Subject) ([]store.ScopeCount, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("ListScopes", owner, nil)
	counts := map[string]uint64{}
	for _, m := range s.records {
		if !readableBy(m, owner) {
			continue
		}
		counts[m.Scope]++
	}
	out := make([]store.ScopeCount, 0, len(counts))
	for scope, c := range counts {
		out = append(out, store.ScopeCount{Scope: scope, Count: c})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Scope < out[j].Scope })
	return out, false, nil
}

// MigrateStatus returns the SCRIPTED s.migrateStatus value — it does not
// derive a histogram from s.records the way List/Search do. Handler tests
// set s.migrateStatus directly before exercising api.MigrateStatus.
func (s *spyStore) MigrateStatus(_ context.Context) (store.MigrateStatusResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("MigrateStatus", "", nil)
	return s.migrateStatus, nil
}

func (s *spyStore) MintShortID(_ context.Context, seen map[string]struct{}) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("MintShortID", "", nil)
	for range 100 {
		id, err := shortid.New()
		if err != nil {
			return "", err
		}
		canon := shortid.Canonical(id)
		if _, exists := s.shortIndex[canon]; exists {
			continue
		}
		if _, inSeen := seen[canon]; inSeen {
			continue
		}
		return id, nil
	}
	return "", errors.New("spyStore: could not mint a unique short id")
}

// RelatedMemories returns the SCRIPTED s.related value when the requested id
// matches s.related.Anchor.ID, or an ErrNotFound-wrapping error otherwise —
// mirroring MigrateStatus's scripted-not-derived precedent. A test sets
// s.related directly before exercising a handler.
func (s *spyStore) RelatedMemories(_ context.Context, id string, subj store.Subject, _ uint64, _ bool) (store.RelatedResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("RelatedMemories", ownerOfSubject(subj), id)
	if s.related.Anchor.ID != id {
		return store.RelatedResult{}, fmt.Errorf("%w: %s", store.ErrNotFound, id)
	}
	return s.related, nil
}

// ListTags returns the SCRIPTED s.tags/s.tagsMore values, mirroring
// MigrateStatus/RelatedMemories's scripted-not-derived precedent. A test
// sets s.tags/s.tagsMore directly before exercising a handler.
func (s *spyStore) ListTags(_ context.Context, subj store.Subject, scope string, _ uint64) ([]store.TagCount, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("ListTags", ownerOfSubject(subj), scope)
	return s.tags, s.tagsMore, nil
}

// Search mirrors SearchReranked's filtering exactly (scope/readableBy/
// categories/tags/window, CreatedAt-desc sort, truncate to k) — this fake
// has no separate vector-vs-rerank distinction, so it records "Search"
// instead of "SearchReranked" and otherwise behaves identically, enough to
// prove which method a call site invoked without reimplementing Qdrant's
// own ranking semantics.
func (s *spyStore) Search(_ context.Context, scope string, subj store.Subject, _ []float32, k uint64, opts store.SearchOptions) ([]store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("Search", owner, scope)
	var matched []store.Memory
	for _, m := range s.records {
		if m.Scope != scope || !readableBy(m, owner) {
			continue
		}
		if len(opts.Categories) > 0 && !slices.Contains(opts.Categories, m.Category) {
			continue
		}
		if !hasAllTags(m.Tags, opts.Tags) {
			continue
		}
		if !opts.CreatedAfter.IsZero() && m.CreatedAt.Before(opts.CreatedAfter) {
			continue
		}
		if !opts.CreatedBefore.IsZero() && !m.CreatedAt.Before(opts.CreatedBefore) {
			continue
		}
		matched = append(matched, m)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	if uint64(len(matched)) > k {
		matched = matched[:k]
	}
	return matched, nil
}

func (s *spyStore) SearchReranked(_ context.Context, scope string, subj store.Subject, _ string, _ []float32, k uint64, opts store.SearchOptions) ([]store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("SearchReranked", owner, scope)
	var matched []store.Memory
	for _, m := range s.records {
		if m.Scope != scope || !readableBy(m, owner) {
			continue
		}
		if len(opts.Categories) > 0 && !slices.Contains(opts.Categories, m.Category) {
			continue
		}
		if !hasAllTags(m.Tags, opts.Tags) {
			continue
		}
		if !opts.CreatedAfter.IsZero() && m.CreatedAt.Before(opts.CreatedAfter) {
			continue
		}
		if !opts.CreatedBefore.IsZero() && !m.CreatedAt.Before(opts.CreatedBefore) {
			continue
		}
		matched = append(matched, m)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	if uint64(len(matched)) > k {
		matched = matched[:k]
	}
	return matched, nil
}

func (s *spyStore) SearchDiscovery(_ context.Context, scope, kind string, subj store.Subject, _ []float32, k uint64) ([]store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("SearchDiscovery", owner, scope)
	var matched []store.Memory
	for _, m := range s.records {
		if m.Category != "discovery" || !readableBy(m, owner) {
			continue
		}
		if scope != "" && m.Scope != scope {
			continue
		}
		if kind != "" && m.Kind != kind {
			continue
		}
		matched = append(matched, m)
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	if uint64(len(matched)) > k {
		matched = matched[:k]
	}
	return matched, nil
}

// SearchDiscoveryByURL mirrors the URL lookup: every readable discovery
// with a url citation whose ref equals url, newest first.
func (s *spyStore) SearchDiscoveryByURL(_ context.Context, url string, subj store.Subject, k uint64) ([]store.Memory, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	owner := ownerOfSubject(subj)
	s.record("SearchDiscoveryByURL", owner, "")
	var matched []store.Memory
	for _, m := range s.records {
		if m.Category != "discovery" || !readableBy(m, owner) {
			continue
		}
		if slices.ContainsFunc(m.Citations, func(c store.Citation) bool { return c.Kind == "url" && c.Ref == url }) {
			matched = append(matched, m)
		}
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	if uint64(len(matched)) > k {
		matched = matched[:k]
	}
	return matched, nil
}

// SearchDiscoveryReranked mirrors SearchDiscovery's filtering exactly — this
// fake has no separate over-fetch/rank-hook concept, so it applies the hook
// (when non-nil) as a no-op scoring pass and truncates to k, enough for
// tests that only need to prove delegation (which method was called, with
// which scope/args), never a second ranking implementation.
func (s *spyStore) SearchDiscoveryReranked(_ context.Context, scope, kind string, subj store.Subject, _ string, _ []float32, k uint64, _ store.RankHook, _ bool) ([]store.Memory, error) {
	s.mu.Lock()
	owner := ownerOfSubject(subj)
	s.record("SearchDiscoveryReranked", owner, scope)
	var matched []store.Memory
	for _, m := range s.records {
		if m.Category != "discovery" || !readableBy(m, owner) {
			continue
		}
		if scope != "" && m.Scope != scope {
			continue
		}
		if kind != "" && m.Kind != kind {
			continue
		}
		matched = append(matched, m)
	}
	s.mu.Unlock()
	sort.Slice(matched, func(i, j int) bool { return matched[i].CreatedAt.After(matched[j].CreatedAt) })
	if uint64(len(matched)) > k {
		matched = matched[:k]
	}
	return matched, nil
}

// TestSpyStoreRecordsMethodAndSubject pins the spy's core contract (Task 1
// acceptance): a call records the method name and the caller's owner.
func TestSpyStoreRecordsMethodAndSubject(t *testing.T) {
	sp := newSpyStore()
	ctx := context.Background()
	if err := sp.Upsert(ctx, store.Memory{ID: "x1", Owner: "actor-A"}, nil); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	calls := sp.callLog()
	if len(calls) != 1 || calls[0].Method != "Upsert" || calls[0].Owner != "actor-A" {
		t.Fatalf("calls = %+v, want single Upsert(actor-A, ...)", calls)
	}
}

// TestSpyDepsStoreMemoryReachesEmbedder pins the non-nil-embedder acceptance:
// a valid StoreMemory-shaped deps.storeMemory call over the spy-backed deps
// reaches d.em.Embed without a nil-pointer panic and records the Upsert call.
func TestSpyDepsStoreMemoryReachesEmbedder(t *testing.T) {
	d, sp := newSpyDeps()
	ctx := context.Background()
	c := caller{Subj: store.Authenticated("actor-A"), Actor: "actor-A"}
	id, sid, err := d.storeMemory(ctx, c, storeArgs{Content: "hi", Scope: "s", Category: "gotcha", Source: "user-said"})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	if id == "" || sid == "" {
		t.Fatalf("expected non-empty id/short_id, got %q/%q", id, sid)
	}
	found := false
	for _, call := range sp.callLog() {
		if call.Method == "Upsert" {
			found = true
		}
	}
	if !found {
		t.Fatal("spy did not record an Upsert call")
	}
}

// TestSpyStoreSupersedeGatesEverySetMember (Task 1, cycle-1 review HIGH)
// proves spyStore.Supersede gates and stamps EVERY member of the target set,
// not just the first — a signature-only pluralization would let every
// multi-target authz test in plans 03.1-03/04 pass while the fake silently
// only ever inspected targets[0]. Drives the spy directly with a two-element
// set whose SECOND element fails each gate in turn.
func TestSpyStoreSupersedeGatesEverySetMember(t *testing.T) {
	ctx := context.Background()
	owner := "sub-gate-owner"
	other := "sub-gate-other"
	subj := store.Authenticated(owner)

	t.Run("second target owned by another actor", func(t *testing.T) {
		sp := newSpyStore()
		firstID := "e0000000-0000-0000-0000-000000000001"
		secondID := "e0000000-0000-0000-0000-000000000002"
		sp.records[firstID] = store.Memory{ID: firstID, Owner: owner}
		sp.records[secondID] = store.Memory{ID: secondID, Owner: other}

		newMem := store.Memory{ID: "e0000000-0000-0000-0000-000000000003", Owner: owner}
		err := sp.Supersede(ctx, newMem, nil, []string{firstID, secondID}, subj)
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("Supersede err = %v, want ErrNotFound", err)
		}
		if _, ok := sp.records[newMem.ID]; ok {
			t.Error("new record inserted despite a not-owned second target — gate is vacuous")
		}
	})

	t.Run("second target already superseded", func(t *testing.T) {
		sp := newSpyStore()
		firstID := "e0000000-0000-0000-0000-000000000004"
		secondID := "e0000000-0000-0000-0000-000000000005"
		supersededBy := "e0000000-0000-0000-0000-000000000006"
		sp.records[firstID] = store.Memory{ID: firstID, Owner: owner}
		sp.records[secondID] = store.Memory{ID: secondID, Owner: owner, SupersededBy: &supersededBy}

		newMem := store.Memory{ID: "e0000000-0000-0000-0000-000000000007", Owner: owner}
		err := sp.Supersede(ctx, newMem, nil, []string{firstID, secondID}, subj)
		if !errors.Is(err, store.ErrAlreadySuperseded) {
			t.Fatalf("Supersede err = %v, want ErrAlreadySuperseded", err)
		}
		if _, ok := sp.records[newMem.ID]; ok {
			t.Error("new record inserted despite an already-superseded second target — gate is vacuous")
		}
	})
}

// ListDue and MarkDue are stubs: the due tests run on the real store,
// because the due state is a Qdrant filter.
func (s *spyStore) ListDue(_ context.Context, scope string, subj store.Subject, _ time.Duration, _ store.DueListOptions) ([]store.DueItem, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("ListDue", ownerOfSubject(subj), scope)
	return nil, "", nil
}

func (s *spyStore) MarkDue(_ context.Context, id string, subj store.Subject, _ store.DueAction, _ time.Time, _ time.Duration) (store.DueOutcome, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.record("MarkDue", ownerOfSubject(subj), id)
	return store.DueOutcomeNotFound, fmt.Errorf("%w: %s", store.ErrNotFound, id)
}
