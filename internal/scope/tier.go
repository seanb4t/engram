// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package scope

import (
	"slices"
	"strings"
)

// The user tier sits above the repository spine. Each record family has one
// exact scope string with no tail; the record's owner, not the scope string,
// says whose user tier it is in.
const (
	User          = "user"
	RuleUser      = "rule:user"
	DiscoveryUser = "discovery:user"
)

// userTierScopes is the one list of the user-tier scope strings. It is an
// array, so no caller can change it.
var userTierScopes = [...]string{User, RuleUser, DiscoveryUser}

// UserTierScopes returns a new slice of the three user-tier scope strings.
func UserTierScopes() []string {
	return slices.Clone(userTierScopes[:])
}

// IsUserTier reports whether s is exactly one of the three user-tier scopes.
func IsUserTier(s string) bool {
	return slices.Contains(userTierScopes[:], s)
}

// UserTierTail reports whether s is a tailed user-tier form: it starts with
// "user:", "rule:user:" or "discovery:user:", the bare prefixes included. A
// write rejects such a scope, because the user tier takes no topic tail.
func UserTierTail(s string) bool {
	for _, t := range userTierScopes {
		if strings.HasPrefix(s, t+":") {
			return true
		}
	}
	return false
}
