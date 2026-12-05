// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"testing"

	"github.com/qdrant/go-client/qdrant"
	"pgregory.net/rapid"
)

// TestPropertyExternalOrigin checks the origin rule of design D4 over random
// kinds and citation sets: ExternalOrigin holds for a source or negative
// discovery and for any url citation, a stored key survives the round trip,
// a read derives the mark for a record without the key, and the notice is
// set on read only, never written.
func TestPropertyExternalOrigin(t *testing.T) {
	kinds := []string{"", "map", "fact", "source", "negative"}
	citeKinds := []string{"file", "commit", "url", "repo"}
	rapid.Check(t, func(t *rapid.T) {
		kind := rapid.SampledFrom(kinds).Draw(t, "kind")
		cites := make([]Citation, rapid.IntRange(0, 4).Draw(t, "citations"))
		anyURL := false
		for i := range cites {
			k := rapid.SampledFrom(citeKinds).Draw(t, "citation_kind")
			cites[i] = Citation{Kind: k, Ref: "ref"}
			anyURL = anyURL || k == "url"
		}
		derived := kind == "source" || kind == "negative" || anyURL
		if got := ExternalOrigin(kind, cites); got != derived {
			t.Fatalf("ExternalOrigin(%q, %v) = %v, want %v", kind, cites, got, derived)
		}

		category := "decision"
		if kind != "" {
			category = "discovery"
		}
		stored := rapid.SampledFrom([]string{"", OriginExternal}).Draw(t, "stored_origin")
		m := Memory{
			Content: "c", Scope: "s", Category: category, Kind: kind, Citations: cites,
			Origin: stored, Notice: rapid.SampledFrom([]string{"", "a notice from a client"}).Draw(t, "notice"),
		}
		p := payload(m)
		if _, ok := p["notice"]; ok {
			t.Fatalf("payload writes notice: %v", p["notice"])
		}
		if _, ok := p["origin"]; ok != (stored != "") {
			t.Fatalf("payload origin key present = %v, want %v", ok, stored != "")
		}

		got := fromPayload("id", qdrant.NewValueMap(p))
		if wantExternal := stored == OriginExternal || derived; wantExternal {
			if got.Origin != OriginExternal || got.Notice != ExternalNotice {
				t.Fatalf("read origin=%q notice=%q, want external and the notice", got.Origin, got.Notice)
			}
		} else if got.Origin != "" || got.Notice != "" {
			t.Fatalf("read origin=%q notice=%q, want neither", got.Origin, got.Notice)
		}
	})
}
