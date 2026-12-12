# Tasks

## 1. The store check

- [x] 1.1 Add `ErrReplaceCategory` and `CheckReplace` to `internal/store/store.go`, and call it under the lock in `Store.UpsertRule` and `Store.Replace`, as design.md D2 and D4 describe. Add the alias `errReplaceCategory` beside `errExternalOriginRule` in `internal/server/identity.go`. Call `CheckReplace` in the spy store in `internal/server/fakestore_test.go` too. Render a not-found error from either write with the caller's own input in `deps.storeRule` and `deps.storeDiscovery`. First add `TestReplaceCategoryRace` in `internal/server/replacecategory_test.go`, with one subtest for each scenario of both requirements, and record that each subtest fails on the old code. Verify with `go test -v ./internal/server -run TestReplaceCategoryRace` and its `--- PASS: TestReplaceCategoryRace` line. Covers: A concurrent write never lets store_rule replace another record; A concurrent write never lets store_discovery replace another record
- [x] 1.2 Map `errReplaceCategory` to `failed_precondition` in `internal/server/connecterror.go`, with a row in `TestConnectError`. Verify with `go test -v ./internal/server -run TestConnectError` and its `--- PASS` line. Covers: store_rule replaces only a rule; store_discovery replaces only a discovery

## 2. The checks before the embed call

- [x] 2.1 Compare the category in `deps.storeRule`, after the external-origin check, as design.md D3 describes. First add `TestStoreRuleReplacesOnlyRule` in `internal/server/replacecategory_test.go`, with one subtest for each server scenario of the requirement, and record which subtests fail on the old code. Each rejected scenario compares the whole record before and after. Verify with `go test -v ./internal/server -run TestStoreRuleReplacesOnlyRule` and its `--- PASS` line. Covers: store_rule replaces only a rule
- [x] 2.2 Compare the category in `deps.storeDiscovery`, as design.md D3 describes. First add `TestStoreDiscoveryReplacesOnlyDiscovery` in the same file, with one subtest for each server scenario of the requirement, and record which subtests fail on the old code. Each rejected scenario compares the whole record before and after. Verify with `go test -v ./internal/server -run TestStoreDiscoveryReplacesOnlyDiscovery` and its `--- PASS` line. Covers: store_discovery replaces only a discovery
- [x] 2.3 Add `TestReplaceCategoryCLI` in `cmd/engram/client_writes_test.go`, with one subtest for each of the two CLI scenarios. Verify with `go test -v ./cmd/engram -run TestReplaceCategoryCLI` and its `--- PASS` line. Covers: store_rule replaces only a rule; store_discovery replaces only a discovery
- [x] 2.4 Add `TestModelReplaceCategory`, the rapid state machine of design.md D5 with its whole-record comparison, with the scenario "A rejected replace between other operations" as a subtest. Record that it fails on the old code. Verify with `go test -v ./internal/server -run TestModelReplaceCategory` and its `--- PASS` line. Covers: No operation changes the category of a record

## 3. Guidance

- [x] 3.1 State the limit in the `id` descriptions of `storeRuleArgs` and `storeDiscoveryArgs`, and regenerate what they feed. Verify with `task surfaces:gen && go test ./internal/server ./internal/surfaces ./cmd/engram`. Covers: none
- [x] 3.2 State the limit in docs-site `reference/tools.md` (both `id` rows and the `store_rule` text), `guides/cli.md` (both `--id` rows) and the CLAUDE.md memory contract. In `reference/errors.md`, add the category rejection beside the external-origin rejection, with its text, its Connect code and its exit code. Add the breaking change to `guides/upgrade.md`. Verify with `task lint:markdown`. Covers: none
- [x] 3.3 State the limit in the `curating-memory` and `discovering` skills where each describes a replace by `id`, and vendor the skills again. Verify with `task skills:vendor && go test ./internal/skills`. Covers: none

## 4. Integration

- [ ] 4.1 Run the full gates. Verify with `task`. In the pull request body, add a release note for the new rejection and name the overlap with #1225. Covers: none

## Workflow follow-up

- Run the implementation review before the pull request.
- Archive the change in its own pull request after the merge.
