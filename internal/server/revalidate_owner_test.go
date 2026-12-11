// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"testing"
	"time"

	"github.com/seanb4t/engram/internal/store"
)

// staleNote stores a source note for o and gives it the state that the
// revalidation job writes: a pin, a stale mark with reason changed and an
// open mark.
func staleNote(t *testing.T, d *deps, st *store.Store, o originOwner, sc string) string {
	t.Helper()
	ctx := context.Background()
	id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(sc))
	m, err := st.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	at := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	m.URLPins = []store.URLPin{{Ref: originURLCite.Ref, ContentHash: "sha256:old", MediaClass: "html", FetchedAt: at, CheckedAt: at}}
	m.StaleAt, m.StaleReason, m.RevalidateRequestedAt, m.RevalidatedAt = &at, store.StaleChanged, &at, &at
	vec, err := d.em.Embed(ctx, store.EmbedText(m.Content, m.Tags, m.Queries))
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if err := st.Upsert(ctx, m, vec); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	return id
}

func mustGet(t *testing.T, st *store.Store, id string) store.Memory {
	t.Helper()
	m, err := st.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get %s: %v", id, err)
	}
	return m
}

// wantCleared asserts that an owner write removed the stale state, the pins
// and the open mark, and set the baseline to a time inside [from, now].
func wantCleared(t *testing.T, m store.Memory, from time.Time) {
	t.Helper()
	if m.StaleAt != nil || m.StaleReason != "" || len(m.URLPins) != 0 || m.RevalidateRequestedAt != nil {
		t.Fatalf("stale_at=%v stale_reason=%q url_pins=%v mark=%v, want none",
			m.StaleAt, m.StaleReason, m.URLPins, m.RevalidateRequestedAt)
	}
	if b := m.SourceBaselineAt; b == nil || b.Before(from) || b.After(time.Now().Add(time.Second)) {
		t.Fatalf("baseline = %v, want the write time (after %v)", b, from)
	}
}

func wantStale(t *testing.T, m store.Memory) {
	t.Helper()
	if m.StaleAt == nil || m.StaleReason != store.StaleChanged {
		t.Fatalf("stale_at=%v stale_reason=%q, want the stale state kept", m.StaleAt, m.StaleReason)
	}
}

// TestRevalidateOwnerWrite covers the requirement "An explicit owner write
// clears the stale state".
func TestRevalidateOwnerWrite(t *testing.T) {
	d, st := newOriginDeps(t)
	o := newOriginOwner("owner-write")
	ctx := context.Background()

	t.Run("Update with new content", func(t *testing.T) {
		disc, _ := originScopes()
		id := staleNote(t, d, st, o, disc)
		from := time.Now().Truncate(time.Second)
		content := "a new note about the doc"
		if _, err := d.updateMemory(ctx, o.c, updateArgs{ID: id, Content: &content}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		wantCleared(t, mustGet(t, st, id), from)
	})

	t.Run("Update with the same content clears the stale state", func(t *testing.T) {
		disc, _ := originScopes()
		id := staleNote(t, d, st, o, disc)
		from := time.Now().Truncate(time.Second)
		content := mustGet(t, st, id).Content
		if _, err := d.updateMemory(ctx, o.c, updateArgs{ID: id, Content: &content}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		wantCleared(t, mustGet(t, st, id), from)
	})

	t.Run("A replace by id clears the stale state", func(t *testing.T) {
		disc, _ := originScopes()
		id := staleNote(t, d, st, o, disc)
		from := time.Now().Truncate(time.Second)
		a := sourceNote(disc)
		a.ID = id
		mustStoreDiscovery(t, d, o.c, a)
		wantCleared(t, mustGet(t, st, id), from)
	})

	t.Run("Update of tags only keeps the stale state", func(t *testing.T) {
		disc, _ := originScopes()
		id := staleNote(t, d, st, o, disc)
		tags := []string{"reviewed"}
		if _, err := d.updateMemory(ctx, o.c, updateArgs{ID: id, Tags: &tags}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		wantStale(t, mustGet(t, st, id))
	})

	t.Run("A superseding note starts fresh", func(t *testing.T) {
		disc, _ := originScopes()
		n1 := staleNote(t, d, st, o, disc)
		a := sourceNote(disc)
		a.Supersedes = []string{n1}
		n2, _ := mustStoreDiscovery(t, d, o.c, a)
		if m := mustGet(t, st, n2); m.StaleAt != nil || m.StaleReason != "" {
			t.Fatalf("N2 stale_at=%v stale_reason=%q, want none", m.StaleAt, m.StaleReason)
		}
		wantStale(t, mustGet(t, st, n1))
	})

	t.Run("A tags-only update keeps a concurrent job write", func(t *testing.T) {
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		cur, err := st.FetchForUpdate(ctx, id, o.c.Subj)
		if err != nil {
			t.Fatalf("FetchForUpdate: %v", err)
		}
		job := mustGet(t, st, id)
		at := time.Now().UTC().Truncate(time.Second)
		job.StaleAt, job.StaleReason = &at, store.StaleChanged
		vec, err := d.em.Embed(ctx, store.EmbedText(job.Content, job.Tags, job.Queries))
		if err != nil {
			t.Fatalf("Embed: %v", err)
		}
		if err := st.Upsert(ctx, job, vec); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		tags := []string{"reviewed"}
		if err := st.Update(ctx, cur, cur.Content, nil, &tags, nil, false, vec); err != nil {
			t.Fatalf("Update: %v", err)
		}
		wantStale(t, mustGet(t, st, id))
	})
}
