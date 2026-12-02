// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"strings"
	"testing"
)

// TestValidateDecl covers "Each flag declares its owner and its end".
func TestValidateDecl(t *testing.T) {
	valid := func() Decl { return exampleMode.Decl }
	cases := []struct {
		name   string
		mutate func(*Decl)
		want   []string // empty: Validate must accept
	}{
		{"a valid declaration", func(*Decl) {}, nil},
		{"A flag without a removal condition", func(d *Decl) { d.RemoveWhen = " " }, []string{"example.mode", "removal condition"}},
		{"A default variant that is not a variant", func(d *Decl) { d.Default = "c" }, []string{"example.mode", `"c"`}},
		{"a bad key", func(d *Decl) { d.Key = "Example" }, []string{`"Example"`, "key"}},
		{"a zero issue", func(d *Decl) { d.Issue = 0 }, []string{"example.mode", "issue"}},
		{"no variants", func(d *Decl) { d.Variants = nil }, []string{"example.mode", "no variants"}},
		{"an empty variant name", func(d *Decl) { d.Variants = map[string]any{"a": "a", "": "b"} }, []string{"example.mode", "empty name"}},
		{"a variant of the wrong type", func(d *Decl) { d.Variants = map[string]any{"a": "a", "b": true} }, []string{"example.mode", `"b"`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := valid()
			d.Variants = map[string]any{"a": "a", "b": "b"}
			tc.mutate(&d)
			assertErr(t, Validate([]Decl{d}), tc.want)
		})
	}
	t.Run("a duplicate key", func(t *testing.T) {
		assertErr(t, Validate([]Decl{valid(), valid()}), []string{"example.mode", "declared twice"})
	})
}

// TestDeclared runs Validate over the production declarations, so `task`
// fails on a bad one.
func TestDeclared(t *testing.T) {
	if err := Validate(Declared); err != nil {
		t.Fatalf("Validate(Declared) = %v", err)
	}
}

// assertErr accepts a nil err when want is empty, else requires each want.
func assertErr(t *testing.T, err error, want []string) {
	t.Helper()
	if len(want) == 0 {
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("err = nil, want an error naming %q", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("err = %q, want substring %q", err, w)
		}
	}
}
