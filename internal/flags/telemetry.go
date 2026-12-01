// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"fmt"
	"maps"

	otelhook "github.com/open-feature/go-sdk-contrib/hooks/open-telemetry/pkg"
	"github.com/open-feature/go-sdk/openfeature"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

// telemetryHooks returns the contrib metrics hook and the contrib traces hook
// behind redactingTracesHook. A nil mp means the global meter provider.
func telemetryHooks(mp metric.MeterProvider) ([]openfeature.Hook, error) {
	if mp == nil {
		mp = otel.GetMeterProvider()
	}
	metrics, err := otelhook.NewMetricsHookForProvider(mp)
	if err != nil {
		return nil, fmt.Errorf("flags: metrics hook: %w", err)
	}
	return []openfeature.Hook{metrics, redactingTracesHook{inner: otelhook.NewTracesHook()}}, nil
}

// flagMetaContextID is the flag metadata key that the contrib traces hook
// prefers over the targeting key for feature_flag.context.id.
const flagMetaContextID = "contextId"

// redactingTracesHook keeps the owner out of the span event. In v0.3.8 the
// contrib traces hook sets feature_flag.context.id from the targeting key,
// which is the owner, or from the contextId flag metadata that an OFREP
// service can send. This hook hands it an empty evaluation context and
// metadata without contextId. The client and scope attributes travel only in
// the evaluation context, so they are dropped too.
type redactingTracesHook struct {
	openfeature.UnimplementedHook
	inner openfeature.Hook
}

func (h redactingTracesHook) Finally(ctx context.Context, hc openfeature.HookContext, details openfeature.InterfaceEvaluationDetails, hints openfeature.HookHints) {
	hc = openfeature.NewHookContext(hc.FlagKey(), hc.FlagType(), hc.DefaultValue(), hc.ClientMetadata(), hc.ProviderMetadata(), openfeature.EvaluationContext{})
	if _, ok := details.FlagMetadata[flagMetaContextID]; ok {
		details.FlagMetadata = maps.Clone(details.FlagMetadata)
		delete(details.FlagMetadata, flagMetaContextID)
	}
	h.inner.Finally(ctx, hc, details, hints)
}
