// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/seanb4t/engram/internal/store"
)

// putStale stores a stale record in scope for owner, changed by mutate, and
// returns its id.
func putStale(t *testing.T, st *store.Store, owner, scope string, mutate func(*store.Memory)) string {
	t.Helper()
	at := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	m := store.Memory{
		ID: uuid.NewString(), Content: "a stale note", Scope: scope, Category: "decision", Owner: owner,
		CreatedAt: at, StaleAt: &at, StaleReason: store.StaleChanged,
	}
	if strings.HasPrefix(scope, "discovery:") {
		m.Category, m.Kind = "discovery", "fact"
		m.Citations = []store.Citation{{Kind: "url", Ref: "https://pkg.go.dev/net/http"}}
	}
	if mutate != nil {
		mutate(&m)
	}
	if err := st.Upsert(context.Background(), m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	return m.ID
}

func findStale(t *testing.T, ms []store.Memory, id string) store.Memory {
	t.Helper()
	i := slices.IndexFunc(ms, func(m store.Memory) bool { return m.ID == id })
	if i < 0 {
		t.Fatalf("result %v does not hold %s", memoryIDs(ms, false), id)
	}
	m := ms[i]
	if m.StaleAt == nil || m.StaleReason != store.StaleChanged {
		t.Fatalf("%s: stale_at=%v stale_reason=%q, want both", id, m.StaleAt, m.StaleReason)
	}
	return m
}

// TestStaleRecall covers the requirement "Stale never hides a record from
// recall".
func TestStaleRecall(t *testing.T) {
	d, st := newOriginDeps(t)
	ctx := context.Background()
	a, b := newOriginOwner("stale-a"), newOriginOwner("stale-b")

	t.Run("A stale record of the owner is recalled", func(t *testing.T) {
		disc, _ := originScopes()
		id := putStale(t, st, a.name, disc, nil)
		got, err := d.searchDiscovery(ctx, a.c, searchDiscoveryArgs{Query: "a stale note", Scope: disc})
		if err != nil {
			t.Fatal(err)
		}
		findStale(t, got, id)
	})

	t.Run("A stale record in each hidden state stays hidden", func(t *testing.T) {
		_, repo := originScopes()
		now := time.Now().UTC()
		past, future := now.Add(-time.Hour), now.Add(time.Hour)
		succ := uuid.NewString()
		for _, mutate := range []func(*store.Memory){
			func(m *store.Memory) { m.ArchivedAt = &past },
			func(m *store.Memory) { m.SupersededBy = &succ },
			func(m *store.Memory) { m.NotAfter = &past },
			func(m *store.Memory) { m.NotBefore = &future },
		} {
			putStale(t, st, a.name, repo, mutate)
		}
		res, err := d.listMemory(ctx, a.c, coreListRequest{Scope: repo, Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Memories) != 0 {
			t.Fatalf("list returned %v, want none", memoryIDs(res.Memories, false))
		}
		want := recallHidden{Total: 4, Archived: 1, Superseded: 1, Expired: 1, Scheduled: 1}
		if res.Hidden == nil || *res.Hidden != want {
			t.Fatalf("recall_gate_hidden = %+v, want %+v", res.Hidden, want)
		}
	})

	t.Run("Stale adds no hidden count", func(t *testing.T) {
		_, repo := originScopes()
		id := putStale(t, st, a.name, repo, nil)
		res, err := d.listMemory(ctx, a.c, coreListRequest{Scope: repo, Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		findStale(t, res.Memories, id)
		if res.Hidden == nil || res.Hidden.Total != 0 {
			t.Fatalf("recall_gate_hidden = %+v, want total 0", res.Hidden)
		}
	})

	t.Run("A shared stale record of another owner is recalled", func(t *testing.T) {
		disc, _ := originScopes()
		id := putStale(t, st, a.name, disc, func(m *store.Memory) { m.Visibility = "shared" })
		got, err := d.searchDiscovery(ctx, b.c, searchDiscoveryArgs{Query: "a stale note", Scope: disc})
		if err != nil {
			t.Fatal(err)
		}
		findStale(t, got, id)
	})

	t.Run("A private stale record of another owner stays invisible", func(t *testing.T) {
		disc, _ := originScopes()
		id := putStale(t, st, a.name, disc, nil)
		got, err := d.searchDiscovery(ctx, b.c, searchDiscoveryArgs{Query: "a stale note", Scope: disc})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(memoryIDs(got, false), id) {
			t.Fatalf("search_discovery returned %s to another owner", id)
		}
		// search_discovery carries no hidden count, so the count is read on
		// the list of the same scope.
		res, err := d.listMemory(ctx, b.c, coreListRequest{Scope: disc, Limit: 20})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Memories) != 0 || res.Hidden == nil || res.Hidden.Total != 0 {
			t.Fatalf("list: %v, recall_gate_hidden %+v, want nothing", memoryIDs(res.Memories, false), res.Hidden)
		}
	})
}
