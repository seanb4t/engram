// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
)

// EnvKey is the configuration key that holds the targeting rules.
const EnvKey = "ENGRAM_FLAGS"

// FlagConfig is the configuration of one flag in ENGRAM_FLAGS.
type FlagConfig struct {
	// Default replaces the declared default variant when it is set.
	Default string `json:"default,omitempty"`
	// Rules are walked in order. The first rule that matches decides.
	Rules []Rule `json:"rules,omitempty"`
}

// Rule targets callers by owner, client and scope. Each list that a rule
// holds must contain the caller's value. A rule names one variant or a split.
type Rule struct {
	Owners  []string       `json:"owners,omitempty"`
	Clients []string       `json:"clients,omitempty"`
	Scopes  []string       `json:"scopes,omitempty"`
	Variant string         `json:"variant,omitempty"`
	Split   map[string]int `json:"split,omitempty"`
}

// ParseRules parses an ENGRAM_FLAGS value against decls. An empty string,
// only white space and {} each give no entry. Every error names EnvKey, and
// every error about one flag also names its key.
func ParseRules(raw string, decls []Decl) (map[string]FlagConfig, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return map[string]FlagConfig{}, nil
	}
	if !strings.HasPrefix(trimmed, "{") {
		return nil, fmt.Errorf("%s: must be a JSON object", EnvKey)
	}
	var entries map[string]json.RawMessage
	if err := decodeOne([]byte(trimmed), &entries, false); err != nil {
		return nil, fmt.Errorf("%s: %w", EnvKey, err)
	}
	byKey := make(map[string]Decl, len(decls))
	for _, d := range decls {
		byKey[d.Key] = d
	}
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(map[string]FlagConfig, len(entries))
	var errs []error
	for _, key := range keys {
		d, ok := byKey[key]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: flag %q is not declared", EnvKey, key))
			continue
		}
		var fc FlagConfig
		if err := decodeOne(entries[key], &fc, true); err != nil {
			errs = append(errs, fmt.Errorf("%s: flag %q: %w", EnvKey, key, err))
			continue
		}
		if err := checkFlagConfig(d, fc); err != nil {
			errs = append(errs, fmt.Errorf("%s: flag %q: %w", EnvKey, key, err))
			continue
		}
		out[key] = fc
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return out, nil
}

// RulesEmpty reports whether an ENGRAM_FLAGS value holds no flag entry: an
// empty string, only white space, or a JSON object with no key. Any other
// value, valid or not, null included, is an entry.
func RulesEmpty(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return true
	}
	if !strings.HasPrefix(trimmed, "{") {
		return false
	}
	var entries map[string]json.RawMessage
	return decodeOne([]byte(trimmed), &entries, false) == nil && len(entries) == 0
}

// decodeOne decodes exactly one JSON value from data into v. Trailing data is
// an error, because a json.Decoder alone stops after the first value.
func decodeOne(data []byte, v any, strict bool) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if strict {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(v); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("trailing data after the JSON value")
	}
	return nil
}

func checkFlagConfig(d Decl, fc FlagConfig) error {
	if fc.Default != "" {
		if _, ok := d.Variants[fc.Default]; !ok {
			return fmt.Errorf("default variant %q is not declared", fc.Default)
		}
	}
	for i, r := range fc.Rules {
		if err := checkRule(d, r); err != nil {
			return fmt.Errorf("rule %d: %w", i+1, err)
		}
	}
	return nil
}

func checkRule(d Decl, r Rule) error {
	lists := []struct {
		name string
		l    []string
	}{{"owners", r.Owners}, {"clients", r.Clients}, {"scopes", r.Scopes}}
	held := 0
	for _, list := range lists {
		name, l := list.name, list.l
		if l == nil {
			continue
		}
		if len(l) == 0 {
			return fmt.Errorf("the %s list is empty", name)
		}
		if slices.Contains(l, "") {
			return fmt.Errorf("the %s list holds an empty entry", name)
		}
		held++
	}
	if held == 0 {
		return errors.New("the rule holds no owners, clients or scopes list")
	}
	switch {
	case r.Variant != "" && r.Split != nil:
		return errors.New("the rule holds both a variant and a split")
	case r.Variant != "":
		if _, ok := d.Variants[r.Variant]; !ok {
			return fmt.Errorf("variant %q is not declared", r.Variant)
		}
	case r.Split != nil:
		sum := 0
		for name, w := range r.Split {
			if _, ok := d.Variants[name]; !ok {
				return fmt.Errorf("split variant %q is not declared", name)
			}
			if w < 0 || w > 100 {
				return fmt.Errorf("split weight of %q is outside 0 to 100", name)
			}
			sum += w
		}
		if sum != 100 {
			return fmt.Errorf("split weights sum to %d, not 100", sum)
		}
	default:
		return errors.New("the rule holds neither a variant nor a split")
	}
	return nil
}
