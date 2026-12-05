# Tasks

## 1. The shared outbound path

- [ ] 1.1 Add `Allowlist.Admit` to `internal/egress/target.go` (design.md D7). Extend `FuzzEgressTarget` with the oracle: `Admit` accepts a URL exactly when `Shape` accepts it and `Check` accepts the target. Add `TestEgressAdmit` with one subtest per scenario of "Only allowlisted https sources are fetched", titled by the scenario. The user-information subtest also asserts that no log record holds the password. Verify with `go test ./internal/egress -run '^$' -fuzz FuzzEgressTarget -fuzztime 60s` and `go test -v ./internal/egress -run TestEgressAdmit`, which prints `--- PASS: TestEgressAdmit`. Covers: Only allowlisted https sources are fetched
- [ ] 1.2 Add the `egress.WithValidators` option to `Client.Get` in `internal/egress/egress.go`. Add `TestEgressConditional` with subtests for both validators sent, no option sent, and a `304` answer that ends as `http_error` with status 304. Verify with `go test -v ./internal/egress -run TestEgressConditional`, which prints `--- PASS: TestEgressConditional`. Covers: The worker job revalidates each marked note
- [ ] 1.3 Add `(*config.Config).EgressClient` to `internal/config/fetch.go`. Move `buildFetcher`, `fetchArgs` and `fetchSource` in `internal/server/fetch.go` to `EgressClient` and `Admit`. The fetch tests pass with no change. Verify with `go test ./internal/egress ./internal/config ./internal/server -run 'Fetch|Egress'`. Covers: none

## 2. Settings and the flag

- [ ] 2.1 Add `ENGRAM_REVALIDATE_INTERVAL`, `ENGRAM_REVALIDATE_MAX_AGE`, `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` and `ENGRAM_REVALIDATE_BATCH` of design.md D9 to `internal/config/registry.go` and `internal/config/validate.go`. Accept the job name `revalidate` in `internal/config/worker.go`, and reject it with an empty `ENGRAM_EGRESS_ALLOWED_HOSTS`. Add `TestRevalidateConfig` with one subtest for each default and each bound on both sides, and one subtest per scenario of "Bad revalidation settings stop the start" and "The revalidation job needs an allowlist", titled by the scenario. Verify with `go test -v ./internal/config -run TestRevalidateConfig`, which prints `--- PASS: TestRevalidateConfig`. Covers: Bad revalidation settings stop the start, The revalidation job needs an allowlist
- [ ] 2.2 Add the exit-2 path of `engram worker` and `engram serve` for the revalidation keys to `TestWorkerJobNames` in `cmd/engram`, with one subtest per scenario of the modified requirement "The worker runs only the jobs that the operator enables", titled by the scenario. Verify with `go test -v ./cmd/engram -run TestWorkerJobNames`, which prints `--- PASS: TestWorkerJobNames`. Covers: The worker runs only the jobs that the operator enables
- [ ] 2.3 Declare `flags.WorkerRevalidate` (`worker.revalidate`, default off, issue 1094) in `internal/flags/registry.go`, and add its row to docs-site `reference/flags.md`. Verify with `go test ./internal/flags`. Covers: none
- [ ] 2.4 Add `memory.revalidate.maxAge`, `memory.revalidate.noValidatorLimits`, `memory.worker.revalidateInterval` and `memory.worker.revalidateBatch` to `charts/engram/values.yaml`, and render them in `charts/engram/templates/_helpers.tpl`: the first two in the shared environment, the last two in the worker Deployment only. Note in `values.yaml` that the job needs `revalidate` in `memory.worker.jobs` and the flag in `memory.flags`. Verify with `task chart:validate && helm template charts/engram --set memory.worker.enabled=true | rg 'ENGRAM_REVALIDATE'`. Covers: none
- [ ] 2.5 Document the keys, the flag, the shared allowlist and the egress note of design.md Risks in docs-site `guides/configure.md`. Verify with `task lint:markdown`. Covers: none

## 3. Store keys

- [ ] 3.1 Add the six keys of the proposal to `store.Memory`, `payload()` and `fromPayload()` in `internal/store/store.go`, absent-safe, with a null mark read as absent. Register the integer index on `revalidate_requested_at` in `ensureIndexes`. The existing store tests pass unchanged. Verify with `go test ./internal/store`. Covers: none
- [ ] 3.2 Add `internal/store/revalidate.go` with `Store.ListMarked`, `RevalidateUnmarkedMatch` and `RevalidateMarkMatch`. Add the five job keys to `serverFieldKey` in `internal/store/due.go`. Add `TestRevalidateStore` with subtests for the oldest-first limit, a null mark that the scan skips, and a write whose match no longer holds. Verify with `go test -v ./internal/store -run TestRevalidateStore`, which prints `--- PASS: TestRevalidateStore`. Covers: none
- [ ] 3.3 Add the clear of design.md D2 to the owner content write in `Store.Update` and to the in-place replace of `store_discovery`. Add `TestRevalidateOwnerWrite` with one subtest per scenario of its requirement, titled by the scenario. Verify with `go test -v ./internal/server -run TestRevalidateOwnerWrite`, which prints `--- PASS: TestRevalidateOwnerWrite`. Covers: An explicit owner write clears the stale state
- [ ] 3.4 Add `TestModelStaleRecall`, the rapid model of design.md D12, against the real store. Verify with `go test -v ./internal/server -run TestModelStaleRecall`, which prints `--- PASS: TestModelStaleRecall`. Covers: Stale never hides a record from recall
- [ ] 3.5 Add `TestStaleRecall` with one subtest per scenario of "Stale never hides a record from recall", titled by the scenario. Verify with `go test -v ./internal/server -run TestStaleRecall`, which prints `--- PASS: TestStaleRecall`. Covers: Stale never hides a record from recall

## 4. The mark on use

- [ ] 4.1 Add the shared due function of design.md D6 to `internal/revalidate/revalidate.go`. Add `TestPropertyRevalidateDue`, a rapid property over pins, clocks and limits. Verify with `go test -v ./internal/revalidate -run TestPropertyRevalidateDue`, which prints `--- PASS: TestPropertyRevalidateDue`. Covers: A source with no validators has a time limit by media class
- [ ] 4.2 Add `internal/server/revalidatequeue.go` on the `usageQueue` pattern, writing with `RevalidateUnmarkedMatch`. Wire it after `searchDiscovery` (with a `query` and with a `url`) and `getMemory`, for discovery records only, behind `worker.revalidate` read with `flags.ServerContext()`. Add `TestRevalidateMark` with one subtest per scenario of its requirement, titled by the scenario. Verify with `go test -v ./internal/server -run TestRevalidateMark`, which prints `--- PASS: TestRevalidateMark`. Covers: A lookup marks a due note for revalidation
- [ ] 4.3 Add `TestRevalidateNoValidators` with the two scenarios of the media-class requirement. Verify with `go test -v ./internal/server -run TestRevalidateNoValidators`, which prints `--- PASS: TestRevalidateNoValidators`. Covers: A source with no validators has a time limit by media class
- [ ] 4.4 Add `TestRevalidateDisabled` with the two scenarios of "Revalidation is off until the operator turns it on". It counts fetcher calls and asserts that no revalidation key is written, on the serve side and in a worker run. Verify with `go test -v ./internal/server ./internal/worker -run TestRevalidateDisabled`, which prints `--- PASS: TestRevalidateDisabled` for each package. Covers: Revalidation is off until the operator turns it on

## 5. The worker job

- [ ] 5.1 Add `internal/worker/revalidate.go` with `RevalidateJob`, its `RevalidateScanner`, and `revalidateJobKey` in `internal/worker/jobstore.go`. Use the batch and the outcome table of design.md D5 and D6, with the client from `EgressClient` and the user agent `engram-revalidate`. Register the job in `workerJobs` in `cmd/engram/worker.go`. Add `TestRevalidateJob` with one subtest per scenario of its requirement, on a fixed clock with a scripted source. Verify with `go test -v ./internal/worker -run 'TestRevalidateJob$'`, which prints `--- PASS: TestRevalidateJob`. Covers: The worker job revalidates each marked note
- [ ] 5.2 Extend `TestJobStoreAllowlist` with the revalidation allowlist. Add `TestWorkerJobFlags` and `TestRevalidateJobLimit` with one subtest per scenario of the modified requirements "A named job runs only while its flag is on" and "A job writes only server-owned fields", titled by the scenario. Verify with `go test -v ./internal/worker -run 'TestJobStoreAllowlist|TestWorkerJobFlags|TestRevalidateJobLimit'`, which prints a `--- PASS` line for each. Covers: A named job runs only while its flag is on, A job writes only server-owned fields
- [ ] 5.3 Add `TestRevalidateNotModified` with the scenario of its requirement. Verify with `go test -v ./internal/worker -run TestRevalidateNotModified`, which prints `--- PASS: TestRevalidateNotModified`. Covers: A 304 keeps the pin
- [ ] 5.4 Add `TestRevalidateChanged` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/worker -run TestRevalidateChanged`, which prints `--- PASS: TestRevalidateChanged`. Covers: A changed source marks the note stale
- [ ] 5.5 Add `TestRevalidateFailedCheck` with one subtest per scenario of "A failed check is not a change", through the `egress.Options` test seam. Verify with `go test -v ./internal/worker -run TestRevalidateFailedCheck`, which prints `--- PASS: TestRevalidateFailedCheck`. Covers: A failed check is not a change
- [ ] 5.6 Add `TestRevalidateBaseline` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/worker -run TestRevalidateBaseline`, which prints `--- PASS: TestRevalidateBaseline`. Covers: The first fetch sets the baseline
- [ ] 5.7 Add `TestRevalidateUnverified` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/worker -run TestRevalidateUnverified`, which prints `--- PASS: TestRevalidateUnverified`. Covers: A source that keeps failing becomes stale after its limit
- [ ] 5.8 Add `TestModelRevalidateJob`, the rapid state machine of design.md D12, against the real store, with the job read and the job write as two operations. Verify with `go test -v ./internal/server -run TestModelRevalidateJob`, which prints `--- PASS: TestModelRevalidateJob`. Covers: A worker job never changes what a note says
- [ ] 5.9 Add job metrics for each outcome and each failure class beside `WorkerMetrics` in `internal/telemetry/metrics.go`. Verify with `go test ./internal/telemetry ./internal/worker`. Covers: none

## 6. Wire shapes

- [ ] 6.1 In `proto/engram/v1/engram.proto`, add `stale_at` and `stale_reason` to `Memory`. Add a `UrlPin` message as `url_pin` on `Citation`. Use the next free field numbers. Regenerate. Verify with `task proto:lint && task proto:gen`. Covers: none
- [ ] 6.2 Map the new fields in `internal/server/connectapi.go`. Add them to `recallView` and `toRecallView` in `internal/server/summary.go`. Join `url_pins` onto the citations on read. Add `TestStaleShapes` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStaleShapes`, which prints `--- PASS: TestStaleShapes`. Covers: Record shapes carry the stale fields

## 7. State words on every surface

- [ ] 7.1 Add `stale` in the fourth place to `memoryStateWords` in `cmd/engram/memory_state.go`. Extend `TestPropertyDerivedState` to draw `stale_at`. Verify with `go test -v ./cmd/engram -run TestPropertyDerivedState`, which prints `--- PASS: TestPropertyDerivedState`. Covers: Five derived states in one canonical order
- [ ] 7.2 Add `TestDerivedStateOrder` with one subtest per scenario of "Five derived states in one canonical order". Verify with `go test -v ./cmd/engram -run TestDerivedStateOrder`, which prints `--- PASS: TestDerivedStateOrder`. Covers: Five derived states in one canonical order
- [ ] 7.3 Render the word and the reason in `engram get`, `engram search-discovery`, `engram list` and `engram search`. Add `TestClientStale` with one subtest per scenario of its requirement. Verify with `go test -v ./cmd/engram -run TestClientStale`, which prints `--- PASS: TestClientStale`. Covers: Client verbs show the stale state
- [ ] 7.4 Render `stale` in the terminal console rows and preview. Add `TestTUIStaleState` with one subtest per scenario of the modified terminal-console requirement. Verify with `go test -v ./cmd/engram -run TestTUIStaleState`, which prints `--- PASS: TestTUIStaleState`. Covers: Rows and detail show derived state in canonical order
- [ ] 7.5 Add `TestTUIStaleDim` with one subtest per scenario of "Stale never dims a record". Verify with `go test -v ./cmd/engram -run TestTUIStaleDim`, which prints `--- PASS: TestTUIStaleDim`. Covers: Stale never dims a record
- [ ] 7.6 Add `stale` to `RecordStateWord` and `STATE_WORD_ORDER` in `ui/src/lib/memorystate.ts`. Extend `ui/src/lib/memorystate.test.ts` with a `fast-check` property for the order. Verify with `cd ui && pnpm test -- memorystate`. Covers: Five derived states in one canonical order
- [ ] 7.7 Add the `--warning` chip to `ResultRow.svelte`, and the reason to the State section of `DetailPane.svelte` and `MemoryDetail.svelte`. Add a browser test `it('A stale row is not muted')`. Verify with `cd ui && pnpm test:browser -- ResultRow`. Covers: Stale never dims a record
- [ ] 7.8 Rebuild the vendored console. Verify with `task ui:build`. Covers: none

## 8. Guidance and documentation

- [ ] 8.1 In the `discovering` skill, say what a stale note means. Its claims can be out of date. Read `stale_reason` and the `url_pin`, and refresh only with an explicit write. Add the fifth word to `curating-memory`. Re-vendor the skills. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 8.2 Update the state-word section of `.claude/skills/engram-console-conventions/SKILL.md` with the order, the dim rule and the `--warning` chip. Verify with `task lint:markdown`. Covers: none
- [ ] 8.3 Update the CLAUDE.md memory contract with "up to five words" and the new order. Name the `revalidate` job and its flag in the worker paragraph, with the job limit. Verify with `task lint:markdown`. Covers: none
- [ ] 8.4 Update docs-site `reference/memory-record.md` with the order, the stale keys, the typed pin and a revalidation section. Update `reference/tools.md` with the new output fields, `guides/cli.md` with the state words and the `revalidate` job. Verify with `task lint:markdown`. Covers: none

## 9. Measurement and gates

- [ ] 9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart. Record the counts in a comment on #1094. Verify with `gh issue view 1094 -R seanb4t/engram --comments`. Covers: none
- [ ] 9.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/source-revalidation/spec.md` and `openspec/specs/derived-state/spec.md` exist, and that `openspec/specs/worker-role/spec.md` names the `revalidate` job.
- File a follow-up issue for `engram spine-review verify` to read `url_pin` for `url` citations.
