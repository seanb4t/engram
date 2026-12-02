---
verdict: approve
phase: plan
reviewed_at: 2026-12-02T17:32:11+00:00
head: 928fc19a98570a4d128e9ab30c90b1e1a2d68562
round: 2
next_id: 14
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| The server gains a worker role that runs background jobs. | goal | The worker runs only the jobs that the operator enables; A named job runs only while its flag is on; The server role runs no job; A job writes only server-owned fields; A job run never overlaps itself; A failed run does not stop the worker; The worker runs once on request; The worker answers health probes; The worker stops cleanly; Bad due settings stop the start; The chart runs the worker only on request |
| The first job notices a scheduled record at the moment it becomes due. | goal | A windowed record becomes due in one of three kinds; The due job notices each due record once per kind |
| A due record gains an acknowledge state. | goal | Acknowledge hides a due record until its kind changes; mark_due reports one outcome per id; The owner verbs change only their own keys; Due records are acknowledged, snoozed and marked done by id |
| A worker role of the same `engram` binary: `engram worker`. It runs background jobs on a fixed interval. It is one replica with idempotent jobs, no leader election and no new datastore. It runs a job only if `ENGRAM_WORKER_JOBS` names the job and the feature flag of the job is on. `engram serve` never runs a job. | what-changes | The worker runs only the jobs that the operator enables; A named job runs only while its flag is on; The server role runs no job; A job run never overlaps itself; A failed run does not stop the worker; The worker runs once on request; The worker answers health probes; The worker stops cleanly; Bad due settings stop the start |
| A feature flag `worker.due` in `internal/flags`. It is the rollout switch and the kill switch of the due job. Its default is off. The worker reads it at the start of each run, so a remote flag provider can stop the job without a restart. | what-changes | A named job runs only while its flag is on; Bad due settings stop the start |
| One limit for every job, stated as a requirement: a job can set server-owned fields and can file proposals. A job never changes content, and it never supersedes, archives or deletes a record. The limit is a design invariant. It lives in code, and no setting and no flag can widen it. | what-changes | A job writes only server-owned fields |
| A due state for the owner's windowed records. Three events make a record due: its `not_before` passes, its `not_after` comes near, or its `not_after` passes. Handoffs are scheduled records tagged `handoff`, so an expiring handoff becomes due. | what-changes | A windowed record becomes due in one of three kinds; Only the owner sees a due record; The due read follows each derived state |
| The first job, due detection. It notices each record that becomes due and stamps two server-owned fields on it: the due kind that it noticed and the time that it noticed it. | what-changes | The due job notices each due record once per kind; A job writes only server-owned fields |
| A `due` read across the caller's scopes: the MCP tool `list_due`, the Connect RPC `ListDue` and the CLI verb `engram due`. | what-changes | The due read spans the caller's scopes; Invalid due reads are rejected; Only the owner sees a due record; The due read follows each derived state; The Connect lane matches the MCP lane; Due records are listed across the caller's scopes; Every new verb is catalogued with its blast radius |
| Owner verbs for a due record: acknowledge, snooze and done. They are the MCP tool `mark_due`, the Connect RPC `MarkDue` and the CLI verbs `engram due ack`, `engram due snooze` and `engram due done`. Snooze moves the reveal time (`not_before`). | what-changes | Acknowledge hides a due record until its kind changes; Snooze moves the reveal time; Done ends the due state; mark_due reports one outcome per id; The owner verbs change only their own keys; Invalid mark_due calls are rejected; The Connect lane matches the MCP lane; Due records are acknowledged, snoozed and marked done by id; Every new verb is catalogued with its blast radius |
| One line in `engram prime` that counts the due records in scopes other than the primer's scopes. | what-changes | The primer counts due records in other scopes; Prime emits a session primer; Primer output format; Prime failures |
| The Helm chart gains an opt-in worker Deployment. | what-changes | The chart runs the worker only on request |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 47c2397954ec7b66e89ec50be01dd5164a87b2aa | 976e418e92c46d4ba4a29f6dfcb533a47ecc9731173f75ebea539f99135d0d38 | 76e054f6e22e | changes-requested | 13 | 0 | 0 | 0 |  |
| 2 | plan | check | 928fc19a98570a4d128e9ab30c90b1e1a2d68562 | 0d819b2c041af3c8da920af4d20b3a3c050639dbad4eaa9db8b3fc20d99439f1 | 4204173a88d8 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/due-records/spec.md","Requirement: Snooze moves the reveal time"],"The record SHALL then be due again as `revealed`."] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  | severity? should-fix 0.67 | Snoozing an expiring record (not_after inside the lead) to a time before not_after: the snooze requirement says it is due again as revealed, the kind table says expiring. Both cannot hold. |
| R-2 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: A narrow store interface enforces the job limit"],"It writes with a partial `SetPayload`, as"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  | severity? blocker 0.66 | D3 and task 2.5 base the due writes on the lock-free partial SetPayload of IncrementAccess. At head, Store.Update upserts the whole payload from the Memory struct and re-reads only four keys in its lock, so update_memory can erase a done, acknowledge or snooze write. |
| R-3 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["path","internal/store/store.go",2460] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | update_memory rewrites the whole payload from store.Memory, so the five due_* keys are dropped by any content or tags update unless they become Memory fields in payload() and fromPayload. No task adds them, and a done record then returns to the due list. |
| R-4 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D3: A narrow store interface enforces the job limit"],"`TestJobStoreAllowlist` calls `SetServerFields` of the due job with `content`, `summary`,"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | TestJobStoreAllowlist probes only keys far from the allowlist. The nearest neighbours, not_after (named by the spec), due_ack_kind and due_done_at, are not probed, so a prefix rule such as due_* passes every planned test while letting the job hide a record. |
| R-5 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Worker role and the due job"],"Add `TestWorkerDueFlag` on a fake clock with a fake flag client and a fake store that counts calls"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The scenario 'The flag is off by default' has GIVEN ENGRAM_FLAGS empty, but TestWorkerDueFlag uses a fake flag client, and TestDeclared only validates shape. A declaration with default on passes every planned test. The /livez part of the THEN is not reachable from internal/worker. |
| R-6 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Worker role and the due job"],"rg 'memory-mcp-worker\|Recreate\|ENGRAM_WORKER_JOBS\|ENGRAM_FLAGS\|/readyz'"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The task 4.6 check greps an alternation that already matches the current chart (/readyz, Recreate and ENGRAM_FLAGS render without any worker), so it passes with no worker template. It never checks replicas: 1, the worker argument, ENGRAM_WORKER_JOBS=due, or that ENGRAM_FLAGS sits in the worker container. The negative rg -c exits 1 on success. |
| R-7 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/due-records/spec.md","Requirement: A windowed record becomes due in one of three kinds"],"- `expired`: `not_after` is at or before now."] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The kind table has two equality edges with no planned test: not_after equal to now (expired, not expiring) and not_before equal to now (revealed, not pending). TestPropertyDueKind draws the times independently, so equality is rarely drawn, and the store truncates now to whole seconds. |
| R-8 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D7: One owner verb with an action"],"\| snooze \| has a window, not done, `until` before `not_after` \|"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | Snooze has two equality edges with no planned test: until equal to not_after (D7 says before, so after_expiry) and until equal to now (ordering). The scenarios use 3h against 2h and one minute ago. |
| R-9 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/worker-role/spec.md","Requirement: The worker stops cleanly"],"seconds for each run in progress. It SHALL then exit 0."] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The stop requirement says exit 0 after waiting up to 15 seconds, but gocron's Shutdown returns ErrStopSchedulerTimedOut when a run outlives the timeout, and no task makes the due job take and honour the job context between pages. A run longer than 15 seconds is not tested. |
| R-10 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/due-records/spec.md","Requirement: Only the owner sees a due record"],"An anonymous caller SHALL see only due records of the"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The requirement names the anonymous bucket (owner empty), and no scenario or task tests it. The no-scope path of ListDue drops the scope match, so only the owner condition keeps an anonymous caller from records of other owners. |
| R-11 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D9: How due detection fits the `memory.revealed` event"],"The two soft-hide conditions move into one helper, `softHideConditions()`, in"] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | D9 adds softHideConditions() but leaves the existing archived_at/superseded_by IsEmpty copies in store.go, which makes a second mechanism for the same soft-hide rule. |
| R-12 | 1 | 1 | should-fix | in-change | next-change | ["artifact",["design.md","D6: The due job scans by filter and stamps in pages"],"It reads 256 records per page, ordered by id, and stamps each with `SetServerFields`."] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | pfi-2: D6 specifies its own 256-record id-ordered paging for the cross-owner due scan. The store already has scrollAllPoints for cross-owner filtered sweeps, with a response-size fallback and a reachable-set test. The URL revalidation job (#1094) needs the same scan.; ped-10: A due job stamp that lands after a concurrent snooze writes the old kind onto the snoozed record. At the new not_before the job sees the kind already noticed and never stamps again, so noticed_at stays before the new not_before. |
| R-13 | 1 | 1 | suggestion | in-change |  | ["path","internal/store/spine.go",128] | fixed | cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  | severity? should-fix 0.75 | The expired kind of the due job and ListDue filters not_after in the past, as expiredFilter does. That helper is documented as the one constructor of that range. |
