# Tasks

## 1. Preflight counts

- [ ] 1.1 In each deployment, run a Qdrant facet query on `scope`. Count the records in `user`, `rule:user` and `discovery:user`. Count the records whose scope starts with `user:` or `discovery:user:`. Count the `shared` ones apart. Record only the counts, per deployment, in a comment on #1077. Verify with `gh issue view 1077 -R seanb4t/engram --comments`. Covers: none

## 2. The tier helpers

- [x] 2.1 Add the constants `User`, `RuleUser` and `DiscoveryUser` and the helpers `IsUserTier` and `UserTierTail` to `internal/scope/scope.go`, as design.md D1 describes. `UserTierTail` also matches the three bare prefixes. Add `TestPropertyUserTierScope` in `internal/scope/scope_property_test.go`. Verify with `go test -v ./internal/scope -run TestPropertyUserTierScope` and its `--- PASS: TestPropertyUserTierScope` line. Covers: none

## 3. Owner-only reads

- [x] 3.1 Add `internal/authz/policies/user_tier_private.cedar` and its `policyFiles` entry, as design.md D3 describes. Extend `TestPropertyAuthz` with the user-tier property and with the scope pool of design.md D9, near misses included. Verify with `go test -v ./internal/authz -run TestPropertyAuthz` and its `--- PASS: TestPropertyAuthz` line. Covers: Only the owner can read a user-tier record
- [x] 3.2 Add the user-tier scope exclusion to the shared bucket of `Store.ownerOrSharedCondition` in `internal/store/store.go`. The existing store tests pass unchanged. Verify with `go test ./internal/store`. Covers: Only the owner can read a user-tier record
- [x] 3.3 Add `TestUserTierOwnerOnlyRead` in `internal/server`. Give it one subtest per scenario of its requirement, titled by scenario, on the MCP and the Connect lane. Seed the "stored shared before this change" records with a direct store upsert, in `user` for its scenario and in `rule:user` and `discovery:user` for the scenario "Shared records in the rule and discovery user tier". Verify with `go test -v ./internal/server -run TestUserTierOwnerOnlyRead` and its `--- PASS` line. Covers: Only the owner can read a user-tier record
- [x] 3.4 Add `TestUserTierCrossSpineCoverage` in `internal/server` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestUserTierCrossSpineCoverage` and its `--- PASS` line. Covers: Cross-spine coverage names the user tier only for its owner
- [ ] 3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion, as design.md Risks names. Record the numbers in a comment on #1077. Verify with `gh issue view 1077 -R seanb4t/engram --comments`. Covers: none

## 4. Writes

- [x] 4.1 Accept `rule:user` in `validRuleScope` and make `deps.storeRule` set the visibility from the tier, as design.md D2 describes. Update the `scope` jsonschema text of `store_rule` and `store_discovery`, the prefix rejection text of `validateStoreRule` and `listRuleRecords`, and the `--scope` usage of `engram store-rule` and `engram rules`. Add `TestUserTierScopes` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestUserTierScopes` and its `--- PASS` line. Covers: Three exact scope strings name the user tier
- [x] 4.2 Add `TestRuleVisibilityFollowsTier` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRuleVisibilityFollowsTier` and its `--- PASS` line. Covers: A rule's visibility follows its tier on every lane
- [x] 4.3 Add `TestStoreRuleConnectTier` with one subtest per scenario of the modified `StoreRule` requirement, beside the tests in `internal/server/connectapi_write_parity_test.go`. Verify with `go test -v ./internal/server -run TestStoreRuleConnectTier` and its `--- PASS` line. Covers: A rule is stored over Connect
- [x] 4.4 Add the tail guard to `validateStoreArgs`, `validateStoreDiscovery` and `validateStoreRule`, as design.md D5 describes. Add `TestUserTierScopeTail` with one subtest per scenario of its requirement, including the Connect subtest. Seed the record of the scenario "A record that already carries a tailed scope" with a direct store upsert. Verify with `go test -v ./internal/server -run TestUserTierScopeTail` and its `--- PASS` line. Covers: A user-tier scope takes no tail
- [x] 4.5 Change the `errRuleImmutable` text and the rule guard of `deps.updateMemory`, and add `errRuleNotSupersedable` for the supersede rule rejection with its Connect mapping, as design.md D2 describes. Update the existing tests that assert the old texts. Add `TestRuleVisibilityCannotChange` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRuleVisibilityCannotChange` and its `--- PASS` line. Covers: A rule's visibility cannot change
- [x] 4.6 Declare `user-tier-not-shareable` in `internal/surfaces/rules.go` and raise it from `deps.setVisibility` and `deps.updateMemory`, as design.md D4 describes. Add `TestUserTierNeverShared` with one subtest per scenario of its requirement, and a CLI subtest for `engram set-visibility` in `cmd/engram`. Verify with `go test -v ./internal/server -run TestUserTierNeverShared` and `go test -v ./cmd/engram -run TestUserTierNeverShared`, and their `--- PASS` lines. Covers: A user-tier record never becomes shared
- [x] 4.7 Add the `ruleTargets` entry and the hand edits that design.md D4 names, then regenerate the anchored surfaces and any proto comments that change. Verify with `task surfaces:gen && task proto:gen` and then `go test -v ./internal/server -run TestNoUnregisteredConditionalRejection` and its `--- PASS` line. Covers: none
- [x] 4.8 Add `TestListRulesUserTier` with one subtest per scenario of its requirement, on the MCP and the Connect lane. Verify with `go test -v ./internal/server -run TestListRulesUserTier` and its `--- PASS` line. Covers: The cross-scope rule read includes the caller's user tier
- [x] 4.9 Add `TestModelUserTier`, the rapid state machine of design.md D9, against the real store, with the seeded `shared` user-tier records. Verify with `go test -v ./internal/server -run TestModelUserTier` and its `--- PASS` line. Covers: The user tier stays private under any sequence of operations
- [ ] 4.10 Document the user tier in three docs-site pages. In `reference/tools.md`, change the entries of the five tools that this change touches. In `reference/memory-record.md`, change scope and visibility. In `reference/errors.md`, add the new uses of `format` and `not_applicable`. Verify with `task lint:markdown`. Covers: none
- [x] 4.11 Add `TestStoreRuleCLITier` in `cmd/engram` with one subtest per scenario of the modified `engram store-rule` requirement. Verify with `go test -v ./cmd/engram -run TestStoreRuleCLITier` and its `--- PASS` line. Covers: A rule is stored only on the user's say-so

## 5. Primer and hook

- [ ] 5.1 Change `primeRuleScopes` and the `rule:user` read of `fetchPrimeRecall` in `cmd/engram/prime.go`, as design.md D6 describes. The scenario "A server that predates the user tier" runs against a fake server that rejects `rule:user`. Add `TestPrimeUserTierRules` in `cmd/engram/prime_test.go` with one subtest per scenario of the modified requirement. Verify with `go test -v ./cmd/engram -run TestPrimeUserTierRules` and its `--- PASS` line. Covers: Rules index
- [ ] 5.2 Change `fetchPrimeRecall` and both renderers in `cmd/engram/prime.go`, as design.md D6 describes. Add `TestPrimeUserTierDigest` with one subtest per scenario of the modified requirement. The scenario "Full user-wide group" checks text and JSON. Verify with `go test -v ./cmd/engram -run TestPrimeUserTierDigest` and its `--- PASS` line. Covers: Recall digest
- [ ] 5.3 Change `_rule_scopes`, `_fallback_context`, `PRIMER_GUIDANCE` and the fallback guidance in `skill/engram/hooks/session-start-memory-recall`, as design.md D6 describes. Add the cases "Binary missing" and "Primer guidance" to `skill/engram/hooks/tests/test_session_start_memory_recall.py`. Each case also asserts that the injected context holds neither `always-shared` nor `always shared`. Verify with `task test:python`. Covers: Hook fallback names the user tier
- [ ] 5.4 Document the user-wide group and `rule:user` in the `engram prime` section of docs-site `guides/cli.md`. Verify with `task lint:markdown`. Covers: none

## 6. Console

- [ ] 6.1 Render each rule's visibility on `/rules` from `Memory.visibility`, as design.md D7 describes. Add a case titled "A user-tier rule shows private" to `ui/src/routes/rules/rules.browser.test.ts`. Change `RULE_RE` in `ui/src/lib/curation/supersede-rejection.ts` to the text of design.md D2, and add the case "Supersede of a rule names the rule" to `ui/src/lib/curation/supersede-rejection.test.ts` with the server's new text. Verify with `cd ui && npx vitest run --project browser src/routes/rules`, `cd ui && npx vitest run src/lib/curation/supersede-rejection.test.ts` and `task ui:build`. Covers: The console shows each rule's visibility

## 7. Guidance

- [ ] 7.1 Add the user tier to the `curating-memory` skill: what goes in `user`, `rule:user` and `discovery:user`, how to recall `user` beside the spine, and the one-rule-at-a-time move of design.md D8. Fix the lines that say every rule is shared. Re-vendor the skill. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Then review the skill text against the scenario "The skill names the consented move", and run `engram catalog` against the scenario "No surface moves records between tiers". Record both results in the pull request body. Covers: A duplicate rule moves to the user tier only by consent
- [ ] 7.2 Add the user tier to the CLAUDE.md memory contract: the rule paragraph (visibility follows the tier) and the isolation paragraph (a user-tier record is owner-only and never shared). Verify with `task lint:markdown`. Covers: none
- [ ] 7.3 Add a note to ADR `docs/adr/engram-iedk-rules-are-always-shared-server-set-immutable-visibility-set.md` that #1077 makes a `rule:user` rule private, and fix the docs-site and CLI help lines that say every rule is shared. Verify with `rg -n "always.shared" docs-site cmd/engram skill/engram` and a result that names only the repository and project tiers. Covers: none

## 8. Integration

- [ ] 8.1 In a dev deployment, store one rule in `rule:user` as one owner. Run `engram prime` in two repositories as that owner. Run it again as a second owner. Record the result in a comment on #1077. Verify with `gh issue view 1077 -R seanb4t/engram --comments`. Covers: none
- [ ] 8.2 Run the full gates. Verify with `task`. In the pull request body, add a release note heading that names the rejected tailed scopes and the hidden `shared` user-tier records. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/user-scope-tier/spec.md` exists.
- Unblock `discovery-research-notes` (#1093).
