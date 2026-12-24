// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	engramv1 "github.com/seanb4t/engram/gen/go/engram/v1"
)

func TestFetchHosts(t *testing.T) {
	run := func(t *testing.T, resp *engramv1.ListFetchHostsResponse, format string) (stdout, stderr string) {
		t.Helper()
		resetClientFlags(t)
		resetCommandFlagState(t, fetchHostsCmd)
		svc := &stubEngramService{listFetchHostsFn: func(context.Context, *engramv1.ListFetchHostsRequest) (*engramv1.ListFetchHostsResponse, error) {
			return resp, nil
		}}
		stdout, stderr, err := runClient(t, "fetch-hosts", "--output", format, "--server", startStubServer(t, svc))
		if err != nil {
			t.Fatal(err)
		}
		return stdout, stderr
	}
	decode := func(t *testing.T, stdout string) (enabled bool, hosts []string) {
		t.Helper()
		doc := decodeJSONDoc(t, stdout)
		if len(doc) != 2 || doc["hosts"] == nil {
			t.Fatalf("json = %s, want exactly enabled and hosts", stdout)
		}
		if err := json.Unmarshal(doc["enabled"], &enabled); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(doc["hosts"], &hosts); err != nil || hosts == nil {
			t.Fatalf("hosts = %s (%v), want a list", doc["hosts"], err)
		}
		return enabled, hosts
	}
	on := &engramv1.ListFetchHostsResponse{Enabled: true, Hosts: []string{"docs.rs", "pkg.go.dev"}}
	off := &engramv1.ListFetchHostsResponse{}

	t.Run("The list on the CLI", func(t *testing.T) {
		stdout, _ := run(t, on, "json")
		if enabled, hosts := decode(t, stdout); !enabled || !slices.Equal(hosts, []string{"docs.rs", "pkg.go.dev"}) {
			t.Fatalf("json = %s", stdout)
		}
	})
	t.Run("The CLI with the fetch off", func(t *testing.T) {
		stdout, _ := run(t, off, "json")
		if enabled, hosts := decode(t, stdout); enabled || len(hosts) != 0 {
			t.Fatalf("json = %s", stdout)
		}
	})
	t.Run("text output prints one host on each line", func(t *testing.T) {
		if stdout, _ := run(t, on, "text"); stdout != "docs.rs\npkg.go.dev\n" {
			t.Fatalf("stdout = %q", stdout)
		}
	})
	t.Run("text output with the fetch off", func(t *testing.T) {
		stdout, stderr := run(t, off, "text")
		if stdout != "" || strings.Count(stderr, "\n") != 1 || !strings.Contains(stderr, "fetch is off") {
			t.Fatalf("stdout=%q stderr=%q", stdout, stderr)
		}
	})
}
