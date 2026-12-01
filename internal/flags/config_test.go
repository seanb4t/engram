// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"fmt"
	"testing"
)

// parseCase is one ENGRAM_FLAGS value and the substrings its error must hold.
type parseCase struct {
	name string
	raw  string
	want []string // empty: ParseRules must accept
}

// invalidRules are the invalid forms of "Invalid flag configuration stops
// the start", plus the invariant scenario. FuzzParseRules seeds from them.
var invalidRules = []parseCase{
	{"Not JSON", `on`, []string{"ENGRAM_FLAGS"}},
	{"Trailing data after the object", `{"example.behavior":{"default":"off"}} on`, []string{"ENGRAM_FLAGS"}},
	{"two objects", `{} {}`, []string{"ENGRAM_FLAGS"}},
	{"An unknown rule field", `{"example.behavior":{"rules":[{"owner":["a@example.com"],"variant":"on"}]}}`, []string{"ENGRAM_FLAGS", "example.behavior"}},
	{"An undeclared flag", `{"consent.skip":{"default":"on"}}`, []string{"ENGRAM_FLAGS", "consent.skip"}},
	{"An undeclared variant", `{"example.behavior":{"default":"maybe"}}`, []string{"example.behavior", "maybe"}},
	{"An undeclared variant in a rule", `{"example.behavior":{"rules":[{"owners":["a@example.com"],"variant":"maybe"}]}}`, []string{"example.behavior", "maybe"}},
	{"An undeclared variant in a split", `{"example.behavior":{"rules":[{"clients":["codex"],"split":{"maybe":100}}]}}`, []string{"example.behavior", "maybe"}},
	{"A rule with no list", `{"example.behavior":{"rules":[{"variant":"on"}]}}`, []string{"example.behavior"}},
	{"An empty list entry", `{"example.behavior":{"rules":[{"owners":[""],"variant":"on"}]}}`, []string{"example.behavior"}},
	{"An empty list", `{"example.behavior":{"rules":[{"owners":[],"clients":["codex"],"variant":"on"}]}}`, []string{"example.behavior"}},
	{"Both a variant and a split", `{"example.behavior":{"rules":[{"clients":["codex"],"variant":"on","split":{"on":50,"off":50}}]}}`, []string{"example.behavior"}},
	{"Weights that do not sum to 100", `{"example.behavior":{"rules":[{"clients":["codex"],"split":{"on":30,"off":60}}]}}`, []string{"example.behavior"}},
	{"Weights that sum to more than 100", `{"example.behavior":{"rules":[{"clients":["codex"],"split":{"on":51,"off":50}}]}}`, []string{"example.behavior"}},
	{"A negative weight", `{"example.behavior":{"rules":[{"clients":["codex"],"split":{"on":110,"off":-10}}]}}`, []string{"example.behavior"}},
	{"Configuration cannot turn off consent", `{"consent.elicit":{"default":"off"}}`, []string{"ENGRAM_FLAGS", "consent.elicit"}},
	{"a flag entry that is not an object", `{"example.behavior":"off"}`, []string{"ENGRAM_FLAGS", "example.behavior"}},
}

// TestParseRules covers "Invalid flag configuration stops the start" at the
// parser, one subtest per scenario.
func TestParseRules(t *testing.T) {
	valid := []parseCase{
		{"an empty string", ``, nil},
		{"only white space", " \n\t", nil},
		{"an empty object", `{}`, nil},
		{"A zero weight", `{"example.behavior":{"rules":[{"clients":["codex"],"split":{"on":0,"off":100}}]}}`, nil},
		{"a default and two rules", `{"example.behavior":{"default":"off","rules":[{"clients":["codex"],"variant":"off"},{"owners":["a@example.com"],"variant":"on"}]}}`, nil},
	}
	for _, tc := range append(valid, invalidRules...) {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseRules(tc.raw, testDecls)
			assertErr(t, err, tc.want)
		})
	}
	t.Run("A zero weight gives every matching caller the other variant", func(t *testing.T) {
		c := newConfigClient(t, `{"example.behavior":{"rules":[{"clients":["codex"],"split":{"on":0,"off":100}}]}}`)
		for i := range 200 {
			ec := Context{Owner: fmt.Sprintf("owner-%d@example.com", i), Client: "codex"}
			if c.Bool(t.Context(), exampleBehavior, ec) {
				t.Fatalf("owner %q got on, want off", ec.Owner)
			}
		}
	})
}
