// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package revalidate

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/store"
)

var checkNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

// page answers 200 with the html page whose main content is body, and the
// headers h.
func page(body string, h map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		for k, v := range h {
			w.Header().Set(k, v)
		}
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>Doc</title></head><body><main><h1>Doc</h1><p>` + body + `</p></main></body></html>`))
	}
}

func status(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

// check runs one Check against h on a loopback TLS server. pin, when not
// nil, gets the canonical URL of the target as its Ref.
func check(t *testing.T, h http.HandlerFunc, pin *store.URLPin, baseline time.Time) Result {
	t.Helper()
	p, target := tlsSource(t, h, "/doc", 1<<20)
	if pin != nil {
		pin.Ref = target.URL
	}
	return Check(t.Context(), p, Input{Target: target, Pin: pin, Now: checkNow, Limits: testLimits, Baseline: baseline})
}

// hashOf returns the main-content hash that the builtin provider gives the
// page of body.
func hashOf(t *testing.T, body string) string {
	t.Helper()
	p, target := tlsSource(t, page(body, nil), "/doc", 1<<20)
	pg, err := p.Fetch(t.Context(), target)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	return pg.Hash
}

func htmlPin(checked time.Duration, etag string) *store.URLPin {
	at := checkNow.Add(-checked)
	return &store.URLPin{ETag: etag, ContentHash: "h1", MediaClass: "html", FetchedAt: at, CheckedAt: at}
}

func TestRevalidateNotModified(t *testing.T) {
	t.Run("Not modified", func(t *testing.T) {
		old := htmlPin(48*time.Hour, `"v1"`)
		want := *old
		r := check(t, status(http.StatusNotModified), old, checkNow.Add(-72*time.Hour))
		if r.Outcome != OutcomeNotModified || r.Stale != "" || r.Pin == nil {
			t.Fatalf("result %+v, want not_modified, a pin and no stale reason", r)
		}
		if r.Pin.ETag != `"v1"` || r.Pin.ContentHash != want.ContentHash || !r.Pin.FetchedAt.Equal(want.FetchedAt) || !r.Pin.CheckedAt.Equal(checkNow) {
			t.Fatalf("pin %+v, want etag \"v1\", hash %s, fetched_at %v and checked_at %v", r.Pin, want.ContentHash, want.FetchedAt, checkNow)
		}
	})
}

func TestRevalidateChanged(t *testing.T) {
	t.Run("Content changed", func(t *testing.T) {
		r := check(t, page("the new text", map[string]string{"ETag": `"v2"`}), htmlPin(48*time.Hour, `"v1"`), checkNow.Add(-72*time.Hour))
		if r.Outcome != OutcomeChanged || r.Stale != store.StaleChanged {
			t.Fatalf("result %+v, want changed with stale reason changed", r)
		}
		if r.Pin.ContentHash != hashOf(t, "the new text") || r.Pin.ETag != `"v2"` || !r.Pin.CheckedAt.Equal(checkNow) {
			t.Fatalf("pin %+v, want the new hash, etag \"v2\" and checked_at %v", r.Pin, checkNow)
		}
	})

	t.Run("Only the validators changed", func(t *testing.T) {
		old := htmlPin(48*time.Hour, `"v1"`)
		old.ContentHash = hashOf(t, "the same text")
		r := check(t, page("the same text", map[string]string{"ETag": `"v2"`}), old, checkNow.Add(-72*time.Hour))
		if r.Outcome != OutcomeUnchanged || r.Stale != "" {
			t.Fatalf("result %+v, want unchanged and no stale reason", r)
		}
		if r.Pin.ETag != `"v2"` || r.Pin.ContentHash != old.ContentHash {
			t.Fatalf("pin %+v, want etag \"v2\" and hash %s", r.Pin, old.ContentHash)
		}
	})

	t.Run("The source is gone", func(t *testing.T) {
		r := check(t, status(http.StatusGone), htmlPin(48*time.Hour, ""), checkNow.Add(-72*time.Hour))
		if r.Outcome != OutcomeGone || r.Stale != store.StaleGone {
			t.Fatalf("result %+v, want gone with stale reason gone", r)
		}
	})
}

func TestRevalidateFailedCheck(t *testing.T) {
	// notChangedOrGone fails the test when r marks the note changed or
	// gone, or does not keep old.
	notChangedOrGone := func(t *testing.T, r Result, class egress.Class, old store.URLPin) {
		t.Helper()
		if r.Outcome != OutcomeFailed || r.Failure != class {
			t.Fatalf("result %+v, want a failed check with class %s", r, class)
		}
		if r.Stale == store.StaleChanged || r.Stale == store.StaleGone {
			t.Fatalf("stale reason %q, want neither changed nor gone", r.Stale)
		}
		if r.Pin == nil || *r.Pin != old {
			t.Fatalf("pin %+v, want the earlier pin %+v", r.Pin, old)
		}
	}

	t.Run("A redirect off the allowlist stops the check", func(t *testing.T) {
		old := htmlPin(2*time.Hour, "")
		r := check(t, func(w http.ResponseWriter, req *http.Request) {
			http.Redirect(w, req, "https://example.com/", http.StatusFound)
		}, old, checkNow.Add(-72*time.Hour))
		notChangedOrGone(t, r, egress.ClassRedirectBlocked, *old)
	})

	t.Run("An allowlisted host that resolves to loopback is refused", func(t *testing.T) {
		// localhost stands in for docs.internal.test: an allowlisted name
		// that resolves to 127.0.0.1. The client has no test seam, so the
		// guard refuses the address before a connection opens.
		allow := egress.TestAllowlist("localhost")
		client := egress.New(allow, 5*time.Second, 1<<20, "engram-revalidate", egress.Options{})
		target, err := allow.Admit("https://localhost/a", nil)
		if err != nil {
			t.Fatalf("Admit: %v", err)
		}
		old := htmlPin(2*time.Hour, "")
		old.Ref = target.URL
		r := Check(t.Context(), fetch.NewBuiltin(client, nil), Input{Target: target, Pin: old, Now: checkNow, Limits: testLimits, Baseline: checkNow.Add(-72 * time.Hour)})
		notChangedOrGone(t, r, egress.ClassBlockedAddress, *old)
	})

	t.Run("A body over the size bound fails the check", func(t *testing.T) {
		p, target := tlsSource(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(strings.Repeat("a", 1<<20+1)))
		}, "/doc", 1<<20)
		old := htmlPin(2*time.Hour, "")
		old.Ref = target.URL
		r := Check(t.Context(), p, Input{Target: target, Pin: old, Now: checkNow, Limits: testLimits, Baseline: checkNow.Add(-72 * time.Hour)})
		notChangedOrGone(t, r, egress.ClassTooLarge, *old)
	})

	t.Run("A server error is not a change", func(t *testing.T) {
		old := htmlPin(2*time.Hour, "")
		r := check(t, status(http.StatusServiceUnavailable), old, checkNow.Add(-72*time.Hour))
		notChangedOrGone(t, r, egress.ClassHTTPError, *old)
	})
}

func TestRevalidateBaseline(t *testing.T) {
	created := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, lastModified, stale string
	}{
		{"Unchanged since the note was stored", "Mon, 30 Nov 2026 08:00:00 GMT", ""},
		{"Changed after the note was stored", "Tue, 01 Dec 2026 12:00:00 GMT", store.StaleChanged},
		{"No Last-Modified on the first check", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := map[string]string{}
			if tc.lastModified != "" {
				h["Last-Modified"] = tc.lastModified
			}
			r := check(t, page("the text", h), nil, created)
			if r.Outcome != OutcomeFirst || r.Pin == nil || r.Pin.ContentHash == "" || r.Pin.LastModified != tc.lastModified {
				t.Fatalf("result %+v, want a first check that records the pin", r)
			}
			if r.Stale != tc.stale {
				t.Fatalf("stale reason %q, want %q", r.Stale, tc.stale)
			}
		})
	}
}

func TestRevalidateUnverified(t *testing.T) {
	timeout := func(t *testing.T, pin *store.URLPin, baseline time.Time) Result {
		t.Helper()
		// A source that answers after the client timeout fails with the
		// class timeout.
		p, target := tlsSourceTimeout(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, "/doc", 50*time.Millisecond)
		if pin != nil {
			pin.Ref = target.URL
		}
		return Check(t.Context(), p, Input{Target: target, Pin: pin, Now: checkNow, Limits: testLimits, Baseline: baseline})
	}
	unauthorized := func(t *testing.T, baseline time.Time) Result {
		t.Helper()
		return check(t, status(http.StatusUnauthorized), nil, baseline)
	}
	for _, tc := range []struct {
		name  string
		run   func(t *testing.T) Result
		class egress.Class
		stale string
	}{
		{"Repeated failures past the limit", func(t *testing.T) Result {
			return timeout(t, htmlPin(200*time.Hour, ""), checkNow.Add(-400*time.Hour))
		}, egress.ClassTimeout, store.StaleUnverified},
		{"One failure inside the limit", func(t *testing.T) Result {
			return timeout(t, htmlPin(2*time.Hour, ""), checkNow.Add(-400*time.Hour))
		}, egress.ClassTimeout, ""},
		{"A pin with validators uses its media-class limit", func(t *testing.T) Result {
			return timeout(t, htmlPin(30*time.Hour, `"v1"`), checkNow.Add(-400*time.Hour))
		}, egress.ClassTimeout, ""},
		{"A source that never answered", func(t *testing.T) Result {
			return unauthorized(t, checkNow.Add(-800*time.Hour))
		}, egress.ClassHTTPError, store.StaleUnverified},
		{"A source that never answered, inside the limit", func(t *testing.T) Result {
			return unauthorized(t, checkNow.Add(-2*time.Hour))
		}, egress.ClassHTTPError, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.run(t)
			if r.Outcome != OutcomeFailed || r.Failure != tc.class || r.Stale != tc.stale {
				t.Fatalf("result %+v, want a failed check with class %s and stale reason %q", r, tc.class, tc.stale)
			}
		})
	}
}
