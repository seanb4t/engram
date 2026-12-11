// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/protobuf/encoding/protowire"
	"pgregory.net/rapid"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// The citations of the origin tests: a file citation is internal, a url
// citation is external (design D4).
var (
	originFileCite = citationArg{Kind: "file", Ref: "a.go"}
	originURLCite  = citationArg{Kind: "url", Ref: "https://example.com/doc"}
)

// externalRuleText is the text of errExternalOriginRule (design D12).
const externalRuleText = "a record with external origin never becomes a rule"

// newOriginDeps builds deps on a fresh collection with a fixed clock, and
// returns the concrete store for the write checks.
func newOriginDeps(t *testing.T) (*deps, *store.Store) {
	t.Helper()
	c := storetest.Dial(t, storetest.RecvLimit)
	name := testCollection("origin_" + uuid.NewString())
	st := newTestStore(t, c, name)
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), name) })
	now := time.Now().UTC().Truncate(time.Second)
	return &deps{st: st, em: fakeEmbedder{}, now: func() time.Time { return now }}, st
}

// originOwner is one authenticated caller of a test, on the MCP core and on
// the Connect lane as a bearer caller.
type originOwner struct {
	name string
	c    caller
	conn context.Context
}

func newOriginOwner(prefix string) originOwner {
	name := prefix + "-" + uuid.NewString()
	return originOwner{
		name: name,
		c:    callerForOwner(name),
		conn: withConnectTokenInfo(context.Background(), &mcpauth.TokenInfo{UserID: name, Extra: map[string]any{"owner_claim": name}}),
	}
}

// originScopes returns a discovery scope and a memory scope for one test.
func originScopes() (disc, repo string) {
	run := uuid.NewString()
	return "discovery:repo:origin-" + run, "repo:origin-" + run
}

func mustStoreDiscovery(t testing.TB, d *deps, c caller, a storeDiscoveryArgs) (id, shortID string) {
	t.Helper()
	id, shortID, err := d.storeDiscovery(context.Background(), c, a)
	if err != nil {
		t.Fatalf("storeDiscovery %s: %v", a.Kind, err)
	}
	return id, shortID
}

func mustStoreDecision(t testing.TB, d *deps, c caller, sc string, cites ...citationArg) (id, shortID string) {
	t.Helper()
	id, shortID, err := d.storeMemory(context.Background(), c, storeArgs{
		Content: "a decision", Scope: sc, Source: "user-said", Category: "decision", Citations: cites,
	})
	if err != nil {
		t.Fatalf("storeMemory: %v", err)
	}
	return id, shortID
}

func sourceNote(sc string, cites ...citationArg) storeDiscoveryArgs {
	if len(cites) == 0 {
		cites = []citationArg{originURLCite}
	}
	return storeDiscoveryArgs{Content: "a note about a public doc", Kind: "source", Scope: sc, Citations: cites}
}

// recordIDs lists every record that owner owns in scope, in every derived
// state. A shared record of another owner is left out.
func recordIDs(t testing.TB, st *store.Store, sc, owner string) []string {
	t.Helper()
	items, _, _, err := st.List(context.Background(), sc, store.Authenticated(owner), store.ListOptions{
		Limit: 1000, IncludeArchived: true, IncludeSuperseded: true, IncludeScheduled: true,
	})
	if err != nil {
		t.Fatalf("List %s: %v", sc, err)
	}
	var ids []string
	for _, m := range items {
		if m.Owner == owner {
			ids = append(ids, m.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

// wantOrigin asserts the origin and the notice that a read returns.
func wantOrigin(t fataler, label string, m store.Memory, external bool) {
	t.Helper()
	if external {
		if m.Origin != store.OriginExternal || m.Notice != store.ExternalNotice {
			t.Fatalf("%s: origin=%q notice=%q, want external and the notice", label, m.Origin, m.Notice)
		}
		return
	}
	if m.Origin != "" || m.Notice != "" {
		t.Fatalf("%s: origin=%q notice=%q, want neither", label, m.Origin, m.Notice)
	}
}

func getOrigin(t testing.TB, d *deps, c caller, id string, external bool) store.Memory {
	t.Helper()
	m, err := d.getMemory(context.Background(), c, idArgs{ID: id})
	if err != nil {
		t.Fatalf("getMemory %s: %v", id, err)
	}
	wantOrigin(t, "get_memory "+id, m, external)
	return m
}

func wantHint(t testing.TB, err error, field string, hint HintCode) {
	t.Helper()
	want := fmt.Sprintf("field=%s hint=%s", field, hint)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want %s", err, want)
	}
}

// TestStoreOrigin covers the requirement "The server marks external origin",
// plus one subtest per other write path of design D4.
func TestStoreOrigin(t *testing.T) {
	d, _ := newOriginDeps(t)
	o := newOriginOwner("origin-store")
	disc, repo := originScopes()

	t.Run("A source note is external", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc, originFileCite))
		getOrigin(t, d, o.c, id, true)
	})

	t.Run("A url citation makes a fact external", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, storeDiscoveryArgs{
			Content: "a fact", Kind: "fact", Scope: disc, Citations: []citationArg{originFileCite, originURLCite},
		})
		getOrigin(t, d, o.c, id, true)
	})

	t.Run("A map with file citations has no origin", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, storeDiscoveryArgs{
			Content: "a map", Kind: "map", Scope: disc, Citations: []citationArg{originFileCite, {Kind: "file", Ref: "b.go"}},
		})
		getOrigin(t, d, o.c, id, false)
	})

	t.Run("A client-sent origin is ignored", func(t *testing.T) {
		api := &engramAPI{d: d}
		send := func(kind string, cites []*engramv1.Citation) string {
			req := &engramv1.StoreDiscoveryRequest{Content: "a " + kind, Kind: kind, Scope: disc, Citations: cites}
			// An unknown field that carries origin=external, under the
			// number of Memory.origin.
			unknown := protowire.AppendTag(nil, 39, protowire.BytesType)
			unknown = protowire.AppendString(unknown, store.OriginExternal)
			req.ProtoReflect().SetUnknown(unknown)
			resp, err := api.StoreDiscovery(o.conn, connect.NewRequest(req))
			if err != nil {
				t.Fatalf("StoreDiscovery %s: %v", kind, err)
			}
			return resp.Msg.GetId()
		}
		getOrigin(t, d, o.c, send("map", []*engramv1.Citation{{Kind: "file", Ref: "a.go"}}), false)
		getOrigin(t, d, o.c, send("source", []*engramv1.Citation{{Kind: "file", Ref: "a.go"}}), true)
	})

	t.Run("store_memory marks a url-cited record", func(t *testing.T) {
		id, _ := mustStoreDecision(t, d, o.c, repo, originURLCite)
		getOrigin(t, d, o.c, id, true)
		id, _ = mustStoreDecision(t, d, o.c, repo, originFileCite)
		getOrigin(t, d, o.c, id, false)
	})

	t.Run("schedule_memory marks a url-cited record", func(t *testing.T) {
		id, _, err := d.scheduleMemory(context.Background(), o.c, scheduleArgs{
			storeArgs: storeArgs{Content: "a dated decision", Scope: repo, Source: "user-said", Category: "decision", Citations: []citationArg{originURLCite}},
			NotAfter:  d.clock().Add(time.Hour).Format(time.RFC3339),
		})
		if err != nil {
			t.Fatalf("scheduleMemory: %v", err)
		}
		getOrigin(t, d, o.c, id, true)
	})

	t.Run("store_discovery with id keeps the mark", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		replaced, _ := mustStoreDiscovery(t, d, o.c, storeDiscoveryArgs{
			ID: id, Content: "a map now", Kind: "map", Scope: disc, Citations: []citationArg{originFileCite},
		})
		if replaced != id {
			t.Fatalf("replace returned %s, want %s", replaced, id)
		}
		if got := getOrigin(t, d, o.c, id, true); got.Kind != "map" || got.Content != "a map now" {
			t.Errorf("replaced record = kind %q content %q, want kind map content %q", got.Kind, got.Content, "a map now")
		}
	})

	t.Run("supersede_memory takes the mark of a target", func(t *testing.T) {
		target, _ := mustStoreDecision(t, d, o.c, repo, originURLCite)
		id, _, err := d.supersedeMemory(context.Background(), o.c, supersedeArgs{
			storeArgs:  storeArgs{Content: "a correction", Scope: repo, Source: "user-said", Category: "decision"},
			Supersedes: []string{target},
		})
		if err != nil {
			t.Fatalf("supersedeMemory: %v", err)
		}
		getOrigin(t, d, o.c, id, true)
	})
}

// mcpStructured calls one MCP tool and returns its structured result.
func mcpStructured(ctx context.Context, t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any) map[string]any {
	t.Helper()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", tool, err)
	}
	if res.IsError {
		t.Fatalf("CallTool %s: error result %+v", tool, res.Content)
	}
	m, ok := res.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("%s: StructuredContent is %T, want map[string]any", tool, res.StructuredContent)
	}
	return m
}

// findRecord returns the record with id from a structured list.
func findRecord(t *testing.T, list any, id string) map[string]any {
	t.Helper()
	items, ok := list.([]any)
	if !ok {
		t.Fatalf("list is %T, want []any", list)
	}
	for _, it := range items {
		if r, ok := it.(map[string]any); ok && r["id"] == id {
			return r
		}
	}
	t.Fatalf("record %s is not in the result %v", id, items)
	return nil
}

func wantWireOrigin(t *testing.T, label string, r map[string]any, external bool) {
	t.Helper()
	origin, hasOrigin := r["origin"]
	notice, hasNotice := r["notice"]
	if external {
		if origin != store.OriginExternal || notice != store.ExternalNotice {
			t.Errorf("%s: origin=%v notice=%v, want external and the notice", label, origin, notice)
		}
		return
	}
	if hasOrigin || hasNotice {
		t.Errorf("%s: carries origin=%v notice=%v, want neither key", label, origin, notice)
	}
}

// TestExternalNotice covers the MCP scenarios of the requirement "A read
// marks external content as data".
func TestExternalNotice(t *testing.T) {
	d, _ := newOriginDeps(t)
	o := newOriginOwner("origin-notice")
	disc, repo := originScopes()
	ctx, cs := newMCPSession(t, d, o.name)

	t.Run("search_discovery marks a source note", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		got := mcpStructured(ctx, t, cs, "search_discovery", map[string]any{"query": "a note about a public doc", "scope": disc})
		wantWireOrigin(t, "search_discovery", findRecord(t, got["discoveries"], id), true)
	})

	t.Run("The get_memory text block starts with the notice", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		structured, text := callToolTextJSON(ctx, t, cs, "get_memory", map[string]any{"id": id})
		wantWireOrigin(t, "get_memory", structured, true)
		if want := store.ExternalNotice + "\n\n" + structured["content"].(string); text != want {
			t.Errorf("text block = %q, want %q", text, want)
		}
	})

	t.Run("An internal record carries no notice", func(t *testing.T) {
		id, _ := mustStoreDiscovery(t, d, o.c, storeDiscoveryArgs{
			Content: "a map", Kind: "map", Scope: disc, Citations: []citationArg{originFileCite},
		})
		wantWireOrigin(t, "get_memory", mcpStructured(ctx, t, cs, "get_memory", map[string]any{"id": id}), false)
	})

	// Design D18: the compact recallView of search_memory and list_memory
	// carries both fields too.
	t.Run("search_memory and list_memory mark a url-cited record", func(t *testing.T) {
		id, _ := mustStoreDecision(t, d, o.c, repo, originURLCite)
		search := mcpStructured(ctx, t, cs, "search_memory", map[string]any{"query": "a decision", "scope": repo})
		wantWireOrigin(t, "search_memory", findRecord(t, search["memories"], id), true)
		list := mcpStructured(ctx, t, cs, "list_memory", map[string]any{"scope": repo})
		wantWireOrigin(t, "list_memory", findRecord(t, list["memories"], id), true)
	})
}

// TestStoreDiscoverySupersedes covers the requirement "store_discovery
// supersedes with history".
func TestStoreDiscoverySupersedes(t *testing.T) {
	d, st := newOriginDeps(t)
	o := newOriginOwner("origin-supersedes")
	ctx := context.Background()

	t.Run("A changed source keeps its history", func(t *testing.T) {
		disc, _ := originScopes()
		n1, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		a := sourceNote(disc)
		a.Content, a.Supersedes = "the changed doc", []string{n1}
		n2, _ := mustStoreDiscovery(t, d, o.c, a)

		got := getOrigin(t, d, o.c, n1, true)
		if got.SupersededBy == nil || *got.SupersededBy != n2 {
			t.Fatalf("N1 superseded_by = %v, want %s", got.SupersededBy, n2)
		}
		hits, err := d.searchDiscovery(ctx, o.c, searchDiscoveryArgs{Query: "doc", Scope: disc, K: 10})
		if err != nil {
			t.Fatalf("searchDiscovery: %v", err)
		}
		ids := make([]string, 0, len(hits))
		for _, h := range hits {
			ids = append(ids, h.ID)
		}
		if slices.Contains(ids, n1) || !slices.Contains(ids, n2) {
			t.Fatalf("recall = %v, want N2 %s and not N1 %s", ids, n2, n1)
		}
	})

	t.Run("A replace by id keeps the chain", func(t *testing.T) {
		disc, _ := originScopes()
		n1, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		a := sourceNote(disc)
		a.Content, a.Supersedes = "the changed doc", []string{n1}
		n2, _ := mustStoreDiscovery(t, d, o.c, a)
		for _, id := range []string{n2, n1} {
			fix := sourceNote(disc)
			fix.ID, fix.Content = id, "a typo fixed in "+id
			mustStoreDiscovery(t, d, o.c, fix)
		}

		if got := getOrigin(t, d, o.c, n2, true); !slices.Equal(got.Supersedes, []string{n1}) {
			t.Errorf("N2 supersedes = %v, want [%s]", got.Supersedes, n1)
		}
		if got := getOrigin(t, d, o.c, n1, true); got.SupersededBy == nil || *got.SupersededBy != n2 {
			t.Errorf("N1 superseded_by = %v, want %s", got.SupersededBy, n2)
		}
		hits, err := d.searchDiscovery(ctx, o.c, searchDiscoveryArgs{Query: "typo", Scope: disc, K: 10})
		if err != nil {
			t.Fatalf("searchDiscovery: %v", err)
		}
		for _, h := range hits {
			if h.ID == n1 {
				t.Errorf("recall holds the superseded N1 %s after its replace", n1)
			}
		}
	})

	// staleWrite is the record a writer builds from a read taken before a
	// concurrent replace marked the stored record external: a map with file
	// citations and no origin.
	staleWrite := func(t *testing.T, id string) (store.Memory, []float32) {
		t.Helper()
		m, err := st.Get(ctx, id)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		m.Kind, m.Content, m.Origin = "map", "an internal map", ""
		m.Citations = []store.Citation{{Kind: "file", Ref: "a.go"}}
		vec, err := d.em.Embed(ctx, store.EmbedText(m.Content, m.Tags, m.Queries))
		if err != nil {
			t.Fatalf("Embed: %v", err)
		}
		return m, vec
	}

	t.Run("Replace keeps the stored external mark", func(t *testing.T) {
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		m, vec := staleWrite(t, id)
		if err := st.Replace(ctx, m, vec); err != nil {
			t.Fatalf("Replace: %v", err)
		}
		if got := getOrigin(t, d, o.c, id, true); got.Kind != "map" {
			t.Errorf("kind = %q, want map", got.Kind)
		}
	})

	t.Run("Update keeps the stored external mark", func(t *testing.T) {
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		m, vec := staleWrite(t, id)
		if err := st.Update(ctx, m, m.Content, nil, nil, nil, false, vec); err != nil {
			t.Fatalf("Update: %v", err)
		}
		getOrigin(t, d, o.c, id, true)
	})

	t.Run("Supersede passes a stored external mark to the new record", func(t *testing.T) {
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		m, vec := staleWrite(t, id)
		m.ID, m.ShortID, m.Supersedes, m.SupersededBy = uuid.NewString(), "", nil, nil
		if err := st.Supersede(ctx, m, vec, []string{id}, o.c.Subj); err != nil {
			t.Fatalf("Supersede: %v", err)
		}
		getOrigin(t, d, o.c, m.ID, true)
	})

	t.Run("Supersede refuses a rule over a stored external record", func(t *testing.T) {
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		m, vec := staleWrite(t, id)
		m.ID, m.ShortID, m.Supersedes, m.SupersededBy = uuid.NewString(), "", nil, nil
		m.Category = "rule"
		if err := st.Supersede(ctx, m, vec, []string{id}, o.c.Subj); !errors.Is(err, errExternalOriginRule) {
			t.Fatalf("Supersede err = %v, want errExternalOriginRule", err)
		}
		if _, err := st.Get(ctx, m.ID); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("Get of the refused record err = %v, want ErrNotFound", err)
		}
	})

	t.Run("UpsertRule refuses a stored external record", func(t *testing.T) {
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		m, vec := staleWrite(t, id)
		m.Category = "rule"
		if err := st.UpsertRule(ctx, m, vec); !errors.Is(err, errExternalOriginRule) {
			t.Fatalf("UpsertRule err = %v, want errExternalOriginRule", err)
		}
		if got := getOrigin(t, d, o.c, id, true); got.Category != "discovery" || got.Kind != "source" {
			t.Errorf("record = %s/%s, want discovery/source unchanged", got.Category, got.Kind)
		}
	})

	t.Run("A superseded target is rejected", func(t *testing.T) {
		disc, _ := originScopes()
		n1, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		a := sourceNote(disc)
		a.Content, a.Supersedes = "the changed doc", []string{n1}
		mustStoreDiscovery(t, d, o.c, a)
		before := recordIDs(t, st, disc, o.name)
		again := sourceNote(disc)
		again.Content, again.Supersedes = "a second change", []string{n1}
		_, _, err := d.storeDiscovery(ctx, o.c, again)
		if !errors.Is(err, store.ErrAlreadySuperseded) {
			t.Fatalf("err = %v, want ErrAlreadySuperseded", err)
		}
		if after := recordIDs(t, st, disc, o.name); !slices.Equal(after, before) {
			t.Fatalf("records %v, want %v unchanged", after, before)
		}
	})

	t.Run("Both id and supersedes are rejected", func(t *testing.T) {
		disc, _ := originScopes()
		n1, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		before := recordIDs(t, st, disc, o.name)
		a := sourceNote(disc)
		a.ID, a.Supersedes = n1, []string{n1}
		_, _, err := d.storeDiscovery(ctx, o.c, a)
		wantHint(t, err, "supersedes", HintMutuallyExclusive)
		if after := recordIDs(t, st, disc, o.name); !slices.Equal(before, after) {
			t.Fatalf("records %v -> %v, want no write", before, after)
		}
	})

	t.Run("A curated target is rejected", func(t *testing.T) {
		disc, repo := originScopes()
		target, _ := mustStoreDecision(t, d, o.c, repo)
		a := sourceNote(disc)
		a.Supersedes = []string{target}
		_, _, err := d.storeDiscovery(ctx, o.c, a)
		wantHint(t, err, "supersedes", HintNotApplicable)
		if ids := recordIDs(t, st, disc, o.name); len(ids) != 0 {
			t.Fatalf("discovery scope holds %v, want nothing written", ids)
		}
		if got := getOrigin(t, d, o.c, target, false); got.SupersededBy != nil {
			t.Fatalf("target superseded_by = %s, want none", *got.SupersededBy)
		}
	})

	t.Run("A target of another owner is not found", func(t *testing.T) {
		disc, _ := originScopes()
		other := newOriginOwner("origin-supersedes-other")
		theirs, theirSID := mustStoreDiscovery(t, d, other.c, storeDiscoveryArgs{
			Content: "their fact", Kind: "fact", Scope: disc, Citations: []citationArg{originFileCite},
		})
		if _, err := d.setVisibility(ctx, other.c, setVisibilityArgs{ID: theirs, Shared: new(true)}); err != nil {
			t.Fatalf("setVisibility: %v", err)
		}
		if _, err := d.getMemory(ctx, o.c, idArgs{ID: theirs}); err != nil {
			t.Fatalf("the shared discovery is not readable by the caller: %v", err)
		}

		attempt := func(target string) error {
			a := sourceNote(disc)
			a.Supersedes = []string{target}
			_, _, err := d.storeDiscovery(ctx, o.c, a)
			return err
		}
		const missing = "ZZZZZZZZZZ"
		errTheirs, errMissing := attempt(theirSID), attempt(missing)
		if !errors.Is(errTheirs, store.ErrNotFound) || !errors.Is(errMissing, store.ErrNotFound) {
			t.Fatalf("errors = %v and %v, want not found for both", errTheirs, errMissing)
		}
		if strings.Contains(errTheirs.Error(), theirs) {
			t.Fatalf("error %q echoes the record's UUID", errTheirs)
		}
		if a, b := strings.ReplaceAll(errTheirs.Error(), theirSID, "<id>"), strings.ReplaceAll(errMissing.Error(), missing, "<id>"); a != b {
			t.Fatalf("not-found forms differ: %q and %q", a, b)
		}
		if ids := recordIDs(t, st, disc, o.name); len(ids) != 0 {
			t.Fatalf("caller records %v, want nothing written", ids)
		}
	})
}

// TestSupersedeMemoryRejectsDiscovery covers the requirement
// "supersede_memory does not take a discovery target".
func TestSupersedeMemoryRejectsDiscovery(t *testing.T) {
	d, st := newOriginDeps(t)
	o := newOriginOwner("origin-reject")
	ctx := context.Background()
	supersede := func(c caller, repo string, targets ...string) error {
		_, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
			storeArgs:  storeArgs{Content: "a correction", Scope: repo, Source: "user-said", Category: "decision"},
			Supersedes: targets,
		})
		return err
	}
	fact := func(c caller, disc string) (string, string) {
		return mustStoreDiscovery(t, d, c, storeDiscoveryArgs{
			Content: "a fact", Kind: "fact", Scope: disc, Citations: []citationArg{originFileCite},
		})
	}

	t.Run("A discovery target is rejected", func(t *testing.T) {
		disc, repo := originScopes()
		target, _ := fact(o.c, disc)
		wantHint(t, supersede(o.c, repo, target), "supersedes", HintNotApplicable)
		if ids := recordIDs(t, st, repo, o.name); len(ids) != 0 {
			t.Fatalf("records %v, want nothing written", ids)
		}
		if got := getOrigin(t, d, o.c, target, false); got.SupersededBy != nil {
			t.Fatalf("target superseded_by = %s, want none", *got.SupersededBy)
		}
	})

	t.Run("Each discovery target is named", func(t *testing.T) {
		disc, repo := originScopes()
		d1, sid1 := fact(o.c, disc)
		d2, sid2 := fact(o.c, disc)
		dec, _ := mustStoreDecision(t, d, o.c, repo)
		before := recordIDs(t, st, repo, o.name)
		err := supersede(o.c, repo, sid1, sid2, dec)
		wantHint(t, err, "supersedes", HintNotApplicable)
		for _, want := range []string{sid1, sid2, "store_discovery"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("message %q does not name %s", err, want)
			}
		}
		for _, id := range []string{d1, d2, dec} {
			if got := getOrigin(t, d, o.c, id, false); got.SupersededBy != nil {
				t.Errorf("target %s superseded_by = %s, want none", id, *got.SupersededBy)
			}
		}
		if after := recordIDs(t, st, repo, o.name); !slices.Equal(before, after) {
			t.Fatalf("records %v -> %v, want no write", before, after)
		}
	})

	t.Run("A shared discovery of another owner is not found", func(t *testing.T) {
		disc, repo := originScopes()
		other := newOriginOwner("origin-reject-other")
		theirs, theirSID := fact(other.c, disc)
		if _, err := d.setVisibility(ctx, other.c, setVisibilityArgs{ID: theirs, Shared: new(true)}); err != nil {
			t.Fatalf("setVisibility: %v", err)
		}
		err := supersede(o.c, repo, theirSID)
		if !errors.Is(err, store.ErrNotFound) {
			t.Fatalf("err = %v, want not found", err)
		}
		if strings.Contains(err.Error(), theirs) {
			t.Fatalf("error %q echoes the record's UUID", err)
		}
		if ids := recordIDs(t, st, repo, o.name); len(ids) != 0 {
			t.Fatalf("records %v, want nothing written", ids)
		}
	})
}

// TestExternalOriginRulePaths checks that store_memory, schedule_memory,
// supersede_memory, its validate_only preview and Connect SupersedeMemory
// reject a category=rule write whose result has external origin.
func TestExternalOriginRulePaths(t *testing.T) {
	d, st := newOriginDeps(t)
	o := newOriginOwner("origin-rule-paths")
	ctx := context.Background()
	ruleArgs := func(repo string, cites ...citationArg) storeArgs {
		return storeArgs{Content: "MUST x", Scope: repo, Source: "user-said", Category: "rule", Citations: cites}
	}
	wantBar := func(t *testing.T, err error, repo string, keep ...string) {
		t.Helper()
		if !errors.Is(err, errExternalOriginRule) {
			t.Fatalf("err = %v, want %q", err, externalRuleText)
		}
		if ids := recordIDs(t, st, repo, o.name); !slices.Equal(ids, keep) {
			t.Fatalf("records %v, want only %v", ids, keep)
		}
	}

	t.Run("store_memory rejects a url-cited rule", func(t *testing.T) {
		_, repo := originScopes()
		_, _, err := d.storeMemory(ctx, o.c, ruleArgs(repo, originURLCite))
		wantBar(t, err, repo)
	})

	t.Run("schedule_memory rejects a url-cited rule", func(t *testing.T) {
		_, repo := originScopes()
		_, _, err := d.scheduleMemory(ctx, o.c, scheduleArgs{
			storeArgs: ruleArgs(repo, originURLCite), NotAfter: d.clock().Add(time.Hour).Format(time.RFC3339),
		})
		wantBar(t, err, repo)
	})

	t.Run("supersede_memory rejects a url-cited rule", func(t *testing.T) {
		_, repo := originScopes()
		target, _ := mustStoreDecision(t, d, o.c, repo)
		_, _, err := d.supersedeMemory(ctx, o.c, supersedeArgs{storeArgs: ruleArgs(repo, originURLCite), Supersedes: []string{target}})
		wantBar(t, err, repo, target)
	})

	t.Run("supersede_memory rejects a rule over an external target", func(t *testing.T) {
		_, repo := originScopes()
		target, _ := mustStoreDecision(t, d, o.c, repo, originURLCite)
		_, _, err := d.supersedeMemory(ctx, o.c, supersedeArgs{storeArgs: ruleArgs(repo), Supersedes: []string{target}})
		wantBar(t, err, repo, target)
		if got := getOrigin(t, d, o.c, target, true); got.SupersededBy != nil {
			t.Fatalf("target superseded_by = %s, want none", *got.SupersededBy)
		}
	})

	t.Run("validate_only gives the same rejection as the real call", func(t *testing.T) {
		_, repo := originScopes()
		target, _ := mustStoreDecision(t, d, o.c, repo, originURLCite)
		_, err := d.validateSupersede(ctx, o.c, supersedeArgs{storeArgs: ruleArgs(repo), Supersedes: []string{target}, ValidateOnly: true})
		wantBar(t, err, repo, target)
	})

	t.Run("Connect SupersedeMemory rejects a rule over an external target", func(t *testing.T) {
		_, repo := originScopes()
		target, _ := mustStoreDecision(t, d, o.c, repo, originURLCite)
		api := &engramAPI{d: d}
		_, err := api.SupersedeMemory(o.conn, connect.NewRequest(&engramv1.SupersedeMemoryRequest{
			Content: "MUST x", Scope: repo, Source: "user-said", Category: "rule", Supersedes: []string{target},
		}))
		if connect.CodeOf(err) != connect.CodeFailedPrecondition || !strings.Contains(err.Error(), externalRuleText) {
			t.Fatalf("err = %v, want failed_precondition with %q", err, externalRuleText)
		}
		if ids := recordIDs(t, st, repo, o.name); !slices.Equal(ids, []string{target}) {
			t.Fatalf("records %v, want only %s", ids, target)
		}
	})
}

// TestStoreRuleRejectsExternalOrigin covers the requirement "A record with
// external origin never becomes a rule", each scenario on MCP and on
// Connect.
func TestStoreRuleRejectsExternalOrigin(t *testing.T) {
	d, st := newOriginDeps(t)
	api := &engramAPI{d: d}
	ctx := context.Background()
	lanes := []struct {
		name  string
		store func(o originOwner, a storeRuleArgs) error
		check func(t *testing.T, err error)
	}{
		{
			name: "MCP",
			store: func(o originOwner, a storeRuleArgs) error {
				_, _, err := d.storeRule(ctx, o.c, a)
				return err
			},
			check: func(t *testing.T, err error) {
				t.Helper()
				if !errors.Is(err, errExternalOriginRule) || !strings.Contains(err.Error(), externalRuleText) {
					t.Fatalf("err = %v, want %q", err, externalRuleText)
				}
			},
		},
		{
			name: "Connect",
			store: func(o originOwner, a storeRuleArgs) error {
				_, err := api.StoreRule(o.conn, connect.NewRequest(&engramv1.StoreRuleRequest{
					Id: a.ID, Content: a.Content, Scope: a.Scope, Summary: a.Summary,
				}))
				return err
			},
			check: func(t *testing.T, err error) {
				t.Helper()
				if connect.CodeOf(err) != connect.CodeFailedPrecondition || !strings.Contains(err.Error(), externalRuleText) {
					t.Fatalf("err = %v, want failed_precondition with %q", err, externalRuleText)
				}
			},
		},
	}
	rule := func(id string) storeRuleArgs {
		return storeRuleArgs{ID: id, Content: "MUST follow the doc", Scope: "rule:repo:origin-" + uuid.NewString(), Summary: "MUST follow the doc"}
	}
	// wantUnchanged asserts that the barred record still reads as before.
	wantUnchanged := func(t *testing.T, o originOwner, before store.Memory) {
		t.Helper()
		after := getOrigin(t, d, o.c, before.ID, true)
		if after.Category != before.Category || after.Kind != before.Kind || after.Content != before.Content || after.Scope != before.Scope {
			t.Fatalf("record changed: %+v -> %+v", before, after)
		}
	}

	t.Run("store_rule cannot replace a source note", func(t *testing.T) {
		for _, lane := range lanes {
			t.Run(lane.name, func(t *testing.T) {
				o := newOriginOwner("origin-rule-source")
				disc, _ := originScopes()
				id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
				before := getOrigin(t, d, o.c, id, true)
				lane.check(t, lane.store(o, rule(id)))
				wantUnchanged(t, o, before)
			})
		}
	})

	t.Run("StoreRule cannot replace an external fact", func(t *testing.T) {
		for _, lane := range lanes {
			t.Run(lane.name, func(t *testing.T) {
				o := newOriginOwner("origin-rule-fact")
				disc, _ := originScopes()
				id, _ := mustStoreDiscovery(t, d, o.c, storeDiscoveryArgs{
					Content: "a fact", Kind: "fact", Scope: disc, Citations: []citationArg{originURLCite},
				})
				before := getOrigin(t, d, o.c, id, true)
				lane.check(t, lane.store(o, rule(id)))
				wantUnchanged(t, o, before)
			})
		}
	})

	t.Run("A legacy external record is protected", func(t *testing.T) {
		for _, lane := range lanes {
			t.Run(lane.name, func(t *testing.T) {
				o := newOriginOwner("origin-rule-legacy")
				disc, _ := originScopes()
				sid, err := st.MintShortID(ctx, nil)
				if err != nil {
					t.Fatalf("MintShortID: %v", err)
				}
				// A legacy write: the payload carries no origin key.
				legacy := store.Memory{
					ID: uuid.NewString(), ShortID: sid, Content: "a legacy fact", Scope: disc, Source: "agent-inferred",
					Category: "discovery", Kind: "fact", Citations: []store.Citation{{Kind: "url", Ref: "https://example.com/doc"}},
					Actor: o.name, Owner: o.name, CreatedAt: d.clock(),
				}
				if err := st.Upsert(ctx, legacy, []float32{0.1, 0.2, 0.3}); err != nil {
					t.Fatalf("Upsert: %v", err)
				}
				before := getOrigin(t, d, o.c, legacy.ID, true)
				lane.check(t, lane.store(o, rule(legacy.ID)))
				wantUnchanged(t, o, before)
			})
		}
	})

	t.Run("An internal record can still be replaced", func(t *testing.T) {
		for _, lane := range lanes {
			t.Run(lane.name, func(t *testing.T) {
				o := newOriginOwner("origin-rule-internal")
				a := rule("")
				id, _, err := d.storeRule(ctx, o.c, a)
				if err != nil {
					t.Fatalf("storeRule: %v", err)
				}
				a.ID, a.Content = id, "MUST follow the doc, revised"
				if err := lane.store(o, a); err != nil {
					t.Fatalf("replace: %v", err)
				}
				got := getOrigin(t, d, o.c, id, false)
				if got.Content != a.Content || got.Category != "rule" {
					t.Fatalf("rule = %q (%s), want %q", got.Content, got.Category, a.Content)
				}
			})
		}
	})
}

// originModelRecord is what TestModelExternalOrigin knows of one record.
type originModelRecord struct {
	external   bool
	discovery  bool
	superseded bool
}

// originModel runs the operations of design D17 against the real store and
// checks after each step that the external mark matches the model.
type originModel struct {
	d          *deps
	c          caller
	disc, repo string
	recs       map[string]*originModelRecord
}

func (m *originModel) ids(keep func(*originModelRecord) bool) []string {
	var ids []string
	for id, r := range m.recs {
		if keep(r) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func (m *originModel) pick(t *rapid.T, label string, keep func(*originModelRecord) bool) string {
	ids := m.ids(keep)
	if len(ids) == 0 {
		t.Skip("no record fits " + label)
	}
	return rapid.SampledFrom(ids).Draw(t, label)
}

func (m *originModel) check(t *rapid.T) {
	for _, id := range m.ids(func(*originModelRecord) bool { return true }) {
		got, err := m.d.getMemory(context.Background(), m.c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory %s: %v", id, err)
		}
		wantOrigin(t, "record "+id, got, m.recs[id].external)
	}
}

// TestModelExternalOrigin covers the requirement "External origin never
// reverts": its two scenarios, then a state machine over every operation.
func TestModelExternalOrigin(t *testing.T) {
	d, _ := newOriginDeps(t)
	ctx := context.Background()

	t.Run("Update keeps the mark", func(t *testing.T) {
		o := newOriginOwner("origin-model-update")
		disc, _ := originScopes()
		id, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		content, tags := "the note, rewritten", []string{"rewritten"}
		if _, err := d.updateMemory(ctx, o.c, updateArgs{ID: id, Content: &content, Tags: &tags}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		getOrigin(t, d, o.c, id, true)
	})

	t.Run("Supersession carries the mark", func(t *testing.T) {
		o := newOriginOwner("origin-model-supersede")
		disc, _ := originScopes()
		target, _ := mustStoreDiscovery(t, d, o.c, sourceNote(disc))
		id, _ := mustStoreDiscovery(t, d, o.c, storeDiscoveryArgs{
			Content: "a fact", Kind: "fact", Scope: disc, Citations: []citationArg{originFileCite}, Supersedes: []string{target},
		})
		getOrigin(t, d, o.c, id, true)
	})

	t.Run("state machine", func(t *testing.T) {
		run := uuid.NewString()
		var checks atomic.Uint32
		rapid.Check(t, func(t *rapid.T) {
			n := checks.Add(1)
			owner := fmt.Sprintf("origin-model-%s-%d", run, n)
			m := &originModel{
				d: d, c: callerForOwner(owner),
				disc: fmt.Sprintf("discovery:repo:origin-model-%s-%d", run, n),
				repo: fmt.Sprintf("repo:origin-model-%s-%d", run, n),
				recs: map[string]*originModelRecord{},
			}
			defer func() {
				for _, sc := range []string{m.disc, m.repo} {
					_ = d.st.DeleteAll(ctx, sc, store.Authenticated(owner))
				}
			}()
			cites := func(t *rapid.T) ([]citationArg, bool) {
				url := rapid.Bool().Draw(t, "url")
				if url {
					return []citationArg{originFileCite, originURLCite}, true
				}
				return []citationArg{originFileCite}, false
			}
			live := func(discovery bool) func(*originModelRecord) bool {
				return func(r *originModelRecord) bool { return r.discovery == discovery && !r.superseded }
			}
			anyRec := func(*originModelRecord) bool { return true }

			t.Repeat(map[string]func(*rapid.T){
				"store_discovery": func(t *rapid.T) {
					kind := rapid.SampledFrom([]string{"map", "fact", "source", "negative"}).Draw(t, "kind")
					a := storeDiscoveryArgs{Content: "model " + kind, Kind: kind, Scope: m.disc}
					var url bool
					a.Citations, url = cites(t)
					if kind == "negative" {
						a.Queries, a.Providers = []string{"model query"}, []string{"model provider"}
						a.NotAfter = d.clock().Add(time.Hour).Format(time.RFC3339)
					}
					id, _, err := d.storeDiscovery(ctx, m.c, a)
					if err != nil {
						t.Fatalf("storeDiscovery %s: %v", kind, err)
					}
					m.recs[id] = &originModelRecord{discovery: true, external: kind == "source" || kind == "negative" || url}
				},
				"store_memory": func(t *rapid.T) {
					cs, url := cites(t)
					id, _, err := d.storeMemory(ctx, m.c, storeArgs{Content: "model decision", Scope: m.repo, Source: "user-said", Category: "decision", Citations: cs})
					if err != nil {
						t.Fatalf("storeMemory: %v", err)
					}
					m.recs[id] = &originModelRecord{external: url}
				},
				"update": func(t *rapid.T) {
					id := m.pick(t, "update", anyRec)
					content, tags := "model updated", []string{rapid.SampledFrom([]string{"a", "b"}).Draw(t, "tag")}
					_, _ = d.updateMemory(ctx, m.c, updateArgs{ID: id, Content: &content, Tags: &tags})
				},
				"add_queries": func(t *rapid.T) {
					id := m.pick(t, "add_queries", func(r *originModelRecord) bool { return r.discovery })
					_, _ = d.updateMemory(ctx, m.c, updateArgs{ID: id, AddQueries: []string{"model later query"}})
				},
				"replace": func(t *rapid.T) {
					id := m.pick(t, "replace", live(true))
					if _, _, err := d.storeDiscovery(ctx, m.c, storeDiscoveryArgs{
						ID: id, Content: "model replaced", Kind: "map", Scope: m.disc, Citations: []citationArg{originFileCite},
					}); err != nil {
						t.Fatalf("replace %s: %v", id, err)
					}
					got, err := d.getMemory(ctx, m.c, idArgs{ID: id})
					if err != nil {
						t.Fatalf("getMemory %s: %v", id, err)
					}
					if got.Kind != "map" || got.Content != "model replaced" {
						t.Fatalf("replace %s left kind %q content %q", id, got.Kind, got.Content)
					}
				},
				"supersede_discovery": func(t *rapid.T) {
					target := m.pick(t, "supersede_discovery", live(true))
					id, _, err := d.storeDiscovery(ctx, m.c, storeDiscoveryArgs{
						Content: "model successor", Kind: "map", Scope: m.disc, Citations: []citationArg{originFileCite}, Supersedes: []string{target},
					})
					if err != nil {
						return
					}
					m.recs[target].superseded = true
					m.recs[id] = &originModelRecord{discovery: true, external: m.recs[target].external}
				},
				"supersede_memory": func(t *rapid.T) {
					target := m.pick(t, "supersede_memory", live(false))
					id, _, err := d.supersedeMemory(ctx, m.c, supersedeArgs{
						storeArgs:  storeArgs{Content: "model correction", Scope: m.repo, Source: "user-said", Category: "decision", Citations: []citationArg{originFileCite}},
						Supersedes: []string{target},
					})
					if err != nil {
						return
					}
					m.recs[target].superseded = true
					m.recs[id] = &originModelRecord{external: m.recs[target].external}
				},
				"archive": func(t *rapid.T) {
					_, _ = d.archiveMemory(ctx, m.c, archiveArgs{IDs: []string{m.pick(t, "archive", anyRec)}})
				},
				"restore": func(t *rapid.T) {
					_, _ = d.restoreMemory(ctx, m.c, archiveArgs{IDs: []string{m.pick(t, "restore", anyRec)}})
				},
				"set_visibility": func(t *rapid.T) {
					id := m.pick(t, "set_visibility", anyRec)
					_, _ = d.setVisibility(ctx, m.c, setVisibilityArgs{ID: id, Shared: new(rapid.Bool().Draw(t, "shared"))})
				},
				"": m.check,
			})
		})
	})
}
