// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"errors"
	"fmt"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/isolated"
	"go.opentelemetry.io/otel/metric"
)

// Provider names accepted by ENGRAM_FLAGS_PROVIDER.
const (
	ProviderConfig = "config"
	ProviderOFREP  = "ofrep"
)

// Client values of the evaluation context that do not come from an MCP
// client name.
const (
	ClientConsole = "console"
	ClientCLI     = "cli"
	ClientServer  = "server"
	ClientUnknown = "unknown"
)

// Context is the evaluation context of one evaluation. The owner is the
// targeting key. An empty owner is the anonymous bucket.
type Context struct {
	Owner  string
	Client string
	Scope  string
}

// ServerContext is the context of work that no request started.
func ServerContext() Context { return Context{Client: ClientServer} }

func (c Context) evaluationContext() openfeature.EvaluationContext {
	return openfeature.NewEvaluationContext(c.Owner, map[string]any{attrClient: c.Client, attrScope: c.Scope})
}

// Options selects and configures the provider. They come from the
// ENGRAM_FLAGS* configuration keys.
type Options struct {
	Rules      string // ENGRAM_FLAGS
	Provider   string // ENGRAM_FLAGS_PROVIDER; empty means config
	OFREPURL   string // ENGRAM_FLAGS_OFREP_URL
	OFREPToken string // ENGRAM_FLAGS_OFREP_TOKEN
	// MeterProvider receives the evaluation metrics. Nil means the global
	// provider, which telemetry.InitLayerMetrics sets up.
	MeterProvider metric.MeterProvider
}

// Client evaluates declared flags. Every evaluation returns a declared
// variant value of its flag, so a flag can never fail a request.
type Client struct {
	api    *openfeature.EvaluationAPI
	client *openfeature.Client
	decls  map[string]Decl
}

// New checks decls and opts, registers the provider on an isolated API with
// the telemetry hooks, and returns the client. Neither provider has an init
// step, so SetProviderAndWait returns at once and New makes no network call:
// the start never waits on a flag service. A future provider with an init
// step must move to the non-blocking SetProvider.
func New(ctx context.Context, decls []Decl, opts Options) (*Client, error) {
	if err := Validate(decls); err != nil {
		return nil, err
	}
	var provider openfeature.FeatureProvider
	switch opts.Provider {
	case "", ProviderConfig:
		cfg, err := ParseRules(opts.Rules, decls)
		if err != nil {
			return nil, err
		}
		provider = newConfigProvider(decls, cfg)
	case ProviderOFREP:
		cfg, err := ParseRules(opts.Rules, decls)
		if err != nil {
			return nil, err
		}
		if len(cfg) > 0 {
			return nil, fmt.Errorf("%s and ENGRAM_FLAGS_PROVIDER=ofrep cannot be set together", EnvKey)
		}
		if opts.OFREPURL == "" {
			return nil, errors.New("ENGRAM_FLAGS_OFREP_URL is required with ENGRAM_FLAGS_PROVIDER=ofrep")
		}
		provider = newOFREPProvider(opts.OFREPURL, opts.OFREPToken)
	default:
		return nil, fmt.Errorf("ENGRAM_FLAGS_PROVIDER: %q is not config or ofrep", opts.Provider)
	}
	api := isolated.NewAPI()
	hooks, err := telemetryHooks(opts.MeterProvider)
	if err != nil {
		return nil, err
	}
	api.AddHooks(hooks...)
	if err := api.SetProviderAndWait(ctx, provider); err != nil {
		return nil, fmt.Errorf("flags: register provider: %w", err)
	}
	byKey := make(map[string]Decl, len(decls))
	for _, d := range decls {
		byKey[d.Key] = d
	}
	return &Client{api: api, client: api.NewClient(), decls: byKey}, nil
}

// BoolFlag is the typed handle of a bool flag.
type BoolFlag struct{ Decl }

// StringFlag is the typed handle of a string flag.
type StringFlag struct{ Decl }

// Bool declares d as a bool flag. Add d to Declared as well.
func Bool(d Decl) BoolFlag {
	d.Type = TypeBool
	return BoolFlag{d}
}

// String declares d as a string flag. Add d to Declared as well.
func String(d Decl) StringFlag {
	d.Type = TypeString
	return StringFlag{d}
}

// Bool evaluates f. It returns the declared default on any provider error,
// on a flag the client does not know, on a nil client, and on a value that no
// variant of f holds.
func (c *Client) Bool(ctx context.Context, f BoolFlag, ec Context) bool {
	def, _ := f.Variants[f.Default].(bool)
	if !c.knows(f.Decl) {
		return def
	}
	v, _ := c.client.BooleanValue(ctx, f.Key, def, ec.evaluationContext())
	if !declaredValue(f.Decl, v) {
		return def
	}
	return v
}

// String evaluates f, with the same fallbacks as Bool.
func (c *Client) String(ctx context.Context, f StringFlag, ec Context) string {
	def, _ := f.Variants[f.Default].(string)
	if !c.knows(f.Decl) {
		return def
	}
	v, _ := c.client.StringValue(ctx, f.Key, def, ec.evaluationContext())
	if !declaredValue(f.Decl, v) {
		return def
	}
	return v
}

func (c *Client) knows(d Decl) bool {
	if c == nil {
		return false
	}
	known, ok := c.decls[d.Key]
	return ok && known.Type == d.Type
}

// Shutdown shuts the provider down. A nil client has nothing to shut down.
func (c *Client) Shutdown(ctx context.Context) error {
	if c == nil {
		return nil
	}
	return c.api.Shutdown(ctx)
}
