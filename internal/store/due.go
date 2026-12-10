// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/seanb4t/engram/internal/authz"
	"github.com/seanb4t/engram/internal/telemetry"
)

// DueKind is the kind in which a windowed record is due for its owner
// (design D4 of server-worker-due-detection). A record is due in at most one
// kind at a time, and for a fixed window the kind only moves forward:
// revealed, then expiring, then expired.
type DueKind string

// The three due kinds, in order of precedence.
const (
	DueExpired  DueKind = "expired"
	DueExpiring DueKind = "expiring"
	DueRevealed DueKind = "revealed"
)

// DueKinds lists every kind, in order of precedence.
var DueKinds = []DueKind{DueExpired, DueExpiring, DueRevealed}

// Valid reports whether k is one of the three kinds.
func (k DueKind) Valid() bool { return slices.Contains(DueKinds, k) }

// The payload keys of the due state (design D12). Each reads as unset by
// absence, so no migration step is needed.
const (
	dueNoticedKindKey = DueNoticedKindKey
	dueNoticedAtKey   = DueNoticedAtKey
	dueAckKindKey     = "due_ack_kind"
	dueAckAtKey       = "due_ack_at"
	dueDoneAtKey      = "due_done_at"
)

// DueNoticedKindKey and DueNoticedAtKey are the two keys that the due job
// of engram worker writes: the allowlist of its job store
// (internal/worker).
const (
	DueNoticedKindKey = "due_noticed_kind"
	DueNoticedAtKey   = "due_noticed_at"
)

// DueKindOf returns the kind in which a record with the window
// [notBefore, notAfter) is due at now, for the expiry lead. It compares whole
// epoch seconds, as the stored window keys and the recall gate do. ok is
// false when the record is not due.
func DueKindOf(notBefore, notAfter *time.Time, now time.Time, lead time.Duration) (kind DueKind, ok bool) {
	n := now.Unix()
	revealed := notBefore == nil || notBefore.Unix() <= n
	if notAfter != nil {
		a := notAfter.Unix()
		if a <= n {
			return DueExpired, true
		}
		if a <= now.Add(lead).Unix() && revealed {
			return DueExpiring, true
		}
	}
	if notBefore != nil && revealed {
		return DueRevealed, true
	}
	return "", false
}

// DueAt is the instant that a record became due in kind k: not_before for
// revealed, not_after for expiring and expired.
func DueAt(m Memory, k DueKind) time.Time {
	if k == DueRevealed && m.NotBefore != nil {
		return *m.NotBefore
	}
	if m.NotAfter != nil {
		return *m.NotAfter
	}
	return time.Time{}
}

// notAfterLapsed is the not_after range of a record that lapsed before t.
// expiredFilter (prune-expired) and the expired due kind both build their
// range here, so the two agree on the lapse instant (design D5).
func notAfterLapsed(t time.Time) *qdrant.Condition {
	return qdrant.NewRange("not_after", &qdrant.Range{Lt: qdrant.PtrOf(float64(t.Unix()))})
}

// dueWindowCondition is the stored form of DueKindOf for one kind: the
// records whose window makes them due in k at now. Each *float64 bound is
// its own allocation, as activeWindowConditions requires.
func dueWindowCondition(k DueKind, now time.Time, lead time.Duration) *qdrant.Condition {
	n := float64(now.Unix())
	ahead := float64(now.Add(lead).Unix())
	revealed := qdrant.NewFilterAsCondition(&qdrant.Filter{Should: []*qdrant.Condition{
		qdrant.NewIsEmpty("not_before"),
		qdrant.NewRange("not_before", &qdrant.Range{Lte: qdrant.PtrOf(n)}),
	}})
	switch k {
	case DueExpired:
		// not_after <= now, in whole seconds: lapsed before now + 1s.
		return notAfterLapsed(time.Unix(now.Unix()+1, 0))
	case DueExpiring:
		return qdrant.NewFilterAsCondition(&qdrant.Filter{Must: []*qdrant.Condition{
			qdrant.NewRange("not_after", &qdrant.Range{Gt: qdrant.PtrOf(n), Lte: qdrant.PtrOf(ahead)}),
			revealed,
		}})
	default: // DueRevealed
		return qdrant.NewFilterAsCondition(&qdrant.Filter{
			Must: []*qdrant.Condition{qdrant.NewRange("not_before", &qdrant.Range{Lte: qdrant.PtrOf(n)})},
			MustNot: []*qdrant.Condition{
				qdrant.NewRange("not_after", &qdrant.Range{Lte: qdrant.PtrOf(float64(now.Add(lead).Unix()))}),
			},
		})
	}
}

// dueKindCondition is the window of k, with must_not markKey equal to k when
// markKey is not empty. The mark keys hold a kind, so "marked" means "marked
// for the current kind" (design D5).
func dueKindCondition(k DueKind, now time.Time, lead time.Duration, markKey string) *qdrant.Condition {
	f := &qdrant.Filter{Must: []*qdrant.Condition{dueWindowCondition(k, now, lead)}}
	if markKey != "" {
		f.MustNot = []*qdrant.Condition{qdrant.NewMatch(markKey, string(k))}
	}
	return qdrant.NewFilterAsCondition(f)
}

// dueAnyCondition is a should over the kinds, each with its mark clause.
func dueAnyCondition(kinds []DueKind, now time.Time, lead time.Duration, markKey string) *qdrant.Condition {
	should := make([]*qdrant.Condition, 0, len(kinds))
	for _, k := range kinds {
		should = append(should, dueKindCondition(k, now, lead, markKey))
	}
	return qdrant.NewFilterAsCondition(&qdrant.Filter{Should: should})
}

// dueBaseConditions are the conditions that every due read and the due job
// share: no soft-hide state, not done, and not a discovery. A discovery's
// not_after is a cache lifetime, not a reminder, so a discovery is never due
// (discovery-research-notes D19).
func dueBaseConditions() []*qdrant.Condition {
	return append(softHideConditions(), qdrant.NewIsEmpty(dueDoneAtKey), notDiscoveryCondition())
}

// notDiscoveryCondition matches every record whose category is not discovery.
func notDiscoveryCondition() *qdrant.Condition {
	return qdrant.NewFilterAsCondition(&qdrant.Filter{
		MustNot: []*qdrant.Condition{qdrant.NewMatch("category", "discovery")},
	})
}

// DueListOptions narrows the due read.
type DueListOptions struct {
	// Kind keeps one kind. Empty keeps all three.
	Kind DueKind
	// Tags keeps records that carry every tag.
	Tags []string
	// IncludeAcknowledged keeps records acknowledged for their current kind.
	IncludeAcknowledged bool
	// Limit is the page size: 0 means 20, and the maximum is MaxRecallLimit.
	Limit uint64
	// Cursor is the opaque resume token of the page before.
	Cursor string
}

// DueItem is one due record with its due state.
type DueItem struct {
	Memory       Memory
	Kind         DueKind
	DueAt        time.Time
	Acknowledged bool
	// NoticedAt is set once the due job noticed the current kind.
	NoticedAt *time.Time
}

// ListDue returns the caller's OWN due records, newest created_at first
// (design D8). The due state is computed from the window keys, the clock and
// lead at read time, so the read does not depend on the due job (D4). An
// empty scope spans every scope of the caller.
func (s *Store) ListDue(ctx context.Context, scope string, subj Subject, lead time.Duration, opts DueListOptions) (items []DueItem, nextCursor string, err error) {
	ctx, span := tracer.Start(ctx, "store.ListDue", trace.WithAttributes(
		attribute.String("engram.scope", scope),
		attribute.String("engram.owner", ownerOf(subj)),
		attribute.String("engram.due_kind", string(opts.Kind)),
	))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "ListDue", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		} else {
			span.SetAttributes(attribute.Int("engram.result_count", len(items)))
		}
	}()

	if opts.Kind != "" && !opts.Kind.Valid() {
		return nil, "", fmt.Errorf("invalid due kind %q (want expired|expiring|revealed): %w", opts.Kind, ErrInvalidArgument)
	}
	if err := rejectOverMaximum("limit", opts.Limit); err != nil {
		return nil, "", err
	}
	limit := cmp.Or(opts.Limit, 20)
	kinds := DueKinds
	if opts.Kind != "" {
		kinds = []DueKind{opts.Kind}
	}
	markKey := dueAckKindKey
	if opts.IncludeAcknowledged {
		markKey = ""
	}
	now := s.now()
	must := make([]*qdrant.Condition, 0, 6+len(opts.Tags))
	if scope != "" {
		must = append(must, qdrant.NewMatch("scope", scope))
	}
	must = append(must, s.ownerOnlyCondition(ctx, subj))
	must = append(must, dueBaseConditions()...)
	must = append(must, dueAnyCondition(kinds, now, lead, markKey))
	for _, t := range opts.Tags {
		must = append(must, qdrant.NewMatch("tags", t))
	}
	f := &qdrant.Filter{Must: must}

	var from listCursor
	if opts.Cursor != "" {
		c, cErr := decodeCursor(opts.Cursor)
		if cErr != nil {
			return nil, "", fmt.Errorf("list due cursor: %w: %w: %w", cErr, ErrInvalidCursor, ErrInvalidArgument)
		}
		if len(c.Seen) > MaxRecallLimit {
			return nil, "", fmt.Errorf("list due cursor: seen set too large: %w: %w", ErrInvalidCursor, ErrInvalidArgument)
		}
		from = c
	}
	mems, next, exhausted, err := s.collectOrderedPages(ctx, f, s.summaryView(), qdrant.Direction_Desc, from, limit)
	if err != nil {
		return nil, "", err
	}
	items = make([]DueItem, 0, len(mems))
	for _, m := range mems {
		k, ok := DueKindOf(m.NotBefore, m.NotAfter, now, lead)
		if !ok {
			// The filter and DueKindOf agree (TestPropertyDueKind), so this
			// skip is only a guard.
			continue
		}
		it := DueItem{Memory: m, Kind: k, DueAt: DueAt(m, k), Acknowledged: m.DueAckKind == string(k)}
		if m.DueNoticedKind == string(k) {
			it.NoticedAt = m.DueNoticedAt
		}
		items = append(items, it)
	}
	if exhausted {
		return items, "", nil
	}
	return items, encodeCursor(next), nil
}

// ErrInvalidCursor marks a cursor that ListDue cannot decode. It always
// comes wrapped with ErrInvalidArgument.
var ErrInvalidCursor = errors.New("invalid cursor")

// DueAction is one owner verb of mark_due (design D7).
type DueAction string

// The three owner verbs.
const (
	DueAcknowledge DueAction = "acknowledge"
	DueSnooze      DueAction = "snooze"
	DueDone        DueAction = "done"
)

// Valid reports whether a is one of the three verbs.
func (a DueAction) Valid() bool {
	return a == DueAcknowledge || a == DueSnooze || a == DueDone
}

// DueOutcome is the result of one mark_due id.
type DueOutcome string

// The mark_due outcomes.
const (
	DueOutcomeAcknowledged        DueOutcome = "acknowledged"
	DueOutcomeAlreadyAcknowledged DueOutcome = "already_acknowledged"
	DueOutcomeSnoozed             DueOutcome = "snoozed"
	DueOutcomeDone                DueOutcome = "done"
	DueOutcomeAlreadyDone         DueOutcome = "already_done"
	DueOutcomeNotDue              DueOutcome = "not_due"
	DueOutcomeAfterExpiry         DueOutcome = "after_expiry"
	DueOutcomeNotFound            DueOutcome = "not_found"
)

// MarkDue applies one owner verb to one record (design D7). It reads and
// writes under the per-record lock that Update and ArchiveAs take, so a
// concurrent update_memory cannot erase the mark. id must be canonical. A
// record the caller does not own reads DueOutcomeNotFound with ErrNotFound,
// indistinguishable from a missing id. until is read only for DueSnooze,
// and must be after now. A non-empty outcome comes only with a nil error,
// apart from DueOutcomeNotFound.
func (s *Store) MarkDue(ctx context.Context, id string, subj Subject, action DueAction, until time.Time, lead time.Duration) (out DueOutcome, err error) {
	ctx, span := tracer.Start(ctx, "store.MarkDue", trace.WithAttributes(
		attribute.String("engram.id", id),
		attribute.String("engram.owner", ownerOf(subj)),
		attribute.String("engram.due_action", string(action)),
	))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "MarkDue", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		} else {
			span.SetAttributes(attribute.String("engram.due.outcome", string(out)))
		}
	}()
	if !action.Valid() {
		return "", fmt.Errorf("invalid due action %q: %w", action, ErrInvalidArgument)
	}
	if action == DueSnooze && !until.After(s.now()) {
		return "", fmt.Errorf("snooze until %s is not after now: %w", until.Format(time.RFC3339), ErrInvalidArgument)
	}

	unlock, lerr := s.locker.Lock(ctx, id)
	if lerr != nil {
		return "", lerr
	}
	defer unlock()

	cur, gerr := s.getWritable(ctx, id, subj, authz.ActionWrite)
	if gerr != nil {
		if errors.Is(gerr, ErrNotFound) {
			return DueOutcomeNotFound, gerr
		}
		return "", gerr
	}
	now := s.now()
	// Due as the due read sees it: in a kind, not a discovery, and not
	// done, archived or superseded.
	k, due := DueKindOf(cur.NotBefore, cur.NotAfter, now, lead)
	live := due && cur.DueDoneAt == nil && cur.ArchivedAt == nil && cur.SupersededBy == nil && cur.Category != "discovery"
	switch action {
	case DueAcknowledge:
		if !live {
			return DueOutcomeNotDue, nil
		}
		if cur.DueAckKind == string(k) {
			return DueOutcomeAlreadyAcknowledged, nil
		}
		if err := s.setPayloadByID(ctx, id, map[string]any{dueAckKindKey: string(k), dueAckAtKey: now.Unix()}); err != nil {
			return "", fmt.Errorf("acknowledge %s: %w", id, err)
		}
		return DueOutcomeAcknowledged, nil
	case DueDone:
		if cur.Category == "discovery" || (cur.NotBefore == nil && cur.NotAfter == nil) {
			return DueOutcomeNotDue, nil
		}
		if cur.DueDoneAt != nil {
			return DueOutcomeAlreadyDone, nil
		}
		if err := s.setPayloadByID(ctx, id, map[string]any{dueDoneAtKey: now.Unix()}); err != nil {
			return "", fmt.Errorf("done %s: %w", id, err)
		}
		return DueOutcomeDone, nil
	default: // DueSnooze
		if !live {
			return DueOutcomeNotDue, nil
		}
		if cur.NotAfter != nil && until.Unix() >= cur.NotAfter.Unix() {
			return DueOutcomeAfterExpiry, nil
		}
		// The marks go first: if the reveal time then fails to move, the
		// record is due again with no old acknowledgement hiding it.
		del := s.deletePayloadKeys
		if del == nil {
			del = s.defaultDeletePayloadKeys
		}
		if err := del(ctx, id, []string{dueAckKindKey, dueAckAtKey, dueNoticedKindKey, dueNoticedAtKey}); err != nil {
			return "", fmt.Errorf("snooze %s: clear the due marks: %w", id, err)
		}
		if err := s.setPayloadByID(ctx, id, map[string]any{"not_before": until.Unix()}); err != nil {
			return "", fmt.Errorf("snooze %s: move the reveal time: %w", id, err)
		}
		return DueOutcomeSnoozed, nil
	}
}

func (s *Store) setPayloadByID(ctx context.Context, id string, fields map[string]any) error {
	set := s.setPayloadKeys
	if set == nil {
		set = s.defaultSetPayloadKeys
	}
	return set(ctx, []string{id}, fields)
}

// DueCandidate is one record that the due job has not noticed in its
// current kind.
type DueCandidate struct {
	ID   string
	Kind DueKind
}

// Match is an opaque guard on a server-field write: the write lands only
// while the record still matches. Only constructors in this package build
// one.
type Match struct{ cond *qdrant.Condition }

// DueUnnoticedMatch matches a record that is due in k at now and that the
// due job has not noticed in k. A stamp with it writes nothing to a record
// that a concurrent snooze, done or archive took out of k.
func DueUnnoticedMatch(k DueKind, now time.Time, lead time.Duration) Match {
	return Match{cond: qdrant.NewFilterAsCondition(&qdrant.Filter{
		Must: append(dueBaseConditions(), dueKindCondition(k, now, lead, dueNoticedKindKey)),
	})}
}

// dueScanView reads only the window keys: the due job needs nothing else.
func dueScanView() readView {
	return readView{selector: qdrant.NewWithPayloadInclude("not_before", "not_after")}
}

// ScanDueUnnoticed calls fn for each record, across all owners, that is due
// at now and that the due job has not noticed in its current kind (design
// D6). It reads only the window keys and returns nothing to a client. fn can
// stop the scan by returning an error, such as the error of an ended
// context.
func (s *Store) ScanDueUnnoticed(ctx context.Context, now time.Time, lead time.Duration, fn func(DueCandidate) error) (err error) {
	ctx, span := tracer.Start(ctx, "store.ScanDueUnnoticed")
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "ScanDueUnnoticed", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}()
	f := &qdrant.Filter{Must: append(dueBaseConditions(), dueAnyCondition(DueKinds, now, lead, dueNoticedKindKey))}
	return s.scrollAllPoints(ctx, s.collection, f, dueScanView(), func(p *qdrant.RetrievedPoint) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		m := fromPayload(p.GetId().GetUuid(), p.GetPayload())
		k, ok := DueKindOf(m.NotBefore, m.NotAfter, now, lead)
		if !ok {
			return nil
		}
		return fn(DueCandidate{ID: m.ID, Kind: k})
	})
}

// serverFieldKey reports whether SetServerFields may write key: the keys
// that only the server sets and that no owner verb and no content write
// touches. A job's own allowlist in internal/worker is a subset of it.
func serverFieldKey(key string) bool {
	switch key {
	case dueNoticedKindKey, dueNoticedAtKey,
		URLPinsKey, StaleAtKey, StaleReasonKey, RevalidateRequestedAtKey, RevalidatedAtKey:
		return true
	}
	return false
}

// SetServerFields writes fields onto the record id with a partial
// SetPayload, only while the record still matches match. It rejects the
// whole call before any write if a key is not a server-owned key, so no
// caller can write content, ownership or a window through it (design D3).
// It never re-embeds and never touches another key.
func (s *Store) SetServerFields(ctx context.Context, id string, match Match, fields map[string]any) (err error) {
	ctx, span := tracer.Start(ctx, "store.SetServerFields", trace.WithAttributes(attribute.String("engram.id", id)))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "SetServerFields", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}()
	if match.cond == nil {
		return fmt.Errorf("set server fields: empty match: %w", ErrInvalidArgument)
	}
	if len(fields) == 0 {
		return fmt.Errorf("set server fields: no field: %w", ErrInvalidArgument)
	}
	for k := range fields {
		if !serverFieldKey(k) {
			return fmt.Errorf("set server fields: %q is not a server-owned key: %w", k, ErrInvalidArgument)
		}
	}
	_, err = s.client.SetPayload(ctx, &qdrant.SetPayloadPoints{
		CollectionName: s.collection, Wait: qdrant.PtrOf(true),
		Payload: qdrant.NewValueMap(fields),
		PointsSelector: qdrant.NewPointsSelectorFilter(&qdrant.Filter{Must: []*qdrant.Condition{
			qdrant.NewHasID(qdrant.NewID(id)),
			match.cond,
		}}),
	})
	return err
}

// hideDueMarks clears the due marks of each record that subj does not own.
// The due state belongs to the owner, so a reader of a shared record sees
// the record without its marks.
func hideDueMarks(subj Subject, ms []Memory) {
	for i := range ms {
		ms[i] = hideDueMarksOne(subj, ms[i])
	}
}

func hideDueMarksOne(subj Subject, m Memory) Memory {
	if m.Owner != ownerOf(subj) {
		m.DueNoticedKind, m.DueNoticedAt = "", nil
		m.DueAckKind, m.DueAckAt, m.DueDoneAt = "", nil, nil
	}
	return m
}
