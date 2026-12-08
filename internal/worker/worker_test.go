// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
	"github.com/qdrant/go-client/qdrant"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
	"github.com/seanb4t/engram/internal/telemetry"
)

const testCollectionPrefix = "worker_"

func testCollection(name string) string { return testCollectionPrefix + name }

// newTestStore is the prefix-enforcing construction seam for every test
// store of this package.
func newTestStore(t testing.TB, c *qdrant.Client, name string, opts ...store.Option) *store.Store {
	t.Helper()
	if !strings.HasPrefix(name, testCollectionPrefix) {
		t.Fatalf("collection name %q does not carry this package's prefix %q", name, testCollectionPrefix)
	}
	return store.New(c, name, opts...)
}

func TestMain(m *testing.M) { os.Exit(storetest.Run(m)) }

// freshStore builds a store on its own collection, so a cross-owner scan
// sees only the records of one test.
func freshStore(t *testing.T, now func() time.Time) *store.Store {
	t.Helper()
	c := storetest.Dial(t, storetest.RecvLimit)
	name := testCollection(strings.ReplaceAll(uuid.NewString(), "-", ""))
	st := newTestStore(t, c, name, store.WithClock(now))
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), name) })
	return st
}

type flagOn bool

func (f flagOn) Bool(context.Context, flags.BoolFlag, flags.Context) bool { return bool(f) }

// switchFlag is a flag client whose value the test turns.
type switchFlag struct{ on atomic.Bool }

func (f *switchFlag) Bool(context.Context, flags.BoolFlag, flags.Context) bool { return f.on.Load() }

// countingStore counts the calls of a DueStore and can fail the next scan.
type countingStore struct {
	DueStore
	scans, stamps atomic.Int32
	failNext      atomic.Bool
	beforeStamp   func(id string)
}

func (c *countingStore) ScanDueUnnoticed(ctx context.Context, now time.Time, lead time.Duration, fn func(store.DueCandidate) error) error {
	c.scans.Add(1)
	if c.failNext.CompareAndSwap(true, false) {
		return errors.New("connection refused")
	}
	if c.DueStore == nil {
		return nil
	}
	return c.DueStore.ScanDueUnnoticed(ctx, now, lead, fn)
}

func (c *countingStore) SetServerFields(ctx context.Context, id string, match store.Match, fields map[string]any) error {
	c.stamps.Add(1)
	if c.beforeStamp != nil {
		c.beforeStamp(id)
	}
	return c.DueStore.SetServerFields(ctx, id, match, fields)
}

// syncBuffer is a log sink that the worker goroutines write to.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// tick waits until the scheduler holds its next timer, then moves the
// clock past it.
func tick(t *testing.T, fc *clockwork.FakeClock, d time.Duration) {
	t.Helper()
	if err := fc.BlockUntilContext(t.Context(), 1); err != nil {
		t.Fatalf("scheduler timer: %v", err)
	}
	fc.Advance(d)
}

// tickUntil ticks until ch receives. gocron frees the singleton slot of a
// job only after its task returns, so the first tick after a run can still
// fall inside it and be skipped.
func tickUntil[T any](t *testing.T, fc *clockwork.FakeClock, d time.Duration, ch <-chan T) T {
	t.Helper()
	for i := 0; ; i++ {
		select {
		case v := <-ch:
			return v
		default:
		}
		if i == 1000 {
			t.Fatal("no run after 1000 ticks")
		}
		tick(t, fc, d)
		runtime.Gosched()
	}
}

// raise sets most to n when n is larger.
func raise(most *atomic.Int32, n int32) {
	for m := most.Load(); n > m; m = most.Load() {
		if most.CompareAndSwap(m, n) {
			return
		}
	}
}

func TestWorkerScheduler(t *testing.T) {
	t.Run("A slow run skips a tick", func(t *testing.T) {
		fc := clockwork.NewFakeClock()
		started := make(chan struct{}, 10)
		release := make(chan struct{})
		var inFlight, most, runs atomic.Int32
		job := Job{Name: "due", Interval: 10 * time.Second, Flag: flags.WorkerDue, Run: func(ctx context.Context) error {
			n := inFlight.Add(1)
			defer inFlight.Add(-1)
			raise(&most, n)
			runs.Add(1)
			started <- struct{}{}
			select {
			case <-release:
			case <-ctx.Done():
			}
			return nil
		}}
		w, err := New([]Job{job}, Options{Clock: fc, Flags: flagOn(true)})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		<-started
		// The run takes 25 seconds: the ticks at 10s and 20s fall inside it.
		tick(t, fc, 10*time.Second)
		tick(t, fc, 10*time.Second)
		tick(t, fc, 5*time.Second)
		if got := runs.Load(); got != 1 {
			t.Fatalf("runs during the slow run = %d, want 1", got)
		}
		release <- struct{}{}
		tickUntil(t, fc, 10*time.Second, started)
		release <- struct{}{}
		if got := most.Load(); got != 1 {
			t.Fatalf("most runs in progress at once = %d, want 1", got)
		}
	})

	t.Run("The store is down for one run", func(t *testing.T) {
		e := newDueEnv(t)
		id := e.put("o", dur(-time.Minute), nil)
		fc := clockwork.NewFakeClock()
		fake := &countingStore{DueStore: e.st}
		fake.failNext.Store(true)
		logs := &syncBuffer{}
		reader := sdkmetric.NewManualReader()
		m := telemetry.NewWorkerMetrics(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter("test"))
		done := make(chan error, 10)
		due := DueJob(fake, e.lead, time.Minute, e.now, m)
		job := Job{Name: "due", Interval: time.Minute, Flag: flags.WorkerDue, Run: func(ctx context.Context) error {
			err := due(ctx)
			done <- err
			return err
		}}
		w, err := New([]Job{job}, Options{Clock: fc, Flags: flagOn(true), Metrics: m, Logger: slog.New(slog.NewTextHandler(logs, nil))})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		if err := <-done; err == nil {
			t.Fatal("first run: want the store error")
		}
		if got := e.get(id).DueNoticedKind; got != "" {
			t.Fatalf("after the failed run due_noticed_kind = %q, want none", got)
		}
		if err := tickUntil(t, fc, time.Minute, done); err != nil {
			t.Fatalf("second run: %v", err)
		}
		if got := e.get(id).DueNoticedKind; got != "revealed" {
			t.Fatalf("after the next run due_noticed_kind = %q, want revealed", got)
		}
		// A run is counted once it returns, so the third run proves the
		// count of the second.
		if err := tickUntil(t, fc, time.Minute, done); err != nil {
			t.Fatalf("third run: %v", err)
		}
		if got := runOutcomes(t, reader); got[OutcomeError] != 1 || got[OutcomeOK] < 1 {
			t.Fatalf("run outcomes = %v, want one error and at least one ok", got)
		}
		if out := logs.String(); !strings.Contains(out, "worker job run failed") || !strings.Contains(out, "job=due") {
			t.Fatalf("log = %q, want the failure with the job name", out)
		}
	})
}

func TestJobStoreMethodSet(t *testing.T) {
	typ := reflect.TypeFor[JobStore]()
	got := make([]string, 0, typ.NumMethod())
	for i := range typ.NumMethod() {
		got = append(got, typ.Method(i).Name)
	}
	want := []string{"SetServerFields"}
	if !slices.Equal(got, want) {
		t.Fatalf("JobStore methods = %v, want exactly %v: a job never creates, supersedes, archives, restores or deletes a record", got, want)
	}
}

func TestJobStoreAllowlist(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	st := freshStore(t, func() time.Time { return now })
	ctx := context.Background()
	// The record is due and matches the stamp clause, so only the allowlist
	// stops a write.
	nb, na := now.Add(-time.Minute), now.Add(48*time.Hour)
	m := store.Memory{
		ID: uuid.NewString(), Content: "keep me", Summary: "keep", Scope: "repo:a", Category: "decision",
		Source: "user-said", Tags: []string{"handoff"}, Owner: "alice", Actor: "alice", Visibility: "shared",
		CreatedAt: now, NotBefore: &nb, NotAfter: &na,
	}
	if err := st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatal(err)
	}
	before, err := st.Get(ctx, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	js := dueJobStore(st)
	match := store.DueUnnoticedMatch(store.DueRevealed, now, time.Hour)
	for _, key := range []string{
		"content", "summary", "tags", "owner", "scope", "visibility", "not_before", "not_after",
		"archived_at", "superseded_by", "due_ack_kind", "due_ack_at", "due_done_at",
	} {
		t.Run(key, func(t *testing.T) {
			err := js.SetServerFields(ctx, m.ID, match, map[string]any{key: "x"})
			if !errors.Is(err, ErrKeyNotAllowed) {
				t.Fatalf("SetServerFields(%s) = %v, want ErrKeyNotAllowed", key, err)
			}
			if after, _ := st.Get(ctx, m.ID); !reflect.DeepEqual(before, after) {
				t.Fatalf("record changed:\nbefore %+v\nafter  %+v", before, after)
			}
		})
	}
	t.Run("an allowed key with a forbidden key", func(t *testing.T) {
		err := js.SetServerFields(ctx, m.ID, match, map[string]any{store.DueNoticedKindKey: "revealed", "due_done_at": now.Unix()})
		if !errors.Is(err, ErrKeyNotAllowed) {
			t.Fatalf("SetServerFields = %v, want ErrKeyNotAllowed", err)
		}
		if after, _ := st.Get(ctx, m.ID); !reflect.DeepEqual(before, after) {
			t.Fatalf("record changed:\nbefore %+v\nafter  %+v", before, after)
		}
	})
	// The revalidation allowlist: a write of any key outside it fails
	// before the store, the due keys included ("A job cannot write a key of
	// another job"). The record is marked, so the mark clause matches.
	mark := now.Add(-time.Minute)
	n := store.Memory{
		ID: uuid.NewString(), Content: "keep me", Scope: "discovery:repo:a", Category: "discovery", Kind: "source",
		Owner: "alice", Actor: "alice", CreatedAt: now, RevalidateRequestedAt: &mark,
		Citations: []store.Citation{{Kind: "url", Ref: "https://pkg.go.dev/net/http"}},
	}
	if err := st.Upsert(ctx, n, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatal(err)
	}
	noteBefore, err := st.Get(ctx, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	rs := revalidateJobStore(st)
	for _, key := range []string{
		store.DueNoticedKindKey, store.DueNoticedAtKey, "content", "summary", "tags", "owner", "scope",
		"visibility", "citations", "archived_at", "superseded_by", "not_after", "source_baseline_at",
	} {
		t.Run("revalidate "+key, func(t *testing.T) {
			err := rs.SetServerFields(ctx, n.ID, store.RevalidateReadMatch(mark, nil), map[string]any{key: "x"})
			if !errors.Is(err, ErrKeyNotAllowed) {
				t.Fatalf("SetServerFields(%s) = %v, want ErrKeyNotAllowed", key, err)
			}
			if after, _ := st.Get(ctx, n.ID); !reflect.DeepEqual(noteBefore, after) {
				t.Fatalf("record changed:\nbefore %+v\nafter  %+v", noteBefore, after)
			}
		})
	}
	t.Run("revalidate allowed keys", func(t *testing.T) {
		for _, key := range []string{store.URLPinsKey, store.StaleAtKey, store.StaleReasonKey, store.RevalidateRequestedAtKey, store.RevalidatedAtKey} {
			if !revalidateJobKey(key) {
				t.Errorf("%s is outside the revalidation allowlist", key)
			}
		}
	})
}
