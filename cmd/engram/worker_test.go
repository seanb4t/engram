// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/worker"
)

const workerFlagsOn = `{"worker.due":{"default":"on"}}`

// fakeWorkerStore is the store of engram worker in these tests. It counts
// scans, hands out its candidates and records each stamp.
type fakeWorkerStore struct {
	cands     []store.DueCandidate
	scanErr   error
	healthErr error
	// block, when set, holds each scan until it closes, or until the run's
	// context ends unless ignoreCtx is set.
	block     chan struct{}
	ignoreCtx bool

	scans   atomic.Int32
	scanned chan time.Time // the clock time of each scan
	marked  chan time.Time // the clock time of each scan of the marks
	mu      sync.Mutex
	stamps  map[string]map[string]any
}

func newFakeWorkerStore() *fakeWorkerStore {
	return &fakeWorkerStore{scanned: make(chan time.Time, 100), marked: make(chan time.Time, 100), stamps: map[string]map[string]any{}}
}

func (f *fakeWorkerStore) ScanDueUnnoticed(ctx context.Context, now time.Time, _ time.Duration, fn func(store.DueCandidate) error) error {
	f.scans.Add(1)
	f.scanned <- now
	if f.block != nil {
		if f.ignoreCtx {
			<-f.block
		} else {
			select {
			case <-f.block:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	if f.scanErr != nil {
		return f.scanErr
	}
	for _, c := range f.cands {
		if err := fn(c); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeWorkerStore) SetServerFields(_ context.Context, id string, _ store.Match, fields map[string]any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stamps[id] = fields
	return nil
}

func (f *fakeWorkerStore) HealthCheck(context.Context) error { return f.healthErr }

// ListMarked records the clock time of the scan of the revalidation job and
// returns no mark.
func (f *fakeWorkerStore) ListMarked(context.Context, int) ([]store.Memory, error) {
	f.marked <- workerClock.Now()
	return nil, nil
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// workerHarness swaps the seams of engram worker for one test.
type workerHarness struct {
	t          *testing.T
	fake       *fakeWorkerStore
	storeCalls atomic.Int32
	logs       *lockedBuffer
	stop       context.CancelFunc
	addr       chan net.Addr
	ln         chan net.Listener
	checked    chan struct{}
	done       chan error
}

func newWorkerHarness(t *testing.T, env map[string]string) *workerHarness {
	t.Helper()
	resetClientFlags(t)
	resetEveryCommandFlagState(t, rootCmd)
	t.Setenv("ENGRAM_WORKER_JOBS", "due")
	t.Setenv("ENGRAM_WORKER_LISTEN_ADDR", "127.0.0.1:0")
	t.Setenv("ENGRAM_FLAGS", "")
	for k, v := range env {
		t.Setenv(k, v)
	}
	h := &workerHarness{
		t: t, fake: newFakeWorkerStore(), logs: &lockedBuffer{},
		addr: make(chan net.Addr, 1), ln: make(chan net.Listener, 1), checked: make(chan struct{}, 100),
	}
	prev := struct {
		newStore func() (workerBackend, error)
		clock    clockwork.Clock
		wait     time.Duration
		signals  func(context.Context) (context.Context, context.CancelFunc)
		logger   *slog.Logger
		listen   func(net.Listener)
		checked  func()
	}{workerNewStore, workerClock, workerStopWait, workerSignals, workerLogger, workerListening, workerHealthChecked}
	t.Cleanup(func() {
		workerNewStore, workerClock, workerStopWait, workerSignals = prev.newStore, prev.clock, prev.wait, prev.signals
		workerLogger, workerListening, workerHealthChecked = prev.logger, prev.listen, prev.checked
	})
	workerNewStore = func() (workerBackend, error) {
		h.storeCalls.Add(1)
		return h.fake, nil
	}
	workerSignals = func(ctx context.Context) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(ctx)
		h.stop = cancel
		return ctx, cancel
	}
	workerLogger = slog.New(slog.NewTextHandler(h.logs, nil))
	workerListening = func(ln net.Listener) {
		h.ln <- ln
		h.addr <- ln.Addr()
	}
	workerHealthChecked = func() { h.checked <- struct{}{} }
	return h
}

// start runs engram worker until the test stops it, and returns the base
// URL of its health listener.
func (h *workerHarness) start() string {
	h.t.Helper()
	h.done = make(chan error, 1)
	go func() {
		_, _, err := runClient(h.t, "worker")
		h.done <- err
	}()
	h.t.Cleanup(func() {
		if h.stop != nil {
			h.stop()
		}
		<-h.done
	})
	select {
	case a := <-h.addr:
		return "http://" + a.String()
	case err := <-h.done:
		h.t.Fatalf("worker exited before it listened: %v", err)
		return ""
	}
}

// shutdown sends the stop signal and returns the exit error.
func (h *workerHarness) shutdown() error {
	h.t.Helper()
	h.stop()
	err := <-h.done
	h.done <- err
	return err
}

func httpStatus(t *testing.T, method, url string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func wantUsage(t *testing.T, err error, names ...string) {
	t.Helper()
	if got := exitCodeFromError(err); got != exitUsage {
		t.Fatalf("exit = %d, want %d; err=%v", got, exitUsage, err)
	}
	for _, n := range names {
		if !strings.Contains(err.Error(), n) {
			t.Fatalf("error %q does not name %q", err, n)
		}
	}
}

func TestWorkerCommand(t *testing.T) {
	t.Run("The due job is enabled", func(t *testing.T) {
		const interval = 7 * time.Minute
		h := newWorkerHarness(t, map[string]string{"ENGRAM_FLAGS": workerFlagsOn, "ENGRAM_DUE_INTERVAL": interval.String()})
		fc := clockwork.NewFakeClock()
		workerClock = fc
		h.start()
		first := <-h.fake.scanned
		// The clock moves one minute at a time until the second run starts.
		// A run reads the clock after its tick, and the singleton slot of the
		// first run can hold a tick, so the gap can pass the interval. It
		// can never be shorter. The default interval of 1m and the 1h
		// ceiling both fall outside the range of 7m to 56m.
		for i := 0; ; i++ {
			select {
			case next := <-h.fake.scanned:
				if gap := next.Sub(first); gap < interval || gap >= 8*interval {
					t.Fatalf("second run %s after the first, want at least %s and under %s", gap, interval, 8*interval)
				}
				return
			default:
			}
			if i == 1000 {
				t.Fatal("no second run after 1000 minutes")
			}
			if err := fc.BlockUntilContext(t.Context(), 1); err != nil {
				t.Fatal(err)
			}
			fc.Advance(time.Minute)
			runtime.Gosched()
		}
	})

	t.Run("The revalidation job is enabled", func(t *testing.T) {
		const due, revalidate = 7 * time.Minute, 11 * time.Minute
		h := newWorkerHarness(t, map[string]string{
			"ENGRAM_WORKER_JOBS":          "due,revalidate",
			"ENGRAM_EGRESS_ALLOWED_HOSTS": "pkg.go.dev",
			"ENGRAM_FLAGS":                `{"worker.due":{"default":"on"},"worker.revalidate":{"default":"on"}}`,
			"ENGRAM_DUE_INTERVAL":         due.String(),
			"ENGRAM_REVALIDATE_INTERVAL":  revalidate.String(),
		})
		fc := clockwork.NewFakeClock()
		workerClock = fc
		h.start()
		firstDue, firstMark := <-h.fake.scanned, <-h.fake.marked
		var dueGap, markGap time.Duration
		// The clock moves one minute at a time until each job ran twice. A
		// gap can pass its interval but can never be shorter, as in "The due
		// job is enabled".
		for i := 0; dueGap == 0 || markGap == 0; i++ {
			select {
			case next := <-h.fake.scanned:
				if dueGap == 0 {
					dueGap = next.Sub(firstDue)
				}
			case next := <-h.fake.marked:
				if markGap == 0 {
					markGap = next.Sub(firstMark)
				}
			default:
				if i == 1000 {
					t.Fatal("no second run of each job after 1000 minutes")
				}
				if err := fc.BlockUntilContext(t.Context(), 2); err != nil {
					t.Fatal(err)
				}
				fc.Advance(time.Minute)
				runtime.Gosched()
			}
		}
		if dueGap < due || dueGap >= 8*due {
			t.Fatalf("due job: second run %s after the first, want at least %s and under %s", dueGap, due, 8*due)
		}
		if markGap < revalidate || markGap >= 8*revalidate {
			t.Fatalf("revalidate job: second run %s after the first, want at least %s and under %s", markGap, revalidate, 8*revalidate)
		}
	})

	t.Run("No job is enabled", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_WORKER_JOBS": ""})
		_, _, err := runClient(t, "worker")
		wantUsage(t, err, "ENGRAM_WORKER_JOBS")
		if h.storeCalls.Load() != 0 {
			t.Fatal("the worker opened the store")
		}
	})

	t.Run("An unknown job name", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_WORKER_JOBS": "due,sweep"})
		_, _, err := runClient(t, "worker")
		wantUsage(t, err, "ENGRAM_WORKER_JOBS", "sweep")
		if h.storeCalls.Load() != 0 {
			t.Fatal("the worker opened the store")
		}
	})

	t.Run("One pass for a cron schedule", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_FLAGS": workerFlagsOn})
		h.fake.cands = []store.DueCandidate{{ID: "a", Kind: store.DueRevealed}, {ID: "b", Kind: store.DueExpired}}
		if _, _, err := runClient(t, "worker", "--once"); err != nil {
			t.Fatalf("worker --once: %v", err)
		}
		for _, c := range h.fake.cands {
			if got := h.fake.stamps[c.ID][store.DueNoticedKindKey]; got != string(c.Kind) {
				t.Fatalf("%s: due_noticed_kind = %v, want %s", c.ID, got, c.Kind)
			}
		}
	})

	t.Run("Store unreachable on a single pass", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_FLAGS": workerFlagsOn})
		h.fake.scanErr = status.Error(codes.Unavailable, "connection refused")
		_, _, err := runClient(t, "worker", "--once")
		if got := exitCodeFromError(err); got != exitUnavailable {
			t.Fatalf("exit = %d, want %d; err=%v", got, exitUnavailable, err)
		}
	})

	t.Run("Ready after the store is up", func(t *testing.T) {
		h := newWorkerHarness(t, nil)
		base := h.start()
		<-h.checked
		if got := httpStatus(t, http.MethodGet, base+"/readyz"); got != http.StatusOK {
			t.Fatalf("GET /readyz = %d, want 200", got)
		}
	})

	t.Run("Not ready while the store is down", func(t *testing.T) {
		h := newWorkerHarness(t, nil)
		h.fake.healthErr = errors.New("connection refused")
		base := h.start()
		<-h.checked
		if got := httpStatus(t, http.MethodGet, base+"/readyz"); got != http.StatusServiceUnavailable {
			t.Fatalf("GET /readyz = %d, want 503", got)
		}
		if got := httpStatus(t, http.MethodGet, base+"/livez"); got != http.StatusOK {
			t.Fatalf("GET /livez = %d, want 200", got)
		}
	})

	t.Run("No other route", func(t *testing.T) {
		h := newWorkerHarness(t, nil)
		base := h.start()
		if got := httpStatus(t, http.MethodPost, base+"/mcp"); got != http.StatusNotFound {
			t.Fatalf("POST /mcp = %d, want 404", got)
		}
	})

	t.Run("Each job reads its own flag", func(t *testing.T) {
		const due, revalidate = 7 * time.Minute, 11 * time.Minute
		h := newWorkerHarness(t, map[string]string{
			"ENGRAM_WORKER_JOBS":          "due,revalidate",
			"ENGRAM_EGRESS_ALLOWED_HOSTS": "pkg.go.dev",
			"ENGRAM_FLAGS":                `{"worker.due":{"default":"on"},"worker.revalidate":{"default":"off"}}`,
			"ENGRAM_DUE_INTERVAL":         due.String(),
			"ENGRAM_REVALIDATE_INTERVAL":  revalidate.String(),
		})
		fc := clockwork.NewFakeClock()
		workerClock = fc
		h.start()
		// The clock moves one minute at a time for three intervals of the
		// revalidation job, and until the due job ran three times.
		scans, minutes := 0, 0
		for scans < 3 || minutes < 3*int(revalidate/time.Minute) {
			select {
			case <-h.fake.scanned:
				scans++
				continue
			default:
			}
			if minutes == 1000 {
				t.Fatal("no third due run after 1000 minutes")
			}
			if err := fc.BlockUntilContext(t.Context(), 2); err != nil {
				t.Fatal(err)
			}
			fc.Advance(time.Minute)
			minutes++
			runtime.Gosched()
		}
		if err := h.shutdown(); err != nil {
			t.Fatalf("exit: %v", err)
		}
		if n := len(h.fake.marked); n != 0 {
			t.Fatalf("the revalidation job read the marks %d times with worker.revalidate off", n)
		}
	})

	t.Run("The flag is off by default", func(t *testing.T) {
		h := newWorkerHarness(t, nil)
		base := h.start()
		if got := httpStatus(t, http.MethodGet, base+"/livez"); got != http.StatusOK {
			t.Fatalf("GET /livez = %d, want 200", got)
		}
		if err := h.shutdown(); err != nil {
			t.Fatalf("exit: %v", err)
		}
		if got := h.fake.scans.Load(); got != 0 {
			t.Fatalf("scans with the flag off = %d, want 0", got)
		}
	})

	t.Run("Signal during a run", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_FLAGS": workerFlagsOn})
		h.fake.block = make(chan struct{})
		workerStopWait = 10 * time.Second
		h.start()
		<-h.fake.scanned
		if err := h.shutdown(); err != nil {
			t.Fatalf("exit: %v", err)
		}
		if got := h.fake.scans.Load(); got != 1 {
			t.Fatalf("scans = %d, want 1: no run starts after the signal", got)
		}
		if out := h.logs.String(); strings.Contains(out, "did not stop within the wait") {
			t.Fatalf("log = %q: the run did not stop when its context ended", out)
		}
	})

	t.Run("A run outlives the wait", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_FLAGS": workerFlagsOn})
		h.fake.block, h.fake.ignoreCtx = make(chan struct{}), true
		t.Cleanup(func() { close(h.fake.block) })
		workerStopWait = 10 * time.Millisecond
		h.start()
		<-h.fake.scanned
		if err := h.shutdown(); err != nil {
			t.Fatalf("exit: %v", err)
		}
		if out := h.logs.String(); !strings.Contains(out, "job=due") || !strings.Contains(out, "timeout=10ms") {
			t.Fatalf("log = %q, want the job name and the timeout", out)
		}
	})

	t.Run("A bad flag configuration stops the worker", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_FLAGS": `{"worker.content":{"default":"on"}}`})
		_, _, err := runClient(t, "worker")
		wantUsage(t, err, "ENGRAM_FLAGS")
		if h.storeCalls.Load() != 0 {
			t.Fatal("the worker opened the store")
		}
	})

	t.Run("Interval below the floor", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_DUE_INTERVAL": "9s"})
		_, _, err := runClient(t, "worker")
		wantUsage(t, err, "ENGRAM_DUE_INTERVAL")
		if h.storeCalls.Load() != 0 {
			t.Fatal("the worker opened the store")
		}
	})

	t.Run("The health listener stops", func(t *testing.T) {
		h := newWorkerHarness(t, nil)
		h.start()
		if err := (<-h.ln).Close(); err != nil {
			t.Fatal(err)
		}
		err := <-h.done
		h.done <- err
		if err == nil || !strings.Contains(err.Error(), "health listener stopped") {
			t.Fatalf("worker exit = %v, want an error that names the health listener", err)
		}
	})

	t.Run("A --once run with the flag off", func(t *testing.T) {
		h := newWorkerHarness(t, nil)
		if _, _, err := runClient(t, "worker", "--once"); err != nil {
			t.Fatalf("worker --once: %v", err)
		}
		if !strings.Contains(h.logs.String(), "level=INFO msg=\"worker job did not run: its flag is off\" job=due") {
			t.Fatalf("log = %q, want an Info line that the due job did not run", h.logs.String())
		}
	})

	t.Run("A batch above the ceiling", func(t *testing.T) {
		h := newWorkerHarness(t, map[string]string{"ENGRAM_REVALIDATE_BATCH": "201"})
		_, _, err := runClient(t, "worker")
		wantUsage(t, err, "ENGRAM_REVALIDATE_BATCH")
		if h.storeCalls.Load() != 0 {
			t.Fatal("the worker opened the store")
		}
	})

	t.Run("Bounds are accepted", func(t *testing.T) {
		newWorkerHarness(t, map[string]string{"ENGRAM_DUE_INTERVAL": "10s", "ENGRAM_DUE_EXPIRY_LEAD": "720h"})
		if _, _, err := runClient(t, "worker", "--once"); err != nil {
			t.Fatalf("worker --once: %v", err)
		}
	})
}

var (
	_ worker.DueStore        = (*fakeWorkerStore)(nil)
	_ worker.RevalidateStore = (*fakeWorkerStore)(nil)
)
