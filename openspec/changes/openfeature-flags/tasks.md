# Tasks

## 1. Dependencies and settings

- [x] 1.1 Add `github.com/open-feature/go-sdk` v1.20.0, `github.com/open-feature/go-sdk-contrib/providers/ofrep` v0.1.7 and `github.com/open-feature/go-sdk-contrib/hooks/open-telemetry` v0.3.8 to `go.mod`, as design D2 names. Verify with `go mod tidy && go build ./...`. Covers: none
- [x] 1.2 Add `ENGRAM_FLAGS`, `ENGRAM_FLAGS_PROVIDER`, `ENGRAM_FLAGS_OFREP_URL` and `ENGRAM_FLAGS_OFREP_TOKEN` to `internal/config`. Add the registry rows and the provider rules of design D7 and D10. Add `TestFlagsProviderSettings` with one subtest per scenario of its requirement, each titled by its scenario, plus "OFREP with one flag entry" (rejected). Verify with `go test -v ./internal/config -run TestFlagsProviderSettings` and its `--- PASS: TestFlagsProviderSettings` line. Covers: Invalid provider configuration stops the start
- [x] 1.3 Document the four keys in docs-site `guides/configure.md`: the JSON shape of design D4, a shell example, the OFREP option, and which values leave the process under OFREP. Verify with `task lint:markdown`. Covers: none

## 2. Declarations and the rule

- [x] 2.1 Add `internal/flags/registry.go` with `Decl`, the empty `Declared` and `Validate`, as design D3 describes. Add `TestValidateDecl` with one subtest per scenario of its requirement, plus a bad key, a duplicate key and a zero issue. Add `TestDeclared` over `Declared`. Verify with `go test -v ./internal/flags -run 'TestValidateDecl|TestDeclared'` and its `--- PASS: TestValidateDecl` and `--- PASS: TestDeclared` lines. Covers: Each flag declares its owner and its end
- [x] 2.2 Add docs-site `reference/flags.md` with the table of design D13 and no row. Add `internal/flags/docs_test.go` with `TestFlagsReferenceDoc`, which compares rows and declarations in both directions and on every column. Add the red-control subtests of design D13, one per scenario of its requirement. Verify with `go test -v ./internal/flags -run TestFlagsReferenceDoc` and its `--- PASS: TestFlagsReferenceDoc` line. Covers: The flags reference lists every declared flag
- [x] 2.3 Add docs-site `contributing/feature-flags.md` with the table and the rules of design D11. Add one Conventions line to CLAUDE.md that points to it. Add `TestFeatureFlagsPage`, which reads the page for the concern table and the three invariants. Verify with `task lint:markdown` and `go test -v ./internal/flags -run TestFeatureFlagsPage` and its `--- PASS: TestFeatureFlagsPage` line, and record in the PR body that the page names the three invariants. Covers: A design invariant is never a flag

## 3. Configuration provider

- [x] 3.1 Add `internal/flags/config.go` that parses `ENGRAM_FLAGS` against the declarations, as design D4 describes. Add `TestParseRules` with one subtest per scenario of its requirement. Add the scenario "Configuration cannot turn off consent" and the subtest "two objects" with `{} {}`. Verify with `go test -v ./internal/flags -run TestParseRules` and its `--- PASS: TestParseRules` line. Covers: Invalid flag configuration stops the start; A design invariant is never a flag
- [x] 3.2 Add `FuzzParseRules` over the parser. Its oracle has three parts. An accepted input names only declared flags and variants. Each accepted rule holds a list and one of a variant or a split. Each accepted split has non-negative weights that sum to 100. Seed it with every invalid value of task 3.1. Verify with `go test ./internal/flags -run '^$' -fuzz FuzzParseRules -fuzztime 60s`. Covers: Invalid flag configuration stops the start
- [x] 3.3 Add `internal/flags/configprovider.go` on `memprovider` with the rule walk of design D5 and the split of design D6. Add `TestConfigRules` and `TestSplitWeights` with one subtest per scenario of their requirements, each titled by its scenario. "No rule matches" uses a configured default that differs from the declared one. Verify with `go test -v ./internal/flags -run 'TestConfigRules|TestSplitWeights'` and its `--- PASS: TestConfigRules` and `--- PASS: TestSplitWeights` lines. Covers: A configuration rule targets owner, client and scope; A percentage split is stable per owner
- [x] 3.4 Add `TestPropertyFirstMatch` and `TestPropertySplitStable`, the rapid properties of design D14. Verify with `go test -v ./internal/flags -run 'TestPropertyFirstMatch|TestPropertySplitStable'` and its `--- PASS: TestPropertyFirstMatch` and `--- PASS: TestPropertySplitStable` lines. Covers: A configuration rule targets owner, client and scope; A percentage split is stable per owner

## 4. Flag client, OFREP and telemetry

- [x] 4.1 Add `internal/flags/flags.go` with `New`, the typed handles and the evaluation methods of design D1, on an isolated API. Add `TestEvaluate` and `TestEvaluateFailure` with one subtest per scenario of their requirements, each titled by its scenario. Verify with `go test -v ./internal/flags -run 'TestEvaluate'` and its `--- PASS: TestEvaluate` and `--- PASS: TestEvaluateFailure` lines. Covers: An unconfigured flag resolves to its default variant; The configuration provider is the default; A flag evaluation never fails a request
- [x] 4.2 Add `internal/flags/ofrep.go` as design D7 describes. Add `TestOFREPProvider` against an `httptest` OFREP fake, with one subtest per scenario of its requirement. Add the scenarios "A wrong type from the service" and "An undeclared value from the service" to it. Add `TestNewDoesNotWaitForService` as design D14 describes, and `TestServeReadyWithoutFlagService` in `internal/e2e`. Verify with `go test -v ./internal/flags -run 'TestOFREPProvider|TestNewDoesNotWaitForService'` and its `--- PASS: TestOFREPProvider` and `--- PASS: TestNewDoesNotWaitForService` lines, and with `go test -v ./internal/e2e -run TestServeReadyWithoutFlagService` and its `--- PASS: TestServeReadyWithoutFlagService` line. Covers: The OFREP provider is opt-in; A flag evaluation never fails a request
- [x] 4.3 Add `internal/flags/telemetry.go` with the two hooks of design D9. Add `TestFlagTelemetry` on a manual metric reader and an in-memory span recorder, with one subtest per scenario of its requirement. Verify with `go test -v ./internal/flags -run TestFlagTelemetry` and its `--- PASS: TestFlagTelemetry` line. Covers: Flag evaluations appear in telemetry

## 5. Server wiring

- [x] 5.1 Add `internal/server/flagctx.go` with the context per lane of design D8. Add `TestFlagContextLanes` with one subtest per scenario of its requirement, each titled by its scenario. It uses a real `mcp.CallToolRequest`, Connect contexts that `withConnectLane` stamps, and a flag client with the configuration provider and a test declaration. Each subtest asserts the evaluated variant. Verify with `go test -v ./internal/server -run TestFlagContextLanes` and its `--- PASS: TestFlagContextLanes` line. Covers: The evaluation context names the owner, the client and the scope
- [x] 5.2 Build the flag client in `runServe` after `telemetry.InitLayerMetrics`, and return its error through `usageErrorf`. Run the provider checks of `FlagsConfig.Validate` before `flags.New`. Add `TestServeFlagsExit` for the scenarios "Not JSON", "An undeclared flag", "OFREP and configuration rules together" and "A URL that is not http". Verify with `go test -v ./cmd/engram -run TestServeFlagsExit` and its `--- PASS: TestServeFlagsExit` line. Covers: Invalid flag configuration stops the start
- [x] 5.3 Add the values `memory.flags`, `memory.flagsProvider`, `memory.flagsOfrep.url` and `memory.flagsOfrep.tokenSecret` to `charts/engram/values.yaml`, and render the four keys in `engram.containerEnv`. If `memory.flags` holds no entry, render no `ENGRAM_FLAGS`. Verify with `task chart:validate`, with `helm template charts/engram --set memory.flagsProvider=ofrep --set memory.flagsOfrep.url=http://flags:8016 | rg 'ENGRAM_FLAGS_PROVIDER|ENGRAM_FLAGS_OFREP_URL'`, and with `helm template charts/engram | rg -c 'name: ENGRAM_FLAGS,'` printing nothing. Covers: none
- [x] 5.4 Document the chart values in docs-site `guides/deploy.md`. Verify with `task lint:markdown`. Covers: none

## 6. Integration

- [ ] 6.1 Run `/sb:openspec-review openfeature-flags implementation` and repair each real finding. Verify with `rg -i 'verdict' openspec/changes/openfeature-flags/review.md`, which must not show changes-requested. Covers: none
- [ ] 6.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none

## Workflow follow-up

- Archive the change after merge, then make sure that `openspec/specs/feature-flags/spec.md` exists.
- Tell the owners of #1078, #1094 and #1106 about design D12 at their plan reviews.
