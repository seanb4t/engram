// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/seanb4t/engram/internal/auth"
	"github.com/seanb4t/engram/internal/flags"
)

// flagContextMCP builds the flag evaluation context of an MCP request: the
// caller's owner, the lowercased MCP client name (or "unknown"), and the scope
// that the request names. A caller that does not resolve gets the empty owner,
// which no owner rule matches.
func flagContextMCP(ctx context.Context, req *mcp.CallToolRequest, scope string) flags.Context {
	client := flags.ClientUnknown
	if req != nil {
		if info := req.ClientInfo(); info != nil {
			if name := strings.ToLower(strings.TrimSpace(info.Name)); name != "" {
				client = name
			}
		}
	}
	var owner string
	if c, err := callerFromContext(ctx); err == nil {
		owner = c.Subj.Owner()
	}
	return flags.Context{Owner: owner, Client: client, Scope: scope}
}

// flagContextConnect builds the flag evaluation context of a Connect request.
// A cookie-lane caller counts as the console, and every bearer-lane caller as
// the CLI. Any other lane, for example with auth turned off, is unknown.
func flagContextConnect(ctx context.Context, scope string) flags.Context {
	client := flags.ClientUnknown
	switch laneFromConnectContext(ctx) {
	case auth.LaneCookie:
		client = flags.ClientConsole
	case auth.LaneBearer:
		client = flags.ClientCLI
	}
	var owner string
	if c, err := callerFromConnectContext(ctx); err == nil {
		owner = c.Subj.Owner()
	}
	return flags.Context{Owner: owner, Client: client, Scope: scope}
}

// WithFlags gives the handlers the feature-flag client. Without it every flag
// resolves to its declared default, because a nil *flags.Client does so.
func WithFlags(fc *flags.Client) RegisterOption {
	return func(d *deps) error {
		d.flags = fc
		return nil
	}
}
