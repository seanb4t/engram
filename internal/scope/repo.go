// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package scope

import (
	"slices"
	"strings"
)

// RepoFamily names one of the four scope shapes of a repository. The order
// of the values is the order of the scopes in a move report.
type RepoFamily int

const (
	// RepoSpine is "repo:<id>".
	RepoSpine RepoFamily = iota + 1
	// RepoOverlay is "repo:<id>:ws:<workspace>".
	RepoOverlay
	// RepoRule is "rule:repo:<id>".
	RepoRule
	// RepoDiscovery is "discovery:repo:<id>".
	RepoDiscovery
)

const (
	repoSegment         = "repo"
	repoPrefix          = "repo:"
	repoRulePrefix      = "rule:repo:"
	repoDiscoveryPrefix = "discovery:repo:"
	overlayInfix        = ":ws:"
)

// RepoScope is a scope of one repository. ID is the repository id and holds
// no colon. Workspace is set for RepoOverlay only.
type RepoScope struct {
	Family    RepoFamily
	ID        string
	Workspace string
}

// String returns the scope text, or "" for an unknown family.
func (r RepoScope) String() string {
	switch r.Family {
	case RepoSpine:
		return repoPrefix + r.ID
	case RepoOverlay:
		return repoPrefix + r.ID + overlayInfix + r.Workspace
	case RepoRule:
		return repoRulePrefix + r.ID
	case RepoDiscovery:
		return repoDiscoveryPrefix + r.ID
	}
	return ""
}

// WithID returns the same shape for another repository id.
func (r RepoScope) WithID(id string) RepoScope {
	r.ID = id
	return r
}

// ParseRepoScope reads s as one of the four repository shapes. It returns
// false for every other scope: a user-tier or project scope, an empty id, an
// id with a colon, an empty workspace name, or a tail other than
// ":ws:<workspace>".
func ParseRepoScope(s string) (RepoScope, bool) {
	if id, ok := strings.CutPrefix(s, repoRulePrefix); ok {
		return wholeID(RepoRule, id)
	}
	if id, ok := strings.CutPrefix(s, repoDiscoveryPrefix); ok {
		return wholeID(RepoDiscovery, id)
	}
	rest, ok := strings.CutPrefix(s, repoPrefix)
	if !ok {
		return RepoScope{}, false
	}
	id, tail, tailed := strings.Cut(rest, ":")
	if id == "" {
		return RepoScope{}, false
	}
	if !tailed {
		return RepoScope{Family: RepoSpine, ID: id}, true
	}
	ws, ok := strings.CutPrefix(tail, overlayInfix[1:])
	if !ok || ws == "" {
		return RepoScope{}, false
	}
	return RepoScope{Family: RepoOverlay, ID: id, Workspace: ws}, true
}

// RepoID returns the repository id that s names: the segment after the first
// segment that is exactly "repo". lead is the text before that segment, ""
// for a spine or an overlay scope. It ignores a tail after the id, so it also
// reads a scope that ParseRepoScope refuses, such as "repo:<id>:other".
func RepoID(s string) (id, lead string, ok bool) {
	segments := strings.Split(s, ":")
	i := slices.Index(segments, repoSegment)
	if i < 0 || i+1 >= len(segments) || segments[i+1] == "" {
		return "", "", false
	}
	return segments[i+1], strings.Join(segments[:i], ":"), true
}

func wholeID(family RepoFamily, id string) (RepoScope, bool) {
	if id == "" || strings.Contains(id, ":") {
		return RepoScope{}, false
	}
	return RepoScope{Family: family, ID: id}, true
}
