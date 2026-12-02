// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/egress"
)

// wiringFetcher builds the production fetcher with buildFetcher against a
// loopback TLS page server, through the egress test seam. modelURL is the
// chat gateway, and maxAnswer is ENGRAM_FETCH_MAX_ANSWER_CHARS.
func wiringFetcher(t *testing.T, page http.HandlerFunc, modelURL, maxAnswer string) (*fetcher, string) {
	t.Helper()
	srv := httptest.NewTLSServer(page)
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
		Fetch:  config.FetchConfig{Provider: "builtin", MaxAnswerChars: maxAnswer, ReduceInputChars: "1000", ReduceTimeout: "60s"},
		Egress: config.EgressConfig{AllowedHosts: "pkg.go.dev", Timeout: "10s", MaxBytes: "2097152"},
	}
	cfg.Summarize.Model = "m"
	cfg.OpenAI.BaseURL = modelURL
	f, err := buildFetcher(cfg, &egressSeam{
		allow: egress.TestAllowlist("127.0.0.1"),
		opts:  egress.Options{TestAllowedCIDRs: []net.IPNet{*lo}, TestPorts: []int{port}, TestRootCAs: pool},
	})
	if err != nil {
		t.Fatal(err)
	}
	return f, srv.URL
}

func (f *fetcher) wiringGet(t *testing.T, rawURL string) (egress.Target, error) {
	t.Helper()
	return egress.Shape(rawURL, f.ports)
}

// TestFetchWiring runs the production fetcher wiring, so the request
// headers, the page facts and the answer bound are the ones buildFetcher
// configures, not values a test supplies.
func TestFetchWiring(t *testing.T) {
	t.Run("The headers of a request", func(t *testing.T) {
		got := make(chan http.Header, 1)
		f, base := wiringFetcher(t, func(w http.ResponseWriter, req *http.Request) {
			got <- req.Header.Clone()
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("text"))
		}, "http://127.0.0.1:1", "2000")
		tg, err := f.wiringGet(t, base+"/doc")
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
	t.Run("The facts of a documentation page", func(t *testing.T) {
		f, base := wiringFetcher(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("ETag", `"v1"`)
			w.Header().Set("Last-Modified", "Mon, 30 Nov 2026 10:00:00 GMT")
			_, _ = w.Write([]byte("The default client has no timeout."))
		}, "http://127.0.0.1:1", "2000")
		tg, err := f.wiringGet(t, base+"/doc")
		if err != nil {
			t.Fatal(err)
		}
		page, err := f.provider.Fetch(context.Background(), tg)
		if err != nil {
			t.Fatalf("Fetch = %v", err)
		}
		sum := sha256.Sum256([]byte("The default client has no timeout."))
		if page.URL != base+"/doc" || page.FinalURL != base+"/doc" || page.Status != 200 || page.ETag != `"v1"` ||
			page.LastModified != "Mon, 30 Nov 2026 10:00:00 GMT" || page.Media != egress.MediaText ||
			page.Text != "The default client has no timeout." || page.Hash != hex.EncodeToString(sum[:]) {
			t.Fatalf("page = %+v, want the URL, status 200, the validators, the text media class, the text and its SHA-256", page)
		}
	})
	t.Run("A 404 answer", func(t *testing.T) {
		f, base := wiringFetcher(t, http.NotFound, "http://127.0.0.1:1", "2000")
		tg, err := f.wiringGet(t, base+"/missing")
		if err != nil {
			t.Fatal(err)
		}
		page, err := f.provider.Fetch(context.Background(), tg)
		if fe, ok := errors.AsType[*egress.Failure](err); !ok || fe.Class != egress.ClassHTTPError {
			t.Fatalf("err = %v, want http_error", err)
		}
		if page.Status != 404 || page.FinalURL != base+"/missing" || page.Hash != "" {
			t.Fatalf("page = %+v, want status 404, the final URL and no hash", page)
		}
	})
	t.Run("ENGRAM_FETCH_MAX_ANSWER_CHARS bounds the answer", func(t *testing.T) {
		model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
				"message": map[string]any{"role": "assistant", "content": strings.Repeat("é", 300)},
			}}})
			_, _ = w.Write(b)
		}))
		t.Cleanup(model.Close)
		f, _ := wiringFetcher(t, http.NotFound, model.URL, "100")
		answer, err := f.reducer.Reduce(context.Background(), "q", "page text")
		if err != nil {
			t.Fatalf("Reduce = %v", err)
		}
		if n := utf8.RuneCountInString(answer); n != 100 || !utf8.ValidString(answer) {
			t.Fatalf("answer has %d runes (valid UTF-8 %v), want 100", n, utf8.ValidString(answer))
		}
	})
}
