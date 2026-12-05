// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/surfaces"
)

// validateStoreDiscovery runs the store_discovery argument checks with the
// registry defaults, for the tests that predate the per-deps limits.
func validateStoreDiscovery(a storeDiscoveryArgs) error {
	_, err := (&deps{}).validateStoreDiscovery(a)
	return err
}

// noteFixture is one test's Qdrant-backed core with a fixed clock, a fresh
// owner and a fresh repository discovery scope, both removed at cleanup.
type noteFixture struct {
	d     *deps
	ctx   context.Context
	owner string
	c     caller
	scope string
	now   time.Time
}

func newNoteFixture(t *testing.T) *noteFixture {
	t.Helper()
	d := testDeps(t)
	now := time.Now().UTC().Truncate(time.Second)
	d.now = func() time.Time { return now }
	owner := "notes-" + uuid.NewString()
	f := &noteFixture{
		d: d, ctx: context.Background(), owner: owner, c: callerForOwner(owner),
		scope: "discovery:repo:notes-test/" + uuid.NewString(), now: now,
	}
	t.Cleanup(func() {
		for _, s := range []string{f.scope, "discovery:user"} {
			cleanupErr(t, "DeleteAll "+s, d.st.DeleteAll(context.Background(), s, f.c.Subj))
		}
	})
	return f
}

func (f *noteFixture) store(a storeDiscoveryArgs) (string, error) {
	if a.Scope == "" {
		a.Scope = f.scope
	}
	id, _, err := f.d.storeDiscovery(f.ctx, f.c, a)
	return id, err
}

// count is the number of records the owner holds in the fixture scope.
func (f *noteFixture) count(t *testing.T) uint64 {
	t.Helper()
	_, total, _, err := f.d.st.List(f.ctx, f.scope, f.c.Subj, store.ListOptions{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return total
}

func (f *noteFixture) get(t *testing.T, id string) store.Memory {
	t.Helper()
	m, err := f.d.getMemory(f.ctx, f.c, idArgs{ID: id})
	if err != nil {
		t.Fatalf("getMemory(%s): %v", id, err)
	}
	return m
}

// negativeNote is a valid negative discovery: queries, providers and an
// expiry one hour after the fixture clock, with no citation.
func (f *noteFixture) negativeNote() storeDiscoveryArgs {
	return storeDiscoveryArgs{
		Content: "nothing found", Kind: "negative",
		Queries: []string{"q"}, Providers: []string{"p"},
		NotAfter: f.now.Add(time.Hour).Format(time.RFC3339),
	}
}

func fileCites() []citationArg { return []citationArg{{Kind: "file", Ref: "a.go"}} }

func urlCites() []citationArg {
	return []citationArg{{Kind: "url", Ref: "https://example.com/docs"}}
}

// wantEnvelope fails unless err carries the field=/hint= envelope.
func wantEnvelope[H ~string](t *testing.T, err error, field string, hint H) {
	t.Helper()
	if err == nil {
		t.Fatalf("err = nil, want field=%s hint=%s", field, hint)
	}
	o := outcomeOf(err.Error())
	if o.field != field || o.hint != string(hint) {
		t.Fatalf("err = %v, want field=%s hint=%s", err, field, hint)
	}
}

// distinct returns n distinct entries; the first is exactly firstLen bytes.
func distinct(n, firstLen int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("entry-%02d", i)
	}
	if n > 0 {
		out[0] = out[0] + strings.Repeat("x", firstLen-len(out[0]))
	}
	return out
}

func TestStoreDiscoveryKinds(t *testing.T) {
	t.Run("A source note is stored", func(t *testing.T) {
		f := newNoteFixture(t)
		id, sid, err := f.d.storeDiscovery(f.ctx, f.c, storeDiscoveryArgs{
			Content: "the page says x", Kind: "source", Scope: f.scope, Citations: urlCites(),
		})
		if err != nil || id == "" || sid == "" {
			t.Fatalf("store: id=%q sid=%q err=%v", id, sid, err)
		}
		if got := f.get(t, id).Kind; got != "source" {
			t.Fatalf("kind = %q, want source", got)
		}
	})
	t.Run("An unknown kind is rejected", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "page", Citations: urlCites()})
		wantEnvelope(t, err, "kind", "enum")
		if n := f.count(t); n != 0 {
			t.Fatalf("stored %d records, want 0", n)
		}
	})
	t.Run("A source note without a citation is rejected", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "source"})
		wantEnvelope(t, err, "citations", "required")
	})
	t.Run("A negative note without a citation is stored", func(t *testing.T) {
		f := newNoteFixture(t)
		id, err := f.store(f.negativeNote())
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
}

func TestStoreDiscoveryNegative(t *testing.T) {
	t.Run("A negative note without queries is rejected", func(t *testing.T) {
		f := newNoteFixture(t)
		a := f.negativeNote()
		a.Queries = nil
		_, err := f.store(a)
		wantEnvelope(t, err, "queries", "conditional_required")
	})
	t.Run("A negative note without providers is rejected", func(t *testing.T) {
		f := newNoteFixture(t)
		a := f.negativeNote()
		a.Providers = nil
		_, err := f.store(a)
		wantEnvelope(t, err, "providers", "conditional_required")
	})
	t.Run("Providers on another kind are rejected", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "fact", Citations: fileCites(), Providers: []string{"p"}})
		wantEnvelope(t, err, "providers", "not_applicable")
	})
}

func TestDiscoveryListCaps(t *testing.T) {
	fact := func(queries []string) storeDiscoveryArgs {
		return storeDiscoveryArgs{Content: "x", Kind: "fact", Citations: fileCites(), Queries: queries}
	}
	t.Run("Too many queries", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(fact(distinct(33, 10)))
		wantEnvelope(t, err, "queries", "too_many")
	})
	t.Run("Queries at the cap", func(t *testing.T) {
		f := newNoteFixture(t)
		id, err := f.store(fact(distinct(32, 512)))
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
	t.Run("A long query", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(fact([]string{strings.Repeat("q", 513)}))
		wantEnvelope(t, err, "queries", "too_long")
	})
	t.Run("An empty query", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(fact([]string{"a", ""}))
		wantEnvelope(t, err, "queries", "format")
	})
	t.Run("Duplicate queries are dropped", func(t *testing.T) {
		f := newNoteFixture(t)
		id, err := f.store(fact([]string{"a", "b", "a"}))
		if err != nil {
			t.Fatalf("store: %v", err)
		}
		if got := f.get(t, id).Queries; !slices.Equal(got, []string{"a", "b"}) {
			t.Fatalf("queries = %q, want [a b]", got)
		}
	})
	t.Run("Too many providers", func(t *testing.T) {
		f := newNoteFixture(t)
		a := f.negativeNote()
		a.Providers = distinct(17, 10)
		_, err := f.store(a)
		wantEnvelope(t, err, "providers", "too_many")
	})
	t.Run("Providers at the cap", func(t *testing.T) {
		f := newNoteFixture(t)
		a := f.negativeNote()
		a.Providers = distinct(16, 128)
		if id, err := f.store(a); err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
	t.Run("A long provider", func(t *testing.T) {
		f := newNoteFixture(t)
		a := f.negativeNote()
		a.Providers = []string{strings.Repeat("p", 129)}
		_, err := f.store(a)
		wantEnvelope(t, err, "providers", "too_long")
	})
	t.Run("An empty provider", func(t *testing.T) {
		f := newNoteFixture(t)
		a := f.negativeNote()
		a.Providers = []string{"p", ""}
		_, err := f.store(a)
		wantEnvelope(t, err, "providers", "format")
	})
}

// splitFuzzList turns a fuzz string into a list: "" is no list, and each
// newline separates two entries, so an empty entry is reachable.
func splitFuzzList(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// listWithinRules is the oracle of the list rules: no empty entry, no entry
// over maxBytes, and at most maxN entries once duplicates are dropped when
// dedupe is set.
func listWithinRules(entries []string, maxN, maxBytes int, dedupe bool) bool {
	for _, e := range entries {
		if e == "" || len(e) > maxBytes {
			return false
		}
	}
	n := len(entries)
	if dedupe {
		seen := map[string]bool{}
		n = 0
		for _, e := range entries {
			if !seen[e] {
				seen[e], n = true, n+1
			}
		}
	}
	return n <= maxN
}

func FuzzDiscoveryLists(f *testing.F) {
	f.Add("a\nb\na", "p")
	f.Add("", "")
	f.Add("a\n\nb", "p\n")
	f.Add(strings.Repeat("q\n", 32)+"q", strings.Repeat("p\n", 15)+"p")
	f.Add(strings.Join(distinct(33, 10), "\n"), strings.Join(distinct(17, 10), "\n"))
	f.Add(strings.Repeat("q", 513), strings.Repeat("p", 129))
	f.Add(strings.Repeat("q", 512), strings.Repeat("p", 128))
	f.Fuzz(func(t *testing.T, qs, ps string) {
		d := &deps{}
		queries, providers := splitFuzzList(qs), splitFuzzList(ps)

		got, err := d.validateStoreDiscovery(storeDiscoveryArgs{
			Content: "x", Kind: "fact", Scope: "discovery:repo:x", Citations: fileCites(), Queries: queries,
		})
		want := listWithinRules(queries, maxDiscoveryQueries, maxDiscoveryQueryBytes, true)
		switch {
		case want && err != nil:
			t.Fatalf("queries %q within the rules, rejected: %v", queries, err)
		case !want && err == nil:
			t.Fatalf("queries %q break the rules, accepted", queries)
		case err != nil:
			if o := outcomeOf(err.Error()); o.field != "queries" {
				t.Fatalf("queries %q: err %v names another field", queries, err)
			}
		default:
			if !slices.Equal(got, dedupeStrings(queries)) || len(got) > maxDiscoveryQueries {
				t.Fatalf("queries %q accepted as %q", queries, got)
			}
			for _, q := range got {
				if q == "" {
					t.Fatalf("accepted list %q holds an empty entry", got)
				}
			}
		}

		_, err = d.validateStoreDiscovery(storeDiscoveryArgs{
			Content: "x", Kind: "negative", Scope: "discovery:repo:x", Queries: []string{"q"}, Providers: providers,
		})
		if len(providers) == 0 {
			wantEnvelope(t, err, "providers", "conditional_required")
			return
		}
		want = listWithinRules(providers, maxDiscoveryProviders, maxDiscoveryProviderBytes, false)
		switch {
		case want && err != nil:
			t.Fatalf("providers %q within the rules, rejected: %v", providers, err)
		case !want && err == nil:
			t.Fatalf("providers %q break the rules, accepted", providers)
		case err != nil:
			if o := outcomeOf(err.Error()); o.field != "providers" {
				t.Fatalf("providers %q: err %v names another field", providers, err)
			}
		}
	})
}

func TestStoreDiscoveryNoteCap(t *testing.T) {
	const noteCap = 8192
	capFixture := func(t *testing.T) *noteFixture {
		f := newNoteFixture(t)
		f.d.discoveryNoteMaxContentBytes = noteCap
		return f
	}
	t.Run("A page-sized note is rejected", func(t *testing.T) {
		f := capFixture(t)
		big := strings.Repeat("x", noteCap+1)
		_, err := f.store(storeDiscoveryArgs{Content: big, Kind: "source", Citations: urlCites()})
		wantEnvelope(t, err, "content", "too_long")
		a := f.negativeNote()
		a.Content = big
		_, err = f.store(a)
		wantEnvelope(t, err, "content", "too_long")
		if n := f.count(t); n != 0 {
			t.Fatalf("stored %d records, want 0", n)
		}
	})
	t.Run("A note at the cap is stored", func(t *testing.T) {
		f := capFixture(t)
		id, err := f.store(storeDiscoveryArgs{Content: strings.Repeat("x", noteCap), Kind: "source", Citations: urlCites()})
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
	t.Run("A map keeps the larger cap", func(t *testing.T) {
		f := capFixture(t)
		id, err := f.store(storeDiscoveryArgs{Content: strings.Repeat("x", 65536), Kind: "map", Citations: fileCites()})
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
	t.Run("An update cannot grow a note past the cap", func(t *testing.T) {
		lanes := map[string]func(f *noteFixture, id, content string) error{
			"MCP": func(f *noteFixture, id, content string) error {
				cs := newCapsMCPSession(t, f.d, f.owner)
				text, isErr := callToolText(t, cs, "update_memory", map[string]any{"id": id, "content": content})
				if isErr {
					return errors.New(text)
				}
				return nil
			},
			"Connect": func(f *noteFixture, id, content string) error {
				client := newCapsConnectClient(t, f.d, f.owner)
				_, err := client.UpdateMemory(f.ctx, connect.NewRequest(&engramv1.UpdateMemoryRequest{
					Id: id, Content: content, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"content"}},
				}))
				var ce *connect.Error
				if errors.As(err, &ce) {
					return errors.New(ce.Message())
				}
				return err
			},
		}
		for _, lane := range []string{"MCP", "Connect"} {
			t.Run(lane, func(t *testing.T) {
				f := capFixture(t)
				id, err := f.store(storeDiscoveryArgs{Content: "short", Kind: "source", Citations: urlCites()})
				if err != nil {
					t.Fatalf("seed: %v", err)
				}
				err = lanes[lane](f, id, strings.Repeat("y", noteCap+1))
				wantEnvelope(t, err, "content", "too_long")
				if got := f.get(t, id).Content; got != "short" {
					t.Fatalf("content changed to %d bytes after a rejected update", len(got))
				}
				if err := lanes[lane](f, id, strings.Repeat("y", noteCap)); err != nil {
					t.Fatalf("update at the cap: %v", err)
				}
				if got := f.get(t, id).Content; len(got) != noteCap {
					t.Fatalf("content = %d bytes, want %d", len(got), noteCap)
				}
			})
		}
	})
}

func TestStoreDiscoveryNoteScope(t *testing.T) {
	t.Run("A project scope is rejected for a source note", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "source", Scope: "discovery:project:x", Citations: urlCites()})
		wantEnvelope(t, err, "scope", "prefix")
	})
	t.Run("A tailed user-tier scope is rejected for a source note", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "source", Scope: "discovery:user:x", Citations: urlCites()})
		wantEnvelope(t, err, "scope", "format")
	})
	t.Run("A repository scope with no repository is rejected", func(t *testing.T) {
		f := newNoteFixture(t)
		_, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "negative", Scope: "discovery:repo:",
			Queries: []string{"q"}, Providers: []string{"web"}, NotAfter: f.d.clock().Add(time.Hour).Format(time.RFC3339)})
		wantEnvelope(t, err, "scope", "prefix")
	})
	t.Run("A map in a project scope is still accepted", func(t *testing.T) {
		f := newNoteFixture(t)
		f.scope = "discovery:project:x"
		id, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "map", Citations: fileCites()})
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
	t.Run("A repository scope is accepted", func(t *testing.T) {
		f := newNoteFixture(t)
		f.scope = "discovery:repo:x"
		id, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "source", Citations: urlCites()})
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
	})
	t.Run("The user tier is accepted and stays private", func(t *testing.T) {
		f := newNoteFixture(t)
		id, err := f.store(storeDiscoveryArgs{Content: "x", Kind: "source", Scope: "discovery:user", Citations: urlCites()})
		if err != nil || id == "" {
			t.Fatalf("store: id=%q err=%v", id, err)
		}
		shared := true
		_, err = f.d.setVisibility(f.ctx, f.c, setVisibilityArgs{ID: id, Shared: &shared})
		rule, _ := surfaces.RuleByID(surfaces.RuleUserTierNotShareable)
		wantEnvelope(t, err, strings.Join(rule.Fields, ","), rule.Hint)
		if got := f.get(t, id).Visibility; got == "shared" {
			t.Fatalf("visibility = %q after a rejected share", got)
		}
	})
}
