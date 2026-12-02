// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel/metric/noop"
)

// ofrepFake is an OFREP service that answers each flag with a set value and
// records the last request.
type ofrepFake struct {
	mu      sync.Mutex
	answers map[string]any
	meta    map[string]any // flag metadata of every answer
	variant string         // variant name of every answer; "remote" when empty
	details string         // when set, every answer is an error with these details
	auth    string
	context map[string]any
	srv     *httptest.Server
}

func newOFREPFake(t *testing.T, answers map[string]any) *ofrepFake {
	t.Helper()
	f := &ofrepFake{answers: answers}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.URL.Path, "/ofrep/v1/evaluate/flags/")
		var body struct {
			Context map[string]any `json:"context"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.auth, f.context = r.Header.Get("Authorization"), body.Context
		value, known := f.answers[key]
		meta, details, variant := f.meta, f.details, f.variant
		f.mu.Unlock()
		if details != "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"key": key, "errorCode": "INVALID_CONTEXT", "errorDetails": details})
			return
		}
		if !ok || !known {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"key": key, "errorCode": "FLAG_NOT_FOUND"})
			return
		}
		if variant == "" {
			variant = "remote"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"key": key, "value": value, "reason": "TARGETING_MATCH", "variant": variant, "metadata": meta})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *ofrepFake) set(key string, value any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers[key] = value
}

func (f *ofrepFake) last() (string, map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.auth, f.context
}

// newOFREPClient builds a client with the OFREP provider at url.
func newOFREPClient(t *testing.T, url, token string) *Client {
	t.Helper()
	c, err := New(context.Background(), testDecls, Options{Provider: ProviderOFREP, OFREPURL: url, OFREPToken: token, MeterProvider: noop.NewMeterProvider()})
	if err != nil {
		t.Fatalf("New(ofrep) = %v", err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	return c
}

// refusingURL returns the URL of a server that is already closed, so every
// connection is refused.
func refusingURL(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	return url
}

// TestOFREPProvider covers "The OFREP provider is opt-in" and our wiring of
// the provider: the URL, the bearer token, the context and the answer.
func TestOFREPProvider(t *testing.T) {
	t.Run("A run-time change through the service", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.behavior": true})
		c := newOFREPClient(t, fake.srv.URL, "")
		ec := Context{Owner: "a@example.com", Client: "cli"}
		if !c.Bool(t.Context(), exampleBehavior, ec) {
			t.Fatal("first answer: got off, want on")
		}
		fake.set("example.behavior", false)
		if c.Bool(t.Context(), exampleBehavior, ec) {
			t.Fatal("after the change: got on, want off from the same client")
		}
	})
	t.Run("The context reaches the service", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.behavior": true})
		c := newOFREPClient(t, fake.srv.URL, "s3cret")
		c.Bool(t.Context(), exampleBehavior, Context{Owner: "a@example.com", Client: ClientConsole, Scope: "repo:github.com/x/y"})
		auth, got := fake.last()
		if auth != "Bearer s3cret" {
			t.Errorf("Authorization = %q, want the bearer token", auth)
		}
		want := map[string]any{"targetingKey": "a@example.com", "client": "console", "scope": "repo:github.com/x/y"}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("context[%q] = %v, want %v (context %v)", k, got[k], v, got)
			}
		}
	})
	t.Run("no token sends no Authorization header", func(t *testing.T) {
		fake := newOFREPFake(t, map[string]any{"example.behavior": true})
		newOFREPClient(t, fake.srv.URL, "").Bool(t.Context(), exampleBehavior, Context{})
		if auth, _ := fake.last(); auth != "" {
			t.Errorf("Authorization = %q, want none", auth)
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
			t.Fatalf("got %q, want the declared default a", got)
		}
	})
}

// TestNewDoesNotWaitForService checks that New makes no call to the
// flag service, and a hanging service costs an evaluation about one second.
func TestNewDoesNotWaitForService(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(func() { close(release); srv.Close() })

	start := time.Now()
	c := newOFREPClient(t, srv.URL, "")
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("New took %v, want under 100ms", d)
	}
	start = time.Now()
	if c.Bool(t.Context(), exampleBehavior, Context{}) != true {
		t.Fatal("got off, want the declared default on")
	}
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Fatalf("evaluation took %v, want under 1.5s", d)
	}
}
