// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/egress"
)

// TestFetchWiring runs the production fetcher wiring against a loopback TLS
// server through the egress test seam, so the request headers are the ones
// buildFetcher configures, not values a test supplies.
func TestFetchWiring(t *testing.T) {
	t.Run("The headers of a request", func(t *testing.T) {
		got := make(chan http.Header, 1)
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			got <- req.Header.Clone()
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("text"))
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

		cfg := &config.Config{
			Fetch:  config.FetchConfig{Provider: "builtin", MaxAnswerChars: "2000", ReduceInputChars: "1000", ReduceTimeout: "60s"},
			Egress: config.EgressConfig{AllowedHosts: "pkg.go.dev", Timeout: "10s", MaxBytes: "2097152"},
		}
		cfg.Summarize.Model = "m"
		f, err := buildFetcher(cfg, &egressSeam{
			allow: egress.TestAllowlist("127.0.0.1"),
			opts:  egress.Options{TestAllowedCIDRs: []net.IPNet{*lo}, TestPorts: []int{port}, TestRootCAs: pool},
		})
		if err != nil {
			t.Fatal(err)
		}
		tg, err := egress.Shape(srv.URL+"/doc", f.ports)
		if err != nil {
			t.Fatal(err)
		}
		page, err := f.provider.Fetch(context.Background(), tg)
		if err != nil {
			t.Fatalf("Fetch = %v", err)
		}
		if page.FetchedAt.Nanosecond() != 0 {
			t.Fatalf("FetchedAt = %v, want second precision so the receipt matches source.fetched_at", page.FetchedAt)
		}
		h := <-got
		if h.Get("User-Agent") != "engram-fetch" || h.Get("Cookie") != "" || h.Get("Authorization") != "" {
			t.Fatalf("headers = %v, want User-Agent engram-fetch and no Cookie or Authorization", h)
		}
	})
}
