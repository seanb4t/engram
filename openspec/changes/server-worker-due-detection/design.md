# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/worker-role/spec.md`,
`specs/due-records/spec.md` and the deltas for `cli-memory-verbs` and `session-primer`.

The current state, checked in the code on 2026-12-01:

- The only background work is two bounded in-process pools in `internal/server`. `summaryQueue`
  (`internal/server/summaryqueue.go`) retries a fill with `cenkalti/backoff/v7`. `usageQueue`
  (`internal/server/usagequeue.go`) makes one attempt. `serving.shutdown` in `cmd/engram/serve.go`
  drains both after every listener has shut down.
- The only ticker is the readiness health loop. `provision` in `cmd/engram/serve.go` starts
  `healthLoop.run` (`cmd/engram/startupgate.go`) on a `time.Ticker` of `healthInterval` (5s).
- There is no scheduler abstraction and no scheduler library in `go.mod`.
- `prune-expired` (`cmd/engram/prune.go`) previews by default through `registerDestructive`
  (`cmd/engram/destructive.go`) and deletes only under `--apply`. `summarize-missing`
  (`cmd/engram/summarize.go`) and `reindex` (`cmd/engram/reindex.go`) are non-destructive sweeps
  with an opt-in `--dry-run`. They do not preview by default.
- The chart already runs one operator verb on a schedule: an opt-in Kubernetes CronJob for
  `summarize-missing` (`charts/engram/templates/summarize-cronjob.yaml`). The image entrypoint is
  `/engram serve`, so that template sets `command: ["/engram"]`.
- The recall gate is `activeWindowConditions(now)` in `internal/store/store.go`. Each recall read
  appends the `archived_at` and `superseded_by` emptiness conditions inline.
  `Store.ListScheduled` uses the inverse clause `scheduledStateCondition` with
  `ownerOnlyCondition`, and pages with `collectOrderedPages`.
- `access_count` is the precedent for a server-set field that is written off the request path.
  `usageQueue` calls `Store.IncrementAccess`, which writes two keys with a partial `SetPayload`
  and does not re-embed.
- `ensureIndexes` in `internal/store/store.go` creates any missing payload index at each start.
  `archived_at`, `not_before` and `not_after` are integer indexes of epoch seconds.
- `internal/migrate/registry.go` holds one step, v0 to v1 for `short_id`. `archived_at` and
  `access_count` arrived with no step. A record without them reads as unset by absence.

A re-check on 2026-12-02 found each claim above still true on `main`. Two changes landed after
2026-12-01:

- Feature flags (#1125). `internal/flags` holds the flag registry `flags.Declared`, which is still
  empty. `runServe` builds one flag client with `flags.New` after the global meter, and an invalid
  `ENGRAM_FLAGS` value stops the start with exit 2. `flags.ServerContext()` is the evaluation
  context of work that no request started. The chart renders `ENGRAM_FLAGS` from `memory.flags`
  in `engram.containerEnv`, so every role that uses that helper gets it.
- `fetch_source` (#1119). It adds an outbound fetch to the serve role. It does not touch the
  recall gate, the window keys or the background queues, so no decision below changes.

### The in-flight change `mcp-events-memory-revealed`

That change states that the store is the event log. A `memory.revealed` occurrence is a record
whose `not_before` passed, read at poll time. It rejects a background writer that stores a
reveal row, because the poll must stay stateless. It plans one store helper,
`recallGateConditions(now)`, for the window and the two soft-hide conditions. Its `eventId` is the
record id, `@`, and the `not_before` epoch seconds. D9 states how this change fits.

## Goals / Non-Goals

**Goals:**

- A worker role that a later job (#1094) can reuse with no change to the role itself.
- A job limit that the type system enforces, not a convention.
- A due read that is correct whether the worker runs or not.
- Every due filter runs inside Qdrant, so paging stays exact.

**Non-Goals:**

- A new datastore, a queue service, leader election or a lease.
- A change to recall, to the derived states or to the `memory.revealed` poll.
- Any write of `content`, `summary`, `tags`, `scope` or `visibility` by a job.
- A proposal store. The `review-queue` change owns it.

## Decisions

### D1: The worker is a verb of the same binary

`engram worker` is a new cobra verb in `cmd/engram/worker.go` (new). It loads the settings, builds
the flag client as `runServe` does, builds the store with `server.StoreFromEnv`, starts the health
routes and the scheduler, and waits for a signal. `engram serve` registers no job.

- Alternative: run the jobs as goroutines inside `engram serve`. Rejected. The jobs then share
  the lifecycle and resources of request serving. A second serve replica then also runs every
  job, and that needs leader election.
- Alternative: a second binary. Rejected. It doubles the release and image work, and the owner
  asked for a role of the same binary.

### D2: Schedule the jobs with gocron v2

The worker uses `github.com/go-co-op/gocron/v2` (v2.23.2, MIT, released 2026-11-18). Each job is
a `DurationJob` of its interval with `WithSingletonMode(LimitModeReschedule)` and
`WithStartImmediately`. `Shutdown` waits for a running job up to `WithStopTimeout(15s)`. Tests
inject a fake clock with `WithClock` (`github.com/jonboulle/clockwork`). The gocron API was read
from its documentation through Context7 on 2026-12-01.

`engram worker --once` skips the scheduler and calls each job one time. An operator without
Kubernetes, or one who prefers a CronJob or a systemd timer, can run it on any schedule.

- Alternative: a `time.Ticker` loop per job, as `healthLoop` does. Rejected. Each job needs an
  overlap guard, a start on boot, a bounded wait at shutdown and a fake clock in tests. Written by
  hand for two or more jobs, that is a small scheduler, and the project rule prefers an
  established one. `healthLoop` stays as it is, because it has one fixed task and no overlap.
- Alternative: a Kubernetes CronJob as the only scheduler, as `summarize-missing` uses. Rejected
  as the default. Its finest schedule is one minute. Each run starts a pod and opens a new store
  connection. It also exists only on Kubernetes, and engram also installs through Homebrew and
  Docker. `--once` keeps this path open, and the docs show it.
- Alternative: `github.com/robfig/cron/v3`. Rejected. It has had no release since v3.0.1 in
  2020. gocron uses it only to parse crontab text, which this design does not use.

### D3: A narrow store interface enforces the job limit

`internal/worker/jobstore.go` (new) defines `JobStore`, the only write surface that a job gets.
It has one method, `SetServerFields(ctx, id, match, fields)`. Each job also gets the read
interface of its own scan: the due job reads through a `DueScanner` with `ScanDueUnnoticed`. So a
second job (#1094) adds its own read interface, and `JobStore` does not change. `DueJob` wraps
its store in the allowlist of the job itself, so no caller can give it an unlimited write.

`SetServerFields` has two key checks, and each rejects the whole call before any write:

- The store rejects every key outside its set of server-owned keys. Today the set is
  `due_noticed_kind` and `due_noticed_at`. So the store itself cannot write `content`, `owner`
  or any other key through this method, whoever calls it.
- The job wrapper rejects every key outside the allowlist of the job.

It writes with a partial `SetPayload` whose points selector is a filter: the id, plus the
`match` clause that made the record a candidate. The write lands only while the record still
matches. So a stamp that races a snooze, a done or an archive writes nothing, and the next run
decides again.

The interface has no method that creates, upserts, supersedes, archives, restores or deletes a
record, so a job cannot call one. The allowlist is a constant per job. The due job allows
`due_noticed_kind` and `due_noticed_at`. After the proposal store exists (#1083), a job that files
proposals gets a proposal method on this interface. The due job files none.

The allowlist is a Go constant. No setting and no flag reads into it, so no configuration can
widen it. Two tests fail if the limit goes:

- `TestJobStoreMethodSet` reads the method set of `JobStore` by reflection and compares it with
  `SetServerFields` alone. A new create, upsert, supersede, archive, restore or delete
  method fails the test.
- `TestJobStoreAllowlist` calls `SetServerFields` of the due job with `content`, `summary`,
  `tags`, `owner`, `scope`, `visibility`, `not_before`, `not_after`, `archived_at`,
  `superseded_by`, `due_ack_kind`, `due_ack_at` and `due_done_at`, one subtest each. A last
  subtest sends `due_noticed_kind` with `due_done_at` in one call. Each call must fail, and the
  record must keep every key byte for byte. The `due_*` keys are the nearest neighbours of the
  allowlist, so a prefix rule fails the test. `archived_at` stands for an archive and
  `superseded_by` for a supersession.
- `TestStoreServerFieldKeys` calls `Store.SetServerFields` directly with the same keys. Each
  call must fail with the record unchanged, so the store check holds without the job wrapper.

The alternative considered:

- Alternative: give jobs the full `*store.Store` and rely on review. Rejected. The limit is a
  requirement, and a type boundary makes a breach a compile error.

### D4: The due state is computed at read time

The due read builds its filter from the stored window keys, the clock and
`ENGRAM_DUE_EXPIRY_LEAD`. It never reads `due_noticed_kind` to decide whether a record is due. So
the due read and `engram prime` are correct with the worker off, slow or down. The due job only
records the time that the server noticed the state. It does not create the due state.

`due_at` is `not_before` for `revealed` and `not_after` for `expiring` and `expired`.

- Alternative: a record is due only after the job stamped it. Rejected. The worker is off by
  default, so the due read is then empty on most installs. A slow worker also hides due records,
  and the due state then disagrees with the `memory.revealed` poll.

### D5: Acknowledge and notice are stored per kind

Qdrant cannot compare two payload keys of one record. So the acknowledged and noticed marks hold
the kind, not a time. `due_ack_kind` and `due_noticed_kind` are keyword keys. "Acknowledged" means
that `due_ack_kind` equals the current kind. The filter for one kind K is: the window clause of
K, and `must_not` `due_ack_kind` equal to K. The due read is a `should` over the three kinds.
The window clause of `expired` is the `not_after` range of `expiredFilter`
(`internal/store/spine.go`), split out as one condition constructor, so that `prune-expired` and
the due state agree on the lapse instant.

This is exact because, for a fixed window, the kind only moves forward: `revealed`, then
`expiring`, then `expired`. Only snooze moves the window, and snooze clears both marks. A
correction through `supersede_memory` makes a new record with no marks.

- Alternative: store `kind@epoch` and compare in Go after the read. Rejected. A filter outside
  Qdrant breaks the exact page size and the cursor.
- Alternative: a separate collection of acknowledgements. Rejected. It is a new datastore.

### D6: The due job scans by filter and stamps in pages

One run of the due job reads, across all owners, the records that match:

- no `archived_at`, no `superseded_by` and no `due_done_at`, and
- a `should` over the three kinds K, each with `must_not` `due_noticed_kind` equal to K.

It reads with `scrollAllPoints` (`internal/store/spine.go`), the cross-owner sweep that
`prune-expired` and `summarize-missing` use, and stamps each record with `SetServerFields` and
the clause of its kind. The job checks its context and its interval between pages. When the
context ends or the interval passes, it stops, and the next run picks up the rest. A record that
carries its current kind does not match, so a second run writes nothing.

The job runs as a server-internal principal across all owners, as `prune-expired` does. It
reads no `content` and returns nothing to a client. The D3 allowlist bounds what it writes.

- Alternative: a new paging loop of 256 records ordered by id. Rejected. `scrollAllPoints`
  already pages a cross-owner filter, and #1094 reads the same primitive.
- Alternative: a watermark of the last run time. Rejected. It needs state outside the records.
- Alternative: scan every windowed record and compare in Go. Rejected. The cost grows with every
  reminder ever stored.

### D7: One owner verb with an action

`mark_due` takes `ids`, `action` (`acknowledge`, `snooze` or `done`) and `until`. The Connect RPC
`MarkDue` has the same shape. One batch core in `internal/server/due.go` (new) serves both
lanes, as `internal/server/archive.go` does for archive and restore. Each id resolves through
the owner write gate (`Store.getWritable`). A record that the caller does not own reads
`not_found` and never echoes its UUID.

Each action writes only its own keys:

| Action | Precondition | Writes |
|---|---|---|
| acknowledge | due now | `due_ack_kind`, `due_ack_at` |
| snooze | due now, not done, not archived, not superseded, `until` before `not_after` | `not_before`, and clears the four mark keys |
| done | has a window | `due_done_at` |

Each action reads and writes under `s.locker.Lock(ctx, id)`, the per-record lock that
`ArchiveAs` and `Update` take. Acknowledge and done write with a partial `SetPayload`. Snooze
first removes the four mark keys with `DeletePayload`, then writes `not_before`. If the second
write fails, the record keeps its old reveal time with no mark, so it shows as due again and the
caller sees the error. The reverse order could leave an old acknowledged kind on a record whose
reveal time moved, and that record would stay hidden. The five keys are also
fields of `store.Memory`, read by `fromPayload` and written by `payload()`, as `ArchivedAt` is.
So the whole-payload `Upsert` of `Store.Update` keeps them, and `update_memory` cannot erase a
mark. The due job does not take the lock. A stamp that `Update` overwrites is lost, and the
next run stamps again.

No action asks for consent through elicitation. None deletes or overwrites content, and each
outcome is visible in the result. Done has no undo in this change (#1131), so the
curating-memory skill and the tool description tell an agent to mark a record done only on the
user's word, as they do for acknowledge and snooze. The CLI verbs are not destructive, so they do not preview.

- Alternative: three MCP tools. Rejected. Each tool costs context in every session, and the
  three share one shape.

### D8: The due read follows `ListScheduled`

`Store.ListDue` in `internal/store/due.go` (new) uses `ownerOnlyCondition`. With no scope, it
omits the scope match. It pages with `collectOrderedPages`, newest `created_at` first. A `kind`
argument keeps one branch of the D5 `should`. `include_acknowledged` drops the `must_not`
acknowledged clauses. `limit` defaults to 20 with a maximum of 1000, the shared recall maximum.
The response carries the summary view plus `due_kind`, `due_at` and `acknowledged`. If
`due_noticed_kind` equals the current kind, it also carries `noticed_at`.

### D9: How due detection fits the `memory.revealed` event

The store stays the event log. The due job writes no event row and no record. It writes two
server-owned keys on the record itself, as `access_count` does. The `memory.revealed` poll stays
stateless and never reads a `due_*` key, so its result does not depend on whether the worker ran.

The two features agree on the reveal instant. Both read `not_before` against the same clock.
Snooze moves `not_before` in place, so the poll reports the record again at the new time with a
new `eventId`. That is the same rule that mcp-events D8 gives for a reschedule. Acknowledge and
done do not suppress a `memory.revealed` occurrence. Whether they ever do is a pushiness question
(#1091).

The two soft-hide conditions move into one helper, `softHideConditions()`, in
`internal/store/store.go`. `recallGateConditions(now)` is the window plus that helper, as
mcp-events D3 plans. The due read and the due job use `softHideConditions()` with their own
window clauses. Whichever change lands first extracts both helpers. The other change reuses them.
The four existing sites in `internal/store/store.go` call `softHideConditions()` too: `Search`,
`SearchDiscovery`, `List` and `ListScheduled`. The sites that relax a condition for an
`Include*` option keep that relaxation, and append only the condition that still applies.

### D10: The primer makes one due call

`fetchPrimeRecall` in `cmd/engram/prime.go` adds one concurrent `ListDue` call with no scope and
`limit` 1000. The primer counts the records whose scope is neither the spine nor the overlay
scope. When the page is full, the line says "at least" before the count. When the page is full
and holds no record of another scope, the line says that the count is unknown and names
`engram due`, because older records of other scopes can be past the page. The JSON primer gives
that case as `count` 0 with `at_least` true. A Connect `unimplemented` answer
omits the line. Every other error of the due read gives a line that says the count is unknown
and names the failure, and prime succeeds. The due line is advice, so a failed due read does not
cost the session its rules and digest. The JSON primer gives that case in `due.error`.

### D11: Settings

| Key | Default | Validation | Helm value |
| --- | --- | --- | --- |
| `ENGRAM_WORKER_JOBS` | empty | comma list of `due` | `memory.worker.jobs` (default `[due]`) |
| `ENGRAM_WORKER_LISTEN_ADDR` | `:8081` | listen address, not empty | fixed `:8081` in the worker template |
| `ENGRAM_DUE_INTERVAL` | `1m` | duration from `10s` to `1h` | `memory.worker.dueInterval` |
| `ENGRAM_DUE_EXPIRY_LEAD` | `24h` | duration from `1m` to `720h` | `memory.dueExpiryLead` |

D16 explains why these four are configuration and the on switch of the job is a flag.

All four load through `internal/config` (`internal/config/registry.go`,
`internal/config/validate.go`, `internal/config/worker.go`). They are env-only, as the fetch and
egress keys are, because each is a deployment value that nobody types at a prompt. `ENGRAM_DUE_EXPIRY_LEAD`
renders in `engram.containerEnv` (`charts/engram/templates/_helpers.tpl`), because serve and the
worker both read it. `ENGRAM_WORKER_JOBS` and `ENGRAM_DUE_INTERVAL` render only in the worker
template.

### D12: Payload keys and indexes

| Key | Type | Set by |
|---|---|---|
| `due_noticed_kind` | keyword | the due job |
| `due_noticed_at` | integer epoch seconds | the due job |
| `due_ack_kind` | keyword | acknowledge |
| `due_ack_at` | integer epoch seconds | acknowledge |
| `due_done_at` | integer epoch seconds | done |

`ensureIndexes` gains a keyword index on `due_noticed_kind` and `due_ack_kind`, and an integer
index on `due_done_at`. Each key reads as unset by absence, so no `internal/migrate` step is
needed and `schema_version` stays as it is. The memory-record reference page lists the five keys
as server-set.

### D13: Chart

With `memory.worker.enabled` true, `charts/engram/templates/worker.yaml` (new) renders a
Deployment named `memory-mcp-worker`. It has one replica and the `Recreate` strategy, so a rollout
never runs two workers. It reuses the image, the security context, `engram.containerEnv` and the
CA bundle mount of `charts/engram/templates/memory-mcp.yaml`. Its command is `/engram` with the
argument `worker`, and its probes call `/livez` and `/readyz` on port 8081. `task
chart:validate` gains checks in the style of its CronJob checks. The default render holds no
`memory-mcp-worker`. In an enabled render, the worker Deployment document holds `replicas: 1`,
`type: Recreate`, the argument `worker`, `ENGRAM_WORKER_JOBS` with the value `due`, the
`ENGRAM_FLAGS` value that the test sets, and both probes. `ENGRAM_DUE_EXPIRY_LEAD` joins
`engram.containerEnv`, so the change updates the checksum of that block in the same target. Values:
`memory.worker.enabled` (false), `memory.worker.jobs`, `memory.worker.dueInterval` and
`memory.worker.resources`.

### D14: Metrics

The worker records `engram.worker.job.runs` (attributes `job`, `outcome` of `ok`, `error` or
`disabled`),
`engram.worker.job.duration` (histogram) and `engram.due.noticed` (attribute `kind`). They follow
the queue metrics in `internal/telemetry/metrics.go`.

### D15: Test kinds

| Requirement | Test kind |
|---|---|
| The worker runs only the jobs that the operator enables | scenario, `cmd/engram` |
| A named job runs only while its flag is on | `TestWorkerDueFlag`, scenario on a fake clock with a fake flag client |
| The server role runs no job | scenario, `cmd/engram` |
| A job writes only server-owned fields | `TestModelWorkerJobLimit` state machine, plus `TestJobStoreMethodSet` and `TestJobStoreAllowlist` |
| A job run never overlaps itself | scenario with a fake clock |
| A failed run does not stop the worker | scenario with a failing fake store |
| The worker runs once on request | scenario, `cmd/engram` |
| The worker answers health probes | scenario, `cmd/engram` |
| The worker stops cleanly | scenario with a fake clock and a blocking job |
| Bad due settings stop the start | scenario, `internal/config`, plus a `cmd/engram` scenario for `ENGRAM_FLAGS` |
| The chart runs the worker only on request | `task chart:validate` plus a `helm template` check |
| A windowed record becomes due in one of three kinds | `TestPropertyDueKind`, plus scenarios |
| Only the owner sees a due record | scenario, one subtest per caller |
| The due read follows each derived state | scenario, one subtest per derived state |
| The due read spans the caller's scopes | scenario |
| Invalid due reads are rejected | scenario |
| Acknowledge hides a due record until its kind changes | scenario, plus `TestModelDue` |
| Snooze moves the reveal time | scenario, plus `TestModelDue` |
| Done ends the due state | scenario, plus `TestModelDue` |
| mark_due reports one outcome per id | scenario |
| The owner verbs change only their own keys | `TestModelDue` |
| Invalid mark_due calls are rejected | scenario, plus `FuzzMarkDueParams` |
| The due job notices each due record once per kind | scenario, plus `TestModelDueJob` |
| The Connect lane matches the MCP lane | scenario, `internal/server` parity tests |
| CLI and primer requirements | scenario, `cmd/engram` against a fake Connect server |

`TestPropertyDueKind` checks the pure kind function against a reference written from the spec
table. It draws `now` with a sub-second part. It draws `not_before`, `not_after` and `now` plus
the lead as `now` plus an offset, and the offsets include 0, -1s and +1s, so that each equality
edge is drawn often.

The model of `TestModelDue` is an in-memory list of records with owner, visibility, scope, tags,
window, archived, superseded, the acknowledged kind and the done flag. The model derives the kind
of a record from the kind table at the model clock, never from the last action. Its operations
are store, schedule, archive, supersede, update content and tags, acknowledge, snooze, done,
advance the clock and read the due list as each of two callers. One caller is the anonymous
bucket. After each step, the due list of each caller equals the model's list.
Every key outside the action's write set is unchanged.

The model of `TestModelWorkerJobLimit` and `TestModelDueJob` is the same record list plus the
noticed kind. Its operations add "run the due job". After each run, each matching record carries
its current kind, a repeat run writes nothing, and every key outside the allowlist is unchanged.

### D16: The settings, the flag and the invariant each have one home

The contributing page `feature-flags.md` sorts each concern into one home. The owner confirmed
this split on 2026-12-02 (clarify Q4).

| Concern | Home |
|---|---|
| `ENGRAM_WORKER_JOBS`: the jobs that one worker process can run | Configuration, wiring |
| `ENGRAM_WORKER_LISTEN_ADDR` | Configuration, wiring |
| `ENGRAM_DUE_INTERVAL` and `ENGRAM_DUE_EXPIRY_LEAD` | Configuration, limits |
| The on switch of the due job, for rollout and as a kill switch | Flag `worker.due` |
| A job never changes content, and never supersedes, archives or deletes a record | Code (D3). Never a flag |

The declaration of `worker.due` in `internal/flags/registry.go`:

| Field | Value |
|---|---|
| Key | `worker.due` |
| Type | bool |
| Variants | `off=false`, `on=true` |
| Default | `off` |
| Issue | #1078 |
| Remove when | The chart turns the due job on by default for one release with no incident |

The due job reads the flag at the start of each run, with `flags.ServerContext()`. `engram
worker --once` reads it the same way. If the flag resolves to off, the run makes no store call,
writes nothing, and counts in `engram.worker.job.runs` with the outcome `disabled`. The worker
keeps running and serves its health routes. A flag evaluation never fails, so a flag service
that is down gives the default, off.

The due read, `mark_due` and the primer line have no flag. They compute the due state at read
time and do not depend on the job (D4).

- Alternative: drop `ENGRAM_WORKER_JOBS` and use the flag as the only switch. Rejected by the
  owner. Then every worker process runs every job, and the revalidation job of #1094 cannot run
  in its own Deployment with its own egress policy.
- Alternative: keep the on switch in configuration only. Rejected. The contributing page puts a
  rollout switch and a kill switch in a flag, and only a flag can stop the job without a restart.
- Alternative: evaluate the flag per record owner. Rejected. The job runs across all owners, and
  its stamp records detection only. The due read does not depend on it, so a per-owner rollout
  gives the owner nothing.

## Risks / Trade-offs

- [The nested `should` and `must_not` filter costs more than the plain recall gate.] →
  Measurement to take before shipping: the latency of the due job scan and of `list_due` at
  production shape, with an empty result and with 1000 due records.
- [The first run on an existing store stamps every record that is already due.] → It writes at
  most 256 records per page and stops at the end of its interval. Each stamp gives the true time
  that the server noticed the record.
- [The 125 expired handoffs fill the due list at first.] → `engram due done` takes up to 1000 ids
  per call, and `--tag handoff` narrows the list.
- [Two workers run by mistake.] → Each job is idempotent. Both write the same kind, and the later
  `due_noticed_at` wins. The chart uses `Recreate`.
- [gocron brings `robfig/cron/v3` and `clockwork` as dependencies.] → Both are small. Renovate
  tracks gocron. gocron is the maintained upstream: not archived, MIT, v2.23.2 released
  2026-11-18, checked on 2026-12-02.
- [An operator sets `ENGRAM_WORKER_JOBS=due` and forgets the flag.] → The job does not run, and
  each run counts as `disabled`. The deploy guide names both steps.
- [An operator changes `ENGRAM_DUE_EXPIRY_LEAD`.] → Records move between `revealed` and
  `expiring` at once. Each acknowledgement holds a kind, so it stays correct for that kind.

## Requirement map

| Requirement | Decision |
|---|---|
| The worker runs only the jobs that the operator enables | D1, D11 |
| A named job runs only while its flag is on | D14, D16 |
| The server role runs no job | D1 |
| A job writes only server-owned fields | D3, D12, D16 |
| A job run never overlaps itself | D2 |
| A failed run does not stop the worker | D2, D14 |
| The worker runs once on request | D2 |
| The worker answers health probes | D1, D13 |
| The worker stops cleanly | D2 |
| Bad due settings stop the start | D11 |
| The chart runs the worker only on request | D13 |
| A windowed record becomes due in one of three kinds | D4 |
| Only the owner sees a due record | D8 |
| The due read follows each derived state | D8, D9 |
| The due read spans the caller's scopes | D8 |
| Invalid due reads are rejected | D8 |
| Acknowledge hides a due record until its kind changes | D5, D7 |
| Snooze moves the reveal time | D7, D9 |
| Snooze acts only on a due, live record | D7 |
| A failed snooze keeps no old mark | D7 |
| Done ends the due state | D7 |
| mark_due reports one outcome per id | D7 |
| The owner verbs change only their own keys | D7, D12 |
| Invalid mark_due calls are rejected | D7 |
| The due job notices each due record once per kind | D5, D6 |
| The Connect lane matches the MCP lane | D7, D8 |
| Due records are listed across the caller's scopes | D8 |
| Due records are acknowledged, snoozed and marked done by id | D7 |
| Every new verb is catalogued with its blast radius | D7 |
| The primer counts due records in other scopes | D10 |
| Prime emits a session primer | D10 |
| Primer output format | D10 |
| Prime failures | D10 |
| A failed due read keeps the primer | D10 |
| Recall payload indexes ensured on every provisioning | D12 |

## Reuse

- `cmd/engram/worker.go` (new) follows `cmd/engram/serve.go` for settings, telemetry and signal
  handling, and `cmd/engram/startupgate.go` for `healthLoop` and the health routes.
- `internal/worker/worker.go` (new) wraps `github.com/go-co-op/gocron/v2`.
- `internal/worker/jobstore.go` (new) follows the partial `SetPayload` write of
  `Store.IncrementAccess` in `internal/store/store.go`.
- `internal/worker/due.go` (new) is the due job. It scans with `scrollAllPoints` in
  `internal/store/spine.go`.
- The `expired` clause reuses the `not_after` range of `expiredFilter` in `internal/store/spine.go`.
- The `mark_due` writes take `s.locker.Lock`, as `ArchiveAs` in `internal/store/spine.go` does.
- `internal/store/due.go` (new) follows `Store.ListScheduled`, `scheduledStateCondition`,
  `ownerOnlyCondition` and `collectOrderedPages` in `internal/store/store.go`.
- `internal/server/due.go` (new) follows the batch core of `internal/server/archive.go`.
- The MCP tools register in `internal/server/tools.go`, beside `archive_memory`, with annotations
  in `internal/server/toolannotations.go`.
- The Connect handlers go in `internal/server/connectapi.go`, and `MarkDue` joins
  `csrfWriteProcedures` in `internal/server/connectcsrf.go`.
- The RPCs and messages go in `proto/engram/v1/engram.proto`.
- `cmd/engram/client_due.go` (new) follows `cmd/engram/client_scheduled.go` for the read and
  `cmd/engram/client_archive.go` for the batch verbs.
- The primer line goes in `cmd/engram/prime.go`.
- The settings follow `internal/config/registry.go` and `internal/config/validate.go`.
- `charts/engram/templates/worker.yaml` (new) follows `charts/engram/templates/memory-mcp.yaml`
  and `charts/engram/templates/summarize-cronjob.yaml`. Values go in `charts/engram/values.yaml`.
- The metrics follow `internal/telemetry/metrics.go`.

## Invariants

- I1: A job run writes no payload key outside the allowlist of its job. Enforced: `internal/worker/jobstore.go`, and `internal/store/due.go` (`Store.SetServerFields`) for the server-owned key set. Test: `TestModelWorkerJobLimit` and `TestStoreServerFieldKeys`.
- I2: A job run never creates, supersedes, archives, restores or deletes a record. Enforced: `internal/worker/jobstore.go`. Test: `TestModelWorkerJobLimit`.
- I3: The due list of a caller holds only records that the caller owns. Enforced: `internal/store/due.go`. Test: `TestModelDue`.
- I4: For any window, clock and lead, the stored filter and the kind function agree on the kind. Enforced: `internal/store/due.go`. Test: `TestPropertyDueKind`.
- I5: A due job run after a run with no record change writes nothing. Enforced: `internal/store/due.go` (`ScanDueUnnoticed` and `DueUnnoticedMatch`). Test: `TestModelDueJob`.
- I6: `mark_due` writes only the keys of its action. Enforced: `internal/store/due.go` (`Store.MarkDue`). Test: `TestModelDue`.
- I7: `engram serve` registers no job. Enforced: `cmd/engram/worker.go`, the one importer of `internal/worker` in the module. Test: `TestServeRunsNoJob`.
- I8: While `worker.due` resolves to off, a due job run makes no store call. Enforced: `internal/worker/worker.go` (`run`). Test: `TestWorkerDueFlag`.
- I9: A `mark_due` mark survives `update_memory`. Enforced: `internal/store/store.go` (`Store.Update`, which re-reads the marks under the record lock, with `payload()` and `fromPayload`). Test: `TestModelDue` and `TestDueMarksSurviveStaleUpdate`.

## Not covered

- A worker that is down for longer than one interval stamps late. `due_noticed_at` is then the
  time that the server noticed, not the time of the transition. The due read is not affected.
- A stamp that a concurrent `update_memory` overwrites is lost until the next run.
- A record that becomes due and stops being due between two runs is never stamped. An example is
  a snooze inside one interval. The due read is correct at each read.
- Clock skew between serve and the worker can make the two disagree on a kind for the size of
  the skew. Both use the host clock, as the recall gate does.
- Done has no undo verb in this change. It changes only the due list, so the cost of a mistake
  is low. #1131 adds one.
- With more than 1000 due records in all scopes, the primer reads only the newest 1000. Its line
  says "at least" before the count, or says that the count is unknown when the page holds no
  record of another scope.
- The due state of a `shared` record is visible to its owner only. Other readers see the record
  through recall as before.

## Migration Plan

No data migration. Deploy the server first, so that the new RPCs and indexes exist. Then set
`memory.worker.enabled` to true and turn `worker.due` on in `memory.flags`. To stop the job, turn
the flag off. With the remote provider, the next run sees the change. With `ENGRAM_FLAGS`, the
worker reads the change at its next start. To roll back fully, set `memory.worker.enabled` to
false. The `due_*` keys stay on the records and nothing reads them.

## Open Questions

- Delivery state for push (#1089): a server-set field on the record, or a stateless server where
  the receiver drops duplicates by event id. The `due_noticed_*` keys record detection only. They
  say nothing about delivery, so either answer fits this change.
- Proposals (#1083): computed at read time, or kept in a separate collection with an expiry. The
  due job files no proposal, so the answer does not change this change.
- Pushiness levels on scheduled records (#1091). This change treats every due record the same
  way.
