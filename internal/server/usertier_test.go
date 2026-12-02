// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Tests of the user scope tier against a real Qdrant: the
// three exact scope strings, the tail rejection, owner-only reads (the
// shared-bucket exclusion and the user-tier-private Cedar forbid), the
// never-shared write guard, and the rule tier's visibility.

package server

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/store/storetest"
)

// newUserTierDeps builds deps on a fresh collection, so a cross-scope read
// (ListScopes scans at most 1000 records) sees only this test's records.
func newUserTierDeps(t *testing.T) *deps {
	t.Helper()
	c := storetest.Dial(t, storetest.RecvLimit)
	name := testCollection("usertier_" + uuid.NewString())
	st := newTestStore(t, c, name)
	if err := st.EnsureCollection(context.Background(), 3); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	t.Cleanup(func() { _ = c.DeleteCollection(context.Background(), name) })
	return &deps{st: st, em: fakeEmbedder{}}
}

// userTierOwner is one authenticated caller of a test, on both lanes.
type userTierOwner struct {
	name string
	ctx  context.Context
	c    caller
	conn context.Context
}

func newUserTierOwner(t *testing.T, label string) userTierOwner {
	t.Helper()
	name := "sub-usertier-" + label + "-" + uuid.NewString()
	ctx := authedContext(t, name)
	return userTierOwner{name: name, ctx: ctx, c: callerFor(ctx, t), conn: connectCtxFor(name)}
}

// seedRecord writes a record straight to the store, bypassing every write
// guard: it stands for a record the write guards refuse, such as a user-tier
// record stored shared.
func seedRecord(t *testing.T, d *deps, o userTierOwner, sc, category, visibility string) store.Memory {
	t.Helper()
	ctx := context.Background()
	sid, err := d.st.MintShortID(ctx, nil)
	if err != nil {
		t.Fatalf("MintShortID: %v", err)
	}
	m := store.Memory{
		ID: uuid.NewString(), ShortID: sid, Content: "seeded " + category + " in " + sc,
		Scope: sc, Source: "user-said", Category: category, Visibility: visibility,
		Summary: "seeded", Actor: o.name, Owner: o.name, CreatedAt: time.Now().UTC(),
	}
	if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	return m
}

func storeUserMemory(t *testing.T, d *deps, o userTierOwner, sc string) (string, string) {
	t.Helper()
	id, sid, err := d.storeMemory(o.ctx, o.c, storeArgs{
		Content: "a preference in " + sc, Scope: sc, Source: "user-said", Category: "preference",
	})
	if err != nil {
		t.Fatalf("storeMemory %s: %v", sc, err)
	}
	return id, sid
}

func storeUserRule(t *testing.T, d *deps, o userTierOwner, sc string) (string, string) {
	t.Helper()
	id, sid, err := d.storeRule(o.ctx, o.c, storeRuleArgs{Content: "MUST do the thing", Scope: sc, Summary: "MUST do the thing"})
	if err != nil {
		t.Fatalf("storeRule %s: %v", sc, err)
	}
	return id, sid
}

func storeUserDiscovery(t *testing.T, d *deps, o userTierOwner, sc string) (string, string) {
	t.Helper()
	id, sid, err := d.storeDiscovery(o.ctx, o.c, storeDiscoveryArgs{
		Content: "a fact about a public library", Kind: "fact", Scope: sc,
		Citations: []citationArg{{Kind: "url", Ref: "https://example.com/doc"}},
	})
	if err != nil {
		t.Fatalf("storeDiscovery %s: %v", sc, err)
	}
	return id, sid
}

func listIDs(t *testing.T, d *deps, o userTierOwner, req coreListRequest) []string {
	t.Helper()
	if req.Limit == 0 {
		req.Limit = 1000
	}
	res, err := d.listMemory(o.ctx, o.c, req)
	if err != nil {
		t.Fatalf("listMemory %+v: %v", req, err)
	}
	ids := make([]string, 0, len(res.Memories))
	for _, m := range res.Memories {
		ids = append(ids, m.ID)
	}
	return ids
}

func getVisibility(t *testing.T, d *deps, o userTierOwner, id string) string {
	t.Helper()
	m, err := d.getMemory(o.ctx, o.c, idArgs{ID: id})
	if err != nil {
		t.Fatalf("getMemory %s: %v", id, err)
	}
	return m.Visibility
}

func wantNotFoundNoEcho(t *testing.T, err error, uuidOf string) {
	t.Helper()
	if !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("err = %v, want store.ErrNotFound", err)
	}
	if strings.Contains(err.Error(), uuidOf) {
		t.Fatalf("error %q echoes the record's UUID", err)
	}
}

func wantArgErr(t *testing.T, err error, field string, hint HintCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want field=%s hint=%s", field, hint)
	}
	if got := argFieldsOf(err); !slices.Equal(got, []string{field}) {
		t.Fatalf("fields = %v, want [%s] (err %v)", got, field, err)
	}
	if got := argHintOf(err); got != hint {
		t.Fatalf("hint = %q, want %q (err %v)", got, hint, err)
	}
}

func TestUserTierScopes(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "scopes-a")

	t.Run("A preference in the user tier", func(t *testing.T) {
		id, _ := storeUserMemory(t, d, a, "user")
		m, err := d.getMemory(a.ctx, a.c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if m.Scope != "user" || m.Owner != a.name || m.Visibility != "" {
			t.Fatalf("got scope=%q owner=%q visibility=%q, want user, %q, private", m.Scope, m.Owner, m.Visibility, a.name)
		}
	})
	t.Run("A rule in the user tier", func(t *testing.T) {
		id, sid := storeUserRule(t, d, a, "rule:user")
		if id == "" || sid == "" {
			t.Fatalf("id=%q short_id=%q, want both", id, sid)
		}
		m, err := d.getMemory(a.ctx, a.c, idArgs{ID: sid})
		if err != nil || m.Scope != "rule:user" {
			t.Fatalf("getMemory: scope=%q err=%v, want rule:user", m.Scope, err)
		}
	})
	t.Run("A discovery in the user tier", func(t *testing.T) {
		id, _ := storeUserDiscovery(t, d, a, "discovery:user")
		m, err := d.getMemory(a.ctx, a.c, idArgs{ID: id})
		if err != nil || m.Scope != "discovery:user" || m.Visibility != "" {
			t.Fatalf("getMemory: scope=%q visibility=%q err=%v, want discovery:user private", m.Scope, m.Visibility, err)
		}
	})
	t.Run("A scheduled record in the user tier", func(t *testing.T) {
		nb := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
		id, _, err := d.scheduleMemory(a.ctx, a.c, scheduleArgs{
			storeArgs: storeArgs{Content: "remind me later", Scope: "user", Source: "user-said", Category: "preference"},
			NotBefore: nb,
		})
		if err != nil {
			t.Fatalf("scheduleMemory: %v", err)
		}
		if slices.Contains(listIDs(t, d, a, coreListRequest{Scope: "user"}), id) {
			t.Fatal("a not-yet-active user-tier record appears in the owner's recall")
		}
	})
}

func TestUserTierScopeTail(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "tail-a")
	b := newUserTierOwner(t, "tail-b")
	api := &engramAPI{d: d}

	t.Run("Memory scope with a tail", func(t *testing.T) {
		_, _, err := d.storeMemory(a.ctx, a.c, storeArgs{Content: "x", Scope: "user:dotfiles", Source: "user-said", Category: "preference"})
		wantArgErr(t, err, "scope", HintFormat)
		if ids := listIDs(t, d, a, coreListRequest{Scope: "user:dotfiles"}); len(ids) != 0 {
			t.Fatalf("a rejected write stored %d records", len(ids))
		}
	})
	t.Run("Rule scope with a tail", func(t *testing.T) {
		_, _, err := d.storeRule(a.ctx, a.c, storeRuleArgs{Content: "MUST", Scope: "rule:user:vcs", Summary: "MUST"})
		wantArgErr(t, err, "scope", HintFormat)
		if ids := listIDs(t, d, a, coreListRequest{Scope: "rule:user:vcs"}); len(ids) != 0 {
			t.Fatalf("a rejected write stored %d records", len(ids))
		}
	})
	t.Run("Discovery scope with a tail", func(t *testing.T) {
		_, _, err := d.storeDiscovery(a.ctx, a.c, storeDiscoveryArgs{
			Content: "x", Kind: "fact", Scope: "discovery:user:golang",
			Citations: []citationArg{{Kind: "url", Ref: "https://example.com"}},
		})
		wantArgErr(t, err, "scope", HintFormat)
		if ids := listIDs(t, d, a, coreListRequest{Scope: "discovery:user:golang"}); len(ids) != 0 {
			t.Fatalf("a rejected write stored %d records", len(ids))
		}
	})
	t.Run("Schedule and supersede with a tail", func(t *testing.T) {
		tailed := storeArgs{Content: "x", Scope: "user:dotfiles", Source: "user-said", Category: "preference"}
		_, _, err := d.scheduleMemory(a.ctx, a.c, scheduleArgs{storeArgs: tailed, NotAfter: time.Now().Add(time.Hour).UTC().Format(time.RFC3339)})
		wantArgErr(t, err, "scope", HintFormat)
		target, _ := storeUserMemory(t, d, a, "user")
		_, _, err = d.supersedeMemory(a.ctx, a.c, supersedeArgs{storeArgs: tailed, Supersedes: []string{target}})
		wantArgErr(t, err, "scope", HintFormat)
	})
	t.Run("Same rejection on Connect", func(t *testing.T) {
		_, err := api.StoreMemory(a.conn, connect.NewRequest(&engramv1.StoreMemoryRequest{
			Content: "x", Scope: "user:dotfiles", Source: "user-said", Category: "preference",
		}))
		if got := connect.CodeOf(err); got != connect.CodeInvalidArgument {
			t.Fatalf("code = %v, want invalid_argument (err %v)", got, err)
		}
		if !strings.Contains(err.Error(), "field=scope hint=format") {
			t.Fatalf("message %q does not carry field=scope hint=format", err)
		}
	})
	t.Run("A scope that only starts with the word user", func(t *testing.T) {
		id, _ := storeUserMemory(t, d, a, "username-service")
		if !slices.Contains(listIDs(t, d, a, coreListRequest{Scope: "username-service"}), id) {
			t.Fatal("record in username-service was not stored")
		}
	})
	t.Run("A prefix with an empty tail", func(t *testing.T) {
		_, _, err := d.storeMemory(a.ctx, a.c, storeArgs{Content: "x", Scope: "user:", Source: "user-said", Category: "preference"})
		wantArgErr(t, err, "scope", HintFormat)
		_, _, err = d.storeDiscovery(a.ctx, a.c, storeDiscoveryArgs{
			Content: "x", Kind: "fact", Scope: "discovery:user:",
			Citations: []citationArg{{Kind: "url", Ref: "https://example.com"}},
		})
		wantArgErr(t, err, "scope", HintFormat)
	})
	t.Run("A record that already carries a tailed scope", func(t *testing.T) {
		m := seedRecord(t, d, a, "user:dotfiles", "preference", "shared")
		if !slices.Contains(listIDs(t, d, b, coreListRequest{Scope: "user:dotfiles"}), m.ID) {
			t.Fatal("another caller lost read access to a shared record in a tailed scope")
		}
	})
}

func TestUserTierOwnerOnlyRead(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "read-a")
	b := newUserTierOwner(t, "read-b")
	api := &engramAPI{d: d}

	t.Run("Another caller searches the user scope", func(t *testing.T) {
		id, _ := storeUserMemory(t, d, a, "user")
		shared := seedRecord(t, d, a, "user", "preference", "shared")
		res, err := d.searchMemory(b.ctx, b.c, coreSearchRequest{Scope: "user", Query: "a preference", K: 50})
		if err != nil {
			t.Fatalf("searchMemory: %v", err)
		}
		for _, m := range res.Memories {
			if m.ID == id || m.Owner == a.name {
				t.Fatalf("caller B's search returned caller A's user-tier record %s", m.ID)
			}
		}
		resp, err := api.SearchMemories(b.conn, connect.NewRequest(&engramv1.SearchMemoriesRequest{Scope: "user", Query: "a preference"}))
		if err != nil {
			t.Fatalf("Connect SearchMemories: %v", err)
		}
		for _, m := range resp.Msg.GetMemories() {
			if m.GetId() == id || m.GetId() == shared.ID {
				t.Fatal("Connect SearchMemories returned caller A's user-tier record to caller B")
			}
		}
	})
	t.Run("Another caller fetches the record by id", func(t *testing.T) {
		id, sid := storeUserRule(t, d, a, "rule:user")
		_, err := d.getMemory(b.ctx, b.c, idArgs{ID: sid})
		wantNotFoundNoEcho(t, err, id)
		_, err = api.GetMemory(b.conn, connect.NewRequest(&engramv1.GetMemoryRequest{Id: sid}))
		if got := connect.CodeOf(err); got != connect.CodeNotFound {
			t.Fatalf("Connect GetMemory code = %v, want not_found", got)
		}
		if strings.Contains(err.Error(), id) {
			t.Fatalf("Connect error %q echoes the record's UUID", err)
		}
	})
	t.Run("A user-tier record stored shared before this change", func(t *testing.T) {
		m := seedRecord(t, d, a, "user", "preference", "shared")
		if slices.Contains(listIDs(t, d, b, coreListRequest{CrossSpine: true}), m.ID) {
			t.Fatal("caller B's cross-spine list returned caller A's shared user-tier record")
		}
		resp, err := api.ListMemories(b.conn, connect.NewRequest(&engramv1.ListMemoriesRequest{CrossSpine: true, Limit: 1000}))
		if err != nil {
			t.Fatalf("Connect ListMemories: %v", err)
		}
		for _, got := range resp.Msg.GetMemories() {
			if got.GetId() == m.ID {
				t.Fatal("Connect ListMemories returned caller A's shared user-tier record to caller B")
			}
		}
		if slices.Contains(resp.Msg.GetSearchedScopes(), "user") {
			t.Fatalf("searched_scopes %v names user for caller B", resp.Msg.GetSearchedScopes())
		}
	})
	t.Run("Shared records in the rule and discovery user tier", func(t *testing.T) {
		rule := seedRecord(t, d, a, "rule:user", "rule", "shared")
		disc := seedRecord(t, d, a, "discovery:user", "discovery", "shared")
		rules, _, err := d.listRuleRecords(b.ctx, b.c, listRulesArgs{})
		if err != nil {
			t.Fatalf("listRuleRecords: %v", err)
		}
		for _, r := range rules {
			if r.ID == rule.ID {
				t.Fatal("caller B's list_rules returned caller A's shared rule:user rule")
			}
		}
		found, err := d.searchDiscovery(b.ctx, b.c, searchDiscoveryArgs{Query: "seeded", Scope: "discovery:user", K: 50})
		if err != nil {
			t.Fatalf("searchDiscovery: %v", err)
		}
		for _, m := range found {
			if m.ID == disc.ID {
				t.Fatal("caller B's search_discovery returned caller A's shared discovery:user record")
			}
		}
		for _, m := range []store.Memory{rule, disc} {
			_, err := d.getMemory(b.ctx, b.c, idArgs{ID: m.ShortID})
			wantNotFoundNoEcho(t, err, m.ID)
		}
	})

	// Four records of caller A in user, one per derived state.
	derived := func(t *testing.T) []string {
		t.Helper()
		archived, _ := storeUserMemory(t, d, a, "user")
		if _, err := d.archiveMemory(a.ctx, a.c, archiveArgs{IDs: []string{archived}}); err != nil {
			t.Fatalf("archiveMemory: %v", err)
		}
		superseded, _ := storeUserMemory(t, d, a, "user")
		if _, _, err := d.supersedeMemory(a.ctx, a.c, supersedeArgs{
			storeArgs:  storeArgs{Content: "the corrected preference", Scope: "user", Source: "user-said", Category: "preference"},
			Supersedes: []string{superseded},
		}); err != nil {
			t.Fatalf("supersedeMemory: %v", err)
		}
		past := time.Now().Add(-time.Hour).UTC()
		future := time.Now().Add(time.Hour).UTC()
		expired := seedRecord(t, d, a, "user", "preference", "")
		expired.NotAfter = &past
		scheduled := seedRecord(t, d, a, "user", "preference", "")
		scheduled.NotBefore = &future
		for _, m := range []store.Memory{expired, scheduled} {
			if err := d.st.Upsert(context.Background(), m, []float32{0.1, 0.2, 0.3}); err != nil {
				t.Fatalf("Upsert window: %v", err)
			}
		}
		return []string{archived, superseded, expired.ID, scheduled.ID}
	}
	states := derived(t)

	t.Run("Derived states for the owner", func(t *testing.T) {
		listed := listIDs(t, d, a, coreListRequest{Scope: "user"})
		for _, id := range states {
			if slices.Contains(listed, id) {
				t.Fatalf("record %s in a derived state appears in the owner's list", id)
			}
			if _, err := d.getMemory(a.ctx, a.c, idArgs{ID: id}); err != nil {
				t.Fatalf("owner get_memory %s: %v", id, err)
			}
		}
	})
	t.Run("Derived states for another caller", func(t *testing.T) {
		for _, id := range states {
			_, err := d.getMemory(b.ctx, b.c, idArgs{ID: id})
			if !errors.Is(err, store.ErrNotFound) {
				t.Fatalf("caller B get_memory %s: err = %v, want not found", id, err)
			}
		}
	})
	t.Run("Auth disabled", func(t *testing.T) {
		anon := userTierOwner{name: "", ctx: context.Background(), c: callerFor(context.Background(), t)}
		id, _ := storeUserMemory(t, d, anon, "user")
		if !slices.Contains(listIDs(t, d, anon, coreListRequest{Scope: "user"}), id) {
			t.Fatal("the anonymous caller cannot list its own user-tier record")
		}
	})
}

func TestUserTierCrossSpineCoverage(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "cov-a")
	b := newUserTierOwner(t, "cov-b")
	api := &engramAPI{d: d}
	repo := "repo:a/b-" + uuid.NewString()
	storeUserMemory(t, d, a, "user")
	seedRecord(t, d, a, "user", "preference", "shared")
	storeUserMemory(t, d, a, repo)

	search := func(o userTierOwner) []string {
		resp, err := api.SearchMemories(o.conn, connect.NewRequest(&engramv1.SearchMemoriesRequest{CrossSpine: true, Query: "a preference"}))
		if err != nil {
			t.Fatalf("SearchMemories cross_spine: %v", err)
		}
		return resp.Msg.GetSearchedScopes()
	}
	t.Run("Owner sees the user scope", func(t *testing.T) {
		got := search(a)
		if !slices.Contains(got, "user") || !slices.Contains(got, repo) {
			t.Fatalf("searched_scopes = %v, want user and %s", got, repo)
		}
	})
	t.Run("Another caller does not see it", func(t *testing.T) {
		storeUserMemory(t, d, b, "repo:b-"+uuid.NewString())
		if got := search(b); slices.Contains(got, "user") {
			t.Fatalf("searched_scopes = %v names user for caller B", got)
		}
	})
}

func TestUserTierNeverShared(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "share-a")
	b := newUserTierOwner(t, "share-b")

	t.Run("set_visibility shared on a user-tier memory", func(t *testing.T) {
		id, _ := storeUserMemory(t, d, a, "user")
		_, err := d.setVisibility(a.ctx, a.c, setVisibilityArgs{ID: id, Shared: boolp(true)})
		wantArgErr(t, err, "shared", HintNotApplicable)
		if v := getVisibility(t, d, a, id); v != "" {
			t.Fatalf("visibility = %q, want private", v)
		}
	})
	t.Run("update_memory shared on a user-tier discovery", func(t *testing.T) {
		id, _ := storeUserDiscovery(t, d, a, "discovery:user")
		before, err := d.getMemory(a.ctx, a.c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		_, err = d.updateMemory(a.ctx, a.c, updateArgs{ID: id, Shared: boolp(true), Content: strp("changed content")})
		wantArgErr(t, err, "shared", HintNotApplicable)
		after, err := d.getMemory(a.ctx, a.c, idArgs{ID: id})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if after.Visibility != "" || after.Content != before.Content {
			t.Fatalf("rejected update changed the record: visibility=%q content=%q", after.Visibility, after.Content)
		}
	})
	t.Run("Private stays private", func(t *testing.T) {
		id, _ := storeUserMemory(t, d, a, "user")
		if _, err := d.setVisibility(a.ctx, a.c, setVisibilityArgs{ID: id, Shared: boolp(false)}); err != nil {
			t.Fatalf("set_visibility shared=false: %v", err)
		}
		if v := getVisibility(t, d, a, id); v != "" {
			t.Fatalf("visibility = %q, want private", v)
		}
	})
	t.Run("Another caller tries to share the record", func(t *testing.T) {
		id, sid := storeUserMemory(t, d, a, "user")
		_, err := d.setVisibility(b.ctx, b.c, setVisibilityArgs{ID: sid, Shared: boolp(true)})
		wantNotFoundNoEcho(t, err, id)
		_, missing := d.setVisibility(b.ctx, b.c, setVisibilityArgs{ID: uuid.NewString(), Shared: boolp(true)})
		if !errors.Is(missing, store.ErrNotFound) {
			t.Fatalf("missing id: err = %v, want not found", missing)
		}
	})
}

func TestRuleVisibilityFollowsTier(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "ruletier-a")

	t.Run("MCP store_rule in the user tier", func(t *testing.T) {
		id, _ := storeUserRule(t, d, a, "rule:user")
		if v := getVisibility(t, d, a, id); v != "" {
			t.Fatalf("visibility = %q, want private", v)
		}
	})
	t.Run("MCP store_rule in the project tier", func(t *testing.T) {
		id, _ := storeUserRule(t, d, a, "rule:project:infra-"+uuid.NewString())
		if v := getVisibility(t, d, a, id); v != "shared" {
			t.Fatalf("visibility = %q, want shared", v)
		}
	})
	t.Run("Replace moves a rule into the user tier", func(t *testing.T) {
		id, sid := storeUserRule(t, d, a, "rule:repo:a/b-"+uuid.NewString())
		gotID, gotSID, err := d.storeRule(a.ctx, a.c, storeRuleArgs{ID: id, Content: "MUST everywhere", Scope: "rule:user", Summary: "MUST everywhere"})
		if err != nil {
			t.Fatalf("storeRule replace: %v", err)
		}
		m, err := d.getMemory(a.ctx, a.c, idArgs{ID: gotID})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if gotSID != sid || m.Scope != "rule:user" || m.Visibility != "" {
			t.Fatalf("got short_id=%q scope=%q visibility=%q, want %q rule:user private", gotSID, m.Scope, m.Visibility, sid)
		}
	})
}

func TestStoreRuleConnectTier(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "connrule-a")
	b := newUserTierOwner(t, "connrule-b")
	api := &engramAPI{d: d}
	storeRuleConn := func(o userTierOwner, sc, id string) (*connect.Response[engramv1.StoreRuleResponse], error) {
		return api.StoreRule(o.conn, connect.NewRequest(&engramv1.StoreRuleRequest{Content: "MUST x", Scope: sc, Summary: "MUST x", Id: id}))
	}

	t.Run("Rule stored", func(t *testing.T) {
		resp, err := storeRuleConn(a, "rule:repo:x-"+uuid.NewString(), "")
		if err != nil {
			t.Fatalf("StoreRule: %v", err)
		}
		if resp.Msg.GetShortId() == "" || getVisibility(t, d, a, resp.Msg.GetId()) != "shared" {
			t.Fatal("a repository rule over Connect is not stored shared with a short_id")
		}
	})
	t.Run("User-tier rule stored", func(t *testing.T) {
		resp, err := storeRuleConn(a, "rule:user", "")
		if err != nil {
			t.Fatalf("StoreRule: %v", err)
		}
		if resp.Msg.GetShortId() == "" || getVisibility(t, d, a, resp.Msg.GetId()) != "" {
			t.Fatal("a rule:user rule over Connect is not stored private with a short_id")
		}
	})
	t.Run("Replace in place", func(t *testing.T) {
		first, err := storeRuleConn(a, "rule:user", "")
		if err != nil {
			t.Fatalf("StoreRule: %v", err)
		}
		second, err := api.StoreRule(a.conn, connect.NewRequest(&engramv1.StoreRuleRequest{
			Content: "MUST y", Scope: "rule:user", Summary: "MUST y", Tags: []string{"vcs"}, Id: first.Msg.GetId(),
		}))
		if err != nil {
			t.Fatalf("StoreRule replace: %v", err)
		}
		m, err := d.getMemory(a.ctx, a.c, idArgs{ID: first.Msg.GetId()})
		if err != nil {
			t.Fatalf("getMemory: %v", err)
		}
		if second.Msg.GetShortId() != first.Msg.GetShortId() || m.Content != "MUST y" || m.Summary != "MUST y" || !slices.Equal(m.Tags, []string{"vcs"}) {
			t.Fatalf("replace: short_id %q→%q content=%q summary=%q tags=%v", first.Msg.GetShortId(), second.Msg.GetShortId(), m.Content, m.Summary, m.Tags)
		}
	})
	t.Run("Replace a rule the caller does not own", func(t *testing.T) {
		first, err := storeRuleConn(a, "rule:user", "")
		if err != nil {
			t.Fatalf("StoreRule: %v", err)
		}
		_, err = storeRuleConn(b, "rule:user", first.Msg.GetShortId())
		if got := connect.CodeOf(err); got != connect.CodeNotFound {
			t.Fatalf("code = %v, want not_found (err %v)", got, err)
		}
		if strings.Contains(err.Error(), first.Msg.GetId()) {
			t.Fatalf("error %q echoes the rule's UUID", err)
		}
	})
}

func TestRuleVisibilityCannotChange(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "rulefix-a")
	b := newUserTierOwner(t, "rulefix-b")
	api := &engramAPI{d: d}
	repoRule := func() string {
		id, _ := storeUserRule(t, d, a, "rule:repo:a/b-"+uuid.NewString())
		return id
	}
	wantImmutable := func(t *testing.T, err error) {
		t.Helper()
		if !errors.Is(err, errRuleImmutable) {
			t.Fatalf("err = %v, want the rule-immutability error", err)
		}
		if !strings.Contains(err.Error(), "a rule's visibility follows its tier") {
			t.Fatalf("message %q does not say that a rule's visibility follows its tier", err)
		}
	}

	t.Run("Share a user-tier rule", func(t *testing.T) {
		id, _ := storeUserRule(t, d, a, "rule:user")
		_, err := d.updateMemory(a.ctx, a.c, updateArgs{ID: id, Shared: boolp(true)})
		wantImmutable(t, err)
		if v := getVisibility(t, d, a, id); v != "" {
			t.Fatalf("visibility = %q, want private", v)
		}
	})
	t.Run("Make a repository rule private", func(t *testing.T) {
		id := repoRule()
		_, err := d.updateMemory(a.ctx, a.c, updateArgs{ID: id, Shared: boolp(false)})
		wantImmutable(t, err)
		if v := getVisibility(t, d, a, id); v != "shared" {
			t.Fatalf("visibility = %q, want shared", v)
		}
	})
	t.Run("Keep a user-tier rule private", func(t *testing.T) {
		id, _ := storeUserRule(t, d, a, "rule:user")
		if _, err := d.updateMemory(a.ctx, a.c, updateArgs{ID: id, Shared: boolp(false)}); err != nil {
			t.Fatalf("update_memory shared=false on rule:user: %v", err)
		}
		if v := getVisibility(t, d, a, id); v != "" {
			t.Fatalf("visibility = %q, want private", v)
		}
	})
	t.Run("Keep a repository rule shared", func(t *testing.T) {
		id := repoRule()
		if _, err := d.updateMemory(a.ctx, a.c, updateArgs{ID: id, Shared: boolp(true)}); err != nil {
			t.Fatalf("update_memory shared=true on a repository rule: %v", err)
		}
		if v := getVisibility(t, d, a, id); v != "shared" {
			t.Fatalf("visibility = %q, want shared", v)
		}
	})
	t.Run("set_visibility on a user-tier rule", func(t *testing.T) {
		id, _ := storeUserRule(t, d, a, "rule:user")
		_, err := d.setVisibility(a.ctx, a.c, setVisibilityArgs{ID: id, Shared: boolp(false)})
		wantImmutable(t, err)
		_, err = api.SetVisibility(a.conn, connect.NewRequest(&engramv1.SetVisibilityRequest{Id: id, Visibility: engramv1.Visibility_VISIBILITY_SHARED}))
		if got := connect.CodeOf(err); got != connect.CodeFailedPrecondition {
			t.Fatalf("Connect code = %v, want failed_precondition", got)
		}
	})
	t.Run("Another caller targets a user-tier rule", func(t *testing.T) {
		id, sid := storeUserRule(t, d, a, "rule:user")
		_, err := d.setVisibility(b.ctx, b.c, setVisibilityArgs{ID: sid, Shared: boolp(true)})
		if errors.Is(err, errRuleImmutable) {
			t.Fatal("caller B got the rule-immutability error, which confirms that the rule exists")
		}
		wantNotFoundNoEcho(t, err, id)
	})
}

func TestListRulesUserTier(t *testing.T) {
	d := newUserTierDeps(t)
	a := newUserTierOwner(t, "listrules-a")
	b := newUserTierOwner(t, "listrules-b")
	api := &engramAPI{d: d}
	repo := "rule:repo:a/b-" + uuid.NewString()
	userRule, _ := storeUserRule(t, d, a, "rule:user")
	sharedRule := seedRecord(t, d, a, "rule:user", "rule", "shared").ID
	repoRule, _ := storeUserRule(t, d, b, repo)

	listAll := func(o userTierOwner) ([]string, []string) {
		resp, err := api.ListRules(o.conn, connect.NewRequest(&engramv1.ListRulesRequest{}))
		if err != nil {
			t.Fatalf("ListRules: %v", err)
		}
		ids := make([]string, 0, len(resp.Msg.GetRules()))
		for _, r := range resp.Msg.GetRules() {
			ids = append(ids, r.GetId())
		}
		// The MCP lane shares the core; check it returns the same rule set.
		ms, _, err := d.listRuleRecords(o.ctx, o.c, listRulesArgs{})
		if err != nil {
			t.Fatalf("listRuleRecords: %v", err)
		}
		core := make([]string, 0, len(ms))
		for _, m := range ms {
			core = append(core, m.ID)
		}
		if !slices.Equal(ids, core) {
			t.Fatalf("Connect rules %v differ from the core's %v", ids, core)
		}
		return ids, resp.Msg.GetSearchedScopes()
	}

	t.Run("Owner lists every rule", func(t *testing.T) {
		ids, scopes := listAll(a)
		if !slices.Contains(ids, userRule) || !slices.Contains(ids, repoRule) {
			t.Fatalf("rules %v, want both %s and %s", ids, userRule, repoRule)
		}
		if !slices.Contains(scopes, "rule:user") || !slices.Contains(scopes, repo) {
			t.Fatalf("searched_scopes = %v, want rule:user and %s", scopes, repo)
		}
	})
	t.Run("Another caller lists every rule", func(t *testing.T) {
		ids, scopes := listAll(b)
		if slices.Contains(ids, userRule) || slices.Contains(ids, sharedRule) {
			t.Fatal("caller B's list holds caller A's rule:user rule")
		}
		if slices.Contains(scopes, "rule:user") {
			t.Fatalf("searched_scopes = %v names rule:user for caller B", scopes)
		}
	})
	t.Run("Explicit user-tier scope", func(t *testing.T) {
		c := newUserTierOwner(t, "listrules-c")
		live, _ := storeUserRule(t, d, c, "rule:user")
		gone, _ := storeUserRule(t, d, c, "rule:user")
		if _, err := d.archiveMemory(c.ctx, c.c, archiveArgs{IDs: []string{gone}}); err != nil {
			t.Fatalf("archiveMemory: %v", err)
		}
		ms, _, err := d.listRuleRecords(c.ctx, c.c, listRulesArgs{Scopes: []string{"rule:user"}})
		if err != nil {
			t.Fatalf("listRuleRecords: %v", err)
		}
		if len(ms) != 1 || ms[0].ID != live {
			t.Fatalf("got %d rules, want only the live rule %s", len(ms), live)
		}
	})
}
