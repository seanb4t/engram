// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel/metric/noop"
)

// TestEvaluate covers "An unconfigured flag resolves to its default variant"
// and "The configuration provider is the default".
func TestEvaluate(t *testing.T) {
	callers := []Context{
		{},
		{Owner: "a@example.com", Client: ClientCLI},
		{Owner: "b@example.com", Client: ClientConsole, Scope: "repo:github.com/x/y"},
		ServerContext(),
	}
	t.Run("Empty configuration", func(t *testing.T) {
		c := newConfigClient(t, "")
		for _, ec := range callers {
			if !c.Bool(t.Context(), exampleBehavior, ec) || c.Bool(t.Context(), exampleEnabled, ec) || c.String(t.Context(), exampleMode, ec) != "a" {
				t.Errorf("%+v: a flag did not resolve to its declared default", ec)
			}
		}
	})
	t.Run("A kill switch through configuration", func(t *testing.T) {
		// The configuration provider takes no URL, so New with an empty
		// provider name reaches no service.
		c, err := New(context.Background(), testDecls, Options{
			Rules: `{"example.behavior":{"default":"off"}}`, OFREPURL: refusingURL(t), MeterProvider: noop.NewMeterProvider(),
		})
		if err != nil {
			t.Fatalf("New = %v", err)
		}
		for _, ec := range callers {
			if c.Bool(t.Context(), exampleBehavior, ec) {
				t.Errorf("%+v: got on, want off", ec)
			}
		}
	})
}

// TestEvaluateFailure covers "A flag evaluation never fails a request": each
// failure returns the declared default.
func TestEvaluateFailure(t *testing.T) {
	t.Run("The flag service is down", func(t *testing.T) {
		c := newOFREPClient(t, refusingURL(t), "")
		if !c.Bool(t.Context(), exampleBehavior, Context{Owner: "a@example.com"}) {
			t.Fatal("got off, want the declared default on")
		}
	})
	t.Run("A wrong type from the service", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.enabled": "yes"})
		if newOFREPClient(t, fake.srv.URL, "").Bool(t.Context(), exampleEnabled, Context{}) {
			t.Fatal("got on, want the declared default off")
		}
	})
	t.Run("An undeclared value from the service", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.mode": "banana"})
		if got := newOFREPClient(t, fake.srv.URL, "").String(t.Context(), exampleMode, Context{}); got != "a" {
			t.Fatalf("got %q, want a", got)
		}
	})
	t.Run("Ready without the service", func(t *testing.T) {
		// New returns with the service down. The readiness gate has no flag
		// input, so this is the whole of the start's flag dependency.
		_ = newOFREPClient(t, refusingURL(t), "")
	})
	t.Run("a handle the client does not know", func(t *testing.T) {
		c := newConfigClient(t, "")
		unknown := String(Decl{Key: "example.other", Variants: map[string]any{"x": "x"}, Default: "x", Issue: 1, RemoveWhen: "test"})
		if got := c.String(t.Context(), unknown, Context{}); got != "x" {
			t.Fatalf("got %q, want x", got)
		}
	})
	t.Run("a nil client", func(t *testing.T) {
		var c *Client
		if !c.Bool(t.Context(), exampleBehavior, Context{}) {
			t.Fatal("got off, want the declared default on")
		}
		if err := c.Shutdown(t.Context()); err != nil {
			t.Fatalf("Shutdown = %v", err)
		}
	})
}
