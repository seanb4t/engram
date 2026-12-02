// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"fmt"

	otelhook "github.com/open-feature/go-sdk-contrib/hooks/open-telemetry/pkg"
	"github.com/open-feature/go-sdk/openfeature"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
)

// telemetryHooks returns the contrib metrics hook and the contrib traces hook
// behind redactingTracesHook. The metrics hook reads no evaluation context. A
// nil mp means the global meter provider.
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

// redactingTracesHook keeps the owner, the client and the scope out of the
// span event. The contrib traces hook sets feature_flag.context.id from the
// targeting key, which is the owner, so this hook hands it an empty
// evaluation context. declaredProvider already limits the variant, the value,
// the reason, the metadata and the error message to values that engram owns.
type redactingTracesHook struct {
	openfeature.UnimplementedHook
	inner openfeature.Hook
}

func (h redactingTracesHook) Finally(ctx context.Context, hc openfeature.HookContext, details openfeature.InterfaceEvaluationDetails, hints openfeature.HookHints) {
	hc = openfeature.NewHookContext(hc.FlagKey(), hc.FlagType(), hc.DefaultValue(), hc.ClientMetadata(), hc.ProviderMetadata(), openfeature.EvaluationContext{})
	h.inner.Finally(ctx, hc, details, hints)
}
