// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"pgregory.net/rapid"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
)

// replaceCategoryText is the text of errReplaceCategory (design D2 of
// replace-by-id-category).
const replaceCategoryText = "a replace by id never changes the category of a record; omit id to store a new one"

// hookEmbedder runs hook during each document embed. A store verb embeds
// between its first check of an id and its write, so hook places a
// competing write in that window.
type hookEmbedder struct {
	fakeEmbedder
	hook func()
}

func (e hookEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	e.hook()
	return e.fakeEmbedder.Embed(ctx, text)
}

// hookStore runs hook after each owner check of an id that passed, before the
// verb reads the record.
type hookStore struct {
	memStore
	hook func()
}

func (s hookStore) OwnedOrAbsent(ctx context.Context, id string, subj store.Subject) error {
	if err := s.memStore.OwnedOrAbsent(ctx, id, subj); err != nil {
		return err
	}
	s.hook()
	return nil
}

// replaceVerb is one verb that replaces a record by id, on each server lane.
type replaceVerb struct {
	core    func(d *deps, c caller, id string) (string, string, error)
	tool    string
	args    func(id string) map[string]any
	connect func(api *engramAPI, ctx context.Context, id string) error
}

// newReplaceVerbs returns store_rule and store_discovery, each writing to its
// own fresh scope.
func newReplaceVerbs() (rule, discovery replaceVerb) {
	run := uuid.NewString()
	ruleArgs := storeRuleArgs{Content: "MUST replace", Scope: "rule:repo:replace-" + run, Summary: "MUST replace"}
	rule = replaceVerb{
		core: func(d *deps, c caller, id string) (string, string, error) {
			a := ruleArgs
			a.ID = id
			return d.storeRule(context.Background(), c, a)
		},
		tool: "store_rule",
		args: func(id string) map[string]any {
			return map[string]any{"id": id, "content": ruleArgs.Content, "scope": ruleArgs.Scope, "summary": ruleArgs.Summary}
		},
		connect: func(api *engramAPI, ctx context.Context, id string) error {
			_, err := api.StoreRule(ctx, connect.NewRequest(&engramv1.StoreRuleRequest{
				Id: id, Content: ruleArgs.Content, Scope: ruleArgs.Scope, Summary: ruleArgs.Summary,
			}))
			return err
		},
	}
	discArgs := storeDiscoveryArgs{
		Content: "a replacing map", Kind: "map", Scope: "discovery:repo:replace-" + run, Citations: []citationArg{originFileCite},
	}
	discovery = replaceVerb{
		core: func(d *deps, c caller, id string) (string, string, error) {
			a := discArgs
			a.ID = id
			return d.storeDiscovery(context.Background(), c, a)
		},
		tool: "store_discovery",
		args: func(id string) map[string]any {
			return map[string]any{
				"id": id, "content": discArgs.Content, "kind": discArgs.Kind, "scope": discArgs.Scope,
				"citations": []any{map[string]any{"kind": originFileCite.Kind, "ref": originFileCite.Ref}},
			}
		},
		connect: func(api *engramAPI, ctx context.Context, id string) error {
			_, err := api.StoreDiscovery(ctx, connect.NewRequest(&engramv1.StoreDiscoveryRequest{
				Id: id, Content: discArgs.Content, Kind: discArgs.Kind, Scope: discArgs.Scope,
				Citations: []*engramv1.Citation{{Kind: originFileCite.Kind, Ref: originFileCite.Ref}},
			}))
			return err
		},
	}
	return rule, discovery
}

// viaMCP calls the verb as an MCP tool and returns the text of an error
// result as an error.
func (v replaceVerb) viaMCP(t *testing.T, d *deps, o originOwner, id string) error {
	t.Helper()
	ctx, cs := newMCPSession(t, d, o.name)
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: v.tool, Arguments: v.args(id)})
	if err != nil {
		t.Fatalf("CallTool %s: %v", v.tool, err)
	}
	if !res.IsError {
		return nil
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("CallTool %s: error content is %T, want text", v.tool, res.Content[0])
	}
	return errors.New(text.Text)
}

// seedReplaceTarget writes a record of owner in category straight to the store, with
// edit applied, and returns it as the store reads it back.
func seedReplaceTarget(t testing.TB, d *deps, owner, category string, edit func(*store.Memory)) store.Memory {
	t.Helper()
	ctx := context.Background()
	sid, err := d.st.MintShortID(ctx, nil)
	if err != nil {
		t.Fatalf("MintShortID: %v", err)
	}
	m := store.Memory{
		ID: uuid.NewString(), ShortID: sid, Content: "the seeded " + category, Source: "user-said",
		Category: category, Actor: owner, Owner: owner, CreatedAt: d.clock(),
	}
	run := uuid.NewString()
	switch category {
	case "rule":
		m.Scope, m.Summary, m.Visibility = "rule:repo:seed-"+run, "the seeded rule", "shared"
	case "discovery":
		m.Scope, m.Kind = "discovery:repo:seed-"+run, "map"
		m.Citations = []store.Citation{{Kind: originFileCite.Kind, Ref: originFileCite.Ref}}
	default:
		m.Scope = "repo:seed-" + run
	}
	if edit != nil {
		edit(&m)
	}
	if err := d.st.Upsert(ctx, m, []float32{0.1, 0.2, 0.3}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	return mustGetRecord(t, d, m.ID)
}

// mustGetRecord reads the whole record from the store, past the recall gate
// and with no access count.
func mustGetRecord(t fataler, d *deps, id string) store.Memory {
	t.Helper()
	m, err := d.st.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get %s: %v", id, err)
	}
	return m
}

// wantUnchanged asserts that the store still holds every field of before.
func wantUnchanged(t fataler, d *deps, before store.Memory) {
	t.Helper()
	if after := mustGetRecord(t, d, before.ID); !reflect.DeepEqual(after, before) {
		t.Fatalf("record changed:\nbefore %+v\nafter  %+v", before, after)
	}
}

func wantErrText(t fataler, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Fatalf("err = %v, want %q", err, text)
	}
}

// asSource makes a seeded discovery a source note, which has external origin.
func asSource(m *store.Memory) {
	m.Kind, m.Origin = "source", store.OriginExternal
	m.Citations = []store.Citation{{Kind: originURLCite.Kind, Ref: originURLCite.Ref}}
}

func asShared(m *store.Memory) { m.Visibility = "shared" }

// hiddenStates are the four states that recall hides.
func hiddenStates(now time.Time) map[string]func(*store.Memory) {
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	return map[string]func(*store.Memory){
		"archived":   func(m *store.Memory) { m.ArchivedAt = &past },
		"superseded": func(m *store.Memory) { m.SupersededBy = new(uuid.NewString()) },
		"expired":    func(m *store.Memory) { m.NotAfter = &past },
		"scheduled":  func(m *store.Memory) { m.NotBefore = &future },
	}
}

// wantRejected calls the verb on each server lane with id naming before. Each
// call must fail with text, make no embed call and leave the record as it was.
func (v replaceVerb) wantRejected(t *testing.T, d *deps, o originOwner, before store.Memory, text string) {
	t.Helper()
	em := &countingEmbedder{}
	cd := &deps{st: d.st, em: em, now: d.now}
	for _, id := range []string{before.ID, before.ShortID} {
		wantErrText(t, v.viaMCP(t, cd, o, id), text)
		err := v.connect(&engramAPI{d: cd}, o.conn, id)
		wantErrText(t, err, text)
		if code := connect.CodeOf(err); code != connect.CodeFailedPrecondition {
			t.Fatalf("Connect code = %v, want failed_precondition", code)
		}
	}
	if em.calls != 0 {
		t.Errorf("embed calls = %d, want 0", em.calls)
	}
	wantUnchanged(t, d, before)
}

// wantNotFound calls the verb on each server lane with the short_id of a
// record of another owner, and compares each error with the error for a
// short_id that names no record.
func (v replaceVerb) wantNotFound(t *testing.T, d *deps, o originOwner, before store.Memory) {
	t.Helper()
	const absent = "0000000000"
	api := &engramAPI{d: d}
	for lane, call := range map[string]func(id string) error{
		"MCP":     func(id string) error { return v.viaMCP(t, d, o, id) },
		"Connect": func(id string) error { return v.connect(api, o.conn, id) },
	} {
		got, want := call(before.ShortID), call(absent)
		if got == nil || want == nil {
			t.Fatalf("%s: err = %v, absent err = %v, want both", lane, got, want)
		}
		if g, w := strings.ReplaceAll(got.Error(), before.ShortID, absent), want.Error(); g != w {
			t.Errorf("%s: err = %q, want the form of an absent id %q", lane, g, w)
		}
		if strings.Contains(got.Error(), before.ID) {
			t.Errorf("%s: err = %q echoes the UUID", lane, got)
		}
	}
	wantUnchanged(t, d, before)
}

// wantReplaced calls the verb on each lane with the short_id of a record of
// its own, seeded in category with edit applied, and passes the new state to
// check. The record keeps both of its ids.
func (v replaceVerb) wantReplaced(t *testing.T, d *deps, o originOwner, category string, edit func(*store.Memory), check func(t *testing.T, got store.Memory)) {
	t.Helper()
	for lane, call := range map[string]func(id string) error{
		"MCP":     func(id string) error { return v.viaMCP(t, d, o, id) },
		"Connect": func(id string) error { return v.connect(&engramAPI{d: d}, o.conn, id) },
	} {
		before := seedReplaceTarget(t, d, o.name, category, edit)
		if err := call(before.ShortID); err != nil {
			t.Fatalf("%s replace: %v", lane, err)
		}
		got := mustGetRecord(t, d, before.ID)
		if got.ShortID != before.ShortID || got.Category != before.Category || got.Content == before.Content {
			t.Fatalf("%s replace gave %s %s %q, want short_id %s, category %s and new content",
				lane, got.ShortID, got.Category, got.Content, before.ShortID, before.Category)
		}
		if check != nil {
			check(t, got)
		}
	}
}

// wantCreated calls the verb with a UUID that names no record.
func (v replaceVerb) wantCreated(t *testing.T, d *deps, o originOwner, category string) {
	t.Helper()
	for lane, call := range map[string]func(id string) error{
		"MCP":     func(id string) error { return v.viaMCP(t, d, o, id) },
		"Connect": func(id string) error { return v.connect(&engramAPI{d: d}, o.conn, id) },
	} {
		id := uuid.NewString()
		if err := call(id); err != nil {
			t.Fatalf("%s: %v", lane, err)
		}
		if got := mustGetRecord(t, d, id); got.Category != category {
			t.Errorf("%s: category = %s, want %s", lane, got.Category, category)
		}
	}
}

// TestStoreRuleReplacesOnlyRule covers the requirement "store_rule replaces
// only a rule".
func TestStoreRuleReplacesOnlyRule(t *testing.T) {
	d, _ := newOriginDeps(t)
	verb, _ := newReplaceVerbs()
	o, other := newOriginOwner("replace-rule"), newOriginOwner("replace-rule-other")

	t.Run("store_rule cannot replace a memory", func(t *testing.T) {
		verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "decision", nil), replaceCategoryText)
	})
	t.Run("store_rule cannot replace a discovery", func(t *testing.T) {
		verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "discovery", nil), replaceCategoryText)
	})
	t.Run("StoreRule cannot replace a memory", func(t *testing.T) {
		before := seedReplaceTarget(t, d, o.name, "decision", nil)
		err := verb.connect(&engramAPI{d: d}, o.conn, before.ID)
		if connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Fatalf("err = %v, want failed_precondition", err)
		}
		wantErrText(t, err, replaceCategoryText)
		wantUnchanged(t, d, before)
	})
	t.Run("A hidden memory is protected from store_rule", func(t *testing.T) {
		for state, edit := range hiddenStates(d.clock()) {
			t.Run(state, func(t *testing.T) {
				verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "decision", edit), replaceCategoryText)
			})
		}
	})
	t.Run("A memory of another owner reads as not found to store_rule", func(t *testing.T) {
		verb.wantNotFound(t, d, o, seedReplaceTarget(t, d, other.name, "decision", asShared))
	})
	t.Run("A target with external origin keeps its own error", func(t *testing.T) {
		verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "discovery", asSource), externalRuleText)
	})
	t.Run("A rule is still replaced by id", func(t *testing.T) {
		verb.wantReplaced(t, d, o, "rule", nil, nil)
	})
	t.Run("store_rule still creates a rule at a new id", func(t *testing.T) {
		verb.wantCreated(t, d, o, "rule")
	})
}

// TestStoreDiscoveryReplacesOnlyDiscovery covers the requirement
// "store_discovery replaces only a discovery".
func TestStoreDiscoveryReplacesOnlyDiscovery(t *testing.T) {
	d, _ := newOriginDeps(t)
	_, verb := newReplaceVerbs()
	o, other := newOriginOwner("replace-disc"), newOriginOwner("replace-disc-other")

	t.Run("store_discovery cannot replace a memory", func(t *testing.T) {
		verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "decision", nil), replaceCategoryText)
	})
	t.Run("store_discovery cannot replace a rule", func(t *testing.T) {
		verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "rule", nil), replaceCategoryText)
	})
	t.Run("StoreDiscovery cannot replace a rule", func(t *testing.T) {
		before := seedReplaceTarget(t, d, o.name, "rule", nil)
		err := verb.connect(&engramAPI{d: d}, o.conn, before.ID)
		if connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Fatalf("err = %v, want failed_precondition", err)
		}
		wantErrText(t, err, replaceCategoryText)
		wantUnchanged(t, d, before)
	})
	t.Run("A hidden memory is protected from store_discovery", func(t *testing.T) {
		for state, edit := range hiddenStates(d.clock()) {
			t.Run(state, func(t *testing.T) {
				verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "decision", edit), replaceCategoryText)
			})
		}
	})
	t.Run("A rule of another owner reads as not found to store_discovery", func(t *testing.T) {
		verb.wantNotFound(t, d, o, seedReplaceTarget(t, d, other.name, "rule", nil))
	})
	t.Run("A discovery is still replaced by id", func(t *testing.T) {
		verb.wantReplaced(t, d, o, "discovery", func(m *store.Memory) { m.Kind = "fact" }, func(t *testing.T, got store.Memory) {
			if got.Kind != "map" {
				t.Errorf("kind = %s, want map", got.Kind)
			}
		})
	})
	t.Run("store_discovery still creates a discovery at a new id", func(t *testing.T) {
		verb.wantCreated(t, d, o, "discovery")
	})
}

// TestReplaceCategoryRace covers the two requirements on a concurrent write.
// The competing record lands in one of two windows: after the owner check
// found no record, before the verb reads it, or during the embed call, before
// the write.
func TestReplaceCategoryRace(t *testing.T) {
	d, _ := newOriginDeps(t)
	rule, discovery := newReplaceVerbs()
	o, other := newOriginOwner("replace-race"), newOriginOwner("replace-race-other")

	for _, tc := range []struct {
		name     string
		verb     replaceVerb
		owner    string
		category string
		edit     func(*store.Memory)
		text     string // the error text of the owner; empty when the call reads not found
	}{
		{"A memory appears under the id of a store_rule call", rule, o.name, "decision", nil, replaceCategoryText},
		{"A rule of another owner appears under the id of a store_rule call", rule, other.name, "rule", nil, ""},
		{"A source appears under the id of a store_rule call", rule, o.name, "discovery", asSource, externalRuleText},
		{"A memory of another owner appears under the id of a store_rule call", rule, other.name, "decision", nil, ""},
		{"A source of another owner appears under the id of a store_rule call", rule, other.name, "discovery", asSource, ""},
		{"A memory appears under the id of a store_discovery call", discovery, o.name, "decision", nil, replaceCategoryText},
		{"A discovery of another owner appears under the id of a store_discovery call", discovery, other.name, "discovery", nil, ""},
		{"A memory of another owner appears under the id of a store_discovery call", discovery, other.name, "decision", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for window, race := range map[string]func(hook func()) *deps{
				"before the read": func(hook func()) *deps {
					return &deps{st: hookStore{d.st, hook}, now: d.now, em: fakeEmbedder{}}
				},
				"during the embed": func(hook func()) *deps {
					return &deps{st: d.st, now: d.now, em: hookEmbedder{hook: hook}}
				},
			} {
				t.Run(window, func(t *testing.T) {
					id := uuid.NewString()
					// The caller sends the id without hyphens. An error that names
					// the resolved UUID then differs from the caller's own input.
					input := strings.ReplaceAll(id, "-", "")
					var landed store.Memory
					_, _, err := tc.verb.core(race(func() {
						landed = seedReplaceTarget(t, d, tc.owner, tc.category, func(m *store.Memory) {
							m.ID = id
							if tc.edit != nil {
								tc.edit(m)
							}
						})
					}), o.c, input)
					if landed.ID != id {
						t.Fatal("the competing record did not land before the write")
					}
					wantUnchanged(t, d, landed)
					if tc.text != "" {
						wantErrText(t, err, tc.text)
						return
					}
					if want := fmt.Sprintf("%v: %s", store.ErrNotFound, input); !errors.Is(err, store.ErrNotFound) || err.Error() != want {
						t.Fatalf("err = %v, want %q", err, want)
					}
				})
			}
		})
	}
}

// replaceModelRecord is what TestModelReplaceCategory knows of one record.
type replaceModelRecord struct {
	category   string
	content    string
	archived   bool
	superseded bool
}

// TestModelReplaceCategory covers the requirement "No operation changes the
// category of a record": its scenario, then a state machine over every
// operation that the requirement names.
func TestModelReplaceCategory(t *testing.T) {
	d, _ := newOriginDeps(t)
	ctx := context.Background()

	t.Run("A rejected replace between other operations", func(t *testing.T) {
		o := newOriginOwner("replace-model")
		rule, discovery := newReplaceVerbs()
		id, _ := mustStoreDecision(t, d, o.c, "repo:replace-"+uuid.NewString())
		if _, err := d.updateMemory(ctx, o.c, updateArgs{ID: id, Content: new("a decision, updated")}); err != nil {
			t.Fatalf("updateMemory: %v", err)
		}
		if _, err := d.archiveMemory(ctx, o.c, archiveArgs{IDs: []string{id}}); err != nil {
			t.Fatalf("archiveMemory: %v", err)
		}
		before := mustGetRecord(t, d, id)
		if before.ArchivedAt == nil || before.Content != "a decision, updated" {
			t.Fatalf("record before the replace = %+v, want it updated and archived", before)
		}
		for _, v := range []replaceVerb{rule, discovery} {
			_, _, err := v.core(d, o.c, id)
			wantErrText(t, err, replaceCategoryText)
			wantUnchanged(t, d, before)
		}
	})

	t.Run("state machine", func(t *testing.T) {
		run := uuid.NewString()
		var checks atomic.Uint32
		rapid.Check(t, func(t *rapid.T) {
			tail := fmt.Sprintf("replace-model-%s-%d", run, checks.Add(1))
			c := callerForOwner(tail)
			repo, ruleScope, disc := "repo:"+tail, "rule:repo:"+tail, "discovery:repo:"+tail
			defer func() {
				for _, sc := range []string{repo, ruleScope, disc} {
					_ = d.st.DeleteAll(ctx, sc, store.Authenticated(tail))
				}
			}()

			recs := map[string]*replaceModelRecord{}
			pick := func(t *rapid.T) string {
				if len(recs) == 0 {
					t.Skip("no record yet")
				}
				return rapid.SampledFrom(slices.Sorted(maps.Keys(recs))).Draw(t, "id")
			}
			step := 0
			content := func(verb string) string {
				step++
				return fmt.Sprintf("%s %d", verb, step)
			}
			storeRule := func(id, text string) (string, error) {
				got, _, err := d.storeRule(ctx, c, storeRuleArgs{ID: id, Content: text, Scope: ruleScope, Summary: "MUST " + text})
				return got, err
			}
			storeDiscovery := func(id, text string) (string, error) {
				got, _, err := d.storeDiscovery(ctx, c, storeDiscoveryArgs{
					ID: id, Content: text, Kind: "map", Scope: disc, Citations: []citationArg{originFileCite},
				})
				return got, err
			}
			create := func(category string, store func(id, text string) (string, error)) func(*rapid.T) {
				return func(t *rapid.T) {
					text := content("create " + category)
					id, err := store("", text)
					if err != nil {
						t.Fatalf("create %s: %v", category, err)
					}
					recs[id] = &replaceModelRecord{category: category, content: text}
				}
			}
			replace := func(category string, store func(id, text string) (string, error)) func(*rapid.T) {
				return func(t *rapid.T) {
					id, text := pick(t), content("replace by "+category)
					before := mustGetRecord(t, d, id)
					_, err := store(id, text)
					if recs[id].category != category {
						wantErrText(t, err, replaceCategoryText)
						wantUnchanged(t, d, before)
						return
					}
					if err != nil {
						t.Fatalf("replace %s: %v", id, err)
					}
					recs[id].content = text
					// The requirement says nothing about the archived state
					// after a replace in the same category, so the model
					// takes the state that the store holds.
					recs[id].archived = mustGetRecord(t, d, id).ArchivedAt != nil
				}
			}

			t.Repeat(map[string]func(*rapid.T){
				"store_memory": create("decision", func(_, text string) (string, error) {
					id, _, err := d.storeMemory(ctx, c, storeArgs{Content: text, Scope: repo, Source: "user-said", Category: "decision"})
					return id, err
				}),
				"store_rule":            create("rule", storeRule),
				"store_discovery":       create("discovery", storeDiscovery),
				"store_rule by id":      replace("rule", storeRule),
				"store_discovery by id": replace("discovery", storeDiscovery),
				"update_memory": func(t *rapid.T) {
					id, text := pick(t), content("update")
					if _, err := d.updateMemory(ctx, c, updateArgs{ID: id, Content: &text, Summary: &text}); err != nil {
						t.Fatalf("updateMemory %s: %v", id, err)
					}
					recs[id].content = text
				},
				"supersede_memory": func(t *rapid.T) {
					target, text := pick(t), content("supersede")
					id, _, err := d.supersedeMemory(ctx, c, supersedeArgs{
						storeArgs:  storeArgs{Content: text, Scope: repo, Source: "user-said", Category: "decision"},
						Supersedes: []string{target},
					})
					if want := recs[target].category == "decision" && !recs[target].superseded; (err == nil) != want {
						t.Fatalf("supersedeMemory %s (%+v) err = %v, want success %v", target, *recs[target], err, want)
					}
					if err != nil {
						return
					}
					recs[target].superseded = true
					recs[id] = &replaceModelRecord{category: "decision", content: text}
				},
				"archive_memory": func(t *rapid.T) {
					id := pick(t)
					if _, err := d.archiveMemory(ctx, c, archiveArgs{IDs: []string{id}}); err != nil {
						t.Fatalf("archiveMemory %s: %v", id, err)
					}
					recs[id].archived = true
				},
				"restore_memory": func(t *rapid.T) {
					id := pick(t)
					if _, err := d.restoreMemory(ctx, c, archiveArgs{IDs: []string{id}}); err != nil {
						t.Fatalf("restoreMemory %s: %v", id, err)
					}
					recs[id].archived = false
				},
				"": func(t *rapid.T) {
					for id, want := range recs {
						got := mustGetRecord(t, d, id)
						if got.Category != want.category || got.Content != want.content || (got.ArchivedAt != nil) != want.archived {
							t.Fatalf("record %s = %s %q archived=%v, want %+v", id, got.Category, got.Content, got.ArchivedAt != nil, *want)
						}
					}
				},
			})
		})
	})
}
