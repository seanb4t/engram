---
verdict: approve
phase: plan
reviewed_at: 2026-12-01T22:49:14+00:00
head: 13d80182b4982ad554fbb1fa476569c72303a60e
round: 2
next_id: 15
lenses:
  spec-lint: ok
  plan-approach: partial
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| Add feature flags through OpenFeature. | goal | Each flag declares its owner and its end; The flags reference lists every declared flag; An unconfigured flag resolves to its default variant; The configuration provider is the default; The OFREP provider is opt-in; Invalid flag configuration stops the start; Invalid provider configuration stops the start; A flag evaluation never fails a request |
| A flag guards the rollout of a new behavior. | goal | A configuration rule targets owner, client and scope; The evaluation context names the owner, the client and the scope; An unconfigured flag resolves to its default variant; A design invariant is never a flag |
| A flag gives a new behavior a kill switch at run time. | goal | The configuration provider is the default; The OFREP provider is opt-in |
| A flag names a variant for an experiment. | goal | A percentage split is stable per owner; Flag evaluations appear in telemetry |
| The OpenFeature Go SDK (`github.com/open-feature/go-sdk`) in the server roles. `engram serve` builds one flag client at start. A later role, such as `engram worker`, builds it the same way. | what-changes | The configuration provider is the default; The OFREP provider is opt-in; Invalid flag configuration stops the start |
| A flag registry in code. Each flag declares its key, its type, its variants, its safe default variant, the issue that owns it and the condition that removes it. The registry rejects a flag that does not name all of these. This change ships the registry with no production flag. | what-changes | Each flag declares its owner and its end; The flags reference lists every declared flag |
| An evaluation context on each evaluation. It carries the owner as the targeting key, the client and the scope. | what-changes | The evaluation context names the owner, the client and the scope |
| A default provider that reads the existing configuration: the SDK in-memory provider, filled from one new key, `ENGRAM_FLAGS`. Its rules match owner, client and scope lists. A rule can also split callers into variants by a stable percentage that a hash of the owner decides. A single-binary install needs no new service. A change of `ENGRAM_FLAGS` needs a restart. | what-changes | The configuration provider is the default; A configuration rule targets owner, client and scope; A percentage split is stable per owner; An unconfigured flag resolves to its default variant; Invalid flag configuration stops the start |
| An optional remote provider: `ENGRAM_FLAGS_PROVIDER=ofrep` evaluates through a flag service that speaks the OpenFeature Remote Evaluation Protocol (OFREP). With it, a flag changes at run time without a restart. | what-changes | The OFREP provider is opt-in; Invalid provider configuration stops the start |
| A flag evaluation never fails a request. On any provider error, the caller gets the safe default of the flag. | what-changes | A flag evaluation never fails a request |
| Flag evaluations appear in the existing OpenTelemetry export: evaluation counters on the meter and an evaluation event on the active span. The owner is never an attribute. | what-changes | Flag evaluations appear in telemetry |
| A written rule for what a flag is, in the contributing docs and in CLAUDE.md. A design invariant is never a flag: no auto-extraction, consent, and a worker job that never changes content. An unknown key in `ENGRAM_FLAGS` stops the start, so configuration cannot add a flag that the registry does not declare. | what-changes | A design invariant is never a flag; Invalid flag configuration stops the start |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-14 | should-fix | accepted | The lens could not read the module source. The controller read go-sdk v1.20.0 memprovider and the v0.3.8 traces hook at their tags for R-2 and R-3. |  |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 070c081660929fbfb34cdc886a6b095fb473fae4 | baa26a7e56fb8fd0494eaf80aeb9138a4e4c79146dd97afe9f85503ca917c3a6 | 9c8f63b365ab | changes-requested | 14 | 0 | 0 | 0 |  |
| 2 | plan | check | 13d80182b4982ad554fbb1fa476569c72303a60e | bb05fed992f39dac9e197fcad6d765b96a92df1f3261d8972c84d8ed1f3b1a68 | 257bc227dde7 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: The flags reference lists every declared flag"],"IF the page and the declarations differ, THEN `task` SHALL fail."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | No decision produces the reference-page gate the requirement asks for. The map row names D3 and D11, which do not design reference/flags.md. The only gate design (D13, after decisions_docs_test.go) checks that each name has a row, so a row with a wrong type, variants, default, issue or removal condition, or a row for a removed flag, passes task. |
| R-2 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The configuration provider is the SDK in-memory provider"],"When no rule matches, it returns no value, and the provider falls back to the default variant with the reason `STATIC`."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | D5 relies on memprovider falling back to the default variant when the ContextEvaluator returns no value. As far as I know, memprovider returns whatever the ContextEvaluator returns. A nil value then fails the type check, so the SDK returns the declared default as a TYPE_MISMATCH error. If ENGRAM_FLAGS overrides the default and no rule matches, the caller gets the declared default, not the configured one, and the miss counts in evaluation_error_total instead of success. |
| R-3 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D9: Telemetry through the contrib OpenTelemetry hooks"],"Neither hook reads the evaluation context, and the metadata dimension option stays off."] | refuted | The contrib traces hook v0.3.8 (pkg/traces.go eventAttributes) reads only the flag key, provider, value, variant, reason and flag metadata. It never reads the evaluation context, so D9 holds and the Risks entry covers OFREP metadata. |  |  | severity? blocker 0.79 | D9 says the contrib traces hook never reads the evaluation context. The design contradicts itself here. Risks says the traces hook emits feature_flag.context.id from the flag metadata contextId, which is how the SDK telemetry.CreateEvaluationEvent builds that attribute. D9 rejects that same function because it sets context.id to the targeting key. If the v0.3.8 hook builds its event this way, every traced evaluation exports the owner under any provider. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"Every evaluation returns a declared variant of its flag, whatever the configuration or the provider answer."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  | severity? blocker 0.60 | I1 claims every evaluation returns a declared variant whatever the provider answers, but D1 only covers SDK error paths; an OFREP answer of the right type that is no declared variant value (any string for a string flag, or the missing value of a one-variant bool flag) passes through unchecked, and TestEvaluateFailure tests only a refused service and a wrong type. |
| R-5 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: Invalid flag configuration stops the start"],"SHALL name `ENGRAM_FLAGS` and the flag key at fault."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | D4 decodes the whole ENGRAM_FLAGS object with one DisallowUnknownFields decoder; a probe of that shape on a rule field typo (`owner` for `owners`) returned only `json: unknown field "owner"`, which names neither ENGRAM_FLAGS nor the flag key, and no TestParseRules subtest passes an unknown field. |
| R-6 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Requirement: Invalid flag configuration stops the start"],"IF `ENGRAM_FLAGS` is not valid, THEN `engram serve` SHALL exit 2 before it listens."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  | severity? blocker 0.81 | json.Decoder.Decode, which DisallowUnknownFields requires, stops after the first JSON value: a probe accepted `{"example.behavior":{"default":"off"}} trailing` with a nil error, so an ENGRAM_FLAGS value that is not valid JSON starts the server; the only invalid-JSON test value is `on`. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Scenario: Weights that do not sum to 100"],"a rule of `example.behavior` splits `on` 30 and `off` 60"] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | The only planned weight-sum rejection is 30+60, below 100; no subtest passes a sum one past 100 without a negative weight, so a check written as `sum < 100` passes TestParseRules and accepts on 60 off 50, which the D6 walk then serves as 60/40. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Scenario: An undeclared variant"],"`ENGRAM_FLAGS` sets `example.behavior` to the variant `maybe`"] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | The undeclared-variant scenario sets only the flag's configured default to `maybe`; a rule `variant` and a split variant name are separate parse paths, and TestParseRules plans one subtest per scenario, so an undeclared name in a rule or a split is never tested in `task` (FuzzParseRules runs only its seeds there). |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/feature-flags/spec.md","Scenario: Ready without the service"],"`GET /readyz` answers HTTP 200"] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | Scenario 'Ready without the service' (and I6) is planned as a TestStartupGate subtest, but TestStartupGate drives a bare startupGate and healthLoop with no flag client, so it passes whether or not flags.New blocks on the OFREP service. |
| R-10 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","5. Server wiring"],"It uses a real `mcp.CallToolRequest` and Connect contexts that `withConnectLane` stamps."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | Task 5.1 builds the per-lane evaluation context in internal/server and names no flag client, rule or split, but the THEN of 'Client value per lane' and 'An anonymous caller' is an evaluated variant (rule match per lane, same split variant for every anonymous call). |
| R-11 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: The flags reference lists every declared flag"],"differ, THEN `task` SHALL fail."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | The requirement fails `task` when the page and the declarations differ, but task 2.2 tests only a declaration with no row, after a docs test whose helper checks one direction; a stale row for a removed flag, or a row whose default or removal condition differs, passes. |
| R-12 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D7: The OFREP provider is opt-in"],"`ofrep` and a non-empty `ENGRAM_FLAGS` are not set together."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | D7 rejects ofrep with a non-empty ENGRAM_FLAGS, but nothing defines whether `{}` is empty; task 5.3 renders the chart with ofrep and `memory.flags={}`, and if the chart renders that map with toJson the pod gets ENGRAM_FLAGS=`{}` and exits 2. No TestFlagsProviderSettings subtest passes `{}`. |
| R-13 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/feature-flags/spec.md","Requirement: A configuration rule targets owner, client and scope"],"A rule in `ENGRAM_FLAGS` SHALL hold one or more of an owner list, a client list and a scope list."] | fixed | 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  | severity? should-fix 0.68 | A rule list that is present and empty, `"owners": []`, decodes to an empty slice (probe); no scenario says whether it is 'no list' (exit 2), a list that never matches, or no restriction, and Not covered does not list it. |
| R-14 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-approach partial"] | accepted | ticket: none; reason: The lens could not read the module source. The controller read go-sdk v1.20.0 memprovider and the v0.3.8 traces hook at their tags for R-2 and R-3. |  |  |  | lens plan-approach reported partial, gaps: 1 |
