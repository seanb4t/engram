// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package revalidate

import (
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/store"
)

var testLimits = Limits{
	MaxAge:      24 * time.Hour,
	NoValidator: map[string]time.Duration{"html": 168 * time.Hour, "pdf": 2160 * time.Hour, "text": 720 * time.Hour, "other": 720 * time.Hour},
}

// tlsSource serves h on a loopback TLS server and returns fetch.Builtin over
// a real egress.Client behind the test seam, and the admitted target of
// path on that server. maxBytes is ENGRAM_EGRESS_MAX_BYTES.
func tlsSource(t *testing.T, h http.HandlerFunc, path string, maxBytes int64) (fetch.Provider, egress.Target) {
	t.Helper()
	return newTLSSource(t, h, path, maxBytes, 5*time.Second)
}

// tlsSourceTimeout is tlsSource with the client timeout timeout.
func tlsSourceTimeout(t *testing.T, h http.HandlerFunc, path string, timeout time.Duration) (fetch.Provider, egress.Target) {
	t.Helper()
	return newTLSSource(t, h, path, 1<<20, timeout)
}

func newTLSSource(t *testing.T, h http.HandlerFunc, path string, maxBytes int64, timeout time.Duration) (fetch.Provider, egress.Target) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	_, lo, _ := net.ParseCIDR("127.0.0.1/32")
	allow := egress.TestAllowlist("127.0.0.1")
	client := egress.New(allow, timeout, maxBytes, "engram-revalidate",
		egress.Options{TestAllowedCIDRs: []net.IPNet{*lo}, TestPorts: []int{port}, TestRootCAs: pool})
	target, err := allow.Admit(srv.URL+path, []int{port})
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	return fetch.NewBuiltin(client, nil), target
}

const htmlPage = `<!doctype html><html><head><title>Doc</title></head><body><main><h1>net/http</h1>` +
	`<p>Package http provides HTTP client and server implementations.</p></main></body></html>`

// TestRevalidateNoValidatorsCheck covers the check side of the requirement
// "A source with no validators has a time limit by media class".
func TestRevalidateNoValidatorsCheck(t *testing.T) {
	t.Run("A validator-less page is checked after its limit", func(t *testing.T) {
		var got http.Header
		p, target := tlsSource(t, func(w http.ResponseWriter, r *http.Request) {
			got = r.Header.Clone()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(htmlPage))
		}, "/doc", 1<<20)
		now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
		checked := now.Add(-169 * time.Hour)
		old := &store.URLPin{Ref: target.URL, ContentHash: "an older hash", MediaClass: "html", FetchedAt: checked, CheckedAt: checked}
		if !Due(old, now, testLimits) {
			t.Fatal("a pin checked 169h ago is not due under a 168h limit")
		}
		r := Check(t.Context(), p, Input{Target: target, Pin: old, Now: now, Limits: testLimits, Baseline: now.Add(-400 * time.Hour)})
		if got == nil {
			t.Fatal("the source got no request")
		}
		for _, h := range []string{"If-None-Match", "If-Modified-Since"} {
			if v := got.Get(h); v != "" {
				t.Errorf("the request carries %s %q", h, v)
			}
		}
		if r.Outcome != OutcomeChanged || r.Pin == nil || r.Pin.ContentHash == "" || r.Pin.ContentHash == old.ContentHash {
			t.Fatalf("result %+v, want the hash compare to find a new hash", r)
		}
	})
}
