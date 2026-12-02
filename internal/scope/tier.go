// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package scope

import "strings"

// The user tier sits above the repository spine. Each record family has one
// exact scope string with no tail; the record's owner, not the scope string,
// says whose user tier it is in.
const (
	User          = "user"
	RuleUser      = "rule:user"
	DiscoveryUser = "discovery:user"
)

// UserTierScopes lists the three user-tier scope strings.
var UserTierScopes = []string{User, RuleUser, DiscoveryUser}

// IsUserTier reports whether s is exactly one of the three user-tier scopes.
func IsUserTier(s string) bool {
	return s == User || s == RuleUser || s == DiscoveryUser
}

// UserTierTail reports whether s is a tailed user-tier form: it starts with
// "user:", "rule:user:" or "discovery:user:", the bare prefixes included. A
// write rejects such a scope, because the user tier takes no topic tail.
func UserTierTail(s string) bool {
	for _, t := range UserTierScopes {
		if strings.HasPrefix(s, t+":") {
			return true
		}
	}
	return false
}
