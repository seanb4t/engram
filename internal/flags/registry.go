// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Package flags holds engram's feature flags: the declarations in code, the
// configuration provider that reads ENGRAM_FLAGS, the opt-in OFREP provider,
// and the client that the server roles evaluate flags through. See
// docs-site contributing/feature-flags.md for what a flag may gate.
package flags

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Type is the value type of a flag.
type Type string

// The value types a flag can have.
const (
	TypeBool   Type = "bool"
	TypeString Type = "string"
)

// Decl declares one flag. A flag that is not declared can never be
// configured or evaluated.
type Decl struct {
	Key         string
	Type        Type
	Description string
	// Variants maps each variant name to its value, a bool for TypeBool and
	// a string for TypeString.
	Variants map[string]any
	// Default is the safe variant: the behaviour before the flag existed.
	Default string
	// Issue is the GitHub issue that owns the flag.
	Issue int
	// RemoveWhen is the condition that removes the flag.
	RemoveWhen string
}

// WorkerDue is the rollout switch and the kill switch of the due detection
// job of `engram worker`. The worker reads it at the start of each run with
// ServerContext. It never gates the job limit, which is code.
var WorkerDue = Bool(Decl{
	Key:         "worker.due",
	Description: "Runs the due detection job of engram worker.",
	Variants:    map[string]any{"off": false, "on": true},
	Default:     "off",
	Issue:       1078,
	RemoveWhen:  "The chart turns the due job on by default for one release with no incident",
})

// WorkerRevalidate is the rollout switch and the kill switch of source
// revalidation: the mark on use in `engram serve` and the revalidation job of
// `engram worker`. Both roles read it with ServerContext. It never gates the
// job limit, which is code.
var WorkerRevalidate = Bool(Decl{
	Key:         "worker.revalidate",
	Description: "Marks looked-up discovery notes for a source check and runs the revalidation job of engram worker.",
	Variants:    map[string]any{"off": false, "on": true},
	Default:     "off",
	Issue:       1094,
	RemoveWhen:  "The chart turns the revalidation job on by default for one release with no incident",
})

// Declared is every production flag. A change that adds a flag adds its Decl
// here and its row to docs-site reference/flags.md.
var Declared = []Decl{WorkerDue.Decl, WorkerRevalidate.Decl}

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// Validate rejects a declaration set with a malformed key, a duplicate key,
// an unknown type, no variants, an empty variant name, a variant of the wrong
// type, a default outside the variants, or no owning issue or removal
// condition. Every error names the flag key.
func Validate(decls []Decl) error {
	seen := map[string]bool{}
	var errs []error
	for _, d := range decls {
		if err := validateDecl(d); err != nil {
			errs = append(errs, err)
		}
		if seen[d.Key] {
			errs = append(errs, fmt.Errorf("flag %q: declared twice", d.Key))
		}
		seen[d.Key] = true
	}
	return errors.Join(errs...)
}

func validateDecl(d Decl) error {
	var problems []string
	if !keyPattern.MatchString(d.Key) {
		problems = append(problems, "the key must be dotted lower-case words")
	}
	if d.Type != TypeBool && d.Type != TypeString {
		problems = append(problems, fmt.Sprintf("type %q is not bool or string", d.Type))
	}
	if len(d.Variants) == 0 {
		problems = append(problems, "no variants")
	}
	for _, name := range variantNames(d) {
		if name == "" {
			problems = append(problems, "a variant has an empty name")
		}
		if !valueMatchesType(d.Type, d.Variants[name]) {
			problems = append(problems, fmt.Sprintf("variant %q has a value of the wrong type", name))
		}
	}
	if _, ok := d.Variants[d.Default]; !ok {
		problems = append(problems, fmt.Sprintf("default variant %q is not a variant", d.Default))
	}
	if d.Issue <= 0 {
		problems = append(problems, "no owning issue")
	}
	if strings.TrimSpace(d.RemoveWhen) == "" {
		problems = append(problems, "no removal condition")
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("flag %q: %s", d.Key, strings.Join(problems, "; "))
}

func valueMatchesType(t Type, v any) bool {
	switch t {
	case TypeBool:
		_, ok := v.(bool)
		return ok
	case TypeString:
		_, ok := v.(string)
		return ok
	}
	return false
}

// variantNames returns the variant names of d in sorted order.
func variantNames(d Decl) []string {
	names := make([]string, 0, len(d.Variants))
	for name := range d.Variants {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
