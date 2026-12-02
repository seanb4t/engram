// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"pgregory.net/rapid"

	"github.com/seanb4t/engram/internal/scope"
	"github.com/seanb4t/engram/internal/store"
)

// userTierModelRecord is what the model knows of one record.
type userTierModelRecord struct {
	owner, scope string
	seeded       bool // stored shared with a direct upsert before the run
	deleted      bool
}

// userTierModel runs two owners' operations against the real store and
// checks after each step that no read crosses the user tier.
type userTierModel struct {
	d       *deps
	owners  [2]string
	callers [2]caller
	repo    string
	rule    string
	recs    map[string]*userTierModelRecord
}

func (m *userTierModel) ids() []string {
	ids := make([]string, 0, len(m.recs))
	for id := range m.recs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// readable is the authz contract a read must honour.
func readable(r store.Memory, owner string) bool {
	return r.Owner == owner || (r.Visibility == "shared" && !scope.IsUserTier(r.Scope))
}

// seedTag is the tag on the seeded user-tier records of owner i.
func seedTag(i int) string { return "user-tier-seed-" + strconv.Itoa(i) }

func (m *userTierModel) add(who int, id, sc string, err error) {
	if err == nil {
		m.recs[id] = &userTierModelRecord{owner: m.owners[who], scope: sc}
	}
}

func (m *userTierModel) check(t *rapid.T) {
	ctx := context.Background()
	for who, c := range m.callers {
		owner := m.owners[who]
		// Fetch by id is not gated: it shows every derived state.
		for _, id := range m.ids() {
			rec := m.recs[id]
			got, err := m.d.getMemory(ctx, c, idArgs{ID: id})
			switch {
			case rec.deleted:
				if !errors.Is(err, store.ErrNotFound) {
					t.Fatalf("%s get deleted %s: err = %v, want not found", owner, id, err)
				}
			case rec.owner == owner:
				if err != nil {
					t.Fatalf("%s get own %s: %v", owner, id, err)
				}
				if scope.IsUserTier(got.Scope) && !rec.seeded && got.Visibility != "" {
					t.Fatalf("user-tier record %s in %s is %q, want private", id, got.Scope, got.Visibility)
				}
			default:
				if err == nil && !readable(got, owner) {
					t.Fatalf("%s read %s of the other owner in %s (%q)", owner, id, got.Scope, got.Visibility)
				}
				if scope.IsUserTier(rec.scope) && !errors.Is(err, store.ErrNotFound) {
					t.Fatalf("%s get other's user-tier %s: err = %v, want not found", owner, id, err)
				}
			}
		}
		// Every recall surface, with every derived state included.
		var got []store.Memory
		list, err := m.d.listMemory(ctx, c, coreListRequest{CrossSpine: true, Limit: 1000, IncludeArchived: true, IncludeSuperseded: true, IncludeScheduled: true})
		if err != nil {
			t.Fatalf("listMemory: %v", err)
		}
		got = append(got, list.Memories...)
		search, err := m.d.searchMemory(ctx, c, coreSearchRequest{CrossSpine: true, Query: "model", K: 100, IncludeArchived: true, IncludeSuperseded: true, IncludeScheduled: true})
		if err != nil {
			t.Fatalf("searchMemory: %v", err)
		}
		got = append(got, search.Memories...)
		rules, _, err := m.d.listRuleRecords(ctx, c, listRulesArgs{})
		if err != nil {
			t.Fatalf("listRuleRecords: %v", err)
		}
		got = append(got, rules...)
		disc, err := m.d.searchDiscovery(ctx, c, searchDiscoveryArgs{CrossSpine: true, Query: "model", K: 100})
		if err != nil {
			t.Fatalf("searchDiscovery: %v", err)
		}
		got = append(got, disc...)
		for _, id := range m.ids() {
			if rec := m.recs[id]; rec.owner == owner && !rec.deleted {
				rel, err := m.d.relatedMemories(ctx, c, relatedArgs{ID: id, K: 100})
				if err != nil {
					t.Fatalf("relatedMemories %s: %v", id, err)
				}
				for _, r := range rel.Related {
					got = append(got, r.Memory)
				}
				break
			}
		}
		for _, r := range got {
			if !readable(r, owner) {
				t.Fatalf("%s recalled %s of %s in %s (%q)", owner, r.ID, r.Owner, r.Scope, r.Visibility)
			}
		}
		tags, _, err := m.d.listTags(ctx, c, listTagsArgs{Limit: 1000})
		if err != nil {
			t.Fatalf("listTags: %v", err)
		}
		for _, tc := range tags {
			if tc.Tag == seedTag(1-who) {
				t.Fatalf("%s list_tags shows %s, a tag only the other owner's user tier holds", owner, tc.Tag)
			}
		}
		if cov := m.d.searchedScopes(ctx, c, true); !cov.Unknown {
			for _, sc := range cov.Scopes {
				if scope.IsUserTier(sc) && !m.ownsIn(owner, sc) {
					t.Fatalf("%s searched_scopes names %s with no record of its own there", owner, sc)
				}
			}
		}
	}
}

func (m *userTierModel) ownsIn(owner, sc string) bool {
	for _, r := range m.recs {
		if r.owner == owner && r.scope == sc && !r.deleted {
			return true
		}
	}
	return false
}

// wantRejected asserts that an owner's mutation of the other owner's record
// failed and changed nothing.
func (m *userTierModel) wantRejected(t *rapid.T, who int, id string, err error) {
	if m.recs[id].owner != m.owners[who] && err == nil {
		t.Fatalf("%s mutated %s of the other owner", m.owners[who], id)
	}
}

func TestModelUserTier(t *testing.T) {
	d := newUserTierDeps(t)
	run := uuid.NewString()
	var checks atomic.Uint32
	ctx := context.Background()

	rapid.Check(t, func(t *rapid.T) {
		n := checks.Add(1)
		m := &userTierModel{
			d:    d,
			repo: fmt.Sprintf("repo:model-usertier:%s:%d", run, n),
			rule: fmt.Sprintf("rule:repo:model-usertier:%s:%d", run, n),
			recs: map[string]*userTierModelRecord{},
		}
		for i := range m.owners {
			m.owners[i] = fmt.Sprintf("model-usertier-%d-%s-%d", i, run, n)
			m.callers[i] = callerForOwner(m.owners[i])
		}
		defer func() {
			for _, o := range m.owners {
				for _, sc := range []string{scope.User, scope.RuleUser, scope.DiscoveryUser, m.repo, m.rule} {
					_ = d.st.DeleteAll(ctx, sc, store.Authenticated(o))
				}
			}
		}()
		for i, o := range m.owners {
			for _, s := range []struct{ sc, cat string }{{scope.User, "preference"}, {scope.RuleUser, "rule"}, {scope.DiscoveryUser, "discovery"}} {
				sid, err := d.st.MintShortID(ctx, nil)
				if err != nil {
					t.Fatalf("MintShortID: %v", err)
				}
				rec := store.Memory{
					ID: uuid.NewString(), ShortID: sid, Content: "model seeded", Scope: s.sc, Source: "user-said",
					Category: s.cat, Visibility: "shared", Summary: "model seeded", Actor: o, Owner: o, CreatedAt: time.Now().UTC(),
					Tags: []string{seedTag(i)},
				}
				if err := d.st.Upsert(ctx, rec, []float32{0.1, 0.2, 0.3}); err != nil {
					t.Fatalf("Upsert seed: %v", err)
				}
				m.recs[rec.ID] = &userTierModelRecord{owner: o, scope: s.sc, seeded: true}
			}
		}
		m.check(t)

		owner := func(t *rapid.T) int { return rapid.IntRange(0, 1).Draw(t, "owner") }
		anyID := func(t *rapid.T) string { return rapid.SampledFrom(m.ids()).Draw(t, "id") }
		memScope := func(t *rapid.T) string { return rapid.SampledFrom([]string{scope.User, m.repo}).Draw(t, "scope") }

		t.Repeat(map[string]func(*rapid.T){
			"store": func(t *rapid.T) {
				who, sc := owner(t), memScope(t)
				id, _, err := d.storeMemory(ctx, m.callers[who], storeArgs{Content: "model memory", Scope: sc, Source: "user-said", Category: "preference"})
				m.add(who, id, sc, err)
			},
			"store_discovery": func(t *rapid.T) {
				who := owner(t)
				id, _, err := d.storeDiscovery(ctx, m.callers[who], storeDiscoveryArgs{
					Content: "model fact", Kind: "fact", Scope: scope.DiscoveryUser,
					Citations: []citationArg{{Kind: "url", Ref: "https://example.com/model"}},
				})
				m.add(who, id, scope.DiscoveryUser, err)
			},
			"store_rule": func(t *rapid.T) {
				who, sc := owner(t), rapid.SampledFrom([]string{scope.RuleUser, m.rule}).Draw(t, "rule_scope")
				id, _, err := d.storeRule(ctx, m.callers[who], storeRuleArgs{Content: "MUST model", Scope: sc, Summary: "MUST model"})
				m.add(who, id, sc, err)
			},
			"schedule": func(t *rapid.T) {
				who, sc := owner(t), memScope(t)
				a := scheduleArgs{storeArgs: storeArgs{Content: "model scheduled", Scope: sc, Source: "user-said", Category: "preference"}}
				if rapid.Bool().Draw(t, "future") {
					a.NotBefore = time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
				} else {
					a.NotAfter = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
				}
				id, _, err := d.scheduleMemory(ctx, m.callers[who], a)
				m.add(who, id, sc, err)
			},
			"supersede": func(t *rapid.T) {
				who, target := owner(t), anyID(t)
				sc := m.recs[target].scope
				if sc != scope.User && sc != m.repo {
					t.Skip("supersede covers memory scopes")
				}
				id, _, err := d.supersedeMemory(ctx, m.callers[who], supersedeArgs{
					storeArgs:  storeArgs{Content: "model correction", Scope: sc, Source: "user-said", Category: "preference"},
					Supersedes: []string{target},
				})
				m.wantRejected(t, who, target, err)
				m.add(who, id, sc, err)
			},
			"update_shared": func(t *rapid.T) {
				who, id := owner(t), anyID(t)
				_, err := d.updateMemory(ctx, m.callers[who], updateArgs{ID: id, Shared: new(rapid.Bool().Draw(t, "shared"))})
				m.wantRejected(t, who, id, err)
			},
			"set_visibility": func(t *rapid.T) {
				who, id := owner(t), anyID(t)
				_, err := d.setVisibility(ctx, m.callers[who], setVisibilityArgs{ID: id, Shared: new(rapid.Bool().Draw(t, "shared"))})
				m.wantRejected(t, who, id, err)
			},
			"archive": func(t *rapid.T) {
				who, id := owner(t), anyID(t)
				res, err := d.archiveMemory(ctx, m.callers[who], archiveArgs{IDs: []string{id}})
				if err == nil && m.recs[id].owner != m.owners[who] && res[0].Outcome != outcomeNotFound {
					t.Fatalf("%s archived %s of the other owner: %s", m.owners[who], id, res[0].Outcome)
				}
			},
			"restore": func(t *rapid.T) {
				who, id := owner(t), anyID(t)
				res, err := d.restoreMemory(ctx, m.callers[who], archiveArgs{IDs: []string{id}})
				if err == nil && m.recs[id].owner != m.owners[who] && res[0].Outcome != outcomeNotFound {
					t.Fatalf("%s restored %s of the other owner: %s", m.owners[who], id, res[0].Outcome)
				}
			},
			"delete": func(t *rapid.T) {
				who, id := owner(t), anyID(t)
				err := d.deleteMemory(ctx, m.callers[who], idArgs{ID: id})
				m.wantRejected(t, who, id, err)
				if err == nil {
					m.recs[id].deleted = true
				}
			},
			"": m.check,
		})
	})
}
