---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-12T02:42:29+00:00
head: 5f3b8579922863549a8f13bde3a75d94d1aae478
round: 3
next_id: 67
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
| R-15 | verify | blocker | in-change | Task 10.1 is not done: "10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`." No verification run records `task` either. | tasks.md > 10. Integration — "10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`." | Run `task` at the head, and tick 10.1 when it exits 0. |  | severity? should-fix 0.67 | unmet-requirement |
| R-16 | verify | blocker | in-change | ver-2.1: Task 10.1, the full gate, is not done, and verification-runs.txt holds no run of `task`. So nothing shows that the whole lint and test suite passes at head.; ver-3.2: Task 10.1, the full gate `task`, is not done, and `verification-runs.txt` has no run of `task`. The task is not the review or the archive, so it is not exempt.; ver-4.1: Task 10.1 is not done. Its step is the full gate `task`, not this review or the archive, and no line of verification-runs.txt is a run of `task`. | tasks.md > 10. Integration — "- [ ] 10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`. Covers: none" | ver-2.1: Run `task` at head and tick 10.1 when it exits 0.; ver-3.2: Run `task`, and tick 10.1 when it exits 0.; ver-4.1: Run `task` at head, and tick 10.1 when it exits 0. |  |  | unmet-requirement |
| R-17 | verify | blocker | in-change | I7 names internal/surfaces/clients.go as the place that enforces both of its rules. That file enforces only the unique id. A shipped id that is renamed there passes ValidateClients(), and only the literal list in clients_test.go rejects it. | design.md > Invariants — "I7: A client id is unique, and no shipped id is renamed or removed. Enforced: `internal/surfaces/clients.go`." | Name `internal/surfaces/clients_test.go` beside `internal/surfaces/clients.go` in the Enforced path of I7. The code needs no change. |  |  | wrong-behaviour |
| R-64 | verify | blocker | in-change | the requirement 'Setup rows report client capability levels' is PARTIAL: The code produces the THEN of all five scenarios. The only test of `Generic row` checks one of the ten levels, and opencode shares that level, so it does not prove that the row carries the levels of generic (ver-1). | review > requirement — "Setup rows report client capability levels" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-65 | verify | blocker | in-change | the requirement 'The reference page renders the registry' is PARTIAL: The code is right: surfacesgen writes the region, the page at head equals the registry, and the CI step fails with the stated message. The proof is incomplete. For `Regenerated page`, no test asserts a level in the table (ver-3). For `Stale page`, no test or recorded run exists in the review input: design.md I5 plans no test, and task 3.3 records its manual run in the PR description only. Assert the cells, and give the review the recorded output of task 3.3. | review > requirement — "The reference page renders the registry" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-66 | verify | blocker | in-change | the requirement 'list_rules states where rules are enforced' is PARTIAL: The code at head meets all three scenarios, and the first two have an exact test. The only test of `Input schema unchanged` is weak (ver-1): it compares property names, not the schema. A comparison with the full schema makes the requirement MET. | review > requirement — "list_rules states where rules are enforced" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-18 | verify | should-fix | in-change | The scenario `Generic row` requires the levels declared for `generic`, but the subtest checks one of the ten pairs, `mcp-tools=partial`. opencode declares that same level, so a generic row that carried the opencode levels would pass. `JSON row carries the levels` compares all pairs, but its run selects no `generic` row, because generic is opt-in. | cmd/engram/setup_capabilities_test.go:59 — "if got := doc.Runtimes[0].Capabilities; !strings.Contains(got, "mcp-tools=partial") {" | Compare every pair of the generic row with the registry. For example, move the pair loop of `JSON row carries the levels` into a helper and call it on the generic row too. |  |  | false-test |
| R-19 | verify | should-fix | in-change | The subtest `Complete table on the page` counts rows and columns and never reads a cell. A renderer that writes a wrong level into the level table passes it. The CI diff regenerates the page with the same renderer, so it does not find that defect either. | internal/surfacesgen/main_test.go:169 — "if n := strings.Count(row, "\|") - 2; n != 6 {" | In that subtest, compare each capability row with the level that surfaces.DeclarationFor returns for each client, in the order of surfaces.Clients(). |  |  | false-test |
| R-20 | verify | should-fix | in-change | The subtest `Input schema unchanged` compares only the three property names and the absence of `required`. The scenario says that the whole input schema is the same as before. A changed type, item type or description of `scopes`, `tags` or `full` passes this subtest. | internal/server/tools_test.go:6658 — "slices.Sorted(maps.Keys(properties)), []string{"full", "scopes", "tags"}; !slices.Equal(got, want) {" | Compare the whole `tool.InputSchema` with a literal copy of the `list_rules` schema from before this change, for example with `reflect.DeepEqual` on the decoded JSON. |  |  | false-test |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | c5590a445fe9691b95fdfbd58c0e0db59ad8cea7 | eb602d9b6f85c31db795cc2a3490ce7636b72d761421855e21cdf0d32abba0de | d39f029cdc8e | changes-requested | 14 | 0 | 0 | 0 |  |
| 2 | plan | check | 8ff36d0b4c0713433e1f16d0b389ec29a1ada75c | 8758bdf29fca2f61cbc2dc891dba8908cd3a2fc4514fc98fd75043971a5c07a0 | 6cfe666cd70c | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 5f3b8579922863549a8f13bde3a75d94d1aae478 | ea4080939e0009f1bb9bd03e00428ffdbbadcdaca39e90323770e1ad2d55a8fb | 6cfe666cd70c | changes-requested | 9 | 0 | 0 | 0 |  |

## Judge

judge: 12 questions, 0.001 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Setup rows report client capability levels | PARTIAL | cmd/engram/setup.go:876 — "Capabilities: setupCapabilities(r.Runtime),"; cmd/engram/setup.go:572 — "_, err := fmt.Fprintf(cmd.OutOrStdout(), "\\n%s\\n", setupCapabilitiesLine)"; cmd/engram/setup_capabilities_test.go:34 — "if !slices.Equal(names, surfaces.Capabilities()) {"; cmd/engram/setup_capabilities_test.go:59 — "if got := doc.Runtimes[0].Capabilities; !strings.Contains(got, "mcp-tools=partial") {" | The code produces the THEN of all five scenarios. The only test of `Generic row` checks one of the ten levels, and opencode shares that level, so it does not prove that the row carries the levels of generic (ver-1). | 3 |
| Capability levels never change a setup outcome | MET | cmd/engram/setup.go:985 — "class := setup.Classify(setupResultsFromRows(rows))"; cmd/engram/setup.go:894 — "row.Outcome = string(outcome)"; cmd/engram/setup_capabilities_test.go:107 — "if !strings.Contains(row.Capabilities, "session-primer=unknown") {"; cmd/engram/setup_capabilities_test.go:110 — "if row.Outcome != string(setup.OutcomeAlreadyCorrect) && row.Outcome != string(setup.OutcomeWrote) {" |  | 3 |
| Each client declares each capability once | MET | internal/surfaces/clients.go:256 — "declared twice"; internal/surfaces/clients.go:263 — "no declaration"; internal/surfaces/clients_test.go:47 — "if n := len(Declarations()); n != 60 {"; internal/surfaces/clients_test.go:55 — "wantInvalid(t, validateClientSet(Clients(), set), "opencode", "skills", "no declaration")" |  | 3 |
| A declaration has exactly one level | MET | internal/surfaces/clients.go:271 — "if !slices.Contains(levels, d.Level) {"; internal/surfaces/clients.go:286 — "if d.Adapter == "" {"; internal/surfaces/clients.go:293 — "if d.Adapter != "" {"; internal/surfaces/clients_test.go:123 — "wantInvalid(t, validateClientSet(Clients(), set), c.client, c.capability, c.want)" |  | 3 |
| An unknown cell names its verification | MET | internal/surfaces/clients.go:297 — "if d.Verify == "" {"; internal/surfacesgen/main.go:217 — "cmp.Or(d.Verify, "Not applicable")"; internal/surfaces/clients_test.go:116 — ""Unknown without steps", ClientCodex, CapSessionPrimer"; internal/surfacesgen/main_test.go:184 — "strings.Contains(row, d.Verify)" |  | 3 |
| Each gap names its tracking issue | MET | internal/surfaces/clients.go:301 — "if d.Level != LevelSupported && d.Issue <= 0 {"; internal/surfaces/clients_test.go:115 — ""Gap without an issue", ClientChatGPT, CapSkills"; internal/surfaces/clients_test.go:78 — "if d.Level != LevelSupported \|\| d.Issue != 0 {" |  | 3 |
| Client ids are stable | MET | internal/surfaces/clients.go:238 — "if !kebabCase.MatchString(c.ID) {"; internal/surfaces/clients.go:241 — "if ids[c.ID] {"; internal/surfaces/clients_test.go:71 — "if _, ok := ClientByID(id); !ok {"; internal/setupgen/clients_conformance_test.go:165 — ""Setup runtime without a client"" |  | 3 |
| The reference page renders the registry | PARTIAL | internal/surfacesgen/main.go:252 — "surfaces.WriteRegion(clientCapabilitiesPath, clientCapabilitiesRegionID, renderClientCapabilities())"; .github/workflows/ci.yaml:331 — "(echo "interface surfaces are stale; run 'task surfaces:gen'"; exit 1)"; internal/surfacesgen/main_test.go:169 — "if n := strings.Count(row, "\|") - 2; n != 6 {" | The code is right: surfacesgen writes the region, the page at head equals the registry, and the CI step fails with the stated message. The proof is incomplete. For `Regenerated page`, no test asserts a level in the table (ver-3). For `Stale page`, no test or recorded run exists in the review input: design.md I5 plans no test, and task 3.3 records its manual run in the PR description only. Assert the cells, and give the review the recorded output of task 3.3. | 3 |
| Declarations agree with our own adapters | MET | internal/setupgen/clients_conformance_test.go:95 — "if (claims && !ships) \|\| (d.Level == surfaces.LevelNone && ships) {"; internal/setupgen/clients_conformance_test.go:105 — "if !filepath.IsLocal(d.Evidence) {"; internal/setupgen/clients_conformance_test.go:122 — "range checkClientCapabilities(root, surfaces.Declarations(), shipped)"; internal/setupgen/clients_conformance_test.go:174 — "if len(problems) != 1 {"; skill/engram/hooks/hooks.json:15 — ""PostToolUse": [" |  | 3 |
| No client is declared to enforce rules until a judge ships | MET | internal/surfaces/clients.go:283 — "if d.Capability == CapRuleJudge {"; docs-site/src/content/docs/reference/clients.md:48 — "\| `rule-judge` \| planned \| none \| none \| none \| none \| none \|"; internal/surfaces/clients_test.go:88 — "if d.Level == LevelSupported \|\| d.Level == LevelPartial {"; internal/surfaces/clients_test.go:117 — ""Rule judge declared too early", ClientClaudeCode, CapRuleJudge" |  | 3 |
| list_rules states where rules are enforced | PARTIAL | internal/server/tools.go:3582 — "surfaces.RuleEnforcementSentence()), Annotations: annotationsFor("list_rules")},"; internal/surfaces/clients.go:343 — "return "No client enforces rules at tool time, so the agent must follow them itself.""; internal/surfacesgen/main.go:256 — "surfaces.WriteRegion(path, ruleEnforcementRegionID, surfaces.RuleEnforcementSentence()); err != nil {"; docs-site/src/content/docs/reference/tools.md:792 — "No client enforces rules at tool time, so the agent must follow them itself."; skill/engram/skills/curating-memory/SKILL.md:62 — "No client enforces rules at tool time, so the agent must follow them itself."; internal/server/rules.go:46 — "Scopes []string `json:"scopes,omitempty""; internal/server/tools_test.go:6634 — "want := "No client enforces rules at tool time, so the agent must follow them itself."; !strings.HasSuffix(tool.Descript"; internal/server/tools_test.go:6647 — "if !strings.HasSuffix(tool.Description, ". "+sentence) {" | The code at head meets all three scenarios, and the first two have an exact test. The only test of `Input schema unchanged` is weak (ver-1): it compares property names, not the schema. A comparison with the full schema makes the requirement MET. | 3 |
| Prime takes a client name | MET | internal/config/registry.go:268 — "{Key: "prime.client", Env: "ENGRAM_CLIENT", Flag: "client"},"; cmd/engram/prime.go:137 — "return e, usageErrorf("field=client hint=enum: %s %q: must be one of: %s", name, client, primeClientIDs())"; cmd/engram/prime.go:187 — "enforcement, err := resolvePrimeEnforcement(cfg.Prime.Client, cmd.Flags().Changed("client"))"; cmd/engram/prime_test.go:1063 — "{"Flag wins over the environment", map[string]string{"ENGRAM_CLIENT": "codex"}, []string{"--client", "claude-code"}, "cl"; cmd/engram/prime_test.go:1089 — "for _, w := range append(c.want, "field=client hint=enum") {"; cmd/engram/prime_test.go:1097 — "if n := f.requestCount(); n != 0 {" |  | 3 |
| The primer states rule enforcement | MET | cmd/engram/prime.go:489 — "if e.line != "" {"; cmd/engram/prime.go:576 — "doc.RuleEnforcement = &primeEnforcementDoc{Level: e.level, Line: e.line}"; internal/surfaces/clients.go:324 — "return "Rule enforcement: " + clientID + " does not enforce these rules at tool time." + follow"; cmd/engram/prime_test.go:1136 — "Rule enforcement: claude-code does not enforce these rules at tool time. You must follow them yourself."; cmd/engram/prime_test.go:1161 — "wantInOrder(t, b.String(), "## Rules\\n\\n- rule000001")"; internal/surfaces/clients_test.go:144 — "if (line == "") != enforces[id] {" |  | 3 |
| The session-start hook names its client | MET | skill/engram/hooks/session-start-memory-recall:186 — "env={**os.environ, "ENGRAM_CLIENT": CLIENT},"; skill/engram/hooks/session-start-memory-recall:151 — "lines += ["", RULE_ENFORCEMENT, ""]"; skill/engram/hooks/tests/test_session_start_memory_recall.py:274 — "assert ENFORCEMENT in ctx"; skill/engram/hooks/tests/test_session_start_memory_recall.py:289 — "assert ctx.startswith(PRIMER.rstrip())"; skill/engram/hooks/tests/test_session_start_memory_recall.py:297 — "assert ctx.index(ENFORCEMENT) < ctx.index("mcp__engram__list_rules")"; internal/setupgen/clients_conformance_test.go:191 — "if line == "" \|\| !strings.Contains(string(hook), `"`+line+`"`) {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| JSON row carries the levels | cmd/engram/setup_capabilities_test.go: TestSetupCapabilities/JSON row carries the levels | covered | pass | 3 |
| Claude Code row | cmd/engram/setup_capabilities_test.go: TestSetupCapabilities/Claude Code row | covered | pass | 3 |
| Absent runtime still reports its levels | cmd/engram/setup_capabilities_test.go: TestSetupCapabilities/Absent runtime still reports its levels | covered | pass | 3 |
| Generic row | cmd/engram/setup_capabilities_test.go: TestSetupCapabilities/Generic row | partial | pass | 3 |
| Text report names the page | cmd/engram/setup_capabilities_test.go: TestSetupCapabilities/Text report names the page | covered | pass | 3 |
| A gap is not a failure | cmd/engram/setup_capabilities_test.go: TestSetupCapabilities/A gap is not a failure | covered | pass | 3 |
| Complete table | internal/surfaces/clients_test.go: TestValidateClients/Complete table | covered | pass | 3 |
| Missing pair | internal/surfaces/clients_test.go: TestValidateClients/Missing pair | covered | pass | 3 |
| Duplicate pair | internal/surfaces/clients_test.go: TestValidateClients/Duplicate pair | covered | pass | 3 |
| Level outside the set | internal/surfaces/clients_test.go: TestValidateClients/Level outside the set | covered | pass | 3 |
| Supported without evidence | internal/surfaces/clients_test.go: TestValidateClients/Supported without evidence | covered | pass | 3 |
| Supported without an adapter | internal/surfaces/clients_test.go: TestValidateClients/Supported without an adapter | covered | pass | 3 |
| None with an adapter | internal/surfaces/clients_test.go: TestValidateClients/None with an adapter | covered | pass | 3 |
| Planned without an issue | internal/surfaces/clients_test.go: TestValidateClients/Planned without an issue | covered | pass | 3 |
| Unknown without steps | internal/surfaces/clients_test.go: TestValidateClients/Unknown without steps | covered | pass | 3 |
| Unknown cell on the page | internal/surfacesgen/main_test.go: TestRenderClientCapabilities/Unknown cell on the page | covered | pass | 3 |
| Gap without an issue | internal/surfaces/clients_test.go: TestValidateClients/Gap without an issue | covered | pass | 3 |
| Supported cell carries no issue | internal/surfaces/clients_test.go: TestValidateClients/Supported cell carries no issue | covered | pass | 3 |
| Setup runtime without a client | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Setup runtime without a client | covered | pass | 3 |
| Shipped client id renamed | internal/surfaces/clients_test.go: TestValidateClients/Shipped client id renamed | covered | pass | 3 |
| Duplicate client id | internal/surfaces/clients_test.go: TestValidateClients/Duplicate client id | covered | pass | 3 |
| Client id with a capital letter | internal/surfaces/clients_test.go: TestValidateClients/Client id with a capital letter | covered | pass | 3 |
| Regenerated page | internal/surfacesgen/main_test.go: TestRenderClientCapabilities/Complete table on the page | partial | pass | 3 |
| Stale page | none | missing | pass | 3 |
| Declared hook without the hook | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Declared hook without the hook | covered | pass | 3 |
| Supported hook cell without a plugin | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Supported hook cell without a plugin | covered | pass | 3 |
| Evidence path does not exist | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Evidence path does not exist | covered | pass | 3 |
| Shipped adapter declared as none | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Shipped adapter declared as none | covered | pass | 3 |
| Skills delivery agrees with setup | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Skills delivery agrees with setup | covered | pass | 3 |
| Rule judge today | internal/surfaces/clients_test.go: TestValidateClients/Rule judge today | covered | pass | 3 |
| Rule judge declared too early | internal/surfaces/clients_test.go: TestValidateClients/Rule judge declared too early | covered | pass | 3 |
| No client enforces rules | internal/server/tools_test.go: TestListRulesDescription/No_client_enforces_rules | covered | pass | 3 |
| Description and reference agree | internal/server/tools_test.go: TestListRulesDescription/Description_and_reference_agree | covered | pass | 3 |
| Input schema unchanged | internal/server/tools_test.go: TestListRulesDescription/Input_schema_unchanged | partial | pass | 3 |
| Flag wins over the environment | cmd/engram/prime_test.go: TestPrimeClient/Flag wins over the environment | covered | pass | 3 |
| Unknown client in the flag | cmd/engram/prime_test.go: TestPrimeClient/Unknown client in the flag | covered | pass | 3 |
| Unknown client in the environment | cmd/engram/prime_test.go: TestPrimeClient/Unknown client in the environment | covered | pass | 3 |
| Explicitly empty flag | cmd/engram/prime_test.go: TestPrimeClient/Explicitly empty flag | covered | pass | 3 |
| Blank variable | cmd/engram/prime_test.go: TestPrimeClient/Blank variable | covered | pass | 3 |
| Empty variable | cmd/engram/prime_test.go: TestPrimeClient/Empty variable | covered | pass | 3 |
| Claude Code today | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/Claude Code today | covered | pass | 3 |
| No client named | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/No client named | covered | pass | 3 |
| No rules | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/No rules | covered | pass | 3 |
| Client that enforces rules | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/Client that enforces rules | covered | pass | 3 |
| JSON primer | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/JSON primer | covered | pass | 3 |
| JSON primer with no client named | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/JSON primer with no client named | covered | pass | 3 |
| JSON primer with no rules | cmd/engram/prime_test.go: TestPrimeRuleEnforcement/JSON primer with no rules | covered | pass | 3 |
| Primer path | skill/engram/hooks/tests/test_session_start_memory_recall.py: test_primer_path | covered | pass | 3 |
| Older binary | skill/engram/hooks/tests/test_session_start_memory_recall.py: test_older_binary | covered | pass | 3 |
| Fallback path | skill/engram/hooks/tests/test_session_start_memory_recall.py: test_fallback_path | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `gh issue view 1087 -R seanb4t/engram --comments`
- exit 0: `go test -v ./internal/surfaces -run TestValidateClients`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Unknown'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Rule_judge'`
- exit 0: `go test -v ./internal/surfaces -run TestPropertyRuleEnforcementLine`
- exit 0: `task lint:markdown && pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build`
- exit 0: `task surfaces:gen && task skills:vendor && go test ./internal/skills && go test -v ./internal/surfacesgen -run TestRenderClientCapabilities`
- exit 0: `git status --short`
- exit 0: `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build`
- exit 0: `go test -v ./internal/setupgen -run TestClientCapabilityConformance`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Setup_runtime'`
- exit 0: `go test -v ./cmd/engram -run TestSetupCapabilities`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/A_gap'`
- exit 0: `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build && go test -v ./cmd/engram -run TestAgentSetupGuideDocumentsDrift`
- exit 0: `go test -v ./cmd/engram -run TestPrimeClient`
- exit 0: `go test -v ./cmd/engram -run TestPrimeRuleEnforcement`
- exit 0: `task surfaces:gen && go test ./cmd/engram -run 'TestHelpGolden|TestCatalogGolden'`
- exit 0: `uv run --with pytest pytest skill/engram/hooks/tests -q -k 'primer_path or older_binary or fallback_path'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Hook'`
- exit 0: `pnpm --dir docs-site install --frozen-lockfile && pnpm --dir docs-site build && go test -v ./cmd/engram -run TestPluginGuideDocumentsPluginFirst`
- exit 0: `go test -v ./internal/server -run TestListRulesDescription`
- exit 0: `task lint:markdown`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/JSON row carries the levels'`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/Claude Code row'`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/Absent runtime still reports its levels'`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/Generic row'`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/Text report names the page'`
- exit 0: `go test -v ./cmd/engram -run 'TestSetupCapabilities/A gap is not a failure'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Complete table'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Missing pair'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Duplicate pair'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Level outside the set'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Supported without evidence'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Supported without an adapter'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/None with an adapter'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Planned without an issue'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Unknown without steps'`
- exit 0: `go test -v ./internal/surfacesgen -run 'TestRenderClientCapabilities/Unknown cell on the page'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Gap without an issue'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Supported cell carries no issue'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Setup runtime without a client'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Shipped client id renamed'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Duplicate client id'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Client id with a capital letter'`
- exit 0: `go test -v ./internal/surfacesgen -run 'TestRenderClientCapabilities/Complete table on the page'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Declared hook without the hook'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Supported hook cell without a plugin'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Evidence path does not exist'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Shipped adapter declared as none'`
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Skills delivery agrees with setup'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Rule judge today'`
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Rule judge declared too early'`
- exit 0: `go test -v ./internal/server -run 'TestListRulesDescription/No_client_enforces_rules'`
- exit 0: `go test -v ./internal/server -run 'TestListRulesDescription/Description_and_reference_agree'`
- exit 0: `go test -v ./internal/server -run 'TestListRulesDescription/Input_schema_unchanged'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeClient/Flag wins over the environment'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeClient/Unknown client in the flag'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeClient/Unknown client in the environment'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeClient/Explicitly empty flag'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeClient/Blank variable'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeClient/Empty variable'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/Claude Code today'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/No client named'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/No rules'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/Client that enforces rules'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/JSON primer'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/JSON primer with no client named'`
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeRuleEnforcement/JSON primer with no rules'`
- exit 0: `uv run --with pytest pytest skill/engram/hooks/tests/test_session_start_memory_recall.py::test_primer_path -q`
- exit 0: `uv run --with pytest pytest skill/engram/hooks/tests/test_session_start_memory_recall.py::test_older_binary -q`
- exit 0: `uv run --with pytest pytest skill/engram/hooks/tests/test_session_start_memory_recall.py::test_fallback_path -q`

## Dropped

None.

## Lens notes

- verify: This batch grades the two agent-setup requirements only. The other requirements belong to the other batches.
- verify: tasks.md places the implementation review before the last task group, so task 10.1 is open by that order. The task is the full gate and not the review itself, so the exception for an open task does not apply.
- verify: The text of the GitHub issues #656, #732, #884, #1059, #1228, #1229 and #1230 was not read, because this agent has no network tool. So the rule that a gap issue names the upstream change or the verification rests on task 1.1, and no scenario tests it.
- verify: unlisted-edge: a hook cell at `planned` for a runtime that installs the hook passes the conformance test, because the test rejects only `none` there. No requirement states a result for it.
- verify: openspec/config.yaml orders this review before the final task group, so the open task 10.1 is expected at this point. It is a finding because the review rule exempts only the review and the archive.
- verify: The input schema itself is unchanged at head: `listRulesArgs` is in internal/server/rules.go, and diff-files.txt does not list that file. ver-1 is about the test only.
- verify: ver-2 belongs to no requirement, so another batch can report the same open task. openspec/config.yaml asks for this review before the final task group, so the author left 10.1 open on purpose.
- verify: The key table and the exit code 2 row of docs-site/src/content/docs/guides/cli.md do not list `client`, `rule_enforcement` or a rejected client. The section `Name the client` of the same page states all three.
- verify: openspec/changes/client-capability-table/tasks.md asks for this review before the last task group, so 10.1 is open by the order of the workflow. The agent rules except only a task whose one step is the review or the archive.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Requirement: Declarations agree with our own adapters"],"`supported` or `partial` cell SHALL have that adapter. A `none` cell SHALL have none. The test"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | D9 compares the hook capabilities with hooks.json for claude-code only, and forbids only `none` for the plugin runtimes. A false `supported` on session-primer, capture-nudge or host-hooks for opencode or generic passes every check of D9, so the requirement that a supported cell has its adapter is not produced, and I2 is not enforced. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Scenario: Unknown cell on the page"],"each `unknown` cell shows its verification steps beside it"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.61 | No task proves that the page shows the verification steps of each `unknown` cell. Task 2.3, the only task that covers the requirement, tests the validator only, and tasks 3.2 and 3.3 check regeneration and drift, never the content. A renderer that drops the steps passes every planned check. |
| R-3 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D3: The first table"],"native copy in `internal/setup/opencode.go`, and the printed guidance in"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | D3 cites printed skill guidance in internal/setup/generic.go as the evidence for generic/skills = partial. That file authors only the MCP config and sets SkillFormatNone. The guidance comes from setupApplySkillsFacet in cmd/engram/setup.go, as skills_content in the JSON report. D9 then asks the level to agree with Plan.Skills.Format, which for generic says that no skills target exists. |
| R-4 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Conformance against our own adapters"],"Factor the comparison into a helper that takes a declaration table. Each subtest then feeds a changed copy."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | Task 4.1 gives the conformance helper only a declaration table to vary, but two of its scenarios vary the adapter: a `hooks.json` with no PostToolUse hook, and an opencode plan with no native skills target. In both, the declaration keeps its real value `supported`, so a changed table cannot build the WHEN step. |
| R-5 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The registry"],"Add the subtest `Rule judge today` to `TestValidateClients`."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The rule that no `rule-judge` cell is `supported` or `partial` has one planned subtest, `Rule judge today`, and the task names no edge value for it. The real table holds only `planned` and `none`, so the subtest passes on it even if `ValidateClients()` never checks the rule. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Requirement: A declaration has exactly one level"],"`supported` and `partial` SHALL name the adapter that engram ships and its evidence."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The spec requires a `supported` or `partial` declaration to name its adapter, and a `none` declaration to state that there is none. The rule list of `ValidateClients()` in D2 has no check of the `Adapter` field, and no task tests one. A `supported` cell with an empty adapter, or a `none` cell with an adapter, passes validation. |
| R-7 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","D9: The conformance test reads our adapters only"],"Each `Evidence` path exists in the repository."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | D9 requires each `Evidence` path to exist, but no subtest of task 4.1 feeds a path that does not exist. The run on the real table passes also when the check is absent or resolves from the wrong directory. This check is the only conformance the hosted `supported` and `partial` cells get. |
| R-8 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/rule-memory/spec.md","Scenario: Description and reference agree"],"the sentence in `reference/tools.md` and in the `curating-memory` skill equals the sentence in the `list_rules` description byte for byte"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The scenario needs the same sentence in three places, but task 8.1 compares the description with `reference/tools.md` only. If the `rule-enforcement` target for the skill is missing in the generator, the skill region stays empty, regeneration gives no diff and the test passes. |
| R-9 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","3. The generated page and regions"],"run the CI step `go run ./internal/surfacesgen && git diff --exit-code -- docs-site/`"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The `Stale page` check of task 3.3 gives a wrong result on an uncommitted page. `git diff --exit-code` ignores an untracked file, so it exits 0 for the new `clients.md`; a probe confirmed this. Uncommitted edits of task 3.1 to `tools.md` make it exit 1 for the wrong reason. The command also omits the message that the THEN step requires. |
| R-10 | 1 | 3 | should-fix | in-change | next-change | ["artifact",["specs/client-capabilities/spec.md","Requirement: Client ids are stable"],"A client id SHALL NOT change once a release ships it,"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The spec says that a client id never changes after a release ships it and that the ids are unique. The plan compares only the four setup ids with `setup.Names()`. Nothing pins `claude-ai` and `chatgpt`: a rename to another kebab-case id passes the format check and the pair count. No subtest covers a repeated client id, and `## Invariants` lists neither rule. |
| R-11 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","6. The primer"],"`Client that enforces rules` (on a test table)"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | Task 6.2 tests `Client that enforces rules` on a test table from `cmd/engram`, but D7 gives `RuleEnforcementLine` only a client id, so it reads the package literal. A test in another package cannot give it a table, and the real table never holds `supported` for `rule-judge`. The scenario then has no reachable test of the primer. |
| R-12 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Open Questions"],"The key name `ENGRAM_CLIENT`. The key is only read by `engram prime` today, and a later change"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.71 | The key name ENGRAM_CLIENT is listed as an open question, but the session-primer spec and task 6.1 already fix it. A rename would change the spec, so it is not a deferrable question. |
| R-13 | 1 | 3 | suggestion | in-change |  | ["path","docs-site/src/content/docs/guides/agent-setup.md",241] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.68 | A Claude Code whose plugin CLI does not work gets the native skills copy and no hooks, but its setup row still reads session-primer=supported. No scenario covers this row, and Not covered does not list it. |
| R-14 | 1 | 3 | suggestion | in-change |  | ["artifact",["specs/session-primer/spec.md","Requirement: Prime takes a client name"],"`--client` SHALL take precedence over `ENGRAM_CLIENT`. An empty"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.72 | An explicitly empty `--client ""` with `ENGRAM_CLIENT` set has no scenario and no entry in `## Not covered`. The flag overlay turns it into an empty value, so prime silently drops the variable and names no client. The neighbour `--scope ""` is a usage error. A blank value such as `ENGRAM_CLIENT=" "` is also not stated. |
| R-15 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","10. Integration"],"10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`."] | fixed | c31494f6ae39bc0a83cc52db69584bfc90f82ebd | 3 |  | severity? should-fix 0.67 | Task 10.1 is not done: "10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`." No verification run records `task` either. |
| R-16 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","10. Integration"],"- [ ] 10.1 Run the full gate. `charts/` and `ui/` do not change. Verify with `task`. Covers: none"] | fixed | c31494f6ae39bc0a83cc52db69584bfc90f82ebd | 3 |  |  | ver-2.1: Task 10.1, the full gate, is not done, and verification-runs.txt holds no run of `task`. So nothing shows that the whole lint and test suite passes at head.; ver-3.2: Task 10.1, the full gate `task`, is not done, and `verification-runs.txt` has no run of `task`. The task is not the review or the archive, so it is not exempt.; ver-4.1: Task 10.1 is not done. Its step is the full gate `task`, not this review or the archive, and no line of verification-runs.txt is a run of `task`. |
| R-17 | 3 | 3 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I7: A client id is unique, and no shipped id is renamed or removed. Enforced: `internal/surfaces/clients.go`."] | fixed | 4a85a6a9e44666c7bba9635bedb1c6f024fd782b | 3 |  | severity? should-fix 0.60 | I7 names internal/surfaces/clients.go as the place that enforces both of its rules. That file enforces only the unique id. A shipped id that is renamed there passes ValidateClients(), and only the literal list in clients_test.go rejects it. |
| R-18 | 3 | 3 | should-fix | in-change | false-test | ["path","cmd/engram/setup_capabilities_test.go",59] | fixed | f2920698135de675284007d9cb13c10ba0ea852a | 3 |  |  | The scenario `Generic row` requires the levels declared for `generic`, but the subtest checks one of the ten pairs, `mcp-tools=partial`. opencode declares that same level, so a generic row that carried the opencode levels would pass. `JSON row carries the levels` compares all pairs, but its run selects no `generic` row, because generic is opt-in. |
| R-19 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/surfacesgen/main_test.go",169] | fixed | f2920698135de675284007d9cb13c10ba0ea852a | 3 |  |  | The subtest `Complete table on the page` counts rows and columns and never reads a cell. A renderer that writes a wrong level into the level table passes it. The CI diff regenerates the page with the same renderer, so it does not find that defect either. |
| R-20 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/server/tools_test.go",6658] | fixed | f2920698135de675284007d9cb13c10ba0ea852a | 3 |  |  | The subtest `Input schema unchanged` compares only the three property names and the absence of `required`. The scenario says that the whole input schema is the same as before. A changed type, item type or description of `scopes`, `tags` or `full` passes this subtest. |
| R-64 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Setup rows report client capability levels"] | fixed | f2920698135de675284007d9cb13c10ba0ea852a | 3 |  |  | the requirement 'Setup rows report client capability levels' is PARTIAL: The code produces the THEN of all five scenarios. The only test of `Generic row` checks one of the ten levels, and opencode shares that level, so it does not prove that the row carries the levels of generic (ver-1). |
| R-65 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The reference page renders the registry"] | fixed | f2920698135de675284007d9cb13c10ba0ea852a | 3 |  |  | the requirement 'The reference page renders the registry' is PARTIAL: The code is right: surfacesgen writes the region, the page at head equals the registry, and the CI step fails with the stated message. The proof is incomplete. For `Regenerated page`, no test asserts a level in the table (ver-3). For `Stale page`, no test or recorded run exists in the review input: design.md I5 plans no test, and task 3.3 records its manual run in the PR description only. Assert the cells, and give the review the recorded output of task 3.3. |
| R-66 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"list_rules states where rules are enforced"] | fixed | f2920698135de675284007d9cb13c10ba0ea852a | 3 |  |  | the requirement 'list_rules states where rules are enforced' is PARTIAL: The code at head meets all three scenarios, and the first two have an exact test. The only test of `Input schema unchanged` is weak (ver-1): it compares property names, not the schema. A comparison with the full schema makes the requirement MET. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 18f093386d1c0c800d5d03bd6649637837925f84 |
| cmd/engram/prime.go | 1198f1aa069b82fd4032b329a2d3761cc8e91b64 |
| cmd/engram/prime_test.go | a03d131ded84501151888b3f9fd065bd095409e9 |
| cmd/engram/setup.go | 71216b001e5e0ca1d1394f2279873fc356b57cbb |
| cmd/engram/setup_capabilities_test.go | 9652d42157f9e46bfb5cb37df23e51c1259b6655 |
| cmd/engram/testdata/catalog.golden | 05e075ee246085195e58f27794279daed7d51cad |
| cmd/engram/testdata/help.golden | ba08088076b048880e5088f5a957855d23860d99 |
| docs-site/src/content/docs/guides/agent-setup.md | 314e5afcf3e176a9889b7ac8079c4e88d8f63673 |
| docs-site/src/content/docs/guides/cli.md | 5f2030ea3f273cf8a74341e12aa86eb395832525 |
| docs-site/src/content/docs/guides/deploy.md | 79dc549592f384fc5c78ad45960e07eb047f17eb |
| docs-site/src/content/docs/guides/plugin.md | 618bc3d9d4568a85bfb8c1c9e0639dfefd8c38b2 |
| docs-site/src/content/docs/reference/clients.md | 9e430faa924748239299870bd5fe3f511d6854d8 |
| docs-site/src/content/docs/reference/tools.md | 13bc8b3ec9d239d6d538df4717d91e781a7d64b4 |
| internal/config/config.go | 7047bc90f4f8d66e01064330ed8933dec716885f |
| internal/config/registry.go | a865608759f9d916686ae8e2dfb762eb9b4ab4e7 |
| internal/server/tools.go | 953808d4447188cdb0e2a9e4918f1a1f3233e230 |
| internal/server/tools_test.go | 4b853ac131404dd9503cfab9448e2f103a16e6b7 |
| internal/setupgen/clients_conformance_test.go | 5519ab55cae14b9ddc406c83ee982e5269e930a6 |
| internal/skills/data/curating-memory/SKILL.md | 99a93f1cab083e1b2d0782d2b3fa7139536f94b2 |
| internal/surfaces/clients.go | 76cb3122f34c22e0944a543b159bfbf29fded829 |
| internal/surfaces/clients_test.go | b8d63a51684708ee6aeceecedd6f333c2e742775 |
| internal/surfacesgen/main.go | ec516d8f93bcd28fda7f2aaa06c97742c729df17 |
| internal/surfacesgen/main_test.go | 354e4cb64ba255d31ccc3e81166251f0051f3cbb |
| openspec/changes/client-capability-table/.openspec.yaml | 16529e1e4a40475962de17f5aca1e34a3d9de258 |
| openspec/changes/client-capability-table/clarify.md | ae7bc8738c77367118e132cab5d128f2003176f4 |
| openspec/changes/client-capability-table/design.md | d2b9a6346b90002458f56a1c54d47fa9baf57329 |
| openspec/changes/client-capability-table/proposal.md | 2b0e86969bf01cba80459f9f5665e64c0332f017 |
| openspec/changes/client-capability-table/specs/agent-setup/spec.md | f108f47d3798337584609c91bb984328be7f73df |
| openspec/changes/client-capability-table/specs/client-capabilities/spec.md | 3489ed6e99372ad85b879a9c2653aef4888d7b81 |
| openspec/changes/client-capability-table/specs/rule-memory/spec.md | 492a4349922438a974e2a9cca12cb3b421090e5c |
| openspec/changes/client-capability-table/specs/session-primer/spec.md | 2ed525372056b0eec68fcce46f8daa77e6b0c91c |
| openspec/changes/client-capability-table/tasks.md | sha256:cbf5a350416e4885d5ec99074018b76226f31ff80a8c504db773ae2eb8756bca |
| openspec/review.json | absent |
| skill/engram/hooks/session-start-memory-recall | 19319f3d762aec28523375621eb07bee30e8942b |
| skill/engram/hooks/tests/test_session_start_memory_recall.py | 41675c61e0d634774e323a8768001e06dbc3765c |
| skill/engram/skills/curating-memory/SKILL.md | 99a93f1cab083e1b2d0782d2b3fa7139536f94b2 |

## Plan review (2026-12-12)

Verdict approve at head 8ff36d0b4c0713433e1f16d0b389ec29a1ada75c.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
