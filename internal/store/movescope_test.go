// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/scope"
)

var moveSeq atomic.Uint64

// moveStore returns a store on a collection of its own. dial options reach
// the client, so a test can add an interceptor.
func moveStore(t *testing.T, opts ...grpc.DialOption) *Store {
	t.Helper()
	c := dialTestClient(t, opts...)
	name := testCollection(fmt.Sprintf("movescope_%d_%d", time.Now().UnixNano(), moveSeq.Add(1)))
	s := newTestStore(t, c, name)
	if err := s.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("EnsureCollection: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), name) })
	return s
}

// moveIDs returns two repository ids that no other test uses.
func moveIDs() (a, b string) {
	run := fmt.Sprintf("%d-%d", time.Now().UnixNano(), moveSeq.Add(1))
	return "github.com/a/app-" + run, "github.com/b/app-" + run
}

func moveRecordID() string {
	return fmt.Sprintf("5c09e000-0000-4000-8000-%012x", moveSeq.Add(1))
}

// moveT is the part of testing.TB that a rapid check has too.
type moveT interface {
	Helper()
	Fatalf(format string, args ...any)
}

// seedMove stores ms in one write for each 256 records, and returns them
// with the ids that it gave them.
func seedMove(t moveT, s *Store, ms ...Memory) []Memory {
	t.Helper()
	points := make([]*qdrant.PointStruct, len(ms))
	for i := range ms {
		if ms[i].ID == "" {
			ms[i].ID = moveRecordID()
		}
		if ms[i].Content == "" {
			ms[i].Content = "a record of " + ms[i].Scope
		}
		if ms[i].CreatedAt.IsZero() {
			ms[i].CreatedAt = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		}
		points[i] = &qdrant.PointStruct{
			Id:      qdrant.NewID(ms[i].ID),
			Vectors: qdrant.NewVectors(0.1, 0.2, 0.3),
			Payload: qdrant.NewValueMap(payload(ms[i])),
		}
	}
	for chunk := range slices.Chunk(points, 256) {
		if _, err := s.client.Upsert(context.Background(), &qdrant.UpsertPoints{
			CollectionName: s.collection, Wait: qdrant.PtrOf(true), Points: chunk,
		}); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	return ms
}

// seedIn stores n plain records in sc.
func seedIn(t moveT, s *Store, sc string, n int) []Memory {
	t.Helper()
	ms := make([]Memory, n)
	for i := range ms {
		ms[i] = Memory{Scope: sc, Category: "decision", Owner: "alice"}
	}
	return seedMove(t, s, ms...)
}

func mustMove(t moveT, s *Store, oldID, newID string) MoveScopeResult {
	t.Helper()
	res, err := s.MoveScope(context.Background(), oldID, newID, true)
	if err != nil {
		t.Fatalf("MoveScope(%s, %s): %v", oldID, newID, err)
	}
	return res
}

func mustGetMoved(t moveT, s *Store, id string) Memory {
	t.Helper()
	m, err := s.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get %s: %v", id, err)
	}
	return m
}

func wantIn(t moveT, s *Store, id, sc string, former ...string) {
	t.Helper()
	got := mustGetMoved(t, s, id)
	if got.Scope != sc || !slices.Equal(got.FormerScopes, former) {
		t.Fatalf("record %s: scope = %q, former_scopes = %v, want %q and %v", id, got.Scope, got.FormerScopes, sc, former)
	}
}

func countIn(t moveT, s *Store, sc string) uint64 {
	t.Helper()
	n, err := s.countFiltered(context.Background(), inScope(sc))
	if err != nil {
		t.Fatalf("count %s: %v", sc, err)
	}
	return n
}

func totals(res MoveScopeResult) (moved, remaining uint64) {
	for _, m := range res.Scopes {
		moved += m.Moved
		remaining += m.Remaining
	}
	return moved, remaining
}

func TestMoveScope(t *testing.T) {
	s := moveStore(t)
	ctx := context.Background()

	t.Run("Each record family moves", func(t *testing.T) {
		a, b := moveIDs()
		notAfter := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + a, Category: "decision", Owner: "alice"},
			Memory{Scope: "repo:" + a, Category: "context", Owner: "alice", Tags: []string{"handoff"}, NotAfter: &notAfter},
			Memory{Scope: "repo:" + a + ":ws:feature", Category: "decision", Owner: "alice"},
			Memory{Scope: "rule:repo:" + a, Category: "rule", Owner: "alice", Summary: "MUST move", Visibility: "shared"},
			Memory{Scope: "discovery:repo:" + a, Category: "discovery", Owner: "alice", Kind: "map",
				Citations: []Citation{{Kind: "file", Ref: "a.go"}}},
		)
		res := mustMove(t, s, a, b)

		wantIn(t, s, ms[0].ID, "repo:"+b, "repo:"+a)
		wantIn(t, s, ms[1].ID, "repo:"+b, "repo:"+a)
		wantIn(t, s, ms[2].ID, "repo:"+b+":ws:feature", "repo:"+a+":ws:feature")
		wantIn(t, s, ms[3].ID, "rule:repo:"+b, "rule:repo:"+a)
		wantIn(t, s, ms[4].ID, "discovery:repo:"+b, "discovery:repo:"+a)
		for _, old := range []string{"repo:" + a, "repo:" + a + ":ws:feature", "rule:repo:" + a, "discovery:repo:" + a} {
			if n := countIn(t, s, old); n != 0 {
				t.Errorf("%s still holds %d records", old, n)
			}
		}
		want := []ScopeMove{
			{From: "repo:" + a, To: "repo:" + b, Records: 2, Moved: 2},
			{From: "repo:" + a + ":ws:feature", To: "repo:" + b + ":ws:feature", Records: 1, Moved: 1},
			{From: "rule:repo:" + a, To: "rule:repo:" + b, Records: 1, Moved: 1},
			{From: "discovery:repo:" + a, To: "discovery:repo:" + b, Records: 1, Moved: 1},
		}
		if !slices.Equal(res.Scopes, want) || !res.WriteSent {
			t.Fatalf("result = %+v, write sent %v, want %+v and a sent write", res.Scopes, res.WriteSent, want)
		}
	})

	t.Run("Records of two owners", func(t *testing.T) {
		a, b := moveIDs()
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + a, Category: "decision", Owner: "alice"},
			Memory{Scope: "repo:" + a, Category: "decision", Owner: "bob"},
		)
		mustMove(t, s, a, b)
		for i, owner := range []string{"alice", "bob"} {
			if got := mustGetMoved(t, s, ms[i].ID); got.Scope != "repo:"+b || got.Owner != owner {
				t.Errorf("record of %s: scope %q, owner %q", owner, got.Scope, got.Owner)
			}
		}
	})

	t.Run("A repository id that only starts the same", func(t *testing.T) {
		a, b := moveIDs()
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + a + "-ui", Category: "decision"},
			Memory{Scope: "repo:" + a + "/sub", Category: "decision"},
			Memory{Scope: "repo:" + a + "lication:ws:feature", Category: "decision"},
		)
		if res := mustMove(t, s, a, b); len(res.Scopes) != 0 {
			t.Fatalf("result = %+v, want no scope", res.Scopes)
		}
		for _, m := range ms {
			wantIn(t, s, m.ID, m.Scope)
		}
	})

	t.Run("Scopes with no repository id", func(t *testing.T) {
		_, b := moveIDs()
		app := fmt.Sprintf("app%d", moveSeq.Add(1))
		ms := seedMove(t, s,
			Memory{Scope: scope.User, Category: "preference"},
			Memory{Scope: scope.RuleUser, Category: "rule", Summary: "MUST stay"},
			Memory{Scope: scope.DiscoveryUser, Category: "discovery", Kind: "source"},
			Memory{Scope: "project:" + app, Category: "decision"},
			Memory{Scope: "rule:project:" + app, Category: "rule", Summary: "MUST stay"},
		)
		if res := mustMove(t, s, app, b); len(res.Scopes) != 0 {
			t.Fatalf("result = %+v, want no scope", res.Scopes)
		}
		for _, m := range ms {
			wantIn(t, s, m.ID, m.Scope)
		}
	})

	t.Run("A short-name repository id", func(t *testing.T) {
		_, b := moveIDs()
		app := fmt.Sprintf("app%d", moveSeq.Add(1))
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + app, Category: "decision"},
			Memory{Scope: "rule:repo:" + app, Category: "rule", Summary: "MUST move"},
		)
		mustMove(t, s, app, b)
		wantIn(t, s, ms[0].ID, "repo:"+b, "repo:"+app)
		wantIn(t, s, ms[1].ID, "rule:repo:"+b, "rule:repo:"+app)
	})

	t.Run("An overlay among many scopes", func(t *testing.T) {
		// A facet answer lists the scopes with the most records first. Each
		// other scope holds two records and the overlay holds one, so the
		// overlay is not among the first moveScopeFacetStart values.
		many := moveStore(t)
		a, b := moveIDs()
		others := make([]Memory, 0, 3000)
		for i := range 1500 {
			sc := fmt.Sprintf("repo:github.com/other/r%04d", i)
			others = append(others, Memory{Scope: sc, Category: "decision"}, Memory{Scope: sc, Category: "decision"})
		}
		seedMove(t, many, others...)
		overlay := seedMove(t, many, Memory{Scope: "repo:" + a + ":ws:feature", Category: "decision"})[0]
		mustMove(t, many, a, b)
		wantIn(t, many, overlay.ID, "repo:"+b+":ws:feature", "repo:"+a+":ws:feature")
	})

	t.Run("Nothing to move", func(t *testing.T) {
		a, b := moveIDs()
		kept := seedIn(t, s, "repo:"+b, 1)[0]
		res := mustMove(t, s, a, b)
		if len(res.Scopes) != 0 || res.WriteSent {
			t.Fatalf("result = %+v, write sent %v, want no scope and no sent write", res.Scopes, res.WriteSent)
		}
		wantIn(t, s, kept.ID, "repo:"+b)
	})

	t.Run("The first move", func(t *testing.T) {
		a, b := moveIDs()
		m := seedIn(t, s, "repo:"+a, 1)[0]
		mustMove(t, s, a, b)
		wantIn(t, s, m.ID, "repo:"+b, "repo:"+a)
	})

	t.Run("A second move", func(t *testing.T) {
		a, b := moveIDs()
		c := b + "-c"
		m := seedMove(t, s, Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}})[0]
		mustMove(t, s, b, c)
		wantIn(t, s, m.ID, "repo:"+c, "repo:"+a, "repo:"+b)
	})

	t.Run("A move back", func(t *testing.T) {
		a, b := moveIDs()
		m := seedIn(t, s, "repo:"+a, 1)[0]
		mustMove(t, s, a, b)
		mustMove(t, s, b, a)
		wantIn(t, s, m.ID, "repo:"+a, "repo:"+a, "repo:"+b)
	})

	t.Run("Records with and without former scopes in one run", func(t *testing.T) {
		a, b := moveIDs()
		c := b + "-c"
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
			Memory{Scope: "repo:" + b, Category: "decision"},
		)
		res := mustMove(t, s, b, c)
		wantIn(t, s, ms[0].ID, "repo:"+c, "repo:"+a, "repo:"+b)
		wantIn(t, s, ms[1].ID, "repo:"+c, "repo:"+b)
		if moved, remaining := totals(res); moved != 2 || remaining != 0 {
			t.Fatalf("moved %d, remaining %d, want 2 and 0", moved, remaining)
		}
	})

	t.Run("A record that never moved", func(t *testing.T) {
		a, _ := moveIDs()
		m := Memory{ID: moveRecordID(), Content: "c", Scope: "repo:" + a, Category: "decision", CreatedAt: time.Now().UTC()}
		if err := s.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
			t.Fatalf("Upsert: %v", err)
		}
		if got := mustGetMoved(t, s, m.ID); got.FormerScopes != nil {
			t.Fatalf("former_scopes = %v, want none", got.FormerScopes)
		}
	})

	t.Run("A merge", func(t *testing.T) {
		a, b := moveIDs()
		moved := seedIn(t, s, "repo:"+a, 4)
		kept := seedIn(t, s, "repo:"+b, 9)
		res := mustMove(t, s, a, b)
		if n := countIn(t, s, "repo:"+b); n != 13 {
			t.Fatalf("the target holds %d records, want 13", n)
		}
		for _, m := range moved {
			wantIn(t, s, m.ID, "repo:"+b, "repo:"+a)
		}
		for _, m := range kept {
			wantIn(t, s, m.ID, "repo:"+b)
		}
		want := []ScopeMove{{From: "repo:" + a, To: "repo:" + b, Records: 4, TargetRecords: 9, Moved: 4}}
		if !slices.Equal(res.Scopes, want) {
			t.Fatalf("result = %+v, want %+v", res.Scopes, want)
		}
	})

	t.Run("The flag with an empty target", func(t *testing.T) {
		a, b := moveIDs()
		ms := seedIn(t, s, "repo:"+a, 4)
		mustMove(t, s, a, b)
		for _, m := range ms {
			wantIn(t, s, m.ID, "repo:"+b, "repo:"+a)
		}
	})

	t.Run("A preview gives the counts and changes no record", func(t *testing.T) {
		a, b := moveIDs()
		ms := append(seedIn(t, s, "repo:"+a, 3), seedIn(t, s, "rule:repo:"+a, 2)...)
		seedIn(t, s, "repo:"+b, 5)
		res, err := s.MoveScope(ctx, a, b, false)
		if err != nil {
			t.Fatalf("MoveScope: %v", err)
		}
		want := []ScopeMove{
			{From: "repo:" + a, To: "repo:" + b, Records: 3, TargetRecords: 5},
			{From: "rule:repo:" + a, To: "rule:repo:" + b, Records: 2},
		}
		if !slices.Equal(res.Scopes, want) || res.WriteSent {
			t.Fatalf("result = %+v, write sent %v, want %+v and no sent write", res.Scopes, res.WriteSent, want)
		}
		for _, m := range ms {
			wantIn(t, s, m.ID, m.Scope)
		}
	})

	t.Run("The scope listing doubles its limit", func(t *testing.T) {
		saved := moveScopeFacetStart
		moveScopeFacetStart = 4
		t.Cleanup(func() { moveScopeFacetStart = saved })
		for _, scopes := range []int{4, 9} {
			few := moveStore(t)
			a, b := moveIDs()
			for i := range scopes - 1 {
				seedIn(t, few, fmt.Sprintf("repo:github.com/other/r%d", i), 2)
			}
			overlay := seedIn(t, few, "repo:"+a+":ws:feature", 1)[0]
			mustMove(t, few, a, b)
			wantIn(t, few, overlay.ID, "repo:"+b+":ws:feature", "repo:"+a+":ws:feature")
		}
	})

	t.Run("A second move of 33 records that share one list", func(t *testing.T) {
		saved := spineScrollBatch
		spineScrollBatch = 10
		t.Cleanup(func() { spineScrollBatch = saved })
		a, b := moveIDs()
		c := b + "-c"
		ms := make([]Memory, 33)
		for i := range ms {
			ms[i] = Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}}
		}
		ms = seedMove(t, s, ms...)
		res := mustMove(t, s, b, c)
		for _, m := range ms {
			wantIn(t, s, m.ID, "repo:"+c, "repo:"+a, "repo:"+b)
		}
		if moved, remaining := totals(res); moved != 33 || remaining != 0 {
			t.Fatalf("moved %d, remaining %d, want 33 and 0", moved, remaining)
		}
	})

	t.Run("An id that is no repository id", func(t *testing.T) {
		for _, ids := range [][2]string{{"", "b"}, {"a", ""}, {"repo:a", "b"}, {"a", "rule:user"}, {"a", "a"}} {
			if _, err := s.MoveScope(ctx, ids[0], ids[1], true); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("MoveScope(%q, %q) = %v, want ErrInvalidArgument", ids[0], ids[1], err)
			}
		}
	})
}

// atStage sets moveScopeHook to run fn once, at stage.
func atStage(t *testing.T, stage string, fn func()) {
	t.Helper()
	done := false
	moveScopeHook = func(got string) {
		if got == stage && !done {
			done = true
			fn()
		}
	}
	t.Cleanup(func() { moveScopeHook = nil })
}

func TestMoveScopeRecount(t *testing.T) {
	s := moveStore(t)
	ctx := context.Background()

	t.Run("A record enters an old scope during the move", func(t *testing.T) {
		a, b := moveIDs()
		seedIn(t, s, "repo:"+a, 77)
		seedIn(t, s, "rule:repo:"+a, 5)
		atStage(t, moveScopeStageWritten, func() { seedIn(t, s, "repo:"+a, 1) })
		if moved, remaining := totals(mustMove(t, s, a, b)); moved != 82 || remaining != 1 {
			t.Fatalf("moved %d, remaining %d, want 82 and 1", moved, remaining)
		}
	})

	t.Run("A record enters an old scope that held no record", func(t *testing.T) {
		a, b := moveIDs()
		seedIn(t, s, "repo:"+a, 2)
		var late []Memory
		atStage(t, moveScopeStageWritten, func() {
			late = append(seedIn(t, s, "repo:"+a+":ws:feature", 1), seedIn(t, s, "rule:repo:"+a, 1)...)
		})
		res := mustMove(t, s, a, b)
		if moved, remaining := totals(res); moved != 2 || remaining != 2 {
			t.Fatalf("moved %d, remaining %d, want 2 and 2", moved, remaining)
		}
		from := make([]string, 0, len(res.Scopes))
		for _, m := range res.Scopes {
			from = append(from, m.From)
		}
		if want := []string{"repo:" + a, "repo:" + a + ":ws:feature", "rule:repo:" + a}; !slices.Equal(from, want) {
			t.Fatalf("scopes of the result = %v, want %v", from, want)
		}

		if moved, remaining := totals(mustMove(t, s, a, b)); moved != 2 || remaining != 0 {
			t.Fatalf("second run: moved %d, remaining %d, want 2 and 0", moved, remaining)
		}
		wantIn(t, s, late[0].ID, "repo:"+b+":ws:feature", "repo:"+a+":ws:feature")
		wantIn(t, s, late[1].ID, "rule:repo:"+b, "rule:repo:"+a)
	})

	t.Run("A record enters a repository that held no record", func(t *testing.T) {
		a, b := moveIDs()
		atStage(t, moveScopeStageWritten, func() { seedIn(t, s, "repo:"+a, 1) })
		res := mustMove(t, s, a, b)
		if moved, remaining := totals(res); moved != 0 || remaining != 1 || res.WriteSent {
			t.Fatalf("moved %d, remaining %d, write sent %v, want 0, 1 and no sent write", moved, remaining, res.WriteSent)
		}
	})

	t.Run("More records enter than were there", func(t *testing.T) {
		a, b := moveIDs()
		seedIn(t, s, "repo:"+a, 1)
		atStage(t, moveScopeStageWritten, func() { seedIn(t, s, "repo:"+a, 3) })
		if moved, remaining := totals(mustMove(t, s, a, b)); moved != 1 || remaining != 3 {
			t.Fatalf("moved %d, remaining %d, want 1 and 3", moved, remaining)
		}
	})

	t.Run("A second run", func(t *testing.T) {
		a, b := moveIDs()
		seedIn(t, s, "repo:"+a, 3)
		var late Memory
		atStage(t, moveScopeStageWritten, func() { late = seedIn(t, s, "repo:"+a, 1)[0] })
		mustMove(t, s, a, b)
		wantIn(t, s, late.ID, "repo:"+a)

		res := mustMove(t, s, a, b)
		wantIn(t, s, late.ID, "repo:"+b, "repo:"+a)
		if moved, remaining := totals(res); moved != 1 || remaining != 0 {
			t.Fatalf("moved %d, remaining %d, want 1 and 0", moved, remaining)
		}
	})

	t.Run("A record that is deleted before its write stays deleted", func(t *testing.T) {
		a, b := moveIDs()
		c := b + "-c"
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
		)
		atStage(t, moveScopeStageScrolled, func() {
			if err := s.Delete(ctx, ms[0].ID, Anonymous()); err != nil {
				t.Fatalf("Delete: %v", err)
			}
		})
		res := mustMove(t, s, b, c)
		if _, err := s.Get(ctx, ms[0].ID); !errors.Is(err, ErrNotFound) {
			t.Fatalf("Get of the deleted record = %v, want ErrNotFound", err)
		}
		wantIn(t, s, ms[1].ID, "repo:"+c, "repo:"+a, "repo:"+b)
		if moved, remaining := totals(res); moved != 1 || remaining != 0 {
			t.Fatalf("moved %d, remaining %d, want 1 and 0", moved, remaining)
		}
	})

	t.Run("A record that leaves the scope before its write keeps its new scope", func(t *testing.T) {
		a, b := moveIDs()
		c, other := b+"-c", "repo:"+b+"-other"
		ms := seedMove(t, s,
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
		)
		atStage(t, moveScopeStageScrolled, func() {
			left := ms[0]
			left.Scope = other
			seedMove(t, s, left)
		})
		res := mustMove(t, s, b, c)
		wantIn(t, s, ms[0].ID, other, "repo:"+a)
		wantIn(t, s, ms[1].ID, "repo:"+c, "repo:"+a, "repo:"+b)
		if moved, remaining := totals(res); moved != 1 || remaining != 0 {
			t.Fatalf("moved %d, remaining %d, want 1 and 0", moved, remaining)
		}
	})

	t.Run("Records that arrived earlier leave the target during the run", func(t *testing.T) {
		a, b := moveIDs()
		earlier := seedMove(t, s,
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
			Memory{Scope: "repo:" + b, Category: "decision", FormerScopes: []string{"repo:" + a}},
		)
		seedIn(t, s, "repo:"+a, 1)
		atStage(t, moveScopeStageWritten, func() {
			for _, m := range earlier {
				if err := s.Delete(ctx, m.ID, Anonymous()); err != nil {
					t.Fatalf("Delete: %v", err)
				}
			}
		})
		if moved, remaining := totals(mustMove(t, s, a, b)); moved != 0 || remaining != 0 {
			t.Fatalf("moved %d, remaining %d, want 0 and 0", moved, remaining)
		}
	})

	t.Run("A failure after the first write", func(t *testing.T) {
		inj := &setPayloadFaultInjector{}
		faulty := moveStore(t, grpc.WithUnaryInterceptor(setPayloadFaultInterceptor(inj)))
		a, b := moveIDs()
		spine := seedIn(t, faulty, "repo:"+a, 4)
		rules := seedIn(t, faulty, "rule:repo:"+a, 2)
		inj.arm(2, 0, faultBeforeInvoke)
		res, err := faulty.MoveScope(ctx, a, b, true)
		if err == nil {
			t.Fatal("MoveScope returned no error")
		}
		if !res.WriteSent || len(res.Scopes) != 2 {
			t.Fatalf("result = %+v, write sent %v, want both scopes and a sent write", res.Scopes, res.WriteSent)
		}
		for _, m := range spine {
			wantIn(t, faulty, m.ID, "repo:"+b, "repo:"+a)
		}
		for _, m := range rules {
			wantIn(t, faulty, m.ID, "rule:repo:"+a)
		}
	})

	t.Run("The first write lands and its answer is lost", func(t *testing.T) {
		inj := &setPayloadFaultInjector{}
		faulty := moveStore(t, grpc.WithUnaryInterceptor(setPayloadFaultInterceptor(inj)))
		a, b := moveIDs()
		ms := seedIn(t, faulty, "repo:"+a, 4)
		inj.arm(1, 0, faultAfterInvoke)
		res, err := faulty.MoveScope(ctx, a, b, true)
		if err == nil || !res.WriteSent {
			t.Fatalf("err = %v, write sent %v, want an error and a sent write", err, res.WriteSent)
		}
		for _, m := range ms {
			wantIn(t, faulty, m.ID, "repo:"+b, "repo:"+a)
		}
	})

	t.Run("A failure before any write", func(t *testing.T) {
		a, b := moveIDs()
		ms := seedIn(t, s, "repo:"+a, 4)
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		res, err := s.MoveScope(cancelled, a, b, true)
		if err == nil || res.WriteSent {
			t.Fatalf("err = %v, write sent %v, want an error and no sent write", err, res.WriteSent)
		}
		for _, m := range ms {
			wantIn(t, s, m.ID, "repo:"+a)
		}
	})
}

// rawPayloads returns the payload of each id, and fails for an id that the
// collection does not hold.
func rawPayloads(t *rapid.T, s *Store, ids []string) map[string]map[string]*qdrant.Value {
	pointIDs := make([]*qdrant.PointId, len(ids))
	for i, id := range ids {
		pointIDs[i] = qdrant.NewID(id)
	}
	pts, err := s.client.Get(context.Background(), &qdrant.GetPoints{
		CollectionName: s.collection, Ids: pointIDs, WithPayload: qdrant.NewWithPayload(true),
	})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	out := make(map[string]map[string]*qdrant.Value, len(pts))
	for _, p := range pts {
		out[p.GetId().GetUuid()] = p.GetPayload()
	}
	if len(out) != len(ids) {
		t.Fatalf("the collection holds %d of the %d records", len(out), len(ids))
	}
	return out
}

func TestModelMoveScopeKeepsRecords(t *testing.T) {
	s := moveStore(t)
	ctx := context.Background()
	total := func(t *rapid.T) uint64 {
		n, err := s.countFiltered(ctx)
		if err != nil {
			t.Fatalf("count: %v", err)
		}
		return n
	}
	rapid.Check(t, func(t *rapid.T) {
		a, b := moveIDs()
		scopes := []string{
			"repo:" + a, "repo:" + a + ":ws:feature", "repo:" + a + ":ws:other", "rule:repo:" + a, "discovery:repo:" + a,
			"repo:" + a + "-ui", "repo:" + a + "/sub", "rule:repo:" + a + "x", "discovery:repo:" + a + "-ui:ws:feature",
			"repo:" + b, scope.User, scope.RuleUser, scope.DiscoveryUser, "project:" + a, "rule:project:" + a,
		}
		past, future := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		draw := rapid.Custom(func(t *rapid.T) Memory {
			m := Memory{
				ID:         moveRecordID(),
				Scope:      rapid.SampledFrom(scopes).Draw(t, "scope"),
				Owner:      rapid.SampledFrom([]string{"alice", "bob"}).Draw(t, "owner"),
				Category:   rapid.SampledFrom([]string{"decision", "preference", "rule", "discovery"}).Draw(t, "category"),
				Visibility: rapid.SampledFrom([]string{"private", "shared"}).Draw(t, "visibility"),
				Tags:       rapid.SliceOfN(rapid.SampledFrom([]string{a, "moved", "kept"}), 0, 2).Draw(t, "tags"),
				Content:    "about " + a,
				FormerScopes: rapid.SliceOfN(rapid.SampledFrom([]string{"repo:" + a, "repo:" + b, "repo:github.com/z/first"}), 0, 2).
					Draw(t, "former"),
			}
			if rapid.Bool().Draw(t, "superseded") {
				m.SupersededBy = new(moveRecordID())
			}
			if rapid.Bool().Draw(t, "supersedes") {
				m.Supersedes = []string{moveRecordID()}
			}
			if rapid.Bool().Draw(t, "archived") {
				m.ArchivedAt = &past
			}
			switch rapid.SampledFrom([]string{"none", "scheduled", "expired", "open"}).Draw(t, "window") {
			case "scheduled":
				m.NotBefore = &future
			case "expired":
				m.NotAfter = &past
			case "open":
				m.NotBefore, m.NotAfter = &past, &future
			}
			return m
		})
		ms := seedMove(t, s, rapid.SliceOfN(draw, 0, 12).Draw(t, "records")...)
		ids := make([]string, len(ms))
		for i, m := range ms {
			ids[i] = m.ID
		}
		before, countBefore := rawPayloads(t, s, ids), total(t)

		if _, err := s.MoveScope(ctx, a, b, true); err != nil {
			t.Fatalf("MoveScope: %v", err)
		}

		if got := total(t); got != countBefore {
			t.Fatalf("the collection holds %d records after the move, want %d", got, countBefore)
		}
		after := rawPayloads(t, s, ids)
		for _, m := range ms {
			want := maps.Clone(before[m.ID])
			if shape, ok := scope.ParseRepoScope(m.Scope); ok && shape.ID == a {
				want["scope"] = qdrant.NewValueString(shape.WithID(b).String())
				former := make([]*qdrant.Value, 0, len(m.FormerScopes)+1)
				for _, f := range append(slices.Clone(m.FormerScopes), m.Scope) {
					former = append(former, qdrant.NewValueString(f))
				}
				want[formerScopesKey] = qdrant.NewValueFromList(former...)
			}
			got := after[m.ID]
			if len(got) != len(want) {
				t.Fatalf("record in %s: keys %v, want %v", m.Scope, slices.Sorted(maps.Keys(got)), slices.Sorted(maps.Keys(want)))
			}
			for key, w := range want {
				if !proto.Equal(got[key], w) {
					t.Fatalf("record in %s: key %s = %v, want %v", m.Scope, key, got[key], w)
				}
			}
		}
	})
}

func TestKeptFormerScopes(t *testing.T) {
	moved := Memory{Scope: "rule:repo:github.com/b/app", FormerScopes: []string{"rule:repo:github.com/a/app"}}
	for _, tc := range []struct {
		name string
		to   string
		kept bool
	}{
		{"The scope that the record is in", "rule:repo:github.com/b/app", true},
		{"The scope that the record left", "rule:repo:github.com/a/app", true},
		{"Another family of its repository", "discovery:repo:github.com/b/app", true},
		{"A scope of its repository with a tail", "discovery:repo:github.com/b/app:topic", true},
		{"A scope of another repository", "rule:repo:github.com/c/other", false},
		{"A repository id that only starts the same", "rule:repo:github.com/b/app2", false},
		{"The user tier", "rule:user", false},
		{"A project scope", "project:app", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := keptFormerScopes(moved, tc.to)
			if tc.kept != slices.Equal(got, moved.FormerScopes) || (!tc.kept && got != nil) {
				t.Fatalf("keptFormerScopes(%q) = %v, want kept = %v", tc.to, got, tc.kept)
			}
		})
	}
}
