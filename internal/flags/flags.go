// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package flags

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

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
	// provider, which telemetry.Setup installs.
	MeterProvider metric.MeterProvider
	// Logger receives a warning for a failed evaluation. Nil means
	// slog.Default.
	Logger *slog.Logger
}

// Client evaluates declared flags. Every evaluation returns a declared
// variant value of its flag, so a flag can never fail a request.
type Client struct {
	api      *openfeature.EvaluationAPI
	client   *openfeature.Client
	decls    map[string]Decl
	provider string
	failures *failureLog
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
		if !RulesEmpty(opts.Rules) {
			return nil, fmt.Errorf("%s and ENGRAM_FLAGS_PROVIDER=ofrep cannot be set together", EnvKey)
		}
		if opts.OFREPURL == "" {
			return nil, errors.New("ENGRAM_FLAGS_OFREP_URL is required with ENGRAM_FLAGS_PROVIDER=ofrep")
		}
		provider = newOFREPProvider(opts.OFREPURL, opts.OFREPToken)
	default:
		return nil, fmt.Errorf("ENGRAM_FLAGS_PROVIDER: %q is not config or ofrep", opts.Provider)
	}
	byKey := make(map[string]Decl, len(decls))
	for _, d := range decls {
		byKey[d.Key] = d
	}
	name := provider.Metadata().Name
	provider = declaredProvider{FeatureProvider: provider, decls: byKey}
	api := isolated.NewAPI()
	hooks, err := telemetryHooks(opts.MeterProvider)
	if err != nil {
		return nil, err
	}
	api.AddHooks(hooks...)
	if err := api.SetProviderAndWait(ctx, provider); err != nil {
		return nil, fmt.Errorf("flags: register provider: %w", err)
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{
		api: api, client: api.NewClient(), decls: byKey, provider: name,
		failures: &failureLog{logger: logger, last: map[string]time.Time{}},
	}, nil
}

// BoolFlag is the typed handle of a bool flag.
type BoolFlag struct{ Decl }

// StringFlag is the typed handle of a string flag.
type StringFlag struct{ Decl }

// Bool declares d as a bool flag. Add the Decl of the returned handle to
// Declared as well.
func Bool(d Decl) BoolFlag {
	d.Type = TypeBool
	return BoolFlag{d}
}

// String declares d as a string flag. Add the Decl of the returned handle to
// Declared as well.
func String(d Decl) StringFlag {
	d.Type = TypeString
	return StringFlag{d}
}

// Bool evaluates f. It returns the declared default on any provider error,
// on a flag the client does not know, on a nil client, and on a value that no
// variant of f holds. A known flag takes its default from the declaration
// that New validated, not from the handle.
func (c *Client) Bool(ctx context.Context, f BoolFlag, ec Context) bool {
	d := c.decl(f.Decl)
	def, _ := d.Variants[d.Default].(bool)
	if d.Key == "" {
		return def
	}
	r, err := c.client.BooleanValueDetails(ctx, f.Key, def, ec.evaluationContext())
	if err != nil {
		c.failures.warn(f.Key, c.provider, r.ErrorCode)
		return def
	}
	return r.Value
}

// String evaluates f, with the same fallbacks as Bool.
func (c *Client) String(ctx context.Context, f StringFlag, ec Context) string {
	d := c.decl(f.Decl)
	def, _ := d.Variants[d.Default].(string)
	if d.Key == "" {
		return def
	}
	r, err := c.client.StringValueDetails(ctx, f.Key, def, ec.evaluationContext())
	if err != nil {
		c.failures.warn(f.Key, c.provider, r.ErrorCode)
		return def
	}
	return r.Value
}

// decl returns the declaration that New validated for the key and type of h.
// For a nil client or a handle the client does not know, it returns h with an
// empty Key, so the caller returns the default of the handle.
func (c *Client) decl(h Decl) Decl {
	if c != nil {
		if known, ok := c.decls[h.Key]; ok && known.Type == h.Type {
			return known
		}
	}
	h.Key = ""
	return h
}

// failureInterval is the shortest time between two warnings for the same
// flag and error code.
const failureInterval = time.Minute

// failureLog writes one warning per flag and error code in each
// failureInterval. It logs the flag key, the provider and the error code
// only: never the evaluation context and never a provider message.
type failureLog struct {
	logger *slog.Logger
	mu     sync.Mutex
	last   map[string]time.Time
}

func (l *failureLog) warn(key, provider string, code openfeature.ErrorCode) {
	id := key + "\x00" + string(code)
	now := time.Now()
	l.mu.Lock()
	if t, ok := l.last[id]; ok && now.Sub(t) < failureInterval {
		l.mu.Unlock()
		return
	}
	l.last[id] = now
	l.mu.Unlock()
	l.logger.Warn("feature flag evaluation failed, so the declared default is used",
		"flag", key, "provider", provider, "error_code", string(code))
}

// Shutdown shuts the provider down. A nil client has nothing to shut down.
func (c *Client) Shutdown(ctx context.Context) error {
	if c == nil {
		return nil
	}
	return c.api.Shutdown(ctx)
}
