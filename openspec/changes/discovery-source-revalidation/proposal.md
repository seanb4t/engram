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
- A worker job on the worker role revalidates each marked note with a conditional GET. A `304`
  keeps the pin. A changed main-content hash, or a `404` or `410`, marks the note stale.
- A source that sends no `ETag` and no `Last-Modified` gets a time limit by its media class. The
  server checks it again only after that limit, with a full GET and a hash compare. A source that
  has had no successful check for longer than the limit becomes stale with reason `unverified`.
- Revalidation is off by default. When an operator turns it on, the server fetches only `https`
  URLs on an exact-host egress allowlist.
- Every fetch goes through an outbound guard. The guard blocks private, loopback, link-local and
  other special-purpose address ranges at dial time. It also bounds the response size, the time
  and the redirects, and it never sends credentials. This is the first server fetch of a URL
  that a client supplied.
- A stale mark clears only on an explicit owner write: `update_memory` with new `content`, or
  `store_discovery` with an `id` that replaces the note in place. A superseding note starts with
  no stale mark.

The limit that applies to every worker job applies here. A job can set server-owned fields and
can file proposals. A job never changes content, and it never supersedes, archives or deletes a
record. This job sets server-owned fields only, and it files no proposals.

Out of scope:

- The worker role, its job runner and its tick. The sibling change `server-worker-due-detection`
  (#1078) adds them.
- The research note kinds, the `queries` field, the `origin` field and the lookup by exact URL.
  The sibling change `discovery-research-notes` (#1093) adds them.
- Refreshing a stale note. The server shows the stale state and leaves the refresh to an explicit
  call by the agent or the user.
- A sweep that checks notes that nobody looks up.
- Revalidation of `file`, `commit` and `repo` citations. `engram spine-review verify` keeps its
  current behaviour.
- Proposals filed by this job, and a review queue entry for a stale note. The sibling change
  `review-queue` (#1083) owns proposals.
- Push of a stale event to a client (#1089).

## Capabilities

### New Capabilities

- `source-revalidation`: how the server revalidates the external source of a note. It covers the
  typed `url` pin, the mark on use, the worker job and its outcomes. It also covers the time limit
  for a source with no validators, the operator switch, the egress allowlist and the guard.
- `derived-state`: the vocabulary of derived states that every surface shows for a record, their
  canonical order, which states the recall gate hides, which states dim a record, and how `stale`
  joins the four existing words.

### Modified Capabilities

- `terminal-console`: the requirement "Rows and detail show derived state in canonical order"
  gains `stale` in the fourth place.
- `cli-memory-verbs`: a new requirement makes `engram search-discovery` and `engram get` show the
  `stale` word and the stale reason.

## Impact

- MCP tool schemas: input schemas deliberately unchanged. Output shapes gain fields
  (compatibility decision, additive): the full record gains `stale_at`, `stale_reason` and a
  `url_pin` object on each checked `url` citation. The compact recall view gains `stale_at` and
  `stale_reason`.
- Connect proto (compatibility decision, additive): `Memory` gains `stale_at` and `stale_reason`.
  `Citation` gains a `UrlPin url_pin` output field. All take new field numbers. No request message
  changes, and no RPC is added.
- Error hint codes: no new codes. No tool gains a new rejected input.
- `ENGRAM_` configuration keys (compatibility decision): seven new keys under
  `ENGRAM_REVALIDATE_*`. design.md D9 lists them.
- Stored payload keys (compatibility decision, additive): `url_pins`, `stale_at`, `stale_reason`,
  `revalidate_requested_at`, `revalidated_at` and `source_baseline_at`. An absent key reads as "never checked" and "not
  stale", so no record needs a backfill and the change adds no `internal/migrate` step.
- CLI: affected. `engram search-discovery`, `engram get`, `engram list` and the terminal console
  show the `stale` word. No new verb and no new flag.
- Console (`ui/`): affected. `memorystate.ts` gains `stale` in its word order, with a chip in
  `--warning`. A stale record is not dimmed. The detail pane shows the stale reason.
- Helm chart: affected. New values under `memory.revalidate`.
- docs-site: affected. `reference/memory-record.md`, `reference/tools.md`, `guides/configure.md`
  and `guides/cli.md`.
- engram skill: affected. `discovering` gains what a stale note means and how to refresh it.
  `curating-memory` gains the fifth state word.
- Project skill: `engram-console-conventions` changes its state-word section.
- CLAUDE.md: the memory contract changes "up to four words" to "up to five words" and names the
  new order.
- Dependencies: three new Go modules, chosen in design.md D7 and D8: an SSRF-safe HTTP client,
  a URL canonicalizer and a main-content extractor. The canonicalizer needs Go 1.27, so the `go`
  directive of `go.mod` moves from 1.26.7 to 1.27.
- Sibling changes: this change needs `discovery-research-notes` (#1093) and
  `server-worker-due-detection` (#1078) first.
