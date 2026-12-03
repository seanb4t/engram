// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/telemetry"
)

// dueEnv is one store on its own collection, with a clock that the test
// moves.
type dueEnv struct {
	t     *testing.T
	st    *store.Store
	clock atomic.Pointer[time.Time]
	lead  time.Duration
}

func newDueEnv(t *testing.T) *dueEnv {
	t.Helper()
	e := &dueEnv{t: t, lead: time.Hour}
	start := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	e.clock.Store(&start)
	e.st = freshStore(t, e.now)
	return e
}

func (e *dueEnv) now() time.Time { return *e.clock.Load() }

func (e *dueEnv) advance(d time.Duration) {
	n := e.now().Add(d)
	e.clock.Store(&n)
}

// put stores a record of owner with the window [nb, na), each an offset
// from now, or no bound when nil.
func (e *dueEnv) put(owner string, nb, na *time.Duration, tags ...string) string {
	e.t.Helper()
	m := store.Memory{
		ID: uuid.NewString(), Content: "c", Scope: "repo:a", Category: "decision", Source: "user-said",
		Owner: owner, Actor: owner, CreatedAt: e.now(), Tags: tags,
	}
	if nb != nil {
		v := e.now().Add(*nb)
		m.NotBefore = &v
	}
	if na != nil {
		v := e.now().Add(*na)
		m.NotAfter = &v
	}
	if err := e.st.Upsert(context.Background(), m, []float32{0.1, 0.2, 0.3}); err != nil {
		e.t.Fatalf("Upsert: %v", err)
	}
	return m.ID
}

func (e *dueEnv) get(id string) store.Memory {
	e.t.Helper()
	m, err := e.st.Get(context.Background(), id)
	if err != nil {
		e.t.Fatalf("Get %s: %v", id, err)
	}
	return m
}

// job returns the due job over js, with the clock of the env.
func (e *dueEnv) job(js DueStore) func(context.Context) error {
	return DueJob(js, e.lead, time.Minute, e.now, nil)
}

func (e *dueEnv) run(js DueStore) {
	e.t.Helper()
	if err := e.job(js)(context.Background()); err != nil {
		e.t.Fatalf("due job: %v", err)
	}
}

func dur(d time.Duration) *time.Duration { return &d }

func TestDueJob(t *testing.T) {
	ctx := context.Background()

	t.Run("Noticed within one interval", func(t *testing.T) {
		e := newDueEnv(t)
		id := e.put("alice", dur(30*time.Second), nil)
		notBefore := *e.get(id).NotBefore
		fc := clockwork.NewFakeClockAt(e.now())
		done := make(chan error, 10)
		due := DueJob(e.st, e.lead, time.Minute, fc.Now, nil)
		w, err := New([]Job{{Name: "due", Interval: time.Minute, Flag: flags.WorkerDue, Run: func(ctx context.Context) error {
			err := due(ctx)
			done <- err
			return err
		}}}, Options{Clock: fc, Flags: flagOn(true)})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		if err := <-done; err != nil {
			t.Fatalf("first run: %v", err)
		}
		if got := e.get(id).DueNoticedKind; got != "" {
			t.Fatalf("before not_before: due_noticed_kind = %q, want none", got)
		}
		if err := tickUntil(t, fc, time.Minute, done); err != nil {
			t.Fatalf("second run: %v", err)
		}
		m := e.get(id)
		if m.DueNoticedKind != string(store.DueRevealed) {
			t.Fatalf("due_noticed_kind = %q, want revealed", m.DueNoticedKind)
		}
		if m.DueNoticedAt == nil || m.DueNoticedAt.Before(notBefore) {
			t.Fatalf("due_noticed_at = %v, want at or after not_before %v", m.DueNoticedAt, notBefore)
		}
	})

	t.Run("A second run writes nothing", func(t *testing.T) {
		e := newDueEnv(t)
		e.put("alice", dur(-time.Minute), nil)
		e.put("bob", nil, dur(-time.Minute))
		e.put("", dur(-time.Hour), dur(30*time.Minute))
		e.put("alice", nil, nil)
		first := &countingStore{DueStore: e.st}
		e.run(first)
		if got := first.stamps.Load(); got != 3 {
			t.Fatalf("first run stamped %d records, want 3", got)
		}
		e.advance(time.Second)
		second := &countingStore{DueStore: e.st}
		e.run(second)
		if got := second.stamps.Load(); got != 0 {
			t.Fatalf("second run stamped %d records, want 0", got)
		}
	})

	t.Run("A new kind is noticed", func(t *testing.T) {
		e := newDueEnv(t)
		id := e.put("alice", dur(-time.Minute), dur(2*time.Hour))
		e.run(e.st)
		if got := e.get(id).DueNoticedKind; got != string(store.DueRevealed) {
			t.Fatalf("due_noticed_kind = %q, want revealed", got)
		}
		e.advance(90 * time.Minute)
		e.run(e.st)
		if got := e.get(id).DueNoticedKind; got != string(store.DueExpiring) {
			t.Fatalf("due_noticed_kind = %q, want expiring", got)
		}
	})

	t.Run("An acknowledged record is still noticed", func(t *testing.T) {
		e := newDueEnv(t)
		id := e.put("alice", dur(-time.Minute), dur(30*time.Minute))
		out, err := e.st.MarkDue(ctx, id, store.Authenticated("alice"), store.DueAcknowledge, time.Time{}, e.lead)
		if err != nil || out != store.DueOutcomeAcknowledged {
			t.Fatalf("acknowledge = %q, %v", out, err)
		}
		e.run(e.st)
		m := e.get(id)
		if m.DueNoticedKind != string(store.DueExpiring) || m.DueAckKind != string(store.DueExpiring) {
			t.Fatalf("noticed %q, acknowledged %q, want expiring and expiring", m.DueNoticedKind, m.DueAckKind)
		}
	})

	t.Run("A done, archived or superseded record gets no stamp", func(t *testing.T) {
		e := newDueEnv(t)
		doneID := e.put("alice", dur(-time.Minute), nil)
		if out, err := e.st.MarkDue(ctx, doneID, store.Authenticated("alice"), store.DueDone, time.Time{}, e.lead); err != nil || out != store.DueOutcomeDone {
			t.Fatalf("done = %q, %v", out, err)
		}
		archivedID := e.put("alice", dur(-time.Minute), nil)
		if _, err := e.st.ArchiveAs(ctx, archivedID, store.Authenticated("alice")); err != nil {
			t.Fatal(err)
		}
		supersededID := e.put("alice", dur(-time.Minute), nil)
		fix := store.Memory{ID: uuid.NewString(), Content: "fix", Scope: "repo:a", Category: "decision", Source: "user-said",
			Owner: "alice", Actor: "alice", CreatedAt: e.now()}
		if err := e.st.Supersede(ctx, fix, []float32{0.1, 0.2, 0.3}, []string{supersededID}, store.Authenticated("alice")); err != nil {
			t.Fatal(err)
		}
		e.run(e.st)
		for _, id := range []string{doneID, archivedID, supersededID, fix.ID} {
			if m := e.get(id); m.DueNoticedKind != "" || m.DueNoticedAt != nil {
				t.Fatalf("%s: due_noticed_kind = %q, want no stamp", id, m.DueNoticedKind)
			}
		}
	})

	t.Run("A snooze between the scan and the stamp writes nothing", func(t *testing.T) {
		e := newDueEnv(t)
		id := e.put("alice", dur(-time.Minute), nil)
		race := &countingStore{DueStore: e.st, beforeStamp: func(id string) {
			out, err := e.st.MarkDue(ctx, id, store.Authenticated("alice"), store.DueSnooze, e.now().Add(time.Hour), e.lead)
			if err != nil || out != store.DueOutcomeSnoozed {
				t.Errorf("snooze = %q, %v", out, err)
			}
		}}
		e.run(race)
		if race.stamps.Load() != 1 {
			t.Fatalf("stamps = %d, want 1 attempt", race.stamps.Load())
		}
		if m := e.get(id); m.DueNoticedKind != "" || m.DueNoticedAt != nil {
			t.Fatalf("due_noticed_kind = %q after the snooze, want no stamp", m.DueNoticedKind)
		}
	})

	t.Run("An expired handoff is neither pruned nor archived", func(t *testing.T) {
		e := newDueEnv(t)
		id := e.put("alice", nil, dur(-time.Minute), "handoff")
		e.run(e.st)
		m := e.get(id)
		if m.ArchivedAt != nil || m.SupersededBy != nil {
			t.Fatalf("archived_at %v, superseded_by %v, want neither", m.ArchivedAt, m.SupersededBy)
		}
		if m.DueNoticedKind != string(store.DueExpired) {
			t.Fatalf("due_noticed_kind = %q, want expired", m.DueNoticedKind)
		}
	})
}

func TestDueJobBudget(t *testing.T) {
	t.Run("The run uses its budget", func(t *testing.T) {
		// The store answers the deadline with an error that does not wrap
		// context.DeadlineExceeded, as a gRPC status error does.
		st := budgetStore{}
		due := DueJob(st, time.Hour, time.Nanosecond, time.Now, nil)
		if err := due(context.Background()); err != nil {
			t.Fatalf("run = %v, want nil: the run used its budget", err)
		}
	})
	t.Run("A store error inside the budget fails the run", func(t *testing.T) {
		st := budgetStore{err: errors.New("connection refused")}
		due := DueJob(st, time.Hour, time.Hour, time.Now, nil)
		if err := due(context.Background()); err == nil {
			t.Fatal("run = nil, want the store error")
		}
	})
}

// budgetStore is a DueStore whose scan waits for the end of its context and
// then fails, or fails at once with err.
type budgetStore struct{ err error }

func (b budgetStore) ScanDueUnnoticed(ctx context.Context, _ time.Time, _ time.Duration, _ func(store.DueCandidate) error) error {
	if b.err != nil {
		return b.err
	}
	<-ctx.Done()
	return errors.New("rpc error: code = DeadlineExceeded desc = context deadline exceeded")
}

func (budgetStore) SetServerFields(context.Context, string, store.Match, map[string]any) error {
	return nil
}

func TestWorkerDueFlag(t *testing.T) {
	t.Run("The flag is off by default", func(t *testing.T) {
		client, err := flags.New(context.Background(), flags.Declared, flags.Options{})
		if err != nil {
			t.Fatal(err)
		}
		fc := clockwork.NewFakeClock()
		fake := &countingStore{}
		ran := make(chan struct{}, 10)
		due := DueJob(fake, time.Hour, time.Minute, fc.Now, nil)
		job := Job{Name: "due", Interval: time.Minute, Flag: flags.WorkerDue, Run: func(ctx context.Context) error {
			defer func() { ran <- struct{}{} }()
			return due(ctx)
		}}
		reader := sdkmetric.NewManualReader()
		m := telemetry.NewWorkerMetrics(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter("test"))
		w, err := New([]Job{job}, Options{Clock: fc, Flags: observedFlags{client, ran}, Metrics: m})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		<-ran
		for range 2 {
			tickUntil(t, fc, time.Minute, ran)
		}
		if got := fake.scans.Load(); got != 0 {
			t.Fatalf("store scans with the flag off = %d, want 0", got)
		}
		if got := runOutcomes(t, reader); got[OutcomeDisabled] < 3 || len(got) != 1 {
			t.Fatalf("run outcomes = %v, want only disabled, at least 3", got)
		}
	})

	t.Run("The flag turns off while the worker runs", func(t *testing.T) {
		fc := clockwork.NewFakeClock()
		fake := &countingStore{}
		flag := &switchFlag{}
		flag.on.Store(true)
		ran := make(chan struct{}, 10)
		due := DueJob(fake, time.Hour, time.Minute, fc.Now, nil)
		job := Job{Name: "due", Interval: time.Minute, Flag: flags.WorkerDue, Run: func(ctx context.Context) error {
			defer func() { ran <- struct{}{} }()
			return due(ctx)
		}}
		w, err := New([]Job{job}, Options{Clock: fc, Flags: observedFlags{flag, ran}})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		<-ran
		if got := fake.scans.Load(); got != 1 {
			t.Fatalf("scans with the flag on = %d, want 1", got)
		}
		flag.on.Store(false)
		tickUntil(t, fc, time.Minute, ran)
		tickUntil(t, fc, time.Minute, ran)
		if got := fake.scans.Load(); got != 1 {
			t.Fatalf("scans after the flag turned off = %d, want 1", got)
		}
	})
}

// observedFlags reports each read that resolves to off on ran: that run
// ends at the read.
type observedFlags struct {
	FlagReader
	ran chan<- struct{}
}

func (o observedFlags) Bool(ctx context.Context, f flags.BoolFlag, ec flags.Context) bool {
	v := o.FlagReader.Bool(ctx, f, ec)
	if !v {
		o.ran <- struct{}{}
	}
	return v
}

// runOutcomes sums engram.worker.job.runs by outcome.
func runOutcomes(t *testing.T, reader *sdkmetric.ManualReader) map[string]int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect: %v", err)
	}
	out := map[string]int64{}
	for _, sm := range rm.ScopeMetrics {
		for _, mt := range sm.Metrics {
			sum, ok := mt.Data.(metricdata.Sum[int64])
			if mt.Name != "engram.worker.job.runs" || !ok {
				continue
			}
			for _, dp := range sum.DataPoints {
				v, _ := dp.Attributes.Value("outcome")
				out[v.AsString()] += dp.Value
			}
		}
	}
	return out
}

// TestDiscoveryNeverDue proves that the due job never stamps a discovery,
// whatever its window (discovery-research-notes D19).
func TestDiscoveryNeverDue(t *testing.T) {
	t.Run("An expired negative note is not due", func(t *testing.T) {
		e := newDueEnv(t)
		v := e.now().Add(-time.Minute)
		note := store.Memory{
			ID: uuid.NewString(), Content: "searched, not found", Scope: "discovery:repo:a",
			Category: "discovery", Kind: "negative", Source: "agent-inferred",
			Owner: "alice", Actor: "alice", CreatedAt: e.now().Add(-time.Hour), NotAfter: &v,
		}
		if err := e.st.Upsert(context.Background(), note, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		memo := e.put("alice", nil, dur(-time.Minute))
		counting := &countingStore{DueStore: e.st}
		e.run(counting)
		if got := counting.stamps.Load(); got != 1 {
			t.Fatalf("the due job stamped %d records, want 1 (the memory only)", got)
		}
		if got := e.get(note.ID).DueNoticedKind; got != "" {
			t.Fatalf("discovery due_noticed_kind = %q, want none", got)
		}
		if got := e.get(memo).DueNoticedKind; got != string(store.DueExpired) {
			t.Fatalf("memory due_noticed_kind = %q, want expired", got)
		}
	})
}
