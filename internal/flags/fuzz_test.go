// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import "testing"

// FuzzParseRules checks for any input that an accepted value names only
// declared flags and variants, that each accepted rule holds at least one
// list, every list non-empty with no empty entry, and exactly one of a
// variant or a split, and that each accepted split has weights from 0 to 100
// that sum to 100.
func FuzzParseRules(f *testing.F) {
	for _, tc := range invalidRules {
		f.Add(tc.raw)
	}
	f.Add(`{"example.behavior":{"default":"off","rules":[{"owners":["a@example.com"],"variant":"on"},{"scopes":["s"],"split":{"on":10,"off":90}}]}}`)
	f.Add(`{"example.mode":{"rules":[{"clients":["cli","console"],"variant":"b"}]}}`)

	byKey := map[string]Decl{}
	for _, d := range testDecls {
		byKey[d.Key] = d
	}
	f.Fuzz(func(t *testing.T, raw string) {
		cfg, err := ParseRules(raw, testDecls)
		if err != nil {
			return
		}
		for key, fc := range cfg {
			d, ok := byKey[key]
			if !ok {
				t.Fatalf("accepted undeclared flag %q", key)
			}
			if _, ok := d.Variants[fc.Default]; fc.Default != "" && !ok {
				t.Fatalf("%s: accepted undeclared default %q", key, fc.Default)
			}
			for i, r := range fc.Rules {
				held := 0
				for _, l := range [][]string{r.Owners, r.Clients, r.Scopes} {
					if l == nil {
						continue
					}
					held++
					if len(l) == 0 {
						t.Fatalf("%s rule %d: accepted an empty list", key, i)
					}
					for _, v := range l {
						if v == "" {
							t.Fatalf("%s rule %d: accepted an empty list entry", key, i)
						}
					}
				}
				if held == 0 {
					t.Fatalf("%s rule %d: accepted a rule with no list", key, i)
				}
				if (r.Variant != "") == (r.Split != nil) {
					t.Fatalf("%s rule %d: want exactly one of a variant or a split", key, i)
				}
				if _, ok := d.Variants[r.Variant]; r.Variant != "" && !ok {
					t.Fatalf("%s rule %d: accepted undeclared variant %q", key, i, r.Variant)
				}
				sum := 0
				for name, w := range r.Split {
					if _, ok := d.Variants[name]; !ok {
						t.Fatalf("%s rule %d: accepted undeclared split variant %q", key, i, name)
					}
					if w < 0 || w > 100 {
						t.Fatalf("%s rule %d: accepted weight %d", key, i, w)
					}
					sum += w
				}
				if r.Split != nil && sum != 100 {
					t.Fatalf("%s rule %d: accepted weights summing to %d", key, i, sum)
				}
			}
		}
	})
}
