// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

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
