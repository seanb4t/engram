# Tasks

## 1. Tracking: the parked issues

- [x] 1.1 Search for an existing issue for each of P-codex, P-elicit and P-hosted (design.md D8). Show the new ones to the owner, and wait for a yes. Then file them with `gh issue create -R seanb4t/engram`. Give each the label `kind:followup`, the milestone `Phase 7: In-session surface`, the Project status Parked and a priority. Each body names the cells it covers, the verification steps or the upstream change of D3, and #1087. Record the three numbers in a comment on #1087. Verify with `gh issue view 1087 -R seanb4t/engram --comments`. Covers: none

## 2. The registry

- [x] 2.1 Add `internal/surfaces/clients.go` with `Clients()`, `Capabilities()` and `ClientByID`. Add the declaration literal of design.md D3, with the issue numbers from task 1.1. Add `ValidateClients()` as design.md D2 describes. Add `TestValidateClients` in `internal/surfaces/clients_test.go`. It runs each subtest on a changed copy of the table. Add the subtests `Complete table`, `Missing pair` and `Duplicate pair`. Verify with `go test -v ./internal/surfaces -run TestValidateClients` and its `--- PASS: TestValidateClients` line. Covers: Each client declares each capability once
- [x] 2.2 Add the subtests `Level outside the set`, `Supported without evidence`, `Supported without an adapter`, `Unknown without an adapter`, `None with an adapter` and `Planned without an issue` to `TestValidateClients`. The evidence and adapter subtests also run a `partial` cell. Verify with `go test -v ./internal/surfaces -run TestValidateClients` and its `--- PASS` lines. Covers: A declaration has exactly one level
- [x] 2.3 Add the subtest `Unknown without steps` to `TestValidateClients`. Verify with `go test -v ./internal/surfaces -run 'TestValidateClients/Unknown'` and its `--- PASS` line. Covers: An unknown cell names its verification
- [x] 2.4 Add the subtests `Gap without an issue` and `Supported cell carries no issue` to `TestValidateClients`. Verify with `go test -v ./internal/surfaces -run TestValidateClients` and its `--- PASS` lines. Covers: Each gap names its tracking issue
- [x] 2.5 Add the subtests `Client id with a capital letter`, `Duplicate client id` and `Shipped client id renamed` to `TestValidateClients`. The last one compares the ids of `Clients()` with a literal list in the test file. A comment there says that an entry is never renamed or removed. Verify with `go test -v ./internal/surfaces -run TestValidateClients` and its `--- PASS` lines. Covers: Client ids are stable
- [x] 2.6 Add the subtests `Rule judge today` (the real table passes) and `Rule judge declared too early` to `TestValidateClients`. The second one sets `claude-code` and `rule-judge` to `supported`, then to `partial`, each with a valid adapter and evidence path, so that only this rule can reject it. Verify with `go test -v ./internal/surfaces -run 'TestValidateClients/Rule_judge'` and its `--- PASS` lines. Covers: No client is declared to enforce rules until a judge ships
- [x] 2.7 Add `RuleEnforcementLine` and `RuleEnforcementSentence` to `internal/surfaces/clients.go` as design.md D7 describes. Add `TestPropertyRuleEnforcementLine`, a rapid property over drawn tables and client ids, as design.md D10 states. Verify with `go test -v ./internal/surfaces -run TestPropertyRuleEnforcementLine` and its `--- PASS` line. Covers: The primer states rule enforcement

## 3. The generated page and regions

- [x] 3.1 Add `docs-site/src/content/docs/reference/clients.md` with its title and the meaning of the five levels. Add a note that the per-client correction count arrives with #1084, and a note that a client id is not the name that a feature flag rule matches. Add an empty `client-capabilities` anchor pair. Add `rule-enforcement` anchor pairs under `list_rules` in `docs-site/src/content/docs/reference/tools.md` and in the Rules section of `skill/engram/skills/curating-memory/SKILL.md`. Verify with `task lint:markdown && pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build`. Covers: none
- [x] 3.2 Extend `internal/surfacesgen/main.go` with the two writers of design.md D4, run `ValidateClients()` before any write, then run the generator and re-vendor the skill. Add `TestRenderClientCapabilities` in `internal/surfacesgen/main_test.go`. Its subtest `Unknown cell on the page` finds, for each `unknown` declaration, one gap row with the client, the capability, the level, the steps and the issue link. Its subtest `Complete table on the page` finds 10 capability rows and 6 client columns. Verify with `task surfaces:gen && task skills:vendor && go test ./internal/skills && go test -v ./internal/surfacesgen -run TestRenderClientCapabilities` and its `--- PASS` lines. Covers: The reference page renders the registry; An unknown cell names its verification
- [x] 3.3 Commit the output of tasks 3.1 and 3.2 first. Run the CI comparison on that clean tree and make sure that it exits 0. Then run the scenario `Regenerated page` by hand: change one level in a scratch edit, run `task surfaces:gen`, and make sure that only the region of `reference/clients.md` changes. Then run the scenario `Stale page`: keep the scratch edit, restore the page, and run `go run ./internal/surfacesgen`, then the last line of the CI step `interface-surface drift` in full. Make sure that it exits 1, names only `reference/clients.md` and prints `run 'task surfaces:gen'`. Record both results in the PR description and revert the scratch edit. Verify with `git status --short` showing no scratch change. Covers: The reference page renders the registry
- [x] 3.4 Link the new page from `docs-site/src/content/docs/guides/agent-setup.md` (the setup report and the "Cursor and other clients" section) and from `docs-site/src/content/docs/guides/plugin.md` (the hook sections). Verify with `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build`. Covers: none
- [x] 3.5 State in the hosted connector paragraph of `docs-site/src/content/docs/guides/deploy.md` that claude.ai gets the skills when the user adds `seanb4t/engram` as a plugin marketplace. Say that hooks do not load in chat, and give the date of the check, 2026-10-20. Verify with `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build`. Covers: none

## 4. Conformance against our own adapters

- [x] 4.1 Add `internal/setupgen/clients_conformance_test.go` with `TestClientCapabilityConformance` as design.md D9 describes. The helper takes the declaration table and the observed adapters. Add the subtests `Declared hook without the hook` (hook events without PostToolUse) and `Skills delivery agrees with setup` (`SkillFormatNone` for opencode), each with the real table. Add the subtests `Supported hook cell without a plugin`, `Evidence path does not exist` (a missing file, then a `../` path) and `Shipped adapter declared as none`, each with a changed table. Add one subtest that runs the real table and passes. Verify with `go test -v ./internal/setupgen -run TestClientCapabilityConformance` and its `--- PASS` line. Covers: Declarations agree with our own adapters
- [x] 4.2 Add the subtest `Setup runtime without a client` to `TestClientCapabilityConformance`. Verify with `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Setup_runtime'` and its `--- PASS` line. Covers: Client ids are stable

## 5. The setup report

- [x] 5.1 Add `Capabilities` to `setupRuntimeRow` in `cmd/engram/setup.go` and fill it in `setupRuntimeRowFromResult`. Add the closing line of the text report, as design.md D5 describes. Add `TestSetupCapabilities` in `cmd/engram/setup_capabilities_test.go`. Add the subtests `JSON row carries the levels`, `Claude Code row`, `Absent runtime still reports its levels`, `Generic row` and `Text report names the page`. Verify with `go test -v ./cmd/engram -run TestSetupCapabilities` and its `--- PASS` line. Covers: Setup rows report client capability levels
- [x] 5.2 Add the subtest `A gap is not a failure` to `TestSetupCapabilities`. It runs `--apply` against fake runtimes that converge. Verify with `go test -v ./cmd/engram -run 'TestSetupCapabilities/A_gap'` and its `--- PASS` line. Covers: Capability levels never change a setup outcome
- [x] 5.3 Document the `capabilities` field and the closing line in `docs-site/src/content/docs/guides/agent-setup.md`. Verify with `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build && go test -v ./cmd/engram -run TestAgentSetupGuideDocumentsDrift` and its `--- PASS` line. Covers: none

## 6. The primer

- [x] 6.1 Add the `prime.client` row to `internal/config/registry.go`, with `ENGRAM_CLIENT` and `--client`. Add `Client` to `PrimeConfig` and the `--client` flag to `engram prime`. Add the lookup of design.md D6 in `cmd/engram/prime.go`. Add `TestPrimeClient` in `cmd/engram/prime_test.go`, one subtest per scenario of the requirement. Title each subtest with its scenario name. Add `ENGRAM_CLIENT` to the variables that the test helper of `prime_test.go` clears. Verify with `go test -v ./cmd/engram -run TestPrimeClient` and its `--- PASS` line. Covers: Prime takes a client name
- [x] 6.2 Write the enforcement line in `renderPrimeText` and the `client` and `rule_enforcement` keys in the JSON primer. Add `TestPrimeRuleEnforcement`, one subtest per scenario: `Claude Code today`, `No client named`, `No rules`, `Client that enforces rules` (a direct render with the level `supported` and an empty line), `JSON primer`, `JSON primer with no client named` and `JSON primer with no rules`. Verify with `go test -v ./cmd/engram -run TestPrimeRuleEnforcement` and its `--- PASS` line. Covers: The primer states rule enforcement
- [x] 6.3 Regenerate the help and catalog goldens for the new flag. Verify with `task surfaces:gen && go test ./cmd/engram -run 'TestHelpGolden|TestCatalogGolden'`. Covers: none
- [x] 6.4 Document `--client` and `ENGRAM_CLIENT` in the session primer section of `docs-site/src/content/docs/guides/cli.md`. Verify with `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build`. Covers: none

## 7. The session-start hook

- [x] 7.1 Change `skill/engram/hooks/session-start-memory-recall`. Set `ENGRAM_CLIENT=claude-code` in the environment of the prime process only. Add the `claude-code` enforcement line to the fallback text, before its `list_rules` instruction. Add the pytest cases `test_primer_path`, `test_older_binary` and `test_fallback_path` to `skill/engram/hooks/tests/test_session_start_memory_recall.py`. Verify with `uv run --with pytest pytest skill/engram/hooks/tests -q -k 'primer_path or older_binary or fallback_path'`. Covers: The session-start hook names its client
- [x] 7.2 Add the subtest `Hook fallback carries the line` to `TestClientCapabilityConformance`: the hook file contains `surfaces.RuleEnforcementLine("claude-code")` verbatim. Verify with `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Hook'` and its `--- PASS` line. Covers: The session-start hook names its client
- [x] 7.3 Describe the enforcement line in the SessionStart section of `docs-site/src/content/docs/guides/plugin.md`. Verify with `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build && go test -v ./cmd/engram -run TestPluginGuideDocumentsPluginFirst` and its `--- PASS` line. Covers: none

## 8. The list_rules description

- [x] 8.1 Append `surfaces.RuleEnforcementSentence()` to the `list_rules` description in `internal/server/tools.go`. Add `TestListRulesDescription` in `internal/server/tools_test.go`, one subtest per scenario: `No client enforces rules`, `Description and reference agree` (read the region of `reference/tools.md` and of the `curating-memory` skill with `surfaces.ReadRegion`, require both, and compare each with the end of the live description) and `Input schema unchanged`. Verify with `go test -v ./internal/server -run TestListRulesDescription` and its `--- PASS` line. Covers: list_rules states where rules are enforced

## 9. Guidance

- [x] 9.1 Add one sentence to the CLAUDE.md memory contract, under the rule tools paragraph: no client enforces rules at tool time today, and docs-site `reference/clients.md` holds the level of each client and capability. Verify with `task lint:markdown`. Covers: none

## 10. Integration

- [ ] 10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`. Covers: none

## Workflow follow-up

- Run `/sb:openspec-review client-capability-table implementation` before the last task group, as `openspec/config.yaml` requires.
- After merge, archive the change and make sure that `openspec/specs/client-capabilities/spec.md` exists.
- When a parked issue records a verification result, update the cell in `internal/surfaces/clients.go` in its own change.
