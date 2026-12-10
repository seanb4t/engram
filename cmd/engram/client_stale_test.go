// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

// TestClientStale covers the requirement "Client verbs show the stale
// state".
func TestClientStale(t *testing.T) {
	staleAt := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	stale := func(m *engramv1.Memory) *engramv1.Memory {
		m.StaleAt, m.StaleReason = timestamppb.New(staleAt), "changed"
		return m
	}

	t.Run("Stale discovery in text output", func(t *testing.T) {
		resetClientFlags(t)
		resetCommandFlagState(t, searchDiscoveryCmd)
		svc := &stubEngramService{
			searchDiscFn: func(context.Context, *engramv1.SearchDiscoveriesRequest) (*engramv1.SearchDiscoveriesResponse, error) {
				return &engramv1.SearchDiscoveriesResponse{Discoveries: []*engramv1.Memory{
					stale(&engramv1.Memory{ShortId: "DISC000001", Kind: "source", Score: 0.9}),
				}}, nil
			},
		}
		url := startStubServer(t, svc)
		stdout, _, err := runClient(t, "search-discovery", "--server", url, "--query", "net/http timeouts", "--scope", "discovery:repo:x", "--output", "text")
		if err != nil {
			t.Fatalf("search-discovery: %v", err)
		}
		for _, want := range []string{"state=stale", "stale_reason=changed"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("stdout = %q, want it to contain %q", stdout, want)
			}
		}
	})

	t.Run("Stale discovery in JSON output", func(t *testing.T) {
		resetClientFlags(t)
		resetCommandFlagState(t, getCmd)
		svc := &stubEngramService{
			getFn: func(context.Context, *engramv1.GetMemoryRequest) (*engramv1.GetMemoryResponse, error) {
				return &engramv1.GetMemoryResponse{Memory: stale(&engramv1.Memory{ShortId: "DISC000001", Kind: "source"})}, nil
			},
		}
		url := startStubServer(t, svc)
		stdout, _, err := runClient(t, "get", "DISC000001", "--server", url, "--output", "json")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		var doc struct {
			StaleAt     string `json:"stale_at"`
			StaleReason string `json:"stale_reason"`
		}
		if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
			t.Fatalf("decode %q: %v", stdout, err)
		}
		if doc.StaleAt != staleAt.Format(time.RFC3339) || doc.StaleReason != "changed" {
			t.Fatalf("stale_at=%q stale_reason=%q, want %s and changed", doc.StaleAt, doc.StaleReason, staleAt.Format(time.RFC3339))
		}
	})

	t.Run("Expired and stale in the state column", func(t *testing.T) {
		resetClientFlags(t)
		resetCommandFlagState(t, listCmd)
		svc := &stubEngramService{
			listFn: func(_ context.Context, req *engramv1.ListMemoriesRequest) (*engramv1.ListMemoriesResponse, error) {
				if !req.GetIncludeScheduled() {
					t.Errorf("request %+v, want include_scheduled", req)
				}
				return &engramv1.ListMemoriesResponse{Memories: []*engramv1.Memory{
					stale(&engramv1.Memory{ShortId: "AAAA111111", Scope: "repo:x", NotAfter: timestamppb.New(time.Now().Add(-time.Hour))}),
				}}, nil
			},
		}
		url := startStubServer(t, svc)
		stdout, _, err := runClient(t, "list", "--server", url, "--scope", "repo:x", "--include-scheduled", "--output", "text")
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if !regexp.MustCompile(`AAAA111111\s+repo:x\s+\S*\s*expired,stale\s`).MatchString(stdout) {
			t.Fatalf("stdout = %q, want the state cell expired,stale", stdout)
		}
	})
}
