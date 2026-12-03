// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package store

import (
	"slices"
	"testing"

	"github.com/qdrant/go-client/qdrant"
)

func roundTrip(m Memory) Memory {
	return fromPayload(m.ID, qdrant.NewValueMap(payload(m)))
}

func TestDiscoveryPayloadKeys(t *testing.T) {
	t.Run("Round trip", func(t *testing.T) {
		in := Memory{
			ID: "11111111-1111-1111-1111-111111111111", Category: "discovery", Kind: "negative",
			Queries: []string{"a", "b"}, Providers: []string{"exa"}, Origin: OriginExternal,
		}
		got := roundTrip(in)
		if !slices.Equal(got.Queries, in.Queries) || !slices.Equal(got.Providers, in.Providers) {
			t.Fatalf("queries, providers = %v, %v, want %v, %v", got.Queries, got.Providers, in.Queries, in.Providers)
		}
		if got.Origin != OriginExternal || got.Notice != ExternalNotice {
			t.Fatalf("origin, notice = %q, %q, want external and the notice", got.Origin, got.Notice)
		}
		if _, ok := payload(got)["notice"]; ok {
			t.Fatal("payload() wrote the transient notice")
		}
	})
	t.Run("Legacy payload without the keys", func(t *testing.T) {
		p := qdrant.NewValueMap(map[string]any{"content": "x", "category": "discovery", "kind": "map"})
		got := fromPayload("id", p)
		if got.Queries != nil || got.Providers != nil || got.Origin != "" || got.Notice != "" {
			t.Fatalf("legacy record read %v %v %q %q, want all empty", got.Queries, got.Providers, got.Origin, got.Notice)
		}
		if keys := payload(got); keys["queries"] != nil || keys["providers"] != nil || keys["origin"] != nil {
			t.Fatalf("payload() wrote an empty new key: %v", keys)
		}
	})
	t.Run("Legacy url-cited payload reads as external", func(t *testing.T) {
		p := qdrant.NewValueMap(map[string]any{
			"content": "x", "category": "discovery", "kind": "fact",
			"citations": []any{map[string]any{"kind": "url", "ref": "https://example.org/a"}},
		})
		got := fromPayload("id", p)
		if got.Origin != OriginExternal || got.Notice != ExternalNotice {
			t.Fatalf("origin, notice = %q, %q, want external and the notice", got.Origin, got.Notice)
		}
	})
}
