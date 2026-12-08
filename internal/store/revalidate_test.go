// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qdrant/go-client/qdrant"
)

// revalidateFixture is one collection per subtest, so the cross-owner scan
// of ListMarked sees only the records of that subtest.
type revalidateFixture struct {
	t   *testing.T
	ctx context.Context
	s   *Store
	now *time.Time
	n   int
}

var revalidateCollections atomic.Int64

func newRevalidateFixture(t *testing.T) *revalidateFixture {
	t.Helper()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	f := &revalidateFixture{t: t, ctx: context.Background(), now: &now}
	name := testCollection(fmt.Sprintf("revalidate_%d_%d", time.Now().UnixNano(), revalidateCollections.Add(1)))
	f.s = newTestStore(t, dialTestClient(t), name, WithClock(func() time.Time { return *f.now }))
	if err := f.s.EnsureCollection(f.ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	t.Cleanup(func() { _ = f.s.client.DeleteCollection(context.Background(), name) })
	return f
}

// put stores a discovery owned by "owner" and returns its id.
func (f *revalidateFixture) put(mutate func(*Memory)) string {
	f.t.Helper()
	f.n++
	m := Memory{
		ID: fmt.Sprintf("55555555-5555-4555-8555-%012x", f.n), Content: fmt.Sprintf("note %d", f.n),
		Scope: "discovery:repo:a", Category: "discovery", Kind: "fact", Owner: "owner", CreatedAt: *f.now,
		Citations: []Citation{{Kind: "url", Ref: "https://pkg.go.dev/net/http"}},
	}
	if mutate != nil {
		mutate(&m)
	}
	if err := f.s.Upsert(f.ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		f.t.Fatalf("Upsert: %v", err)
	}
	return m.ID
}

func (f *revalidateFixture) setRaw(id string, payload map[string]*qdrant.Value) {
	f.t.Helper()
	if _, err := f.s.client.SetPayload(f.ctx, &qdrant.SetPayloadPoints{
		CollectionName: f.s.collection, Wait: qdrant.PtrOf(true), Payload: payload,
		PointsSelector: qdrant.NewPointsSelectorIDs([]*qdrant.PointId{qdrant.NewID(id)}),
	}); err != nil {
		f.t.Fatalf("SetPayload: %v", err)
	}
}

func (f *revalidateFixture) mark(id string) *time.Time {
	f.t.Helper()
	got, err := f.s.Get(f.ctx, id)
	if err != nil {
		f.t.Fatalf("Get: %v", err)
	}
	return got.RevalidateRequestedAt
}

func markedAt(t time.Time) func(*Memory) {
	return func(m *Memory) { m.RevalidateRequestedAt = &t }
}

func TestRevalidateStore(t *testing.T) {
	t.Run("ListMarked returns the oldest marks first, up to the limit", func(t *testing.T) {
		f := newRevalidateFixture(t)
		base := *f.now
		newest := f.put(markedAt(base.Add(-time.Minute)))
		oldest := f.put(markedAt(base.Add(-3 * time.Minute)))
		middle := f.put(markedAt(base.Add(-2 * time.Minute)))
		f.put(nil)
		got, err := f.s.ListMarked(f.ctx, 2)
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]string, len(got))
		for i, m := range got {
			ids[i] = m.ID
		}
		if !slices.Equal(ids, []string{oldest, middle}) {
			t.Fatalf("ListMarked(2) = %v, want [%s %s] (newest %s)", ids, oldest, middle, newest)
		}
		if got[0].Citations[0].Ref != "https://pkg.go.dev/net/http" {
			t.Fatalf("ListMarked read no citations: %+v", got[0])
		}
	})

	t.Run("The scan skips a null mark", func(t *testing.T) {
		f := newRevalidateFixture(t)
		id := f.put(nil)
		f.setRaw(id, map[string]*qdrant.Value{RevalidateRequestedAtKey: qdrant.NewValueNull()})
		got, err := f.s.ListMarked(f.ctx, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Fatalf("ListMarked returned %d records for a null mark", len(got))
		}
	})

	t.Run("A write whose match no longer holds writes nothing", func(t *testing.T) {
		f := newRevalidateFixture(t)
		read := f.now.Add(-time.Hour)
		id := f.put(markedAt(read))
		f.setRaw(id, qdrant.NewValueMap(map[string]any{RevalidateRequestedAtKey: f.now.Unix()}))
		if err := f.s.SetServerFields(f.ctx, id, RevalidateReadMatch(read, nil),
			map[string]any{StaleReasonKey: StaleChanged}); err != nil {
			t.Fatal(err)
		}
		if _, ok := rawPayload(f.ctx, t, f.s, id)[StaleReasonKey]; ok {
			t.Fatal("the write landed on a record whose mark moved")
		}
	})

	t.Run("MarkRevalidation does not overwrite an open mark", func(t *testing.T) {
		f := newRevalidateFixture(t)
		first := f.now.Add(-time.Hour)
		id := f.put(markedAt(first))
		if err := f.s.MarkRevalidation(f.ctx, id); err != nil {
			t.Fatal(err)
		}
		if got := f.mark(id); got == nil || !got.Equal(first) {
			t.Fatalf("mark = %v, want %v", got, first)
		}
	})

	t.Run("MarkRevalidation marks a record with a null mark", func(t *testing.T) {
		f := newRevalidateFixture(t)
		id := f.put(nil)
		f.setRaw(id, map[string]*qdrant.Value{RevalidateRequestedAtKey: qdrant.NewValueNull()})
		if err := f.s.MarkRevalidation(f.ctx, id); err != nil {
			t.Fatal(err)
		}
		if got := f.mark(id); got == nil || !got.Equal(*f.now) {
			t.Fatalf("mark = %v, want %v", got, *f.now)
		}
	})

	t.Run("MarkRevalidation marks a record with no mark", func(t *testing.T) {
		f := newRevalidateFixture(t)
		id := f.put(nil)
		if err := f.s.MarkRevalidation(f.ctx, id); err != nil {
			t.Fatal(err)
		}
		if got := f.mark(id); got == nil || !got.Equal(*f.now) {
			t.Fatalf("mark = %v, want %v", got, *f.now)
		}
	})

	t.Run("Update writes no revalidation key to a record without one", func(t *testing.T) {
		f := newRevalidateFixture(t)
		id := f.put(nil)
		cur, err := f.s.FetchForUpdate(f.ctx, id, Authenticated("owner"))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.s.Update(f.ctx, cur, "edited", nil, nil, nil, false, []float32{0.2, 0.3, 0.4}); err != nil {
			t.Fatal(err)
		}
		raw := rawPayload(f.ctx, t, f.s, id)
		for _, k := range []string{RevalidateRequestedAtKey, StaleAtKey, URLPinsKey} {
			if _, ok := raw[k]; ok {
				t.Errorf("Update wrote %q", k)
			}
		}
	})
}
