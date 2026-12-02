# Proposal

## Why

Today a client sees a scheduled record only at its next read. Nothing on the server runs at the
moment that a record becomes due, and nothing tells the owner about a due record in another
scope. Use of `schedule_memory` grows each month, and handoffs are scheduled records that expire.
The store audit of 2026-12-01 found 125 expired handoff records that nobody handled. A due record
also has no acknowledge state, so each new session shows the same record again.

This change comes from #1078.

## What Changes

- A worker role of the same `engram` binary: `engram worker`. It runs background jobs on a fixed
  interval. It is one replica with idempotent jobs, no leader election and no new datastore. It
  runs a job only if `ENGRAM_WORKER_JOBS` names the job and the feature flag of the job is on.
  `engram serve` never runs a job.
- A feature flag `worker.due` in `internal/flags`. It is the rollout switch and the kill switch of
  the due job. Its default is off. The worker reads it at the start of each run, so a remote flag
  provider can stop the job without a restart.
- One limit for every job, stated as a requirement: a job can set server-owned fields and can
  file proposals. A job never changes content, and it never supersedes, archives or deletes a
  record. The limit is a design invariant. It lives in code, and no setting and no flag can widen
  it.
- A due state for the owner's windowed records. Three events make a record due: its
  `not_before` passes, its `not_after` comes near, or its `not_after` passes. Handoffs are scheduled records
  tagged `handoff`, so an expiring handoff becomes due.
- The first job, due detection. It notices each record that becomes due and stamps two
  server-owned fields on it: the due kind that it noticed and the time that it noticed it.
- A `due` read across the caller's scopes: the MCP tool `list_due`, the Connect RPC `ListDue` and
  the CLI verb `engram due`.
- Owner verbs for a due record: acknowledge, snooze and done. They are the MCP tool `mark_due`,
  the Connect RPC `MarkDue` and the CLI verbs `engram due ack`, `engram due snooze` and
  `engram due done`. Snooze moves the reveal time (`not_before`).
- One line in `engram prime` that counts the due records in scopes other than the primer's
  scopes.
- The Helm chart gains an opt-in worker Deployment.

Out of scope:

- Push delivery of events (#1089). The poll-only `memory.revealed` event of the change
  `mcp-events-memory-revealed` stays as that change plans it.
- URL revalidation (#1094). It is the second worker job and depends on this change.
- Pushiness levels on scheduled records (#1091).
- A store for proposals. Due detection files no proposal. The `review-queue` change (#1083)
  owns how a proposal is kept.
- Any automatic prune, archive or delete of a due or expired record. `prune-expired` stays an
  operator verb.
- The console (`ui/`) and the terminal console. A due view there is later work.

## Capabilities

### New Capabilities

- `worker-role`: the `engram worker` process, the job limit, how jobs are scheduled and
  enabled, the worker health routes and the chart Deployment.
- `due-records`: when a record is due, the due detection job, the `due` read, and the
  acknowledge, snooze and done verbs on the MCP and Connect lanes.

### Modified Capabilities

- `cli-memory-verbs`: adds the `engram due` verbs.
- `session-primer`: the primer gains one line for due records in other scopes, and a server that
  does not offer the due read does not fail the primer.

## Impact

- MCP tool schemas (compatibility decision): two new tools, `list_due` and `mark_due`. No
  existing input schema changes.
- Connect proto (compatibility decision): two new RPCs, `ListDue` and `MarkDue`, with new
  messages. `MarkDue` is a CSRF-gated write. No existing message changes.
- CLI: affected. New verbs `engram worker`, `engram due`, `engram due ack`, `engram due snooze`
  and `engram due done`. `engram prime` gains one line.
- Error hint codes: no new code. Rejections reuse `required`, `conditional_required`,
  `not_applicable`, `enum`, `format`, `ordering` and `out_of_range`.
- `ENGRAM_` configuration keys (compatibility decision): new `ENGRAM_WORKER_JOBS`,
  `ENGRAM_WORKER_LISTEN_ADDR`, `ENGRAM_DUE_INTERVAL` and `ENGRAM_DUE_EXPIRY_LEAD`. They are wiring
  and limits, so they stay in the configuration registry (design D16).
- Feature flags (compatibility decision): one new flag, `worker.due`, with a row on docs-site
  `reference/flags.md`. It is the first declared flag. It owns no design invariant (design D16).
- Stored payload keys (compatibility decision): five new optional keys, `due_noticed_kind`,
  `due_noticed_at`, `due_ack_kind`, `due_ack_at` and `due_done_at`, plus three payload indexes.
  Each key reads as unset by absence, as `archived_at` does. No `internal/migrate` step, and
  `schema_version` does not move. Snooze rewrites the existing `not_before` key in place.
- Recall: deliberately unchanged. Due is not a derived state. Acknowledge and done hide nothing
  from `search_memory` or `list_memory`. Snooze hides a record from recall until the new
  `not_before`, as any pending window does.
- Console (`ui/`): deliberately unchanged.
- Helm chart: affected. New `memory.worker.*` values and a worker Deployment that renders only
  when `memory.worker.enabled` is true, plus `memory.dueExpiryLead`.
- docs-site: affected. The tools reference, the memory-record reference, the configure guide, the
  CLI guide and the deploy guide.
- engram skill: affected. `curating-memory` gains a section on due records and the three verbs.
- CLAUDE.md memory contract: affected. It names the two tools and the worker limit.
- Dependency (compatibility decision): `github.com/go-co-op/gocron/v2` for the job scheduler
  (design D2).
- Sibling changes: this change needs no other change first. It builds on the feature flags of
  #1125, which are on `main`. `discovery-source-revalidation`
  (#1094) needs this change first. The change `mcp-events-memory-revealed` plans a shared
  `recallGateConditions` helper. Whichever change lands first extracts it (design D9).
