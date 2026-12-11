// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package worker

import (
	"net/http"
	"testing"
	"time"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/fetch"
	"github.com/seanb4t/engram/internal/store"
)

// TestRevalidateUnverifiedJob covers the requirement "A source that keeps
// failing becomes stale after its limit" on the stored note: the job run
// writes the reason that the check gives, or none.
func TestRevalidateUnverifiedJob(t *testing.T) {
	const ref = "https://pkg.go.dev/net/http"
	e := newJobEnv(t)
	timeout := func(egress.Target) (fetch.Page, error) {
		return fetch.Page{}, &egress.Failure{Class: egress.ClassTimeout}
	}
	unauthorized := func(egress.Target) (fetch.Page, error) {
		return fetch.Page{}, &egress.Failure{Class: egress.ClassHTTPError, Status: http.StatusUnauthorized}
	}
	pinned := func(checked time.Duration, etag string) func(*store.Memory) {
		return func(m *store.Memory) {
			m.URLPins = []store.URLPin{{
				Ref: ref, ETag: etag, MediaClass: "html", ContentHash: "h1",
				FetchedAt: e.now.Add(-checked), CheckedAt: e.now.Add(-checked),
			}}
		}
	}
	created := func(age time.Duration) func(*store.Memory) {
		return func(m *store.Memory) { m.CreatedAt = e.now.Add(-age) }
	}

	for _, tc := range []struct {
		name   string
		mutate func(*store.Memory)
		answer func(egress.Target) (fetch.Page, error)
		want   string
	}{
		{"Repeated failures past the limit", pinned(200*time.Hour, ""), timeout, store.StaleUnverified},
		{"One failure inside the limit", pinned(2*time.Hour, ""), timeout, ""},
		{"A pin with validators uses its media-class limit", pinned(30*time.Hour, `"v1"`), timeout, ""},
		{"A source that never answered", created(800 * time.Hour), unauthorized, store.StaleUnverified},
		{"A source that never answered, inside the limit", created(2 * time.Hour), unauthorized, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := e.putMarked(ref, e.now.Add(-time.Minute), tc.mutate)
			e.run(e.st, &scriptedSource{answer: tc.answer}, pkgSettings(t, 10))
			got := e.get(id)
			if got.StaleReason != tc.want || (got.StaleAt != nil) != (tc.want != "") {
				t.Fatalf("stale_reason %q, stale_at %v, want reason %q", got.StaleReason, got.StaleAt, tc.want)
			}
			if got.RevalidateRequestedAt != nil {
				t.Fatalf("the mark is still set: %v", got.RevalidateRequestedAt)
			}
		})
	}
}
