// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"

	"github.com/open-feature/go-sdk/openfeature"
)

// declaredProvider wraps a provider so that each resolution it returns holds
// only values that engram owns: a declared variant name and value of the
// flag, a known reason, no flag metadata, and an error with a fixed message.
// The hooks run after the provider, so a remote service cannot put its own
// text, such as an echo of the owner, into a metric or a span event. A value
// that no variant of the flag holds becomes a TYPE_MISMATCH error, so the
// client returns the declared default and the error counter counts it.
type declaredProvider struct {
	openfeature.FeatureProvider
	decls map[string]Decl
}

func (p declaredProvider) BooleanEvaluation(ctx context.Context, flag string, def bool, fc openfeature.FlattenedContext) openfeature.BoolResolutionDetail {
	return guardResolution(p.decls, flag, def, p.FeatureProvider.BooleanEvaluation(ctx, flag, def, fc))
}

func (p declaredProvider) StringEvaluation(ctx context.Context, flag string, def string, fc openfeature.FlattenedContext) openfeature.StringResolutionDetail {
	return guardResolution(p.decls, flag, def, p.FeatureProvider.StringEvaluation(ctx, flag, def, fc))
}

func guardResolution[T comparable](decls map[string]Decl, flag string, def T, r openfeature.GenericResolutionDetail[T]) openfeature.GenericResolutionDetail[T] {
	failed := func(code openfeature.ErrorCode) openfeature.GenericResolutionDetail[T] {
		return openfeature.GenericResolutionDetail[T]{Value: def, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
			ResolutionError: fixedError(code),
			Reason:          openfeature.ErrorReason,
		}}
	}
	if code := r.ResolutionDetail().ErrorCode; code != "" {
		return failed(code)
	}
	d, ok := decls[flag]
	if !ok {
		return failed(openfeature.FlagNotFoundCode)
	}
	name, ok := variantName(d, r.Variant, r.Value)
	if !ok {
		return failed(openfeature.TypeMismatchCode)
	}
	return openfeature.GenericResolutionDetail[T]{Value: r.Value, ProviderResolutionDetail: openfeature.ProviderResolutionDetail{
		Variant: name,
		Reason:  knownReason(r.Reason),
	}}
}

// variantName returns the declared variant that holds v. It prefers the
// variant the provider named, when that variant holds v.
func variantName(d Decl, named string, v any) (string, bool) {
	if dv, ok := d.Variants[named]; ok && dv == v {
		return named, true
	}
	for _, n := range variantNames(d) {
		if d.Variants[n] == v {
			return n, true
		}
	}
	return "", false
}

// knownReason keeps a reason of the OpenFeature specification and gives
// UNKNOWN for any other text.
func knownReason(r openfeature.Reason) openfeature.Reason {
	switch r {
	case openfeature.DefaultReason, openfeature.TargetingMatchReason, openfeature.SplitReason,
		openfeature.DisabledReason, openfeature.StaticReason, openfeature.CachedReason:
		return r
	}
	return openfeature.UnknownReason
}

// errorMessage is the only message of a flag resolution error. The code
// carries the cause, and a provider's own message never leaves this package.
const errorMessage = "flag evaluation failed"

// fixedError builds a resolution error with code and errorMessage.
func fixedError(code openfeature.ErrorCode) openfeature.ResolutionError {
	switch code {
	case openfeature.ProviderNotReadyCode:
		return openfeature.NewProviderNotReadyResolutionError(errorMessage)
	case openfeature.FlagNotFoundCode:
		return openfeature.NewFlagNotFoundResolutionError(errorMessage)
	case openfeature.ParseErrorCode:
		return openfeature.NewParseErrorResolutionError(errorMessage)
	case openfeature.TypeMismatchCode:
		return openfeature.NewTypeMismatchResolutionError(errorMessage)
	case openfeature.TargetingKeyMissingCode:
		return openfeature.NewTargetingKeyMissingResolutionError(errorMessage)
	case openfeature.InvalidContextCode:
		return openfeature.NewInvalidContextResolutionError(errorMessage)
	}
	return openfeature.NewGeneralResolutionError(errorMessage)
}
