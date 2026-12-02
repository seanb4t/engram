// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/metric/noop"
)

// The test declarations of the scenarios in the feature-flags spec.
var (
	exampleBehavior = Bool(Decl{
		Key: "example.behavior", Description: "test flag",
		Variants: map[string]any{"on": true, "off": false}, Default: "on",
		Issue: 1108, RemoveWhen: "never: a test declaration",
	})
	exampleEnabled = Bool(Decl{
		Key: "example.enabled", Description: "test flag",
		Variants: map[string]any{"on": true, "off": false}, Default: "off",
		Issue: 1108, RemoveWhen: "never: a test declaration",
	})
	exampleMode = String(Decl{
		Key: "example.mode", Description: "test flag",
		Variants: map[string]any{"a": "a", "b": "b"}, Default: "a",
		Issue: 1108, RemoveWhen: "never: a test declaration",
	})
	testDecls = []Decl{exampleBehavior.Decl, exampleEnabled.Decl, exampleMode.Decl}
)

// newConfigClient builds a client with the configuration provider over
// testDecls and a no-op meter.
func newConfigClient(t testing.TB, rules string) *Client {
	t.Helper()
	c, err := New(context.Background(), testDecls, Options{Rules: rules, MeterProvider: noop.NewMeterProvider()})
	if err != nil {
		t.Fatalf("New(%q) = %v", rules, err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	return c
}

// variantOf names the variant of exampleBehavior that a bool value is.
func variantOf(v bool) string {
	if v {
		return "on"
	}
	return "off"
}
