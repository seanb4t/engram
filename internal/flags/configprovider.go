// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"hash/fnv"
	"slices"
	"sort"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// Evaluation context attribute names. The owner travels as the targeting key.
const (
	attrClient = "client"
	attrScope  = "scope"
)

// newConfigProvider builds the SDK in-memory provider from the declarations
// and the parsed ENGRAM_FLAGS rules. It holds no network client.
func newConfigProvider(decls []Decl, cfg map[string]FlagConfig) *memprovider.InMemoryProvider {
	flags := make(map[string]memprovider.InMemoryFlag, len(decls))
	for _, d := range decls {
		fc := cfg[d.Key]
		def := d.Default
		if fc.Default != "" {
			def = fc.Default
		}
		f := memprovider.InMemoryFlag{
			Key:            d.Key,
			State:          memprovider.Enabled,
			DefaultVariant: def,
			Variants:       d.Variants,
		}
		if len(fc.Rules) > 0 {
			eval := ruleEvaluator(d.Key, fc.Rules, def)
			f.ContextEvaluator = memprovider.ContextEvaluator(&eval)
		}
		flags[d.Key] = f
	}
	return memprovider.NewInMemoryProvider(flags)
}

type evaluatorFunc = func(memprovider.InMemoryFlag, openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail)

// ruleEvaluator walks the rules in order. InMemoryFlag.Resolve returns the
// evaluator's result as it is, so on no match it must return the value of the
// effective default itself.
func ruleEvaluator(key string, rules []Rule, def string) evaluatorFunc {
	return func(f memprovider.InMemoryFlag, fc openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
		c := contextFromFlat(fc)
		variant, reason := resolveRules(key, rules, c)
		if variant == "" {
			variant, reason = def, openfeature.DefaultReason
		}
		return f.Variants[variant], openfeature.ProviderResolutionDetail{Variant: variant, Reason: reason}
	}
}

// resolveRules returns the variant and reason of the first matching rule, or
// "" when no rule matches.
func resolveRules(key string, rules []Rule, c Context) (string, openfeature.Reason) {
	for _, r := range rules {
		if !r.matches(c) {
			continue
		}
		if r.Variant != "" {
			return r.Variant, openfeature.TargetingMatchReason
		}
		return splitVariant(key, c.Owner, r.Split), openfeature.SplitReason
	}
	return "", ""
}

func (r Rule) matches(c Context) bool {
	return listHolds(r.Owners, c.Owner) && listHolds(r.Clients, c.Client) && listHolds(r.Scopes, c.Scope)
}

// listHolds is true for an absent list. A present list must contain v, and
// an empty v (the anonymous owner, or no scope) never matches a present list.
func listHolds(list []string, v string) bool {
	if list == nil {
		return true
	}
	return v != "" && slices.Contains(list, v)
}

// bucket places an owner in 0..99 for one flag. It depends only on the flag
// key and the owner.
func bucket(key, owner string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(owner))
	return h.Sum64() % 100
}

// splitVariant walks the variants in sorted name order and returns the first
// whose running sum of weights exceeds the owner's bucket.
func splitVariant(key, owner string, split map[string]int) string {
	names := make([]string, 0, len(split))
	for name := range split {
		names = append(names, name)
	}
	sort.Strings(names)
	b := bucket(key, owner)
	var sum uint64
	for _, name := range names {
		sum += uint64(split[name])
		if b < sum {
			return name
		}
	}
	return "" // unreachable: the parse requires the weights to sum to 100
}

func contextFromFlat(fc openfeature.FlattenedContext) Context {
	str := func(k string) string {
		s, _ := fc[k].(string)
		return s
	}
	return Context{Owner: str(openfeature.TargetingKey), Client: str(attrClient), Scope: str(attrScope)}
}
