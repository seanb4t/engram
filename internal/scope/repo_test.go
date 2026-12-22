// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package scope

import (
	"testing"

	"pgregory.net/rapid"
)

func TestPropertyRepoScopeRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		want := RepoScope{
			Family: rapid.SampledFrom([]RepoFamily{RepoSpine, RepoOverlay, RepoRule, RepoDiscovery}).Draw(t, "family"),
			ID:     rapid.StringMatching(`[A-Za-z0-9/._ -]{1,24}`).Draw(t, "id"),
		}
		if want.Family == RepoOverlay {
			want.Workspace = rapid.StringMatching(`[A-Za-z0-9/._: -]{1,16}`).Draw(t, "workspace")
		}
		got, ok := ParseRepoScope(want.String())
		if !ok || got != want {
			t.Fatalf("ParseRepoScope(%q) = %+v, %v, want %+v, true", want.String(), got, ok, want)
		}
	})
}

func TestParseRepoScope(t *testing.T) {
	parses := map[string]RepoScope{
		"repo:github.com/a/app":            {Family: RepoSpine, ID: "github.com/a/app"},
		"repo:app":                         {Family: RepoSpine, ID: "app"},
		"repo:github.com/a/app:ws:feature": {Family: RepoOverlay, ID: "github.com/a/app", Workspace: "feature"},
		"rule:repo:github.com/a/app":       {Family: RepoRule, ID: "github.com/a/app"},
		"discovery:repo:github.com/a/app":  {Family: RepoDiscovery, ID: "github.com/a/app"},
	}
	for s, want := range parses {
		got, ok := ParseRepoScope(s)
		if !ok || got != want {
			t.Errorf("ParseRepoScope(%q) = %+v, %v, want %+v, true", s, got, ok, want)
		}
	}
	for _, s := range []string{
		"", "user", "rule:user", "discovery:user", "project:app", "rule:project:app",
		"repo:", "repo:a:ws:", "repo:a:other:b", "repo:a:ws", "rule:repo:", "discovery:repo:",
		"rule:repo:a:ws:b", "discovery:repo:a:b",
	} {
		if got, ok := ParseRepoScope(s); ok {
			t.Errorf("ParseRepoScope(%q) = %+v, true, want false", s, got)
		}
	}
}
