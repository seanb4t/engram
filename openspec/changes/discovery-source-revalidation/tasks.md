# Tasks

## 1. Blockers: the sibling changes

- [ ] 1.1 Wait for `discovery-research-notes` (#1093) and `server-worker-due-detection` (#1078) to merge. Name the job runner API and the URL lookup that they shipped in a comment on #1094. Verify with `gh issue view 1094 --comments`. Covers: none

## 2. Dependencies

- [ ] 2.1 Move the `go` directive in `go.mod` to 1.27. Add `github.com/doyensec/safeurl`, `github.com/nationallibraryofnorway/whatwg-url` and `codeberg.org/readeck/go-readability/v2` at their latest tags. Before each add, make sure that the repository is the maintained upstream (rule `xvqj44e5mk`). Verify with `go mod tidy && go build ./... && task test`. Covers: none

## 3. Settings

- [ ] 3.1 Add the seven `ENGRAM_REVALIDATE_*` keys of design.md D9 to `internal/config/registry.go` and `internal/config/validate.go`. Add `TestRevalidateConfig` with one subtest for each default and each bound on both sides. Add subtests for a wildcard host, an IP literal, a host with a port and an unknown media class. Add the scenario "Enabled with an empty allowlist does not start". Verify with `go test -v ./internal/config -run TestRevalidateConfig`. Covers: Revalidation is off until the operator turns it on
- [ ] 3.2 Add `memory.revalidate.*` to `charts/engram/values.yaml` and render the keys in `engram.containerEnv` in `charts/engram/templates/_helpers.tpl`. Render the boolean through a nil test, so an explicit `false` renders. Verify with `task chart:validate && helm template charts/engram --set memory.revalidate.enabled=false | rg 'ENGRAM_REVALIDATE'`. Covers: none
- [ ] 3.3 Document the keys, the allowlist rules and the egress note of design.md Risks in docs-site `guides/configure.md`. Verify with `task lint:markdown`. Covers: none

## 4. The outbound fetcher

- [ ] 4.1 Add `internal/revalidate/target.go` with the canonical URL and the target rule of design.md D8. Add `FuzzRevalidateTarget`, seeded with `https://PKG.go.dev./x`, `http://pkg.go.dev/x`, `https://user:secret@pkg.go.dev/x`, an IDNA host and a host with a port. Its oracle: an accepted URL is `https`, has no user information, and has an allowlisted canonical host. Verify with `go test ./internal/revalidate -run '^$' -fuzz FuzzRevalidateTarget -fuzztime 60s`. Covers: Only allowlisted https sources are fetched
- [ ] 4.2 Add `TestRevalidateTarget` with one subtest per scenario of "Only allowlisted https sources are fetched", titled by the scenario. The user-information subtest also asserts that no log record holds the password. Verify with `go test -v ./internal/revalidate -run TestRevalidateTarget`. Covers: Only allowlisted https sources are fetched
- [ ] 4.3 Add the fetcher in `internal/revalidate/revalidate.go` with the `safeurl` client of design.md D7. Add the `CheckRedirect` with the allowlist and 3 hops, the bounded read with the extra byte, and `httpdrain.Drain` on each exit. Add the conditional headers, the failure classes and a test seam for the resolver. Add `TestRevalidateGuard` with one subtest per scenario of the address requirement. Verify with `go test -v ./internal/revalidate -run TestRevalidateGuard`. Covers: The outbound guard blocks special-purpose addresses
- [ ] 4.4 Add `TestRevalidateBounds` with one subtest per scenario of "The outbound guard bounds each response", titled by the scenario. Verify with `go test -v ./internal/revalidate -run TestRevalidateBounds`. Covers: The outbound guard bounds each response
- [ ] 4.5 Add the media class and the main-content hash of design.md D8. Add `TestRevalidateHash` with subtests for white space folding, a changed article text and a changed sidebar only. Add subtests for the `pdf`, `text` and `other` classes. Verify with `go test -v ./internal/revalidate -run TestRevalidateHash`. Covers: A changed source marks the note stale

## 5. Store keys

- [ ] 5.1 Add the six keys of the proposal to `store.Memory`, `payload()` and `fromPayload()` in `internal/store/store.go`, absent-safe. Register the integer index on `revalidate_requested_at` in `ensureIndexes`. The existing store tests pass unchanged. Verify with `go test ./internal/store`. Covers: none
- [ ] 5.2 Add `internal/store/revalidate.go` with `Store.MarkRevalidate`, `Store.ListMarked` and `Store.WriteRevalidation`. `ListMarked` returns the oldest marks first, up to a limit. `WriteRevalidation` accepts only the five job keys and removes the mark. Verify with `go test ./internal/store`. Covers: none
- [ ] 5.3 Add the clear of design.md D2 to the owner content write in `Store.Update` and to the in-place replace of `store_discovery`. Add `TestRevalidateOwnerWrite` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRevalidateOwnerWrite`. Covers: An explicit owner write clears the stale state
- [ ] 5.4 Add `TestModelStaleRecall`, the rapid model of design.md D12, against the real store. Verify with `go test -v ./internal/server -run TestModelStaleRecall`. Covers: Stale never hides a record from recall
- [ ] 5.5 Add `TestStaleRecall` with one subtest per scenario of "Stale never hides a record from recall", titled by the scenario. Verify with `go test -v ./internal/server -run TestStaleRecall`. Covers: Stale never hides a record from recall

## 6. The mark on use

- [ ] 6.1 Add the shared due function of design.md D6 to `internal/revalidate/revalidate.go`. Add `TestPropertyRevalidateDue`, a rapid property over pins, clocks and limits. Verify with `go test -v ./internal/revalidate -run TestPropertyRevalidateDue`. Covers: A source with no validators has a time limit by media class
- [ ] 6.2 Add `internal/server/revalidatequeue.go` on the `usageQueue` pattern. The queue is nil with `ENGRAM_REVALIDATE` false. Wire it after `search_discovery`, the URL lookup and `get_memory`, on MCP and on Connect. Add `TestRevalidateMark` with one subtest per scenario of its requirement, titled by the scenario. Verify with `go test -v ./internal/server -run TestRevalidateMark`. Covers: A lookup marks a due note for revalidation
- [ ] 6.3 Add `TestRevalidateNoValidators` with the two scenarios of the media-class requirement. Verify with `go test -v ./internal/server -run TestRevalidateNoValidators`. Covers: A source with no validators has a time limit by media class
- [ ] 6.4 Add `TestRevalidateDisabled` with the scenario "Default install fetches nothing". It counts fetcher calls and asserts that no revalidation key is written. Verify with `go test -v ./internal/server -run TestRevalidateDisabled`. Covers: Revalidation is off until the operator turns it on

## 7. The worker job

- [ ] 7.1 Register the revalidation job with the job runner of `server-worker-due-detection`. Use the batch and the outcome table of design.md D5 and D6. Add `TestRevalidateJob` with one subtest per scenario of its requirement, on a fixed clock with a scripted source. Verify with `go test -v ./internal/server -run 'TestRevalidateJob$'`. Covers: The worker job revalidates each marked note
- [ ] 7.2 Add `TestRevalidateNotModified` with the scenario of its requirement. Verify with `go test -v ./internal/server -run TestRevalidateNotModified`. Covers: A 304 keeps the pin
- [ ] 7.3 Add `TestRevalidateChanged` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRevalidateChanged`. Covers: A changed source marks the note stale
- [ ] 7.4 Add `TestRevalidateBaseline` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRevalidateBaseline`. Covers: The first fetch sets the baseline
- [ ] 7.5 Add `TestRevalidateUnverified` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRevalidateUnverified`. Covers: A source that keeps failing becomes stale after its limit
- [ ] 7.6 Add `TestModelRevalidateJob`, the rapid state machine of design.md D12, against the real store. Verify with `go test -v ./internal/server -run TestModelRevalidateJob`. Covers: A worker job never changes what a note says
- [ ] 7.7 Add job metrics for each outcome and each failure class beside the queue metrics in `internal/telemetry`. Verify with `go test ./internal/telemetry ./internal/server`. Covers: none

## 8. Wire shapes

- [ ] 8.1 In `proto/engram/v1/engram.proto`, add `stale_at` and `stale_reason` to `Memory`. Add a `UrlPin` message as `url_pin` on `Citation`. Use the next free field numbers. Regenerate. Verify with `task proto:lint && task proto:gen`. Covers: none
- [ ] 8.2 Map the new fields in `internal/server/connectapi.go`. Add them to `recallView` and `toRecallView` in `internal/server/summary.go`. Join `url_pins` onto the citations on read. Add `TestStaleShapes` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStaleShapes`. Covers: Record shapes carry the stale fields

## 9. State words on every surface

- [ ] 9.1 Add `stale` in the fourth place to `memoryStateWords` in `cmd/engram/memory_state.go`. Extend `TestPropertyDerivedState` to draw `stale_at`. Verify with `go test -v ./cmd/engram -run TestPropertyDerivedState`. Covers: Five derived states in one canonical order
- [ ] 9.2 Add `TestDerivedStateOrder` with one subtest per scenario of "Five derived states in one canonical order". Verify with `go test -v ./cmd/engram -run TestDerivedStateOrder`. Covers: Five derived states in one canonical order
- [ ] 9.3 Render the word and the reason in `engram get`, `engram search-discovery`, `engram list` and `engram search`. Add `TestClientStale` with one subtest per scenario of its requirement. Verify with `go test -v ./cmd/engram -run TestClientStale`. Covers: Client verbs show the stale state
- [ ] 9.4 Render `stale` in the terminal console rows and preview. Add `TestTUIStaleState` with one subtest per scenario of the modified terminal-console requirement. Verify with `go test -v ./cmd/engram -run TestTUIStaleState`. Covers: Rows and detail show derived state in canonical order
- [ ] 9.5 Add `TestTUIStaleDim` with one subtest per scenario of "Stale never dims a record". Verify with `go test -v ./cmd/engram -run TestTUIStaleDim`. Covers: Stale never dims a record
- [ ] 9.6 Add `stale` to `RecordStateWord` and `STATE_WORD_ORDER` in `ui/src/lib/memorystate.ts`. Extend `ui/src/lib/memorystate.test.ts` with a `fast-check` property for the order. Verify with `cd ui && pnpm test -- memorystate`. Covers: Five derived states in one canonical order
- [ ] 9.7 Add the `--warning` chip to `ResultRow.svelte`, and the reason to the State section of `DetailPane.svelte` and `MemoryDetail.svelte`. Add a browser test `it('A stale row is not muted')`. Verify with `cd ui && pnpm test:browser -- ResultRow`. Covers: Stale never dims a record
- [ ] 9.8 Rebuild the vendored console. Verify with `task ui:build`. Covers: none

## 10. Guidance and documentation

- [ ] 10.1 In the `discovering` skill, say what a stale note means. Its claims can be out of date. Read `stale_reason` and the `url_pin`, and refresh only with an explicit write. Add the fifth word to `curating-memory`. Re-vendor the skills. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 10.2 Update the state-word section of `.claude/skills/engram-console-conventions/SKILL.md` with the order, the dim rule and the `--warning` chip. Verify with `task lint:markdown`. Covers: none
- [ ] 10.3 Update the CLAUDE.md memory contract with "up to five words" and the new order. Add one paragraph on revalidation that names the job limit. Verify with `task lint:markdown`. Covers: none
- [ ] 10.4 Update docs-site `reference/memory-record.md` with the order, the stale keys, the typed pin and a revalidation section. Update `reference/tools.md` with the new output fields and `guides/cli.md` with the state words. Verify with `task lint:markdown`. Covers: none

## 11. Measurement and gates

- [ ] 11.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart. Record the counts in a comment on #1094. Verify with `gh issue view 1094 --comments`. Covers: none
- [ ] 11.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/source-revalidation/spec.md` and `openspec/specs/derived-state/spec.md` exist.
- File a follow-up issue for `engram spine-review verify` to read `url_pin` for `url` citations.
