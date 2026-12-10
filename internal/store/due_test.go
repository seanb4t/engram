// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"pgregory.net/rapid"
)

func TestEnsureIndexesDueKeys(t *testing.T) {
	st := testStore(t)
	info, err := st.client.GetCollectionInfo(context.Background(), st.collection)
	if err != nil {
		t.Fatal(err)
	}
	schema := info.GetPayloadSchema()
	for key, want := range map[string]qdrant.PayloadSchemaType{
		dueNoticedKindKey: qdrant.PayloadSchemaType_Keyword,
		dueAckKindKey:     qdrant.PayloadSchemaType_Keyword,
		dueDoneAtKey:      qdrant.PayloadSchemaType_Integer,
	} {
		got, ok := schema[key]
		if !ok {
			t.Errorf("%s: no payload index; schema keys: %v", key, schema)
			continue
		}
		if got.GetDataType() != want {
			t.Errorf("%s: index type %v, want %v", key, got.GetDataType(), want)
		}
	}
}

// referenceDueKind is the kind table of the spec "A windowed record becomes
// due in one of three kinds", written out on whole epoch seconds.
func referenceDueKind(nb, na *time.Time, now time.Time, lead time.Duration) (DueKind, bool) {
	n, ahead := now.Unix(), now.Add(lead).Unix()
	nbDone := nb == nil || nb.Unix() <= n
	switch {
	case na != nil && na.Unix() <= n:
		return DueExpired, true
	case na != nil && na.Unix() > n && na.Unix() <= ahead && nbDone:
		return DueExpiring, true
	case nb != nil && nb.Unix() <= n:
		return DueRevealed, true
	}
	return "", false
}

// drawEdge draws an optional instant as now, now + lead or a random point,
// plus an offset that is often 0, -1s or +1s, so each equality edge of the
// kind table is drawn often.
func drawEdge(t *rapid.T, label string, now time.Time, lead time.Duration) *time.Time {
	if !rapid.Bool().Draw(t, label+"_set") {
		return nil
	}
	base := rapid.SampledFrom([]time.Duration{0, lead, time.Duration(rapid.IntRange(-100000, 100000).Draw(t, label+"_far")) * time.Second}).Draw(t, label+"_base")
	off := rapid.SampledFrom([]time.Duration{0, -time.Second, time.Second, -time.Hour, time.Hour}).Draw(t, label+"_off")
	v := now.Add(base + off)
	return &v
}

func TestPropertyDueKind(t *testing.T) {
	var clock atomic.Pointer[time.Time]
	s := newTestStore(t, dialTestClient(t), testCollection("due_kind"), WithClock(func() time.Time { return *clock.Load() }))
	ctx := context.Background()
	if err := s.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	run := time.Now().UnixNano()
	var checks atomic.Uint32
	rapid.Check(t, func(t *rapid.T) {
		n := checks.Add(1)
		now := time.Unix(1_900_000_000+int64(rapid.IntRange(0, 1000).Draw(t, "now_s")), int64(rapid.IntRange(0, 999_999_999).Draw(t, "now_ns"))).UTC()
		clock.Store(&now)
		lead := time.Duration(rapid.IntRange(60, 720*3600).Draw(t, "lead_s")) * time.Second
		nb := drawEdge(t, "not_before", now, lead)
		na := drawEdge(t, "not_after", now, lead)

		wantKind, wantDue := referenceDueKind(nb, na, now, lead)
		gotKind, gotDue := DueKindOf(nb, na, now, lead)
		if gotKind != wantKind || gotDue != wantDue {
			t.Fatalf("DueKindOf(nb=%v, na=%v, now=%v, lead=%v) = %q %v, want %q %v", nb, na, now, lead, gotKind, gotDue, wantKind, wantDue)
		}

		id := fmt.Sprintf("%08x-0000-4000-8000-%012x", uint32(run), n)
		scope := fmt.Sprintf("due-kind:%d", run)
		if err := s.Upsert(ctx, Memory{ID: id, Content: "c", Scope: scope, Owner: "o", CreatedAt: now, NotBefore: nb, NotAfter: na}, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		defer rawDelete(s, id)
		for _, k := range DueKinds {
			cnt, err := s.client.Count(ctx, &qdrant.CountPoints{
				CollectionName: s.collection,
				Filter: &qdrant.Filter{Must: []*qdrant.Condition{
					qdrant.NewHasID(qdrant.NewID(id)), dueWindowCondition(k, now, lead),
				}},
				Exact: qdrant.PtrOf(true),
			})
			if err != nil {
				t.Fatalf("Count: %v", err)
			}
			if want := wantDue && k == wantKind; (cnt == 1) != want {
				t.Fatalf("stored filter for %q matched=%v, want %v (nb=%v, na=%v, now=%v, lead=%v)", k, cnt == 1, want, nb, na, now, lead)
			}
		}
	})
}

// dueFixture writes records on a fixed clock for one subtest. Each subtest
// uses its own owners, so a no-scope read never sees another subtest.
type dueFixture struct {
	t     *testing.T
	ctx   context.Context
	s     *Store
	now   time.Time
	run   int64
	n     int
	owner string
}

func newDueFixture(t *testing.T) (*Store, func(*testing.T) *dueFixture) {
	t.Helper()
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	s := newTestStore(t, dialTestClient(t), testCollection("list_due"), WithClock(func() time.Time { return now }))
	ctx := context.Background()
	if err := s.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	run := time.Now().UnixNano()
	var subtests atomic.Int64
	return s, func(t *testing.T) *dueFixture {
		k := subtests.Add(1)
		return &dueFixture{t: t, ctx: ctx, s: s, now: now, run: run + k<<32, owner: fmt.Sprintf("owner-%d-%d", run, k)}
	}
}

type dueRec struct {
	scope    string
	category string
	anon     bool
	shared   bool
	tags     []string
	nb, na   *time.Duration
}

func at(d time.Duration) *time.Duration { return &d }

func (f *dueFixture) put(r dueRec) string {
	f.t.Helper()
	f.n++
	id := fmt.Sprintf("%08x-%04x-4000-8000-%012x", uint32(f.run), uint16(f.run>>32), f.n)
	m := Memory{
		ID: id, Content: "c " + id, Scope: cmpStr(r.scope, "repo:a"), Category: cmpStr(r.category, "decision"),
		Owner: f.owner, Tags: r.tags, CreatedAt: f.now.Add(time.Duration(f.n) * time.Second),
	}
	if r.shared {
		m.Visibility = visibilityShared
	}
	if r.anon {
		m.Owner = ""
	}
	if r.nb != nil {
		v := f.now.Add(*r.nb)
		m.NotBefore = &v
	}
	if r.na != nil {
		v := f.now.Add(*r.na)
		m.NotAfter = &v
	}
	if err := f.s.Upsert(f.ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		f.t.Fatalf("Upsert: %v", err)
	}
	f.t.Cleanup(func() { rawDelete(f.s, id) })
	return id
}

// rawDelete removes a test record with no authz check.
func rawDelete(s *Store, id string) {
	_, _ = s.client.Delete(context.Background(), &qdrant.DeletePoints{
		CollectionName: s.collection, Wait: qdrant.PtrOf(true),
		Points: qdrant.NewPointsSelectorIDs([]*qdrant.PointId{qdrant.NewID(id)}),
	})
}

func cmpStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func (f *dueFixture) list(subj Subject, scope string, opts DueListOptions) []DueItem {
	f.t.Helper()
	items, _, err := f.s.ListDue(f.ctx, scope, subj, 24*time.Hour, opts)
	if err != nil {
		f.t.Fatalf("ListDue: %v", err)
	}
	return items
}

func dueIDs(items []DueItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Memory.ID)
	}
	slices.Sort(out)
	return out
}

func wantDueIDs(t *testing.T, items []DueItem, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := dueIDs(items); !slices.Equal(got, want) {
		t.Fatalf("due ids = %v, want %v", got, want)
	}
}

func onlyItem(t *testing.T, items []DueItem, id string) DueItem {
	t.Helper()
	wantDueIDs(t, items, id)
	return items[0]
}

func TestListDue(t *testing.T) {
	_, fixture := newDueFixture(t)
	me := func(f *dueFixture) Subject { return Authenticated(f.owner) }

	// A windowed record becomes due in one of three kinds.
	t.Run("A reminder comes due", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{nb: at(-time.Minute)})
		it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id)
		if it.Kind != DueRevealed || !it.DueAt.Equal(f.now.Add(-time.Minute)) {
			t.Fatalf("kind=%q due_at=%v", it.Kind, it.DueAt)
		}
	})
	t.Run("A handoff nears its expiry", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{tags: []string{"handoff"}, na: at(10 * time.Hour)})
		it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id)
		if it.Kind != DueExpiring || !it.DueAt.Equal(f.now.Add(10*time.Hour)) {
			t.Fatalf("kind=%q due_at=%v", it.Kind, it.DueAt)
		}
	})
	t.Run("A handoff passed its expiry", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{na: at(-time.Hour)})
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {
			t.Fatalf("kind=%q", it.Kind)
		}
	})
	t.Run("The lead boundary is inclusive", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{na: at(24 * time.Hour)})
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpiring {
			t.Fatalf("kind=%q", it.Kind)
		}
	})
	t.Run("The expiry instant is expired", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{na: at(0)})
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {
			t.Fatalf("kind=%q", it.Kind)
		}
	})
	t.Run("The reveal instant is revealed", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{nb: at(0)})
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueRevealed {
			t.Fatalf("kind=%q", it.Kind)
		}
	})
	t.Run("A pending record is not due", func(t *testing.T) {
		f := fixture(t)
		f.put(dueRec{nb: at(time.Hour), na: at(2 * time.Hour)})
		wantDueIDs(t, f.list(me(f), "", DueListOptions{}))
	})
	t.Run("A record with no window is never due", func(t *testing.T) {
		f := fixture(t)
		f.put(dueRec{})
		wantDueIDs(t, f.list(me(f), "", DueListOptions{}))
	})

	// Only the owner sees a due record.
	t.Run("Another caller's shared record", func(t *testing.T) {
		f := fixture(t)
		f.put(dueRec{shared: true, nb: at(-time.Minute)})
		wantDueIDs(t, f.list(Authenticated(f.owner+"-b"), "", DueListOptions{}))
	})
	t.Run("Another caller's private record", func(t *testing.T) {
		f := fixture(t)
		f.put(dueRec{nb: at(-time.Minute)})
		wantDueIDs(t, f.list(Authenticated(f.owner+"-b"), "", DueListOptions{}))
	})
	t.Run("An anonymous caller", func(t *testing.T) {
		f := fixture(t)
		// The anonymous bucket is shared by every subtest of the
		// collection, so the check is on the records of this subtest.
		mine := f.put(dueRec{anon: true, nb: at(-time.Minute)})
		other := f.put(dueRec{shared: true, nb: at(-time.Minute)})
		private := f.put(dueRec{nb: at(-time.Minute)})
		got := dueIDs(f.list(Anonymous(), "", DueListOptions{Limit: MaxRecallLimit}))
		if !slices.Contains(got, mine) || slices.Contains(got, other) || slices.Contains(got, private) {
			t.Fatalf("anonymous due ids = %v, want %s and neither %s nor %s", got, mine, other, private)
		}
	})

	// The due read follows each derived state.
	t.Run("Archived record", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{nb: at(-time.Minute)})
		if _, err := f.s.ArchiveAs(f.ctx, id, me(f)); err != nil {
			t.Fatal(err)
		}
		wantDueIDs(t, f.list(me(f), "", DueListOptions{}))
	})
	t.Run("Superseded record", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{nb: at(-time.Minute)})
		f.n++
		nid := fmt.Sprintf("%08x-%04x-4000-8000-%012x", uint32(f.run), uint16(f.run>>32), f.n)
		t.Cleanup(func() { rawDelete(f.s, nid) })
		nm := Memory{ID: nid, Content: "fix", Scope: "repo:a", Category: "decision", Owner: f.owner, CreatedAt: f.now}
		if err := f.s.Supersede(f.ctx, nm, []float32{0.1, 0.2, 0.3}, []string{id}, me(f)); err != nil {
			t.Fatal(err)
		}
		wantDueIDs(t, f.list(me(f), "", DueListOptions{}))
	})
	t.Run("Expired record", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{nb: at(-2 * time.Hour), na: at(-time.Hour)})
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {
			t.Fatalf("kind=%q", it.Kind)
		}
	})

	// The due read spans the caller's scopes.
	t.Run("Due records in two scopes", func(t *testing.T) {
		f := fixture(t)
		a := f.put(dueRec{scope: "repo:a", nb: at(-time.Minute)})
		b := f.put(dueRec{scope: "repo:b", nb: at(-time.Minute)})
		items := f.list(me(f), "", DueListOptions{})
		wantDueIDs(t, items, a, b)
		for _, it := range items {
			if want := map[string]string{a: "repo:a", b: "repo:b"}[it.Memory.ID]; it.Memory.Scope != want {
				t.Fatalf("%s scope=%q, want %q", it.Memory.ID, it.Memory.Scope, want)
			}
		}
	})
	t.Run("One scope", func(t *testing.T) {
		f := fixture(t)
		a := f.put(dueRec{scope: "repo:a", nb: at(-time.Minute)})
		f.put(dueRec{scope: "repo:b", nb: at(-time.Minute)})
		wantDueIDs(t, f.list(me(f), "repo:a", DueListOptions{}), a)
	})
	t.Run("Handoffs only", func(t *testing.T) {
		f := fixture(t)
		h := f.put(dueRec{tags: []string{"handoff"}, nb: at(-time.Minute)})
		f.put(dueRec{nb: at(-time.Minute)})
		wantDueIDs(t, f.list(me(f), "", DueListOptions{Tags: []string{"handoff"}}), h)
	})
	t.Run("One kind", func(t *testing.T) {
		f := fixture(t)
		e := f.put(dueRec{na: at(-time.Hour)})
		f.put(dueRec{nb: at(-time.Minute)})
		wantDueIDs(t, f.list(me(f), "", DueListOptions{Kind: DueExpired}), e)
	})
	t.Run("Paging", func(t *testing.T) {
		f := fixture(t)
		want := make([]string, 0, 25)
		for range 25 {
			want = append(want, f.put(dueRec{nb: at(-time.Minute)}))
		}
		first, next, err := f.s.ListDue(f.ctx, "", me(f), 24*time.Hour, DueListOptions{Limit: 20})
		if err != nil || len(first) != 20 || next == "" {
			t.Fatalf("page 1: %d items, next=%q, err=%v", len(first), next, err)
		}
		second, last, err := f.s.ListDue(f.ctx, "", me(f), 24*time.Hour, DueListOptions{Limit: 20, Cursor: next})
		if err != nil || last != "" {
			t.Fatalf("page 2: next=%q, err=%v", last, err)
		}
		wantDueIDs(t, append(first, second...), want...)
	})
	t.Run("Noticed time", func(t *testing.T) {
		f := fixture(t)
		id := f.put(dueRec{nb: at(-time.Minute)})
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.NoticedAt != nil {
			t.Fatalf("noticed_at before the job: %v", it.NoticedAt)
		}
		if err := f.s.SetServerFields(f.ctx, id, DueUnnoticedMatch(DueRevealed, f.now, 24*time.Hour), map[string]any{
			dueNoticedKindKey: string(DueRevealed), dueNoticedAtKey: f.now.Unix(),
		}); err != nil {
			t.Fatal(err)
		}
		if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.NoticedAt == nil || !it.NoticedAt.Equal(f.now) {
			t.Fatalf("noticed_at = %v, want %v", it.NoticedAt, f.now)
		}
	})
	t.Run("An unknown kind is rejected", func(t *testing.T) {
		f := fixture(t)
		if _, _, err := f.s.ListDue(f.ctx, "", me(f), time.Hour, DueListOptions{Kind: "overdue"}); err == nil {
			t.Fatal("ListDue with kind overdue = nil error")
		}
	})
}

func TestMarkDueSnoozeFailure(t *testing.T) {
	s, fixture := newDueFixture(t)

	// A failed snooze keeps no old mark.
	t.Run("The move of the reveal time fails", func(t *testing.T) {
		f := fixture(t)
		subj := Authenticated(f.owner)
		id := f.put(dueRec{nb: at(-time.Minute)})
		if out, err := s.MarkDue(f.ctx, id, subj, DueAcknowledge, time.Time{}, 24*time.Hour); err != nil || out != DueOutcomeAcknowledged {
			t.Fatalf("acknowledge: %q, %v", out, err)
		}
		injected := errors.New("injected SetPayload failure")
		s.setPayloadKeys = func(context.Context, []string, map[string]any) error { return injected }
		t.Cleanup(func() { s.setPayloadKeys = nil })

		out, err := s.MarkDue(f.ctx, id, subj, DueSnooze, f.now.Add(time.Hour), 24*time.Hour)
		if !errors.Is(err, injected) || out != "" {
			t.Fatalf("snooze = %q, %v, want no outcome and the injected error", out, err)
		}
		got, err := s.Get(f.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.DueAckKind != "" || got.DueAckAt != nil || got.DueNoticedKind != "" || got.DueNoticedAt != nil {
			t.Fatalf("marks kept: ack=%q/%v noticed=%q/%v", got.DueAckKind, got.DueAckAt, got.DueNoticedKind, got.DueNoticedAt)
		}
		if !got.NotBefore.Equal(f.now.Add(-time.Minute)) {
			t.Fatalf("not_before = %v, want the old reveal time", got.NotBefore)
		}
	})
}

func TestStoreServerFieldKeys(t *testing.T) {
	s, fixture := newDueFixture(t)
	f := fixture(t)
	id := f.put(dueRec{nb: at(-time.Minute), na: at(48 * time.Hour), tags: []string{"handoff"}})
	before, err := s.Get(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	// The record matches the stamp clause, so only the key check stops a
	// write.
	match := DueUnnoticedMatch(DueRevealed, f.now, time.Hour)
	unchanged := func(t *testing.T) {
		t.Helper()
		if after, _ := s.Get(f.ctx, id); !reflect.DeepEqual(before, after) {
			t.Fatalf("record changed:\nbefore %+v\nafter  %+v", before, after)
		}
	}
	for _, key := range []string{
		"content", "summary", "tags", "owner", "scope", "visibility", "not_before", "not_after",
		"archived_at", "superseded_by", "due_ack_kind", "due_ack_at", "due_done_at",
	} {
		t.Run(key, func(t *testing.T) {
			if err := s.SetServerFields(f.ctx, id, match, map[string]any{key: "x"}); !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("SetServerFields(%s) = %v, want ErrInvalidArgument", key, err)
			}
			unchanged(t)
		})
	}
	t.Run("a server key with another key", func(t *testing.T) {
		err := s.SetServerFields(f.ctx, id, match, map[string]any{DueNoticedKindKey: "revealed", "content": "x"})
		if !errors.Is(err, ErrInvalidArgument) {
			t.Fatalf("SetServerFields = %v, want ErrInvalidArgument", err)
		}
		unchanged(t)
	})
}

func TestDueMarksSurviveStaleUpdate(t *testing.T) {
	s, fixture := newDueFixture(t)
	const lead = 24 * time.Hour
	// update applies a content edit from a snapshot read before the marks.
	update := func(f *dueFixture, cur Memory) Memory {
		f.t.Helper()
		if err := s.Update(f.ctx, cur, "edited", nil, nil, nil, false, []float32{0.2, 0.3, 0.4}); err != nil {
			f.t.Fatalf("Update: %v", err)
		}
		got, err := s.Get(f.ctx, cur.ID)
		if err != nil || got.Content != "edited" {
			f.t.Fatalf("Get: %v, content %q", err, got.Content)
		}
		return got
	}

	t.Run("Acknowledge and done survive", func(t *testing.T) {
		f := fixture(t)
		subj := Authenticated(f.owner)
		id := f.put(dueRec{nb: at(-time.Minute)})
		cur, err := s.FetchForUpdate(f.ctx, id, subj)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range []DueAction{DueAcknowledge, DueDone} {
			if _, err := s.MarkDue(f.ctx, id, subj, a, time.Time{}, lead); err != nil {
				t.Fatalf("%s: %v", a, err)
			}
		}
		got := update(f, cur)
		if got.DueAckKind != string(DueRevealed) || got.DueAckAt == nil || got.DueDoneAt == nil {
			t.Fatalf("marks lost: ack=%q/%v done=%v", got.DueAckKind, got.DueAckAt, got.DueDoneAt)
		}
	})
	t.Run("A snoozed reveal time survives", func(t *testing.T) {
		f := fixture(t)
		subj := Authenticated(f.owner)
		id := f.put(dueRec{nb: at(-time.Minute)})
		cur, err := s.FetchForUpdate(f.ctx, id, subj)
		if err != nil {
			t.Fatal(err)
		}
		until := f.now.Add(time.Hour)
		if _, err := s.MarkDue(f.ctx, id, subj, DueSnooze, until, lead); err != nil {
			t.Fatal(err)
		}
		if got := update(f, cur); got.NotBefore == nil || !got.NotBefore.Equal(until) {
			t.Fatalf("not_before = %v, want %v", got.NotBefore, until)
		}
	})
}

// TestDiscoveryNeverDue proves that a discovery with a window is never due
// (discovery-research-notes D19): the due read, the due job's scan and
// MarkDue all leave it out, on a fixed clock.
func TestDiscoveryNeverDue(t *testing.T) {
	_, fixture := newDueFixture(t)
	const lead = 24 * time.Hour

	t.Run("An expiring negative note is not due", func(t *testing.T) {
		f := fixture(t)
		note := f.put(dueRec{scope: "discovery:repo:a", category: "discovery", na: at(time.Hour)})
		memo := f.put(dueRec{na: at(time.Hour)})
		subj := Authenticated(f.owner)
		wantDueIDs(t, f.list(subj, "", DueListOptions{}), memo)
		wantDueIDs(t, f.list(subj, "discovery:repo:a", DueListOptions{}))
		if items := f.list(subj, "", DueListOptions{}); slices.Contains(dueIDs(items), note) {
			t.Fatalf("list_due returned discovery %s", note)
		}
	})

	t.Run("An expired negative note is not due", func(t *testing.T) {
		f := fixture(t)
		note := f.put(dueRec{scope: "discovery:repo:a", category: "discovery", na: at(-time.Hour)})
		var scanned []string
		if err := f.s.ScanDueUnnoticed(f.ctx, f.now, lead, func(c DueCandidate) error {
			scanned = append(scanned, c.ID)
			return nil
		}); err != nil {
			t.Fatalf("ScanDueUnnoticed: %v", err)
		}
		if slices.Contains(scanned, note) {
			t.Fatalf("the due scan returned discovery %s", note)
		}
		if err := f.s.SetServerFields(f.ctx, note, DueUnnoticedMatch(DueExpired, f.now, lead),
			map[string]any{dueNoticedKindKey: string(DueExpired), dueNoticedAtKey: f.now.Unix()}); err != nil {
			t.Fatalf("SetServerFields: %v", err)
		}
		got, err := f.s.Get(f.ctx, note)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if got.DueNoticedKind != "" {
			t.Fatalf("due_noticed_kind = %q, want none", got.DueNoticedKind)
		}
		wantDueIDs(t, f.list(Authenticated(f.owner), "", DueListOptions{}))
	})

	t.Run("mark_due on a discovery", func(t *testing.T) {
		f := fixture(t)
		note := f.put(dueRec{scope: "discovery:repo:a", category: "discovery", na: at(-time.Hour)})
		subj := Authenticated(f.owner)
		before, err := f.s.Get(f.ctx, note)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		for _, action := range []DueAction{DueAcknowledge, DueDone, DueSnooze} {
			out, err := f.s.MarkDue(f.ctx, note, subj, action, f.now.Add(time.Hour), lead)
			if err != nil {
				t.Fatalf("MarkDue %s: %v", action, err)
			}
			if out != DueOutcomeNotDue {
				t.Fatalf("MarkDue %s = %q, want %q", action, out, DueOutcomeNotDue)
			}
		}
		after, err := f.s.Get(f.ctx, note)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if !reflect.DeepEqual(before, after) {
			t.Fatalf("the note changed:\nbefore %+v\nafter  %+v", before, after)
		}
	})
}
