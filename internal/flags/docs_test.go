// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// flagsReferenceDocPath is relative to this package directory, which is the
// working directory of `go test`.
const flagsReferenceDocPath = "../../docs-site/src/content/docs/reference/flags.md"

const flagsTableHeader = "| Key | Type | Variants | Default | Issue | Remove when |"

// refRow is one row of the reference table, with backticks stripped.
type refRow struct {
	Key, Type, Variants, Default, Issue, RemoveWhen string
}

// rowOf renders d as the row the reference table must hold for it.
func rowOf(d Decl) refRow {
	pairs := make([]string, 0, len(d.Variants))
	for _, name := range variantNames(d) {
		pairs = append(pairs, fmt.Sprintf("%s=%v", name, d.Variants[name]))
	}
	return refRow{
		Key: d.Key, Type: string(d.Type), Variants: strings.Join(pairs, ", "),
		Default: d.Default, Issue: "#" + strconv.Itoa(d.Issue), RemoveWhen: d.RemoveWhen,
	}
}

// parseReferenceTable returns the rows of the table under flagsTableHeader.
func parseReferenceTable(doc string) ([]refRow, error) {
	idx := strings.Index(doc, flagsTableHeader)
	if idx < 0 {
		return nil, fmt.Errorf("no table with header %q", flagsTableHeader)
	}
	lines := strings.Split(doc[idx:], "\n")
	var rows []refRow
	for _, line := range lines[2:] { // skip the header and the separator
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") {
			break
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) != 6 {
			return nil, fmt.Errorf("row %q has %d cells, want 6", line, len(cells))
		}
		for i := range cells {
			cells[i] = strings.TrimSpace(strings.ReplaceAll(cells[i], "`", ""))
		}
		rows = append(rows, refRow{cells[0], cells[1], cells[2], cells[3], cells[4], cells[5]})
	}
	return rows, nil
}

// compareReference compares rows and decls in both directions and on every
// column. Each mismatch names the key and, for a field, the column.
func compareReference(rows []refRow, decls []Decl) []string {
	byKey := map[string]refRow{}
	for _, r := range rows {
		byKey[r.Key] = r
	}
	declared := map[string]bool{}
	var out []string
	for _, d := range decls {
		declared[d.Key] = true
		got, ok := byKey[d.Key]
		if !ok {
			out = append(out, fmt.Sprintf("%s: declared but has no row", d.Key))
			continue
		}
		want := rowOf(d)
		for _, col := range []struct{ name, got, want string }{
			{"type", got.Type, want.Type},
			{"variants", got.Variants, want.Variants},
			{"default", got.Default, want.Default},
			{"issue", got.Issue, want.Issue},
			{"remove when", got.RemoveWhen, want.RemoveWhen},
		} {
			if col.got != col.want {
				out = append(out, fmt.Sprintf("%s: column %s is %q, want %q", d.Key, col.name, col.got, col.want))
			}
		}
	}
	for _, r := range rows {
		if !declared[r.Key] {
			out = append(out, fmt.Sprintf("%s: has a row but no declaration", r.Key))
		}
	}
	slices.Sort(out)
	return out
}

// TestFlagsReferenceDoc covers "The flags reference lists every declared
// flag". The first subtest gates the real page; the others are red controls.
func TestFlagsReferenceDoc(t *testing.T) {
	t.Run("the page matches Declared", func(t *testing.T) {
		raw, err := os.ReadFile(flagsReferenceDocPath)
		if err != nil {
			t.Fatalf("read %s: %v", flagsReferenceDocPath, err)
		}
		rows, err := parseReferenceTable(string(raw))
		if err != nil {
			t.Fatalf("%s: %v", flagsReferenceDocPath, err)
		}
		for _, m := range compareReference(rows, Declared) {
			t.Errorf("%s: %s", flagsReferenceDocPath, m)
		}
	})

	page := func(rows ...refRow) []refRow {
		var b strings.Builder
		b.WriteString(flagsTableHeader + "\n|---|---|---|---|---|---|\n")
		for _, r := range rows {
			fmt.Fprintf(&b, "| `%s` | %s | %s | `%s` | %s | %s |\n", r.Key, r.Type, r.Variants, r.Default, r.Issue, r.RemoveWhen)
		}
		got, err := parseReferenceTable(b.String())
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		return got
	}
	other := rowOf(exampleMode.Decl)
	other.Default = "b"
	cases := []struct {
		name  string
		rows  []refRow
		decls []Decl
		want  []string // empty: no mismatch
	}{
		{"a matching row", page(rowOf(exampleMode.Decl)), []Decl{exampleMode.Decl}, nil},
		{"A new flag without a docs row", page(), []Decl{exampleMode.Decl}, []string{"example.mode", "no row"}},
		{"A row with no declaration", page(rowOf(exampleMode.Decl)), nil, []string{"example.mode", "no declaration"}},
		{"A row with another default", page(other), []Decl{exampleMode.Decl}, []string{"example.mode", "column default"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(compareReference(tc.rows, tc.decls), "\n")
			if len(tc.want) == 0 {
				if got != "" {
					t.Fatalf("mismatches = %q, want none", got)
				}
				return
			}
			for _, w := range tc.want {
				if !strings.Contains(got, w) {
					t.Errorf("mismatches = %q, want substring %q", got, w)
				}
			}
		})
	}
}

const featureFlagsPagePath = "../../docs-site/src/content/docs/contributing/feature-flags.md"

// TestFeatureFlagsPage covers the scenario "The rule is written down": the
// contributing page gives each concern of a feature flag one home in its
// table and names the three invariants that are never a flag.
func TestFeatureFlagsPage(t *testing.T) {
	raw, err := os.ReadFile(featureFlagsPagePath)
	if err != nil {
		t.Fatalf("read %s: %v", featureFlagsPagePath, err)
	}
	page := string(raw)
	for _, row := range []string{
		"| Who can do what | Authorization policy |",
		"| Wiring and limits | The configuration registry in `internal/config` |",
		"| The policy of a user, such as how strictly a rule is enforced | Data in engram |",
		"| Rollout, kill switch, experiment | A feature flag |",
		"| Design invariants: no auto-extraction, consent, a worker job never changes content | Code. Never a flag |",
	} {
		if !strings.Contains(page, row) {
			t.Errorf("the concern table has no row %q", row)
		}
	}
	_, section, ok := strings.Cut(page, "## The three invariants")
	if !ok {
		t.Fatal("the page has no section \"## The three invariants\"")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	for i, phrase := range []string{"never extracts a memory on its own", "consent of the user", "worker job never changes the content"} {
		item := fmt.Sprintf("%d. ", i+1)
		if !strings.Contains(section, item) || !strings.Contains(section, phrase) {
			t.Errorf("invariant %d (%q) is missing from the section", i+1, phrase)
		}
	}
}
