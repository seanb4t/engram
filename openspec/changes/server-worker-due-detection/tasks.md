# Tasks

## 1. Dependency and settings

- [ ] 1.1 Add `github.com/go-co-op/gocron/v2` to `go.mod` at the latest release, as design D2 names. Verify with `go mod tidy && go build ./...`. Covers: none
- [ ] 1.2 Add `ENGRAM_WORKER_JOBS`, `ENGRAM_WORKER_LISTEN_ADDR`, `ENGRAM_DUE_INTERVAL` and `ENGRAM_DUE_EXPIRY_LEAD` to `internal/config` with registry rows and the range rules of design D11. Add `TestWorkerSettings` with one subtest per scenario of its requirement, plus `10s`, `1h`, `1m` and `720h` accepted and `1h1s` and `59s` rejected. Verify with `go test -v ./internal/config -run TestWorkerSettings` and its `--- PASS: TestWorkerSettings` line. Covers: Bad due settings stop the start
- [ ] 1.3 Document the four settings in docs-site `guides/configure.md`, and state there that the due job also needs the flag `worker.due`. Verify with `task lint:markdown`. Covers: none
- [ ] 1.4 Declare `worker.due` in `internal/flags/registry.go` with the fields of design D16, and add its row to docs-site `reference/flags.md`. Verify with `go test -v ./internal/flags -run 'TestFlagsReferenceDoc|TestDeclared'` and its `--- PASS: TestFlagsReferenceDoc` line. Covers: none

## 2. Store: the due state

- [ ] 2.1 Extract `softHideConditions()` and `recallGateConditions(now)` in `internal/store/store.go` as design D9 describes. If `mcp-events-memory-revealed` landed first, reuse its helper and split out `softHideConditions()`. The existing store tests pass unchanged. Verify with `go test ./internal/store`. Covers: none
- [ ] 2.2 Add the keyword indexes on `due_noticed_kind` and `due_ack_kind` and the integer index on `due_done_at` to `ensureIndexes`. Add `TestEnsureIndexesDueKeys`. Verify with `go test -v ./internal/store -run TestEnsureIndexesDueKeys` and its `--- PASS: TestEnsureIndexesDueKeys` line. Covers: none
- [ ] 2.3 Add the kind function and the per-kind Qdrant clauses of design D4 and D5 in `internal/store/due.go`. Add `TestPropertyDueKind`, a rapid property that compares the function and the stored filter with a reference built from the spec table. Verify with `go test -v ./internal/store -run TestPropertyDueKind` and its `--- PASS: TestPropertyDueKind` line. Covers: A windowed record becomes due in one of three kinds
- [ ] 2.4 Add `Store.ListDue` as design D8 describes. Add `TestListDue` with one subtest per scenario of the covered requirements, each titled by its scenario. Verify with `go test -v ./internal/store -run TestListDue` and its `--- PASS: TestListDue` line. Covers: A windowed record becomes due in one of three kinds; Only the owner sees a due record; The due read follows each derived state; The due read spans the caller's scopes
- [ ] 2.5 Add the store writes for acknowledge, snooze and done. Each goes through the owner write gate. Each writes a partial `SetPayload` with only the keys of design D7. Verify with `go test ./internal/store`. Covers: none
- [ ] 2.6 Add the five keys to docs-site `reference/memory-record.md` as server-set fields, and state that due is not a derived state. Verify with `task lint:markdown`. Covers: none
- [ ] 2.7 Measure the latency of the due job scan and of `ListDue` at production shape, as design Risks names. Measure an empty result and a result of 1000 due records. Record the numbers in a comment on #1078. Verify with `gh issue view 1078 --comments`. Covers: none

## 3. Server: list_due, mark_due and the Connect lane

- [ ] 3.1 Add `ListDue` and `MarkDue` with their messages to `proto/engram/v1/engram.proto`, and regenerate. Verify with `task proto:lint && task proto:gen && go build ./...`. Covers: none
- [ ] 3.2 Add the batch core in `internal/server/due.go` and the MCP tools `list_due` and `mark_due` in `internal/server/tools.go`, with annotations in `internal/server/toolannotations.go`. Add `TestDueTools` with one subtest per scenario of the covered requirements, each titled by its scenario, on a fixed clock. Verify with `go test -v ./internal/server -run TestDueTools` and its `--- PASS: TestDueTools` line. Covers: Invalid due reads are rejected; Acknowledge hides a due record until its kind changes; Snooze moves the reveal time; Done ends the due state; mark_due reports one outcome per id; Invalid mark_due calls are rejected
- [ ] 3.3 Add `FuzzMarkDueParams` over the `mark_due` argument decoder. Its oracle: an accepted input has 1 to 1000 ids and a known action. For snooze, it has an `until`. For any other action, it has none. Verify with `go test ./internal/server -run '^$' -fuzz FuzzMarkDueParams -fuzztime 60s`. Covers: Invalid mark_due calls are rejected
- [ ] 3.4 Add `TestModelDue`, a rapid state machine against the real store with the model of design D15. Verify with `go test -v ./internal/server -run TestModelDue$` and its `--- PASS: TestModelDue` line. Covers: Only the owner sees a due record; Acknowledge hides a due record until its kind changes; Snooze moves the reveal time; Done ends the due state; The owner verbs change only their own keys
- [ ] 3.5 Add the Connect handlers in `internal/server/connectapi.go` and add `MarkDue` to `csrfWriteProcedures` in `internal/server/connectcsrf.go`. Add `TestDueConnectParity` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestDueConnectParity` and its `--- PASS: TestDueConnectParity` line. Covers: The Connect lane matches the MCP lane
- [ ] 3.6 Document `list_due` and `mark_due` in docs-site `reference/tools.md`, with the outcomes and each rejection. Verify with `task lint:markdown && go test ./internal/server -run TestHintCodeDocs`. Covers: none

## 4. Worker role and the due job

- [ ] 4.1 Add `internal/worker/worker.go` on gocron and `internal/worker/jobstore.go` with the allowlist of design D3. Add `TestWorkerScheduler` on a fake clock, with one subtest per scenario of the covered requirements. Add `TestJobStoreAllowlist` with one subtest per rejected key of design D3, and `TestJobStoreMethodSet`. Make sure that each limit test fails when its limit is removed: add a `Delete` method to the interface, or `content` to the allowlist, run the test, and revert. Verify with `go test -v ./internal/worker -run 'TestWorkerScheduler|TestJobStoreAllowlist|TestJobStoreMethodSet'` and its `--- PASS: TestWorkerScheduler`, `--- PASS: TestJobStoreAllowlist` and `--- PASS: TestJobStoreMethodSet` lines. Covers: A job run never overlaps itself; A failed run does not stop the worker
- [ ] 4.2 Add the due job in `internal/worker/due.go` as design D6 describes, with the metrics of design D14. Add `TestDueJob` with one subtest per scenario of its requirement. Add `TestWorkerDueFlag` on a fake clock with a fake flag client and a fake store that counts calls, with the subtests "The flag is off by default" and "The flag turns off while the worker runs". Verify with `go test -v ./internal/worker -run 'TestDueJob$|TestWorkerDueFlag'` and its `--- PASS: TestDueJob` and `--- PASS: TestWorkerDueFlag` lines. Covers: The due job notices each due record once per kind; A named job runs only while its flag is on
- [ ] 4.3 Add `TestModelWorkerJobLimit` and `TestModelDueJob`, rapid state machines against the real store with the model of design D15. Verify with `go test -v ./internal/worker -run 'TestModelWorkerJobLimit|TestModelDueJob'` and its `--- PASS: TestModelWorkerJobLimit` and `--- PASS: TestModelDueJob` lines. Covers: A job writes only server-owned fields; The due job notices each due record once per kind
- [ ] 4.4 Add `engram worker` in `cmd/engram/worker.go` with `--once`, the flag client, the health routes and the signal handling of design D1, D2 and D16. Include the scenario "A bad flag configuration stops the worker". Add `TestWorkerCommand` with one subtest per scenario of the covered requirements. Verify with `go test -v ./cmd/engram -run TestWorkerCommand` and its `--- PASS: TestWorkerCommand` line. Covers: The worker runs only the jobs that the operator enables; The worker runs once on request; The worker answers health probes; The worker stops cleanly
- [ ] 4.5 Add `TestServeRunsNoJob` for the scenario of its requirement. Verify with `go test -v ./cmd/engram -run TestServeRunsNoJob` and its `--- PASS: TestServeRunsNoJob` line. Covers: The server role runs no job
- [ ] 4.6 Add `charts/engram/templates/worker.yaml` and the `memory.worker.*` and `memory.dueExpiryLead` values, as design D11 and D13 describe. Render `ENGRAM_DUE_EXPIRY_LEAD` in `engram.containerEnv`. Verify with `task chart:validate && helm template charts/engram | rg -c 'memory-mcp-worker'` printing nothing, and `helm template charts/engram --set memory.worker.enabled=true --set-json 'memory.flags={"worker.due":{"default":"on"}}' | rg 'memory-mcp-worker|Recreate|ENGRAM_WORKER_JOBS|ENGRAM_FLAGS|/readyz'`. Covers: The chart runs the worker only on request
- [ ] 4.7 Document the worker in docs-site `guides/deploy.md`: the chart values, one replica, the `--once` path for a CronJob or a systemd timer, the two steps that turn the due job on (`ENGRAM_WORKER_JOBS` and the flag `worker.due`), the kill switch, and the job limit. Verify with `task lint:markdown`. Covers: none

## 5. CLI and the primer

- [ ] 5.1 Add `engram due`, `engram due ack`, `engram due snooze` and `engram due done` in `cmd/engram/client_due.go`. Add `TestClientDue` with one subtest per scenario of the covered requirements, against a fake Connect server. Verify with `go test -v ./cmd/engram -run TestClientDue` and its `--- PASS: TestClientDue` line. Covers: Due records are listed across the caller's scopes; Due records are acknowledged, snoozed and marked done by id
- [ ] 5.2 Add the catalog rows for the four due verbs and regenerate the surfaces. Add `TestCatalogDueRows` with the "Due done row" scenario. Verify with `task surfaces:gen && go test -v ./cmd/engram -run TestCatalogDueRows` and its `--- PASS: TestCatalogDueRows` line. Covers: Every new verb is catalogued with its blast radius
- [ ] 5.3 Add the due line to `cmd/engram/prime.go` as design D10 describes. Add `TestPrimeDue` with one subtest per scenario of the covered requirements, including "An older server without the due read". The existing prime tests pass unchanged. Verify with `go test -v ./cmd/engram -run 'TestPrime'` and its `--- PASS: TestPrimeDue` line. Covers: The primer counts due records in other scopes; Prime emits a session primer; Primer output format; Prime failures
- [ ] 5.4 Document the due verbs and the primer line in docs-site `guides/cli.md`. Verify with `task lint:markdown`. Covers: none

## 6. Guidance

- [ ] 6.1 Add a section on due records to the `curating-memory` skill. Read `list_due` on request. Acknowledge or snooze only on the user's word. Mark a handoff done after the next session picks it up. Never delete a record only because it is due. Re-vendor the skill. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 6.2 Add the due read, `mark_due`, the worker role, the flag `worker.due` and the job limit to the CLAUDE.md memory contract, in one paragraph. Verify with `task lint:markdown`. Covers: none

## 7. Integration

- [ ] 7.1 Enable the worker and turn `worker.due` on in a dev deployment. Make sure that a scheduled test record carries `due_noticed_kind` within one interval of its `not_before`. Make sure that `engram prime` in another repository shows the due line. Record the result in a comment on #1078. Verify with `gh issue view 1078 --comments`. Covers: none
- [ ] 7.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/worker-role/spec.md` and `openspec/specs/due-records/spec.md` exist.
