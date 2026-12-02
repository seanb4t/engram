// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
	"github.com/seanb4t/engram/gen/go/engram/v1/engramv1connect"
)

func TestDueConnectParity(t *testing.T) {
	env := newDueHarness(t)

	t.Run("Same due records on both lanes", func(t *testing.T) {
		e := env(t)
		e.put(e.owner, off(-time.Minute), nil)
		e.put(e.owner, nil, off(10*time.Hour), "handoff")
		e.put(e.owner, nil, off(-time.Hour))
		ctx, cs := newMCPSession(t, e.d, e.owner)
		structured, _ := callToolTextJSON(ctx, t, cs, "list_due", map[string]any{"scope": e.scope})
		records := structured["records"].([]any)
		mcpRows := make([]string, 0, len(records))
		for _, r := range records {
			m := r.(map[string]any)
			mcpRows = append(mcpRows, m["id"].(string)+" "+m["due_kind"].(string)+" "+m["due_at"].(string))
		}
		resp, err := (&engramAPI{d: e.d}).ListDue(parityConnectCtx(e.owner), connect.NewRequest(&engramv1.ListDueRequest{Scope: e.scope}))
		if err != nil {
			t.Fatalf("ListDue: %v", err)
		}
		connRows := make([]string, 0, len(resp.Msg.GetRecords()))
		for _, r := range resp.Msg.GetRecords() {
			connRows = append(connRows, r.GetMemory().GetId()+" "+r.GetDueKind()+" "+r.GetDueAt())
		}
		if len(mcpRows) != 3 || !slices.Equal(mcpRows, connRows) {
			t.Fatalf("lanes differ:\nmcp     %v\nconnect %v", mcpRows, connRows)
		}
	})

	t.Run("Cookie write without the CSRF token", func(t *testing.T) {
		e := env(t)
		m := e.put(e.owner, off(-time.Minute), nil)
		before := e.get(m.ID)
		mux := http.NewServeMux()
		if err := e.d.mountConnect(mux, csrfStubResolve, csrfTestVerify, nil); err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(mux)
		defer srv.Close()
		client := engramv1connect.NewEngramServiceClient(http.DefaultClient, srv.URL)
		err := doCSRFWrite(e.ctx, client.MarkDue, &engramv1.MarkDueRequest{Ids: []string{m.ID}, Action: "done"}, csrfHeaders{actor: e.owner})
		if connect.CodeOf(err) != connect.CodePermissionDenied {
			t.Fatalf("MarkDue without the token: code %v (%v), want PermissionDenied", connect.CodeOf(err), err)
		}
		if after := e.get(m.ID); !equalMemories(before, after) {
			t.Fatalf("a refused MarkDue changed the record:\nbefore %+v\nafter  %+v", before, after)
		}
	})
}
