# Proposal

## Why

The changes of Phases 5 to 8 add behaviors that an operator turns on by degrees: the worker
jobs, the rule judge, source revalidation and the fetch provider. Today each one adds an on-or-off
key to the configuration registry, which holds 89 keys. A configuration key is process-wide and
needs a restart. It cannot target one owner, one client or one scope, and it records nothing about which
callers got which behavior. So nobody can answer "does this behavior help", which #725 asks for
the reranker.

OpenFeature is the open standard for feature flags, with a maintained Go SDK. This change adds the
flag layer before the Phase 5 changes need it. Each of them then adds a flag and not one more
hand-made boolean configuration key.

This change comes from #1108.

## What Changes

- The OpenFeature Go SDK (`github.com/open-feature/go-sdk`) in the server roles. `engram serve`
  builds one flag client at start. A later role, such as `engram worker`, builds it the same way.
- A flag registry in code. Each flag declares its key, its type, its variants, its safe default
  variant, the issue that owns it and the condition that removes it. The registry rejects a flag
  that does not name all of these. This change ships the registry with no production flag.
- An evaluation context on each evaluation. It carries the owner as the targeting key, the
  client and the scope.
- A default provider that reads the existing configuration: the SDK in-memory provider, filled
  from one new key, `ENGRAM_FLAGS`. Its rules match owner, client and scope lists. A rule can
  also split callers into variants by a stable percentage that a hash of the owner decides. A
  single-binary install needs no new service. A change of `ENGRAM_FLAGS` needs a restart.
- An optional remote provider: `ENGRAM_FLAGS_PROVIDER=ofrep` evaluates through a flag service
  that speaks the OpenFeature Remote Evaluation Protocol (OFREP). With it, a flag changes at run
  time without a restart.
- A flag evaluation never fails a request. On any provider error, the caller gets the safe
  default of the flag.
- Flag evaluations appear in the existing OpenTelemetry export: evaluation counters on the meter
  and an evaluation event on the active span. The owner is never an attribute.
- A written rule for what a flag is, in the contributing docs and in CLAUDE.md. A design
  invariant is never a flag: no auto-extraction, consent, and a worker job that never changes
  content. An unknown key in `ENGRAM_FLAGS` stops the start, so configuration cannot add a flag
  that the registry does not declare.

Out of scope:

- Moving existing configuration keys to flags, such as `ENGRAM_SEARCH_RANKER` or
  `ENGRAM_SUMMARY_ON_WRITE`.
- Serving flags to clients over OFREP. That is a later step, and it pairs with the client
  capability table (#1087).
- Flag evaluation in the CLI verbs or in the console (`ui/`). Only the server roles evaluate.
- A watched flag file or any other run-time reload of `ENGRAM_FLAGS`. Run-time change comes
  through the remote provider.
- The flags of the sibling changes. `server-worker-due-detection` (#1078),
  `discovery-source-revalidation` (#1094) and the fetch tool (#1106) turn their on-or-off
  configuration keys into flags at their own plan reviews. Design D12 names those keys.

## Capabilities

### New Capabilities

- `feature-flags`: the flag registry and its rules, the evaluation context, the configuration provider and the
  OFREP provider, the safe default on error, the telemetry of evaluations, and the rule that a design
  invariant is never a flag.

### Modified Capabilities

None. No existing requirement changes. This change ships no production flag, so no existing
behavior moves behind a flag.

## Impact

- MCP tool schemas: deliberately unchanged.
- Connect proto: deliberately unchanged.
- CLI: deliberately unchanged. No new verb. The client verbs evaluate no flag. `engram serve`
  reads the new keys and exits 2 on an invalid one.
- Error hint codes: no new code. No flag rejection reaches a client.
- `ENGRAM_` configuration keys (compatibility decision): four new keys, `ENGRAM_FLAGS`,
  `ENGRAM_FLAGS_PROVIDER`, `ENGRAM_FLAGS_OFREP_URL` and `ENGRAM_FLAGS_OFREP_TOKEN`. Each is
  optional, and its default keeps the current behavior.
- Stored payload keys: deliberately unchanged. A flag stores nothing in a record.
- Recall: deliberately unchanged.
- Console (`ui/`): deliberately unchanged.
- Helm chart: affected. New values `memory.flags` (a map that renders as `ENGRAM_FLAGS`),
  `memory.flagsProvider`, `memory.flagsOfrep.url` and `memory.flagsOfrep.tokenSecret`.
- docs-site: affected. A new reference page for flags, a new contributing page with the rule for
  what a flag is, and the configure guide.
- engram skill: deliberately unchanged. A flag is operator-facing. No agent-facing capability
  changes, so the skill and the memory contract keep their text. CLAUDE.md gains the flag rule
  under Conventions.
- Telemetry: affected. New instruments `feature_flag.evaluation_requests_total`,
  `feature_flag.evaluation_success_total`, `feature_flag.evaluation_error_total` and
  `feature_flag.evaluation_active_count`, and a `feature_flag.evaluation` span event.
- Dependencies (compatibility decision): `github.com/open-feature/go-sdk` (v1.20.0),
  `github.com/open-feature/go-sdk-contrib/providers/ofrep` (v0.1.7) and
  `github.com/open-feature/go-sdk-contrib/hooks/open-telemetry` (v0.3.8). Design D2 records the
  check that each one is the maintained upstream.
- Sibling changes: this change edits no sibling folder. Three siblings gain a flag later. Design
  D12 names the configuration key of each one, for the owner to carry into their plan reviews.
