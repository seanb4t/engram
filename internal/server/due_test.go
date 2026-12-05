// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/protobuf/proto"

	"github.com/seanb4t/engram/internal/shortid"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// dueEnv is a real store and deps on one settable clock. Each subtest uses
// its own owner and scope, so subtests never see each other's records.
type dueEnv struct {
	t     *testing.T
	ctx   context.Context
	d     *deps
	st    *store.Store
	qc    *qdrant.Client
	coll  string
	clock *atomic.Pointer[time.Time]
	owner string
	scope string
}

func newDueHarness(t *testing.T) func(*testing.T) *dueEnv {
	t.Helper()
	clock := &atomic.Pointer[time.Time]{}
	start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	clock.Store(&start)
	now := func() time.Time { return *clock.Load() }
	qc, coll := storetest.Dial(t, storetest.RecvLimit), testCollection("due_tools")
	st := newTestStore(t, qc, coll, store.WithClock(now))
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	d := &deps{st: st, em: fakeEmbedder{}, now: now, dueLead: 24 * time.Hour, summaryMaxChars: 500}
	return func(t *testing.T) *dueEnv {
		s := start
		clock.Store(&s)
		e := &dueEnv{t: t, ctx: context.Background(), d: d, st: st, qc: qc, coll: coll, clock: clock,
			owner: "due-owner-" + uuid.NewString(), scope: "due-test:project:" + uuid.NewString()}
		t.Cleanup(func() { _ = st.DeleteAll(context.Background(), e.scope, store.Authenticated(e.owner)) })
		return e
	}
}

func (e *dueEnv) now() time.Time { return *e.clock.Load() }

func (e *dueEnv) advance(d time.Duration) {
	n := e.now().Add(d)
	e.clock.Store(&n)
}

func (e *dueEnv) me() caller { return caller{Subj: store.Authenticated(e.owner), Actor: e.owner} }

// put stores a record of owner with a window at the given offsets from now.
// A nil offset leaves that bound unset.
func (e *dueEnv) put(owner string, nb, na *time.Duration, tags ...string) store.Memory {
	e.t.Helper()
	sid, err := shortid.New()
	if err != nil {
		e.t.Fatal(err)
	}
	m := store.Memory{
		ID: uuid.NewString(), ShortID: sid, Content: "due fixture", Scope: e.scope, Category: "decision",
		Source: "user-said", Tags: tags, Owner: owner, Actor: owner, CreatedAt: e.now(),
	}
	if nb != nil {
		v := e.now().Add(*nb)
		m.NotBefore = &v
	}
	if na != nil {
		v := e.now().Add(*na)
		m.NotAfter = &v
	}
	if err := e.st.Upsert(e.ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		e.t.Fatalf("Upsert: %v", err)
	}
	if owner != e.owner {
		e.t.Cleanup(func() { _ = e.st.DeleteAll(context.Background(), e.scope, store.Authenticated(owner)) })
	}
	return m
}

func off(d time.Duration) *time.Duration { return &d }

func (e *dueEnv) list(a listDueArgs) []dueRecord {
	e.t.Helper()
	a.Scope = e.scope
	res, err := e.d.listDue(e.ctx, e.me(), a)
	if err != nil {
		e.t.Fatalf("listDue: %v", err)
	}
	return res.Records
}

func (e *dueEnv) mark(action, until string, ids ...string) []archiveResult {
	e.t.Helper()
	rs, err := e.d.markDue(e.ctx, e.me(), markDueArgs{IDs: ids, Action: action, Until: until})
	if err != nil {
		e.t.Fatalf("markDue %s: %v", action, err)
	}
	return rs
}

func (e *dueEnv) get(id string) store.Memory {
	e.t.Helper()
	m, err := e.st.Get(e.ctx, id)
	if err != nil {
		e.t.Fatalf("Get: %v", err)
	}
	return m
}

// raw reads the whole stored payload of one record, with no store logic in
// between.
func (e *dueEnv) raw(id string) map[string]*qdrant.Value {
	e.t.Helper()
	pts, err := e.qc.Get(e.ctx, &qdrant.GetPoints{CollectionName: e.coll, Ids: []*qdrant.PointId{qdrant.NewID(id)}, WithPayload: qdrant.NewWithPayload(true)})
	if err != nil || len(pts) != 1 {
		e.t.Fatalf("GetPoints %s: %v (%d points)", id, err, len(pts))
	}
	return pts[0].GetPayload()
}

func dueOutcomeWords(rs []archiveResult) []string {
	out := make([]string, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Outcome)
	}
	return out
}

func wantOutcomes(t *testing.T, rs []archiveResult, want ...string) {
	t.Helper()
	if got := dueOutcomeWords(rs); !slices.Equal(got, want) {
		t.Fatalf("outcomes = %v, want %v", got, want)
	}
}

func dueByID(rs []dueRecord, id string) (dueRecord, bool) {
	for _, r := range rs {
		if r.ID == id {
			return r, true
		}
	}
	return dueRecord{}, false
}

func dueRFC(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func TestDueTools(t *testing.T) {
	env := newDueHarness(t)

	// Invalid due reads are rejected.
	t.Run("Limit above the maximum", func(t *testing.T) {
		e := env(t)
		_, err := e.d.listDue(e.ctx, e.me(), listDueArgs{Limit: 1001})
		assertEnvelope(t, err, []string{"limit"}, HintOutOfRange)
	})
	t.Run("Unknown kind", func(t *testing.T) {
		e := env(t)
		_, err := e.d.listDue(e.ctx, e.me(), listDueArgs{Kind: "overdue"})
		assertEnvelope(t, err, []string{"kind"}, HintEnum)
	})
	t.Run("Malformed cursor", func(t *testing.T) {
		e := env(t)
		_, err := e.d.listDue(e.ctx, e.me(), listDueArgs{Cursor: "not-a-cursor"})
		assertEnvelope(t, err, []string{"cursor"}, HintFormat)
	})

	// Acknowledge hides a due record until its kind changes.
	t.Run("Acknowledged reminder", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		wantOutcomes(t, e.mark("acknowledge", "", m.ID), "acknowledged")
		if _, ok := dueByID(e.list(listDueArgs{}), m.ID); ok {
			t.Fatal("list_due holds an acknowledged record")
		}
	})
	t.Run("Acknowledged record on request", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		e.mark("acknowledge", "", m.ID)
		r, ok := dueByID(e.list(listDueArgs{IncludeAcknowledged: true}), m.ID)
		if !ok || !r.Acknowledged {
			t.Fatalf("include_acknowledged: found=%v acknowledged=%v", ok, r.Acknowledged)
		}
	})
	t.Run("A new kind shows the record again", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), off(30*time.Hour))
		wantOutcomes(t, e.mark("acknowledge", "", m.ID), "acknowledged")
		e.advance(7 * time.Hour)
		r, ok := dueByID(e.list(listDueArgs{}), m.ID)
		if !ok || r.DueKind != "expiring" || r.Acknowledged {
			t.Fatalf("found=%v kind=%q acknowledged=%v, want expiring and not acknowledged", ok, r.DueKind, r.Acknowledged)
		}
	})

	// Snooze moves the reveal time.
	t.Run("Snooze a reminder for one day", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		e.mark("acknowledge", "", m.ID)
		until := e.now().Add(24 * time.Hour)
		wantOutcomes(t, e.mark("snooze", dueRFC(until), m.ID), "snoozed")
		got := e.get(m.ID)
		if got.NotBefore == nil || !got.NotBefore.Equal(until) {
			t.Fatalf("not_before = %v, want %v", got.NotBefore, until)
		}
		res, err := e.d.searchMemory(e.ctx, e.me(), coreSearchRequest{Query: "due fixture", Scope: e.scope, K: 10})
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(res.Memories, func(r store.Memory) bool { return r.ID == m.ID }) {
			t.Fatal("search_memory returns a snoozed record")
		}
		e.advance(24*time.Hour + time.Second)
		r, ok := dueByID(e.list(listDueArgs{}), m.ID)
		if !ok || r.DueKind != "revealed" || r.Acknowledged {
			t.Fatalf("after the snooze: found=%v kind=%q acknowledged=%v", ok, r.DueKind, r.Acknowledged)
		}
	})
	t.Run("Snooze an expiring handoff", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, nil, off(10*time.Hour), "handoff")
		e.mark("acknowledge", "", m.ID)
		wantOutcomes(t, e.mark("snooze", dueRFC(e.now().Add(2*time.Hour)), m.ID), "snoozed")
		e.advance(2 * time.Hour)
		r, ok := dueByID(e.list(listDueArgs{}), m.ID)
		if !ok || r.DueKind != "expiring" || r.Acknowledged {
			t.Fatalf("found=%v kind=%q acknowledged=%v, want expiring and not acknowledged", ok, r.DueKind, r.Acknowledged)
		}
	})
	t.Run("Snooze up to the expiry", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), off(2*time.Hour))
		wantOutcomes(t, e.mark("snooze", dueRFC(*m.NotAfter), m.ID), "after_expiry")
		if got := e.get(m.ID); !got.NotBefore.Equal(*m.NotBefore) {
			t.Fatalf("not_before changed to %v", got.NotBefore)
		}
	})
	t.Run("Snooze to one second before the expiry", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), off(2*time.Hour))
		wantOutcomes(t, e.mark("snooze", dueRFC(m.NotAfter.Add(-time.Second)), m.ID), "snoozed")
	})
	t.Run("Snooze past the expiry", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), off(2*time.Hour))
		wantOutcomes(t, e.mark("snooze", dueRFC(e.now().Add(3*time.Hour)), m.ID), "after_expiry")
		if got := e.get(m.ID); !got.NotBefore.Equal(*m.NotBefore) {
			t.Fatalf("not_before changed to %v", got.NotBefore)
		}
	})
	t.Run("Snooze a record that is not due yet", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(7*24*time.Hour), nil)
		wantOutcomes(t, e.mark("snooze", dueRFC(e.now().Add(time.Hour)), m.ID), "not_due")
		if got := e.get(m.ID); !got.NotBefore.Equal(*m.NotBefore) {
			t.Fatalf("not_before changed to %v", got.NotBefore)
		}
	})
	t.Run("Snooze an archived record", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		if _, err := e.st.ArchiveAs(e.ctx, m.ID, store.Authenticated(e.owner)); err != nil {
			t.Fatal(err)
		}
		wantOutcomes(t, e.mark("snooze", dueRFC(e.now().Add(time.Hour)), m.ID), "not_due")
		if got := e.get(m.ID); !got.NotBefore.Equal(*m.NotBefore) {
			t.Fatalf("not_before changed to %v", got.NotBefore)
		}
	})
	t.Run("Snooze an expired record", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, nil, off(-time.Hour))
		wantOutcomes(t, e.mark("snooze", dueRFC(e.now().Add(time.Hour)), m.ID), "after_expiry")
	})

	// Only the owner sees a due record.
	t.Run("A shared record shows no due marks to another reader", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		if err := e.st.SetVisibility(e.ctx, m.ID, store.Authenticated(e.owner), true); err != nil {
			t.Fatal(err)
		}
		wantOutcomes(t, e.mark("acknowledge", "", m.ID), "acknowledged")
		wantOutcomes(t, e.mark("done", "", m.ID), "done")
		if got, err := e.d.getMemory(e.ctx, e.me(), idArgs{ID: m.ID}); err != nil || got.DueAckKind == "" || got.DueDoneAt == nil {
			t.Fatalf("the owner reads ack=%q done=%v (%v), want both marks", got.DueAckKind, got.DueDoneAt, err)
		}
		other := caller{Subj: store.Authenticated("due-reader-" + m.ID), Actor: "due-reader"}
		noMarks := func(lane string, r store.Memory) {
			t.Helper()
			if r.DueAckKind != "" || r.DueAckAt != nil || r.DueDoneAt != nil || r.DueNoticedKind != "" || r.DueNoticedAt != nil {
				t.Fatalf("%s shows another reader the due marks: %+v", lane, r)
			}
		}
		got, err := e.d.getMemory(e.ctx, other, idArgs{ID: m.ID})
		if err != nil {
			t.Fatal(err)
		}
		noMarks("get_memory", got)
		list, err := e.d.listMemory(e.ctx, other, coreListRequest{Scope: e.scope, Limit: 10})
		if err != nil || len(list.Memories) != 1 {
			t.Fatalf("list_memory: %v, %d records", err, len(list.Memories))
		}
		noMarks("list_memory", list.Memories[0])
		res, err := e.d.searchMemory(e.ctx, other, coreSearchRequest{Query: "due fixture", Scope: e.scope, K: 10})
		if err != nil || len(res.Memories) != 1 {
			t.Fatalf("search_memory: %v, %d records", err, len(res.Memories))
		}
		noMarks("search_memory", res.Memories[0])
		rel, err := e.d.relatedMemories(e.ctx, other, relatedArgs{ID: m.ID})
		if err != nil {
			t.Fatal(err)
		}
		noMarks("related_memories", rel.Anchor)
	})

	// Done ends the due state.
	t.Run("Done handoff", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, nil, off(-time.Hour), "handoff")
		wantOutcomes(t, e.mark("done", "", m.ID), "done")
		if _, ok := dueByID(e.list(listDueArgs{IncludeAcknowledged: true}), m.ID); ok {
			t.Fatal("list_due holds a done record")
		}
		got, err := e.d.getMemory(e.ctx, e.me(), idArgs{ID: m.ID})
		if err != nil || got.DueDoneAt == nil {
			t.Fatalf("get_memory due_done_at = %v, err = %v", got.DueDoneAt, err)
		}
	})
	t.Run("Done before the reveal", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(24*time.Hour), nil)
		wantOutcomes(t, e.mark("done", "", m.ID), "done")
		e.advance(24*time.Hour + time.Second)
		if _, ok := dueByID(e.list(listDueArgs{IncludeAcknowledged: true}), m.ID); ok {
			t.Fatal("list_due holds a done record")
		}
		res, err := e.d.searchMemory(e.ctx, e.me(), coreSearchRequest{Query: "due fixture", Scope: e.scope, K: 10})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.ContainsFunc(res.Memories, func(r store.Memory) bool { return r.ID == m.ID }) {
			t.Fatal("search_memory does not return a done record after its reveal")
		}
	})

	// mark_due reports one outcome per id.
	t.Run("Mixed batch", func(t *testing.T) {
		e := env(t)
		r1 := e.put(e.owner, off(-time.Minute), nil)
		r2 := e.put(e.owner, nil, nil)
		r3 := e.put("due-other-"+uuid.NewString(), off(-time.Minute), nil)
		rs := e.mark("acknowledge", "", r1.ID, r2.ID, r3.ID)
		wantOutcomes(t, rs, "acknowledged", "not_due", "not_found")
		if rs[2].ID != "" {
			t.Fatalf("not_found row carries id %q", rs[2].ID)
		}
	})
	t.Run("Acknowledge twice", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		e.mark("acknowledge", "", m.ID)
		wantOutcomes(t, e.mark("acknowledge", "", m.ID), "already_acknowledged")
	})
	t.Run("Done twice", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		e.mark("done", "", m.ID)
		wantOutcomes(t, e.mark("done", "", m.ID), "already_done")
	})
	t.Run("A record of another caller does not leak its id", func(t *testing.T) {
		e := env(t)
		m := e.put("due-other-"+uuid.NewString(), off(-time.Minute), nil)
		rs := e.mark("done", "", m.ShortID)
		wantOutcomes(t, rs, "not_found")
		if rs[0].ID != "" || rs[0].Requested != m.ShortID {
			t.Fatalf("row = %+v, want requested=%s and no id", rs[0], m.ShortID)
		}
	})

	// The owner verbs change only their own keys.
	t.Run("Done survives an update", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, nil, off(-time.Hour))
		e.mark("done", "", m.ID)
		before := e.get(m.ID).DueDoneAt
		content, tags := "changed content", []string{"changed"}
		if _, err := e.d.updateMemory(e.ctx, e.me(), updateArgs{ID: m.ID, Content: &content, Tags: &tags}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		if _, ok := dueByID(e.list(listDueArgs{IncludeAcknowledged: true}), m.ID); ok {
			t.Fatal("list_due holds a done record after update_memory")
		}
		if after := e.get(m.ID).DueDoneAt; after == nil || !after.Equal(*before) {
			t.Fatalf("due_done_at = %v, want %v", after, before)
		}
	})
	t.Run("Acknowledge keeps the content", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil, "keep")
		before := e.raw(m.ID)
		e.mark("acknowledge", "", m.ID)
		after := e.raw(m.ID)
		if after["due_ack_kind"].GetStringValue() != "revealed" || after["due_ack_at"] == nil {
			t.Fatalf("ack keys = %v %v", after["due_ack_kind"], after["due_ack_at"])
		}
		delete(after, "due_ack_kind")
		delete(after, "due_ack_at")
		if !maps.EqualFunc(before, after, func(a, b *qdrant.Value) bool { return proto.Equal(a, b) }) {
			t.Fatalf("acknowledge changed another payload key:\nbefore %v\nafter  %v", before, after)
		}
	})

	// Invalid mark_due calls are rejected.
	rejected := []struct {
		name  string
		a     func(e *dueEnv, id string) markDueArgs
		field string
		hint  HintCode
	}{
		{"No ids", func(*dueEnv, string) markDueArgs { return markDueArgs{Action: "done"} }, "ids", HintRequired},
		{"Too many ids", func(*dueEnv, string) markDueArgs {
			ids := make([]string, 1001)
			for i := range ids {
				ids[i] = "id-" + strconv.Itoa(i)
			}
			return markDueArgs{IDs: ids, Action: "done"}
		}, "ids", HintOutOfRange},
		{"Unknown action", func(_ *dueEnv, id string) markDueArgs { return markDueArgs{IDs: []string{id}, Action: "dismiss"} }, "action", HintEnum},
		{"Snooze without a time", func(_ *dueEnv, id string) markDueArgs { return markDueArgs{IDs: []string{id}, Action: "snooze"} }, "until", HintConditionalRequired},
		{"A time on another action", func(e *dueEnv, id string) markDueArgs {
			return markDueArgs{IDs: []string{id}, Action: "done", Until: dueRFC(e.now().Add(time.Hour))}
		}, "until", HintNotApplicable},
		{"A malformed time", func(_ *dueEnv, id string) markDueArgs {
			return markDueArgs{IDs: []string{id}, Action: "snooze", Until: "tomorrow"}
		}, "until", HintFormat},
		{"A time equal to now", func(e *dueEnv, id string) markDueArgs {
			return markDueArgs{IDs: []string{id}, Action: "snooze", Until: dueRFC(e.now())}
		}, "until", HintOrdering},
		{"A time in the past", func(e *dueEnv, id string) markDueArgs {
			return markDueArgs{IDs: []string{id}, Action: "snooze", Until: dueRFC(e.now().Add(-time.Minute))}
		}, "until", HintOrdering},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			e := env(t)
			m := e.put(e.owner, off(-time.Minute), off(48*time.Hour))
			before := e.get(m.ID)
			_, err := e.d.markDue(e.ctx, e.me(), tc.a(e, m.ID))
			assertEnvelope(t, err, []string{tc.field}, tc.hint)
			if after := e.get(m.ID); !equalMemories(before, after) {
				t.Fatalf("a rejected call changed the record:\nbefore %+v\nafter  %+v", before, after)
			}
		})
	}
}

// equalMemories compares two reads of one record, key by key.
func equalMemories(a, b store.Memory) bool {
	return a.Content == b.Content && a.Summary == b.Summary && slices.Equal(a.Tags, b.Tags) &&
		a.Scope == b.Scope && a.Visibility == b.Visibility && a.Owner == b.Owner &&
		eqTime(a.NotBefore, b.NotBefore) && eqTime(a.NotAfter, b.NotAfter) && eqTime(a.ArchivedAt, b.ArchivedAt) &&
		derefStr(a.SupersededBy) == derefStr(b.SupersededBy) && a.DueAckKind == b.DueAckKind && eqTime(a.DueAckAt, b.DueAckAt) &&
		a.DueNoticedKind == b.DueNoticedKind && eqTime(a.DueNoticedAt, b.DueNoticedAt) && eqTime(a.DueDoneAt, b.DueDoneAt)
}

func eqTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func derefStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// TestDiscoveryNeverDue proves on the MCP lane that a discovery with a
// window is never due (discovery-research-notes D19): list_due leaves it
// out, the every-scope read that engram prime counts leaves it out, and
// mark_due answers not_due and changes nothing.
func TestDiscoveryNeverDue(t *testing.T) {
	env := newDueHarness(t)
	putNote := func(e *dueEnv, na time.Duration) store.Memory {
		e.t.Helper()
		m := e.put(e.owner, nil, off(na))
		m.Category, m.Kind = "discovery", "negative"
		if err := e.st.Upsert(e.ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			e.t.Fatalf("Upsert: %v", err)
		}
		return m
	}

	t.Run("An expiring negative note is not due", func(t *testing.T) {
		e := env(t)
		note := putNote(e, time.Hour)
		memo := e.put(e.owner, nil, off(time.Hour))
		recs := e.list(listDueArgs{})
		if _, ok := dueByID(recs, note.ID); ok {
			t.Fatalf("list_due returned discovery %s", note.ID)
		}
		if _, ok := dueByID(recs, memo.ID); !ok {
			t.Fatalf("list_due left out memory %s", memo.ID)
		}
	})

	t.Run("The due count of engram prime leaves a discovery out", func(t *testing.T) {
		e := env(t)
		note := putNote(e, -time.Hour)
		res, err := e.d.listDue(e.ctx, e.me(), listDueArgs{})
		if err != nil {
			t.Fatalf("listDue across every scope: %v", err)
		}
		if _, ok := dueByID(res.Records, note.ID); ok {
			t.Fatalf("the every-scope due read returned discovery %s", note.ID)
		}
	})

	t.Run("mark_due on a discovery", func(t *testing.T) {
		e := env(t)
		note := putNote(e, -time.Hour)
		before := e.raw(note.ID)
		wantOutcomes(t, e.mark("done", "", note.ID), "not_due")
		wantOutcomes(t, e.mark("acknowledge", "", note.ID), "not_due")
		if after := e.raw(note.ID); !maps.EqualFunc(before, after, func(a, b *qdrant.Value) bool { return proto.Equal(a, b) }) {
			t.Fatalf("the note changed:\nbefore %v\nafter  %v", before, after)
		}
	})
}
