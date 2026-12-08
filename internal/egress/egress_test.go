// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package egress

import (
	"context"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// rig is a set of loopback TLS servers that the test seam lets a client reach.
type rig struct {
	servers []*httptest.Server
	hits    []*atomic.Int64
	opt     Options
}

func newRig(t *testing.T, handlers ...http.HandlerFunc) *rig {
	t.Helper()
	r := &rig{opt: Options{TestPorts: []int{443}}}
	pool := x509.NewCertPool()
	for _, h := range handlers {
		n := &atomic.Int64{}
		s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			n.Add(1)
			h(w, req)
		}))
		t.Cleanup(s.Close)
		pool.AddCert(s.Certificate())
		r.servers = append(r.servers, s)
		r.hits = append(r.hits, n)
		r.opt.TestPorts = append(r.opt.TestPorts, portOf(t, s.URL))
	}
	_, lo, _ := net.ParseCIDR("127.0.0.1/32")
	r.opt.TestAllowedCIDRs = []net.IPNet{*lo}
	r.opt.TestRootCAs = pool
	return r
}

func portOf(t *testing.T, raw string) int {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	p, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (r *rig) client(maxBytes int64, timeout time.Duration) *Client {
	return New(TestAllowlist("127.0.0.1"), timeout, maxBytes, "engram-fetch", r.opt)
}

func (r *rig) get(t *testing.T, c *Client, i int, path string) (Response, error) {
	t.Helper()
	tg, err := Shape(r.servers[i].URL+path, r.opt.TestPorts)
	if err != nil {
		t.Fatalf("Shape = %v", err)
	}
	return c.Get(context.Background(), tg)
}

func classOf(err error) Class {
	if f, ok := errors.AsType[*Failure](err); ok {
		return f.Class
	}
	return ""
}

func TestEgressRedirects(t *testing.T) {
	t.Run("A redirect to an allowlisted host", func(t *testing.T) {
		var r *rig
		r = newRig(t,
			func(w http.ResponseWriter, req *http.Request) {
				http.Redirect(w, req, r.servers[1].URL+"/x", http.StatusFound)
			},
			func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) },
		)
		resp, err := r.get(t, r.client(1024, 5*time.Second), 0, "/x")
		if err != nil || resp.FinalURL != r.servers[1].URL+"/x" {
			t.Fatalf("got %+v, %v; want the final URL of the second server", resp, err)
		}
	})
	t.Run("A redirect to a host that is not on the allowlist", func(t *testing.T) {
		r := newRig(t, func(w http.ResponseWriter, req *http.Request) {
			http.Redirect(w, req, "https://example.com/", http.StatusFound)
		})
		_, err := r.get(t, r.client(1024, 5*time.Second), 0, "/x")
		if classOf(err) != ClassRedirectBlocked || !strings.Contains(failureOf(t, err).cause.Error(), "allowlist") {
			t.Fatalf("err = %v, want redirect_blocked from the target check", err)
		}
		if f := failureOf(t, err); f.Status != http.StatusFound {
			t.Fatalf("status = %d, want the 302 of the refused hop", f.Status)
		}
	})
	t.Run("A redirect to plain http", func(t *testing.T) {
		r := newRig(t, func(w http.ResponseWriter, req *http.Request) {
			http.Redirect(w, req, "http://127.0.0.1/x", http.StatusFound)
		})
		_, err := r.get(t, r.client(1024, 5*time.Second), 0, "/x")
		if classOf(err) != ClassRedirectBlocked {
			t.Fatalf("err = %v, want redirect_blocked", err)
		}
	})
	t.Run("Four redirect hops", func(t *testing.T) {
		var r *rig
		hop := func(next int) http.HandlerFunc {
			return func(w http.ResponseWriter, req *http.Request) {
				http.Redirect(w, req, r.servers[next].URL+"/x", http.StatusFound)
			}
		}
		r = newRig(t, hop(1), hop(2), hop(3), hop(4),
			func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
		_, err := r.get(t, r.client(1024, 5*time.Second), 0, "/x")
		if classOf(err) != ClassRedirectBlocked {
			t.Fatalf("err = %v, want redirect_blocked", err)
		}
		var sent int64
		for _, h := range r.hits {
			sent += h.Load()
		}
		if sent != 4 || r.hits[4].Load() != 0 {
			t.Fatalf("requests = %d (last server %d), want 4 and 0", sent, r.hits[4].Load())
		}
	})
}

func TestEgressBounds(t *testing.T) {
	t.Run("A slow answer", func(t *testing.T) {
		release := make(chan struct{})
		r := newRig(t, func(_ http.ResponseWriter, req *http.Request) {
			select {
			case <-release:
			case <-req.Context().Done():
			}
		})
		defer close(release)
		_, err := r.get(t, r.client(1024, 100*time.Millisecond), 0, "/")
		if classOf(err) != ClassTimeout {
			t.Fatalf("err = %v, want timeout", err)
		}
	})
	body := func(n int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(strings.Repeat("a", n))) }
	}
	t.Run("A body over the bound", func(t *testing.T) {
		r := newRig(t, body(1025))
		resp, err := r.get(t, r.client(1024, 5*time.Second), 0, "/")
		if classOf(err) != ClassTooLarge || resp.Body != nil {
			t.Fatalf("got %d bytes, %v; want too_large and no body", len(resp.Body), err)
		}
		if f := failureOf(t, err); f.Status != http.StatusOK {
			t.Fatalf("status = %d, want 200", f.Status)
		}
	})
	t.Run("A body at the bound", func(t *testing.T) {
		r := newRig(t, body(1024))
		resp, err := r.get(t, r.client(1024, 5*time.Second), 0, "/")
		if err != nil || len(resp.Body) != 1024 {
			t.Fatalf("got %d bytes, %v; want 1024", len(resp.Body), err)
		}
	})
}

func TestEgressHeaders(t *testing.T) {
	t.Run("The headers of a request", func(t *testing.T) {
		var got []http.Header
		r := newRig(t, func(w http.ResponseWriter, req *http.Request) {
			got = append(got, req.Header.Clone())
			if req.URL.Path == "/start" {
				http.SetCookie(w, &http.Cookie{Name: "s", Value: "v"})
				http.Redirect(w, req, "/end", http.StatusFound)
			}
		})
		if _, err := r.get(t, r.client(1024, 5*time.Second), 0, "/start"); err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 {
			t.Fatalf("requests = %d, want 2", len(got))
		}
		for _, h := range got {
			if h.Get("User-Agent") != "engram-fetch" || h.Get("Cookie") != "" || h.Get("Authorization") != "" {
				t.Fatalf("headers = %v, want the engram-fetch User-Agent and no credential", h)
			}
		}
	})
}

func TestEgressValidators(t *testing.T) {
	cases := []struct {
		name, etag, want string
	}{
		{"A short ETag", `"v1"`, `"v1"`},
		{"An ETag of 256 bytes", strings.Repeat("a", 256), strings.Repeat("a", 256)},
		{"An ETag of 257 bytes", strings.Repeat("a", 257), ""},
		{"An ETag with a byte outside printable ASCII", "v\u00e91", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("ETag", tc.etag)
				w.Header().Set("Last-Modified", tc.etag)
				_, _ = w.Write([]byte("text"))
			})
			resp, err := r.get(t, r.client(1024, 5*time.Second), 0, "/")
			if err != nil || resp.ETag != tc.want || resp.LastModified != tc.want {
				t.Fatalf("ETag=%q LastModified=%q err=%v, want %q", resp.ETag, resp.LastModified, err, tc.want)
			}
		})
	}
}

func TestEgressConditional(t *testing.T) {
	const lm = "Tue, 01 Dec 2026 10:00:00 GMT"
	headersOf := func(t *testing.T, opts ...GetOption) http.Header {
		t.Helper()
		var got http.Header
		r := newRig(t, func(w http.ResponseWriter, req *http.Request) {
			got = req.Header.Clone()
			_, _ = w.Write([]byte("text"))
		})
		tg, err := Shape(r.servers[0].URL+"/", r.opt.TestPorts)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.client(1024, 5*time.Second).Get(context.Background(), tg, opts...); err != nil {
			t.Fatal(err)
		}
		return got
	}
	t.Run("Both validators are sent", func(t *testing.T) {
		h := headersOf(t, WithValidators(`"v1"`, lm))
		if h.Get("If-None-Match") != `"v1"` || h.Get("If-Modified-Since") != lm {
			t.Fatalf("headers = %v, want both validators", h)
		}
	})
	t.Run("No option sends no conditional header", func(t *testing.T) {
		h := headersOf(t)
		if _, ok := h["If-None-Match"]; ok {
			t.Fatalf("headers = %v, want no If-None-Match", h)
		}
		if _, ok := h["If-Modified-Since"]; ok {
			t.Fatalf("headers = %v, want no If-Modified-Since", h)
		}
	})
	t.Run("Empty validators send no header", func(t *testing.T) {
		h := headersOf(t, WithValidators("", ""))
		if _, ok := h["If-None-Match"]; ok {
			t.Fatalf("headers = %v, want no If-None-Match", h)
		}
		if _, ok := h["If-Modified-Since"]; ok {
			t.Fatalf("headers = %v, want no If-Modified-Since", h)
		}
	})
	t.Run("An etag alone sends only If-None-Match", func(t *testing.T) {
		h := headersOf(t, WithValidators(`"v1"`, ""))
		if h.Get("If-None-Match") != `"v1"` {
			t.Fatalf("headers = %v, want If-None-Match", h)
		}
		if _, ok := h["If-Modified-Since"]; ok {
			t.Fatalf("headers = %v, want no If-Modified-Since", h)
		}
	})
	t.Run("A 304 answer ends as http_error with status 304", func(t *testing.T) {
		r := newRig(t, func(w http.ResponseWriter, req *http.Request) {
			if req.Header.Get("If-None-Match") == `"v1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			_, _ = w.Write([]byte("text"))
		})
		tg, err := Shape(r.servers[0].URL+"/", r.opt.TestPorts)
		if err != nil {
			t.Fatal(err)
		}
		_, err = r.client(1024, 5*time.Second).Get(context.Background(), tg, WithValidators(`"v1"`, ""))
		if f, ok := errors.AsType[*Failure](err); !ok || f.Class != ClassHTTPError || f.Status != http.StatusNotModified {
			t.Fatalf("err = %v, want http_error with status 304", err)
		}
	})
}

func TestEgressFailureClass(t *testing.T) {
	t.Run("A 404 answer", func(t *testing.T) {
		r := newRig(t, http.NotFound)
		_, err := r.get(t, r.client(1024, 5*time.Second), 0, "/")
		if f, ok := errors.AsType[*Failure](err); !ok || f.Class != ClassHTTPError || f.Status != 404 {
			t.Fatalf("err = %v, want http_error with status 404", err)
		}
	})
	t.Run("A refused connection", func(t *testing.T) {
		r := newRig(t, http.NotFound)
		r.servers[0].Close()
		_, err := r.get(t, r.client(1024, 5*time.Second), 0, "/")
		if classOf(err) != ClassNetwork {
			t.Fatalf("err = %v, want network", err)
		}
	})
}

// TestEgressBlockedAddress runs with no test seam: the guard refuses the
// address in the dial hook, before a connection opens, so no listener is needed.
func TestEgressBlockedAddress(t *testing.T) {
	for name, host := range map[string]string{
		"An allowlisted host resolves to loopback":                   "127.0.0.1",
		"An allowlisted host resolves to the cloud metadata address": "169.254.169.254",
	} {
		t.Run(name, func(t *testing.T) {
			c := New(TestAllowlist(host), 5*time.Second, 1024, "engram-fetch", Options{})
			tg, err := Shape("https://"+host+"/", nil)
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Get(context.Background(), tg)
			if f, ok := errors.AsType[*Failure](err); !ok || f.Class != ClassBlockedAddress || f.Status != 0 {
				t.Fatalf("err = %v, want blocked_address and no status", err)
			}
		})
	}
}

// failureOf returns the *Failure in err's chain, or fails the test.
func failureOf(t *testing.T, err error) *Failure {
	t.Helper()
	f, ok := errors.AsType[*Failure](err)
	if !ok {
		t.Fatalf("err = %v, want a *Failure", err)
	}
	return f
}

// TestEgressHTTP2 covers a source host that offers HTTP/2, as most public
// documentation hosts do: the client speaks the protocol that TLS agreed.
func TestEgressHTTP2(t *testing.T) {
	var proto atomic.Value
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		proto.Store(req.Proto)
		_, _ = w.Write([]byte("ok"))
	}))
	s.EnableHTTP2 = true
	s.StartTLS()
	t.Cleanup(s.Close)
	pool := x509.NewCertPool()
	pool.AddCert(s.Certificate())
	_, lo, _ := net.ParseCIDR("127.0.0.1/32")
	opt := Options{TestPorts: []int{443, portOf(t, s.URL)}, TestAllowedCIDRs: []net.IPNet{*lo}, TestRootCAs: pool}
	tg, err := Shape(s.URL+"/x", opt.TestPorts)
	if err != nil {
		t.Fatalf("Shape = %v", err)
	}
	resp, err := New(TestAllowlist("127.0.0.1"), 5*time.Second, 1024, "engram-fetch", opt).Get(context.Background(), tg)
	if err != nil {
		t.Fatalf("Get = %v, want the page", err)
	}
	if resp.Status != http.StatusOK || proto.Load() != "HTTP/2.0" {
		t.Fatalf("status %d over %v, want 200 over HTTP/2.0", resp.Status, proto.Load())
	}
}
