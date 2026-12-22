// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/reflect/protoreflect"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// movedPair returns the scope of family that a record left and the scope
// that it is in now, both of a repository id of this test.
func movedPair(family string) (former, present string) {
	run := uuid.NewString()
	return family + "github.com/a/app-" + run, family + "github.com/b/app-" + run
}

// seedMoved stores a record of category as a move left it: in present, with
// former as its one former scope.
func seedMoved(t testing.TB, d *deps, owner, category, former, present string, edit func(*store.Memory)) store.Memory {
	t.Helper()
	return seedReplaceTarget(t, d, owner, category, func(m *store.Memory) {
		m.Scope, m.FormerScopes = present, []string{former}
		if edit != nil {
			edit(m)
		}
	})
}

func wantScopeAndFormer(t testing.TB, got store.Memory, scope string, former ...string) {
	t.Helper()
	if got.Scope != scope || !slices.Equal(got.FormerScopes, former) {
		t.Fatalf("scope = %q, former_scopes = %v, want %q and %v", got.Scope, got.FormerScopes, scope, former)
	}
}

func TestFormerScopesSurviveWrites(t *testing.T) {
	d, st := newOriginDeps(t)
	ctx := context.Background()
	o := newOriginOwner("former-writes")

	t.Run("An update of a moved record", func(t *testing.T) {
		former, present := movedPair("repo:")
		m := seedMoved(t, d, o.name, "decision", former, present, nil)
		content, tags, summary := "the new content", []string{"moved"}, "the new summary"
		if _, err := d.updateMemory(ctx, o.c, updateArgs{ID: m.ID, Content: &content, Tags: &tags, Summary: &summary}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		got := mustGetRecord(t, d, m.ID)
		if got.Content != content {
			t.Fatalf("content = %q, want %q", got.Content, content)
		}
		wantScopeAndFormer(t, got, present, former)
	})

	t.Run("A discovery replaced by id", func(t *testing.T) {
		former, present := movedPair("discovery:repo:")
		m := seedMoved(t, d, o.name, "discovery", former, present, nil)
		if _, _, err := d.storeDiscovery(ctx, o.c, storeDiscoveryArgs{
			ID: m.ID, Content: "the replaced map", Kind: "map", Scope: present, Citations: []citationArg{originFileCite},
		}); err != nil {
			t.Fatalf("storeDiscovery: %v", err)
		}
		got := mustGetRecord(t, d, m.ID)
		if got.Content != "the replaced map" {
			t.Fatalf("content = %q, want the replaced text", got.Content)
		}
		wantScopeAndFormer(t, got, present, former)
	})

	t.Run("A rule replaced by id", func(t *testing.T) {
		former, present := movedPair("rule:repo:")
		m := seedMoved(t, d, o.name, "rule", former, present, nil)
		if _, _, err := d.storeRule(ctx, o.c, storeRuleArgs{ID: m.ID, Content: "MUST replace", Scope: present, Summary: "MUST replace"}); err != nil {
			t.Fatalf("storeRule: %v", err)
		}
		got := mustGetRecord(t, d, m.ID)
		if got.Content != "MUST replace" {
			t.Fatalf("content = %q, want the replaced text", got.Content)
		}
		wantScopeAndFormer(t, got, present, former)
	})

	t.Run("A rule replaced by id with its old scope", func(t *testing.T) {
		former, present := movedPair("rule:repo:")
		m := seedMoved(t, d, o.name, "rule", former, present, nil)
		if _, _, err := d.storeRule(ctx, o.c, storeRuleArgs{ID: m.ID, Content: "MUST replace", Scope: former, Summary: "MUST replace"}); err != nil {
			t.Fatalf("storeRule: %v", err)
		}
		wantScopeAndFormer(t, mustGetRecord(t, d, m.ID), former, former)
	})

	t.Run("A reindex", func(t *testing.T) {
		former, present := movedPair("repo:")
		m := seedMoved(t, d, o.name, "decision", former, present, nil)
		c := storetest.Dial(t, storetest.RecvLimit)
		target := testCollection("former_reindex_" + uuid.NewString())
		t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), target) })
		embed := func(context.Context, string) ([]float32, error) { return []float32{0.1, 0.2, 0.3}, nil }
		if _, err := st.Reindex(ctx, store.ReindexOptions{Target: target, Dim: 3}, embed); err != nil {
			t.Fatalf("Reindex: %v", err)
		}
		got, err := newTestStore(t, c, target).Get(ctx, m.ID)
		if err != nil {
			t.Fatalf("Get from the copy: %v", err)
		}
		wantScopeAndFormer(t, got, present, former)
	})

	t.Run("No write request carries the field", func(t *testing.T) {
		for _, tool := range registeredTools(t) {
			schema, err := json.Marshal(tool.InputSchema)
			if err != nil {
				t.Fatalf("%s: marshal the input schema: %v", tool.Name, err)
			}
			if strings.Contains(string(schema), `"former_scopes"`) {
				t.Errorf("the input schema of the MCP tool %s holds former_scopes", tool.Name)
			}
		}
		svc := engramv1.File_engram_v1_engram_proto.Services().Get(0)
		writes := 0
		for i := range svc.Methods().Len() {
			md := svc.Methods().Get(i)
			if !csrfWriteProcedures["/"+string(svc.FullName())+"/"+string(md.Name())] {
				continue
			}
			writes++
			if path := fieldPath(md.Input(), "former_scopes", map[protoreflect.FullName]bool{}); path != "" {
				t.Errorf("the request of the write RPC %s holds %s", md.Name(), path)
			}
		}
		if writes != len(csrfWriteProcedures) {
			t.Fatalf("found %d write RPCs in the descriptor, want %d", writes, len(csrfWriteProcedures))
		}
	})
}

// fieldPath returns the path of the first field named name in msg or in a
// message that msg holds, and "" when there is none.
func fieldPath(msg protoreflect.MessageDescriptor, name string, seen map[protoreflect.FullName]bool) string {
	if seen[msg.FullName()] {
		return ""
	}
	seen[msg.FullName()] = true
	for i := range msg.Fields().Len() {
		fd := msg.Fields().Get(i)
		if string(fd.Name()) == name {
			return string(msg.Name()) + "." + name
		}
		if sub := fd.Message(); sub != nil {
			if path := fieldPath(sub, name, seen); path != "" {
				return string(msg.Name()) + "." + path
			}
		}
	}
	return ""
}

// moveRepoIDs returns two repository ids of this test.
func moveRepoIDs() (a, b string) {
	run := uuid.NewString()
	return "github.com/a/app-" + run, "github.com/b/app-" + run
}

func mustMoveScope(t testing.TB, st *store.Store, oldID, newID string) {
	t.Helper()
	if _, err := st.MoveScope(context.Background(), oldID, newID, true); err != nil {
		t.Fatalf("MoveScope(%s, %s): %v", oldID, newID, err)
	}
}

func mustGetMemory(t testing.TB, d *deps, c caller, id string) store.Memory {
	t.Helper()
	m, err := d.getMemory(context.Background(), c, idArgs{ID: id})
	if err != nil {
		t.Fatalf("getMemory %s: %v", id, err)
	}
	return m
}

func mustStoreIn(t testing.TB, d *deps, c caller, sc, content string) string {
	t.Helper()
	id, _, err := d.storeMemory(context.Background(), c, storeArgs{Content: content, Scope: sc, Source: "user-said", Category: "decision"})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	return id
}

// wantMoved asserts that after is before in the scope to, with the scope of
// before at the end of its former scopes, and that no other field differs. A
// read through get_memory counts an access, so the access fields are left
// out.
func wantMoved(t testing.TB, before, after store.Memory, to string) {
	t.Helper()
	want := before
	want.Scope, want.FormerScopes = to, append(slices.Clone(before.FormerScopes), before.Scope)
	want.AccessCount, want.LastAccessedAt = after.AccessCount, after.LastAccessedAt
	if !reflect.DeepEqual(after, want) {
		t.Fatalf("the record after the move:\n got %+v\nwant %+v", after, want)
	}
}

func TestMovedRecordsReadUnderNewScope(t *testing.T) {
	d, st := newOriginDeps(t)
	ctx := context.Background()
	o, other := newOriginOwner("moved-read"), newOriginOwner("moved-read-other")

	t.Run("A rule keeps its handle", func(t *testing.T) {
		a, b := moveRepoIDs()
		id, shortID, err := d.storeRule(ctx, o.c, storeRuleArgs{Content: "MUST keep the handle", Scope: "rule:repo:" + a, Summary: "MUST keep the handle"})
		if err != nil {
			t.Fatalf("storeRule: %v", err)
		}
		mustMoveScope(t, st, a, b)
		rules, _, err := d.listRules(ctx, o.c, listRulesArgs{Scopes: []string{"rule:repo:" + b}, Full: true})
		if err != nil {
			t.Fatalf("listRules: %v", err)
		}
		if len(rules) != 1 {
			t.Fatalf("list_rules returned %d rules, want 1", len(rules))
		}
		if got := rules[0].(store.Memory); got.ID != id || got.ShortID != shortID {
			t.Fatalf("rule id %s with short_id %s, want %s with %s", got.ID, got.ShortID, id, shortID)
		}
		if got := mustGetMemory(t, d, other.c, shortID); got.ID != id || got.Scope != "rule:repo:"+b {
			t.Fatalf("another caller read id %s in %s, want %s in rule:repo:%s", got.ID, got.Scope, id, b)
		}
	})

	t.Run("Supersession links stay", func(t *testing.T) {
		a, b := moveRepoIDs()
		oldID := mustStoreIn(t, d, o.c, "repo:"+a, "the first decision")
		newID, _, err := d.supersedeMemory(ctx, o.c, supersedeArgs{
			storeArgs:  storeArgs{Content: "the corrected decision", Scope: "repo:" + a, Source: "user-said", Category: "decision"},
			Supersedes: []string{oldID},
		})
		if err != nil {
			t.Fatalf("supersedeMemory: %v", err)
		}
		before := []store.Memory{mustGetMemory(t, d, o.c, oldID), mustGetMemory(t, d, o.c, newID)}
		mustMoveScope(t, st, a, b)
		pred, succ := mustGetMemory(t, d, o.c, oldID), mustGetMemory(t, d, o.c, newID)
		wantMoved(t, before[0], pred, "repo:"+b)
		wantMoved(t, before[1], succ, "repo:"+b)
		if pred.SupersededBy == nil || *pred.SupersededBy != newID || !slices.Equal(succ.Supersedes, []string{oldID}) {
			t.Fatalf("superseded_by = %v, supersedes = %v, want %s and [%s]", pred.SupersededBy, succ.Supersedes, newID, oldID)
		}
	})

	t.Run("Each derived state stays", func(t *testing.T) {
		// The store and the tools read one clock, so the test makes a
		// record expire by moving that clock.
		c := storetest.Dial(t, storetest.RecvLimit)
		name := testCollection("moved_states_" + uuid.NewString())
		now := time.Now().UTC().Truncate(time.Second)
		clock := func() time.Time { return now }
		cst := newTestStore(t, c, name, store.WithClock(clock))
		if err := cst.EnsureCollection(ctx, 3); err != nil {
			t.Fatalf("ensure: %v", err)
		}
		t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), name) })
		cd := &deps{st: cst, em: fakeEmbedder{}, now: clock}

		a, b := moveRepoIDs()
		from, to := "repo:"+a, "repo:"+b
		schedule := func(content, notBefore, notAfter string) string {
			id, _, err := cd.scheduleMemory(ctx, o.c, scheduleArgs{
				storeArgs: storeArgs{Content: content, Scope: from, Source: "user-said", Category: "decision"},
				NotBefore: notBefore, NotAfter: notAfter,
			})
			if err != nil {
				t.Fatalf("scheduleMemory: %v", err)
			}
			return id
		}
		archived := mustStoreIn(t, cd, o.c, from, "the archived record")
		if _, err := cd.archiveMemory(ctx, o.c, archiveArgs{IDs: []string{archived}}); err != nil {
			t.Fatalf("archiveMemory: %v", err)
		}
		superseded := mustStoreIn(t, cd, o.c, from, "the superseded record")
		successor, _, err := cd.supersedeMemory(ctx, o.c, supersedeArgs{
			storeArgs:  storeArgs{Content: "its successor", Scope: from, Source: "user-said", Category: "decision"},
			Supersedes: []string{superseded},
		})
		if err != nil {
			t.Fatalf("supersedeMemory: %v", err)
		}
		expired := schedule("the expired record", "", now.Add(time.Hour).Format(time.RFC3339))
		scheduled := schedule("the scheduled record", now.Add(10*time.Hour).Format(time.RFC3339), "")
		now = now.Add(2 * time.Hour)

		ids := []string{archived, superseded, expired, scheduled}
		before := make([]store.Memory, len(ids))
		for i, id := range ids {
			before[i] = mustGetMemory(t, cd, o.c, id)
		}
		if before[0].ArchivedAt == nil || before[1].SupersededBy == nil || before[2].NotAfter.After(now) || !before[3].NotBefore.After(now) {
			t.Fatalf("the four records are not archived, superseded, expired and scheduled: %+v", before)
		}
		mustMoveScope(t, cst, a, b)
		for i, id := range ids {
			wantMoved(t, before[i], mustGetMemory(t, cd, o.c, id), to)
		}
		res, err := cd.listMemory(ctx, o.c, coreListRequest{Scope: to, Limit: 20})
		if err != nil {
			t.Fatalf("listMemory: %v", err)
		}
		if got := recordIDsOf(res.Memories); !slices.Equal(got, []string{successor}) {
			t.Fatalf("list_memory of %s returned %v, want only the successor %s", to, got, successor)
		}
	})

	t.Run("A caller who does not own the record", func(t *testing.T) {
		a, b := moveRepoIDs()
		mustStoreIn(t, d, o.c, "repo:"+a, "the private record")
		shared := mustStoreIn(t, d, o.c, "repo:"+a, "the shared record")
		yes := true
		if _, err := d.setVisibility(ctx, o.c, setVisibilityArgs{ID: shared, Shared: &yes}); err != nil {
			t.Fatalf("setVisibility: %v", err)
		}
		mustMoveScope(t, st, a, b)
		res, err := d.listMemory(ctx, other.c, coreListRequest{Scope: "repo:" + b, Limit: 20})
		if err != nil {
			t.Fatalf("listMemory: %v", err)
		}
		if got := recordIDsOf(res.Memories); !slices.Equal(got, []string{shared}) {
			t.Fatalf("the other caller listed %v, want only the shared record %s", got, shared)
		}
	})

	t.Run("A search finds a moved record", func(t *testing.T) {
		a, b := moveRepoIDs()
		id := mustStoreIn(t, d, o.c, "repo:"+a, "the retry policy of the queue is three tries")
		mustMoveScope(t, st, a, b)
		res, err := d.searchMemory(ctx, o.c, coreSearchRequest{Scope: "repo:" + b, Query: "the retry policy of the queue", K: 5})
		if err != nil {
			t.Fatalf("searchMemory: %v", err)
		}
		if got := recordIDsOf(res.Memories); !slices.Contains(got, id) {
			t.Fatalf("search_memory returned %v, want it to hold %s", got, id)
		}
	})

	t.Run("Text that names the old id stays", func(t *testing.T) {
		a, b := moveRepoIDs()
		id, _, err := d.storeMemory(ctx, o.c, storeArgs{
			Content: "the mirror of " + a + " is read-only", Scope: "repo:" + a, Source: "user-said", Category: "decision",
			Tags: []string{a}, Citations: []citationArg{{Kind: "file", Ref: a + "/main.go"}},
		})
		if err != nil {
			t.Fatalf("storeMemory: %v", err)
		}
		before := mustGetMemory(t, d, o.c, id)
		mustMoveScope(t, st, a, b)
		after := mustGetMemory(t, d, o.c, id)
		wantMoved(t, before, after, "repo:"+b)
		if !strings.Contains(after.Content, a) || !slices.Equal(after.Tags, []string{a}) || after.Citations[0].Ref != a+"/main.go" {
			t.Fatalf("content %q, tags %v, citations %+v no longer name %s", after.Content, after.Tags, after.Citations, a)
		}
	})
}

func recordIDsOf(ms []store.Memory) []string {
	ids := make([]string, len(ms))
	for i, m := range ms {
		ids[i] = m.ID
	}
	return ids
}

func TestFormerScopesSurviveReplaceRace(t *testing.T) {
	d, st := newOriginDeps(t)
	ctx := context.Background()
	o := newOriginOwner("former-race")

	for _, tc := range []struct {
		name, family, category, content string
		replace                         func(d *deps, id, sc string) error
	}{
		{"store_discovery", "discovery:repo:", "discovery", "the replaced map", func(d *deps, id, sc string) error {
			_, _, err := d.storeDiscovery(ctx, o.c, storeDiscoveryArgs{
				ID: id, Content: "the replaced map", Kind: "map", Scope: sc, Citations: []citationArg{originFileCite},
			})
			return err
		}},
		{"store_rule", "rule:repo:", "rule", "MUST replace", func(d *deps, id, sc string) error {
			_, _, err := d.storeRule(ctx, o.c, storeRuleArgs{ID: id, Content: "MUST replace", Scope: sc, Summary: "MUST replace"})
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := moveRepoIDs()
			from := tc.family + a
			m := seedReplaceTarget(t, d, o.name, tc.category, func(m *store.Memory) { m.Scope = from })
			moved := false
			racing := &deps{st: d.st, now: d.now, em: hookEmbedder{hook: func() {
				if !moved {
					moved = true
					mustMoveScope(t, st, a, b)
				}
			}}}
			if err := tc.replace(racing, m.ID, from); err != nil {
				t.Fatalf("the replace by id: %v", err)
			}
			if !moved {
				t.Fatal("the move did not run during the embed call")
			}
			got := mustGetRecord(t, d, m.ID)
			if got.Content != tc.content {
				t.Fatalf("content = %q, want %q", got.Content, tc.content)
			}
			// The replace writes the scope of its request. The list is the
			// one that the move wrote.
			wantScopeAndFormer(t, got, from, from)
		})
	}
}

// TestNoToolMovesScope reads the tools that the server registers: the move
// of a scope is an operator command, so no tool name holds both words.
func TestNoToolMovesScope(t *testing.T) {
	tools := registeredTools(t)
	if len(tools) == 0 {
		t.Fatal("the server registered no tool")
	}
	for _, tool := range tools {
		if name := strings.ToLower(tool.Name); strings.Contains(name, "scope") && strings.Contains(name, "move") {
			t.Errorf("the MCP tool %s moves a scope", tool.Name)
		}
	}
}
