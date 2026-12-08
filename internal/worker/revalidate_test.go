// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
	"github.com/qdrant/go-client/qdrant"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
	"github.com/seanb4t/engram/internal/telemetry"
)

var jobLimits = revalidate.Limits{
	MaxAge:      24 * time.Hour,
	NoValidator: map[string]time.Duration{"html": 168 * time.Hour, "pdf": 2160 * time.Hour, "text": 720 * time.Hour, "other": 720 * time.Hour},
}

// scriptedSource is a fetch.Provider that answers from a script and
// records each target.
type scriptedSource struct {
	mu      sync.Mutex
	targets []string
	answer  func(egress.Target) (fetch.Page, error)
}

func (s *scriptedSource) Fetch(_ context.Context, t egress.Target, _ ...egress.GetOption) (fetch.Page, error) {
	s.mu.Lock()
	s.targets = append(s.targets, t.URL)
	s.mu.Unlock()
	return s.answer(t)
}

func (s *scriptedSource) fetched() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.targets...)
}

// pageWithHash answers 200 with an html page of hash h.
func pageWithHash(h string, now time.Time) func(egress.Target) (fetch.Page, error) {
	return func(t egress.Target) (fetch.Page, error) {
		return fetch.Page{URL: t.URL, FinalURL: t.URL, Status: 200, Media: egress.MediaHTML, Hash: h, FetchedAt: now}, nil
	}
}

// writeCounter counts the job writes.
type writeCounter struct {
	RevalidateStore
	writes atomic.Int32
}

func (c *writeCounter) SetServerFields(ctx context.Context, id string, m store.Match, f map[string]any) error {
	c.writes.Add(1)
	return c.RevalidateStore.SetServerFields(ctx, id, m, f)
}

// writeRecorder records the fields of each job write.
type writeRecorder struct {
	RevalidateStore
	writes []map[string]any
}

func (w *writeRecorder) SetServerFields(ctx context.Context, id string, m store.Match, f map[string]any) error {
	w.writes = append(w.writes, f)
	return w.RevalidateStore.SetServerFields(ctx, id, m, f)
}

type jobEnv struct {
	t   *testing.T
	st  *store.Store
	now time.Time
}

func newJobEnv(t *testing.T) *jobEnv {
	t.Helper()
	e := &jobEnv{t: t, now: time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)}
	e.st = freshStore(t, func() time.Time { return e.now })
	return e
}

// putMarked stores a note that cites ref, marked at mark, changed by mutate.
func (e *jobEnv) putMarked(ref string, mark time.Time, mutate func(*store.Memory)) string {
	e.t.Helper()
	m := store.Memory{
		ID: uuid.NewString(), Content: "a note", Scope: "discovery:repo:a", Category: "discovery", Kind: "source",
		Owner: "owner", Actor: "owner", CreatedAt: e.now.Add(-48 * time.Hour), RevalidateRequestedAt: &mark,
		Citations: []store.Citation{{Kind: "url", Ref: ref}},
	}
	if mutate != nil {
		mutate(&m)
	}
	if err := e.st.Upsert(context.Background(), m, []float32{0.1, 0.2, 0.3}); err != nil {
		e.t.Fatalf("Upsert: %v", err)
	}
	return m.ID
}

func (e *jobEnv) get(id string) store.Memory {
	e.t.Helper()
	m, err := e.st.Get(context.Background(), id)
	if err != nil {
		e.t.Fatalf("Get %s: %v", id, err)
	}
	return m
}

func (e *jobEnv) run(st RevalidateStore, p fetch.Provider, s RevalidateSettings) {
	e.t.Helper()
	if err := RevalidateJob(st, p, s, func() time.Time { return e.now }, nil)(context.Background()); err != nil {
		e.t.Fatalf("revalidate job: %v", err)
	}
}

func pkgSettings(t *testing.T, batch int) RevalidateSettings {
	t.Helper()
	allow, err := egress.ParseAllowlist("pkg.go.dev")
	if err != nil {
		t.Fatal(err)
	}
	return RevalidateSettings{Allow: allow, Limits: jobLimits, Batch: batch}
}

// TestRevalidateJob covers the requirement "The worker job revalidates each
// marked note", plus the allowlist scenario "A host on the allowlist is
// checked".
func TestRevalidateJob(t *testing.T) {
	const ref = "https://pkg.go.dev/net/http"

	t.Run("A conditional GET sends the stored validators", func(t *testing.T) {
		e := newJobEnv(t)
		var got http.Header
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.WriteHeader(http.StatusNotModified)
		}))
		t.Cleanup(srv.Close)
		u, _ := url.Parse(srv.URL)
		port, _ := strconv.Atoi(u.Port())
		pool := x509.NewCertPool()
		pool.AddCert(srv.Certificate())
		_, lo, _ := net.ParseCIDR("127.0.0.1/32")
		client := egress.New(egress.TestAllowlist("127.0.0.1"), 5*time.Second, 1<<20, RevalidateUserAgent,
			egress.Options{TestAllowedCIDRs: []net.IPNet{*lo}, TestPorts: []int{port}, TestRootCAs: pool})
		page := srv.URL + "/doc"
		const lm = "Tue, 01 Dec 2026 10:00:00 GMT"
		id := e.putMarked(page, e.now.Add(-time.Minute), func(m *store.Memory) {
			m.URLPins = []store.URLPin{{Ref: page, ETag: `"v1"`, LastModified: lm, ContentHash: "h1", MediaClass: "html",
				FetchedAt: e.now.Add(-48 * time.Hour), CheckedAt: e.now.Add(-48 * time.Hour)}}
		})
		e.run(e.st, fetch.NewBuiltin(client, nil),
			RevalidateSettings{Allow: egress.TestAllowlist("127.0.0.1"), Limits: jobLimits, Batch: 10, Ports: []int{port}})
		if got == nil {
			t.Fatal("the source got no request")
		}
		for h, want := range map[string]string{"If-None-Match": `"v1"`, "If-Modified-Since": lm, "User-Agent": "engram-revalidate"} {
			if got.Get(h) != want {
				t.Errorf("%s = %q, want %q", h, got.Get(h), want)
			}
		}
		for _, h := range []string{"Cookie", "Authorization"} {
			if v := got.Get(h); v != "" {
				t.Errorf("the request carries %s %q", h, v)
			}
		}
		if m := e.get(id); m.RevalidateRequestedAt != nil || m.RevalidatedAt == nil || !m.RevalidatedAt.Equal(e.now) {
			t.Fatalf("mark=%v revalidated_at=%v, want no mark and %v", m.RevalidateRequestedAt, m.RevalidatedAt, e.now)
		}
	})

	t.Run("A batch takes the oldest marks first", func(t *testing.T) {
		e := newJobEnv(t)
		ten := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
		first := e.putMarked(ref, ten, nil)
		second := e.putMarked(ref, ten.Add(time.Minute), nil)
		third := e.putMarked(ref, ten.Add(2*time.Minute), nil)
		e.run(e.st, &scriptedSource{answer: pageWithHash("h1", e.now)}, pkgSettings(t, 2))
		for _, id := range []string{first, second} {
			if m := e.get(id); m.RevalidateRequestedAt != nil || m.RevalidatedAt == nil {
				t.Errorf("%s: mark=%v revalidated_at=%v, want checked", id, m.RevalidateRequestedAt, m.RevalidatedAt)
			}
		}
		if m := e.get(third); m.RevalidateRequestedAt == nil || !m.RevalidateRequestedAt.Equal(ten.Add(2*time.Minute)) || m.RevalidatedAt != nil {
			t.Errorf("third: mark=%v revalidated_at=%v, want its mark kept and no check", m.RevalidateRequestedAt, m.RevalidatedAt)
		}
	})

	t.Run("A second run of the job finds no work", func(t *testing.T) {
		e := newJobEnv(t)
		e.putMarked(ref, e.now.Add(-time.Minute), nil)
		src := &scriptedSource{answer: pageWithHash("h1", e.now)}
		cs := &writeCounter{RevalidateStore: e.st}
		e.run(cs, src, pkgSettings(t, 10))
		requests, writes := len(src.fetched()), cs.writes.Load()
		e.run(cs, src, pkgSettings(t, 10))
		if len(src.fetched()) != requests || cs.writes.Load() != writes {
			t.Fatalf("second run: %d requests and %d writes, want none", len(src.fetched())-requests, cs.writes.Load()-writes)
		}
	})

	t.Run("An owner write during a check drops the result", func(t *testing.T) {
		e := newJobEnv(t)
		var id string
		src := &scriptedSource{answer: func(tg egress.Target) (fetch.Page, error) {
			cur, err := e.st.FetchForUpdate(context.Background(), id, store.Authenticated("owner"))
			if err != nil {
				t.Errorf("FetchForUpdate: %v", err)
			} else if err := e.st.Update(context.Background(), cur, "new content", nil, nil, nil, true, []float32{0.2, 0.3, 0.4}); err != nil {
				t.Errorf("Update: %v", err)
			}
			return pageWithHash("h2", e.now)(tg)
		}}
		id = e.putMarked(ref, e.now.Add(-time.Minute), func(m *store.Memory) {
			m.URLPins = []store.URLPin{{Ref: ref, ContentHash: "h1", MediaClass: "html", FetchedAt: e.now.Add(-200 * time.Hour), CheckedAt: e.now.Add(-200 * time.Hour)}}
		})
		e.run(e.st, src, pkgSettings(t, 10))
		if m := e.get(id); len(m.URLPins) != 0 || m.StaleAt != nil || m.RevalidateRequestedAt != nil {
			t.Fatalf("url_pins=%v stale_at=%v mark=%v, want none", m.URLPins, m.StaleAt, m.RevalidateRequestedAt)
		}
	})

	t.Run("An owner write and a new mark in the second of the read mark drop the result", func(t *testing.T) {
		e := newJobEnv(t)
		var id string
		ctx := context.Background()
		src := &scriptedSource{answer: func(tg egress.Target) (fetch.Page, error) {
			cur, err := e.st.FetchForUpdate(ctx, id, store.Authenticated("owner"))
			if err != nil {
				t.Errorf("FetchForUpdate: %v", err)
			} else if err := e.st.Update(ctx, cur, "new content", nil, nil, nil, true, []float32{0.2, 0.3, 0.4}); err != nil {
				t.Errorf("Update: %v", err)
			}
			if err := e.st.MarkRevalidation(ctx, id); err != nil {
				t.Errorf("MarkRevalidation: %v", err)
			}
			return pageWithHash("h2", e.now)(tg)
		}}
		id = e.putMarked(ref, e.now, func(m *store.Memory) {
			m.URLPins = []store.URLPin{{Ref: ref, ContentHash: "h1", MediaClass: "html", FetchedAt: e.now.Add(-200 * time.Hour), CheckedAt: e.now.Add(-200 * time.Hour)}}
		})
		e.run(e.st, src, pkgSettings(t, 10))
		m := e.get(id)
		if len(m.URLPins) != 0 || m.StaleAt != nil {
			t.Fatalf("url_pins=%v stale_at=%v, want none on the new content", m.URLPins, m.StaleAt)
		}
		if m.RevalidateRequestedAt == nil || !m.RevalidateRequestedAt.Equal(e.now) {
			t.Fatalf("mark=%v, want the new mark %v kept for the next run", m.RevalidateRequestedAt, e.now)
		}
	})

	t.Run("A stale note stays stale until an owner write", func(t *testing.T) {
		e := newJobEnv(t)
		t0 := e.now.Add(-24 * time.Hour)
		id := e.putMarked(ref, e.now.Add(-time.Minute), func(m *store.Memory) {
			m.StaleAt, m.StaleReason = &t0, store.StaleChanged
			m.URLPins = []store.URLPin{{Ref: ref, ETag: `"v1"`, ContentHash: "h1", MediaClass: "html", FetchedAt: t0, CheckedAt: t0}}
		})
		src := &scriptedSource{answer: func(egress.Target) (fetch.Page, error) {
			return fetch.Page{}, &egress.Failure{Class: egress.ClassHTTPError, Status: http.StatusNotModified}
		}}
		rec := &writeRecorder{RevalidateStore: e.st}
		e.run(rec, src, pkgSettings(t, 10))
		m := e.get(id)
		if m.StaleAt == nil || !m.StaleAt.Equal(t0) || m.StaleReason != store.StaleChanged {
			t.Fatalf("stale_at=%v stale_reason=%q, want %v and changed", m.StaleAt, m.StaleReason, t0)
		}
		if len(rec.writes) != 1 {
			t.Fatalf("%d job writes, want 1", len(rec.writes))
		}
		for _, k := range []string{store.StaleAtKey, store.StaleReasonKey} {
			if _, ok := rec.writes[0][k]; ok {
				t.Fatalf("the job write holds %s: %v", k, rec.writes[0])
			}
		}
	})

	t.Run("A host on the allowlist is checked", func(t *testing.T) {
		e := newJobEnv(t)
		id := e.putMarked("https://PKG.go.dev./net/http", e.now.Add(-time.Minute), nil)
		src := &scriptedSource{answer: pageWithHash("h1", e.now)}
		e.run(e.st, src, pkgSettings(t, 10))
		if got := src.fetched(); len(got) != 1 || got[0] != ref {
			t.Fatalf("fetched %v, want one fetch of %s", got, ref)
		}
		if m := e.get(id); len(m.URLPins) != 1 || m.URLPins[0].Ref != ref {
			t.Fatalf("url_pins = %+v, want one pin keyed by %s", m.URLPins, ref)
		}
	})
}

// TestRevalidateDisabled covers the worker side of the requirement
// "Revalidation is off until the operator turns it on".
func TestRevalidateDisabled(t *testing.T) {
	const ref = "https://pkg.go.dev/net/http"

	// startJob runs the revalidation job in a worker on a fake clock, with
	// the flag from fr, and returns the clock and the channel of each run.
	startJob := func(t *testing.T, e *jobEnv, src fetch.Provider, fr FlagReader) (*clockwork.FakeClock, chan struct{}) {
		t.Helper()
		fc := clockwork.NewFakeClock()
		ran := make(chan struct{}, 10)
		run := RevalidateJob(e.st, src, pkgSettings(t, 10), func() time.Time { return e.now }, nil)
		job := Job{Name: "revalidate", Interval: time.Minute, Flag: flags.WorkerRevalidate, Run: func(ctx context.Context) error {
			defer func() { ran <- struct{}{} }()
			return run(ctx)
		}}
		w, err := New([]Job{job}, Options{Clock: fc, Flags: observedFlags{fr, ran}})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		<-ran
		return fc, ran
	}

	t.Run("Default install fetches nothing", func(t *testing.T) {
		e := newJobEnv(t)
		client, err := flags.New(context.Background(), flags.Declared, flags.Options{})
		if err != nil {
			t.Fatal(err)
		}
		id := e.putMarked(ref, e.now.Add(-time.Minute), nil)
		src := &scriptedSource{answer: pageWithHash("h1", e.now)}
		fc, ran := startJob(t, e, src, client)
		for range 2 {
			tickUntil(t, fc, time.Minute, ran)
		}
		if got := src.fetched(); len(got) != 0 {
			t.Fatalf("fetched %v with the flag off, want nothing", got)
		}
		if m := e.get(id); m.StaleAt != nil || len(m.URLPins) != 0 || m.RevalidatedAt != nil {
			t.Fatalf("stale_at=%v url_pins=%v revalidated_at=%v, want none", m.StaleAt, m.URLPins, m.RevalidatedAt)
		}
	})

	t.Run("The flag turns off while the worker runs", func(t *testing.T) {
		e := newJobEnv(t)
		first := e.putMarked(ref, e.now.Add(-2*time.Minute), nil)
		src := &scriptedSource{answer: pageWithHash("h1", e.now)}
		flag := &switchFlag{}
		flag.on.Store(true)
		fc, ran := startJob(t, e, src, flag)
		if got := len(src.fetched()); got != 1 || e.get(first).RevalidatedAt == nil {
			t.Fatalf("first run with the flag on: %d requests, want 1 and a check", got)
		}
		second := e.putMarked(ref, e.now.Add(-time.Minute), nil)
		flag.on.Store(false)
		for range 2 {
			tickUntil(t, fc, time.Minute, ran)
		}
		if got := len(src.fetched()); got != 1 {
			t.Fatalf("%d requests after the flag turned off, want none", got-1)
		}
		if m := e.get(second); m.RevalidateRequestedAt == nil || m.RevalidatedAt != nil {
			t.Fatalf("second: mark=%v revalidated_at=%v, want its mark kept and no check", m.RevalidateRequestedAt, m.RevalidatedAt)
		}
	})
}

// markCounter is a RevalidateStore that counts its scans and finds no mark.
type markCounter struct{ lists atomic.Int32 }

func (m *markCounter) ListMarked(context.Context, int) ([]store.Memory, error) {
	m.lists.Add(1)
	return nil, nil
}

func (m *markCounter) SetServerFields(context.Context, string, store.Match, map[string]any) error {
	return nil
}

// routedFlags resolves each flag by its key, and reports each read that
// resolves to off on the channel of that key: that run ends at the read.
type routedFlags struct {
	on  map[string]*atomic.Bool
	off map[string]chan struct{}
}

func (r routedFlags) Bool(_ context.Context, f flags.BoolFlag, _ flags.Context) bool {
	v := r.on[f.Key].Load()
	if !v {
		r.off[f.Key] <- struct{}{}
	}
	return v
}

// runOutcomesByJob sums engram.worker.job.runs by job and outcome.
func runOutcomesByJob(t *testing.T, reader *sdkmetric.ManualReader) map[string]map[string]int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect: %v", err)
	}
	out := map[string]map[string]int64{}
	for _, sm := range rm.ScopeMetrics {
		for _, mt := range sm.Metrics {
			sum, ok := mt.Data.(metricdata.Sum[int64])
			if mt.Name != "engram.worker.job.runs" || !ok {
				continue
			}
			for _, dp := range sum.DataPoints {
				job, _ := dp.Attributes.Value("job")
				outcome, _ := dp.Attributes.Value("outcome")
				if out[job.AsString()] == nil {
					out[job.AsString()] = map[string]int64{}
				}
				out[job.AsString()][outcome.AsString()] += dp.Value
			}
		}
	}
	return out
}

// TestWorkerJobFlags covers the requirement "A named job runs only while
// its flag is on" for both jobs.
func TestWorkerJobFlags(t *testing.T) {
	// start runs the due job and the revalidation job on a fake clock with
	// the flags of on, and returns the clock, the channel of each job's runs,
	// the stores and the metric reader.
	start := func(t *testing.T, due, revalidate bool) (*clockwork.FakeClock, map[string]chan struct{}, *countingStore, *markCounter, *sdkmetric.ManualReader, routedFlags) {
		t.Helper()
		fc := clockwork.NewFakeClock()
		rf := routedFlags{
			on:  map[string]*atomic.Bool{flags.WorkerDue.Key: {}, flags.WorkerRevalidate.Key: {}},
			off: map[string]chan struct{}{flags.WorkerDue.Key: make(chan struct{}, 20), flags.WorkerRevalidate.Key: make(chan struct{}, 20)},
		}
		rf.on[flags.WorkerDue.Key].Store(due)
		rf.on[flags.WorkerRevalidate.Key].Store(revalidate)
		ds, ms := &countingStore{}, &markCounter{}
		dueRun := DueJob(ds, time.Hour, time.Minute, fc.Now, nil)
		revRun := RevalidateJob(ms, nil, RevalidateSettings{Batch: 10}, fc.Now, nil)
		// A run that passes its flag reports on the same channel as a run
		// that the flag stops.
		jobs := []Job{
			{Name: "due", Interval: time.Minute, Flag: flags.WorkerDue, Run: func(ctx context.Context) error {
				defer func() { rf.off[flags.WorkerDue.Key] <- struct{}{} }()
				return dueRun(ctx)
			}},
			{Name: "revalidate", Interval: time.Minute, Flag: flags.WorkerRevalidate, Run: func(ctx context.Context) error {
				defer func() { rf.off[flags.WorkerRevalidate.Key] <- struct{}{} }()
				return revRun(ctx)
			}},
		}
		reader := sdkmetric.NewManualReader()
		m := telemetry.NewWorkerMetrics(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter("test"))
		w, err := New(jobs, Options{Clock: fc, Flags: rf, Metrics: m})
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		t.Cleanup(func() { _ = w.Shutdown() })
		<-rf.off[flags.WorkerDue.Key]
		<-rf.off[flags.WorkerRevalidate.Key]
		return fc, rf.off, ds, ms, reader, rf
	}
	// twoMore waits for two more runs of each job.
	twoMore := func(t *testing.T, fc *clockwork.FakeClock, ran map[string]chan struct{}) {
		t.Helper()
		for range 2 {
			tickUntil(t, fc, time.Minute, ran[flags.WorkerDue.Key])
			tickUntil(t, fc, time.Minute, ran[flags.WorkerRevalidate.Key])
		}
	}

	t.Run("The flag is off by default", func(t *testing.T) {
		client, err := flags.New(context.Background(), flags.Declared, flags.Options{})
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		for _, f := range []flags.BoolFlag{flags.WorkerDue, flags.WorkerRevalidate} {
			if client.Bool(ctx, f, flags.ServerContext()) {
				t.Fatalf("%s resolves to on with no rules", f.Key)
			}
		}
		fc, ran, ds, ms, reader, _ := start(t, false, false)
		twoMore(t, fc, ran)
		if ds.scans.Load() != 0 || ms.lists.Load() != 0 {
			t.Fatalf("store calls with both flags off: %d scans, %d mark reads, want none", ds.scans.Load(), ms.lists.Load())
		}
		outcomes := runOutcomesByJob(t, reader)
		if len(outcomes) != 2 {
			t.Fatalf("run outcomes of %d jobs, want 2: %v", len(outcomes), outcomes)
		}
		for job, got := range outcomes {
			if got[OutcomeDisabled] < 3 || len(got) != 1 {
				t.Errorf("%s outcomes = %v, want only disabled, at least 3", job, got)
			}
		}
	})

	t.Run("The flag turns off while the worker runs", func(t *testing.T) {
		fc, ran, _, ms, _, rf := start(t, false, true)
		if got := ms.lists.Load(); got != 1 {
			t.Fatalf("mark reads with the flag on = %d, want 1", got)
		}
		rf.on[flags.WorkerRevalidate.Key].Store(false)
		twoMore(t, fc, ran)
		if got := ms.lists.Load(); got != 1 {
			t.Fatalf("mark reads after the flag turned off = %d, want 1", got)
		}
	})

	t.Run("Each job reads its own flag", func(t *testing.T) {
		fc, ran, ds, ms, reader, _ := start(t, true, false)
		twoMore(t, fc, ran)
		if ds.scans.Load() < 3 || ms.lists.Load() != 0 {
			t.Fatalf("%d due scans and %d mark reads, want at least 3 and none", ds.scans.Load(), ms.lists.Load())
		}
		got := runOutcomesByJob(t, reader)
		if d := got["due"]; d[OutcomeOK] < 3 || len(d) != 1 {
			t.Errorf("due outcomes = %v, want only ok, at least 3", d)
		}
		if r := got["revalidate"]; r[OutcomeDisabled] < 3 || len(r) != 1 {
			t.Errorf("revalidate outcomes = %v, want only disabled, at least 3", r)
		}
	})
}

// TestRevalidateJobLimit covers the scenario "A revalidation job run leaves
// every other key as it was".
func TestRevalidateJobLimit(t *testing.T) {
	t.Run("A revalidation job run leaves every other key as it was", func(t *testing.T) {
		ctx := context.Background()
		now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
		c := storetest.Dial(t, storetest.RecvLimit)
		name := testCollection(strings.ReplaceAll(uuid.NewString(), "-", ""))
		st := newTestStore(t, c, name, store.WithClock(func() time.Time { return now }))
		if err := st.EnsureCollection(ctx, 3); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.DeleteCollection(ctx, name) })

		const changed, gone, failing = "https://pkg.go.dev/changed", "https://pkg.go.dev/gone", "https://pkg.go.dev/failing"
		mark := now.Add(-time.Minute)
		old := now.Add(-2000 * time.Hour)
		ids := make([]string, 0, 8)
		for _, owner := range []string{"alice", "bob"} {
			for _, ref := range []string{changed, gone, failing} {
				m := store.Memory{
					ID: uuid.NewString(), Content: "note " + ref, Summary: "s", Scope: "discovery:repo:" + owner, Category: "discovery",
					Kind: "source", Owner: owner, Actor: owner, Tags: []string{"t"}, CreatedAt: old, RevalidateRequestedAt: &mark,
					Citations: []store.Citation{{Kind: "url", Ref: ref}},
					URLPins:   []store.URLPin{{Ref: ref, ContentHash: "h1", MediaClass: "html", FetchedAt: old, CheckedAt: old}},
				}
				ids = append(ids, m.ID)
				if err := st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
					t.Fatal(err)
				}
			}
			plain := store.Memory{ID: uuid.NewString(), Content: "no mark", Scope: "repo:" + owner, Category: "decision", Source: "user-said", Owner: owner, Actor: owner, CreatedAt: old}
			ids = append(ids, plain.ID)
			if err := st.Upsert(ctx, plain, []float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatal(err)
			}
		}
		// outside zeroes the keys of the revalidation allowlist.
		outside := func(m store.Memory) store.Memory {
			m.URLPins, m.StaleAt, m.StaleReason, m.RevalidateRequestedAt, m.RevalidatedAt = nil, nil, "", nil, nil
			// A citation's URLPin is the read-side join of url_pins.
			m.Citations = slices.Clone(m.Citations)
			for i := range m.Citations {
				m.Citations[i].URLPin = nil
			}
			return m
		}
		before := map[string]store.Memory{}
		for _, id := range ids {
			m, err := st.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			before[id] = outside(m)
		}
		src := &scriptedSource{answer: func(tg egress.Target) (fetch.Page, error) {
			switch tg.URL {
			case changed:
				return fetch.Page{URL: tg.URL, FinalURL: tg.URL, Status: 200, Media: egress.MediaHTML, Hash: "h2", FetchedAt: now}, nil
			case gone:
				return fetch.Page{}, &egress.Failure{Class: egress.ClassHTTPError, Status: http.StatusNotFound}
			}
			return fetch.Page{}, &egress.Failure{Class: egress.ClassTimeout}
		}}
		reader := sdkmetric.NewManualReader()
		m := telemetry.NewWorkerMetrics(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)).Meter("test"))
		if err := RevalidateJob(st, src, pkgSettings(t, 10), func() time.Time { return now }, m)(ctx); err != nil {
			t.Fatalf("revalidate job: %v", err)
		}
		want := map[string]int64{"changed/": 2, "gone/": 2, "failed/timeout": 2}
		if got := checkCounts(t, reader); !reflect.DeepEqual(got, want) {
			t.Errorf("engram.revalidate.checks = %v, want %v", got, want)
		}
		for _, id := range ids {
			m, err := st.Get(ctx, id)
			if err != nil {
				t.Fatalf("Get %s: %v", id, err)
			}
			if got := outside(m); !reflect.DeepEqual(got, before[id]) {
				t.Errorf("record %s changed outside the allowlist:\nbefore %+v\nafter  %+v", id, before[id], got)
			}
		}
		n, err := c.Count(ctx, &qdrant.CountPoints{CollectionName: name, Exact: qdrant.PtrOf(true)})
		if err != nil {
			t.Fatal(err)
		}
		if n != uint64(len(ids)) {
			t.Fatalf("the store holds %d records, want %d", n, len(ids))
		}
	})
}

// checkCounts sums engram.revalidate.checks by outcome/class.
func checkCounts(t *testing.T, reader *sdkmetric.ManualReader) map[string]int64 {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("collect: %v", err)
	}
	out := map[string]int64{}
	for _, sm := range rm.ScopeMetrics {
		for _, mt := range sm.Metrics {
			sum, ok := mt.Data.(metricdata.Sum[int64])
			if mt.Name != "engram.revalidate.checks" || !ok {
				continue
			}
			for _, dp := range sum.DataPoints {
				outcome, _ := dp.Attributes.Value("outcome")
				class, _ := dp.Attributes.Value("class")
				out[outcome.AsString()+"/"+class.AsString()] += dp.Value
			}
		}
	}
	return out
}
