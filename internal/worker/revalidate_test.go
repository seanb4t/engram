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
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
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
	if err := RevalidateJob(st, p, s, func() time.Time { return e.now })(context.Background()); err != nil {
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
