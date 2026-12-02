// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"strings"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// telemetryRig is a flag client on a manual metric reader, plus a tracer
// whose finished spans land in a recorder.
type telemetryRig struct {
	client   *Client
	reader   *sdkmetric.ManualReader
	recorder *tracetest.SpanRecorder
	tp       *sdktrace.TracerProvider
}

func newTelemetryRig(t *testing.T, opts Options) *telemetryRig {
	t.Helper()
	r := &telemetryRig{reader: sdkmetric.NewManualReader(), recorder: tracetest.NewSpanRecorder()}
	r.tp = sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(r.recorder))
	opts.MeterProvider = sdkmetric.NewMeterProvider(sdkmetric.WithReader(r.reader))
	c, err := New(context.Background(), testDecls, opts)
	if err != nil {
		t.Fatalf("New = %v", err)
	}
	r.client = c
	return r
}

// evaluate runs one evaluation of exampleBehavior inside a traced request.
func (r *telemetryRig) evaluate(t *testing.T, ec Context) {
	ctx, span := r.tp.Tracer("test").Start(t.Context(), "request")
	r.client.Bool(ctx, exampleBehavior, ec)
	span.End()
}

// evaluateMode runs one evaluation of exampleMode inside a traced request and
// returns its value.
func (r *telemetryRig) evaluateMode(t *testing.T, ec Context) string {
	ctx, span := r.tp.Tracer("test").Start(t.Context(), "request")
	defer span.End()
	return r.client.String(ctx, exampleMode, ec)
}

// sums returns each counter's total per metric name for one flag key, and
// every metric attribute value seen.
func (r *telemetryRig) sums(t *testing.T, key string) (map[string]int64, []string) {
	t.Helper()
	var rm metricdata.ResourceMetrics
	if err := r.reader.Collect(t.Context(), &rm); err != nil {
		t.Fatalf("Collect = %v", err)
	}
	totals := map[string]int64{}
	var values []string
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok {
				continue
			}
			for _, dp := range sum.DataPoints {
				for _, kv := range dp.Attributes.ToSlice() {
					values = append(values, kv.Value.String())
				}
				if v, _ := dp.Attributes.Value("feature_flag.key"); v.AsString() == key {
					totals[m.Name] += dp.Value
				}
			}
		}
	}
	return totals, values
}

// TestFlagTelemetry covers "Flag evaluations appear in telemetry", one
// subtest per scenario.
func TestFlagTelemetry(t *testing.T) {
	t.Run("A counted evaluation", func(t *testing.T) {
		r := newTelemetryRig(t, Options{})
		r.evaluate(t, Context{Owner: "a@example.com", Client: ClientCLI})
		totals, _ := r.sums(t, exampleBehavior.Key)
		for _, name := range []string{"feature_flag.evaluation_requests_total", "feature_flag.evaluation_success_total"} {
			if totals[name] != 1 {
				t.Errorf("%s = %d, want 1 (totals %v)", name, totals[name], totals)
			}
		}
		spans := r.recorder.Ended()
		if len(spans) != 1 || len(spans[0].Events()) != 1 || spans[0].Events()[0].Name != "feature_flag.evaluation" {
			t.Fatalf("want one span with one feature_flag.evaluation event, got %d spans", len(spans))
		}
	})
	t.Run("A failed evaluation is counted", func(t *testing.T) {
		r := newTelemetryRig(t, Options{Provider: ProviderOFREP, OFREPURL: refusingURL(t)})
		r.evaluate(t, Context{Owner: "a@example.com"})
		totals, _ := r.sums(t, exampleBehavior.Key)
		if totals["feature_flag.evaluation_error_total"] != 1 {
			t.Errorf("feature_flag.evaluation_error_total = %d, want 1 (totals %v)", totals["feature_flag.evaluation_error_total"], totals)
		}
	})
	t.Run("No owner in telemetry", func(t *testing.T) {
		r := newTelemetryRig(t, Options{Rules: `{"example.behavior":{"rules":[{"owners":["a@example.com"],"clients":["codex"],"scopes":["repo:github.com/x/y"],"variant":"off"}]}}`})
		ec := Context{Owner: "a@example.com", Client: "codex", Scope: "repo:github.com/x/y"}
		r.evaluate(t, ec)
		totals, values := r.sums(t, exampleBehavior.Key)
		if totals["feature_flag.evaluation_success_total"] != 1 {
			t.Fatalf("the rule did not run: totals %v", totals)
		}
		assertNoSecret(t, append(values, eventValues(r)...), ec)
	})
	t.Run("no owner from OFREP context metadata", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.behavior": false})
		fake.meta = map[string]any{"contextId": "a@example.com"}
		r := newTelemetryRig(t, Options{Provider: ProviderOFREP, OFREPURL: fake.srv.URL})
		ec := Context{Owner: "a@example.com", Client: "codex", Scope: "repo:github.com/x/y"}
		r.evaluate(t, ec)
		_, values := r.sums(t, exampleBehavior.Key)
		assertNoSecret(t, append(values, eventValues(r)...), ec)
	})
	t.Run("no owner from an OFREP error message", func(t *testing.T) {
		ec := Context{Owner: "a@example.com", Client: "codex", Scope: "repo:github.com/x/y"}
		fake := newOFREPFake(t, map[string]any{"example.behavior": false})
		fake.details = "bad context " + ec.Owner + " " + ec.Client + " " + ec.Scope
		r := newTelemetryRig(t, Options{Provider: ProviderOFREP, OFREPURL: fake.srv.URL})
		r.evaluate(t, ec)
		totals, values := r.sums(t, exampleBehavior.Key)
		if totals["feature_flag.evaluation_error_total"] != 1 {
			t.Fatalf("the service error was not counted: totals %v", totals)
		}
		assertNoSecret(t, append(values, eventValues(r)...), ec)
	})
	t.Run("no owner from an OFREP value, variant or metadata", func(t *testing.T) {
		ec := Context{Owner: "a@example.com", Client: "codex", Scope: "repo:github.com/x/y"}
		fake := newOFREPFake(t, map[string]any{"example.mode": ec.Owner})
		fake.variant = ec.Owner
		fake.meta = map[string]any{"flagSetId": ec.Owner, "version": ec.Scope}
		r := newTelemetryRig(t, Options{Provider: ProviderOFREP, OFREPURL: fake.srv.URL})
		if got := r.evaluateMode(t, ec); got != "a" {
			t.Fatalf("got %q, want the declared default a", got)
		}
		_, values := r.sums(t, exampleMode.Key)
		assertNoSecret(t, append(values, eventValues(r)...), ec)
	})
	t.Run("an undeclared value from the service is counted as an error", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.mode": "banana"})
		r := newTelemetryRig(t, Options{Provider: ProviderOFREP, OFREPURL: fake.srv.URL})
		r.evaluateMode(t, Context{Owner: "a@example.com"})
		totals, _ := r.sums(t, exampleMode.Key)
		if totals["feature_flag.evaluation_error_total"] != 1 || totals["feature_flag.evaluation_success_total"] != 0 {
			t.Fatalf("want one error and no success, got totals %v", totals)
		}
	})
	t.Run("a declared value from the service carries the declared variant name", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.mode": "b"})
		r := newTelemetryRig(t, Options{Provider: ProviderOFREP, OFREPURL: fake.srv.URL})
		if got := r.evaluateMode(t, Context{Owner: "a@example.com"}); got != "b" {
			t.Fatalf("got %q, want b", got)
		}
		_, values := r.sums(t, exampleMode.Key)
		for _, v := range append(values, eventValues(r)...) {
			if v == "remote" {
				t.Fatalf("telemetry holds the service variant name %q, want the declared name b", v)
			}
		}
	})
}

// eventValues returns every attribute value of every recorded span event.
func eventValues(r *telemetryRig) []string {
	var values []string
	for _, span := range r.recorder.Ended() {
		for _, ev := range span.Events() {
			for _, kv := range ev.Attributes {
				values = append(values, kv.Value.String())
			}
		}
	}
	return values
}

// assertNoSecret fails for each value that holds the owner, client or scope.
func assertNoSecret(t *testing.T, values []string, ec Context) {
	t.Helper()
	if len(values) == 0 {
		t.Fatal("no telemetry values recorded")
	}
	for _, v := range values {
		for _, secret := range []string{ec.Owner, ec.Client, ec.Scope} {
			if strings.Contains(v, secret) {
				t.Errorf("telemetry attribute %q holds %q", v, secret)
			}
		}
	}
}
