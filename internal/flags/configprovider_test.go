// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"fmt"
	"testing"
)

// TestConfigRules covers "A configuration rule targets owner, client and
// scope", one subtest per scenario, through a real client.
func TestConfigRules(t *testing.T) {
	type probe struct {
		ec   Context
		want string
	}
	cases := []struct {
		name   string
		rules  string
		probes []probe
	}{
		{
			"An owner rule",
			`{"example.behavior":{"default":"off","rules":[{"owners":["a@example.com"],"variant":"on"}]}}`,
			[]probe{
				{Context{Owner: "a@example.com", Client: "codex"}, "on"},
				{Context{Owner: "b@example.com", Client: "codex"}, "off"},
			},
		},
		{
			"Two lists in one rule",
			`{"example.behavior":{"default":"off","rules":[{"clients":["codex"],"scopes":["repo:github.com/x/y"],"variant":"on"}]}}`,
			[]probe{
				{Context{Owner: "a@example.com", Client: "codex", Scope: "repo:github.com/x/y"}, "on"},
				{Context{Owner: "a@example.com", Client: "codex", Scope: "repo:github.com/x/z"}, "off"},
			},
		},
		{
			// The declared default of example.behavior is on. The configured
			// default off must win when no rule matches.
			"No rule matches",
			`{"example.behavior":{"default":"off","rules":[{"owners":["a@example.com"],"variant":"on"}]}}`,
			[]probe{{Context{Owner: "b@example.com", Client: "codex"}, "off"}},
		},
		{
			"The first matching rule wins",
			`{"example.behavior":{"default":"on","rules":[{"clients":["codex"],"variant":"off"},{"owners":["a@example.com"],"variant":"on"}]}}`,
			[]probe{
				{Context{Owner: "a@example.com", Client: "codex"}, "off"},
				{Context{Owner: "a@example.com", Client: "console"}, "on"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newConfigClient(t, tc.rules)
			for _, p := range tc.probes {
				if got := variantOf(c.Bool(t.Context(), exampleBehavior, p.ec)); got != p.want {
					t.Errorf("%+v: got %s, want %s", p.ec, got, p.want)
				}
			}
		})
	}
	t.Run("a string flag rule", func(t *testing.T) {
		c := newConfigClient(t, `{"example.mode":{"rules":[{"clients":["cli"],"variant":"b"}]}}`)
		if got := c.String(t.Context(), exampleMode, Context{Client: "cli"}); got != "b" {
			t.Errorf("cli: got %q, want b", got)
		}
		if got := c.String(t.Context(), exampleMode, Context{Client: "console"}); got != "a" {
			t.Errorf("console: got %q, want the declared default a", got)
		}
	})
}

// TestSplitWeights covers "A percentage split is stable per owner", one
// subtest per scenario.
func TestSplitWeights(t *testing.T) {
	t.Run("the bucket of an owner is fixed across releases", func(t *testing.T) {
		// A change of these values moves owners to other variants after an
		// upgrade, so a rollout of 10% reaches another 10% of owners.
		for _, tc := range []struct {
			key, owner string
			want       uint64
		}{
			{"example.behavior", "a@example.com", 29},
			{"example.behavior", "b@example.com", 44},
			{"example.behavior", "", 85},
			{"example.mode", "a@example.com", 0},
		} {
			if got := bucket(tc.key, tc.owner); got != tc.want {
				t.Errorf("bucket(%q, %q) = %d, want %d", tc.key, tc.owner, got, tc.want)
			}
		}
	})
	t.Run("Same owner, same variant", func(t *testing.T) {
		rules := `{"example.behavior":{"rules":[{"clients":["claude-code"],"split":{"on":50,"off":50}}]}}`
		ec := Context{Owner: "a@example.com", Client: "claude-code"}
		first := newConfigClient(t, rules).Bool(t.Context(), exampleBehavior, ec)
		for start := range 2 { // two clients stand for two server starts
			c := newConfigClient(t, rules)
			for i := range 50 {
				if got := c.Bool(t.Context(), exampleBehavior, ec); got != first {
					t.Fatalf("start %d run %d: got %s, want %s", start, i, variantOf(got), variantOf(first))
				}
			}
		}
	})
	t.Run("The split follows the weights", func(t *testing.T) {
		c := newConfigClient(t, `{"example.behavior":{"rules":[{"clients":["cli"],"split":{"on":10,"off":90}}]}}`)
		on := 0
		const owners = 10000
		for i := range owners {
			if c.Bool(t.Context(), exampleBehavior, Context{Owner: fmt.Sprintf("owner-%d@example.com", i), Client: "cli"}) {
				on++
			}
		}
		if on < owners*8/100 || on > owners*12/100 {
			t.Fatalf("%d of %d owners got on, want 8 to 12 percent", on, owners)
		}
	})
}
