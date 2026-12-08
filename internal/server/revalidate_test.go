// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/metric/noop"

	"github.com/seanb4t/engram/internal/egress"
	"github.com/seanb4t/engram/internal/flags"
	"github.com/seanb4t/engram/internal/revalidate"
	"github.com/seanb4t/engram/internal/store"
)

const markRef = "https://pkg.go.dev/net/http"

var markLimits = revalidate.Limits{
	MaxAge:      24 * time.Hour,
	NoValidator: map[string]time.Duration{"html": 168 * time.Hour, "pdf": 2160 * time.Hour, "text": 720 * time.Hour, "other": 720 * time.Hour},
}

// newFlagClient returns a flag client with worker.revalidate set to on or
// off.
func newRevalidateFlags(t *testing.T, on bool) *flags.Client {
	t.Helper()
	variant := "off"
	if on {
		variant = "on"
	}
	c, err := flags.New(context.Background(), flags.Declared, flags.Options{
		Rules: `{"worker.revalidate":{"default":"` + variant + `"}}`, MeterProvider: noop.NewMeterProvider(),
	})
	if err != nil {
		t.Fatalf("flags.New: %v", err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	return c
}

func mustAllowlist(t *testing.T, list string) egress.Allowlist {
	t.Helper()
	a, err := egress.ParseAllowlist(list)
	if err != nil {
		t.Fatalf("ParseAllowlist: %v", err)
	}
	return a
}

// newMarkDeps builds deps on a real store with a running mark queue, the
// allowlist pkg.go.dev and the flag worker.revalidate on.
func newMarkDeps(t *testing.T) (*deps, *store.Store) {
	t.Helper()
	d, st := newOriginDeps(t)
	d.flags = newRevalidateFlags(t, true)
	d.revalidateRules = revalidateRules{allow: mustAllowlist(t, "pkg.go.dev"), limits: markLimits}
	d.revalidateQueue = newIDQueue(1, 64, nil, st.MarkRevalidation)
	d.revalidateQueue.Start(context.Background())
	t.Cleanup(func() { d.revalidateQueue.Shutdown(context.Background()) })
	return d, st
}

// putNote stores a discovery of owner in scope that cites ref, changed by
// mutate, and returns its id.
func putNote(t *testing.T, st *store.Store, owner, scope, ref string, mutate func(*store.Memory)) string {
	t.Helper()
	m := store.Memory{
		ID: uuid.NewString(), Content: "a note about a doc", Scope: scope, Category: "discovery", Kind: "source",
		Owner: owner, Actor: owner, CreatedAt: time.Now().UTC().Truncate(time.Second).Add(-time.Hour),
		Citations: []store.Citation{{Kind: "url", Ref: ref}},
	}
	if mutate != nil {
		mutate(&m)
	}
	if err := st.Upsert(context.Background(), m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	return m.ID
}

// markOf waits for the mark queue and returns the mark of id.
func markOf(t *testing.T, d *deps, st *store.Store, id string) *time.Time {
	t.Helper()
	d.revalidateQueue.Wait()
	return mustGet(t, st, id).RevalidateRequestedAt
}

func wantMarked(t *testing.T, d *deps, st *store.Store, id string) {
	t.Helper()
	if markOf(t, d, st, id) == nil {
		t.Fatalf("%s has no revalidate_requested_at", id)
	}
}

func wantUnmarked(t *testing.T, d *deps, st *store.Store, id string) {
	t.Helper()
	if m := markOf(t, d, st, id); m != nil {
		t.Fatalf("%s carries revalidate_requested_at %v", id, m)
	}
}

// captureLog sends the default logger to a buffer for the rest of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// TestRevalidateMark covers the requirement "A lookup marks a due note for
// revalidation", and the scenarios of "Only allowlisted https sources are
// fetched" that refuse a URL.
func TestRevalidateMark(t *testing.T) {
	d, st := newMarkDeps(t)
	ctx := context.Background()
	a, b := newOriginOwner("mark-a"), newOriginOwner("mark-b")
	search := func(t *testing.T, o originOwner, args searchDiscoveryArgs) []store.Memory {
		t.Helper()
		ms, err := d.searchDiscovery(ctx, o.c, args)
		if err != nil {
			t.Fatalf("searchDiscovery: %v", err)
		}
		return ms
	}
	query := func(t *testing.T, o originOwner, scope string) []store.Memory {
		t.Helper()
		return search(t, o, searchDiscoveryArgs{Query: "a note about a doc", Scope: scope})
	}

	t.Run("A note never checked is marked", func(t *testing.T) {
		disc, _ := originScopes()
		id := putNote(t, st, a.name, disc, markRef, nil)
		if got := query(t, a, disc); !slices.Contains(memoryIDs(got, false), id) {
			t.Fatalf("search returned %v, want %s", memoryIDs(got, false), id)
		}
		wantMarked(t, d, st, id)
	})

	t.Run("A lookup by URL marks the note", func(t *testing.T) {
		disc, _ := originScopes()
		ref := markRef + "?run=" + uuid.NewString()
		id := putNote(t, st, a.name, disc, ref, nil)
		if got := search(t, a, searchDiscoveryArgs{URL: ref}); !slices.Contains(memoryIDs(got, false), id) {
			t.Fatalf("lookup by url returned %v, want %s", memoryIDs(got, false), id)
		}
		wantMarked(t, d, st, id)
	})

	t.Run("A recent check is not marked again", func(t *testing.T) {
		disc, _ := originScopes()
		hourAgo := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
		id := putNote(t, st, a.name, disc, markRef, func(m *store.Memory) {
			m.RevalidatedAt = &hourAgo
			m.URLPins = []store.URLPin{{Ref: markRef, ETag: `"v1"`, MediaClass: "html", FetchedAt: hourAgo, CheckedAt: hourAgo}}
		})
		query(t, a, disc)
		wantUnmarked(t, d, st, id)
	})

	t.Run("An open mark is not written twice", func(t *testing.T) {
		disc, _ := originScopes()
		first := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
		id := putNote(t, st, a.name, disc, markRef, func(m *store.Memory) { m.RevalidateRequestedAt = &first })
		for range 3 {
			query(t, a, disc)
		}
		if got := markOf(t, d, st, id); got == nil || !got.Equal(first) {
			t.Fatalf("mark = %v, want %v", got, first)
		}
	})

	t.Run("A record that is not a discovery is never marked", func(t *testing.T) {
		_, repo := originScopes()
		id := putNote(t, st, a.name, repo, markRef, func(m *store.Memory) { m.Category, m.Kind = "decision", "" })
		if _, err := d.getMemory(ctx, a.c, idArgs{ID: id}); err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		wantUnmarked(t, d, st, id)
	})

	t.Run("A shared note found by another caller is marked", func(t *testing.T) {
		disc, _ := originScopes()
		id := putNote(t, st, a.name, disc, markRef, func(m *store.Memory) { m.Visibility = "shared" })
		if got := query(t, b, disc); !slices.Contains(memoryIDs(got, false), id) {
			t.Fatalf("search by B returned %v, want %s", memoryIDs(got, false), id)
		}
		wantMarked(t, d, st, id)
		if m := mustGet(t, st, id); m.Owner != a.name || m.Actor != a.name {
			t.Fatalf("owner=%q actor=%q, want %q", m.Owner, m.Actor, a.name)
		}
	})

	t.Run("A record in a hidden state is not marked by recall", func(t *testing.T) {
		disc, _ := originScopes()
		now := time.Now().UTC()
		past, future := now.Add(-time.Hour), now.Add(time.Hour)
		succ := uuid.NewString()
		ids := make([]string, 0, 4)
		for _, mutate := range []func(*store.Memory){
			func(m *store.Memory) { m.ArchivedAt = &past },
			func(m *store.Memory) { m.SupersededBy = &succ },
			func(m *store.Memory) { m.NotAfter = &past },
			func(m *store.Memory) { m.NotBefore = &future },
		} {
			ids = append(ids, putNote(t, st, a.name, disc, markRef, mutate))
		}
		if got := query(t, a, disc); len(got) != 0 {
			t.Fatalf("search returned %v, want none", memoryIDs(got, false))
		}
		for _, id := range ids {
			wantUnmarked(t, d, st, id)
		}
	})

	t.Run("A hidden record fetched by id is marked", func(t *testing.T) {
		disc, _ := originScopes()
		past := time.Now().UTC().Add(-time.Hour)
		id := putNote(t, st, a.name, disc, markRef, func(m *store.Memory) { m.ArchivedAt = &past })
		if _, err := d.getMemory(ctx, a.c, idArgs{ID: id}); err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		wantMarked(t, d, st, id)
	})

	t.Run("A private note of another owner is never marked", func(t *testing.T) {
		disc, _ := originScopes()
		id := putNote(t, st, a.name, disc, markRef, nil)
		if _, err := d.getMemory(ctx, b.c, idArgs{ID: id}); !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("getMemory by B: %v, want not found", err)
		}
		wantUnmarked(t, d, st, id)
	})

	// The refused URLs: each lookup succeeds, no mark is written and the
	// log holds no password.
	for _, tc := range []struct{ name, allow, ref string }{
		{"A host off the allowlist is never fetched", "pkg.go.dev", "https://example.org/page"},
		{"A subdomain is not covered by its parent", "go.dev", markRef},
		{"An http URL is never fetched", "pkg.go.dev", "http://pkg.go.dev/net/http"},
		{"A URL with user information is never fetched", "pkg.go.dev", "https://user:secret@pkg.go.dev/x"},
		{"A port other than 443 is never fetched", "pkg.go.dev", "https://pkg.go.dev:8443/x"},
		{"An unparseable URL is never fetched", "pkg.go.dev", "https://[::1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logs := captureLog(t)
			prev := d.revalidateRules
			d.revalidateRules.allow = mustAllowlist(t, tc.allow)
			t.Cleanup(func() { d.revalidateRules = prev })
			disc, _ := originScopes()
			id := putNote(t, st, a.name, disc, tc.ref, nil)
			if got := query(t, a, disc); !slices.Contains(memoryIDs(got, false), id) {
				t.Fatalf("search returned %v, want %s", memoryIDs(got, false), id)
			}
			if _, err := d.getMemory(ctx, a.c, idArgs{ID: id}); err != nil {
				t.Fatalf("getMemory: %v", err)
			}
			wantUnmarked(t, d, st, id)
			if strings.Contains(logs.String(), "secret") {
				t.Fatalf("the log holds the password:\n%s", logs.String())
			}
		})
	}
}

// TestRevalidateQueueDrain proves that the shutdown of the server drains the
// mark queue: each enqueued id is written before drainQueues returns.
func TestRevalidateQueueDrain(t *testing.T) {
	rec := &usageQueueRecorder{}
	q := newIDQueue(1, 8, nil, rec.fill)
	q.Start(context.Background())
	d := &deps{revalidateQueue: q}
	ids := []string{"id-1", "id-2", "id-3"}
	for _, id := range ids {
		q.tryEnqueue(id)
	}
	d.drainQueues(context.Background())
	if got := rec.recorded(); !slices.Equal(got, ids) {
		t.Fatalf("written before drainQueues returned: %v, want %v", got, ids)
	}
	q.mu.RLock()
	closed := q.closed
	q.mu.RUnlock()
	if !closed {
		t.Fatal("drainQueues left the mark queue open")
	}
}

// TestRevalidateNoValidators covers the serve side of the requirement "A
// source with no validators has a time limit by media class".
func TestRevalidateNoValidators(t *testing.T) {
	d, st := newMarkDeps(t)
	a := newOriginOwner("novalidators")

	t.Run("A validator-less page is not checked before its limit", func(t *testing.T) {
		disc, _ := originScopes()
		checked := time.Now().UTC().Truncate(time.Second).Add(-100 * time.Hour)
		id := putNote(t, st, a.name, disc, markRef, func(m *store.Memory) {
			m.URLPins = []store.URLPin{{Ref: markRef, ContentHash: "h1", MediaClass: "html", FetchedAt: checked, CheckedAt: checked}}
		})
		if _, err := d.searchDiscovery(context.Background(), a.c, searchDiscoveryArgs{Query: "a note about a doc", Scope: disc}); err != nil {
			t.Fatalf("searchDiscovery: %v", err)
		}
		wantUnmarked(t, d, st, id)
	})
}

// TestRevalidateDisabled covers the serve side of the requirement
// "Revalidation is off until the operator turns it on". The serve role
// sends no request of its own for a citation: its only revalidation write
// is the mark, so no mark means no later request.
func TestRevalidateDisabled(t *testing.T) {
	t.Run("Default install fetches nothing", func(t *testing.T) {
		d, st := newMarkDeps(t)
		client, err := flags.New(context.Background(), flags.Declared, flags.Options{MeterProvider: noop.NewMeterProvider()})
		if err != nil {
			t.Fatal(err)
		}
		d.flags = client
		a := newOriginOwner("disabled-default")
		disc, _ := originScopes()
		id := putNote(t, st, a.name, disc, markRef, nil)
		for range 10 {
			if _, err := d.searchDiscovery(context.Background(), a.c, searchDiscoveryArgs{Query: "a note about a doc", Scope: disc}); err != nil {
				t.Fatalf("searchDiscovery: %v", err)
			}
		}
		wantUnmarked(t, d, st, id)
		if m := mustGet(t, st, id); m.StaleAt != nil || len(m.URLPins) != 0 {
			t.Fatalf("stale_at=%v url_pins=%v, want none", m.StaleAt, m.URLPins)
		}
	})

	t.Run("The flag turns off while the worker runs", func(t *testing.T) {
		d, st := newMarkDeps(t)
		a := newOriginOwner("disabled-switch")
		disc, _ := originScopes()
		first := putNote(t, st, a.name, disc, markRef, nil)
		if _, err := d.getMemory(context.Background(), a.c, idArgs{ID: first}); err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		wantMarked(t, d, st, first)
		// The flag is read at each lookup, so a new client that resolves
		// it to off is the provider turning it off.
		d.flags = newRevalidateFlags(t, false)
		second := putNote(t, st, a.name, disc, markRef, nil)
		if _, err := d.getMemory(context.Background(), a.c, idArgs{ID: second}); err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		wantUnmarked(t, d, st, second)
	})
}
