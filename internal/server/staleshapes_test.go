// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"testing"
	"time"

	"connectrpc.com/connect"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/internal/store"
)

// TestStaleShapes covers the requirement "Record shapes carry the stale
// fields".
func TestStaleShapes(t *testing.T) {
	d, st := newOriginDeps(t)
	a := newOriginOwner("shapes")
	disc, _ := originScopes()
	const ref = "https://pkg.go.dev/net/http"
	checked := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	stale := putStale(t, st, a.name, disc, func(m *store.Memory) {
		m.URLPins = []store.URLPin{{Ref: ref, ETag: `"v2"`, ContentHash: "h2", MediaClass: "html", FetchedAt: checked, CheckedAt: checked}}
	})
	staleAt := mustGet(t, st, stale).StaleAt.UTC().Format(time.RFC3339)

	t.Run("Compact recall view of a stale record", func(t *testing.T) {
		ctx, cs := newMCPSession(t, d, a.name)
		for _, call := range []struct {
			tool, key string
			args      map[string]any
		}{
			{"search_discovery", "discoveries", map[string]any{"query": "a stale note", "scope": disc}},
			{"list_memory", "memories", map[string]any{"scope": disc}},
		} {
			structured, _ := callToolTextJSON(ctx, t, cs, call.tool, call.args)
			results, _ := structured[call.key].([]any)
			var got map[string]any
			for _, r := range results {
				if m, _ := r.(map[string]any); m["id"] == stale {
					got = m
				}
			}
			if got == nil {
				t.Fatalf("%s results %v do not hold %s", call.tool, structured, stale)
			}
			if got["stale_at"] != staleAt || got["stale_reason"] != store.StaleChanged {
				t.Fatalf("%s: stale_at=%v stale_reason=%v, want %s and changed", call.tool, got["stale_at"], got["stale_reason"], staleAt)
			}
		}
	})

	t.Run("Connect get of a stale record", func(t *testing.T) {
		api := &engramAPI{d: d}
		resp, err := api.GetMemory(a.conn, connect.NewRequest(&engramv1.GetMemoryRequest{Id: stale}))
		if err != nil {
			t.Fatalf("GetMemory: %v", err)
		}
		m := resp.Msg.GetMemory()
		if m.GetStaleAt().AsTime().Format(time.RFC3339) != staleAt || m.GetStaleReason() != store.StaleChanged {
			t.Fatalf("stale_at=%v stale_reason=%q, want %s and changed", m.GetStaleAt(), m.GetStaleReason(), staleAt)
		}
		var pin *engramv1.UrlPin
		for _, c := range m.GetCitations() {
			if c.GetRef() == ref {
				pin = c.GetUrlPin()
			}
		}
		if pin.GetEtag() != `"v2"` || pin.GetContentHash() != "h2" || !pin.GetCheckedAt().AsTime().Equal(checked) {
			t.Fatalf("url_pin %+v, want etag \"v2\", hash h2 and checked_at %v", pin, checked)
		}
	})

	t.Run("A record that was never stale", func(t *testing.T) {
		fresh := putNote(t, st, a.name, disc, ref, nil)
		ctx, cs := newMCPSession(t, d, a.name)
		structured, _ := callToolTextJSON(ctx, t, cs, "get_memory", map[string]any{"id": fresh})
		for _, k := range []string{"stale_at", "stale_reason"} {
			if v, ok := structured[k]; ok {
				t.Errorf("get_memory result carries %s = %v", k, v)
			}
		}
	})
}
