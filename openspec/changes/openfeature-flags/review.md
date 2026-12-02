---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-01T23:23:32+00:00
head: 5495fe6ced71cc5dd1b122f620be74b37d507387
round: 3
next_id: 25
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-15 | verify | blocker | in-change | Under ENGRAM_FLAGS_PROVIDER=ofrep, flags.New parses ENGRAM_FLAGS before it checks the conflict, and Declared is empty, so every non-empty ENGRAM_FLAGS fails with 'ENGRAM_FLAGS: flag "x" is not declared' and serve exits 2 with no mention of ENGRAM_FLAGS_PROVIDER. Config.Validate, which names both keys, runs only in server.Register after flags.New has already failed. TestFlagsProviderSettings calls Config.Validate directly, so it passes while serve breaks the scenario. | specs/feature-flags/spec.md > Scenario: OFREP and configuration rules together — "**THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS` and `ENGRAM_FLAGS_PROVIDER`" | In the ofrep branch of flags.New, test emptiness (white space or {}) and return the error naming ENGRAM_FLAGS and ENGRAM_FLAGS_PROVIDER before ParseRules, or run the FlagsConfig provider checks in runServe before flags.New. Add a TestServeFlagsExit subtest with ENGRAM_FLAGS_PROVIDER=ofrep, a URL and a non-empty ENGRAM_FLAGS that asserts exit 2 and both key names. |  |  | unmet-requirement |
| R-16 | verify | blocker | in-change | Task 6.2 is not done; its step is the full gate run, not this review or the archive. | tasks.md > 6. Integration — "- [ ] 6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none" | Run task && task chart:validate after the fixes and tick 6.2 when both exit 0. |  |  | unmet-requirement |
| R-17 | verify | blocker | in-change | Task 6.2 is not done. It is a gate run, not this review or the archive, and no verification run recorded `task` on its own. | tasks.md > 6. Integration — "6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none" | Run `task && task chart:validate` at head and tick 6.2 when it exits 0. |  |  | unmet-requirement |
| R-22 | verify | blocker | in-change | the requirement 'Invalid provider configuration stops the start' is PARTIAL: Serve runs flags.New before Config.Validate. With ofrep and a non-empty ENGRAM_FLAGS, flags.New fails on the undeclared key first and its error never names ENGRAM_FLAGS_PROVIDER (ver-1). The URL scheme check runs only after the listeners bind (ver-2). TestFlagsProviderSettings tests Config.Validate alone, so it cannot see either. | review > requirement — "Invalid provider configuration stops the start" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-23 | verify | blocker | in-change | the requirement 'A flag evaluation never fails a request' is PARTIAL: Three scenarios hold, and tests assert them. For 'Ready without the service', the code reading supports the THEN: flags.New is the only flag step before listen, and the flag client reaches only server.WithFlags, not the startup gate. But no test starts serve with the OFREP service down and asserts GET /readyz 200. The subtest with that title asserts only that New returns (ver-2). | review > requirement — "A flag evaluation never fails a request" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-24 | verify | blocker | in-change | the requirement 'A design invariant is never a flag' is PARTIAL: 'Configuration cannot turn off consent' holds and is tested. 'The rule is written down' holds at head: the page has the table of #1108 and names the three invariants. No test asserts that, because design D14 makes it a review step. Under the grading rule, a scenario with no asserting test is below MET. The operator can accept the review step or ask for a docs-content test. | review > requirement — "A design invariant is never a flag" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-18 | verify | should-fix | in-change | The http/https scheme and host check of ENGRAM_FLAGS_OFREP_URL lives only in Config.Validate, which serve runs inside server.Register after listenAll. flags.New checks only that the URL is non-empty, so with ftp://flags.example.com the server binds its listeners first and exits 2 only during provisioning, against 'exit 2 before it listens'. | specs/feature-flags/spec.md > Requirement: Invalid provider configuration stops the start — "IF the provider configuration is not valid, THEN `engram serve` SHALL exit 2 before it listens," | Export the FlagsConfig provider check and call it in runServe before flags.New (or have flags.New run the same URL check), so one copy of the provider rule runs before listenAll. Add a TestServeFlagsExit subtest for ftp://flags.example.com. |  | severity? blocker 0.64 | unmet-requirement |
| R-19 | verify | should-fix | in-change | On a failed evaluation the contrib hooks record the provider's error text as error.message, on the error counter and on the span event. redactingTracesHook strips only the evaluation context and contextId, and the metrics hook is not wrapped. Under OFREP that text is the service's errorDetails, so a service that echoes the targeting key, client or scope in an error puts the owner into telemetry, against the requirement and I5. The attribute is also outside the attribute set that the requirement and D9 name (key and provider, plus variant and reason on success). | specs/feature-flags/spec.md > Requirement: Flag evaluations appear in telemetry — "No metric attribute or span event SHALL carry the owner, the client or the scope value." | In internal/flags/telemetry.go, wrap the metrics hook so Error passes an error with a fixed message (or the error code only), and clear details.ErrorMessage in redactingTracesHook.Finally. Add a TestFlagTelemetry subtest with an OFREP fake that answers an error whose errorDetails hold the owner, client and scope, and assert assertNoSecret over metric and event values. |  | severity? blocker 0.82 | wrong-behaviour |
| R-20 | verify | should-fix | in-change | The subtest titled 'Ready without the service' only builds an OFREP client against a refused URL and asserts that New returns no error. The scenario's THEN is that GET /readyz answers HTTP 200 when engram serve starts with the service down. No test reaches serve or /readyz with the OFREP provider. TestNewDoesNotWaitForService proves only that New does not block. | internal/flags/flags_test.go:71 — "_ = newOFREPClient(t, refusingURL(t), "")" | Add a cmd/engram test that runs serve with ENGRAM_FLAGS_PROVIDER=ofrep at a refused URL and a healthy store fake, and asserts GET /readyz is 200. Or amend the scenario's THEN to what the test asserts (New returns without a call to the service), and record the reason in design D14. |  |  | false-test |
| R-21 | verify | should-fix | in-change | covered row 'A zero weight' has no verification run | review > not-run — "A zero weight" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |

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
| 3 | implementation | pass | 5495fe6ced71cc5dd1b122f620be74b37d507387 | e1d65183f5219f6bf4aaf666668039a0e85e61c52f7c3ee57c2f5ad96d6a353e | 257bc227dde7 | changes-requested | 10 | 0 | 0 | 13 |  |

## Judge

judge: 12 questions, 0.001 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Each flag declares its owner and its end | MET | internal/flags/registry.go:91 — "problems = append(problems, "no removal condition")"; internal/flags/registry.go:85 — "problems = append(problems, fmt.Sprintf("default variant %q is not a variant", d.Default))"; internal/flags/registry_test.go:20 — "{"A flag without a removal condition", func(d *Decl) { d.RemoveWhen = " " }, []string{"example.mode", "removal condition"; internal/flags/registry_test.go:43 — "if err := Validate(Declared); err != nil {" |  | 3 |
| The flags reference lists every declared flag | MET | internal/flags/docs_test.go:88 — "out = append(out, fmt.Sprintf("%s: column %s is %q, want %q", d.Key, col.name, col.got, col.want))"; internal/flags/docs_test.go:94 — "out = append(out, fmt.Sprintf("%s: has a row but no declaration", r.Key))"; internal/flags/docs_test.go:113 — "for _, m := range compareReference(rows, Declared) {"; internal/flags/docs_test.go:141 — "{"A row with another default", page(other), []Decl{exampleMode.Decl}, []string{"example.mode", "column default"}}," |  | 3 |
| An unconfigured flag resolves to its default variant | MET | internal/flags/configprovider.go:34 — "DefaultVariant: def,"; internal/flags/flags.go:140 — "v, _ := c.client.BooleanValue(ctx, f.Key, def, ec.evaluationContext())"; internal/flags/flags_test.go:25 — "if !c.Bool(t.Context(), exampleBehavior, ec) \|\| c.Bool(t.Context(), exampleEnabled, ec) \|\| c.String(t.Context(), example" |  | 3 |
| The configuration provider is the default | MET | internal/flags/flags.go:77 — "case "", ProviderConfig:"; internal/flags/configprovider.go:29 — "def = fc.Default"; internal/flags/flags_test.go:34 — "Rules: `{"example.behavior":{"default":"off"}}`, OFREPURL: refusingURL(t), MeterProvider: noop.NewMeterProvider(),"; internal/flags/flags_test.go:40 — "if c.Bool(t.Context(), exampleBehavior, ec) {" |  | 3 |
| A configuration rule targets owner, client and scope | MET | internal/flags/configprovider.go:78 — "return listHolds(r.Owners, c.Owner) && listHolds(r.Clients, c.Client) && listHolds(r.Scopes, c.Scope)"; internal/flags/configprovider.go:56 — "variant, reason = def, openfeature.DefaultReason"; internal/flags/configprovider_test.go:44 — "[]probe{{Context{Owner: "b@example.com", Client: "codex"}, "off"}},"; internal/flags/configprovider_test.go:50 — "{Context{Owner: "a@example.com", Client: "codex"}, "off"}," |  | 3 |
| A percentage split is stable per owner | MET | internal/flags/configprovider.go:92 — "func bucket(key, owner string) uint64 {"; internal/flags/configprovider.go:112 — "if b < sum {"; internal/flags/configprovider_test.go:86 — "if got := c.Bool(t.Context(), exampleBehavior, ec); got != first {"; internal/flags/configprovider_test.go:101 — "if on < owners*8/100 \|\| on > owners*12/100 {" |  | 3 |
| The evaluation context names the owner, the client and the scope | MET | internal/server/flagctx.go:23 — "if name := strings.ToLower(strings.TrimSpace(info.Name)); name != "" {"; internal/server/flagctx.go:41 — "client = flags.ClientConsole"; internal/flags/flags.go:43 — "return openfeature.NewEvaluationContext(c.Owner, map[string]any{attrClient: c.Client, attrScope: c.Scope})"; internal/server/flagctx_test.go:59 — "{"console", flagContextConnect(connectContext(auth.LaneCookie, "a@example.com"), ""), true},"; internal/server/flagctx_test.go:99 — "if fc.Bool(t.Context(), laneFlag, flagContextConnect(connectContext(auth.LaneCookie, "a@example.com"), "")) {" |  | 3 |
| Invalid flag configuration stops the start | MET | internal/flags/config.go:97 — "if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {"; internal/flags/config.go:72 — "errs = append(errs, fmt.Errorf("%s: flag %q: %w", EnvKey, key, err))"; cmd/engram/serve.go:143 — "return usageErrorf("%w", err)"; internal/flags/config_test.go:53 — "assertErr(t, err, tc.want)"; cmd/engram/serve_flags_test.go:30 — "if got := exitCodeFromError(err); got != exitUsage {" |  | 3 |
| The OFREP provider is opt-in | MET | internal/flags/ofrep.go:22 — "opts = append(opts, ofrep.WithBearerToken(token))"; internal/flags/flags.go:94 — "provider = newOFREPProvider(opts.OFREPURL, opts.OFREPToken)"; internal/flags/ofrep_test.go:100 — "if c.Bool(t.Context(), exampleBehavior, ec) {"; internal/flags/ofrep_test.go:112 — "want := map[string]any{"targetingKey": "a@example.com", "client": "console", "scope": "repo:github.com/x/y"}" |  | 3 |
| Invalid provider configuration stops the start | PARTIAL | internal/flags/flags.go:84 — "cfg, err := ParseRules(opts.Rules, decls)"; internal/config/validate.go:634 — "errs = append(errs, errors.New("ENGRAM_FLAGS and ENGRAM_FLAGS_PROVIDER=ofrep cannot be set together: the OFREP service h"; internal/server/tools.go:248 — "if err := cfg.Validate(); err != nil {"; internal/config/flags_config_test.go:52 — "err := c.Validate()" | Serve runs flags.New before Config.Validate. With ofrep and a non-empty ENGRAM_FLAGS, flags.New fails on the undeclared key first and its error never names ENGRAM_FLAGS_PROVIDER (ver-1). The URL scheme check runs only after the listeners bind (ver-2). TestFlagsProviderSettings tests Config.Validate alone, so it cannot see either. | 3 |
| A flag evaluation never fails a request | PARTIAL | internal/flags/flags.go:140 — "v, _ := c.client.BooleanValue(ctx, f.Key, def, ec.evaluationContext())"; internal/flags/flags.go:141 — "if !declaredValue(f.Decl, v) {"; internal/flags/flags_test.go:64 — "if got := newOFREPClient(t, fake.srv.URL, "").String(t.Context(), exampleMode, Context{}); got != "a" {"; internal/flags/ofrep_test.go:149 — "if d := time.Since(start); d > 100*time.Millisecond {"; cmd/engram/serve.go:351 — "registerOpts := []server.RegisterOption{server.WithFlags(in.flags)}" | Three scenarios hold, and tests assert them. For 'Ready without the service', the code reading supports the THEN: flags.New is the only flag step before listen, and the flag client reaches only server.WithFlags, not the startup gate. But no test starts serve with the OFREP service down and asserts GET /readyz 200. The subtest with that title asserts only that New returns (ver-2). | 3 |
| Flag evaluations appear in telemetry | MET | internal/flags/telemetry.go:27 — "return []openfeature.Hook{metrics, redactingTracesHook{inner: otelhook.NewTracesHook()}}, nil"; internal/flags/telemetry.go:49 — "delete(details.FlagMetadata, flagMetaContextID)"; cmd/engram/serve.go:135 — "flagClient, err := flags.New(context.Background(), flags.Declared, flags.Options{"; internal/flags/telemetry_test.go:83 — "if totals[name] != 1 {"; internal/flags/telemetry_test.go:96 — "if totals["feature_flag.evaluation_error_total"] != 1 {"; internal/flags/telemetry_test.go:108 — "assertNoSecret(t, append(values, eventValues(r)...), ec)" |  | 3 |
| A design invariant is never a flag | PARTIAL | internal/flags/registry.go:46 — "var Declared = []Decl{}"; internal/flags/config_test.go:36 — "{"Configuration cannot turn off consent", `{"consent.elicit":{"default":"off"}}`, []string{"ENGRAM_FLAGS", "consent.elic"; cmd/engram/serve_flags_test.go:30 — "if got := exitCodeFromError(err); got != exitUsage {"; docs-site/src/content/docs/contributing/feature-flags.md:18 — "\| Design invariants: no auto-extraction, consent, a worker job never changes content \| Code. Never a flag \|"; docs-site/src/content/docs/contributing/feature-flags.md:22 — "Three design choices are never a flag, and no configuration can turn them off:" | 'Configuration cannot turn off consent' holds and is tested. 'The rule is written down' holds at head: the page has the table of #1108 and names the three invariants. No test asserts that, because design D14 makes it a review step. Under the grading rule, a scenario with no asserting test is below MET. The operator can accept the review step or ask for a docs-content test. | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A flag without a removal condition | internal/flags/registry_test.go: TestValidateDecl/A flag without a removal condition (plus TestDeclared over Declared) | covered | pass | 3 |
| A default variant that is not a variant | internal/flags/registry_test.go: TestValidateDecl/A default variant that is not a variant | covered | pass | 3 |
| A new flag without a docs row | internal/flags/docs_test.go: TestFlagsReferenceDoc/A new flag without a docs row | covered | pass | 3 |
| A row with no declaration | internal/flags/docs_test.go: TestFlagsReferenceDoc/A row with no declaration | covered | pass | 3 |
| A row with another default | internal/flags/docs_test.go: TestFlagsReferenceDoc/A row with another default | covered | pass | 3 |
| Empty configuration | internal/flags/flags_test.go: TestEvaluate/Empty configuration | covered | pass | 3 |
| A kill switch through configuration | internal/flags/flags_test.go: TestEvaluate/A kill switch through configuration | covered | pass | 3 |
| An owner rule | internal/flags/configprovider_test.go: TestConfigRules/An owner rule | covered | pass | 3 |
| Two lists in one rule | internal/flags/configprovider_test.go: TestConfigRules/Two lists in one rule | covered | pass | 3 |
| No rule matches | internal/flags/configprovider_test.go: TestConfigRules/No rule matches | covered | pass | 3 |
| The first matching rule wins | internal/flags/configprovider_test.go: TestConfigRules/The first matching rule wins; internal/flags/property_test.go: TestPropertyFirstMatch | covered | pass | 3 |
| Same owner, same variant | internal/flags/configprovider_test.go: TestSplitWeights/Same owner, same variant; internal/flags/property_test.go: TestPropertySplitStable | covered | pass | 3 |
| The split follows the weights | internal/flags/configprovider_test.go: TestSplitWeights/The split follows the weights | covered | pass | 3 |
| Client value per lane | internal/server/flagctx_test.go: TestFlagContextLanes/Client value per lane | covered | pass | 3 |
| An MCP client without a name | internal/server/flagctx_test.go: TestFlagContextLanes/An MCP client without a name | covered | pass | 3 |
| An anonymous caller | internal/server/flagctx_test.go: TestFlagContextLanes/An anonymous caller | covered | pass | 3 |
| A request that names no scope | internal/server/flagctx_test.go: TestFlagContextLanes/A request that names no scope | covered | pass | 3 |
| Not JSON | internal/flags/config_test.go: TestParseRules/Not JSON; cmd/engram/serve_flags_test.go: TestServeFlagsExit/Not JSON | covered | pass | 3 |
| Trailing data after the object | internal/flags/config_test.go: TestParseRules/Trailing data after the object | covered | pass | 3 |
| An unknown rule field | internal/flags/config_test.go: TestParseRules/An unknown rule field | covered | pass | 3 |
| An undeclared flag | internal/flags/config_test.go: TestParseRules/An undeclared flag; cmd/engram/serve_flags_test.go: TestServeFlagsExit/An undeclared flag | covered | pass | 3 |
| An undeclared variant | internal/flags/config_test.go: TestParseRules/An undeclared variant | covered | pass | 3 |
| An undeclared variant in a rule | internal/flags/config_test.go: TestParseRules/An undeclared variant in a rule | covered | pass | 3 |
| An undeclared variant in a split | internal/flags/config_test.go: TestParseRules/An undeclared variant in a split | covered | pass | 3 |
| A rule with no list | internal/flags/config_test.go: TestParseRules/A rule with no list | covered | pass | 3 |
| An empty list entry | internal/flags/config_test.go: TestParseRules/An empty list entry | covered | pass | 3 |
| An empty list | internal/flags/config_test.go: TestParseRules/An empty list | covered | pass | 3 |
| Both a variant and a split | internal/flags/config_test.go: TestParseRules/Both a variant and a split | covered | pass | 3 |
| Weights that do not sum to 100 | internal/flags/config_test.go: TestParseRules/Weights that do not sum to 100 | covered | pass | 3 |
| Weights that sum to more than 100 | internal/flags/config_test.go: TestParseRules/Weights that sum to more than 100 | covered | pass | 3 |
| A zero weight | internal/flags/config_test.go: TestParseRules/A zero weight and TestParseRules/A zero weight gives every matching caller the other variant | covered | not-run | 3 |
| A negative weight | internal/flags/config_test.go: TestParseRules/A negative weight | covered | pass | 3 |
| A run-time change through the service | internal/flags/ofrep_test.go: TestOFREPProvider/A run-time change through the service | covered | pass | 3 |
| The context reaches the service | internal/flags/ofrep_test.go: TestOFREPProvider/The context reaches the service | covered | pass | 3 |
| An unknown provider | internal/config/flags_config_test.go: TestFlagsProviderSettings/An unknown provider | covered | pass | 3 |
| OFREP without a URL | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP without a URL | covered | pass | 3 |
| A URL that is not http | internal/config/flags_config_test.go: TestFlagsProviderSettings/A URL that is not http | covered | pass | 3 |
| OFREP with an empty object | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP with an empty object | covered | pass | 3 |
| OFREP and configuration rules together | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP and configuration rules together | partial | pass | 3 |
| The flag service is down | internal/flags/flags_test.go: TestEvaluateFailure/The flag service is down | covered | pass | 3 |
| A wrong type from the service | internal/flags/flags_test.go: TestEvaluateFailure/A wrong type from the service; internal/flags/ofrep_test.go: TestOFREPProvider/A wrong type from the service | covered | pass | 3 |
| An undeclared value from the service | internal/flags/flags_test.go: TestEvaluateFailure/An undeclared value from the service; internal/flags/ofrep_test.go: TestOFREPProvider/An undeclared value from the service | covered | pass | 3 |
| Ready without the service | internal/flags/ofrep_test.go: TestNewDoesNotWaitForService; internal/flags/flags_test.go: TestEvaluateFailure/Ready without the service | partial | pass | 3 |
| A counted evaluation | internal/flags/telemetry_test.go: TestFlagTelemetry/A counted evaluation | covered | pass | 3 |
| A failed evaluation is counted | internal/flags/telemetry_test.go: TestFlagTelemetry/A failed evaluation is counted | covered | pass | 3 |
| No owner in telemetry | internal/flags/telemetry_test.go: TestFlagTelemetry/No owner in telemetry; TestFlagTelemetry/no owner from OFREP context metadata | covered | pass | 3 |
| Configuration cannot turn off consent | internal/flags/config_test.go: TestParseRules/Configuration cannot turn off consent; cmd/engram/serve_flags_test.go: TestServeFlagsExit/An undeclared flag | covered | pass | 3 |
| The rule is written down |  | missing | not-run | 3 |

### Not run

- A zero weight: no verification run names this row
- The rule is written down: Design D14 makes this a review step, with no test. At head, docs-site contributing/feature-flags.md holds the table (lines 12-18) and the three invariants (lines 20-26).

## Verification runs

- exit 0: `go mod tidy && go build ./...`
- exit 0: `go test -v ./internal/config -run TestFlagsProviderSettings`
- exit 0: `task lint:markdown`
- exit 0: `go test -v ./internal/flags -run 'TestValidateDecl|TestDeclared'`
- exit 0: `go test -v ./internal/flags -run TestFlagsReferenceDoc`
- exit 0: `go test -v ./internal/flags -run TestParseRules`
- exit 0: `go test ./internal/flags -run '^$' -fuzz FuzzParseRules -fuzztime 60s`
- exit 0: `go test -v ./internal/flags -run 'TestConfigRules|TestSplitWeights'`
- exit 0: `go test -v ./internal/flags -run 'TestPropertyFirstMatch|TestPropertySplitStable'`
- exit 0: `go test -v ./internal/flags -run 'TestEvaluate'`
- exit 0: `go test -v ./internal/flags -run 'TestOFREPProvider|TestNewDoesNotWaitForService'`
- exit 0: `go test -v ./internal/flags -run TestFlagTelemetry`
- exit 0: `go test -v ./internal/server -run TestFlagContextLanes`
- exit 0: `go test -v ./cmd/engram -run TestServeFlagsExit`
- exit 0: `task chart:validate`
- exit 0: `helm template charts/engram --set memory.flagsProvider=ofrep --set memory.flagsOfrep.url=http://flags:8016 | rg 'ENGRAM_FLAGS_PROVIDER|ENGRAM_FLAGS_OFREP_URL'`
- exit 0: `helm template charts/engram | rg -c 'name: ENGRAM_FLAGS,' (prints nothing)`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestValidateDecl$/^A_flag_without_a_removal_condition$'  # TestValidateDecl/A flag without a removal condition`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestValidateDecl$/^A_default_variant_that_is_not_a_variant$'  # TestValidateDecl/A default variant that is not a variant`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagsReferenceDoc$/^A_new_flag_without_a_docs_row$'  # TestFlagsReferenceDoc/A new flag without a docs row`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagsReferenceDoc$/^A_row_with_no_declaration$'  # TestFlagsReferenceDoc/A row with no declaration`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagsReferenceDoc$/^A_row_with_another_default$'  # TestFlagsReferenceDoc/A row with another default`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluate$/^Empty_configuration$'  # TestEvaluate/Empty configuration`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluate$/^A_kill_switch_through_configuration$'  # TestEvaluate/A kill switch through configuration`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestConfigRules$/^An_owner_rule$'  # TestConfigRules/An owner rule`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestConfigRules$/^Two_lists_in_one_rule$'  # TestConfigRules/Two lists in one rule`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestConfigRules$/^No_rule_matches$'  # TestConfigRules/No rule matches`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestConfigRules$/^The_first_matching_rule_wins$'  # TestConfigRules/The first matching rule wins`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestPropertyFirstMatch$'  # TestPropertyFirstMatch`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestSplitWeights$/^Same_owner,_same_variant$'  # TestSplitWeights/Same owner, same variant`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestPropertySplitStable$'  # TestPropertySplitStable`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestSplitWeights$/^The_split_follows_the_weights$'  # TestSplitWeights/The split follows the weights`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFlagContextLanes$/^Client_value_per_lane$'  # TestFlagContextLanes/Client value per lane`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFlagContextLanes$/^An_MCP_client_without_a_name$'  # TestFlagContextLanes/An MCP client without a name`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFlagContextLanes$/^An_anonymous_caller$'  # TestFlagContextLanes/An anonymous caller`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFlagContextLanes$/^A_request_that_names_no_scope$'  # TestFlagContextLanes/A request that names no scope`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^Not_JSON$'  # TestParseRules/Not JSON`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^Not_JSON$'  # TestServeFlagsExit/Not JSON`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^Trailing_data_after_the_object$'  # TestParseRules/Trailing data after the object`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_unknown_rule_field$'  # TestParseRules/An unknown rule field`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_undeclared_flag$'  # TestParseRules/An undeclared flag`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^An_undeclared_flag$'  # TestServeFlagsExit/An undeclared flag`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_undeclared_variant$'  # TestParseRules/An undeclared variant`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_undeclared_variant_in_a_rule$'  # TestParseRules/An undeclared variant in a rule`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_undeclared_variant_in_a_split$'  # TestParseRules/An undeclared variant in a split`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^A_rule_with_no_list$'  # TestParseRules/A rule with no list`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_empty_list_entry$'  # TestParseRules/An empty list entry`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^An_empty_list$'  # TestParseRules/An empty list`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^Both_a_variant_and_a_split$'  # TestParseRules/Both a variant and a split`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^Weights_that_do_not_sum_to_100$'  # TestParseRules/Weights that do not sum to 100`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^Weights_that_sum_to_more_than_100$'  # TestParseRules/Weights that sum to more than 100`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^A_negative_weight$'  # TestParseRules/A negative weight`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestOFREPProvider$/^A_run\-time_change_through_the_service$'  # TestOFREPProvider/A run-time change through the service`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestOFREPProvider$/^The_context_reaches_the_service$'  # TestOFREPProvider/The context reaches the service`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFlagsProviderSettings$/^An_unknown_provider$'  # TestFlagsProviderSettings/An unknown provider`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFlagsProviderSettings$/^OFREP_without_a_URL$'  # TestFlagsProviderSettings/OFREP without a URL`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFlagsProviderSettings$/^A_URL_that_is_not_http$'  # TestFlagsProviderSettings/A URL that is not http`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFlagsProviderSettings$/^OFREP_with_an_empty_object$'  # TestFlagsProviderSettings/OFREP with an empty object`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFlagsProviderSettings$/^OFREP_and_configuration_rules_together$'  # TestFlagsProviderSettings/OFREP and configuration rules together`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluateFailure$/^The_flag_service_is_down$'  # TestEvaluateFailure/The flag service is down`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluateFailure$/^A_wrong_type_from_the_service$'  # TestEvaluateFailure/A wrong type from the service`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestOFREPProvider$/^A_wrong_type_from_the_service$'  # TestOFREPProvider/A wrong type from the service`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluateFailure$/^An_undeclared_value_from_the_service$'  # TestEvaluateFailure/An undeclared value from the service`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestOFREPProvider$/^An_undeclared_value_from_the_service$'  # TestOFREPProvider/An undeclared value from the service`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestNewDoesNotWaitForService$'  # TestNewDoesNotWaitForService`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluateFailure$/^Ready_without_the_service$'  # TestEvaluateFailure/Ready without the service`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^A_counted_evaluation$'  # TestFlagTelemetry/A counted evaluation`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^A_failed_evaluation_is_counted$'  # TestFlagTelemetry/A failed evaluation is counted`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^No_owner_in_telemetry$'  # TestFlagTelemetry/No owner in telemetry`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^no_owner_from_OFREP_context_metadata$'  # TestFlagTelemetry/no owner from OFREP context metadata`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^Configuration_cannot_turn_off_consent$'  # TestParseRules/Configuration cannot turn off consent`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^A_zero_weight$'  # TestParseRules/A zero weight`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestParseRules$/^A_zero_weight_gives_every_matching_caller_the_other_variant$'  # TestParseRules/A zero weight gives every matching caller the other variant`

## Dropped

None.

## Lens notes

- verify: TestPropertyFirstMatch computes the expected variant of a split rule with the production splitVariant (property_test.go:79), so for split rules it checks only which rule fired. The split result itself is pinned by TestSplitWeights, so no finding.
- verify: unlisted-edge: two rows with one key in reference/flags.md pass TestFlagsReferenceDoc, because compareReference keys rows by a map and keeps the last row (docs_test.go:66-69).
- verify: unlisted-edge: a key repeated in the ENGRAM_FLAGS object is decoded into a map, so the last entry silently wins with no error (config.go:49-50).
- verify: Task 6.1 (this review) is open and exempt as the review task.
- verify: TestEvaluateFailure and TestOFREPProvider 'A wrong type from the service' use example.enabled with default off (false, the Go zero value). A Bool that returned false on a type mismatch would pass. A declaration with default on would make the subtest able to fail for the reason it names.
- verify: unlisted-edge: an OFREP service error whose errorDetails hold the targeting key, client or scope reaches error.message on the error counter and the span event. ver-1 raises it against the requirement and I5.
- verify: Prior rows R-4 (undeclared value from the service) and R-9 (readiness test without a flag client) are checked at head. R-4 is fixed: flags.go compares the SDK value with the declared variants. R-9's original defect is gone because TestNewDoesNotWaitForService exercises flags.New. The readiness THEN is still not asserted by any test, which ver-2 raises as a new finding.
- verify: Invariants I1, I5 and I6 have their Enforced paths and Test names at head. I5 has the gap in ver-1.
- verify: Task 6.1 is this review, so it stays open by design.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: The flags reference lists every declared flag"],"IF the page and the declarations differ, THEN `task` SHALL fail."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | No decision produces the reference-page gate the requirement asks for. The map row names D3 and D11, which do not design reference/flags.md. The only gate design (D13, after decisions_docs_test.go) checks that each name has a row, so a row with a wrong type, variants, default, issue or removal condition, or a row for a removed flag, passes task. |
| R-2 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The configuration provider is the SDK in-memory provider"],"When no rule matches, it returns no value, and the provider falls back to the default variant with the reason `STATIC`."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | D5 relies on memprovider falling back to the default variant when the ContextEvaluator returns no value. As far as I know, memprovider returns whatever the ContextEvaluator returns. A nil value then fails the type check, so the SDK returns the declared default as a TYPE_MISMATCH error. If ENGRAM_FLAGS overrides the default and no rule matches, the caller gets the declared default, not the configured one, and the miss counts in evaluation_error_total instead of success. |
| R-3 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D9: Telemetry through the contrib OpenTelemetry hooks"],"Neither hook reads the evaluation context, and the metadata dimension option stays off."] | resolved | resolved in round 3 from fixed c4a98af371e2113b354dfa457008bfa86c3733a7 | 2 |  | severity? blocker 0.79 | D9 says the contrib traces hook never reads the evaluation context. The design contradicts itself here. Risks says the traces hook emits feature_flag.context.id from the flag metadata contextId, which is how the SDK telemetry.CreateEvaluationEvent builds that attribute. D9 rejects that same function because it sets context.id to the targeting key. If the v0.3.8 hook builds its event this way, every traced evaluation exports the owner under any provider. |
| R-4 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"Every evaluation returns a declared variant of its flag, whatever the configuration or the provider answer."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  | severity? blocker 0.60 | I1 claims every evaluation returns a declared variant whatever the provider answers, but D1 only covers SDK error paths; an OFREP answer of the right type that is no declared variant value (any string for a string flag, or the missing value of a one-variant bool flag) passes through unchecked, and TestEvaluateFailure tests only a refused service and a wrong type. |
| R-5 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: Invalid flag configuration stops the start"],"SHALL name `ENGRAM_FLAGS` and the flag key at fault."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | D4 decodes the whole ENGRAM_FLAGS object with one DisallowUnknownFields decoder; a probe of that shape on a rule field typo (`owner` for `owners`) returned only `json: unknown field "owner"`, which names neither ENGRAM_FLAGS nor the flag key, and no TestParseRules subtest passes an unknown field. |
| R-6 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Requirement: Invalid flag configuration stops the start"],"IF `ENGRAM_FLAGS` is not valid, THEN `engram serve` SHALL exit 2 before it listens."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  | severity? blocker 0.81 | json.Decoder.Decode, which DisallowUnknownFields requires, stops after the first JSON value: a probe accepted `{"example.behavior":{"default":"off"}} trailing` with a nil error, so an ENGRAM_FLAGS value that is not valid JSON starts the server; the only invalid-JSON test value is `on`. |
| R-7 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Scenario: Weights that do not sum to 100"],"a rule of `example.behavior` splits `on` 30 and `off` 60"] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | The only planned weight-sum rejection is 30+60, below 100; no subtest passes a sum one past 100 without a negative weight, so a check written as `sum < 100` passes TestParseRules and accepts on 60 off 50, which the D6 walk then serves as 60/40. |
| R-8 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Scenario: An undeclared variant"],"`ENGRAM_FLAGS` sets `example.behavior` to the variant `maybe`"] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | The undeclared-variant scenario sets only the flag's configured default to `maybe`; a rule `variant` and a split variant name are separate parse paths, and TestParseRules plans one subtest per scenario, so an undeclared name in a rule or a split is never tested in `task` (FuzzParseRules runs only its seeds there). |
| R-9 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/feature-flags/spec.md","Scenario: Ready without the service"],"`GET /readyz` answers HTTP 200"] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | Scenario 'Ready without the service' (and I6) is planned as a TestStartupGate subtest, but TestStartupGate drives a bare startupGate and healthLoop with no flag client, so it passes whether or not flags.New blocks on the OFREP service. |
| R-10 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","5. Server wiring"],"It uses a real `mcp.CallToolRequest` and Connect contexts that `withConnectLane` stamps."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | Task 5.1 builds the per-lane evaluation context in internal/server and names no flag client, rule or split, but the THEN of 'Client value per lane' and 'An anonymous caller' is an evaluated variant (rule match per lane, same split variant for every anonymous call). |
| R-11 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: The flags reference lists every declared flag"],"differ, THEN `task` SHALL fail."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | The requirement fails `task` when the page and the declarations differ, but task 2.2 tests only a declaration with no row, after a docs test whose helper checks one direction; a stale row for a removed flag, or a row whose default or removal condition differs, passes. |
| R-12 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D7: The OFREP provider is opt-in"],"`ofrep` and a non-empty `ENGRAM_FLAGS` are not set together."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  |  | D7 rejects ofrep with a non-empty ENGRAM_FLAGS, but nothing defines whether `{}` is empty; task 5.3 renders the chart with ofrep and `memory.flags={}`, and if the chart renders that map with toJson the pod gets ENGRAM_FLAGS=`{}` and exits 2. No TestFlagsProviderSettings subtest passes `{}`. |
| R-13 | 1 | 3 | suggestion | in-change |  | ["artifact",["specs/feature-flags/spec.md","Requirement: A configuration rule targets owner, client and scope"],"A rule in `ENGRAM_FLAGS` SHALL hold one or more of an owner list, a client list and a scope list."] | resolved | resolved in round 3 from fixed 13d80182b4982ad554fbb1fa476569c72303a60e | 1 |  | severity? should-fix 0.68 | A rule list that is present and empty, `"owners": []`, decodes to an empty slice (probe); no scenario says whether it is 'no list' (exit 2), a list that never matches, or no restriction, and Not covered does not list it. |
| R-14 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-approach partial"] | accepted | ticket: none; reason: The lens could not read the module source. The controller read go-sdk v1.20.0 memprovider and the v0.3.8 traces hook at their tags for R-2 and R-3. |  |  |  | lens plan-approach reported partial, gaps: 1 |
| R-15 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Scenario: OFREP and configuration rules together"],"**THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS` and `ENGRAM_FLAGS_PROVIDER`"] | fixed | 6fb00234774f46364f01fb448967fb5278bae832 | 3 |  |  | Under ENGRAM_FLAGS_PROVIDER=ofrep, flags.New parses ENGRAM_FLAGS before it checks the conflict, and Declared is empty, so every non-empty ENGRAM_FLAGS fails with 'ENGRAM_FLAGS: flag "x" is not declared' and serve exits 2 with no mention of ENGRAM_FLAGS_PROVIDER. Config.Validate, which names both keys, runs only in server.Register after flags.New has already failed. TestFlagsProviderSettings calls Config.Validate directly, so it passes while serve breaks the scenario. |
| R-16 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","6. Integration"],"- [ ] 6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none"] | fixed | 6168b2d47f906b048d8c33628894e16707d89dcb | 3 |  |  | Task 6.2 is not done; its step is the full gate run, not this review or the archive. |
| R-17 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","6. Integration"],"6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none"] | fixed | 6168b2d47f906b048d8c33628894e16707d89dcb | 3 |  |  | Task 6.2 is not done. It is a gate run, not this review or the archive, and no verification run recorded `task` on its own. |
| R-18 | 3 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: Invalid provider configuration stops the start"],"IF the provider configuration is not valid, THEN `engram serve` SHALL exit 2 before it listens,"] | fixed | 6fb00234774f46364f01fb448967fb5278bae832 | 3 |  | severity? blocker 0.64 | The http/https scheme and host check of ENGRAM_FLAGS_OFREP_URL lives only in Config.Validate, which serve runs inside server.Register after listenAll. flags.New checks only that the URL is non-empty, so with ftp://flags.example.com the server binds its listeners first and exits 2 only during provisioning, against 'exit 2 before it listens'. |
| R-19 | 3 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Requirement: Flag evaluations appear in telemetry"],"No metric attribute or span event SHALL carry the owner, the client or the scope value."] | fixed | 14b43a5c6e01f79ff4f7de8eb1111e6e561da58c | 3 |  | severity? blocker 0.82 | On a failed evaluation the contrib hooks record the provider's error text as error.message, on the error counter and on the span event. redactingTracesHook strips only the evaluation context and contextId, and the metrics hook is not wrapped. Under OFREP that text is the service's errorDetails, so a service that echoes the targeting key, client or scope in an error puts the owner into telemetry, against the requirement and I5. The attribute is also outside the attribute set that the requirement and D9 name (key and provider, plus variant and reason on success). |
| R-20 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/flags/flags_test.go",71] | fixed | bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | The subtest titled 'Ready without the service' only builds an OFREP client against a refused URL and asserts that New returns no error. The scenario's THEN is that GET /readyz answers HTTP 200 when engram serve starts with the service down. No test reaches serve or /readyz with the OFREP provider. TestNewDoesNotWaitForService proves only that New does not block. |
| R-21 | 3 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A zero weight"] | refuted | The matrix cell joins two subtest ids with 'and', so no single run can match it. TestParseRules/A zero weight and TestParseRules/A zero weight gives every matching caller the other variant each ran alone at head and passed (verification-runs.txt). |  |  |  | covered row 'A zero weight' has no verification run |
| R-22 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Invalid provider configuration stops the start"] | fixed | 6fb00234774f46364f01fb448967fb5278bae832 | 3 |  |  | the requirement 'Invalid provider configuration stops the start' is PARTIAL: Serve runs flags.New before Config.Validate. With ofrep and a non-empty ENGRAM_FLAGS, flags.New fails on the undeclared key first and its error never names ENGRAM_FLAGS_PROVIDER (ver-1). The URL scheme check runs only after the listeners bind (ver-2). TestFlagsProviderSettings tests Config.Validate alone, so it cannot see either. |
| R-23 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A flag evaluation never fails a request"] | fixed | bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | the requirement 'A flag evaluation never fails a request' is PARTIAL: Three scenarios hold, and tests assert them. For 'Ready without the service', the code reading supports the THEN: flags.New is the only flag step before listen, and the flag client reaches only server.WithFlags, not the startup gate. But no test starts serve with the OFREP service down and asserts GET /readyz 200. The subtest with that title asserts only that New returns (ver-2). |
| R-24 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A design invariant is never a flag"] | fixed | bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | the requirement 'A design invariant is never a flag' is PARTIAL: 'Configuration cannot turn off consent' holds and is tested. 'The rule is written down' holds at head: the page has the table of #1108 and names the three invariants. No test asserts that, because design D14 makes it a review step. Under the grading rule, a scenario with no asserting test is below MET. The operator can accept the review step or ask for a docs-content test. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 62505108ee993816d50379b853676fb5b0793941 |
| Taskfile.yaml | a99b4b1cd72f0aa8fb4df469d2b4988474c5e678 |
| charts/engram/templates/_helpers.tpl | ef2d94483125666485b44a30d283a669f7bcaa73 |
| charts/engram/values.yaml | c01aa3b84029fdc0c67b09ac4d92a1fd179eb5c4 |
| cmd/engram/serve.go | f2641902649ffdeb23de8c924cbc0a19b69a6425 |
| cmd/engram/serve_flags_test.go | 6495692f8284c159de8ba3d14cdde04366aa2606 |
| docs-site/src/content/docs/contributing/feature-flags.md | 91ee0c66548856658e3da504a204bd4c3b71f23e |
| docs-site/src/content/docs/guides/configure.md | 21009e608c66df5c4994e5734d0c390aafb11a11 |
| docs-site/src/content/docs/guides/deploy.md | dd3183289183ba075fce44adfab18d1338d7401b |
| docs-site/src/content/docs/reference/flags.md | 14b850055358e320384c3cdfdc061d8f9b0a1ff6 |
| go.mod | ee02e5fa053ffa3bed4628b9c5f1d5f81f7600bf |
| go.sum | 2886cfc4a7ebd63b73a4a709fd0a5c23ec308682 |
| internal/config/config.go | 62ff3c53faebb5a7575c70c32a01da1f6ff7e52d |
| internal/config/flags_config_test.go | e34539bc888fe2137c847bd8f2cc1e96a99816c0 |
| internal/config/registry.go | dc661e472df4500d0f76d3f85d12459bff814a9c |
| internal/config/validate.go | 955c50e94a7e41da976db2ecbbcf7a81e0f9ade2 |
| internal/flags/config.go | a006297319f94eae6aadb199c8cdf59192aad19e |
| internal/flags/config_test.go | 2683d8836e21e4e235be5b1e12c722c7c115df7f |
| internal/flags/configprovider.go | 1b23e29fb35f5b8ccb05e2e160c2aa04491db74f |
| internal/flags/configprovider_test.go | 49a7f10266bca5b86e0419e3373c34d0db00a9a1 |
| internal/flags/docs_test.go | 33bf34d39eb9289f36bbf2cdd68568e48b14ccc8 |
| internal/flags/flags.go | 5df4bbbaada15395b3c069a4a93775dd66b15994 |
| internal/flags/flags_test.go | 3dcf00e0315eea5a5a0bdc935b12b3cdb8a59c78 |
| internal/flags/fuzz_test.go | 25ab01d50c92f88471eaaf4c66cdd1d6e614ff2c |
| internal/flags/helpers_test.go | 8ceceb99380daef8a6d60e292516b6e2be471b3d |
| internal/flags/ofrep.go | 0004c37a8c615a8533da2d4a86647c2ff5f147e8 |
| internal/flags/ofrep_test.go | b13298268b02776f29d1bd27d60d427c227635fb |
| internal/flags/property_test.go | 597808165970ddad6dec63a9cb4cdf1d2ac02bfb |
| internal/flags/registry.go | 396547244e3e3ac29227c336e9fd1034378ffe56 |
| internal/flags/registry_test.go | e450e5575c952fbcd7392cd6bba89c3f38c85d8d |
| internal/flags/telemetry.go | 5cdb4919702879f9dfc74c602ad467de708fe220 |
| internal/flags/telemetry_test.go | 25b3aec26572dc93a459b38e8530f8dd860ff53d |
| internal/server/flagctx.go | 9e762effdf4884dc9edaefdd8c81fd11bb179ac6 |
| internal/server/flagctx_test.go | d6b34f34aae852cedd634ed8f15349f757394348 |
| internal/server/tools.go | b62a437da85e0040dcc4611194f0df4ae69f1331 |
| openspec/changes/openfeature-flags/.openspec.yaml | cd23f1115d1f5453050854107939d5500aab047c |
| openspec/changes/openfeature-flags/clarify.md | d0f1f6e8880dd2ee934b6a539099759f58ffadfb |
| openspec/changes/openfeature-flags/design.md | eb0f3be0432ff36ceaab7800f4c53e1d1fe8534f |
| openspec/changes/openfeature-flags/proposal.md | 897d9d5fd136829cbe03fe7f5abcedbcd809e580 |
| openspec/changes/openfeature-flags/specs/feature-flags/spec.md | c3b873e6f6af1fe739765a98147af28e9fd110d0 |
| openspec/changes/openfeature-flags/tasks.md | sha256:4d1c488d8bd0c60e1b38425ad03daee03df4bb7dc4a45d107fa86a576b709fd6 |
| openspec/review.json | absent |

## Plan review (2026-12-01)

Verdict approve at head 13d80182b4982ad554fbb1fa476569c72303a60e.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
