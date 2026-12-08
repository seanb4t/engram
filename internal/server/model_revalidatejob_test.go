// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
	"github.com/seanb4t/engram/internal/worker"
)

// modelHTMLLimit is the html limit of the model. The scripted source sends
// no validator, so every pin of the model is due after it.
const modelHTMLLimit = 168 * time.Hour

var modelRefs = []string{"https://pkg.go.dev/net/http", "https://pkg.go.dev/net/url"}

// modelPin is the part of a pin that the model predicts.
type modelPin struct {
	hash    string
	checked int64
}

// modelNote is the model of one note: its content keys, its five job keys
// and source_baseline_at. Times are epoch seconds, 0 for absent.
type modelNote struct {
	content, ref, staleReason string
	tags                      []string
	superseded                bool
	pin                       *modelPin
	mark, staleAt, checkedAt  int64
	baseline                  int64
}

func (n modelNote) equal(o modelNote) bool {
	samePin := (n.pin == nil) == (o.pin == nil) && (n.pin == nil || *n.pin == *o.pin)
	return samePin && slices.Equal(n.tags, o.tags) && n.content == o.content && n.ref == o.ref &&
		n.staleReason == o.staleReason && n.superseded == o.superseded && n.mark == o.mark &&
		n.staleAt == o.staleAt && n.checkedAt == o.checkedAt && n.baseline == o.baseline
}

// fetched is one request of the scripted source.
type fetched struct {
	ref, hash string
	at        int64
}

// modelSource answers each request with the current hash of its URL and
// logs the request.
type modelSource struct {
	mu     sync.Mutex
	hashes map[string]string
	clock  *atomic.Int64
	log    []fetched
}

func (s *modelSource) Fetch(_ context.Context, t egress.Target, _ ...egress.GetOption) (fetch.Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := s.hashes[t.URL]
	s.log = append(s.log, fetched{ref: t.URL, hash: h, at: s.clock.Load()})
	return fetch.Page{URL: t.URL, FinalURL: t.URL, Status: 200, Media: egress.MediaHTML, Hash: h, FetchedAt: time.Unix(s.clock.Load(), 0).UTC()}, nil
}

// takeLog returns the requests since the last call.
func (s *modelSource) takeLog() []fetched {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.log
	s.log = nil
	return out
}

// heldWrite is a job write that waits for the model to release it.
type heldWrite struct {
	id      string
	release chan struct{}
}

// heldStore is the job store of the model: it reports what the job read
// and holds each job write until the model releases it.
type heldStore struct {
	*store.Store
	read   chan []store.Memory
	writes chan heldWrite
}

func (h *heldStore) ListMarked(ctx context.Context, limit int) ([]store.Memory, error) {
	ms, err := h.Store.ListMarked(ctx, limit)
	h.read <- ms
	return ms, err
}

func (h *heldStore) SetServerFields(ctx context.Context, id string, m store.Match, f map[string]any) error {
	w := heldWrite{id: id, release: make(chan struct{})}
	h.writes <- w
	<-w.release
	return h.Store.SetServerFields(ctx, id, m, f)
}

// jobRun is a job run in flight: the notes it read, and its held write.
type jobRun struct {
	read    map[string]modelNote
	pending *heldWrite
	done    chan error
}

type revalidateModel struct {
	ctx   context.Context
	d     *deps
	st    *store.Store
	c     caller
	scope string
	clock *atomic.Int64
	src   *modelSource
	hs    *heldStore
	notes map[string]*modelNote
	ids   []string
	job   *jobRun
	seq   int
}

func (m *revalidateModel) now() int64 { return m.clock.Load() }

// advance moves the clock. A step of zero lets an owner write and a new mark
// land in the second of the mark that a job run read.
func (m *revalidateModel) advance(t *rapid.T) {
	step := rapid.SampledFrom([]time.Duration{0, time.Second, time.Hour, 100 * time.Hour, 200 * time.Hour}).Draw(t, "step")
	m.clock.Add(int64(step / time.Second))
}

func (m *revalidateModel) live(t *rapid.T) (string, bool) {
	var ids []string
	for _, id := range m.ids {
		if !m.notes[id].superseded {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return "", false
	}
	return rapid.SampledFrom(ids).Draw(t, "live"), true
}

func (m *revalidateModel) text(kind string) string {
	m.seq++
	return fmt.Sprintf("%s %d", kind, m.seq)
}

func (m *revalidateModel) store(t *rapid.T) {
	m.advance(t)
	ref := rapid.SampledFrom(modelRefs).Draw(t, "ref")
	content := m.text("note")
	id, _, err := m.d.storeDiscovery(m.ctx, m.c, storeDiscoveryArgs{
		Content: content, Kind: "source", Scope: m.scope, Citations: []citationArg{{Kind: "url", Ref: ref}},
	})
	if err != nil {
		t.Fatalf("storeDiscovery: %v", err)
	}
	m.notes[id] = &modelNote{content: content, ref: ref}
	m.ids = append(m.ids, id)
}

func (m *revalidateModel) lookup(t *rapid.T) {
	if len(m.ids) == 0 {
		t.Skip("no note")
	}
	m.advance(t)
	id := rapid.SampledFrom(m.ids).Draw(t, "id")
	if _, err := m.d.getMemory(m.ctx, m.c, idArgs{ID: id}); err != nil {
		t.Fatalf("getMemory: %v", err)
	}
	m.d.revalidateQueue.Wait()
	n := m.notes[id]
	if n.mark == 0 && (n.pin == nil || m.now()-n.pin.checked >= int64(modelHTMLLimit/time.Second)) {
		n.mark = m.now()
	}
}

func (m *revalidateModel) updateContent(t *rapid.T) {
	id, ok := m.live(t)
	if !ok {
		t.Skip("no live note")
	}
	m.advance(t)
	content := m.text("rewrite")
	if _, err := m.d.updateMemory(m.ctx, m.c, updateArgs{ID: id, Content: &content}); err != nil {
		t.Fatalf("updateMemory content: %v", err)
	}
	n := m.notes[id]
	n.content, n.staleAt, n.staleReason, n.pin, n.mark, n.baseline = content, 0, "", nil, 0, m.now()
}

func (m *revalidateModel) updateTags(t *rapid.T) {
	id, ok := m.live(t)
	if !ok {
		t.Skip("no live note")
	}
	m.advance(t)
	tags := []string{m.text("tag")}
	if _, err := m.d.updateMemory(m.ctx, m.c, updateArgs{ID: id, Tags: &tags}); err != nil {
		t.Fatalf("updateMemory tags: %v", err)
	}
	m.notes[id].tags = tags
}

func (m *revalidateModel) supersede(t *rapid.T) {
	id, ok := m.live(t)
	if !ok {
		t.Skip("no live note")
	}
	m.advance(t)
	old := m.notes[id]
	content := m.text("successor")
	next, _, err := m.d.storeDiscovery(m.ctx, m.c, storeDiscoveryArgs{
		Content: content, Kind: "source", Scope: m.scope, Citations: []citationArg{{Kind: "url", Ref: old.ref}}, Supersedes: []string{id},
	})
	if err != nil {
		t.Fatalf("storeDiscovery supersedes: %v", err)
	}
	old.superseded = true
	m.notes[next] = &modelNote{content: content, ref: old.ref}
	m.ids = append(m.ids, next)
}

func (m *revalidateModel) sourceChange(t *rapid.T) {
	ref := rapid.SampledFrom(modelRefs).Draw(t, "ref")
	m.src.mu.Lock()
	m.src.hashes[ref] = m.text("hash")
	m.src.mu.Unlock()
}

// jobRead starts a job run and waits for its read and its first write.
func (m *revalidateModel) jobRead(t *rapid.T) {
	if m.job != nil {
		t.Skip("a job run is in flight")
	}
	m.advance(t)
	run := worker.RevalidateJob(m.hs, m.src, worker.RevalidateSettings{Allow: mustAllowlistOf(t, "pkg.go.dev"), Limits: markLimits, Batch: 10},
		func() time.Time { return time.Unix(m.clock.Load(), 0).UTC() }, nil)
	j := &jobRun{read: map[string]modelNote{}, done: make(chan error, 1)}
	go func() { j.done <- run(m.ctx) }()
	for _, r := range <-m.hs.read {
		j.read[r.ID] = *m.notes[r.ID]
	}
	m.job = j
	m.next(t)
}

// jobWrite releases the held write of the job run, applies it to the model,
// and waits for the next write or the end of the run.
func (m *revalidateModel) jobWrite(t *rapid.T) {
	if m.job == nil || m.job.pending == nil {
		t.Skip("no held job write")
	}
	m.advance(t)
	m.apply(t)
	m.next(t)
}

// next waits for the next held write or the end of the job run.
func (m *revalidateModel) next(t *rapid.T) {
	select {
	case w := <-m.hs.writes:
		m.job.pending = &w
	case err := <-m.job.done:
		if err != nil {
			t.Fatalf("revalidate job: %v", err)
		}
		m.job = nil
	}
}

// apply releases the held write and applies its prediction: the write lands
// only while the note keeps the mark and the baseline that the job read.
func (m *revalidateModel) apply(t *rapid.T) {
	w := m.job.pending
	read, cur := m.job.read[w.id], m.notes[w.id]
	log := m.src.takeLog()
	close(w.release)
	m.job.pending = nil
	if len(log) != 1 || log[0].ref != read.ref {
		t.Fatalf("requests for note %s = %+v, want one request of %s", w.id, log, read.ref)
	}
	f := log[0]
	if cur.mark == 0 || cur.mark != read.mark || cur.baseline != read.baseline {
		return
	}
	reason := ""
	if read.pin != nil && read.pin.hash != f.hash {
		reason = store.StaleChanged
	}
	cur.pin, cur.checkedAt, cur.mark = &modelPin{hash: f.hash, checked: f.at}, f.at, 0
	if reason != "" && read.staleAt == 0 {
		cur.staleAt, cur.staleReason = f.at, reason
	}
}

func epoch(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}

// check compares the store with the model.
func (m *revalidateModel) check(t *rapid.T) {
	for _, id := range m.ids {
		want := m.notes[id]
		got, err := m.st.Get(m.ctx, id)
		if err != nil {
			t.Fatalf("Get %s: %v", id, err)
		}
		var pin *modelPin
		if len(got.URLPins) > 0 {
			if len(got.URLPins) != 1 || got.URLPins[0].Ref != want.ref {
				t.Fatalf("note %s: url_pins %+v, want one pin of %s", id, got.URLPins, want.ref)
			}
			pin = &modelPin{hash: got.URLPins[0].ContentHash, checked: got.URLPins[0].CheckedAt.Unix()}
		}
		g := modelNote{
			content: got.Content, ref: want.ref, staleReason: got.StaleReason, tags: got.Tags, superseded: got.SupersededBy != nil,
			pin: pin, mark: epoch(got.RevalidateRequestedAt), staleAt: epoch(got.StaleAt), checkedAt: epoch(got.RevalidatedAt),
			baseline: epoch(got.SourceBaselineAt),
		}
		if !g.equal(*want) {
			t.Fatalf("note %s:\nstore %+v pin %+v\nmodel %+v pin %+v", id, g, g.pin, *want, want.pin)
		}
		if len(got.Citations) != 1 || got.Citations[0].Ref != want.ref {
			t.Fatalf("note %s: citations %+v, want one of %s", id, got.Citations, want.ref)
		}
	}
}

// drain ends a job run in flight, so that no goroutine outlives the check.
func (m *revalidateModel) drain(t *rapid.T) {
	for m.job != nil {
		if m.job.pending != nil {
			m.apply(t)
		}
		m.next(t)
	}
}

func mustAllowlistOf(t *rapid.T, hosts string) egress.Allowlist {
	allow, err := egress.ParseAllowlist(hosts)
	if err != nil {
		t.Fatal(err)
	}
	return allow
}

// TestModelRevalidateJob is the state machine of design D12 of
// discovery-source-revalidation against the real store, with the real
// revalidation job split at its read and at each write.
func TestModelRevalidateJob(t *testing.T) {
	ctx := context.Background()
	var clock atomic.Int64
	clock.Store(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC).Unix())
	now := func() time.Time { return time.Unix(clock.Load(), 0).UTC() }
	c := storetest.Dial(t, storetest.RecvLimit)
	name := testCollection("model_revalidatejob")
	st := newTestStore(t, c, name, store.WithClock(now))
	if err := st.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(ctx, name) })
	d := &deps{st: st, em: fakeEmbedder{}, now: now, flags: newRevalidateFlags(t, true)}
	d.revalidateRules = revalidateRules{allow: mustAllowlist(t, "pkg.go.dev"), limits: revalidate.Limits{
		MaxAge: 24 * time.Hour, NoValidator: map[string]time.Duration{"html": modelHTMLLimit, "other": 720 * time.Hour},
	}}
	d.revalidateQueue = newIDQueue(1, 64, nil, st.MarkRevalidation)
	d.revalidateQueue.Start(ctx)
	t.Cleanup(func() { d.revalidateQueue.Shutdown(ctx) })
	owner := "model-revalidate-" + uuid.NewString()
	cl := callerForOwner(owner)

	rapid.Check(t, func(t *rapid.T) {
		m := &revalidateModel{
			ctx: ctx, d: d, st: st, c: cl, clock: &clock,
			scope: "discovery:repo:model-revalidate-" + uuid.NewString(),
			src:   &modelSource{hashes: map[string]string{modelRefs[0]: "h0", modelRefs[1]: "h0"}, clock: &clock},
			hs:    &heldStore{Store: st, read: make(chan []store.Memory, 1), writes: make(chan heldWrite, 1)},
			notes: map[string]*modelNote{},
		}
		// ListMarked spans the collection, so each check leaves no record
		// behind for the next one.
		defer func() {
			m.drain(t)
			_ = st.DeleteAll(ctx, m.scope, store.Authenticated(owner))
		}()
		t.Repeat(map[string]func(*rapid.T){
			"store":          m.store,
			"lookup":         m.lookup,
			"update_content": m.updateContent,
			"update_tags":    m.updateTags,
			"supersede":      m.supersede,
			"source_change":  m.sourceChange,
			"job_read":       m.jobRead,
			"job_write":      m.jobWrite,
			"":               m.check,
		})
	})
}
