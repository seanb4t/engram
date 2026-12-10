# Proposal

## Why

A research note in discovery says what an external page says. The page can change after the note
is stored, and nothing tells the agent. `engram spine-review verify` marks every `url` citation
`unverifiable`, because it checks only `file` citations against a working tree. The server can
reach a URL, so URL revalidation is the one check that the server can do alone. Today the `pin` of
a citation is an opaque string that the client writes and the server never reads.

This change comes from #1094.

## What Changes

- A `url` citation gains a typed pin that the server writes: the `ETag`, the `Last-Modified`
  value, a hash of the main content, the media class, the fetch time and the check time. The
  opaque client `pin` stays as it is.
- `stale` becomes a fifth derived state. A server-set `stale_at` and `stale_reason` mark the
  record. The record stays in recall, it is not dimmed, and the recall gate never counts it as
  hidden. The canonical order becomes `archived`, `superseded`, `expired`, `stale`, `scheduled`.
- Revalidation runs on use, not by sweep. When a discovery lookup returns a note with a `url`
  citation whose last check is old, the server marks the note for one check. A lookup never
  waits for the check.
- A new worker job, `revalidate`, revalidates each marked note with a conditional GET. A `304`
  keeps the pin. A changed main-content hash, or a `404` or `410`, marks the note stale.
- A source that sends no `ETag` and no `Last-Modified` gets a time limit by its media class. The
  server checks it again only after that limit, with a full GET and a hash compare. A source that
  has had no successful check for longer than the limit becomes stale with reason `unverified`.
- Revalidation is off by default. It runs only while the flag `worker.revalidate` is on and
  `ENGRAM_WORKER_JOBS` names `revalidate`, the pattern of the due job. The server fetches only
  `https` URLs on the egress allowlist, `ENGRAM_EGRESS_ALLOWED_HOSTS`, that the fetch tool uses.
- Every fetch goes through the outbound guard that the fetch tool uses. The guard gains a
  conditional request. The fetch tool and the job share one admit check and one client
  constructor, so the URL rules live in one place.
- A stale mark clears only on an explicit owner write: `update_memory` with new `content`, or
  `store_discovery` with an `id` that replaces the note in place. A superseding note starts with
  no stale mark.

The limit that applies to every worker job applies here. A job writes only the server-owned keys
of its own allowlist. A job never changes content, and it never creates, supersedes, archives,
restores or deletes a record.

Out of scope:

- Refreshing a stale note. The server shows the stale state and leaves the refresh to an explicit
  call by the agent or the user.
- A sweep that checks notes that nobody looks up.
- Revalidation of `file`, `commit` and `repo` citations. `engram spine-review verify` keeps its
  current behaviour.
- Proposals filed by this job, and a review queue entry for a stale note. The sibling change
  `review-queue` (#1083) owns proposals.
- Push of a stale event to a client (#1089).
- Patterns on the egress allowlist (#1158) and configuration from a file (#1159).
- A host list for revalidation apart from the egress allowlist.

## Capabilities

### New Capabilities

- `source-revalidation`: how the server revalidates the external source of a note. It covers the
  typed `url` pin, the mark on use, the worker job and its outcomes, the time limit for a source
  with no validators, the switch, and the settings.
- `derived-state`: the vocabulary of derived states that every surface shows for a record, their
  canonical order, which states the recall gate hides, which states dim a record, and how `stale`
  joins the four existing words.

### Modified Capabilities

- `worker-role`: `revalidate` becomes an accepted job name with its flag `worker.revalidate`, and
  the job limit names the key allowlist of the revalidation job.
- `terminal-console`: the requirement "Rows and detail show derived state in canonical order"
  gains `stale` in the fourth place.
- `cli-memory-verbs`: a new requirement makes `engram search-discovery` and `engram get` show the
  `stale` word and the stale reason.

The `outbound-guard` capability does not change. Its rules already cover a request of this job.

## Impact

- MCP tool schemas: input schemas deliberately unchanged. Output shapes gain fields
  (compatibility decision, additive): the full record gains `stale_at`, `stale_reason` and a
  `url_pin` object on each checked `url` citation. The compact recall view gains `stale_at` and
  `stale_reason`.
- Connect proto (compatibility decision, additive): `Memory` gains `stale_at` and `stale_reason`.
  `Citation` gains a `UrlPin url_pin` output field. All take new field numbers. No request message
  changes, and no RPC is added.
- Error hint codes: no new codes. No tool gains a new rejected input.
- `ENGRAM_` configuration keys (compatibility decision): four new keys under
  `ENGRAM_REVALIDATE_*`, and `ENGRAM_WORKER_JOBS` accepts `revalidate`. The job reuses the three
  `ENGRAM_EGRESS_*` keys. design.md D9 lists them.
- Feature flags: one new flag, `worker.revalidate`, default off, with a row on docs-site
  `reference/flags.md`.
- Stored payload keys (compatibility decision, additive): `url_pins`, `stale_at`, `stale_reason`,
  `revalidate_requested_at`, `revalidated_at` and `source_baseline_at`. An absent key reads as
  "never checked" and "not stale", so no record needs a backfill and the change adds no
  `internal/migrate` step.
- Outbound code: `internal/egress` gains the shared admit check and the conditional request, and
  the fetch tool moves to them with no change of behaviour.
- CLI: affected. `engram search-discovery`, `engram get`, `engram list` and the terminal console
  show the `stale` word. `engram worker` accepts the `revalidate` job. No new verb and no new
  flag.
- Console (`ui/`): affected. `memorystate.ts` gains `stale` in its word order, with a chip in
  `--warning`. A stale record is not dimmed. The detail pane shows the stale reason.
- Helm chart: affected. New values under `memory.revalidate` and `memory.worker`, and
  `memory.worker.jobs` accepts `revalidate`.
- docs-site: affected. `reference/memory-record.md`, `reference/tools.md`, `reference/flags.md`,
  `guides/configure.md` and `guides/cli.md`.
- engram skill: affected. `discovering` gains what a stale note means and how to refresh it.
  `curating-memory` gains the fifth state word.
- Project skill: `engram-console-conventions` changes its state-word section.
- CLAUDE.md: the memory contract changes "up to four words" to "up to five words" and names the
  new order, and its worker paragraph names the `revalidate` job and its flag.
- Dependencies: none. The guard, the URL canonicalizer and the main-content extractor are on
  `main` from `discovery-engram-fetch` (#1106).
- Sibling changes: `discovery-research-notes` (#1093) and `server-worker-due-detection` (#1078)
  are on `main`. This change builds on both.
