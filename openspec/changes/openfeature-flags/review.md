---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T16:28:52+00:00
head: dadba066f0b42fcc467b35d33f22b1ed1473710e
round: 6
next_id: 27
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
| R-25 | verify | blocker | in-change | I5 names internal/flags/telemetry.go as its enforcement, but telemetry.go only hides the evaluation context from the traces hook. The parts of I5 that keep a provider's flag metadata contextId, value, variant and error message out of the span event and the error counter live in internal/flags/guard.go (declaredProvider), which I5 does not name. Without guard.go, the contrib traces hook still sets feature_flag.context.id from an OFREP metadata contextId, and the metrics hook records the provider error text as error.message. | design.md > Invariants — "I5: No telemetry attribute carries the owner, client or scope value, under either provider. Enforced: `internal/flags/te" | Change the Enforced: path of I5 in design.md to name both internal/flags/telemetry.go (redactingTracesHook) and internal/flags/guard.go (declaredProvider). |  | severity? should-fix 0.73 | wrong-behaviour |
| R-26 | verify | blocker | in-change | I1 names internal/flags/flags.go as its enforcement, but flags.go returns the provider value unchecked when the SDK reports no error. The check that an answer of the right type is a declared variant value lives in internal/flags/guard.go (variantName turns it into TYPE_MISMATCH). D1 still says the client compares the value after the SDK call, which the code does not do there. | design.md > Invariants — "I1: Every evaluation returns a declared variant value of its flag, whatever the configuration or the provider answer. En" | Change the Enforced: path of I1 to name internal/flags/flags.go and internal/flags/guard.go, and make the D1 sentence say that declaredProvider performs the declared-value check. |  | severity? should-fix 0.69 | wrong-behaviour |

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
| 4 | implementation | retry | 4547c1e9af4034141a4244530f585f3f4b1bcdc1 | fef9620f7d728331fbefdc077b2b83d5a83068bcb5b87b14f43fabd82e632a55 | 257bc227dde7 | changes-requested | 0 | 1 | 1 | 8 |  |
| 5 | implementation | retry | befc833722ac588e8f6b147ff89e6f65a5633960 | 9b7e393c8a7d44c61ea16eb83d969868a2d239a26d4a28c4b60fdce20dd59c14 | 257bc227dde7 | approve-with-notes | 0 | 1 | 0 | 1 |  |
| 6 | implementation | pass | dadba066f0b42fcc467b35d33f22b1ed1473710e | bff68d933785b0b7f43fb3580d70ccbe46fdc09454f7c99718cfdfa924eba7b5 | 257bc227dde7 | changes-requested | 2 | 0 | 0 | 0 | suite-review fixes changed 24 reviewed files after round 5 |

## Judge

judge: 4 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Each flag declares its owner and its end | MET | internal/flags/registry.go:94 — "if strings.TrimSpace(d.RemoveWhen) == "" {"; internal/flags/registry.go:88 — "if _, ok := d.Variants[d.Default]; !ok {"; internal/flags/registry.go:100 — "return fmt.Errorf("flag %q: %s", d.Key, strings.Join(problems, "; "))"; internal/flags/registry_test.go:20 — "{"A flag without a removal condition", func(d *Decl) { d.RemoveWhen = " " }, []string{"example.mode", "removal condition"; internal/flags/registry_test.go:44 — "if err := Validate(Declared); err != nil {" |  | 6 |
| The flags reference lists every declared flag | MET | internal/flags/docs_test.go:76 — "out = append(out, fmt.Sprintf("%s: declared but has no row", d.Key))"; internal/flags/docs_test.go:94 — "out = append(out, fmt.Sprintf("%s: has a row but no declaration", r.Key))"; internal/flags/docs_test.go:113 — "for _, m := range compareReference(rows, Declared) {"; internal/flags/docs_test.go:141 — "{"A row with another default", page(other), []Decl{exampleMode.Decl}, []string{"example.mode", "column default"}}," |  | 6 |
| An unconfigured flag resolves to its default variant | MET | internal/flags/configprovider.go:27 — "def := d.Default"; internal/flags/flags_test.go:28 — "if !c.Bool(t.Context(), exampleBehavior, ec) \|\| c.Bool(t.Context(), exampleEnabled, ec) \|\| c.String(t.Context(), example" |  | 6 |
| The configuration provider is the default | MET | internal/flags/flags.go:85 — "case "", ProviderConfig:"; internal/config/registry.go:176 — "{Key: "flags.provider", Env: "ENGRAM_FLAGS_PROVIDER", Default: "config"},"; internal/flags/flags_test.go:37 — "Rules: `{"example.behavior":{"default":"off"}}`, OFREPURL: refusingURL(t), MeterProvider: noop.NewMeterProvider()," |  | 6 |
| A configuration rule targets owner, client and scope | MET | internal/flags/configprovider.go:78 — "return listHolds(r.Owners, c.Owner) && listHolds(r.Clients, c.Client) && listHolds(r.Scopes, c.Scope)"; internal/flags/configprovider.go:56 — "variant, reason = def, openfeature.DefaultReason"; internal/flags/configprovider_test.go:59 — "if got := variantOf(c.Bool(t.Context(), exampleBehavior, p.ec)); got != p.want {"; internal/flags/property_test.go:76 — "if i := refFirstMatch(rules, ec); i >= 0 {" |  | 6 |
| A percentage split is stable per owner | MET | internal/flags/configprovider.go:97 — "return h.Sum64() % 100"; internal/flags/configprovider_test.go:103 — "if got := c.Bool(t.Context(), exampleBehavior, ec); got != first {"; internal/flags/configprovider_test.go:118 — "if on < owners*8/100 \|\| on > owners*12/100 {" |  | 6 |
| The evaluation context names the owner, the client and the scope | MET | internal/server/flagctx.go:23 — "if name := strings.ToLower(strings.TrimSpace(info.Name)); name != "" {"; internal/server/flagctx.go:41 — "case auth.LaneCookie:"; internal/flags/flags.go:43 — "func ServerContext() Context { return Context{Client: ClientServer} }"; internal/server/flagctx_test.go:64 — "if got := fc.Bool(t.Context(), laneFlag, tc.ec); got != tc.want {"; internal/server/flagctx_test.go:99 — "if fc.Bool(t.Context(), laneFlag, flagContextConnect(connectContext(auth.LaneCookie, "a@example.com"), "")) {" |  | 6 |
| Invalid flag configuration stops the start | MET | internal/flags/config.go:72 — "errs = append(errs, fmt.Errorf("%s: flag %q: %w", EnvKey, key, err))"; internal/flags/config.go:112 — "if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {"; cmd/engram/serve.go:149 — "return usageErrorf("%w", err)"; internal/flags/config_test.go:53 — "assertErr(t, err, tc.want)"; cmd/engram/serve_flags_test.go:40 — "if got := exitCodeFromError(err); got != exitUsage {" |  | 6 |
| The OFREP provider is opt-in | MET | internal/flags/ofrep.go:22 — "opts = append(opts, ofrep.WithBearerToken(token))"; internal/flags/flags.go:46 — "return openfeature.NewEvaluationContext(c.Owner, map[string]any{attrClient: c.Client, attrScope: c.Scope})"; internal/flags/ofrep_test.go:111 — "if c.Bool(t.Context(), exampleBehavior, ec) {"; internal/flags/ofrep_test.go:123 — "want := map[string]any{"targetingKey": "a@example.com", "client": "console", "scope": "repo:github.com/x/y"}" |  | 6 |
| Invalid provider configuration stops the start | MET | cmd/engram/serve.go:137 — "if err := cfg.Flags.Validate(); err != nil {"; internal/config/validate.go:640 — "case u.Scheme != "http" && u.Scheme != "https":"; internal/config/validate.go:645 — "if !flags.RulesEmpty(f.Rules) {"; internal/config/flags_config_test.go:53 — "err := c.Validate()"; cmd/engram/serve_flags_test.go:26 — "}, []string{"ENGRAM_FLAGS and", "ENGRAM_FLAGS_PROVIDER"}}," |  | 6 |
| A flag evaluation never fails a request | MET | internal/flags/flags.go:158 — "if err != nil {"; internal/flags/guard.go:47 — "if !ok {"; internal/flags/flags_test.go:67 — "if got := newOFREPClient(t, fake.srv.URL, "").String(t.Context(), exampleMode, Context{}); got != "a" {"; internal/flags/flags_test.go:55 — "if !c.Bool(t.Context(), exampleBehavior, Context{Owner: "a@example.com"}) {"; internal/e2e/flags_test.go:23 — "if got := get(t, srv.baseURL()+"/readyz"); got != http.StatusOK {"; internal/flags/ofrep_test.go:160 — "if d := time.Since(start); d > 100*time.Millisecond {" |  | 6 |
| Flag evaluations appear in telemetry | MET | internal/flags/telemetry.go:27 — "return []openfeature.Hook{metrics, redactingTracesHook{inner: otelhook.NewTracesHook()}}, nil"; internal/flags/guard.go:83 — "const errorMessage = "flag evaluation failed""; internal/flags/telemetry_test.go:91 — "if totals[name] != 1 {"; internal/flags/telemetry_test.go:104 — "if totals["feature_flag.evaluation_error_total"] != 1 {"; internal/flags/telemetry_test.go:116 — "assertNoSecret(t, append(values, eventValues(r)...), ec)" |  | 6 |
| A design invariant is never a flag | MET | internal/flags/config.go:67 — "errs = append(errs, fmt.Errorf("%s: flag %q is not declared", EnvKey, key))"; docs-site/src/content/docs/contributing/feature-flags.md:18 — "\| Design invariants: no auto-extraction, consent, a worker job never changes content \| Code. Never a flag \|"; internal/flags/config_test.go:36 — "{"Configuration cannot turn off consent", `{"consent.elicit":{"default":"off"}}`, []string{"ENGRAM_FLAGS", "consent.elic"; internal/flags/docs_test.go:190 — "if !strings.Contains(section, item) \|\| !strings.Contains(section, phrase) {"; cmd/engram/serve_flags_test.go:40 — "if got := exitCodeFromError(err); got != exitUsage {" |  | 6 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A flag without a removal condition | internal/flags/registry_test.go: TestValidateDecl/A flag without a removal condition | covered | pass | 6 |
| A default variant that is not a variant | internal/flags/registry_test.go: TestValidateDecl/A default variant that is not a variant | covered | pass | 6 |
| A new flag without a docs row | internal/flags/docs_test.go: TestFlagsReferenceDoc/A new flag without a docs row | covered | pass | 6 |
| A row with no declaration | internal/flags/docs_test.go: TestFlagsReferenceDoc/A row with no declaration | covered | pass | 6 |
| A row with another default | internal/flags/docs_test.go: TestFlagsReferenceDoc/A row with another default | covered | pass | 6 |
| Empty configuration | internal/flags/flags_test.go: TestEvaluate/Empty configuration | covered | pass | 6 |
| A kill switch through configuration | internal/flags/flags_test.go: TestEvaluate/A kill switch through configuration | covered | pass | 6 |
| An owner rule | internal/flags/configprovider_test.go: TestConfigRules/An owner rule | covered | pass | 6 |
| Two lists in one rule | internal/flags/configprovider_test.go: TestConfigRules/Two lists in one rule | covered | pass | 6 |
| No rule matches | internal/flags/configprovider_test.go: TestConfigRules/No rule matches | covered | pass | 6 |
| The first matching rule wins | internal/flags/configprovider_test.go: TestConfigRules/The first matching rule wins; internal/flags/property_test.go: TestPropertyFirstMatch | covered | pass | 6 |
| Same owner, same variant | internal/flags/configprovider_test.go: TestSplitWeights/Same owner, same variant; internal/flags/property_test.go: TestPropertySplitStable | covered | pass | 6 |
| The split follows the weights | internal/flags/configprovider_test.go: TestSplitWeights/The split follows the weights | covered | pass | 6 |
| Client value per lane | internal/server/flagctx_test.go: TestFlagContextLanes/Client value per lane | covered | pass | 6 |
| An MCP client without a name | internal/server/flagctx_test.go: TestFlagContextLanes/An MCP client without a name | covered | pass | 6 |
| An anonymous caller | internal/server/flagctx_test.go: TestFlagContextLanes/An anonymous caller | covered | pass | 6 |
| A request that names no scope | internal/server/flagctx_test.go: TestFlagContextLanes/A request that names no scope | covered | pass | 6 |
| Not JSON | internal/flags/config_test.go: TestParseRules/Not JSON; cmd/engram/serve_flags_test.go: TestServeFlagsExit/Not JSON | covered | pass | 6 |
| Trailing data after the object | internal/flags/config_test.go: TestParseRules/Trailing data after the object | covered | pass | 6 |
| An unknown rule field | internal/flags/config_test.go: TestParseRules/An unknown rule field | covered | pass | 6 |
| An undeclared flag | internal/flags/config_test.go: TestParseRules/An undeclared flag; cmd/engram/serve_flags_test.go: TestServeFlagsExit/An undeclared flag | covered | pass | 6 |
| An undeclared variant | internal/flags/config_test.go: TestParseRules/An undeclared variant | covered | pass | 6 |
| An undeclared variant in a rule | internal/flags/config_test.go: TestParseRules/An undeclared variant in a rule | covered | pass | 6 |
| An undeclared variant in a split | internal/flags/config_test.go: TestParseRules/An undeclared variant in a split | covered | pass | 6 |
| A rule with no list | internal/flags/config_test.go: TestParseRules/A rule with no list | covered | pass | 6 |
| An empty list entry | internal/flags/config_test.go: TestParseRules/An empty list entry | covered | pass | 6 |
| An empty list | internal/flags/config_test.go: TestParseRules/An empty list | covered | pass | 6 |
| Both a variant and a split | internal/flags/config_test.go: TestParseRules/Both a variant and a split | covered | pass | 6 |
| Weights that do not sum to 100 | internal/flags/config_test.go: TestParseRules/Weights that do not sum to 100 | covered | pass | 6 |
| Weights that sum to more than 100 | internal/flags/config_test.go: TestParseRules/Weights that sum to more than 100 | covered | pass | 6 |
| A zero weight | internal/flags/config_test.go: TestParseRules/A zero weight; TestParseRules/A zero weight gives every matching caller the other variant | covered | pass | 6 |
| A negative weight | internal/flags/config_test.go: TestParseRules/A negative weight | covered | pass | 6 |
| A run-time change through the service | internal/flags/ofrep_test.go: TestOFREPProvider/A run-time change through the service | covered | pass | 6 |
| The context reaches the service | internal/flags/ofrep_test.go: TestOFREPProvider/The context reaches the service | covered | pass | 6 |
| An unknown provider | internal/config/flags_config_test.go: TestFlagsProviderSettings/An unknown provider | covered | pass | 6 |
| OFREP without a URL | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP without a URL | covered | pass | 6 |
| A URL that is not http | internal/config/flags_config_test.go: TestFlagsProviderSettings/A URL that is not http; cmd/engram/serve_flags_test.go: TestServeFlagsExit/A URL that is not http | covered | pass | 6 |
| OFREP with an empty object | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP with an empty object; internal/e2e/flags_test.go: TestServeOFREPWithEmptyRules | covered | pass | 6 |
| OFREP and configuration rules together | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP and configuration rules together; cmd/engram/serve_flags_test.go: TestServeFlagsExit/OFREP and configuration rules together | covered | pass | 6 |
| The flag service is down | internal/flags/flags_test.go: TestEvaluateFailure/The flag service is down | covered | pass | 6 |
| A wrong type from the service | internal/flags/flags_test.go: TestEvaluateFailure/A wrong type from the service; internal/flags/ofrep_test.go: TestOFREPProvider/A wrong type from the service | covered | pass | 6 |
| An undeclared value from the service | internal/flags/flags_test.go: TestEvaluateFailure/An undeclared value from the service; internal/flags/ofrep_test.go: TestOFREPProvider/An undeclared value from the service | covered | pass | 6 |
| Ready without the service | internal/e2e/flags_test.go: TestServeReadyWithoutFlagService | covered | pass | 6 |
| A counted evaluation | internal/flags/telemetry_test.go: TestFlagTelemetry/A counted evaluation | covered | pass | 6 |
| A failed evaluation is counted | internal/flags/telemetry_test.go: TestFlagTelemetry/A failed evaluation is counted | covered | pass | 6 |
| No owner in telemetry | internal/flags/telemetry_test.go: TestFlagTelemetry/No owner in telemetry (plus the three OFREP no-owner subtests) | covered | pass | 6 |
| Configuration cannot turn off consent | internal/flags/config_test.go: TestParseRules/Configuration cannot turn off consent; cmd/engram/serve_flags_test.go: TestServeFlagsExit/An undeclared flag | covered | pass | 6 |
| The rule is written down | internal/flags/docs_test.go: TestFeatureFlagsPage | covered | pass | 6 |

### Not run

None.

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
- exit 0: `go test -v ./internal/flags -run TestFeatureFlagsPage`
- exit 0: `go test -v ./internal/e2e -run TestServeReadyWithoutFlagService`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^no_owner_from_an_OFREP_error_message$'  # TestFlagTelemetry/no owner from an OFREP error message`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^OFREP_and_configuration_rules_together$'  # TestServeFlagsExit/OFREP and configuration rules together`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^A_URL_that_is_not_http$'  # TestServeFlagsExit/A URL that is not http`
- exit 0: `go test -v ./internal/e2e -run TestServeOFREPWithEmptyRules`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^no_owner_from_an_OFREP_value,_variant_or_metadata$'  # TestFlagTelemetry/no owner from an OFREP value, variant or metadata`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^an_undeclared_value_from_the_service_is_counted_as_an_error$'  # TestFlagTelemetry/an undeclared value from the service is counted as an error`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^a_declared_value_from_the_service_carries_the_declared_variant_name$'  # TestFlagTelemetry/a declared value from the service carries the declared variant name`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestEvaluationFailureLog$'  # TestEvaluationFailureLog`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestSplitWeights$/^the_bucket_of_an_owner_is_fixed_across_releases$'  # TestSplitWeights/the bucket of an owner is fixed across releases`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFlagsProviderSettings$/^OFREP_with_null$'  # TestFlagsProviderSettings/OFREP with null`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestValidateDecl$/^an_empty_variant_name$'  # TestValidateDecl/an empty variant name`
- exit 0: `! helm template charts/engram | rg -q 'name: ENGRAM_FLAGS,'`

## Dropped

None.

## Lens notes

- verify: unlisted-edge: ENGRAM_FLAGS with the same flag key twice, such as two example.behavior entries, decodes through map[string]json.RawMessage in ParseRules (internal/flags/config.go:49), so the last entry wins with no error. No scenario and no Not covered line names it; no stated scenario gives a wrong result on it.
- verify: TestPropertyFirstMatch (internal/flags/property_test.go:79) computes the expected variant of a matching split rule with the production splitVariant. The property it checks is which rule decides, which the reference refFirstMatch computes independently, and TestConfigRules asserts each scenario with literal variants, so this is no finding.
- verify: verification-runs.txt records exit codes only. internal/e2e launchServer calls storetest.SkipOrFailNoQdrant (internal/e2e/harness_test.go:298), so exit 0 of TestServeOFREPWithEmptyRules does not show whether it ran or skipped. OFREP with an empty object stays covered by TestFlagsProviderSettings on the same RulesEmpty check that flags.New uses.
- verify: The value check of I1 lives in declaredProvider (internal/flags/guard.go:46), which New in internal/flags/flags.go:107 installs; D9 records guard.go, so the Enforced path of I1 holds through that wiring.
- verify: The verification runs record only exit codes. TestServeReadyWithoutFlagService reaches serve through launchServer, which skips without Qdrant unless ENGRAM_REQUIRE_QDRANT is set, so the exit 0 of run 74 does not by itself show that the test ran rather than skipped.
- verify: The metrics hook still records error.message on the error counter, now with the fixed text of guard.go; R-19 is resolved on that basis, so it is not raised again.
- verify: The flag client is wired only into server.WithFlags, not into the startup gate or health loop (cmd/engram/serve.go:213), so readiness has no flag input, as D14 states.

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
| R-15 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Scenario: OFREP and configuration rules together"],"**THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS` and `ENGRAM_FLAGS_PROVIDER`"] | resolved | resolved in round 4 from fixed 6fb00234774f46364f01fb448967fb5278bae832 | 3 |  |  | Under ENGRAM_FLAGS_PROVIDER=ofrep, flags.New parses ENGRAM_FLAGS before it checks the conflict, and Declared is empty, so every non-empty ENGRAM_FLAGS fails with 'ENGRAM_FLAGS: flag "x" is not declared' and serve exits 2 with no mention of ENGRAM_FLAGS_PROVIDER. Config.Validate, which names both keys, runs only in server.Register after flags.New has already failed. TestFlagsProviderSettings calls Config.Validate directly, so it passes while serve breaks the scenario. |
| R-16 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","6. Integration"],"- [ ] 6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none"] | resolved | resolved in round 4 from fixed 6168b2d47f906b048d8c33628894e16707d89dcb | 3 |  |  | Task 6.2 is not done; its step is the full gate run, not this review or the archive. |
| R-17 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","6. Integration"],"6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none"] | resolved | resolved in round 4 from fixed 6168b2d47f906b048d8c33628894e16707d89dcb | 3 |  |  | Task 6.2 is not done. It is a gate run, not this review or the archive, and no verification run recorded `task` on its own. |
| R-18 | 3 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["specs/feature-flags/spec.md","Requirement: Invalid provider configuration stops the start"],"IF the provider configuration is not valid, THEN `engram serve` SHALL exit 2 before it listens,"] | resolved | resolved in round 4 from fixed 6fb00234774f46364f01fb448967fb5278bae832 | 3 |  | severity? blocker 0.64 | The http/https scheme and host check of ENGRAM_FLAGS_OFREP_URL lives only in Config.Validate, which serve runs inside server.Register after listenAll. flags.New checks only that the URL is non-empty, so with ftp://flags.example.com the server binds its listeners first and exits 2 only during provisioning, against 'exit 2 before it listens'. |
| R-19 | 3 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/feature-flags/spec.md","Requirement: Flag evaluations appear in telemetry"],"No metric attribute or span event SHALL carry the owner, the client or the scope value."] | resolved | resolved in round 4 from fixed 14b43a5c6e01f79ff4f7de8eb1111e6e561da58c | 3 |  | severity? blocker 0.82 | On a failed evaluation the contrib hooks record the provider's error text as error.message, on the error counter and on the span event. redactingTracesHook strips only the evaluation context and contextId, and the metrics hook is not wrapped. Under OFREP that text is the service's errorDetails, so a service that echoes the targeting key, client or scope in an error puts the owner into telemetry, against the requirement and I5. The attribute is also outside the attribute set that the requirement and D9 name (key and provider, plus variant and reason on success). |
| R-20 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/flags/flags_test.go",71] | resolved | resolved in round 4 from fixed bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | The subtest titled 'Ready without the service' only builds an OFREP client against a refused URL and asserts that New returns no error. The scenario's THEN is that GET /readyz answers HTTP 200 when engram serve starts with the service down. No test reaches serve or /readyz with the OFREP provider. TestNewDoesNotWaitForService proves only that New does not block. |
| R-21 | 3 | 5 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A zero weight"] | refuted | The matrix cell joins two subtest ids with 'and', so no single run can match it. TestParseRules/A zero weight and TestParseRules/A zero weight gives every matching caller the other variant each ran alone at head and passed (verification-runs.txt). |  |  |  | covered row 'A zero weight' has no verification run |
| R-22 | 3 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Invalid provider configuration stops the start"] | resolved | resolved in round 5 from fixed fcbb0df9999a898be5d0f530b5dcda00f7750e45 | 4 |  |  | the requirement 'Invalid provider configuration stops the start' is PARTIAL: Serve runs flags.New before Config.Validate. With ofrep and a non-empty ENGRAM_FLAGS, flags.New fails on the undeclared key first and its error never names ENGRAM_FLAGS_PROVIDER (ver-1). The URL scheme check runs only after the listeners bind (ver-2). TestFlagsProviderSettings tests Config.Validate alone, so it cannot see either. |
| R-23 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A flag evaluation never fails a request"] | resolved | resolved in round 4 from fixed bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | the requirement 'A flag evaluation never fails a request' is PARTIAL: Three scenarios hold, and tests assert them. For 'Ready without the service', the code reading supports the THEN: flags.New is the only flag step before listen, and the flag client reaches only server.WithFlags, not the startup gate. But no test starts serve with the OFREP service down and asserts GET /readyz 200. The subtest with that title asserts only that New returns (ver-2). |
| R-24 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A design invariant is never a flag"] | resolved | resolved in round 4 from fixed bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | the requirement 'A design invariant is never a flag' is PARTIAL: 'Configuration cannot turn off consent' holds and is tested. 'The rule is written down' holds at head: the page has the table of #1108 and names the three invariants. No test asserts that, because design D14 makes it a review step. Under the grading rule, a scenario with no asserting test is below MET. The operator can accept the review step or ask for a docs-content test. |
| R-25 | 6 | 6 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I5: No telemetry attribute carries the owner, client or scope value, under either provider. Enforced: `internal/flags/telemetry.go`. Test: `TestFlagTelemetry`."] | fixed | a5035146dd75063a1f50b193f8d92e2337b50810 | 6 |  | severity? should-fix 0.73 | I5 names internal/flags/telemetry.go as its enforcement, but telemetry.go only hides the evaluation context from the traces hook. The parts of I5 that keep a provider's flag metadata contextId, value, variant and error message out of the span event and the error counter live in internal/flags/guard.go (declaredProvider), which I5 does not name. Without guard.go, the contrib traces hook still sets feature_flag.context.id from an OFREP metadata contextId, and the metrics hook records the provider error text as error.message. |
| R-26 | 6 | 6 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I1: Every evaluation returns a declared variant value of its flag, whatever the configuration or the provider answer. Enforced: `internal/flags/flags.go`. Test: `TestEvaluateFailure`."] | fixed | a5035146dd75063a1f50b193f8d92e2337b50810 | 6 |  | severity? should-fix 0.69 | I1 names internal/flags/flags.go as its enforcement, but flags.go returns the provider value unchecked when the SDK reports no error. The check that an answer of the right type is a declared variant value lives in internal/flags/guard.go (variantName turns it into TYPE_MISMATCH). D1 still says the client compares the value after the SDK call, which the code does not do there. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | e9c1cf4ac338c37e161a98ab94a67ecbd1ff7719 |
| Taskfile.yaml | e4cf9cd996b32c18328c41b02aaf091eecd273e1 |
| charts/engram/templates/_helpers.tpl | 4877f63bac4822dac17b482c9987447db956287e |
| charts/engram/values.yaml | 435fc4eb3718173e20282f5ca68587b76340dd60 |
| cmd/engram/serve.go | 0de95b3b3ad8ce7e337fdff912e72218533ed1f9 |
| cmd/engram/serve_flags_test.go | 66bcc64d9675e4043ef85071a59271c48d05bdaa |
| docs-site/src/content/docs/contributing/feature-flags.md | e1266a1a0ecf27560907391a6349e562946044b7 |
| docs-site/src/content/docs/guides/configure.md | 5e3a17e7d183ac0e396bea4949340a7bd470430e |
| docs-site/src/content/docs/guides/deploy.md | ebbdee4bedadf8375eafceda546c264906373bb2 |
| docs-site/src/content/docs/reference/flags.md | 7c57e1bba8162f52a4b267332a754a19a6f14462 |
| go.mod | d5b1b7a04113bb4f50d2ae8fa8cd33c3e201114b |
| go.sum | caac9b53ab135f45b05eb26500621b74920ec251 |
| internal/config/config.go | a5d042a001f7954114271c0ced31cf9a0e59da33 |
| internal/config/flags_config_test.go | ca6398ee8c240db72c065257f4e2ccce505ed187 |
| internal/config/registry.go | c320aa7c1030156c9dcef130809afc84c3b236d2 |
| internal/config/validate.go | b9ee0229bdb302c33e98e974dcdebbf02d644f42 |
| internal/e2e/flags_test.go | e3a4e23d57af30d0cdf2d5909c071568ce581768 |
| internal/flags/config.go | f4d6d700fea191ced5a79c47025a6c8a474d7923 |
| internal/flags/config_test.go | 2683d8836e21e4e235be5b1e12c722c7c115df7f |
| internal/flags/configprovider.go | 4cf8a084822a9602220459111fa4619909d499f2 |
| internal/flags/configprovider_test.go | 9e29e3c4c837382b71dfa805155da056f1d777f0 |
| internal/flags/docs_test.go | e7398d889a64f42a092e3ea8e91dc15bc3d7031e |
| internal/flags/flags.go | 49084b1220cb81661e5ae697567dffdde58e7fae |
| internal/flags/flags_test.go | 34d84ae9beab19116ae7403ff23e727078f6481f |
| internal/flags/fuzz_test.go | 450cc670d052398ad1e0019561cc58024b98e326 |
| internal/flags/guard.go | 87c8a1725368af4ac002d88943f47932d58b22e3 |
| internal/flags/helpers_test.go | 8ceceb99380daef8a6d60e292516b6e2be471b3d |
| internal/flags/ofrep.go | 0004c37a8c615a8533da2d4a86647c2ff5f147e8 |
| internal/flags/ofrep_test.go | 90cbad08165a1d525a4a0c68854831bf4d1622b6 |
| internal/flags/property_test.go | 08e8cc9f8cab50487a6aa9299418968cb71fa41f |
| internal/flags/registry.go | dd5e141857c8d3c240ac3a0d8e81f1ddfe5ec115 |
| internal/flags/registry_test.go | e444c5f72055d695d7f6615b8871d40f4e195a9f |
| internal/flags/telemetry.go | d500d3722a29e0809bb755fe5a753aca8509c646 |
| internal/flags/telemetry_test.go | 19716ea925efa8247560f55490565eb1fda30d59 |
| internal/server/flagctx.go | 977068b2b4fb9ff825f8a9f61981bdc72d61ff2f |
| internal/server/flagctx_test.go | d6b34f34aae852cedd634ed8f15349f757394348 |
| internal/server/tools.go | 7e352c75374f8368e76619292ea6f4a85d25b1e2 |
| openspec/changes/openfeature-flags/.openspec.yaml | cd23f1115d1f5453050854107939d5500aab047c |
| openspec/changes/openfeature-flags/clarify.md | d0f1f6e8880dd2ee934b6a539099759f58ffadfb |
| openspec/changes/openfeature-flags/design.md | 170f2fa68b157833a5dae12eb5c8b3a9b3e723a9 |
| openspec/changes/openfeature-flags/proposal.md | 897d9d5fd136829cbe03fe7f5abcedbcd809e580 |
| openspec/changes/openfeature-flags/specs/feature-flags/spec.md | c3b873e6f6af1fe739765a98147af28e9fd110d0 |
| openspec/changes/openfeature-flags/tasks.md | sha256:927c8712dd8f237906c0acaa6eda5f279e3f08b92b4d7e2ac9a3c2cec420d785 |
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
