# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/source-revalidation/spec.md`,
`specs/derived-state/spec.md` and the deltas for `worker-role`, `terminal-console` and
`cli-memory-verbs`.

Facts in the code today, each read at commit `5d2b0244`:

- `store.Citation` in `internal/store/store.go` has five strings: `Kind`, `Ref`, `Locator`, `Pin`
  and `Excerpt`. No server code reads `Pin`. It is only copied between shapes and folded into the
  idempotency fingerprint (`internal/server/idempotency.go`).
- `validateCitations` in `internal/server/tools.go` accepts the kinds `file`, `commit`, `url` and
  `repo`. It never parses a `url` ref.
- `verifyFileCitation` in `cmd/engram/spine_review_verify.go` returns `unverifiable` with the
  reason "citation kind %q is not independently verifiable" for every kind other than `file`.
- The outbound guard is on `main` in `internal/egress`, from `discovery-engram-fetch` (#1106). It
  holds `Shape` (parse, canonical form, `https`, port 443, no user information), `Allowlist` with
  `ParseAllowlist` and `Check` (exact canonical host), `Client.Get` on `github.com/doyensec/safeurl`
  (dial-time address block, 3 redirect hops with the same checks, bounded read, no credentials),
  the six failure classes, and `Extract` with `ClassOf` (media class and main-content hash).
- Only the fetch tool uses the guard today. `buildFetcher` in `internal/server/fetch.go` parses
  `ENGRAM_EGRESS_ALLOWED_HOSTS` and builds the client with the user agent `engram-fetch`.
  `fetchArgs` calls `Shape`, and `fetchSource` calls `Allowlist.Check` before `Get`. `Get` checks
  the allowlist again. `validateEgress` in `internal/config/fetch.go` parses the list at start.
  The call to `Check` in `fetchSource` goes through a struct field, and the CodeGraph caller index
  does not list it.
- `Client.Get` sends no conditional header. Under the requirement "A failed request names one
  failure class" of `outbound-guard`, a `304`, `404` or `410` answer ends as `http_error` and keeps
  its status. `Get` passes an `ETag` or a `Last-Modified` only when it is printable ASCII of at
  most 256 bytes, and returns `""` otherwise.
- `go.mod` declares `go 1.27.0` and already requires `safeurl`,
  `github.com/nationallibraryofnorway/whatwg-url` and `codeberg.org/readeck/go-readability/v2`.
- The worker role is on `main` from `server-worker-due-detection` (#1078). `internal/worker`
  holds `Job` (`Name`, `Interval`, `Flag`, `Run`). `run` in `internal/worker/worker.go` reads the
  flag of a job with `flags.ServerContext()` at the start of each run and counts a run as `ok`,
  `error` or `disabled`. `JobStore` in `internal/worker/jobstore.go` has one method,
  `SetServerFields`, and `limitedStore` checks each key against the allowlist of the job
  (`dueJobKey`). `TestJobStoreMethodSet` and `TestJobStoreAllowlist` pin both.
- `Store.SetServerFields` in `internal/store/due.go` writes with a filtered Qdrant `SetPayload`.
  The filter is the record id and a `store.Match`, which only constructors in `internal/store`
  build. `serverFieldKey` lists the keys that it accepts. `qdrant.NewValue` turns a Go `nil` into
  a null value, so the method can write a key as null.
- `workerJobs` in `cmd/engram/worker.go` builds the jobs from `ENGRAM_WORKER_JOBS`.
  `internal/config/worker.go` accepts the job name `due` only.
- `workerBackend` in `cmd/engram/worker.go` is `worker.DueStore` plus `HealthCheck`, and
  `workerJobs` takes `st worker.DueStore`. The command tests put `fakeWorkerStore`
  (`cmd/engram/worker_test.go`) behind the seam `workerNewStore`.
- `Config.Validate` in `internal/config/validate.go` has a cyclomatic complexity of 111 by
  `gocyclo`, the highest of any function outside the tests. Its newer sections are methods whose
  errors it appends: `validateEgress` and `validateFetch` (`internal/config/fetch.go`),
  `validateDue` (`internal/config/worker.go`) and `validateDiscovery`
  (`internal/config/discovery.go`). `engram serve` and `engram worker` both call `Validate`, and
  `engram worker` then calls `ValidateWorker`.
- `flags.WorkerDue` in `internal/flags/registry.go` is the only declared flag. Each declared flag
  has a row on docs-site `reference/flags.md`. docs-site `contributing/feature-flags.md` puts a
  rollout or kill switch in a flag, wiring and limits in `internal/config`, and an invariant in
  code.
- The research notes are on `main` from `discovery-research-notes` (#1093): the kinds `source`
  and `negative`, the `origin=external` mark that the server sets on a `source`, a `negative` and
  any record with a `url` citation, the fixed notice on each read of an external record, and
  `search_discovery` with `url`, a lookup by exact `url` citation across the readable discovery
  scopes. This change reads `category` and `citations`. It never writes `kind`, `origin` or
  `citations`, and it adds no field that those features read.
- `access_count` and `last_accessed_at` are the precedent for a server-set key on the read path.
  `Store.IncrementAccess` writes them with a targeted `SetPayload`, and the get path enqueues it
  on `usageQueue` (`internal/server/usagequeue.go`), a bounded, non-blocking, nil-safe worker
  pool.
- `server.Register` in `internal/server/tools.go` takes nine positional parameters, two of them
  `sqm *telemetry.SummaryQueueMetrics` and `uqm *telemetry.UsageQueueMetrics`, and then the
  variadic `opts ...RegisterOption`. `runServe` in `cmd/engram/serve.go` builds both metrics.
  `provision` there calls `Register` with them and with `registerOpts`. That list holds
  `WithFlags` (`internal/server/flagctx.go`) and, with a cookie key set, `WithConsentCookieKey`
  (`internal/server/tools.go`).
- `buildDepsFromEnv` in `internal/server/tools.go` builds and starts `summaryQueue` and
  `usageQueue` with the concrete `*store.Store`. `Register` applies each option after
  `buildDepsFromEnv` returns. The shutdown closure that `Register` returns drains both queues,
  and `serve.go` calls it once, after every server shut down. The only test in
  `internal/server` that calls `Register` covers a start failure, so no test there reaches the
  closure.
- The derived-state words come from two derivations that must agree: `memoryStateWords` in
  `cmd/engram/memory_state.go` and `memoryStateWords` with `STATE_WORD_ORDER` in
  `ui/src/lib/memorystate.ts`. `isPastState` dims `archived`, `superseded` and `expired`.
  `TestPropertyDerivedState` (`cmd/engram/memory_state_property_test.go`) and
  `ui/src/lib/memorystate.test.ts` hold each side.
- The compact recall view `recallView` (`internal/server/summary.go`) is a hand-written allow-list.
  `toRecallView` must copy a new field, or the field does not reach the view.
- `recall_gate_hidden` is computed in `internal/server/hiddencount.go` from the four hidden states.
- The CLAUDE.md memory contract says that every surface renders up to four words in the order
  `archived`, `superseded`, `expired`, `scheduled`. `reference/memory-record.md`, `guides/cli.md`
  and the `engram-console-conventions` skill say the same.

### Surfaces that render derived state

| Surface | Where | What changes |
|---|---|---|
| Go derivation for the CLI | `cmd/engram/memory_state.go` | Add `stale` in the fourth place |
| CLI rows and state cell | `cmd/engram/client_common.go`, `cmd/engram/client_get.go`, `cmd/engram/client_search_discovery.go` | Render the word, and the reason on `get` and `search-discovery` |
| Terminal console | `cmd/engram/tui_list.go`, `cmd/engram/tui_preview.go` | Render the word, no dim for `stale` |
| Web console derivation | `ui/src/lib/memorystate.ts` | Add `stale` to `RecordStateWord` and `STATE_WORD_ORDER` |
| Web console rows and detail | `ui/src/lib/components/ResultRow.svelte`, `ui/src/lib/components/MemoryRow.svelte`, `ui/src/lib/components/DetailPane.svelte`, `ui/src/lib/components/MemoryDetail.svelte` | Render the chip in `--warning`, and the reason in the State section |
| MCP result shapes | `internal/server/summary.go`, `store.Memory` in `internal/store/store.go` | Carry `stale_at` and `stale_reason` |
| Connect | `proto/engram/v1/engram.proto`, `internal/server/connectapi.go` | `Memory` and `Citation` gain output fields |
| Reference | `docs-site/src/content/docs/reference/memory-record.md` | Five words and the new order |
| Console skill | `.claude/skills/engram-console-conventions/SKILL.md` | Five words, the dim rule and the chip colour |
| Contract | `CLAUDE.md` | "up to five words" and the new order |

## Goals / Non-Goals

**Goals:**

- A server-owned record of each source check that a client cannot forge.
- One outbound path for client-supplied URLs. The fetch tool and the job share the admit check,
  the client constructor and the guard.
- No added latency on any read. A lookup only marks.
- An idempotent job. A second run on the same state sends no request and writes no key.

**Non-Goals:**

- A crawler, a sweep, or any check of a note that nobody looks up.
- A fetch of a citation kind other than `url`.
- A new collection, queue service or lock.
- `robots.txt` handling. design.md Not covered says why.
- A change to the rules of the outbound guard.

## Decisions

### D1: The typed pin is a server-owned record key, joined onto the citation on read

The server stores one key, `url_pins`, on the record. It is a list of objects, one for each
checked `url` citation, keyed by the canonical URL that `egress.Shape` returns. Each object holds
`ref`, `etag`, `last_modified`, `content_hash`, `media_class`, `fetched_at` and `checked_at`. On
read, the server joins each entry onto the matching citation as a read-only `url_pin`. The client
`pin` string keeps its meaning and stays unread.

- Alternative: write the typed pin inside the `citations` array. Rejected. A job then rewrites
  the client's citations with a read-modify-write, and `citations` is outside every job
  allowlist.
- Alternative: let the client send the validators and the hash. Rejected. The client cannot
  compute the server's main-content hash (D8), and a forged pin can hide a change. The record's
  `created_at` stands in for the client's fetch time on the first check (D6).

### D2: The stale mark is two record keys that only an owner write clears

`stale_at` is the check time in RFC 3339. `stale_reason` is one of `changed`, `gone` and
`unverified`. A later `304` or an equal hash never clears them. The note text still reflects
the old page, so only the owner can decide that the note is current again. An owner write that
sends `content` (`update_memory` with `content`, or `store_discovery` with an `id`) removes
`stale_at`, `stale_reason`, `url_pins` and `revalidate_requested_at`, even when the content is
equal to the stored content (clarify.md Q5). `updateMemory` passes `clearStale` to `Store.Update`,
true when the call sends `content`. `Store.Update` also serves a tags-only or queries-only
update, and it upserts the whole payload from the caller's snapshot. So its in-lock re-read copies
the five job keys (`url_pins`, `stale_at`, `stale_reason`, `revalidate_requested_at` and
`revalidated_at`) from the fresh record, as it copies the due marks, and a job write that lands
after the snapshot survives an update that sends no `content`. It also writes
`source_baseline_at`, the write time in epoch nanoseconds, which the next first check compares
against (D6) and which the job's write matches (D5). The
owner-write path writes `source_baseline_at`, so no job writes it. Removing the mark also drops
the result of a check that is in progress (D5).

- Alternative: a stale flag on each citation only. Rejected. The state words describe a record.
- Alternative: clear only when `contentChanged` is true. Rejected. An owner who checks the note
  against the source then cannot clear the mark without editing the text (clarify.md Q5).
- Alternative: clear the mark on the next `304`. Rejected. The `304` compares against the new
  pin, so it says nothing about the note text.

### D3: `stale` sits fourth and never dims

The order is by finality, as it is today: `archived`, `superseded`, `expired`, `stale`,
`scheduled`. A stale record is live, and its claim can be out of date. So it ranks above
`scheduled`, which only says that the record is early. `isPastState` does not change, so `stale`
never dims a row. The console chip uses `--warning`, the token for "needs attention".

- Alternative: `stale` first, as the loudest signal. Rejected. The order measures finality, and
  a stale note is less final than an archived one.
- Alternative: dim a stale row. Rejected. The owner direction says that `stale` flags and does
  not hide, and a muted row reads as "past".

### D4: The mark on use is a payload key, written off the read path

The serve role and the worker role are two roles of one binary. They share only Qdrant, and the
owner direction allows no new datastore. So the request for a check is a payload key,
`revalidate_requested_at`, in epoch seconds with an integer index.

After a lookup returns its results, the handler finds each result that needs a mark. Such a
result is a discovery with a `url` citation that `Allowlist.Admit` accepts (D7), whose check is
due (D6), and that has no `revalidate_requested_at`. The handler enqueues its id on a second
instance of the server's id queue: bounded, non-blocking and nil-safe. A full queue drops the id,
and a later lookup tries again.

The id queue is `usageQueue`, renamed to `idQueue`. It already takes its per-id write as a
function, so only its name and its metrics change. `UsageQueueMetrics` becomes `IDQueueMetrics`,
which takes the metric name prefix. The usage queue keeps the names `engram.usage_queue.*`, and
the mark queue uses `engram.revalidate_queue.*`. A queue worker writes the mark with
`Store.MarkRevalidation` in `internal/store/revalidate.go`. That method writes
`revalidate_requested_at` through `SetServerFields` with the match `RevalidateUnmarkedMatch()`, so
a mark that exists is never overwritten, even by two lookups at once. `internal/server` never
names `SetServerFields`: `TestServeRunsNoJob` in `cmd/engram/worker_serve_test.go` fails when a
file outside `internal/worker` and `internal/store` does. `IncrementAccess` wraps the usage write
the same way.

The mark queue is wired as the usage queue is, with one difference: its metrics arrive in an
option. `runServe` in `cmd/engram/serve.go` builds the `IDQueueMetrics` of the mark queue beside
`sqm` and `uqm`. `provision` appends a new option, `server.WithRevalidateQueueMetrics`, to
`registerOpts`. The option follows `WithFlags` in `internal/server/flagctx.go` and
`WithConsentCookieKey`. `Register` gains no positional parameter.

`buildDepsFromEnv` builds the mark queue with `buildRevalidateQueue`
(`internal/server/revalidate.go`), beside `buildUsageQueue`. The settings and the concrete
`*store.Store` are in scope there. It does not start the queue. `Register` applies its
options after `buildDepsFromEnv` returns, so `Register` starts the mark queue after the option
loop. The metrics are then in place before a queue worker runs. With no option, the queue runs
and counts nothing.

The shutdown closure that `Register` returns also drains the mark queue, after the summary queue
and the usage queue. `serve.go` already calls the closure once, after every server shut down, so
its shutdown path does not change. The body of the closure moves to a `deps` method,
`drainQueues`, so that `TestRevalidateQueueDrain` can call it on a `deps` value with no Qdrant.

The lookups are `searchDiscovery` (with a `query` and with a `url`) and `getMemory` in
`internal/server/tools.go`, which the MCP tools and the Connect `SearchDiscoveries` and
`GetMemory` share. The mark is a server-owned key, so a shared note found by another caller is
marked, as `access_count` is today.

The handler reads the flag `worker.revalidate` with `flags.ServerContext()`. While it resolves to
off, the handler enqueues nothing.

- Alternative: an in-process queue inside the worker. Rejected. The lookup runs on the serve
  role, and an in-process queue does not cross the process boundary.
- Alternative: a sweep over every note with a `url` citation. Rejected by the owner direction.
- Alternative: check inline in the lookup. Rejected. It adds a network round trip to a read.
- Alternative: a write with no match, as `IncrementAccess` does. Rejected. Two lookups at once
  then move the mark and break "An open mark is not written twice".
- Alternative: call `SetServerFields` from `internal/server` and widen `TestServeRunsNoJob` to
  allow it. Rejected. It weakens the proof that `engram serve` runs no job.
- Alternative: a new `revalidateQueue` that copies `usageQueue`. Rejected. It is a third copy of
  the shutdown code that `summaryQueue` and `usageQueue` already share, and copies drift.
- Alternative: pass the metrics of the mark queue as one more positional parameter of
  `Register`, beside `sqm` and `uqm`. Rejected. `Register` already takes nine positional
  parameters, and `RegisterOption` is the pattern for a dependency that `serve.go` supplies.

### D5: The job is a worker `Job` that writes through the job store

`workerJobs` registers `worker.Job{Name: "revalidate", Interval: ENGRAM_REVALIDATE_INTERVAL,
Flag: flags.WorkerRevalidate, Run: worker.RevalidateJob(...)}`. The runner already reads the
flag at the start of each run, skips an overlapping tick and counts each run.

The job reads through its own scan interface, `RevalidateScanner`, with
`Store.ListMarked(ctx, limit)`: up to `ENGRAM_REVALIDATE_BATCH` records that carry
`revalidate_requested_at`, oldest mark first. `RevalidateStore` joins `RevalidateScanner` and
`JobStore`, as `DueStore` joins `DueScanner` and `JobStore`, so one fake serves a test.
`JobStore` keeps its one method. `RevalidateJob` takes the clock as `now func() time.Time`, as
`DueJob` does. The job gets
`limitedStore` with `revalidateJobKey`, which allows `url_pins`, `stale_at`, `stale_reason`,
`revalidate_requested_at` and `revalidated_at`. `serverFieldKey` in `internal/store/due.go` gains
the same five keys.

`engram worker` opens one store for every job. `workerBackend` in `cmd/engram/worker.go` is
`worker.DueStore` plus `HealthCheck` today, and `workerJobs` takes `st worker.DueStore`. Both
widen to include `worker.RevalidateStore`. `*store.Store` gains `ListMarked`, so
`server.StoreFromEnv` still returns a `workerBackend`. `fakeWorkerStore` in
`cmd/engram/worker_test.go`, which the command tests put behind `workerNewStore`, gains
`ListMarked`.

For each record, the job admits each `url` citation with `Allowlist.Admit` (D7) and calls
`revalidate.Check` (D6) on it in turn. The job holds no check rule of its own: it scans, calls
`Check`, merges the outcomes and writes, as `DueJob` scans, calls `store.DueKindOf` and writes.
It then writes
`url_pins`, `revalidated_at`, any stale keys and `revalidate_requested_at: null` in one
`SetServerFields` call. The match is `store.RevalidateReadMatch(mark, baseline)`: the record
still carries the mark value and the `source_baseline_at` value that the job read, or no baseline
when it read none. An owner content write removes the mark and sets a new baseline (D2), so after
such a write the job's write lands on no record. The baseline carries the guard, because the mark
is a queue entry in epoch seconds: a lookup after the owner write can set a new mark with the
value of the old one. The baseline is in epoch nanoseconds, so two owner writes do not share it.
The scan reads the mark with an integer range filter,
which skips a null value, and every reader treats a null mark as absent. A run on a state with no
marks sends nothing and writes nothing.

- Alternative: check each citation inside `internal/worker`. Rejected. The outcome rules then
  test only through the job runner, and the worker package gains policy that `DueJob` keeps out.
- Alternative: add a `ClearServerFields` method to `JobStore`. Rejected. `TestJobStoreMethodSet`
  pins one method, and the null write does the same work.
- Alternative: match the mark alone, as the first implementation did. Rejected. An owner write
  and a new mark in the second of the read mark let the old result land on the new content.
- Alternative: store the mark in nanoseconds and keep it as the guard. Rejected. The mark is a
  queue entry that a lookup rewrites, and the guard belongs on the content that the result
  describes.
- Alternative: write with no match and accept a lost update, as the first plan did. Rejected.
  The match costs one filter condition and keeps old pins off new content.
- Alternative: an `ENGRAM_REVALIDATE` switch inside the job. Rejected. The worker role gives each
  job a name in `ENGRAM_WORKER_JOBS` and a flag.

### D6: Check outcomes

The job computes "due" with one function in `internal/revalidate`, which the lookup and the job
share:

- A citation with no pin is due.
- A pin with an `etag` or a `last_modified` is due after `ENGRAM_REVALIDATE_MAX_AGE` from
  `checked_at`.
- A pin with neither is due after the limit of its media class from `checked_at`. The limits are
  in `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS`.

| Answer | Pin | Stale |
|---|---|---|
| First check, `200` | Record all fields | `changed` only for a `Last-Modified` after the baseline instant |
| `http_error` with status `304` | Keep, move `checked_at` | No change |
| `200`, equal hash | New validators, move `checked_at` and `fetched_at` | No change |
| `200`, new hash | New validators and hash | `changed` |
| `http_error` with status `404` or `410` | Keep, move `checked_at` | `gone` |
| Any other failure class or status | Keep | `unverified` only when the last good check is older than the media-class limit: a pin's `checked_at` against the limit of its media class, with or without validators, or, for a citation with no pin, the baseline instant against the `other` limit |

`revalidate.Check` in `internal/revalidate/revalidate.go` applies this table to one citation.
It takes a `fetch.Provider`, the admitted target, the old pin, the time `now`, the limits and the
baseline instant. It calls `Fetch` with `WithValidators` from the old pin and returns the new pin
and the outcome: the row of the table and its stale reason, if any. The job merges the
outcomes of a record into one stale mark.

The baseline instant is `source_baseline_at`. A record without that key uses `created_at`. The
job counts each outcome and each failure class in a metric. It writes no failure class onto the
record.

### D7: One outbound path, shared with the fetch tool

The job reuses `internal/egress` and adds nothing to the guard rules. Three additions serve both
callers:

- `Allowlist.Admit(raw string, ports []int) (Target, error)` runs `Shape`, then `Check`.
  `fetchArgs` keeps `Shape` alone, so a disabled fetch still returns `enabled=false` before any
  allowlist check. `fetchSource` calls `Admit` after the `fetchEnabled` gate, in place of
  `Check`, with the same `field=url` hints. The lookup (D4) and the job call it for each `url` citation.
- `(*config.Config).EgressSettings() (config.EgressSettings, error)` in
  `internal/config/fetch.go` parses the allowlist, the timeout and the byte bound into one value,
  as `DueInterval` and `WorkerJobs` return parsed values. `buildFetcher` and `engram worker` call
  it and then `egress.New` with the user agent `engram-fetch` or `engram-revalidate`. The test
  seam stays at the call site: `egressSeam` swaps the allowlist and the options before
  `egress.New`, as it does today.
- `egress.WithValidators(etag, lastModified string)` is an option of `Client.Get` that sets
  `If-None-Match` and `If-Modified-Since`. With no option, `Get` sends the request it sends today.
  `fetch.Provider.Fetch` gains the same variadic options, and `fetch.Builtin` passes them to
  `Get`. A call with no option compiles and behaves as today.

Revalidation fetches through `fetch.Provider` (`internal/fetch/fetch.go`), the interface that the
fetch tool uses. Its `Page` already holds the status, the validators, the media class, the hash
and the fetch time, and a failure is an `*egress.Failure`. `fetch.Builtin` runs `Extract` and
takes a clock. The worker builds it with `fetch.NewBuiltin(egress.New(...), now)`.

The three `ENGRAM_EGRESS_*` keys are shared. One allowlist grants a host to the fetch tool and to
revalidation. Both features are off by default.

- Alternative: a guard of its own in `internal/revalidate`, as the first plan had. Rejected. It
  duplicates `internal/egress`, which #1106 built for both features.
- Alternative: copy the `Shape` and `Check` sequence into the job. Rejected. Two copies of the
  admit rule can drift.
- Alternative: a new `Getter` interface over `Client.Get` in `internal/revalidate`. Rejected. It
  duplicates `fetch.Provider`, and `Check` then runs `Extract` itself, a second home for the hash
  rule.
- Alternative: a client constructor `(*config.Config).EgressClient`. Rejected. No `Config`
  method builds a client today, and with it the test seam must replace the allowlist that the
  constructor returns.
- Alternative: a separate `ENGRAM_REVALIDATE_ALLOWED_HOSTS`. Rejected for now. No one asked
  for a smaller list, and a subset key can come later with no change to the stored keys.

### D8: Canonical URLs and the main-content hash

The canonical URL is `Target.URL` from `egress.Shape`. It keys `url_pins` and is the URL that the
job requests. The media class and the content hash are `egress.Extract` on the answer, run by
`fetch.Builtin` and read from `fetch.Page`. They are the rules
of the requirement "The main text and its hash" of `outbound-guard`. An `ETag` or a
`Last-Modified` that `Get` drops as too long or not printable reads as absent, so the pin falls
under the limit by media class.

- Alternative: hash the raw HTML. Rejected. Ads, dates and session tokens change on each fetch,
  so most pages read as changed on each check.

### D9: Settings and the flag

| Setting | Default | Validation | Helm value | Kind |
|---|---|---|---|---|
| flag `worker.revalidate` | `off` | declared in `internal/flags/registry.go` | `memory.flags` | Rollout and kill switch |
| `ENGRAM_WORKER_JOBS` | `due` in the chart | gains the name `revalidate` | `memory.worker.jobs` | Wiring |
| `ENGRAM_EGRESS_ALLOWED_HOSTS` | empty | unchanged. Must not be empty while `ENGRAM_WORKER_JOBS` names `revalidate` | `memory.egress.allowedHosts` | Wiring |
| `ENGRAM_EGRESS_TIMEOUT` | `10s` | unchanged | `memory.egress.timeout` | Limit |
| `ENGRAM_EGRESS_MAX_BYTES` | `2097152` | unchanged | `memory.egress.maxBytes` | Limit |
| `ENGRAM_REVALIDATE_INTERVAL` | `1m` | duration from `10s` to `1h` | `memory.worker.revalidateInterval` | Limit |
| `ENGRAM_REVALIDATE_MAX_AGE` | `24h` | duration from `1h` to `720h` | `memory.revalidate.maxAge` | Limit |
| `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` | `html=168h,pdf=2160h,text=720h,other=720h` | the four classes only, each a duration from `1h` to `8760h`. A missing class keeps its default | `memory.revalidate.noValidatorLimits` | Limit |
| `ENGRAM_REVALIDATE_BATCH` | `20` | integer from `1` to `200` | `memory.worker.revalidateBatch` | Limit |

The Kind column applies the table of `contributing/feature-flags.md`. The job limit, which keys
a job can write, is an invariant and stays in code (`revalidateJobKey`).

`ENGRAM_REVALIDATE_INTERVAL` is the tick of the job, as `ENGRAM_DUE_INTERVAL` is for the due job.
`ENGRAM_REVALIDATE_MAX_AGE` is how old a check with validators must be before it is due again.
Both roles check every revalidation key, because the serve role computes "due" too. The
`maxAge` and `noValidatorLimits` values render in the shared container environment, and the
`worker.*` values render only in the worker Deployment.

All keys load through `internal/config` (koanf, env first, `--flag` override), with rows in
`internal/config/registry.go`. The checks of the four `ENGRAM_REVALIDATE_*` keys go in one
section method, `validateRevalidate()`, in `internal/config/revalidate.go` (new). `Validate` in
`internal/config/validate.go` appends its errors, as it appends the errors of `validateEgress`,
`validateFetch`, `validateDue` and `validateDiscovery`. `Validate` gains that one line and no
inline check. The job name and the allowlist rule go in `internal/config/worker.go`, which only
`engram worker` checks.

Both roles read `worker.revalidate` with `flags.ServerContext()`.

- Alternative: keep an `ENGRAM_REVALIDATE` boolean. Rejected. It is a rollout switch, so the
  table puts it in a flag, and `worker.due` set the pattern.
- Alternative: evaluate the flag in the lookup with the caller's owner, client and scope.
  Rejected. The worker evaluates with `ServerContext`, so a mark that a targeted rule allowed
  then waits for a job that the default turns off.
- Alternative: keep the old name `ENGRAM_REVALIDATE_INTERVAL` for the age of a check. Rejected.
  `ENGRAM_DUE_INTERVAL` names the tick of a job, and two meanings of "interval" in one worker
  confuse an operator.
- Alternative: write the checks of the four keys inline in `Validate`. Rejected. `Validate` is
  the most complex function outside the tests, and each newer section is already a method.

### D10: Lanes

- MCP: no input schema changes. The full record and `recallView` gain `stale_at` and
  `stale_reason`. A `url` citation in the full record gains `url_pin`. `search_discovery` (with a
  `query` and with a `url`) and `get_memory` mark notes (D4).
- Connect: `Memory` gains `stale_at` (Timestamp) and `stale_reason` (string). `Citation` gains
  `UrlPin url_pin`, a new message with the D1 fields. All take the next free field numbers at
  the start of the work. `GetMemory` and `SearchDiscoveries` mark notes, through the same core.
- CLI: no new verb or flag. The client verbs and the terminal console render the word and the
  reason from the Connect fields. `engram worker` accepts the `revalidate` job.
- Console: renders the word, the chip and the reason. No new action. A refresh stays an explicit
  owner write.
- Deliberately unchanged: `engram spine-review verify` keeps `url` as `unverifiable`, because it
  is a client tool that checks a working tree. A follow-up can read `url_pin` there.

### D11: No `internal/migrate` step

Every new key is absent-safe. An absent `url_pins` means "never checked". An absent `stale_at`
means "not stale". An absent or null `revalidate_requested_at` means "not marked". No record needs
a backfill to behave correctly, so no step is due. This matches the CLAUDE.md rule that the
registry covers version-driven payload evolution only, and the precedent of `access_count`,
which arrived without a step. `schema_version` keeps its current value.

- Alternative: a no-op step that bumps the version. Rejected. It forces an operator sweep that
  changes nothing.

### D12: Test kinds

| Requirement | Test kind |
|---|---|
| Revalidation is off until the operator turns it on | scenario, `internal/server` and `internal/worker`, with a fetcher that counts calls |
| Bad revalidation settings stop the start | scenario, `internal/config` and `cmd/engram` |
| The revalidation job needs an allowlist | scenario, `internal/config` and `cmd/engram` |
| Only allowlisted https sources are fetched | scenario, plus `FuzzEgressTarget` extended to `Admit` |
| A failed check is not a change | scenario, `httptest` server behind the `egress.Options` test seam |
| A lookup marks a due note for revalidation | scenario, one subtest per derived state and caller |
| The worker job revalidates each marked note | scenario, plus `TestModelRevalidateJob` |
| A 304 keeps the pin | scenario |
| A changed source marks the note stale | scenario, plus `TestModelRevalidateJob` |
| The first fetch sets the baseline | scenario |
| A source with no validators has a time limit by media class | scenario, plus `TestPropertyRevalidateDue` |
| A source that keeps failing becomes stale after its limit | scenario |
| A worker job never changes what a note says | `TestModelRevalidateJob` |
| An explicit owner write clears the stale state | scenario, plus `TestModelRevalidateJob` |
| The worker runs only the jobs that the operator enables | scenario, `internal/config` and `cmd/engram` |
| A named job runs only while its flag is on | scenario, `internal/worker` |
| A job writes only server-owned fields | `TestJobStoreAllowlist` extended, plus `TestModelRevalidateJob` |
| Five derived states in one canonical order | `TestPropertyDerivedState` in Go and a fast-check property in `ui/src/lib/memorystate.test.ts` |
| Stale never hides a record from recall | `TestModelStaleRecall`, plus scenarios per derived state and caller |
| Stale never dims a record | scenario in Go for `tui_list.go` and a browser test for `ResultRow.svelte` |
| Record shapes carry the stale fields | scenario on MCP and Connect |
| Rows and detail show derived state in canonical order | scenario, `cmd/engram` TUI tests |
| Client verbs show the stale state | scenario, `cmd/engram` client tests |

The scenarios of the outcome requirements (a 304, a changed source, a failed check, the
baseline and `unverified`) run in `internal/revalidate` against `Check`, with a scripted
`fetch.Provider`. The failed-check scenarios use `fetch.Builtin` over a real `egress.Client`
behind the test seam. The job scenarios run
in `internal/worker`.

The model for `TestModelRevalidateJob` is an in-memory map from record id to its content keys,
its five job keys and `source_baseline_at`. A scripted source returns a drawn answer for each
URL. The operations are store, lookup, owner update with content, owner update with tags,
supersede, a source change, a job read and a job write. The job read and the job write are two
operations, so an owner write can fall between them. After each operation the property compares
the store with the model. It also holds that the content keys equal the model's content keys
exactly.

The model for `TestModelStaleRecall` is the recall model of `internal/server/model_recallhidden_test.go`
with a stale flag added. The property holds that each recall result and each hidden count is
the same with the stale flag set as with it unset.

## Risks / Trade-offs

- [The readability hash can change on pages whose layout changes and whose text does not.] →
  Measurement to take before shipping: check 50 allowlisted documentation pages twice, 24 hours
  apart, and record the count of hash changes with no text change. Record it on #1094.
- [One allowlist grants a host to both the fetch tool and revalidation.] → Both are off by
  default, and revalidation sends only a conditional GET for a page that a note already cites.
  A smaller list for revalidation stays possible (D7).
- [A refactor of the fetch tool and the usage queue rides in this change.] → `Admit`,
  `EgressSettings` and `idQueue` keep the behaviour and the usage metric names. The fetch tests
  and the usage queue tests run with no change other than the type name, as the check.
- [An allowlisted host can serve content that changes each request.] → The note goes stale on
  each check. The operator removes the host from the allowlist.
- [Outbound requests leak which pages the notes cite to the source hosts.] → Off by default, and
  an allowlist that names each host. The docs state this.
- [A lookup with the flag on and no worker running leaves marks that nobody clears.] → A mark is
  one integer key and changes no read. The docs tell the operator to turn on the job and the flag
  together.

## Requirement map

| Requirement | Decision |
|---|---|
| Revalidation is off until the operator turns it on | D4, D5, D9 |
| Bad revalidation settings stop the start | D9 |
| The revalidation job needs an allowlist | D7, D9 |
| Only allowlisted https sources are fetched | D7, D8 |
| A failed check is not a change | D6, D7 |
| A lookup marks a due note for revalidation | D4, D6 |
| The worker job revalidates each marked note | D5, D7 |
| A 304 keeps the pin | D1, D6 |
| A changed source marks the note stale | D2, D6, D8 |
| The first fetch sets the baseline | D2, D6 |
| A source with no validators has a time limit by media class | D6, D8, D9 |
| A source that keeps failing becomes stale after its limit | D6 |
| A worker job never changes what a note says | D1, D5 |
| An explicit owner write clears the stale state | D2, D5 |
| The worker runs only the jobs that the operator enables | D5, D9 |
| A named job runs only while its flag is on | D5, D9 |
| A job writes only server-owned fields | D5 |
| Five derived states in one canonical order | D3 |
| Stale never hides a record from recall | D3 |
| Stale never dims a record | D3 |
| Record shapes carry the stale fields | D10 |
| Rows and detail show derived state in canonical order | D3, D10 |
| Client verbs show the stale state | D10 |

## Reuse

- The admit check and the conditional option extend `internal/egress/target.go` and
  `internal/egress/egress.go`. The fetch tool in `internal/server/fetch.go` moves to them.
- The settings getter `EgressSettings` goes in `internal/config/fetch.go`, beside
  `validateEgress`, on the pattern of `DueInterval` in `internal/config/worker.go`.
- The mark queue reuses `usageQueue` in `internal/server/usagequeue.go`, renamed to `idQueue` in
  `internal/server/idqueue.go`. `UsageQueueMetrics` in `internal/telemetry/metrics.go` becomes
  `IDQueueMetrics`. The lookup wiring is `internal/server/revalidate.go` (new). Its per-id write is
  `Store.MarkRevalidation`, on the pattern of `IncrementAccess`, so `internal/server` never names
  `SetServerFields`.
- The mark queue is built in `buildDepsFromEnv` in `internal/server/tools.go`, on the pattern of
  `buildUsageQueue`. Its metrics come from `cmd/engram/serve.go` through the option
  `WithRevalidateQueueMetrics`, on the pattern of `WithFlags` in `internal/server/flagctx.go`.
  `Register` in `internal/server/tools.go` starts the queue, and its shutdown closure drains it.
- The job follows `internal/worker/due.go`. The new job is `internal/worker/revalidate.go` (new),
  and its allowlist `revalidateJobKey` goes in `internal/worker/jobstore.go` beside `dueJobKey`.
- The job writes through `Store.SetServerFields` in `internal/store/due.go`. `ListMarked`,
  `MarkRevalidation` and the two match constructors are in `internal/store/revalidate.go` (new), on the pattern of
  `ScanDueUnnoticed` and `DueUnnoticedMatch`.
- The due function and `Check`, which applies the outcome table, are in
  `internal/revalidate/revalidate.go` (new). It imports `internal/egress` and `internal/store`,
  and `internal/store` imports neither it nor `internal/egress`.
- The job registers in `workerJobs` in `cmd/engram/worker.go`, where `workerBackend` and the
  `st` parameter of `workerJobs` widen to include `worker.RevalidateStore`. `fakeWorkerStore` in
  `cmd/engram/worker_test.go` gains `ListMarked`. The job name joins `internal/config/worker.go`.
- The flag follows `WorkerDue` in `internal/flags/registry.go`, with a row on
  `docs-site/src/content/docs/reference/flags.md`.
- The integer index for `revalidate_requested_at` follows the `not_before` index in
  `ensureIndexes` in `internal/store/store.go`.
- The new keys follow `internal/config/registry.go`. Their checks go in `validateRevalidate()` in
  `internal/config/revalidate.go` (new), on the pattern of `validateDue` in
  `internal/config/worker.go`, with one append in `Validate` in `internal/config/validate.go`.
  The chart values go in `charts/engram/values.yaml`, and the env renders in
  `charts/engram/templates/_helpers.tpl`.
- The state words extend `cmd/engram/memory_state.go` and `ui/src/lib/memorystate.ts`.
- The compact view extends `internal/server/summary.go`. The Connect mapping extends
  `internal/server/connectapi.go` and `proto/engram/v1/engram.proto`.
- The hidden counts stay in `internal/server/hiddencount.go`, unchanged.
- The job metrics go beside `WorkerMetrics` in `internal/telemetry/metrics.go`.

## Invariants

- I1: The revalidation job writes no key outside `url_pins`, `stale_at`, `stale_reason`, `revalidate_requested_at` and `revalidated_at`. Enforced: `internal/worker/jobstore.go`. Test: `TestJobStoreAllowlist` and `TestModelRevalidateJob`.
- I2: For any caller and any set of records, recall results and hidden counts are the same whether or not a record carries `stale_at`. Enforced: `internal/store/store.go`. Test: `TestModelStaleRecall`.
- I3: While `worker.revalidate` resolves to off, the server makes no outbound request for a citation and writes no revalidation key. Enforced: `internal/worker/worker.go` and `internal/server/revalidate.go`. Test: `TestRevalidateDisabled`.
- I4: On each hop, a URL that the server dials for a check is `https` on port 443, has no user information, and has an allowlisted canonical host. Enforced: `internal/egress/target.go`. Test: `FuzzEgressTarget`.
- I5: The Go and the TypeScript derivations return the same words in the same order for any record. Enforced: `cmd/engram/memory_state.go`. Test: `TestPropertyDerivedState`.
- I6: Only an owner write with `content` removes `stale_at`. Enforced: `internal/store/store.go`. Test: `TestModelRevalidateJob`.
- I7: A job write lands only on a record that still carries the mark that the job read. Enforced: `internal/store/revalidate.go`. Test: `TestModelRevalidateJob`.

## Not covered

- A note that nobody looks up is never checked. This is the owner's choice of on-use checks.
- A page whose text changes and whose main content the extractor misses. The hash then shows no
  change. The measurement in Risks sizes this.
- `robots.txt`. The server sends one request for a page that a user cited and a lookup asked
  for. It does not crawl. The allowlist is the operator's consent for each host.
- A source behind a login. The guard sends no credentials, so such a check fails as `http_error`
  and, after its limit, the note reads `unverified`.
- A rollout of revalidation to some owners only. Both roles read the flag with `ServerContext`
  (D9).
- Patterns on the allowlist (#1158) and a configuration file (#1159).
- A record with more than one allowlisted `url` citation gets one stale mark for the record. The
  per-citation `url_pin` shows which source changed.

## Migration Plan

No data migration (D11). Deploy with `worker.revalidate` off. To turn the job on, set
`memory.egress.allowedHosts`, add `revalidate` to `memory.worker.jobs`, set
`memory.worker.enabled`, and turn `worker.revalidate` on in `memory.flags`. To roll back, turn
`worker.revalidate` off. Marks and pins stay on the records and do nothing. A stale mark stays
visible until an owner write clears it.

## Open Questions

These are open questions from the owner's list. They do not change the specs, the approach or the
task list, because each one changes a name or a value only.

- The names of the new keys and values: `url_pin`, `url_pins`, `stale_at`, `stale_reason`, the
  reasons `changed`, `gone` and `unverified`, the word `stale`, and the flag `worker.revalidate`.
- The source types of the time limit. This design uses the media class of the answer. A class by
  host, set by the operator, is the other choice.
- The default limits by media class in D9.
