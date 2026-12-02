// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package scope

import (
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestPropertyUserTierScope(t *testing.T) {
	prefixes := []string{"user:", "rule:user:", "discovery:user:"}
	rapid.Check(t, func(t *rapid.T) {
		head := rapid.SampledFrom([]string{
			"", "user", "rule:user", "discovery:user", "users", "username-service",
			"repo:", "rule:repo:", "rule:", "discovery:", "rule:users", "discovery:username",
		}).Draw(t, "head")
		sep := rapid.SampledFrom([]string{"", ":"}).Draw(t, "sep")
		tail := rapid.StringMatching(`[a-z0-9:/._-]{0,12}`).Draw(t, "tail")
		s := head + sep + tail

		wantTier := slices.Contains([]string{"user", "rule:user", "discovery:user"}, s)
		if got := IsUserTier(s); got != wantTier {
			t.Fatalf("IsUserTier(%q) = %v, want %v", s, got, wantTier)
		}
		wantTail := slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(s, p) })
		if got := UserTierTail(s); got != wantTail {
			t.Fatalf("UserTierTail(%q) = %v, want %v", s, got, wantTail)
		}
		if IsUserTier(s) && UserTierTail(s) {
			t.Fatalf("%q is both a user-tier scope and a tailed form", s)
		}
	})
	for _, p := range prefixes {
		if !UserTierTail(p) {
			t.Errorf("UserTierTail(%q) = false, want true for a bare prefix", p)
		}
	}
}
