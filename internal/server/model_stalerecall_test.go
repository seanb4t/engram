// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// staleRecall is what every recall lane returns for one state of the store:
// the result ids and the hidden counts.
type staleRecall struct {
	List, Search, Scheduled, Discovery []string
	ListHidden, SearchHidden           recallHidden
}

func memoryIDs(ms []store.Memory, sorted bool) []string {
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.ID
	}
	if sorted {
		slices.Sort(ids)
	}
	return ids
}

// TestModelStaleRecall is the recall model of TestModelRecallHidden with a
// stale flag added (design D12 of discovery-source-revalidation). Each
// recall result and each hidden count is the same with the stale flag set as
// with it unset.
func TestModelStaleRecall(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	st := newTestStore(t, storetest.Dial(t, storetest.RecvLimit), testCollection("model_stalerecall"), store.WithClock(clock))
	if err := st.EnsureCollection(ctx, 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	d := &deps{st: st, em: fakeEmbedder{}, now: clock}
	const owner, other = "model-stale-a", "model-stale-b"
	c := parityMCPCaller(t, owner, owner)
	run := uuid.NewString()
	var checks atomic.Uint32

	rapid.Check(t, func(t *rapid.T) {
		check := checks.Add(1)
		scope := fmt.Sprintf("model-stale:%s:%d", run, check)
		disc := fmt.Sprintf("discovery:repo:model-stale-%s-%d", run, check)
		defer func() {
			for _, sc := range []string{scope, disc} {
				_ = st.DeleteAll(ctx, sc, store.Authenticated(owner))
				_ = st.DeleteAll(ctx, sc, store.Authenticated(other))
			}
		}()
		n := rapid.IntRange(1, 8).Draw(t, "records")
		records := make([]store.Memory, 0, n)
		stale := make([]bool, 0, n)
		for i := range n {
			m := store.Memory{
				ID: uuid.NewString(), Content: "stale model", Scope: scope, Category: "decision",
				Owner:     rapid.SampledFrom([]string{owner, other}).Draw(t, "owner"),
				CreatedAt: now.Add(-time.Duration(i+1) * time.Minute),
			}
			if rapid.Bool().Draw(t, "discovery") {
				m.Scope, m.Category, m.Kind = disc, "discovery", "fact"
				m.Citations = []store.Citation{{Kind: "url", Ref: "https://pkg.go.dev/net/http"}}
			}
			if rapid.Bool().Draw(t, "shared") {
				m.Visibility = "shared"
			}
			if rapid.Bool().Draw(t, "archived") {
				at := now.Add(-time.Second)
				m.ArchivedAt = &at
			}
			if rapid.Bool().Draw(t, "superseded") {
				succ := uuid.NewString()
				m.SupersededBy = &succ
			}
			offset := func(label string) *time.Time {
				if !rapid.Bool().Draw(t, label+"_set") {
					return nil
				}
				v := now.Add(time.Duration(rapid.IntRange(-3, 3).Draw(t, label)) * time.Hour)
				return &v
			}
			m.NotBefore, m.NotAfter = offset("not_before"), offset("not_after")
			records = append(records, m)
			stale = append(stale, rapid.Bool().Draw(t, "stale"))
		}
		g := recallGateFlags{
			IncludeArchived:   rapid.Bool().Draw(t, "include_archived"),
			IncludeSuperseded: rapid.Bool().Draw(t, "include_superseded"),
			IncludeScheduled:  rapid.Bool().Draw(t, "include_scheduled"),
		}
		limit := uint64(rapid.IntRange(1, 10).Draw(t, "limit"))

		write := func(withStale bool) {
			for i, m := range records {
				if withStale && stale[i] {
					at := now.Add(-time.Minute)
					m.StaleAt, m.StaleReason = &at, store.StaleChanged
				}
				if err := st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
					t.Fatalf("Upsert: %v", err)
				}
			}
		}
		recall := func() staleRecall {
			var r staleRecall
			list, err := d.listMemory(ctx, c, coreListRequest{
				Scope: scope, Limit: limit,
				IncludeArchived: g.IncludeArchived, IncludeSuperseded: g.IncludeSuperseded, IncludeScheduled: g.IncludeScheduled,
			})
			if err != nil || list.Hidden == nil {
				t.Fatalf("listMemory: %v, hidden %v", err, list.Hidden)
			}
			// The search lanes compare sets: every vector is equal, so the
			// order of equal scores is not part of the contract. k covers
			// every record, so the set does not depend on that order.
			search, err := d.searchMemory(ctx, c, coreSearchRequest{
				Scope: scope, Query: "stale model", K: 10,
				IncludeArchived: g.IncludeArchived, IncludeSuperseded: g.IncludeSuperseded, IncludeScheduled: g.IncludeScheduled,
			})
			if err != nil || search.Hidden == nil {
				t.Fatalf("searchMemory: %v, hidden %v", err, search.Hidden)
			}
			sched, err := d.listScheduled(ctx, c, listScheduledArgs{Scope: scope, State: "all", Limit: 10})
			if err != nil {
				t.Fatalf("listScheduled: %v", err)
			}
			found, err := d.searchDiscovery(ctx, c, searchDiscoveryArgs{Query: "stale model", Scope: disc, K: 10})
			if err != nil {
				t.Fatalf("searchDiscovery: %v", err)
			}
			r.List, r.ListHidden = memoryIDs(list.Memories, false), *list.Hidden
			r.Search, r.SearchHidden = memoryIDs(search.Memories, true), *search.Hidden
			r.Scheduled, r.Discovery = memoryIDs(sched.Memories, true), memoryIDs(found, true)
			return r
		}

		write(false)
		fresh := recall()
		write(true)
		for i, m := range records {
			if got, err := st.Get(ctx, m.ID); err != nil || (got.StaleAt != nil) != stale[i] {
				t.Fatalf("record %d: stale_at %v, want stale=%v (err %v)", i, got.StaleAt, stale[i], err)
			}
		}
		if got := recall(); !reflect.DeepEqual(got, fresh) {
			t.Fatalf("recall with stale set = %+v, without = %+v (flags %+v, limit %d)", got, fresh, g, limit)
		}
	})
}
