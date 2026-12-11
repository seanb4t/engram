// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"fmt"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/telemetry"
)

// The payload keys of source revalidation (design D1, D2 and D4 of
// discovery-source-revalidation). Each reads as unset by absence or a null
// value, so no migration step is needed.
const (
	URLPinsKey               = "url_pins"
	StaleAtKey               = "stale_at"
	StaleReasonKey           = "stale_reason"
	RevalidateRequestedAtKey = "revalidate_requested_at"
	RevalidatedAtKey         = "revalidated_at"
	sourceBaselineAtKey      = "source_baseline_at"
)

// The stale reasons.
const (
	StaleChanged    = "changed"
	StaleGone       = "gone"
	StaleUnverified = "unverified"
)

// copyJobKeys copies the five keys that the revalidation job writes from
// fresh into cur.
func copyJobKeys(cur *Memory, fresh Memory) {
	cur.URLPins, cur.StaleAt, cur.StaleReason = fresh.URLPins, fresh.StaleAt, fresh.StaleReason
	cur.RevalidateRequestedAt, cur.RevalidatedAt = fresh.RevalidateRequestedAt, fresh.RevalidatedAt
}

// clearSourceState is the effect of an owner content write: no stale state,
// no pins, no open mark, and a new baseline at now.
func clearSourceState(m *Memory, now time.Time) {
	m.StaleAt, m.StaleReason, m.URLPins, m.RevalidateRequestedAt = nil, "", nil, nil
	m.SourceBaselineAt = &now
}

// writeRevalidationKeys adds the revalidation keys that m holds to p.
func writeRevalidationKeys(p map[string]any, m Memory) {
	if len(m.URLPins) > 0 {
		p[URLPinsKey] = URLPinsPayload(m.URLPins)
	}
	if m.StaleAt != nil {
		p[StaleAtKey] = m.StaleAt.UTC().Format(time.RFC3339)
	}
	if m.StaleReason != "" {
		p[StaleReasonKey] = m.StaleReason
	}
	if m.RevalidateRequestedAt != nil {
		p[RevalidateRequestedAtKey] = m.RevalidateRequestedAt.Unix()
	}
	if m.RevalidatedAt != nil {
		p[RevalidatedAtKey] = m.RevalidatedAt.Unix()
	}
	if m.SourceBaselineAt != nil {
		p[sourceBaselineAtKey] = m.SourceBaselineAt.UnixNano()
	}
}

// URLPinsPayload is the payload value of url_pins: the form that
// SetServerFields writes.
func URLPinsPayload(pins []URLPin) []any {
	out := make([]any, len(pins))
	for i, pin := range pins {
		out[i] = map[string]any{
			"ref": pin.Ref, "etag": pin.ETag, "last_modified": pin.LastModified,
			"content_hash": pin.ContentHash, "media_class": pin.MediaClass,
			"fetched_at": pin.FetchedAt.Unix(), "checked_at": pin.CheckedAt.Unix(),
		}
	}
	return out
}

// readRevalidationKeys reads the revalidation keys of p into m. A null value
// reads as absent.
func readRevalidationKeys(p map[string]*qdrant.Value, m *Memory) {
	for _, item := range p[URLPinsKey].GetListValue().GetValues() {
		f := item.GetStructValue().GetFields()
		if f == nil {
			continue
		}
		m.URLPins = append(m.URLPins, URLPin{
			Ref:          f["ref"].GetStringValue(),
			ETag:         f["etag"].GetStringValue(),
			LastModified: f["last_modified"].GetStringValue(),
			ContentHash:  f["content_hash"].GetStringValue(),
			MediaClass:   f["media_class"].GetStringValue(),
			FetchedAt:    time.Unix(f["fetched_at"].GetIntegerValue(), 0).UTC(),
			CheckedAt:    time.Unix(f["checked_at"].GetIntegerValue(), 0).UTC(),
		})
	}
	if v := p[StaleAtKey].GetStringValue(); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			m.StaleAt = &t
		}
	}
	m.StaleReason = p[StaleReasonKey].GetStringValue()
	m.RevalidateRequestedAt = nullableEpoch(p, RevalidateRequestedAtKey)
	m.RevalidatedAt = nullableEpoch(p, RevalidatedAtKey)
	if v, ok := p[sourceBaselineAtKey].GetKind().(*qdrant.Value_IntegerValue); ok {
		t := time.Unix(0, v.IntegerValue).UTC()
		m.SourceBaselineAt = &t
	}
}

// joinURLPins sets the URLPin of each url citation of m whose canonical
// URL keys a pin of m.URLPins (design D1). The pin is a copy: the citations
// key never stores it.
func joinURLPins(m *Memory) {
	if len(m.URLPins) == 0 {
		return
	}
	for i, c := range m.Citations {
		if c.Kind != "url" {
			continue
		}
		t, err := egress.Shape(c.Ref, nil)
		if err != nil {
			continue
		}
		for _, pin := range m.URLPins {
			if pin.Ref == t.URL {
				pin := pin
				m.Citations[i].URLPin = &pin
				break
			}
		}
	}
}

// nullableEpoch reads an epoch-second key, with a null value read as absent.
func nullableEpoch(p map[string]*qdrant.Value, key string) *time.Time {
	v, ok := p[key]
	if !ok {
		return nil
	}
	if _, isInt := v.GetKind().(*qdrant.Value_IntegerValue); !isInt {
		return nil
	}
	t := time.Unix(v.GetIntegerValue(), 0).UTC()
	return &t
}

// markedCondition matches a record with an open mark. A range condition
// skips a null value, so a null mark reads as no mark.
func markedCondition() *qdrant.Condition {
	return qdrant.NewRange(RevalidateRequestedAtKey, &qdrant.Range{Gte: qdrant.PtrOf(float64(0))})
}

// RevalidateUnmarkedMatch matches a record with no open mark: the key is
// absent or null. A mark write with it never moves a mark that exists
// (design D4).
func RevalidateUnmarkedMatch() Match {
	return Match{cond: qdrant.NewFilterAsCondition(&qdrant.Filter{
		MustNot: []*qdrant.Condition{markedCondition()},
	})}
}

// RevalidateReadMatch matches a record that still carries the mark and the
// source_baseline_at that the job read (design D5). Every owner content write
// sets a new baseline in nanoseconds, so after such a write the job's write
// lands on no record, even when a new mark has the value of the old one. A
// nil baseline matches a record that has none.
func RevalidateReadMatch(mark time.Time, baseline *time.Time) Match {
	b := qdrant.NewIsEmpty(sourceBaselineAtKey)
	if baseline != nil {
		b = qdrant.NewMatchInt(sourceBaselineAtKey, baseline.UnixNano())
	}
	return Match{cond: qdrant.NewFilterAsCondition(&qdrant.Filter{Must: []*qdrant.Condition{
		qdrant.NewMatchInt(RevalidateRequestedAtKey, mark.Unix()), b,
	}})}
}

// MarkRevalidation asks the revalidation job to check the record id. It
// writes revalidate_requested_at only while the record has no open mark, so
// two lookups at once write one mark. It is the only mark write that
// engram serve makes: internal/server never names SetServerFields.
func (s *Store) MarkRevalidation(ctx context.Context, id string) error {
	return s.SetServerFields(ctx, id, RevalidateUnmarkedMatch(),
		map[string]any{RevalidateRequestedAtKey: s.now().Unix()})
}

// ListMarked returns up to limit records, across all owners, that carry an
// open mark, oldest mark first (design D5). It is the scan of the
// revalidation job and returns nothing to a client.
func (s *Store) ListMarked(ctx context.Context, limit int) (out []Memory, err error) {
	ctx, span := tracer.Start(ctx, "store.ListMarked", trace.WithAttributes(attribute.Int("engram.limit", limit)))
	defer span.End()
	start := time.Now()
	defer func() {
		telemetry.RecordStoreOp(ctx, "ListMarked", start, err)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
	}()
	if limit <= 0 {
		return nil, fmt.Errorf("list marked: limit must be positive: %w", ErrInvalidArgument)
	}
	if err := rejectOverMaximum("limit", uint64(limit)); err != nil {
		return nil, err
	}
	f := &qdrant.Filter{Must: []*qdrant.Condition{markedCondition()}}
	pts, err := s.client.Scroll(ctx, &qdrant.ScrollPoints{
		CollectionName: s.collection,
		Filter:         f,
		Limit:          qdrant.PtrOf(uint32(limit)),
		OrderBy:        &qdrant.OrderBy{Key: RevalidateRequestedAtKey, Direction: qdrant.PtrOf(qdrant.Direction_Asc)},
		WithPayload:    qdrant.NewWithPayload(false),
	})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(pts))
	for i, p := range pts {
		ids[i] = p.GetId().GetUuid()
	}
	fetched, err := s.fetchPayloadsByID(ctx, f, s.fullView(), ids)
	if err != nil {
		return nil, err
	}
	out = make([]Memory, 0, len(ids))
	for _, id := range ids {
		if m, ok := fetched[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}
