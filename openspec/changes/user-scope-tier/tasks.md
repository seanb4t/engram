# Tasks

## 1. Preflight counts

- [ ] 1.1 In each deployment, run a Qdrant facet query on `scope`. Count the records in `user`, `rule:user` and `discovery:user`. Count the records whose scope starts with `user:` or `discovery:user:`. Count the `shared` ones apart. Record only the counts, per deployment, in a comment on #1077. Verify with `gh issue view 1077 -R seanb4t/engram --comments`. Covers: none

## 2. The tier helpers

- [ ] 2.1 Add the constants `User`, `RuleUser` and `DiscoveryUser` and the helpers `IsUserTier` and `UserTierTail` to `internal/scope/scope.go`, as design.md D1 describes. Add `TestPropertyUserTierScope` in `internal/scope/scope_property_test.go`. Verify with `go test -v ./internal/scope -run TestPropertyUserTierScope` and its `--- PASS: TestPropertyUserTierScope` line. Covers: none

## 3. Owner-only reads

- [ ] 3.1 Add `internal/authz/policies/user_tier_private.cedar` as design.md D3 describes, and extend `TestPropertyAuthz` with the user-tier property. Verify with `go test -v ./internal/authz -run TestPropertyAuthz` and its `--- PASS: TestPropertyAuthz` line. Covers: Only the owner can read a user-tier record
- [ ] 3.2 Add the user-tier scope exclusion to the shared bucket of `Store.ownerOrSharedCondition` in `internal/store/store.go`. The existing store tests pass unchanged. Verify with `go test ./internal/store`. Covers: Only the owner can read a user-tier record
- [ ] 3.3 Add `TestUserTierOwnerOnlyRead` in `internal/server`. Give it one subtest per scenario of its requirement, titled by scenario, on the MCP and the Connect lane. Seed the "stored shared before this change" record with a direct store upsert. Verify with `go test -v ./internal/server -run TestUserTierOwnerOnlyRead` and its `--- PASS` line. Covers: Only the owner can read a user-tier record
- [ ] 3.4 Add `TestUserTierCrossSpineCoverage` in `internal/server` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestUserTierCrossSpineCoverage` and its `--- PASS` line. Covers: Cross-spine coverage names the user tier only for its owner
- [ ] 3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion, as design.md Risks names. Record the numbers in a comment on #1077. Verify with `gh issue view 1077 -R seanb4t/engram --comments`. Covers: none

## 4. Writes

- [ ] 4.1 Accept `rule:user` in `validRuleScope` and make `deps.storeRule` set the visibility from the tier, as design.md D2 describes. Update the `scope` jsonschema text of `store_rule` and `store_discovery`. Add `TestUserTierScopes` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestUserTierScopes` and its `--- PASS` line. Covers: Three exact scope strings name the user tier
- [ ] 4.2 Add `TestRuleVisibilityFollowsTier` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRuleVisibilityFollowsTier` and its `--- PASS` line. Covers: A rule's visibility follows its tier on every lane
- [ ] 4.3 Add `TestStoreRuleConnectTier` with one subtest per scenario of the modified `StoreRule` requirement, beside the tests in `internal/server/connectapi_write_parity_test.go`. Verify with `go test -v ./internal/server -run TestStoreRuleConnectTier` and its `--- PASS` line. Covers: A rule is stored over Connect
- [ ] 4.4 Add the tail guard to `validateStoreArgs`, `validateStoreDiscovery` and `validateStoreRule`, as design.md D5 describes. Add `TestUserTierScopeTail` with one subtest per scenario of its requirement, including the Connect subtest. Verify with `go test -v ./internal/server -run TestUserTierScopeTail` and its `--- PASS` line. Covers: A user-tier scope takes no tail
- [ ] 4.5 Change the `errRuleImmutable` text and the rule guard of `deps.updateMemory`, as design.md D2 describes. Add `TestRuleVisibilityCannotChange` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRuleVisibilityCannotChange` and its `--- PASS` line. Covers: A rule's visibility cannot change
- [ ] 4.6 Declare `user-tier-not-shareable` in `internal/surfaces/rules.go` and raise it from `deps.setVisibility` and `deps.updateMemory`, as design.md D4 describes. Add `TestUserTierNeverShared` with one subtest per scenario of its requirement, and a CLI subtest for `engram set-visibility` in `cmd/engram`. Verify with `go test -v ./internal/server -run TestUserTierNeverShared` and `go test -v ./cmd/engram -run TestUserTierNeverShared`, and their `--- PASS` lines. Covers: A user-tier record never becomes shared
- [ ] 4.7 Regenerate the anchored surfaces and the proto comments that the new rule changes. Verify with `task surfaces:gen && task proto:gen` and then `go test -v ./internal/server -run TestNoUnregisteredConditionalRejection` and its `--- PASS` line. Covers: none
- [ ] 4.8 Add `TestListRulesUserTier` with one subtest per scenario of its requirement, on the MCP and the Connect lane. Verify with `go test -v ./internal/server -run TestListRulesUserTier` and its `--- PASS` line. Covers: The cross-scope rule read includes the caller's user tier
- [ ] 4.9 Add `TestModelUserTier`, the rapid state machine of design.md D9, against the real store. Verify with `go test -v ./internal/server -run TestModelUserTier` and its `--- PASS` line. Covers: The user tier stays private under any sequence of operations
- [ ] 4.10 Document the user tier in three docs-site pages. In `reference/tools.md`, change the entries of the five tools that this change touches. In `reference/memory-record.md`, change scope and visibility. In `reference/errors.md`, add the new uses of `format` and `not_applicable`. Verify with `task lint:markdown`. Covers: none

## 5. Primer and hook

- [ ] 5.1 Change `primeRuleScopes` in `cmd/engram/prime.go`, as design.md D6 describes. Add `TestPrimeUserTierRules` in `cmd/engram/prime_test.go` with one subtest per scenario of the modified requirement. Verify with `go test -v ./cmd/engram -run TestPrimeUserTierRules` and its `--- PASS` line. Covers: Rules index
- [ ] 5.2 Change `fetchPrimeRecall` and both renderers in `cmd/engram/prime.go`, as design.md D6 describes. Add `TestPrimeUserTierDigest` with one subtest per scenario of the modified requirement. Verify with `go test -v ./cmd/engram -run TestPrimeUserTierDigest` and its `--- PASS` line. Covers: Recall digest
- [ ] 5.3 Change `_rule_scopes`, `_fallback_context` and the guidance text in `skill/engram/hooks/session-start-memory-recall`, as design.md D6 describes. Add a case titled "Binary missing names the user tier" to `skill/engram/hooks/tests/test_session_start_memory_recall.py`. Verify with `task test:python`. Covers: Hook fallback names the user tier
- [ ] 5.4 Document the user-wide group and `rule:user` in the `engram prime` section of docs-site `guides/cli.md`. Verify with `task lint:markdown`. Covers: none

## 6. Console

- [ ] 6.1 Render each rule's visibility on `/rules` from `Memory.visibility`, as design.md D7 describes. Add a case titled "A user-tier rule shows private" to `ui/src/routes/rules/rules.browser.test.ts`. Verify with `cd ui && npx vitest run --project browser src/routes/rules` and `task ui:build`. Covers: A rule's visibility follows its tier on every lane

## 7. Guidance

- [ ] 7.1 Add the user tier to the `curating-memory` skill: what goes in `user`, `rule:user` and `discovery:user`, how to recall `user` beside the spine, and the one-rule-at-a-time move of design.md D8. Fix the lines that say every rule is shared. Re-vendor the skill. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 7.2 Add the user tier to the CLAUDE.md memory contract: the rule paragraph (visibility follows the tier) and the isolation paragraph (a user-tier record is owner-only and never shared). Verify with `task lint:markdown`. Covers: none

## 8. Integration

- [ ] 8.1 In a dev deployment, store one rule in `rule:user` as one owner. Run `engram prime` in two repositories as that owner. Run it again as a second owner. Record the result in a comment on #1077. Verify with `gh issue view 1077 -R seanb4t/engram --comments`. Covers: none
- [ ] 8.2 Run the full gates. Verify with `task`. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/user-scope-tier/spec.md` exists.
- Unblock `discovery-research-notes` (#1093).
