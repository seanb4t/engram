# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/feature-flags/spec.md`. The
owner answered the three open decisions in `clarify.md`.

The current state, checked in the code on 2026-12-01:

- Configuration is one static registry. `registry` in `internal/config/registry.go` holds 89
  fields. `Load` in `internal/config/config.go` layers the registry defaults, the `ENGRAM_` env
  and the changed flags through koanf. `Config.Validate` in `internal/config/validate.go` checks
  the shapes. No configuration file exists.
- Behavior switches today are configuration keys. Examples are `ENGRAM_SUMMARY_ON_WRITE` and
  `ENGRAM_SEARCH_RANKER`. Each is process-wide and needs a restart.
- `runServe` in `cmd/engram/serve.go` loads the configuration, calls `telemetry.Setup`, and then
  `telemetry.InitLayerMetrics` on the global meter. A configuration error returns
  `usageErrorf` (`cmd/engram/client_common.go`), which exits 2.
- Telemetry is OpenTelemetry over OTLP. If `OTEL_EXPORTER_OTLP_ENDPOINT` is set, `buildProviders`
  in `internal/telemetry/providers.go` registers the global trace, meter and log providers.
  Otherwise the globals stay no-op. Instruments follow `internal/telemetry/metrics.go`. Requests
  already carry a span through `otelhttp` and `otelconnect`.
- The caller identity is `caller` in `internal/server/identity.go`. `callerFromContext` serves
  the MCP lane and `callerFromConnectContext` serves the Connect lane. `Subj.Owner()` is the
  owner-claim value, empty for the anonymous bucket.
- The client is not known to the server today, except as a User-Agent in the request log
  (`cmd/engram/httplog.go`). On the MCP lane, go-sdk v1.9.0 gives `ServerRequest.ClientInfo()`.
  It reads the per-request `_meta` from protocol 2026-07-28 on, else the session's initialize
  parameters. `internal/server/consent.go` already reads `req.ClientCapabilities()` the same way.
  On the Connect lane, `laneFromConnectContext` gives `auth.LaneCookie` for the console and
  `auth.LaneBearer` for the CLI (`internal/auth/bearer.go`).
- No OpenFeature module is in `go.mod`.

## Goals / Non-Goals

**Goals:**

- One flag client per process, built at start, that later changes call with a typed handle.
- A flag that is not declared in code can never be configured.
- A flag evaluation can never fail a request and never blocks the start.
- No owner, client or scope value leaves the process through telemetry.

**Non-Goals:**

- A production flag. The first flags arrive with the sibling changes (D12).
- Flags in the CLI client verbs, the console or the MCP tool schemas.
- A run-time reload of `ENGRAM_FLAGS`.

## Decisions

### D1: The OpenFeature Go SDK in an isolated API instance

`internal/flags` (new) wraps the SDK. It builds one evaluation API with the SDK package
`openfeature/isolated`, not the global singleton. Tests then build their own instance with their
own provider, and no test leaks a provider into another.

`flags.New(cfg, decls)` checks the declarations and the provider configuration, registers the
provider with `SetProviderAndWait`, and adds the telemetry hooks of D9. Neither provider has an
init step, so the call returns at once and makes no network call. The first evaluation then
never meets a provider that is not ready. A later provider with an init step must use the
non-blocking `SetProvider`, because of I6. It returns a
`*flags.Client`. A later change declares a flag as a typed handle, `flags.Bool` or
`flags.String`, and evaluates it with `client.Bool(ctx, handle, ec)` or `client.String(ctx,
handle, ec)`. The evaluation passes the declared default as the SDK default value, so every SDK
error path returns it. `declaredProvider` in `internal/flags/guard.go` wraps the provider and
compares each answer with the declared variant values. If no variant holds that value, it returns
a `TYPE_MISMATCH` error, so the client returns the declared default. This check covers an OFREP
answer of the right type that the declaration does not know.

- Alternative: write our own flag types and evaluator. Rejected. OpenFeature is the established
  standard, and rule `xvqj44e5mk` prefers it. It also gives the remote provider and the telemetry
  hooks for free.
- Alternative: the global SDK API. Rejected. Global state couples tests and the two server
  roles.

### D2: The modules and their upstream check

| Module | Version | Check on 2026-12-01 |
|---|---|---|
| `github.com/open-feature/go-sdk` | v1.20.0 (2026-10-24) | Not archived, Apache-2.0, last push 2026-11-30, the import path its README names. Requires Go 1.26. engram uses Go 1.26.7. |
| `github.com/open-feature/go-sdk-contrib/providers/ofrep` | v0.1.7 | Last commit 2026-10-31, on go-sdk v1.20.0. |
| `github.com/open-feature/go-sdk-contrib/hooks/open-telemetry` | v0.3.8 | Last commit 2026-10-31. It requires go-sdk v1.20.0 and OTel v1.47.0, the versions engram already uses. |

The SDK API was read through Context7 (`/open-feature/go-sdk`) on 2026-12-01. The contrib READMEs
and the hook source were read at their tags. None of the three modules is a vanity path, so no
second path exists in `go.sum`.

### D3: Each flag is declared in code with its owner and its end

`internal/flags/registry.go` (new) holds `var Declared = []Decl{}`. It is empty in this change. A
`Decl` holds these fields:

- `Key`, `Type` (`bool` or `string`) and `Description`.
- `Variants`, a map of variant name to value, and `Default`, a variant name.
- `Issue`, an issue number, and `RemoveWhen`, the removal condition as text.

`Validate(decls)` rejects each of these:

- a key that does not match `^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`, or a duplicate key,
- an empty variant set, a variant value of the wrong type, or a default outside the variants,
- a zero issue or an empty removal condition. `flags.New` calls it, and a test calls it
on `Declared`, so `task` fails on a bad declaration.

`Default` is the safe variant: the behavior before the flag existed, or "off" for a new behavior.

- Alternative: declare flags in configuration only. Rejected. Then configuration can name any
  key, and nothing stops a key that gates an invariant (D11).

### D4: `ENGRAM_FLAGS` holds the targeting rules as JSON

One new registry field, `flags.rules` with env `ENGRAM_FLAGS` and no default. The value is a JSON
object keyed by flag key:

```json
{
  "example.behavior": {
    "default": "off",
    "rules": [
      { "clients": ["codex"], "variant": "off" },
      { "owners": ["a@example.com"], "variant": "on" },
      { "scopes": ["repo:github.com/x/y"], "split": { "on": 10, "off": 90 } }
    ]
  }
}
```

`internal/flags/config.go` (new) parses it in two steps with `encoding/json`. First it decodes
the value into a map of flag key to raw JSON. Then it decodes each flag with its own decoder
and `DisallowUnknownFields`, and it wraps each error with `ENGRAM_FLAGS` and the flag key. Each
decoder must reach `io.EOF` after its value, so trailing data is an error. A JSON decoder alone
stops after the first value. The parse checks each rule of the spec requirement "Invalid flag
configuration stops the start". It also rejects a list that is present and empty, as it rejects
an empty entry. An empty string, only white space and `{}` each parse to no flag entry, which
is the meaning of an empty `ENGRAM_FLAGS`. Each
error names `ENGRAM_FLAGS` and the flag key. `runServe` returns it through `usageErrorf`, so the
process exits 2 before it listens.

The Helm chart renders `memory.flags` (a map) with `toJson` into `ENGRAM_FLAGS`. An operator edits
YAML, not a JSON string.

- Alternative: one env key per flag, `ENGRAM_FLAG_<KEY>`. Rejected. The registry in
  `internal/config/registry.go` is static. A key per declared flag needs a second, dynamic
  registry, and a rule list does not fit a flat value.
- Alternative: a watched flag file. Rejected by the owner (clarify Q1).

### D5: The configuration provider is the SDK in-memory provider

`internal/flags/configprovider.go` (new) turns each declared flag into a
`memprovider.InMemoryFlag`. `Variants` and `DefaultVariant` come from the declaration. If the
configuration sets a `default`, it replaces the declared one. Each flag with rules gets a
`ContextEvaluator`. It walks the rules in order and returns the variant of the first rule that
matches. It sets the reason `TARGETING_MATCH` for a rule with a variant and `SPLIT` for a split.
When no rule matches, it returns the value of the effective default variant, with that variant
name and the reason `DEFAULT`. The effective default is the configured `default`, else the
declared one. The evaluator must return the value itself. `InMemoryFlag.Resolve` in go-sdk
v1.20.0 (`openfeature/memprovider/in_memory_provider.go`) returns the result of the evaluator as
it is. It reads `DefaultVariant` only for a flag with no evaluator. A nil value then fails the
type check, and the caller gets the declared default with an error. A flag with no rule gets no
evaluator, so `Resolve` returns `DefaultVariant` with the reason `STATIC`. The provider holds no network client.

If each list of a rule contains the context value, the rule matches. Lists compare whole
strings. An empty context value never matches a list, because the parse rejects an empty entry.

- Alternative: the contrib `from-env` provider. Rejected. It reads `os.Getenv` directly under the
  flag key, so it bypasses `internal/config` and its validation. Its rules match arbitrary
  context keys, so a typo in a key never fails.
- Alternative: the contrib flagd provider in file mode. Rejected by the owner (clarify Q1).

### D6: A split hashes the flag key and the owner

The bucket of a caller is `fnv64a(flagKey + "\x00" + owner) mod 100` (`hash/fnv`). The split
walks its variants in sorted name order and adds the weights. The first variant whose running
sum exceeds the bucket wins. The bucket depends only on the flag key and the owner, so the same
owner keeps its variant across evaluations and restarts. A different flag key gives an
independent split. All anonymous callers share the bucket of the empty owner.

- Alternative: hash the full evaluation context. Rejected. If a caller changes client or scope, it then changes variant.
  That breaks an experiment per owner.
- Alternative: murmur3, as flagd uses. Rejected. It adds a module for no gain at 100 buckets.

### D7: The OFREP provider is opt-in

`ENGRAM_FLAGS_PROVIDER=ofrep` selects `ofrep.NewProvider(url)` with `ofrep.WithTimeout(1s)`. If
`ENGRAM_FLAGS_OFREP_TOKEN` is set, it also passes `ofrep.WithBearerToken`. The timeout is a constant, not a
key. A slow service then costs a request at most one second per evaluation, and the default
applies. The provider sends the targeting key and the attributes `client` and `scope` to the
service. So the owner value leaves the process, to the service that the operator chose. The
configure guide states this.

`Config.Validate` checks the provider keys: the enum, the absolute `http` or `https` URL, and that
`ofrep` and a non-empty `ENGRAM_FLAGS` are not set together. Empty has the meaning of D4, so
`ofrep` with `{}` starts. If `memory.flags` holds no entry, the chart renders no `ENGRAM_FLAGS`.

- Alternative: the flagd provider in RPC mode. Rejected. It ties engram to one service. A flagd
  server also speaks OFREP, so the OFREP provider reaches flagd and other services.

### D8: The evaluation context per lane

`internal/server/flagctx.go` (new) builds a `flags.Context` with `Owner`, `Client` and `Scope`.
`flags.Context` turns into an OpenFeature evaluation context with the owner as the targeting key
and the attributes `client` and `scope`.

| Lane | Client value | Source |
|---|---|---|
| MCP | the lowercased `ClientInfo().Name`, or `unknown` | `mcp.ServerRequest.ClientInfo()` |
| Connect, cookie | `console` | `laneFromConnectContext` gives `auth.LaneCookie` |
| Connect, bearer | `cli` | `laneFromConnectContext` gives `auth.LaneBearer` |
| No request | `server` | the caller of `flags.ServerContext()` |

The owner is `caller.Subj.Owner()`. The scope is the scope argument of the request, else empty.
The client capability table (#1087) gives stable client ids later. When it lands, a mapping from
the MCP client name to its id goes in this file. This change does not wait for it.

### D9: Telemetry through the contrib OpenTelemetry hooks

`flags.New` adds two API-level hooks from `hooks/open-telemetry`: `NewMetricsHook()` on the
global meter and `NewTracesHook()`. `runServe` builds the flag client after `telemetry.Setup`, so
the hooks see the real meter. With telemetry off, the global meter is a no-op and the hooks cost
almost nothing.

The metrics hook records `feature_flag.evaluation_requests_total`,
`feature_flag.evaluation_success_total`, `feature_flag.evaluation_error_total` and
`feature_flag.evaluation_active_count`. Its attributes are the flag key, the provider name, the
variant and the reason. The traces hook adds a `feature_flag.evaluation` event to the span in the
context. The metrics hook reads no evaluation context, and its metadata dimension option stays
off. In v0.3.8, `eventAttributes` in `pkg/traces.go` reads the flag key, the provider name, the
value, the variant and the reason. It also sets `feature_flag.context.id` from the targeting key,
which is the owner, or from the flag metadata key `contextId` that an OFREP service can send.
So `internal/flags/telemetry.go` wraps the traces hook in `redactingTracesHook`. Its `Finally`
hands the contrib hook an empty evaluation context. An OFREP service can also echo the owner in
the value, the variant, the reason, the metadata or the error message. So `internal/flags/guard.go`
wraps each provider in `declaredProvider`. It keeps only a declared variant name and value, a
reason of the OpenFeature specification, no metadata, and an error with a fixed message. A value
that no variant holds becomes a `TYPE_MISMATCH` error, so the error counter counts it. Then no
owner, client or scope value reaches an attribute, under either provider. A failed evaluation also
writes one warning per flag and error code each minute, with the flag key, the provider and the
error code only.

- Alternative: a hand-made hook that calls the SDK `telemetry.CreateEvaluationEvent`. Rejected.
  That event adds `feature_flag.context.id`, which is the targeting key, so it exports the owner.
- Alternative: `engram.flag.*` instruments in `internal/telemetry/metrics.go`. Rejected. The
  contrib names follow the OpenTelemetry semantic conventions for feature flags.

### D10: Settings

| Key | Default | Validation | Helm value |
|---|---|---|---|
| `ENGRAM_FLAGS` | empty | JSON per D4, checked against the declarations | `memory.flags` (a map, rendered with `toJson`) |
| `ENGRAM_FLAGS_PROVIDER` | `config` | `config` or `ofrep` | `memory.flagsProvider` |
| `ENGRAM_FLAGS_OFREP_URL` | empty | absolute `http` or `https` URL. Required with `ofrep` | `memory.flagsOfrep.url` |
| `ENGRAM_FLAGS_OFREP_TOKEN` | empty | any string. Only read with `ofrep` | `memory.flagsOfrep.tokenSecret` (`name`, `key`), secret only |

All four load through `internal/config` env-first, with no `--flag` override, as the
deployment-topology keys do. The token follows `ENGRAM_OIDC_CLIENT_SECRET` in
`charts/engram/templates/_helpers.tpl`: a secret reference only, never a plain value. All four
render in `engram.containerEnv`, so a later worker role gets them too.

### D11: The rule for what a flag is

docs-site `contributing/feature-flags.md` (new) holds the table of #1108:

| Concern | Belongs in |
|---|---|
| Who can do what | Authorization policy |
| Wiring and limits | The configuration registry |
| The policy of a user, such as how strictly a rule is enforced | Data in engram |
| Rollout, kill switch, experiment | A feature flag |
| Design invariants: no auto-extraction, consent, a job never changes content | Code. Never a flag |

It also states three rules. Each flag names its issue and its removal condition. If that
condition holds, the flag is removed. The default variant is the safe one. CLAUDE.md gains one
Conventions line that points to the page. The code enforces part of the rule. A flag must be
declared (D3), and configuration cannot add one (D4). The rest is a review item: the plan review
of each change that declares a flag checks it against the table.

### D12: The on-or-off keys of the sibling changes

This change edits no sibling folder. Each sibling decides its flag at its own plan review. These
keys are the candidates:

| Sibling | Key in its design | Candidate flag | Stays configuration |
|---|---|---|---|
| `server-worker-due-detection` (#1078) | `ENGRAM_WORKER_JOBS` value `due` | `worker.due` (bool, kill switch, context client `server`) | `ENGRAM_WORKER_JOBS` as the wiring of which jobs a process can run, `ENGRAM_DUE_INTERVAL`, `ENGRAM_DUE_EXPIRY_LEAD` |
| `discovery-source-revalidation` (#1094) | `ENGRAM_REVALIDATE` | `discovery.revalidate` (bool, per owner and scope) | `ENGRAM_REVALIDATE_ALLOWED_HOSTS`, the interval, the timeout, the byte and age limits |
| fetch tool (#1106), no proposal yet | the fetch provider "off by default" of the issue | `discovery.fetch` (bool, per owner and client) | the provider choice, its credentials and the egress allowlist |
| reranker experiment (#725) | `ENGRAM_SEARCH_RANKER` (existing, out of scope here) | a later `search.ranker` (string, split by owner) | the decision provider wiring |

The egress allowlists stay configuration in every case, because they are limits, not rollout.

### D13: The reference page and its gate

docs-site `reference/flags.md` (new) holds one table with the columns key, type, variants,
default, issue and removal condition, one row per declared flag. Variants are written as
`name=value` pairs, in sorted name order and separated by commas. The issue is `#<n>`.

`TestFlagsReferenceDoc` in `internal/flags/docs_test.go` (new) parses the rows into records. It
compares them with `Declared` in both directions: the set of keys must be equal, and each field
of a row must equal the field of its declaration. Each mismatch names the key and the column.
The test runs the comparison through a helper that takes the declarations as an argument. Its
red-control subtests pass a test declaration with no row, a row with no declaration and a row
with another default.

### D14: Test kinds

| Requirement | Test kind |
|---|---|
| Each flag declares its owner and its end | scenario `TestValidateDecl`, plus `TestDeclared` over the real registry |
| The flags reference lists every declared flag | scenario `TestFlagsReferenceDoc` with red-control subtests (D13) |
| An unconfigured flag resolves to its default variant | scenario `TestEvaluate` |
| The configuration provider is the default | scenario `TestEvaluate` |
| A configuration rule targets owner, client and scope | scenario `TestConfigRules`, plus `TestPropertyFirstMatch` |
| A percentage split is stable per owner | `TestPropertySplitStable`, plus scenario `TestSplitWeights` |
| The evaluation context names the owner, the client and the scope | scenario `TestFlagContextLanes`, `internal/server`, through a real flag client |
| Invalid flag configuration stops the start | scenario `TestParseRules`, `FuzzParseRules`, plus `TestServeFlagsExit` in `cmd/engram` |
| The OFREP provider is opt-in | scenario `TestOFREPProvider` against an `httptest` OFREP fake |
| Invalid provider configuration stops the start | scenario `TestFlagsProviderSettings`, `internal/config`, plus `TestServeFlagsExit` in `cmd/engram`, because serve checks the provider keys before `flags.New` |
| A flag evaluation never fails a request | scenario `TestEvaluateFailure`, `TestOFREPProvider` and `TestNewDoesNotWaitForService`, plus `TestServeReadyWithoutFlagService` in `internal/e2e`, which starts the binary with no OFREP service and asserts `GET /readyz` 200 |
| Flag evaluations appear in telemetry | scenario `TestFlagTelemetry` on an SDK manual reader and an in-memory span recorder |
| A design invariant is never a flag | scenario `TestParseRules` (undeclared key), plus `TestFeatureFlagsPage`, which reads the contributing page for the concern table and the three invariants |

`TestPropertyFirstMatch` draws a rule list and a context, and compares the evaluator with a
reference written from the spec: the first rule whose every list holds the value. It is a pure
property, so it needs no model.

`TestPropertySplitStable` draws a flag key, an owner and weights. It checks that two providers
built from the same configuration give the same variant, and that the variant is one with a
positive weight.

`TestFlagContextLanes` builds a flag client with the configuration provider and a test
declaration. It asserts the evaluated variant per lane, not only the context values.

`TestNewDoesNotWaitForService` points the OFREP provider at an `httptest` server whose handler
blocks until the test ends. `flags.New` must return within 100 ms, and an evaluation must return
the declared default within 1.5 s. This test holds I6. The readiness gate has no flag input,
because `runServe` never passes the flag client to it.

`TestOFREPProvider` checks our wiring: the URL, the bearer token, the context that reaches the
fake, and the change of answer without a new client. It asserts nothing about the provider's own
caching or retries (rule `m45p2b4bp7`).

`TestFlagTelemetry` checks the attributes that our wiring produces, including the absence of the
owner, client and scope values. It does not test the hook's counter logic as such.

`TestDeclared` passes with an empty registry. If a sibling adds a flag, it starts to matter.

## Risks / Trade-offs

- [The OFREP service gets the owner value.] → The service is the operator's choice. The configure
  guide states which values leave the process. The configuration provider sends nothing.
- [The contrib traces hook exports the targeting key as `feature_flag.context.id`.] →
  `redactingTracesHook` hides the evaluation context from it, and `declaredProvider` drops the
  metadata (D9).
  A later version of the hook can read another source. If the owner reaches any attribute,
  `TestFlagTelemetry` fails, so a module bump shows it.
- [A slow OFREP service adds latency.] → One second at most per evaluation, then the default.
  The evaluation error counter shows it.
- [A flag lives longer than its purpose.] → Each declaration names its issue and its removal
  condition. The reference page lists both, so a phase review can find stale flags.
- [A JSON string in an env key is hard to edit by hand.] → Helm renders it from YAML. The
  configure guide gives a shell example with single quotes.

## Requirement map

| Requirement | Decision |
|---|---|
| Each flag declares its owner and its end | D3 |
| The flags reference lists every declared flag | D3, D13 |
| An unconfigured flag resolves to its default variant | D1, D5 |
| The configuration provider is the default | D4, D5, D10 |
| A configuration rule targets owner, client and scope | D5 |
| A percentage split is stable per owner | D6 |
| The evaluation context names the owner, the client and the scope | D8 |
| Invalid flag configuration stops the start | D4 |
| The OFREP provider is opt-in | D7, D10 |
| Invalid provider configuration stops the start | D4, D7, D10 |
| A flag evaluation never fails a request | D1, D7 |
| Flag evaluations appear in telemetry | D9 |
| A design invariant is never a flag | D3, D4, D11 |

## Reuse

- `internal/flags/flags.go` (new) wraps `github.com/open-feature/go-sdk` and its package
  `openfeature/isolated`.
- `internal/flags/registry.go` (new) follows the static registry of `internal/config/registry.go`.
- `internal/flags/config.go` (new) follows the parse-and-name-the-key errors of
  `internal/config/validate.go`.
- `internal/flags/configprovider.go` (new) uses the SDK package `openfeature/memprovider`.
- `internal/flags/ofrep.go` (new) uses `github.com/open-feature/go-sdk-contrib/providers/ofrep`.
- `internal/flags/telemetry.go` (new) uses
  `github.com/open-feature/go-sdk-contrib/hooks/open-telemetry`.
- `internal/server/flagctx.go` (new) follows `callerFromContext` and `laneFromConnectContext` in
  `internal/server/identity.go`, and the `req.ClientCapabilities()` read in
  `internal/server/consent.go`.
- The four keys go in `internal/config/registry.go`, `internal/config/config.go` and
  `internal/config/validate.go`.
- `cmd/engram/serve.go` builds the flag client after `telemetry.InitLayerMetrics`.
- The chart values follow `charts/engram/values.yaml` and the secret pattern of
  `ENGRAM_OIDC_CLIENT_SECRET` in `charts/engram/templates/_helpers.tpl`.
- `internal/flags/docs_test.go` (new) follows `internal/config/decisions_docs_test.go`, and
  parses table rows as D13 describes.
- `docs-site/src/content/docs/reference/flags.md` (new) and
  `docs-site/src/content/docs/contributing/feature-flags.md` (new) follow
  `docs-site/src/content/docs/contributing/testing.md`.

## Invariants

- I1: Every evaluation returns a declared variant value of its flag, whatever the configuration or the provider answer. Enforced: `internal/flags/flags.go` and `internal/flags/guard.go`. Test: `TestEvaluateFailure`.
- I2: Configuration can name only declared flags and declared variants. Enforced: `internal/flags/config.go`. Test: `FuzzParseRules`.
- I3: For a fixed configuration, the variant of a caller depends only on the flag key, the owner, the client and the scope. Enforced: `internal/flags/configprovider.go`. Test: `TestPropertySplitStable`.
- I4: The first matching rule decides the variant. Enforced: `internal/flags/configprovider.go`. Test: `TestPropertyFirstMatch`.
- I5: No telemetry attribute carries the owner, client or scope value, under either provider. Enforced: `internal/flags/telemetry.go` and `internal/flags/guard.go`. Test: `TestFlagTelemetry`.
- I6: The start and readiness of `engram serve` do not wait on the flag service. Enforced: `internal/flags/flags.go`. Test: `TestNewDoesNotWaitForService`.

## Not covered

- A run-time change under the configuration provider. It needs a restart, by the owner's choice.
- Stable client ids. The MCP client value is the name that the client sends, lowercased. Two
  builds of one client can send different names until #1087 maps them.
- A scope rule on a request that spans scopes, such as a cross-spine search. Its scope value is
  empty, so a scope rule does not match it.
- Flags in the CLI verbs and in the console. Only the server roles evaluate.

## Migration Plan

No data migration. The new keys are optional, and their defaults keep the current behavior.
Deploy as usual. Roll back by removing the keys, or by an image rollback. A sibling that adds a
flag ships its declaration and its reference row in its own change.

## Open Questions

None.
