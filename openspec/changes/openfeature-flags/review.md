---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T15:19:12+00:00
head: 4547c1e9af4034141a4244530f585f3f4b1bcdc1
round: 4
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
| R-22 | verify | blocker | in-change | the requirement 'Invalid provider configuration stops the start' is PARTIAL: Four scenarios hold, and tests assert them. The prior defects R-15 and R-18 are fixed. For 'OFREP with an empty object' (THEN: serve starts with the OFREP provider), the code at head holds, but only Config.Validate is tested. Serve then runs a second, separate emptiness check in flags.New (rulesEmpty), and no test runs it with ofrep and {}. Fix: add ENGRAM_FLAGS=' {} ' to TestServeReadyWithoutFlagService, or add a flags.New ofrep subtest with {} and white space. Better, have flags.New and Config.Validate share one emptiness helper. | review > requirement — "Invalid provider configuration stops the start" | change the code or the test so that the requirement is met, or change the delta spec | regression |  | unmet-requirement |

## Repeats

| id | lens | severity | claim | evidence |
|---|---|---|---|---|
| R-21 | verify | should-fix | covered row 'A zero weight' has no verification run | review > not-run — "A zero weight" |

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

## Judge

judge: 0 questions, 0.000 USD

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
| Invalid provider configuration stops the start | PARTIAL | cmd/engram/serve.go:136 — "if err := cfg.Flags.Validate(); err != nil {"; internal/config/validate.go:643 — "if !flagRulesEmpty(f.Rules) {"; internal/flags/flags.go:84 — "if !rulesEmpty(opts.Rules) {"; cmd/engram/serve_flags_test.go:23 — "{"OFREP and configuration rules together", map[string]string{"; internal/config/flags_config_test.go:43 — "{"OFREP with an empty object", func(c *Config) { ofrep(c); c.Flags.Rules = " {} " }, nil}," | Four scenarios hold, and tests assert them. The prior defects R-15 and R-18 are fixed. For 'OFREP with an empty object' (THEN: serve starts with the OFREP provider), the code at head holds, but only Config.Validate is tested. Serve then runs a second, separate emptiness check in flags.New (rulesEmpty), and no test runs it with ofrep and {}. Fix: add ENGRAM_FLAGS=' {} ' to TestServeReadyWithoutFlagService, or add a flags.New ofrep subtest with {} and white space. Better, have flags.New and Config.Validate share one emptiness helper. | 4 |
| A flag evaluation never fails a request | MET | internal/flags/flags.go:137 — "if !declaredValue(f.Decl, v) {"; internal/flags/flags.go:100 — "if err := api.SetProviderAndWait(ctx, provider); err != nil {"; internal/flags/flags_test.go:64 — "if got := newOFREPClient(t, fake.srv.URL, "").String(t.Context(), exampleMode, Context{}); got != "a" {"; internal/e2e/flags_test.go:23 — "if got := get(t, srv.baseURL()+"/readyz"); got != http.StatusOK {" |  | 4 |
| Flag evaluations appear in telemetry | MET | internal/flags/telemetry.go:27 — "return []openfeature.Hook{metrics, redactingTracesHook{inner: otelhook.NewTracesHook()}}, nil"; internal/flags/telemetry.go:49 — "delete(details.FlagMetadata, flagMetaContextID)"; cmd/engram/serve.go:135 — "flagClient, err := flags.New(context.Background(), flags.Declared, flags.Options{"; internal/flags/telemetry_test.go:83 — "if totals[name] != 1 {"; internal/flags/telemetry_test.go:96 — "if totals["feature_flag.evaluation_error_total"] != 1 {"; internal/flags/telemetry_test.go:108 — "assertNoSecret(t, append(values, eventValues(r)...), ec)" |  | 3 |
| A design invariant is never a flag | MET | internal/flags/config.go:41 — "func ParseRules(raw string, decls []Decl) (map[string]FlagConfig, error) {"; docs-site/src/content/docs/contributing/feature-flags.md:22 — "Three design choices are never a flag, and no configuration can turn them off:"; internal/flags/config_test.go:36 — "{"Configuration cannot turn off consent", `{"consent.elicit":{"default":"off"}}`, []string{"ENGRAM_FLAGS", "consent.elic"; internal/flags/docs_test.go:183 — "_, section, ok := strings.Cut(page, "## The three invariants")" |  | 4 |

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
| An unknown provider | internal/config/flags_config_test.go: TestFlagsProviderSettings/An unknown provider | covered | pass | 4 |
| OFREP without a URL | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP without a URL | covered | pass | 4 |
| A URL that is not http | cmd/engram/serve_flags_test.go: TestServeFlagsExit/A URL that is not http | covered | pass | 4 |
| OFREP with an empty object | internal/config/flags_config_test.go: TestFlagsProviderSettings/OFREP with an empty object | partial | pass | 4 |
| OFREP and configuration rules together | cmd/engram/serve_flags_test.go: TestServeFlagsExit/OFREP and configuration rules together | covered | pass | 4 |
| The flag service is down | internal/flags/flags_test.go: TestEvaluateFailure/The flag service is down | covered | pass | 4 |
| A wrong type from the service | internal/flags/flags_test.go: TestEvaluateFailure/A wrong type from the service | covered | pass | 4 |
| An undeclared value from the service | internal/flags/flags_test.go: TestEvaluateFailure/An undeclared value from the service | covered | pass | 4 |
| Ready without the service | internal/e2e/flags_test.go: TestServeReadyWithoutFlagService | covered | pass | 4 |
| A counted evaluation | internal/flags/telemetry_test.go: TestFlagTelemetry/A counted evaluation | covered | pass | 3 |
| A failed evaluation is counted | internal/flags/telemetry_test.go: TestFlagTelemetry/A failed evaluation is counted | covered | pass | 3 |
| No owner in telemetry | internal/flags/telemetry_test.go: TestFlagTelemetry/No owner in telemetry; TestFlagTelemetry/no owner from OFREP context metadata | covered | pass | 3 |
| Configuration cannot turn off consent | internal/flags/config_test.go: TestParseRules/Configuration cannot turn off consent | covered | pass | 4 |
| The rule is written down | internal/flags/docs_test.go: TestFeatureFlagsPage | covered | pass | 4 |

### Not run

- A zero weight: no verification run names this row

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
- exit 0: `go test -v ./internal/flags -run TestFeatureFlagsPage`
- exit 0: `go test -v ./internal/e2e -run TestServeReadyWithoutFlagService`
- exit 0: `task && task chart:validate`
- exit 0: `go test -count=1 -v ./internal/flags -run '^TestFlagTelemetry$/^no_owner_from_an_OFREP_error_message$'  # TestFlagTelemetry/no owner from an OFREP error message`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^OFREP_and_configuration_rules_together$'  # TestServeFlagsExit/OFREP and configuration rules together`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^A_URL_that_is_not_http$'  # TestServeFlagsExit/A URL that is not http`

## Dropped

None.

## Lens notes

- verify: R-15 is gone: runServe calls cfg.Flags.Validate before flags.New (cmd/engram/serve.go:136), and TestServeFlagsExit/OFREP and configuration rules together asserts exit 2 and both key names.
- verify: R-18 is gone: the URL scheme and host check runs in cfg.Flags.Validate before listenAll (serve.go:136 vs :194). TestServeFlagsExit asserts exit 2 and the key, but it cannot tell 'before it listens' from a failure during provisioning. That part rests on reading the code.
- verify: R-19 is gone: redactingMetricsHook gives the contrib Error stage a fixed errEvaluation, and redactingTracesHook clears ErrorMessage. TestFlagTelemetry/no owner from an OFREP error message asserts it against a fake that echoes the owner, client and scope in errorDetails.
- verify: R-20 and R-23 are gone: TestServeReadyWithoutFlagService in internal/e2e asserts GET /readyz 200 with the OFREP service refused. It skips without Qdrant unless ENGRAM_REQUIRE_QDRANT is set (storetest.SkipOrFailNoQdrant), and verification run 75 records only exit 0. That run does not by itself rule out a skip.
- verify: R-16 and R-17 are gone: task 6.2 is ticked, and verification run 76 (task && task chart:validate) exited 0. Task 6.1 stays open as this review, which the open-task rule exempts.
- verify: R-24 is gone: TestFeatureFlagsPage asserts the five concern rows and the three numbered invariants of contributing/feature-flags.md.
- verify: The 'empty ENGRAM_FLAGS' rule has two copies: flagRulesEmpty in internal/config/validate.go and rulesEmpty in internal/flags/config.go. At head they agree on '', white space and {}.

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
| R-21 | 3 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A zero weight"] | refuted | The matrix cell joins two subtest ids with 'and', so no single run can match it. TestParseRules/A zero weight and TestParseRules/A zero weight gives every matching caller the other variant each ran alone at head and passed (verification-runs.txt). |  |  |  | covered row 'A zero weight' has no verification run |
| R-22 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Invalid provider configuration stops the start"] |  | regressed from fixed 6fb00234774f46364f01fb448967fb5278bae832 | 3 |  |  | the requirement 'Invalid provider configuration stops the start' is PARTIAL: Serve runs flags.New before Config.Validate. With ofrep and a non-empty ENGRAM_FLAGS, flags.New fails on the undeclared key first and its error never names ENGRAM_FLAGS_PROVIDER (ver-1). The URL scheme check runs only after the listeners bind (ver-2). TestFlagsProviderSettings tests Config.Validate alone, so it cannot see either. |
| R-23 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A flag evaluation never fails a request"] | resolved | resolved in round 4 from fixed bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | the requirement 'A flag evaluation never fails a request' is PARTIAL: Three scenarios hold, and tests assert them. For 'Ready without the service', the code reading supports the THEN: flags.New is the only flag step before listen, and the flag client reaches only server.WithFlags, not the startup gate. But no test starts serve with the OFREP service down and asserts GET /readyz 200. The subtest with that title asserts only that New returns (ver-2). |
| R-24 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A design invariant is never a flag"] | resolved | resolved in round 4 from fixed bb41438f5d595ef220c5ab90e1d686bc97e2708c | 3 |  |  | the requirement 'A design invariant is never a flag' is PARTIAL: 'Configuration cannot turn off consent' holds and is tested. 'The rule is written down' holds at head: the page has the table of #1108 and names the three invariants. No test asserts that, because design D14 makes it a review step. Under the grading rule, a scenario with no asserting test is below MET. The operator can accept the review step or ask for a docs-content test. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | e9c1cf4ac338c37e161a98ab94a67ecbd1ff7719 |
| Taskfile.yaml | 5572af809a9cfb5b88354611e6efa58cce0e54f7 |
| charts/engram/templates/_helpers.tpl | 4877f63bac4822dac17b482c9987447db956287e |
| charts/engram/values.yaml | 435fc4eb3718173e20282f5ca68587b76340dd60 |
| cmd/engram/serve.go | 71d3c2ab2e57c27d0c1c5d505434c13bd2cdccff |
| cmd/engram/serve_flags_test.go | 66bcc64d9675e4043ef85071a59271c48d05bdaa |
| docs-site/src/content/docs/contributing/feature-flags.md | 91ee0c66548856658e3da504a204bd4c3b71f23e |
| docs-site/src/content/docs/guides/configure.md | b6afcc4b28bb85366d35795c47504613f60d4392 |
| docs-site/src/content/docs/guides/deploy.md | ebbdee4bedadf8375eafceda546c264906373bb2 |
| docs-site/src/content/docs/reference/flags.md | 14b850055358e320384c3cdfdc061d8f9b0a1ff6 |
| go.mod | d5b1b7a04113bb4f50d2ae8fa8cd33c3e201114b |
| go.sum | caac9b53ab135f45b05eb26500621b74920ec251 |
| internal/config/config.go | d75dd5a0e1eb46502e497aee7925b2b3224984ba |
| internal/config/flags_config_test.go | e34539bc888fe2137c847bd8f2cc1e96a99816c0 |
| internal/config/registry.go | 1516c60cba104a79a370fbcff5ac9681c3902c59 |
| internal/config/validate.go | cf6fc621413afa8bd65508c1d1e92cf241676bb4 |
| internal/e2e/flags_test.go | d560af4689a8a9449d0270f3a2dfaf7edabf86e5 |
| internal/flags/config.go | 917c69c76c72a39d36931dc53d8cafca6d3a83b1 |
| internal/flags/config_test.go | 2683d8836e21e4e235be5b1e12c722c7c115df7f |
| internal/flags/configprovider.go | 1b23e29fb35f5b8ccb05e2e160c2aa04491db74f |
| internal/flags/configprovider_test.go | 49a7f10266bca5b86e0419e3373c34d0db00a9a1 |
| internal/flags/docs_test.go | 2e1ec5e3ca222561f8213962988c7118d17e8c79 |
| internal/flags/flags.go | 3d069e3cdadfb7caf546ad08cc3fd794c550472d |
| internal/flags/flags_test.go | 3dcf00e0315eea5a5a0bdc935b12b3cdb8a59c78 |
| internal/flags/fuzz_test.go | 25ab01d50c92f88471eaaf4c66cdd1d6e614ff2c |
| internal/flags/helpers_test.go | 8ceceb99380daef8a6d60e292516b6e2be471b3d |
| internal/flags/ofrep.go | 0004c37a8c615a8533da2d4a86647c2ff5f147e8 |
| internal/flags/ofrep_test.go | ac5db238568dfcaab6a9a325903ee29c5c4148b4 |
| internal/flags/property_test.go | 597808165970ddad6dec63a9cb4cdf1d2ac02bfb |
| internal/flags/registry.go | 396547244e3e3ac29227c336e9fd1034378ffe56 |
| internal/flags/registry_test.go | e450e5575c952fbcd7392cd6bba89c3f38c85d8d |
| internal/flags/telemetry.go | f1fddbb74e630cf160b6568424d87182a8df708b |
| internal/flags/telemetry_test.go | 88b1bdab79f5866883ffbf89469502b140691790 |
| internal/server/flagctx.go | 9e762effdf4884dc9edaefdd8c81fd11bb179ac6 |
| internal/server/flagctx_test.go | d6b34f34aae852cedd634ed8f15349f757394348 |
| internal/server/tools.go | fc780d0e8c539bd28e70d4388b5dbae340f3d8f6 |
| openspec/changes/openfeature-flags/.openspec.yaml | cd23f1115d1f5453050854107939d5500aab047c |
| openspec/changes/openfeature-flags/clarify.md | d0f1f6e8880dd2ee934b6a539099759f58ffadfb |
| openspec/changes/openfeature-flags/design.md | 75af377c2ac3c6e3e528bd526fc76a7de45ce57c |
| openspec/changes/openfeature-flags/proposal.md | 897d9d5fd136829cbe03fe7f5abcedbcd809e580 |
| openspec/changes/openfeature-flags/specs/feature-flags/spec.md | c3b873e6f6af1fe739765a98147af28e9fd110d0 |
| openspec/changes/openfeature-flags/tasks.md | sha256:55023612afedc160eb6fea96a9c8bce7376217f9842106ec5476096012726f24 |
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
