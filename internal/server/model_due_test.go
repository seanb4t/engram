// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// dueModelRecord is what the due contract says about one record.
type dueModelRecord struct {
	owner      string
	shared     bool
	content    string
	tags       []string
	notBefore  *time.Time
	notAfter   *time.Time
	archived   bool
	superseded bool
	ackKind    string
	done       bool
}

// kind derives the due kind from the spec's kind table at now, never from
// the last action.
func (r *dueModelRecord) kind(now time.Time, lead time.Duration) (string, bool) {
	n, ahead := now.Unix(), now.Add(lead).Unix()
	switch {
	case r.notAfter != nil && r.notAfter.Unix() <= n:
		return "expired", true
	case r.notAfter != nil && r.notAfter.Unix() <= ahead && (r.notBefore == nil || r.notBefore.Unix() <= n):
		return "expiring", true
	case r.notBefore != nil && r.notBefore.Unix() <= n:
		return "revealed", true
	}
	return "", false
}

func (r *dueModelRecord) dueNow(now time.Time, lead time.Duration) (string, bool) {
	if r.archived || r.superseded || r.done {
		return "", false
	}
	return r.kind(now, lead)
}

type dueModel struct {
	ctx     context.Context
	d       *deps
	st      *store.Store
	qc      *qdrant.Client
	coll    string
	clock   *atomic.Pointer[time.Time]
	scope   string
	lead    time.Duration
	records map[string]*dueModelRecord
	order   []string
	// callers are one authenticated owner and the anonymous bucket.
	callers []string
}

func (m *dueModel) now() time.Time { return *m.clock.Load() }

func (m *dueModel) caller(owner string) caller {
	if owner == "" {
		return caller{Subj: store.Anonymous()}
	}
	return caller{Subj: store.Authenticated(owner), Actor: owner}
}

func (m *dueModel) offset(t *rapid.T, label string) *time.Time {
	v := m.now().Add(time.Duration(rapid.IntRange(-7200, 10800).Draw(t, label)) * time.Second)
	return &v
}

func (m *dueModel) put(t *rapid.T, nb, na *time.Time) string {
	owner := rapid.SampledFrom(m.callers).Draw(t, "owner")
	id := uuid.NewString()
	r := &dueModelRecord{owner: owner, shared: rapid.Bool().Draw(t, "shared"), content: "c " + id, notBefore: nb, notAfter: na}
	mem := store.Memory{ID: id, Content: r.content, Scope: m.scope, Category: "decision", Source: "user-said",
		Owner: owner, Actor: owner, CreatedAt: m.now(), NotBefore: nb, NotAfter: na}
	if r.shared {
		mem.Visibility = "shared"
	}
	if err := m.st.Upsert(m.ctx, mem, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	m.records[id] = r
	m.order = append(m.order, id)
	return id
}

func (m *dueModel) pick(t *rapid.T) (string, *dueModelRecord, bool) {
	if len(m.order) == 0 {
		return "", nil, false
	}
	id := rapid.SampledFrom(m.order).Draw(t, "id")
	return id, m.records[id], true
}

// mark calls mark_due as a drawn caller, checks the outcome against the
// model and checks that the call wrote only the keys of its outcome.
func (m *dueModel) mark(t *rapid.T, action string, until time.Time, want func(r *dueModelRecord) string) {
	id, r, ok := m.pick(t)
	if !ok {
		t.Skip("no record")
	}
	who := rapid.SampledFrom(m.callers).Draw(t, "caller")
	a := markDueArgs{IDs: []string{id}, Action: action}
	if action == "snooze" {
		a.Until = until.UTC().Format(time.RFC3339)
	}
	before := m.raw(t, id)
	rs, err := m.d.markDue(m.ctx, m.caller(who), a)
	if err != nil {
		t.Fatalf("markDue %s: %v", action, err)
	}
	m.checkWriteSet(t, id, rs[0].Outcome, before)
	expect := "not_found"
	if r.owner == who {
		expect = want(r)
	}
	if rs[0].Outcome != expect {
		t.Fatalf("%s on %s by %q: outcome %q, want %q (record %+v, now %v)", action, id, who, rs[0].Outcome, expect, *r, m.now())
	}
}

// raw reads the stored payload of id.
func (m *dueModel) raw(t *rapid.T, id string) map[string]*qdrant.Value {
	pts, err := m.qc.Get(m.ctx, &qdrant.GetPoints{CollectionName: m.coll, Ids: []*qdrant.PointId{qdrant.NewID(id)}, WithPayload: qdrant.NewWithPayload(true)})
	if err != nil || len(pts) != 1 {
		t.Fatalf("GetPoints %s: %v (%d points)", id, err, len(pts))
	}
	return pts[0].GetPayload()
}

// dueWriteSets holds the payload keys that each mark_due outcome may write
// or delete (design invariant I6). Every other outcome writes nothing.
var dueWriteSets = map[string][]string{
	string(store.DueOutcomeAcknowledged): {"due_ack_kind", "due_ack_at"},
	string(store.DueOutcomeDone):         {"due_done_at"},
	string(store.DueOutcomeSnoozed):      {"not_before", "due_ack_kind", "due_ack_at", store.DueNoticedKindKey, store.DueNoticedAtKey},
}

// checkWriteSet compares every payload key outside the write set of the
// outcome before and after one mark_due call.
func (m *dueModel) checkWriteSet(t *rapid.T, id, outcome string, before map[string]*qdrant.Value) {
	after := m.raw(t, id)
	for _, k := range dueWriteSets[outcome] {
		delete(before, k)
		delete(after, k)
	}
	if !maps.EqualFunc(before, after, func(a, b *qdrant.Value) bool { return proto.Equal(a, b) }) {
		t.Fatalf("mark_due %s on %s wrote outside its keys:\nbefore %v\nafter  %v", outcome, id, before, after)
	}
}

func (m *dueModel) actions() map[string]func(*rapid.T) {
	return map[string]func(*rapid.T){
		"store": func(t *rapid.T) { m.put(t, nil, nil) },
		"schedule": func(t *rapid.T) {
			var nb, na *time.Time
			if rapid.Bool().Draw(t, "has_not_before") {
				nb = m.offset(t, "not_before")
			}
			if nb == nil || rapid.Bool().Draw(t, "has_not_after") {
				na = m.offset(t, "not_after")
				if nb != nil && !nb.Before(*na) {
					v := nb.Add(time.Duration(rapid.IntRange(1, 7200).Draw(t, "gap")) * time.Second)
					na = &v
				}
			}
			m.put(t, nb, na)
		},
		"archive": func(t *rapid.T) {
			id, r, ok := m.pick(t)
			if !ok {
				t.Skip("no record")
			}
			if _, err := m.st.ArchiveAs(m.ctx, id, m.caller(r.owner).Subj); err != nil {
				t.Fatalf("ArchiveAs: %v", err)
			}
			r.archived = true
		},
		"supersede": func(t *rapid.T) {
			id, r, ok := m.pick(t)
			if !ok || r.superseded {
				t.Skip("no live record")
			}
			nid := uuid.NewString()
			nm := store.Memory{ID: nid, Content: "fix " + nid, Scope: m.scope, Category: "decision", Source: "user-said",
				Owner: r.owner, Actor: r.owner, CreatedAt: m.now()}
			if err := m.st.Supersede(m.ctx, nm, []float32{0.1, 0.2, 0.3}, []string{id}, m.caller(r.owner).Subj); err != nil {
				t.Fatalf("Supersede: %v", err)
			}
			r.superseded = true
			m.records[nid] = &dueModelRecord{owner: r.owner, content: nm.Content}
			m.order = append(m.order, nid)
		},
		"update": func(t *rapid.T) {
			id, r, ok := m.pick(t)
			if !ok {
				t.Skip("no record")
			}
			content := "u " + uuid.NewString()
			tags := []string{rapid.SampledFrom([]string{"a", "b", "handoff"}).Draw(t, "tag")}
			if _, err := m.d.updateMemory(m.ctx, m.caller(r.owner), updateArgs{ID: id, Content: &content, Tags: &tags}); err != nil {
				t.Fatalf("updateMemory: %v", err)
			}
			r.content, r.tags = content, tags
		},
		"acknowledge": func(t *rapid.T) {
			m.mark(t, "acknowledge", time.Time{}, func(r *dueModelRecord) string {
				k, due := r.dueNow(m.now(), m.lead)
				switch {
				case !due:
					return "not_due"
				case r.ackKind == k:
					return "already_acknowledged"
				}
				r.ackKind = k
				return "acknowledged"
			})
		},
		"snooze": func(t *rapid.T) {
			until := m.now().Add(time.Duration(rapid.IntRange(1, 10800).Draw(t, "until")) * time.Second)
			m.mark(t, "snooze", until, func(r *dueModelRecord) string {
				_, due := r.dueNow(m.now(), m.lead)
				switch {
				case !due:
					return "not_due"
				case r.notAfter != nil && until.Unix() >= r.notAfter.Unix():
					return "after_expiry"
				}
				r.notBefore, r.ackKind = &until, ""
				return "snoozed"
			})
		},
		"done": func(t *rapid.T) {
			m.mark(t, "done", time.Time{}, func(r *dueModelRecord) string {
				switch {
				case r.notBefore == nil && r.notAfter == nil:
					return "not_due"
				case r.done:
					return "already_done"
				}
				r.done = true
				return "done"
			})
		},
		"advance_clock": func(t *rapid.T) {
			n := m.now().Add(time.Duration(rapid.IntRange(1, 7200).Draw(t, "advance")) * time.Second)
			m.clock.Store(&n)
		},
		"": m.check,
	}
}

// check compares each caller's due list with the model, then every key of
// every record with the model.
func (m *dueModel) check(t *rapid.T) {
	now := m.now()
	for _, who := range m.callers {
		var want []string
		for id, r := range m.records {
			if k, due := r.dueNow(now, m.lead); due && r.owner == who && r.ackKind != k {
				want = append(want, id)
			}
		}
		res, err := m.d.listDue(m.ctx, m.caller(who), listDueArgs{Scope: m.scope, Limit: 1000})
		if err != nil {
			t.Fatalf("listDue: %v", err)
		}
		got := make([]string, 0, len(res.Records))
		for _, r := range res.Records {
			got = append(got, r.ID)
			if k, _ := m.records[r.ID].kind(now, m.lead); r.DueKind != k {
				t.Fatalf("%s: due_kind %q, want %q", r.ID, r.DueKind, k)
			}
		}
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("due list of %q at %v = %v, want %v", who, now, got, want)
		}
	}
	for id, r := range m.records {
		g, err := m.st.Get(m.ctx, id)
		if err != nil {
			t.Fatalf("Get %s: %v", id, err)
		}
		if g.Content != r.content || !slices.Equal(g.Tags, r.tags) || g.Scope != m.scope || g.Owner != r.owner ||
			(g.Visibility == "shared") != r.shared || !eqTime(g.NotBefore, r.notBefore) || !eqTime(g.NotAfter, r.notAfter) ||
			(g.ArchivedAt != nil) != r.archived || (g.SupersededBy != nil) != r.superseded ||
			g.DueAckKind != r.ackKind || (g.DueDoneAt != nil) != r.done {
			t.Fatalf("record %s = %+v, model %+v", id, g, *r)
		}
	}
}

func TestModelDue(t *testing.T) {
	clock := &atomic.Pointer[time.Time]{}
	now := func() time.Time { return *clock.Load() }
	qc := storetest.Dial(t, storetest.RecvLimit)
	coll := testCollection("model_due")
	st := newTestStore(t, qc, coll, store.WithClock(now))
	ctx := context.Background()
	if err := st.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	const lead = time.Hour
	d := &deps{st: st, em: fakeEmbedder{}, now: now, dueLead: lead, summaryMaxChars: 500}
	run := time.Now().UnixNano()
	var checks atomic.Uint32
	rapid.Check(t, func(t *rapid.T) {
		start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
		clock.Store(&start)
		m := &dueModel{
			ctx: ctx, d: d, st: st, qc: qc, coll: coll, clock: clock, lead: lead,
			scope:   fmt.Sprintf("model-due:%d:%d", run, checks.Add(1)),
			records: map[string]*dueModelRecord{}, callers: []string{"alice", ""},
		}
		defer func() {
			for _, who := range m.callers {
				_ = st.DeleteAll(ctx, m.scope, m.caller(who).Subj)
			}
		}()
		t.Repeat(m.actions())
	})
}
