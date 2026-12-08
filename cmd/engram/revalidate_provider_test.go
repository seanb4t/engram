// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
)

// TestRevalidateProvider proves the request headers of the provider that
// engram worker builds for the revalidation job.
func TestRevalidateProvider(t *testing.T) {
	var got http.Header
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		w.WriteHeader(http.StatusNotModified)
	}))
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
	p := newRevalidateProvider(config.EgressSettings{Allow: allow, Timeout: 5 * time.Second, MaxBytes: 1 << 20},
		egress.Options{TestAllowedCIDRs: []net.IPNet{*lo}, TestPorts: []int{port}, TestRootCAs: pool})
	target, err := allow.Admit(srv.URL+"/doc", []int{port})
	if err != nil {
		t.Fatalf("Admit: %v", err)
	}
	const lm = "Tue, 01 Dec 2026 10:00:00 GMT"
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	pin := &store.URLPin{Ref: target.URL, ETag: `"v1"`, LastModified: lm, ContentHash: "h1", MediaClass: "html", FetchedAt: now.Add(-48 * time.Hour), CheckedAt: now.Add(-48 * time.Hour)}
	limits := revalidate.Limits{MaxAge: 24 * time.Hour, NoValidator: map[string]time.Duration{"other": 720 * time.Hour}}
	revalidate.Check(t.Context(), p, revalidate.Input{Target: target, Pin: pin, Now: now, Limits: limits, Baseline: now.Add(-72 * time.Hour)})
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
}
