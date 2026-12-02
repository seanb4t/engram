// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// jobModelRecord is what the due contract says about one record.
type jobModelRecord struct {
	owner      string
	notBefore  *time.Time
	notAfter   *time.Time
	archived   bool
	superseded bool
	ackKind    string
	done       bool
	noticed    string
	noticedAt  int64
}

// kind derives the due kind from the kind table at now, never from the
// last action.
func (r *jobModelRecord) kind(now time.Time, lead time.Duration) string {
	n, ahead := now.Unix(), now.Add(lead).Unix()
	switch {
	case r.notAfter != nil && r.notAfter.Unix() <= n:
		return "expired"
	case r.notAfter != nil && r.notAfter.Unix() <= ahead && (r.notBefore == nil || r.notBefore.Unix() <= n):
		return "expiring"
	case r.notBefore != nil && r.notBefore.Unix() <= n:
		return "revealed"
	}
	return ""
}

type jobModel struct {
	ctx     context.Context
	c       *qdrant.Client
	coll    string
	st      *store.Store
	clock   *atomic.Pointer[time.Time]
	lead    time.Duration
	scope   string
	owners  []string
	records map[string]*jobModelRecord
	order   []string
}

func (m *jobModel) now() time.Time { return *m.clock.Load() }

func subject(owner string) store.Subject {
	if owner == "" {
		return store.Anonymous()
	}
	return store.Authenticated(owner)
}

func (m *jobModel) offset(t *rapid.T, label string) *time.Time {
	v := m.now().Add(time.Duration(rapid.IntRange(-7200, 10800).Draw(t, label)) * time.Second)
	return &v
}

func (m *jobModel) put(t *rapid.T, owner string, nb, na *time.Time) string {
	id := uuid.NewString()
	mem := store.Memory{ID: id, Content: "c " + id, Summary: "s", Scope: m.scope, Category: "decision", Source: "user-said",
		Tags: []string{"handoff"}, Owner: owner, Actor: owner, CreatedAt: m.now(), NotBefore: nb, NotAfter: na}
	if err := m.st.Upsert(m.ctx, mem, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	m.records[id] = &jobModelRecord{owner: owner, notBefore: nb, notAfter: na}
	m.order = append(m.order, id)
	return id
}

func (m *jobModel) pick(t *rapid.T) (string, *jobModelRecord) {
	if len(m.order) == 0 {
		t.Skip("no record")
	}
	id := rapid.SampledFrom(m.order).Draw(t, "id")
	return id, m.records[id]
}

func (m *jobModel) mark(t *rapid.T, action store.DueAction, until time.Time) (*jobModelRecord, store.DueOutcome) {
	id, r := m.pick(t)
	out, err := m.st.MarkDue(m.ctx, id, subject(r.owner), action, until, m.lead)
	if err != nil {
		t.Fatalf("MarkDue %s: %v", action, err)
	}
	return r, out
}

// snapshot reads every record of the model.
func (m *jobModel) snapshot(t *rapid.T) map[string]store.Memory {
	out := make(map[string]store.Memory, len(m.records))
	for id := range m.records {
		g, err := m.st.Get(m.ctx, id)
		if err != nil {
			t.Fatalf("Get %s: %v", id, err)
		}
		out[id] = g
	}
	return out
}

// count is the number of points in the scope of this check, whatever their
// state.
func (m *jobModel) count(t *rapid.T) uint64 {
	n, err := m.c.Count(m.ctx, &qdrant.CountPoints{
		CollectionName: m.coll,
		Filter:         &qdrant.Filter{Must: []*qdrant.Condition{qdrant.NewMatch("scope", m.scope)}},
		Exact:          qdrant.PtrOf(true),
	})
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	return n
}

// runJob runs the due job, then runs it again. It checks that the second
// run writes nothing, and that neither run changes a key outside the
// allowlist or the set of records.
func (m *jobModel) runJob(t *rapid.T) {
	before := m.snapshot(t)
	n := m.count(t)
	job := DueJob(NewDueJobStore(m.st), m.lead, time.Minute, m.now, nil)
	if err := job(m.ctx); err != nil {
		t.Fatalf("due job: %v", err)
	}
	now := m.now()
	for _, r := range m.records {
		if r.archived || r.superseded || r.done {
			continue
		}
		if k := r.kind(now, m.lead); k != "" && r.noticed != k {
			r.noticed, r.noticedAt = k, now.Unix()
		}
	}
	repeat := &countingStore{JobStore: m.st}
	if err := DueJob(NewDueJobStore(repeat), m.lead, time.Minute, m.now, nil)(m.ctx); err != nil {
		t.Fatalf("repeat due job: %v", err)
	}
	if got := repeat.stamps.Load(); got != 0 {
		t.Fatalf("a repeat run stamped %d records, want 0", got)
	}
	after := m.snapshot(t)
	for id, b := range before {
		a := after[id]
		b.DueNoticedKind, b.DueNoticedAt, a.DueNoticedKind, a.DueNoticedAt = "", nil, "", nil
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("record %s changed outside the allowlist:\nbefore %+v\nafter  %+v", id, b, a)
		}
	}
	if got := m.count(t); got != n {
		t.Fatalf("points in scope = %d after the job, want %d", got, n)
	}
}

func (m *jobModel) actions() map[string]func(*rapid.T) {
	return map[string]func(*rapid.T){
		"store": func(t *rapid.T) { m.put(t, rapid.SampledFrom(m.owners).Draw(t, "owner"), nil, nil) },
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
			m.put(t, rapid.SampledFrom(m.owners).Draw(t, "owner"), nb, na)
		},
		"archive": func(t *rapid.T) {
			id, r := m.pick(t)
			if _, err := m.st.ArchiveAs(m.ctx, id, subject(r.owner)); err != nil {
				t.Fatalf("ArchiveAs: %v", err)
			}
			r.archived = true
		},
		"supersede": func(t *rapid.T) {
			id, r := m.pick(t)
			if r.superseded {
				t.Skip("already superseded")
			}
			nid := uuid.NewString()
			nm := store.Memory{ID: nid, Content: "fix " + nid, Scope: m.scope, Category: "decision", Source: "user-said",
				Owner: r.owner, Actor: r.owner, CreatedAt: m.now()}
			if err := m.st.Supersede(m.ctx, nm, []float32{0.1, 0.2, 0.3}, []string{id}, subject(r.owner)); err != nil {
				t.Fatalf("Supersede: %v", err)
			}
			r.superseded = true
			m.records[nid] = &jobModelRecord{owner: r.owner}
			m.order = append(m.order, nid)
		},
		"acknowledge": func(t *rapid.T) {
			if r, out := m.mark(t, store.DueAcknowledge, time.Time{}); out == store.DueOutcomeAcknowledged {
				r.ackKind = r.kind(m.now(), m.lead)
			}
		},
		"snooze": func(t *rapid.T) {
			until := m.now().Add(time.Duration(rapid.IntRange(1, 10800).Draw(t, "until")) * time.Second)
			if r, out := m.mark(t, store.DueSnooze, until); out == store.DueOutcomeSnoozed {
				u := time.Unix(until.Unix(), 0).UTC()
				r.notBefore, r.ackKind, r.noticed, r.noticedAt = &u, "", "", 0
			}
		},
		"done": func(t *rapid.T) {
			if r, out := m.mark(t, store.DueDone, time.Time{}); out == store.DueOutcomeDone {
				r.done = true
			}
		},
		"advance_clock": func(t *rapid.T) {
			n := m.now().Add(time.Duration(rapid.IntRange(1, 7200).Draw(t, "advance")) * time.Second)
			m.clock.Store(&n)
		},
		"run_due_job": m.runJob,
		"":            m.check,
	}
}

// check compares the marks of every record with the model.
func (m *jobModel) check(t *rapid.T) {
	for id, r := range m.records {
		g, err := m.st.Get(m.ctx, id)
		if err != nil {
			t.Fatalf("Get %s: %v", id, err)
		}
		var at int64
		if g.DueNoticedAt != nil {
			at = g.DueNoticedAt.Unix()
		}
		if g.DueNoticedKind != r.noticed || at != r.noticedAt || g.DueAckKind != r.ackKind ||
			(g.ArchivedAt != nil) != r.archived || (g.SupersededBy != nil) != r.superseded || (g.DueDoneAt != nil) != r.done {
			t.Fatalf("record %s = %+v, model %+v (now %v)", id, g, *r, m.now())
		}
	}
}

// runJobModel runs the due job model against one collection. extra adds
// steps to the model of each check.
func runJobModel(t *testing.T, name string, extra func(*jobModel) map[string]func(*rapid.T)) {
	clock := &atomic.Pointer[time.Time]{}
	now := func() time.Time { return *clock.Load() }
	c := storetest.Dial(t, storetest.RecvLimit)
	coll := testCollection(name)
	st := newTestStore(t, c, coll, store.WithClock(now))
	ctx := context.Background()
	if err := st.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), coll) })
	run := time.Now().UnixNano()
	var checks atomic.Uint32
	rapid.Check(t, func(t *rapid.T) {
		start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
		clock.Store(&start)
		m := &jobModel{
			ctx: ctx, c: c, coll: coll, st: st, clock: clock, lead: time.Hour,
			scope:   fmt.Sprintf("model-job:%d:%d", run, checks.Add(1)),
			owners:  []string{"alice", "bob", ""},
			records: map[string]*jobModelRecord{},
		}
		actions := m.actions()
		if extra != nil {
			for k, f := range extra(m) {
				actions[k] = f
			}
		}
		t.Repeat(actions)
	})
}

func TestModelDueJob(t *testing.T) {
	runJobModel(t, "model_due_job", nil)
}

// payloadKeys are the payload keys of a record, from the memory-record
// reference.
var payloadKeys = []string{
	"content", "summary", "summary_source", "scope", "repo", "workspace", "worktree", "base_dir", "source",
	"category", "tags", "actor", "owner", "visibility", "created_at", "short_id", "schema_version",
	"not_before", "not_after", "archived_at", "superseded_by", "supersedes", "kind", "citations",
	"due_ack_kind", "due_ack_at", "due_done_at", store.DueNoticedKindKey, store.DueNoticedAtKey,
}

// TestModelWorkerJobLimit adds a step that sends the due job store a write
// of drawn keys. A write with any key outside the allowlist must fail and
// change nothing, and each run of the job must keep every other key.
func TestModelWorkerJobLimit(t *testing.T) {
	runJobModel(t, "model_job_limit", func(m *jobModel) map[string]func(*rapid.T) {
		return map[string]func(*rapid.T){"forbidden_write": m.forbiddenWrite}
	})
}

// forbiddenWrite sends the due job store a write of drawn keys with at
// least one key outside the allowlist. The write must fail and change
// nothing.
func (m *jobModel) forbiddenWrite(t *rapid.T) {
	id, _ := m.pick(t)
	keys := rapid.SliceOfNDistinct(rapid.SampledFrom(payloadKeys), 1, 4, rapid.ID[string]).Draw(t, "keys")
	fields := map[string]any{}
	allowed := true
	for _, k := range keys {
		fields[k] = "x"
		allowed = allowed && (k == store.DueNoticedKindKey || k == store.DueNoticedAtKey)
	}
	if allowed {
		t.Skip("only allowed keys")
	}
	before := m.snapshot(t)[id]
	err := NewDueJobStore(m.st).SetServerFields(m.ctx, id, store.DueUnnoticedMatch(store.DueRevealed, m.now(), m.lead), fields)
	if !errors.Is(err, ErrKeyNotAllowed) {
		t.Fatalf("SetServerFields(%v) = %v, want ErrKeyNotAllowed", keys, err)
	}
	if after := m.snapshot(t)[id]; !reflect.DeepEqual(after, before) {
		t.Fatalf("record %s changed:\nbefore %+v\nafter  %+v", id, before, after)
	}
}
