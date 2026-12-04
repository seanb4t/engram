// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/seanb4t/engram/internal/config"
	"github.com/seanb4t/engram/internal/scope"
	"github.com/seanb4t/engram/internal/store"
	"github.com/seanb4t/engram/internal/surfaces"
)

// The research-note list bounds. The store owns the list caps, because its
// read ceilings budget them.
const (
	maxDiscoveryQueries       = store.MaxDiscoveryQueries
	maxDiscoveryQueryBytes    = store.MaxDiscoveryQueryBytes
	maxDiscoveryProviders     = store.MaxDiscoveryProviders
	maxDiscoveryProviderBytes = store.MaxDiscoveryProviderBytes
	maxDiscoveryURLBytes      = 2048 // the url bound of fetch_source
)

// The four discovery kinds. source and negative are the research notes.
const (
	discoveryKindMap      = "map"
	discoveryKindFact     = "fact"
	discoveryKindSource   = "source"
	discoveryKindNegative = "negative"
)

func validDiscoveryKind(k string) bool {
	switch k {
	case discoveryKindMap, discoveryKindFact, discoveryKindSource, discoveryKindNegative:
		return true
	}
	return false
}

// isResearchNote reports whether kind is a research note: a note about a
// source, or a negative result. Each has the smaller content cap and the
// narrower scope rule.
func isResearchNote(kind string) bool {
	return kind == discoveryKindSource || kind == discoveryKindNegative
}

// negativeMaxTTL is ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL. Zero, as in a deps
// literal of a test, resolves to the registry default.
func (d *deps) negativeMaxTTL() time.Duration {
	return cmp.Or(d.discoveryNegativeMaxTTL, config.DefaultDiscoveryNegativeMaxTTL)
}

// noteMaxContentBytes is ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES. Zero
// resolves to the registry default.
func (d *deps) noteMaxContentBytes() int {
	return cmp.Or(d.discoveryNoteMaxContentBytes, config.DefaultDiscoveryNoteMaxContentBytes)
}

// discoveryContentCap is the content cap of a discovery of kind.
func (d *deps) discoveryContentCap(kind string) int {
	if isResearchNote(kind) {
		return d.noteMaxContentBytes()
	}
	return maxDiscoveryContentBytes
}

// declaredRuleErr raises the declared rule id through conditionalErrf.
func declaredRuleErr(class argClass, id string) error {
	rule, ok := surfaces.RuleByID(id)
	if !ok {
		panic(fmt.Sprintf("declaredRuleErr: rule %q is not declared", id))
	}
	return conditionalErrf(class, rule)
}

// dedupeStrings returns entries without repeats, in the order of first
// occurrence. It returns nil for an empty input.
func dedupeStrings(entries []string) []string {
	if len(entries) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(entries))
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if _, ok := seen[e]; ok {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	return out
}

// validateDiscoveryEntries checks each entry of a research-note list: none
// is empty and none is longer than maxBytes.
func validateDiscoveryEntries(field string, entries []string, maxBytes int) error {
	for i, e := range entries {
		if e == "" {
			return argErrf(classMalformed, HintFormat, field, "%s entry %d is empty", field, i)
		}
		if len(e) > maxBytes {
			return argErrf(classOutOfRange, HintTooLong, field, "%s entry %d too large: %d bytes (max %d)", field, i, len(e), maxBytes)
		}
	}
	return nil
}

// validateDiscoveryList checks the entries of a list and then its count.
// The caller removes duplicates first where the list drops them.
func validateDiscoveryList(field string, entries []string, maxN, maxBytes int) error {
	if err := validateDiscoveryEntries(field, entries, maxBytes); err != nil {
		return err
	}
	if len(entries) > maxN {
		return argErrf(classOutOfRange, HintTooMany, field, "too many %s: %d (max %d)", field, len(entries), maxN)
	}
	return nil
}

// validateResearchNoteScope enforces design D11: a research note is in the
// user tier or in one repository's discovery scope.
func validateResearchNoteScope(s string) error {
	if s == scope.DiscoveryUser {
		return nil
	}
	if tail, ok := strings.CutPrefix(s, "discovery:repo:"); ok && tail != "" {
		return nil
	}
	return argErrf(classMalformed, HintPrefix, "scope",
		"a source or negative discovery must be in %s or in discovery:repo:<repo>", scope.DiscoveryUser)
}

// parseDiscoveryNotAfter parses the optional expiry of store_discovery
// (design D5). A negative must carry one within the operator ceiling of
// now.
func (d *deps) parseDiscoveryNotAfter(kind, raw string, now time.Time) (*time.Time, error) {
	if raw == "" {
		if kind == discoveryKindNegative {
			return nil, declaredRuleErr(classMalformed, surfaces.RuleNegativeRequiresNotAfter)
		}
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, argErrf(classMalformed, HintFormat, "not_after", "not_after must be RFC3339")
	}
	if err := rejectNotFuture("not_after", t, now); err != nil {
		return nil, err
	}
	if kind == discoveryKindNegative {
		if ceiling := d.negativeMaxTTL(); t.After(now.Add(ceiling)) {
			return nil, argErrf(classOutOfRange, HintOutOfRange, "not_after",
				"not_after of a negative discovery must be within %s of now", ceiling)
		}
	}
	return &t, nil
}

// validateStoreDiscovery checks the arguments of store_discovery that need no
// clock and no store read. not_after and the supersedes targets are checked
// later. It returns the queries without duplicates.
func (d *deps) validateStoreDiscovery(a storeDiscoveryArgs) ([]string, error) {
	if a.Content == "" {
		return nil, argErrf(classMalformed, HintRequired, "content", "content is required")
	}
	if !validDiscoveryKind(a.Kind) {
		return nil, argErrf(classMalformed, HintEnum, "kind", "kind must be \"map\", \"fact\", \"source\" or \"negative\"")
	}
	if limit := d.discoveryContentCap(a.Kind); len(a.Content) > limit {
		return nil, argErrf(classOutOfRange, HintTooLong, "content", "content too large: %d bytes (max %d)", len(a.Content), limit)
	}
	if a.Scope == "" {
		return nil, argErrf(classMalformed, HintRequired, "scope", "scope is required")
	}
	if err := rejectUserTierTail(a.Scope); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(a.Scope, "discovery:") {
		return nil, argErrf(classMalformed, HintPrefix, "scope", "scope must be a discovery scope (start with \"discovery:\")")
	}
	if isResearchNote(a.Kind) {
		if err := validateResearchNoteScope(a.Scope); err != nil {
			return nil, err
		}
	}
	minCites := 1
	if a.Kind == discoveryKindNegative {
		minCites = 0
	}
	if err := validateCitations(a.Citations, minCites); err != nil {
		return nil, err
	}
	queries := dedupeStrings(a.Queries)
	if err := validateDiscoveryList("queries", queries, maxDiscoveryQueries, maxDiscoveryQueryBytes); err != nil {
		return nil, err
	}
	if len(a.Providers) > 0 && a.Kind != discoveryKindNegative {
		return nil, declaredRuleErr(classMalformed, surfaces.RuleProvidersNegativeOnly)
	}
	if err := validateDiscoveryList("providers", a.Providers, maxDiscoveryProviders, maxDiscoveryProviderBytes); err != nil {
		return nil, err
	}
	if a.Kind == discoveryKindNegative {
		if len(queries) == 0 {
			return nil, declaredRuleErr(classMalformed, surfaces.RuleNegativeRequiresQueries)
		}
		if len(a.Providers) == 0 {
			return nil, declaredRuleErr(classMalformed, surfaces.RuleNegativeRequiresProviders)
		}
	}
	if a.ID != "" && len(a.Supersedes) > 0 {
		return nil, declaredRuleErr(classMalformed, surfaces.RuleStoreDiscoveryIDOrSupersedes)
	}
	for _, s := range a.Supersedes {
		if s == "" {
			return nil, argErrf(classMalformed, HintRequired, "supersedes", "supersedes entries must not be empty")
		}
		if len(s) > maxSupersedeTargetBytes {
			return nil, argErrf(classOutOfRange, HintTooLong, "supersedes", "supersedes entry too large: %d bytes (max %d)", len(s), maxSupersedeTargetBytes)
		}
	}
	return queries, nil
}

// rejectNonDiscoveryTargets enforces the store_discovery side of design
// D9: every target of store_discovery's supersedes is a discovery. The
// targets are already resolved and owned, so naming them leaks nothing.
func rejectNonDiscoveryTargets(targets []resolvedSupersedeTarget) error {
	var bad []string
	for _, t := range targets {
		if t.Rec.Category != "discovery" {
			bad = append(bad, t.Input)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", declaredRuleErr(classPrecondition, surfaces.RuleStoreDiscoverySupersedesDiscoveryOnly), strings.Join(bad, ", "))
}

// rejectDiscoveryTargets enforces the supersede_memory side of design D9: a
// target set that holds a discovery is rejected, and the message names every
// discovery input.
func rejectDiscoveryTargets(targets []resolvedSupersedeTarget) error {
	var bad []string
	for _, t := range targets {
		if t.Rec.Category == "discovery" {
			bad = append(bad, t.Input)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", declaredRuleErr(classPrecondition, surfaces.RuleSupersedeMemoryNoDiscoveryTarget), strings.Join(bad, ", "))
}

// anyExternalTarget reports whether any resolved target has external
// origin, so the record that supersedes it takes the mark (design D4).
func anyExternalTarget(targets []resolvedSupersedeTarget) bool {
	for _, t := range targets {
		if t.Rec.Origin == store.OriginExternal {
			return true
		}
	}
	return false
}

// rejectExternalRuleCorrection refuses a rule that would supersede a target
// with external origin: the correcting record takes that origin, and a
// record with external origin never becomes a rule. supersede_memory and its
// validate_only preview both run it after the target-state stage.
func rejectExternalRuleCorrection(category string, targets []resolvedSupersedeTarget) error {
	if category == "rule" && anyExternalTarget(targets) {
		return errExternalOriginRule
	}
	return nil
}
