// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"encoding/json"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// Small alphabets make matches likely.
var (
	propOwners  = []string{"", "a@example.com", "b@example.com", "c@example.com"}
	propClients = []string{"", "cli", "console", "codex"}
	propScopes  = []string{"", "repo:x", "repo:y"}
)

// drawList draws an absent list (nil) or a non-empty list of non-empty values.
func drawList(t *rapid.T, label string, values []string) []string {
	if rapid.Bool().Draw(t, label+" present") {
		return rapid.SliceOfNDistinct(rapid.SampledFrom(values[1:]), 1, len(values)-1, rapid.ID[string]).Draw(t, label)
	}
	return nil
}

func drawRule(t *rapid.T) Rule {
	var r Rule
	for r.Owners == nil && r.Clients == nil && r.Scopes == nil {
		r = Rule{Owners: drawList(t, "owners", propOwners), Clients: drawList(t, "clients", propClients), Scopes: drawList(t, "scopes", propScopes)}
	}
	if rapid.Bool().Draw(t, "split") {
		on := rapid.IntRange(0, 100).Draw(t, "on weight")
		r.Split = map[string]int{"on": on, "off": 100 - on}
	} else {
		r.Variant = rapid.SampledFrom([]string{"on", "off"}).Draw(t, "variant")
	}
	return r
}

// refFirstMatch is the spec's reference: the index of the first rule whose
// every present list holds the caller's non-empty value, or -1.
func refFirstMatch(rules []Rule, c Context) int {
	holds := func(l []string, v string) bool { return l == nil || (v != "" && slices.Contains(l, v)) }
	for i, r := range rules {
		if holds(r.Owners, c.Owner) && holds(r.Clients, c.Client) && holds(r.Scopes, c.Scope) {
			return i
		}
	}
	return -1
}

func rulesJSON(t *rapid.T, key, def string, rules []Rule) string {
	raw, err := json.Marshal(map[string]FlagConfig{key: {Default: def, Rules: rules}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(raw)
}

// TestPropertyFirstMatch holds invariant I4: the first matching rule decides,
// else the configured default.
func TestPropertyFirstMatch(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		rules := rapid.SliceOfN(rapid.Custom(drawRule), 1, 5).Draw(rt, "rules")
		def := rapid.SampledFrom([]string{"on", "off"}).Draw(rt, "default")
		ec := Context{
			Owner:  rapid.SampledFrom(propOwners).Draw(rt, "owner"),
			Client: rapid.SampledFrom(propClients).Draw(rt, "client"),
			Scope:  rapid.SampledFrom(propScopes).Draw(rt, "scope"),
		}
		c := newConfigClient(t, rulesJSON(rt, exampleBehavior.Key, def, rules))
		want := def
		if i := refFirstMatch(rules, ec); i >= 0 {
			want = rules[i].Variant
			if rules[i].Split != nil {
				want = splitVariant(exampleBehavior.Key, ec.Owner, rules[i].Split)
			}
		}
		if got := variantOf(c.Bool(t.Context(), exampleBehavior, ec)); got != want {
			rt.Fatalf("got %s, want %s", got, want)
		}
	})
}

// TestPropertySplitStable holds invariant I3: two clients built from one
// configuration give an owner the same variant, and it has a positive weight.
func TestPropertySplitStable(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		owner := rapid.StringMatching(`[a-z0-9.@-]{0,24}`).Draw(rt, "owner")
		on := rapid.IntRange(0, 100).Draw(rt, "on weight")
		rules := []Rule{{Clients: []string{"cli"}, Split: map[string]int{"on": on, "off": 100 - on}}}
		raw := rulesJSON(rt, exampleBehavior.Key, "", rules)
		ec := Context{Owner: owner, Client: "cli"}
		a := newConfigClient(t, raw).Bool(t.Context(), exampleBehavior, ec)
		b := newConfigClient(t, raw).Bool(t.Context(), exampleBehavior, ec)
		if a != b {
			rt.Fatalf("two clients disagree: %s and %s", variantOf(a), variantOf(b))
		}
		if rules[0].Split[variantOf(a)] == 0 {
			rt.Fatalf("got %s, which has weight 0", variantOf(a))
		}
	})
}
