// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package authz

import (
	"testing"

	"pgregory.net/rapid"
)

// modelAllows is the memory contract's isolation rule: the owner reads and
// writes, another authenticated caller reads a shared record and nothing
// else, and an anonymous caller reaches only the ownerless bucket. A record
// in one of the three user-tier scopes is reachable by its owner alone, even
// when it is stored shared.
func modelAllows(principal, recordOwner, visibility, scope string, action Action) bool {
	switch scope {
	case "user", "rule:user", "discovery:user":
		return principal == recordOwner
	}
	if principal == "" {
		return recordOwner == ""
	}
	return principal == recordOwner || (action == ActionRead && visibility == "shared")
}

func TestPropertyAuthz(t *testing.T) {
	pdp := MustDefault()
	owners := []string{"", "alice", "bob"}
	actions := []Action{ActionRead, ActionWrite, ActionDelete, ActionShare, ActionSchedule, ActionArchive}
	rapid.Check(t, func(t *rapid.T) {
		principal := rapid.SampledFrom(owners).Draw(t, "principal")
		kind := rapid.SampledFrom([]string{"human", "agent"}).Draw(t, "kind")
		recordOwner := rapid.SampledFrom(owners).Draw(t, "record_owner")
		visibility := rapid.SampledFrom([]string{"private", "shared"}).Draw(t, "visibility")
		category := rapid.SampledFrom([]string{"decision", "gotcha", "rule", "discovery", "handoff"}).Draw(t, "category")
		scope := rapid.SampledFrom([]string{
			"", "repo:github.com/o/r", "rule:repo:github.com/o/r",
			"user", "rule:user", "discovery:user",
			"user:x", "rule:user:x", "discovery:user:x", "users",
		}).Draw(t, "scope")
		action := rapid.SampledFrom(actions).Draw(t, "action")

		got := pdp.DecideRecord(principal, kind, action, recordOwner, category, visibility, scope).Allow
		if want := modelAllows(principal, recordOwner, visibility, scope, action); got != want {
			t.Fatalf("DecideRecord(principal=%q, %s, owner=%q, %s, scope=%q) = %v, want %v",
				principal, action, recordOwner, visibility, scope, got, want)
		}
	})
}
