// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"testing"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/seanb4t/engram/internal/auth"
	"github.com/seanb4t/engram/internal/flags"
	"go.opentelemetry.io/otel/metric/noop"
)

var laneFlag = flags.Bool(flags.Decl{
	Key: "example.behavior", Description: "test flag",
	Variants: map[string]any{"on": true, "off": false}, Default: "off",
	Issue: 1108, RemoveWhen: "never: a test declaration",
})

func newLaneFlagClient(t *testing.T, rules string) *flags.Client {
	t.Helper()
	c, err := flags.New(context.Background(), []flags.Decl{laneFlag.Decl}, flags.Options{Rules: rules, MeterProvider: noop.NewMeterProvider()})
	if err != nil {
		t.Fatalf("flags.New = %v", err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	return c
}

// mcpRequest is a real tool-call request whose _meta names the client.
func mcpRequest(clientName string) *mcp.CallToolRequest {
	params := &mcp.CallToolParamsRaw{Name: "search_memory"}
	if clientName != "" {
		params.Meta = mcp.Meta{mcp.MetaKeyClientInfo: &mcp.Implementation{Name: clientName, Version: "1"}}
	}
	return &mcp.CallToolRequest{Params: params}
}

// connectContext stamps a Connect lane and owner as the subject interceptor
// does.
func connectContext(lane auth.Lane, owner string) context.Context {
	ctx := withConnectTokenInfo(context.Background(), &mcpauth.TokenInfo{Extra: map[string]any{auth.OwnerClaimExtraKey: owner}})
	return withConnectLane(ctx, lane)
}

// TestFlagContextLanes covers "The evaluation context names the owner, the
// client and the scope", one subtest per scenario, through a real flag client.
func TestFlagContextLanes(t *testing.T) {
	t.Run("Client value per lane", func(t *testing.T) {
		fc := newLaneFlagClient(t, `{"example.behavior":{"rules":[{"clients":["console"],"variant":"on"}]}}`)
		cases := []struct {
			name string
			ec   flags.Context
			want bool
		}{
			{"console", flagContextConnect(connectContext(auth.LaneCookie, "a@example.com"), ""), true},
			{"cli", flagContextConnect(connectContext(auth.LaneBearer, "a@example.com"), ""), false},
			{"mcp", flagContextMCP(authedContext(t, "a@example.com"), mcpRequest("Claude-Code"), ""), false},
		}
		for _, tc := range cases {
			if got := fc.Bool(t.Context(), laneFlag, tc.ec); got != tc.want {
				t.Errorf("%s (%+v): got %v, want %v", tc.name, tc.ec, got, tc.want)
			}
		}
		if ec := flagContextMCP(authedContext(t, "a@example.com"), mcpRequest("Claude-Code"), ""); ec.Client != "claude-code" || ec.Owner != "a@example.com" {
			t.Errorf("mcp context = %+v, want the owner and the lowercased client name", ec)
		}
	})
	t.Run("An MCP client without a name", func(t *testing.T) {
		fc := newLaneFlagClient(t, `{"example.behavior":{"rules":[{"clients":["unknown"],"variant":"on"}]}}`)
		ec := flagContextMCP(authedContext(t, "a@example.com"), mcpRequest(""), "")
		if ec.Client != flags.ClientUnknown || !fc.Bool(t.Context(), laneFlag, ec) {
			t.Errorf("context %+v: want client unknown and the unknown rule to match", ec)
		}
	})
	t.Run("An anonymous caller", func(t *testing.T) {
		fc := newLaneFlagClient(t, `{"example.behavior":{"rules":[{"owners":["a@example.com"],"variant":"on"},{"clients":["claude-code"],"split":{"on":50,"off":50}}]}}`)
		ec := flagContextMCP(context.Background(), mcpRequest("claude-code"), "")
		if ec.Owner != "" {
			t.Fatalf("anonymous owner = %q, want empty", ec.Owner)
		}
		first := fc.Bool(t.Context(), laneFlag, ec)
		for range 20 {
			if got := fc.Bool(t.Context(), laneFlag, ec); got != first {
				t.Fatal("anonymous evaluations disagree")
			}
		}
		// The owner rule never matches: with it alone, the anonymous caller gets the default.
		only := newLaneFlagClient(t, `{"example.behavior":{"rules":[{"owners":["a@example.com"],"variant":"on"}]}}`)
		if only.Bool(t.Context(), laneFlag, ec) {
			t.Error("the owner rule matched an anonymous caller")
		}
	})
	t.Run("A request that names no scope", func(t *testing.T) {
		fc := newLaneFlagClient(t, `{"example.behavior":{"rules":[{"scopes":["repo:github.com/x/y"],"variant":"on"}]}}`)
		if fc.Bool(t.Context(), laneFlag, flagContextConnect(connectContext(auth.LaneCookie, "a@example.com"), "")) {
			t.Error("a scope rule matched a request with no scope")
		}
		if !fc.Bool(t.Context(), laneFlag, flagContextConnect(connectContext(auth.LaneCookie, "a@example.com"), "repo:github.com/x/y")) {
			t.Error("the scope rule did not match its scope")
		}
		if !fc.Bool(t.Context(), laneFlag, flagContextMCP(authedContext(t, "a@example.com"), mcpRequest("claude-code"), "repo:github.com/x/y")) {
			t.Error("the scope rule did not match an MCP request in its scope")
		}
	})
	t.Run("work that no request started", func(t *testing.T) {
		fc := newLaneFlagClient(t, `{"example.behavior":{"rules":[{"clients":["server"],"variant":"on"}]}}`)
		if !fc.Bool(t.Context(), laneFlag, flags.ServerContext()) {
			t.Error("the server rule did not match flags.ServerContext()")
		}
	})
}
