// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

// Package config loads engram's configuration. It is env-first (the ENGRAM_
// prefix) with CLI-flag overrides, realized as koanf layers: registry defaults,
// then the ENGRAM_ env layer, then a changed-flags overlay. No viper, no config
// file. The field registry (registry.go) is the single source of truth.
package config

import (
	"fmt"
	"strings"

	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/v2"
	flag "github.com/spf13/pflag"
)

// Config is engram's fully-resolved configuration. Values are kept as strings
// where the consumer already validates them (e.g. embed.dim is parsed by the
// store with a fail-fast error), so unmarshal never silently coerces.
type Config struct {
	Server      ServerConfig      `koanf:"server"`
	Qdrant      QdrantConfig      `koanf:"qdrant"`
	Embed       EmbedConfig       `koanf:"embed"`
	Memory      MemoryConfig      `koanf:"memory"`
	Summarize   SummarizeConfig   `koanf:"summarize"`
	OpenAI      OpenAIConfig      `koanf:"openai"`
	Decisions   DecisionsConfig   `koanf:"decisions"`
	Fetch       FetchConfig       `koanf:"fetch"`
	Egress      EgressConfig      `koanf:"egress"`
	Search      SearchConfig      `koanf:"search"`
	Flags       FlagsConfig       `koanf:"flags"`
	Worker      WorkerConfig      `koanf:"worker"`
	Due         DueConfig         `koanf:"due"`
	Revalidate  RevalidateConfig  `koanf:"revalidate"`
	Discovery   DiscoveryConfig   `koanf:"discovery"`
	OIDC        OIDCConfig        `koanf:"oidc"`
	ServiceAuth ServiceAuthConfig `koanf:"service_auth"`
	UI          UIConfig          `koanf:"ui"`
	Connect     ConnectConfig     `koanf:"connect"`
	Log         LogConfig         `koanf:"log"`
	Usage       UsageConfig       `koanf:"usage"`
	Client      ClientConfig      `koanf:"client"`
	Prime       PrimeConfig       `koanf:"prime"`
	Setup       SetupConfig       `koanf:"setup"`
}

// ServerConfig is engram's HTTP-listener surface: where the process binds
// (one listener, or two with MCPListenAddr), the route the MCP transport
// mounts under, and how the public resource URL a client reaches that
// endpoint on is pinned or bounded.
type ServerConfig struct {
	ListenAddr string `koanf:"listen_addr"`
	// MCPListenAddr is an optional second listen address that serves only
	// the MCP transport and the protected-resource metadata paths. Empty
	// (default) opens no second listener.
	MCPListenAddr string `koanf:"mcp_listen_addr"`
	MCPPath       string `koanf:"mcp_path"`
	// MCPResourceURL (GH-526, D-03/D-04) is the public URL a client reaches
	// the MCP endpoint on -- a deployment-topology value set once behind a
	// gateway, env-only, with no --flag. When set, it becomes the RFC 9728
	// `resource` field verbatim (cmd/engram/wellknown.go) and no request
	// header can override it. Empty (default) means the value is derived
	// per request from the forwarded/Host headers and the MCP path.
	MCPResourceURL string `koanf:"mcp_resource_url"`
	// MCPResourceOrigins is the comma-separated list of scheme://host[:port]
	// origins the derived mode may name (cmd/engram/wellknown.go). Empty
	// leaves the derived mode unbounded. Exclusive with MCPResourceURL.
	MCPResourceOrigins string `koanf:"mcp_resource_origins"`
}

// QdrantConfig points engram at its vector backend: the gRPC endpoint to dial
// and the collection memories are stored in.
type QdrantConfig struct {
	Addr       string `koanf:"addr"`
	Collection string `koanf:"collection"`
	// Quantization is the memory collection's vector quantization mode
	// (ENGRAM_QDRANT_QUANTIZATION, default "int8"): "int8", "off" (actively
	// removes quantization), or "unmanaged" (never touched). Only `engram
	// serve` reconciles it; CLI verbs leave an existing collection's
	// quantization alone whatever this holds.
	Quantization string `koanf:"quantization"`
	// SchemaTimeout bounds startup schema provisioning — the quantization
	// reconcile plus every payload index build — separately from the 15 s
	// connect-and-create budget (ENGRAM_QDRANT_SCHEMA_TIMEOUT, default "2m";
	// always positive).
	SchemaTimeout string `koanf:"schema_timeout"`
	// StartupTimeout bounds the total time `engram serve` spends retrying
	// the connect-and-create step while Qdrant is unavailable
	// (ENGRAM_QDRANT_STARTUP_TIMEOUT, default "60s"; always positive).
	StartupTimeout string `koanf:"startup_timeout"`
}

// EmbedConfig selects the embedding model and the vector dimension the memory
// collection must be created at to match its output.
type EmbedConfig struct {
	Model string `koanf:"model"`
	Dim   string `koanf:"dim"`
	// QueryInstruction is prepended to search-query embeddings for
	// instruction-tuned asymmetric models (e.g. Qwen3-Embedding). Empty (default)
	// keeps queries raw. Documents are never wrapped, so setting this needs no
	// reindex.
	QueryInstruction string `koanf:"query_instruction"`
	// QueryParams / DocumentParams are JSON objects (as raw strings) merged into
	// the /v1/embeddings request body for query vs document embeds respectively —
	// e.g. {"input_type":"search_query"}. Empty = none. Parsed/validated in
	// Config.Validate() and again in the embedder builder (cf. Dim), never
	// coerced by the koanf unmarshal.
	QueryParams    string `koanf:"query_params"`
	DocumentParams string `koanf:"document_params"`
	// DocumentInstruction is the document-side mirror of QueryInstruction: a text
	// prefix/template applied to documents at store + reindex (empty = raw).
	DocumentInstruction string `koanf:"document_instruction"`
	// Timeout is the per-request embed HTTP client timeout (ENGRAM_EMBED_TIMEOUT,
	// default "30s"); a non-positive value resolves to the MaxTimeout ceiling
	// below (ENGRAM_EMBED_MAX_TIMEOUT, default "10m") rather than to unbounded
	// (07-bounded-provider-responses D-07). Validated unconditionally in
	// Config.Validate — the embedder is always active, unlike Summarize.Timeout
	// which is gated on Summarize.Model.
	Timeout string `koanf:"timeout"`
	// DrainBytes bounds the post-response body drain by bytes
	// (ENGRAM_EMBED_DRAIN_BYTES, default "262144" — 256 KiB). Zero is a
	// deliberately supported operator setting: it skips the drain entirely,
	// closing the connection immediately rather than reusing it. A negative
	// value fails Config.Validate (07-bounded-provider-responses D-04, D-05).
	DrainBytes string `koanf:"drain_bytes"`
	// DrainTimeout bounds the same post-response body drain by time
	// (ENGRAM_EMBED_DRAIN_TIMEOUT, default "2s"). Zero skips the drain
	// entirely, the same as DrainBytes above; a negative value fails
	// Config.Validate (07-bounded-provider-responses D-04, D-05).
	DrainTimeout string `koanf:"drain_timeout"`
	// MaxTimeout is the ceiling a non-positive Timeout above resolves to
	// (ENGRAM_EMBED_MAX_TIMEOUT, default "10m"). A non-positive value always
	// fails Config.Validate — there is deliberately no way to express an
	// unbounded request (07-bounded-provider-responses D-07, D-08). Known
	// limitation, recorded rather than hidden: a large enough ceiling is
	// effectively unbounded, so this knob is a speed bump that forces an
	// operator to write a number they can see, not a hard guarantee.
	MaxTimeout string `koanf:"max_timeout"`
}

// MemoryConfig bounds the ordinary store_memory/update_memory `summary`,
// `content` and `tags` fields (04-diagnosability D-06a/D-18; 03-shared-
// bounded-read-mechanism D-01/D-09/D-10): issue #360's misattributed
// "missing properties: [\"content\"]" traces to an oversized `summary`
// decoding in a way that made `content` read as absent, and there was no
// bound on a memory summary to reject it deterministically — only
// maxRuleSummaryBytes (rules.go), which governs RULE summaries alone and is
// untouched by this key. Sean approved this bound on the explicit condition
// that it be koanf-configurable rather than a compile-time constant.
type MemoryConfig struct {
	// MaxSummaryBytes caps storeArgs.Summary / updateArgs.Summary (default
	// "512"). "0" disables the bound entirely — the same convention
	// embed.timeout/summarize.max_tokens already use for their own escape
	// hatches (validate.go).
	MaxSummaryBytes string `koanf:"max_summary_bytes"`
	// MaxContentBytes caps storeArgs.Content on every memory create path
	// (default "65536" — 64 KiB, D-01). UNLIKE MaxSummaryBytes above, this
	// bound is ALWAYS enforced: "0" and negative values fail
	// Config.Validate rather than being honored as "disabled" (D-09),
	// because the read-side per-record ceiling (plan 03-02) is derived from
	// this cap.
	MaxContentBytes string `koanf:"max_content_bytes"`
	// MaxTags caps the NUMBER of storeArgs.Tags entries on every memory
	// create path (default "128", D-10). Same D-09 always-enforced
	// divergence as MaxContentBytes.
	MaxTags string `koanf:"max_tags"`
	// MaxTagBytes caps the byte length of a SINGLE storeArgs.Tags entry
	// (default "128", D-10). Same D-09 always-enforced divergence as
	// MaxContentBytes.
	MaxTagBytes string `koanf:"max_tag_bytes"`
}

// SummarizeConfig selects the recall-summary model and the character cap shared
// by the summarizer and recall truncation. Empty Model disables auto-summary
// (presence-enables, like OIDC issuer); MaxChars defaults to "280".
//
// MaxTokens is the chat-completion generation ceiling (default "1024"). It is
// deliberately decoupled from MaxChars: the visible summary is already hard-
// capped at MaxChars runes, so this ceiling only bounds the model's token
// budget. Reasoning models spend tokens on hidden reasoning before emitting an
// answer, so a tight ceiling starves them into an empty response; a generous
// one is free for non-reasoning models (they stop at EOS well below it). "0"
// omits the cap entirely (gateway default). Timeout is the per-request HTTP
// client timeout (default "30s"); a non-positive value resolves to the
// MaxTimeout ceiling (ENGRAM_SUMMARY_MAX_TIMEOUT, default "10m") rather than
// to unbounded (07-bounded-provider-responses D-07). Neither Timeout nor
// MaxTimeout is the same as the summarize-missing command's --timeout, which
// bounds the whole sweep.
type SummarizeConfig struct {
	Model     string `koanf:"model"`
	MaxChars  string `koanf:"max_chars"`
	MaxTokens string `koanf:"max_tokens"`
	Timeout   string `koanf:"timeout"`
	// OnWrite enables the async-on-write summary worker (default "false"),
	// parsed with strconv.ParseBool at point of use. Runtime enablement is an
	// AND-gate with Model being non-empty (D-01), decided in buildDepsFromEnv.
	OnWrite string `koanf:"on_write"`
	// Workers is the async summary worker pool size (default "2").
	Workers string `koanf:"workers"`
	// QueueSize is the async summary enqueue channel bound (default "256").
	QueueSize string `koanf:"queue_size"`
	// DrainBytes bounds the post-response body drain by bytes
	// (ENGRAM_SUMMARY_DRAIN_BYTES, default "262144" — 256 KiB), gated on
	// Model being non-empty like Timeout above. Zero is a deliberately
	// supported operator setting: it skips the drain entirely, closing the
	// connection immediately rather than reusing it. A negative value fails
	// Config.Validate (07-bounded-provider-responses D-04, D-05).
	DrainBytes string `koanf:"drain_bytes"`
	// DrainTimeout bounds the same post-response body drain by time
	// (ENGRAM_SUMMARY_DRAIN_TIMEOUT, default "2s"). Zero skips the drain
	// entirely, the same as DrainBytes above; a negative value fails
	// Config.Validate (07-bounded-provider-responses D-04, D-05).
	DrainTimeout string `koanf:"drain_timeout"`
	// MaxTimeout is the ceiling a non-positive Timeout above resolves to
	// (ENGRAM_SUMMARY_MAX_TIMEOUT, default "10m"). A non-positive value
	// always fails Config.Validate when Model is set — there is deliberately
	// no way to express an unbounded request (07-bounded-provider-responses
	// D-07, D-08). Same known limitation as EmbedConfig.MaxTimeout: a large
	// enough ceiling is effectively unbounded, so this knob is a speed bump,
	// not a hard guarantee.
	MaxTimeout string `koanf:"max_timeout"`
}

// OpenAIConfig is the OpenAI-compatible /v1/embeddings endpoint engram calls to
// vectorize content (any backend speaking that protocol: LiteLLM, Ollama, vLLM, …).
type OpenAIConfig struct {
	BaseURL string `koanf:"base_url"`
	APIKey  string `koanf:"api_key"`
	// EmbeddingsURL is the ENGRAM_OPENAI_EMBEDDINGS_URL full-URL override that
	// bypasses joinEmbeddingsURL's shape-aware heuristic and is used verbatim as
	// the embeddings endpoint (D-11). Empty (the default) keeps the heuristic.
	EmbeddingsURL string `koanf:"embeddings_url"`
	// ChatBaseURL is the ENGRAM_OPENAI_CHAT_BASE_URL base URL for the
	// chat/summarize lane. Empty (the default; no registry default is set) means
	// inherit BaseURL — the fallback is resolved once, at the summarizer
	// construction site (cmp.Or in summarizerFromConfig), not here, so this
	// field always faithfully reflects what the operator set (D-12).
	ChatBaseURL string `koanf:"chat_base_url"`
	// ChatAPIKey is the ENGRAM_OPENAI_CHAT_API_KEY credential for the
	// chat/summarize lane. Empty (the default; no registry default is set) means
	// inherit APIKey — the fallback is resolved once, at the summarizer
	// construction site (cmp.Or in summarizerFromConfig), not here (D-02/D-03).
	ChatAPIKey string `koanf:"chat_api_key"`
}

// DecisionsConfig selects the typed-decision provider (D-01, D-02, D-03).
// Presence enables the feature: an empty Provider constructs no client and
// makes no call, exactly like SummarizeConfig.Model's presence-enables
// convention.
//
// Only APIKey falls back, to ENGRAM_OPENAI_API_KEY — resolved at the wiring
// seam (internal/server/decider.go), not here, mirroring ChatAPIKey's own
// fallback precedent. BaseURL never falls back: it fails Config.Validate when
// empty and Provider is "jev" instead (D-03) — the decisions endpoint must
// never silently inherit the chat/embeddings gateway's base URL. Path (#793)
// is appended to BaseURL to form that endpoint: "/alpha/decisions"
// (OpenRouter's Decisions API) by default.
//
// Values stay strings and are validated by Config.Validate only when the
// provider is set, following this package's "keep as strings, consumer
// validates" convention (see the doc comment at the top of this file).
type DecisionsConfig struct {
	Provider     string `koanf:"provider"`
	BaseURL      string `koanf:"base_url"`
	Path         string `koanf:"path"`
	APIKey       string `koanf:"api_key"`
	Model        string `koanf:"model"`
	Timeout      string `koanf:"timeout"`
	MaxTimeout   string `koanf:"max_timeout"`
	DrainBytes   string `koanf:"drain_bytes"`
	DrainTimeout string `koanf:"drain_timeout"`
	Concurrency  string `koanf:"concurrency"`
	// VerdictThreshold (D-08) is the needs-review threshold for consolidate's
	// advisory verdicts (a probability in [0, 1]), overridable per run by
	// --verdict-threshold.
	VerdictThreshold string `koanf:"verdict_threshold"`
	// VerdictStateChars (D-09) is the per-record state length, in Unicode
	// characters, sent to the provider for each side of a consolidate
	// candidate pair.
	VerdictStateChars string `koanf:"verdict_state_chars"`
}

// FlagsConfig selects the feature-flag provider. internal/flags
// parses Rules against the declared flags when the server starts.
type FlagsConfig struct {
	// Rules is ENGRAM_FLAGS: a JSON object of flag key to configuration.
	Rules string `koanf:"rules"`
	// Provider is ENGRAM_FLAGS_PROVIDER: "config" (default) or "ofrep".
	Provider string `koanf:"provider"`
	// OFREPURL is ENGRAM_FLAGS_OFREP_URL, required with Provider "ofrep".
	OFREPURL string `koanf:"ofrep_url"`
	// OFREPToken is ENGRAM_FLAGS_OFREP_TOKEN, sent as a bearer token.
	OFREPToken string `koanf:"ofrep_token"`
}

// FetchConfig selects the fetch provider of fetch_source. An empty Provider
// keeps the fetch off: no provider, no outbound request, no model call. The
// bounds are checked only while a provider is set.
type FetchConfig struct {
	Provider         string `koanf:"provider"`
	MaxAnswerChars   string `koanf:"max_answer_chars"`
	ReduceInputChars string `koanf:"reduce_input_chars"`
	ReduceTimeout    string `koanf:"reduce_timeout"`
}

// EgressConfig holds the shared rules for every server request to a URL that
// a caller supplies (internal/egress). Only the fetch tool reads them.
type EgressConfig struct {
	AllowedHosts string `koanf:"allowed_hosts"`
	Timeout      string `koanf:"timeout"`
	MaxBytes     string `koanf:"max_bytes"`
}

// SearchConfig selects the search-path (`search_memory`/`search_discovery`)
// reranker (D-01, D-09) and query understanding (milestone 2026-09-25.01
// Phase 6, D-01). Values stay strings, like DecisionsConfig, and are
// validated by Config.Validate only when the relevant feature is on.
type SearchConfig struct {
	// Ranker is "" or "lexical" (default, off) or "jev" (search-path
	// reranking enabled). "jev" requires Decisions.Provider to be set — it
	// reuses the decisions base URL, key and model, but never shares the
	// consolidate-path client's retry (D-09).
	Ranker string `koanf:"ranker"`
	// RerankTimeout bounds a single search-path decision call
	// (ENGRAM_SEARCH_RERANK_TIMEOUT, default "2s"). Dedicated to the
	// synchronous search path, never Decisions.Timeout/MaxTimeout — a zero
	// value here would resolve to the 10m decisions ceiling on a path that
	// must return quickly (D-09), so it is validated strictly positive
	// whenever Ranker is "jev".
	RerankTimeout string `koanf:"rerank_timeout"`
	// RerankAudit ("false" default) turns on the per-search audit log line
	// (ENGRAM_SEARCH_RERANK_AUDIT, #618): query text plus candidate ids,
	// ranks and scores — never content — for an offline grading pass while
	// the Jev ranker is being evaluated. Validated as a boolean
	// unconditionally; it has no effect unless Ranker is "jev".
	RerankAudit string `koanf:"rerank_audit"`
	// Understanding is "" (default) or "off" or "jev" (milestone
	// 2026-09-25.01 Phase 6 D-01). "" follows Decisions.Provider — on when
	// "jev", off otherwise; "off" opts out unconditionally; "jev" is
	// explicit and requires a provider to be configured.
	Understanding string `koanf:"understanding"`
	// UnderstandingTimeout bounds the one understanding decision call per
	// query (ENGRAM_SEARCH_UNDERSTANDING_TIMEOUT, default "2s", D-01a).
	UnderstandingTimeout string `koanf:"understanding_timeout"`
	// UnderstandingAudit ("false" default) is the opt-in audit of query
	// text plus suggestion labels — never content (D-16).
	UnderstandingAudit string `koanf:"understanding_audit"`
}

// OIDCConfig holds the MCP bearer-token issuer settings and the web-UI
// confidential-client credentials.
type OIDCConfig struct {
	Issuer           string `koanf:"issuer"`
	Audience         string `koanf:"audience"`
	ClientID         string `koanf:"client_id"`
	ClientSecret     string `koanf:"client_secret"`
	ResourceMetadata string `koanf:"resource_metadata"`
	// OwnerClaim is the OIDC claim whose value becomes a record's owner (the
	// authz key) when auth is enabled. Shared by both auth lanes. Default "email".
	OwnerClaim string `koanf:"owner_claim"`
}

// ServiceAuthConfig holds the machine-to-machine auth lane (D-11): the
// client-credentials issuer/audience/owner-claims are wholly independent of
// the human OIDCConfig lane (D-14 — distinct issuer/audience, never shared),
// and StaticTokens is the operator-managed token→owner map for the
// static-token lane (parsed by ParseServiceStaticTokens; ENGRAM_-only, no
// CLI flag, since it carries secrets). Each lane is independently enabled by
// config presence (D-03): empty OIDCIssuer/OIDCAudience means the
// client-credentials lane is off; empty StaticTokens means the static-token
// lane is off. Neither lane is required for the other.
type ServiceAuthConfig struct {
	OIDCIssuer   string `koanf:"oidc_issuer"`
	OIDCAudience string `koanf:"oidc_audience"`
	// OwnerClaims is a comma-separated ordered claim-name list parsed via
	// ParseOwnerClaims, defaulting to "client_id,azp" (D-05) — the service
	// lane's owner-claim precedence must NEVER default to "email", the human
	// lane's default, so a client-credentials token cannot accidentally
	// resolve an owner via a claim meant for a human identity.
	OwnerClaims string `koanf:"owner_claims"`
	// StaticTokens is the raw ENGRAM_SERVICE_AUTH_STATIC_TOKENS value: a
	// comma-separated list of "owner=token" pairs (parsed by
	// ParseServiceStaticTokens into a token→ownerID map). Empty disables the
	// static-token lane entirely.
	StaticTokens string `koanf:"static_tokens"`
}

// UIConfig holds the web-console lane settings (enable tri-state, login issuer,
// redirect URL, session-cookie key).
type UIConfig struct {
	Enabled     string `koanf:"enabled"`
	Issuer      string `koanf:"issuer"`
	RedirectURL string `koanf:"redirect_url"`
	CookieKey   string `koanf:"cookie_key"`
}

// ConnectConfig holds the ConnectRPC headless-mount switch (D-10): whether to
// mount the Connect lane on a deployment with the web UI disabled. Kept a
// string, parsed with strconv.ParseBool at point of use, mirroring
// summarize.on_write / usage.signals.
type ConnectConfig struct {
	Headless string `koanf:"headless"`
}

// LogConfig controls structured-log output: verbosity, encoding, and whether
// records are written to stdout.
type LogConfig struct {
	Level  string `koanf:"level"`
	Format string `koanf:"format"`
	Stdout string `koanf:"stdout"`
}

// UsageConfig gates the get-path async access_count / last_accessed_at payload
// write (D-09) — its purpose is to eliminate read-path write amplification, not
// to disable all counting. When false, buildUsageQueue returns a nil usageQueue
// so get_memory performs zero extra writes. The update_memory bump in
// store.Update is intentionally NOT gated: it piggybacks the already-in-flight
// Upsert (D-04), adds no extra store round-trip, and so causes no read-path
// amplification regardless of this flag.
// Signals defaults to "true" — unlike summarize.on_write, this is local,
// non-egressing curation metadata, so it is on by default. Parsed with
// strconv.ParseBool at point of use in buildUsageQueue, never a native bool
// at Load() time (mirrors ui.enabled / summarize.on_write). The D-06 OTLP
// recall-id spans are independent of this flag.
type UsageConfig struct {
	Signals string `koanf:"signals"`
}

// ClientConfig is the caller-side lane (D-04): every engram-client-command
// flag now routes through the same registry as the server config, rather
// than a fourth hand-rolled resolver. These fields are deliberately
// validated by ValidateClient, not Config.Validate — Config.Validate's own
// doc comment already documents this exclusion pattern for the OIDC/UI
// fields, and folding client fields into it would force every hand-built
// Config{} literal in this package's tests (which bypass Load and so never
// see the registry default) to set them, turning previously-green tests red
// on the empty-string zero value.
type ClientConfig struct {
	// ServerURL is the engram server base URL (ENGRAM_SERVER_URL / --server).
	// Empty means unset — resolveServerURL's own "flag, then env, then
	// error" precedence still applies at the call site (D-02).
	ServerURL string `koanf:"server_url"`
	// TokenFile is the path to a file containing the bearer credential
	// (--token-file). There is no ENGRAM_TOKEN registry row: the credential
	// itself never routes through koanf, only the path to it (D-13).
	TokenFile string `koanf:"token_file"`
	// Output is the rendering choice for a client command's response: "json",
	// "text", or "" (detect from stdout). A per-invocation choice, not a
	// deployment setting, so it carries no Env fallback.
	Output string `koanf:"output"`
	// Insecure skips TLS certificate verification (--insecure). Kept a
	// string, parsed with strconv.ParseBool at point of use, mirroring
	// connect.headless / summarize.on_write. Carries no Env fallback: the
	// flag's own help text promises none, for this TLS gate specifically.
	Insecure string `koanf:"insecure"`
	// Timeout is the per-request client deadline (ENGRAM_TIMEOUT / --timeout,
	// default "30s"). Unlike EmbedConfig.Timeout and SummarizeConfig.Timeout,
	// where "0" means unbounded, a client "0" is REJECTED as a usage error
	// (D-05) — because the operator commands (migrate-remap-owner, reindex,
	// etc.) ship a --timeout flag of the same name with the opposite
	// zero-means-unbounded semantics, and a reader comparing `engram search
	// --help` against `engram reindex --help` must not have to infer which
	// convention applies.
	Timeout string `koanf:"timeout"`
	// ClientID is a pre-registered OAuth client ID for `engram login`
	// (ENGRAM_CLIENT_ID / --client-id). Empty means register a client
	// through dynamic client registration instead.
	ClientID string `koanf:"client_id"`
	// TUITheme names the terminal console's theme (ENGRAM_TUI_THEME /
	// --theme). Empty means not set, so the console falls back to the
	// theme saved in its preferences file, then to "engram".
	TUITheme string `koanf:"tui_theme"`
	// TUIMouse turns the terminal console's mouse support on or off
	// (ENGRAM_TUI_MOUSE / --mouse). Empty means not set, so the console
	// falls back to its saved preference, then to off.
	TUIMouse string `koanf:"tui_mouse"`
}

// PrimeConfig backs `engram prime`. Every field is client-side.
// ValidatePrimeScope checks Scope, and prime checks Client.
type PrimeConfig struct {
	// Scope is the memory scope prime uses exactly as given, instead of
	// deriving one from git (--scope / ENGRAM_SCOPE). Empty means derive.
	Scope string `koanf:"scope"`
	// Project names the rule:project:<name> rule scope prime adds to its
	// rules index (ENGRAM_PROJECT). prime trims it; empty means no project
	// rules.
	Project string `koanf:"project"`
	// Client is the internal/surfaces ID of the client that shows the
	// primer, such as claude-code (--client / ENGRAM_CLIENT). It is not the
	// OAuth client of ENGRAM_CLIENT_ID. Empty means no client is named.
	Client string `koanf:"client"`
}

// SetupConfig backs `engram setup` (D-04): the deployment facts an
// operator would otherwise retype on every invocation. URL/Auth are
// deliberately the ONLY two fields here — --apply, --token-file, and
// --runtime are excluded by design (see registry.go's setup.* rows for the
// per-flag rationale) and are read directly by cmd/engram/setup.go rather
// than through this struct.
type SetupConfig struct {
	// URL is the MCP endpoint to register (ENGRAM_URL / --url), used
	// verbatim wherever it flows — engram never appends, strips, or
	// normalizes it (D-02).
	URL string `koanf:"url"`
	// Auth is the auth mode (ENGRAM_AUTH / --auth): "oauth" (default),
	// "oauth-client", "bearer", or "none" — validated by
	// ValidateSetupAuth.
	Auth string `koanf:"auth"`
	// CallbackPort is the fixed OAuth callback port a Claude Code
	// registration should carry (ENGRAM_CALLBACK_PORT / --callback-port),
	// as the raw string the registry resolved; ValidateSetupCallbackPort
	// parses and bounds it. Empty means "not set".
	CallbackPort string `koanf:"callback_port"`
}

// Load builds Config from registry defaults, the ENGRAM_ env layer, and — when
// flags is non-nil — an overlay of CLI flags that were explicitly set (env-first,
// changed flags override). Pass nil for env-only consumers (store, embedder,
// telemetry); pass cmd.Flags() from serve.
func Load(flags *flag.FlagSet) (*Config, error) {
	k := koanf.New(".")

	if err := k.Load(confmap.Provider(defaultsMap(), "."), nil); err != nil {
		return nil, fmt.Errorf("config defaults: %w", err)
	}

	// First arg is the koanf key-path DELIMITER (not the prefix). It is
	// load-bearing: env.Read feeds it to maps.Unflatten, which expands the dotted
	// keys returned by TransformFunc (e.g. "openai.base_url") into the nested map
	// that Unmarshal needs. Empty delimiter would skip unflatten and zero every
	// nested field.
	if err := k.Load(env.Provider(".", env.Opt{
		Prefix: Prefix,
		TransformFunc: func(key, val string) (string, any) {
			if val == "" {
				// Empty env var preserves the registry default — same invariant
				// as the retired env-or helpers (os.Getenv=="" fell through
				// to the default). To force an empty value, set the CLI flag
				// (the changed-flag overlay bypasses this guard).
				return "", nil
			}
			if mapped, ok := envToKey[key]; ok {
				return mapped, val
			}
			return "", nil // ignore unknown ENGRAM_* vars
		},
	}), nil); err != nil {
		return nil, fmt.Errorf("config env: %w", err)
	}

	if flags != nil {
		overlay := map[string]any{}
		for name, key := range flagToKey {
			if !flags.Changed(name) {
				continue
			}
			// pflag.Value's String() form works for ANY flag type, not just
			// string — D-04 puts a bool (--insecure) into this registry, and
			// the prior string-typed accessor errored on any non-string
			// flag. Changed(name) just returned true, which pflag guarantees
			// implies a registered flag, so the lookup below is never nil.
			// For a string flag this returns exactly what that prior
			// accessor returned, so existing rows are unaffected.
			overlay[key] = flags.Lookup(name).Value.String()
		}
		if len(overlay) > 0 {
			if err := k.Load(confmap.Provider(overlay, "."), nil); err != nil {
				return nil, fmt.Errorf("config flags: %w", err)
			}
		}
	}

	var c Config
	if err := k.Unmarshal("", &c); err != nil {
		return nil, fmt.Errorf("config unmarshal: %w", err)
	}
	return &c, nil
}

// ParseOwnerClaims comma-splits and trims raw into an ordered list of OIDC
// claim names tried, in order, to resolve a record's owner (see
// auth.ClaimIdentity). Parsing is deliberately separated from defaulting: the
// registry already supplies "email" when ENGRAM_OWNER_CLAIM is unset (and an
// empty ENV var preserves that default via Load's TransformFunc guard) — this
// function only parses whatever string reaches it. A wholly-empty (or
// after-trim-empty, e.g. ",", ",,", whitespace) value returns an EMPTY list
// with a nil error — it does NOT default to ["email"] — so a caller's startup
// guard can still observe an operator's explicit --owner-claim="".
//
// A malformed non-empty list is a fail-fast error, never silently normalized
// (this is an auth key): a duplicate claim name is rejected (not deduped), an
// empty entry among non-empty ones (e.g. "email,,sub") is rejected (not
// dropped), and a claim name containing ':' or ',' or starting with a digit
// is rejected (both would break or spoof the length-prefixed namespace
// encoding in auth.ClaimIdentity).
func ParseOwnerClaims(raw string) ([]string, error) {
	fields := strings.Split(raw, ",")
	trimmed := make([]string, len(fields))
	allEmpty := true
	anyEmpty := false
	for i, f := range fields {
		trimmed[i] = strings.TrimSpace(f)
		if trimmed[i] == "" {
			anyEmpty = true
		} else {
			allEmpty = false
		}
	}
	if allEmpty {
		return nil, nil
	}
	if anyEmpty {
		return nil, fmt.Errorf("owner-claim list %q has an empty entry", raw)
	}

	seen := make(map[string]bool, len(trimmed))
	claims := make([]string, 0, len(trimmed))
	for _, c := range trimmed {
		if seen[c] {
			return nil, fmt.Errorf("owner-claim list %q has a duplicate claim %q", raw, c)
		}
		seen[c] = true
		if strings.ContainsAny(c, ":,") {
			return nil, fmt.Errorf("owner-claim %q must not contain ':' or ','", c)
		}
		if first := c[0]; first >= '0' && first <= '9' {
			return nil, fmt.Errorf("owner-claim %q must not start with a digit", c)
		}
		claims = append(claims, c)
	}
	return claims, nil
}

// ParseServiceStaticTokens parses ENGRAM_SERVICE_AUTH_STATIC_TOKENS (D-11):
// a comma-separated list of "owner=token" pairs, returned as a token→ownerID
// map (the token is the map key, since verification looks up by the
// presented token). An empty raw value returns an empty map and a nil error
// (the static-token lane is simply disabled — D-03).
//
// Parsing is fail-fast, mirroring ParseOwnerClaims's discipline (this is an
// auth key): an entry missing the "=" separator, or with an empty owner or
// empty token half, is rejected. A duplicate TOKEN is rejected (ambiguous —
// which owner would it resolve to?). Two distinct tokens mapping to the SAME
// owner are explicitly allowed (token rotation: an operator can mint a new
// token for a principal before revoking the old one).
func ParseServiceStaticTokens(raw string) (map[string]string, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]string{}, nil
	}

	pairs := strings.Split(raw, ",")
	tokens := make(map[string]string, len(pairs))
	for _, p := range pairs {
		p = strings.TrimSpace(p)
		if p == "" {
			return nil, fmt.Errorf("static-tokens list %q has an empty entry", raw)
		}
		owner, token, ok := strings.Cut(p, "=")
		owner = strings.TrimSpace(owner)
		token = strings.TrimSpace(token)
		if !ok || owner == "" || token == "" {
			return nil, fmt.Errorf("static-tokens entry %q must be \"owner=token\" with both non-empty", p)
		}
		if _, dup := tokens[token]; dup {
			return nil, fmt.Errorf("static-tokens list %q has a duplicate token", raw)
		}
		tokens[token] = owner
	}
	return tokens, nil
}
