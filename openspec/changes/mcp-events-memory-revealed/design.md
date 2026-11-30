# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/mcp-events/spec.md` and the
`specs/mcp-transport/spec.md` delta.

- `cmd/engram/serve.go` builds one `*mcp.Server` (`newMCPServer`) and serves it through two
  handlers. `protocolRouter` sends a 2026-07-28 request to a stateless handler and a legacy request
  to a stateful handler (PR #914). The server advertises only `tools`.
- `schedule_memory` stores `not_before` as epoch seconds in the payload. `internal/store` indexes
  `not_before` as an integer (`ensureIndexes`), so a range filter on it runs from RAM.
- The recall gate is `activeWindowConditions(now)` plus the `archived_at` and `superseded_by`
  emptiness conditions, inside the owner or shared read envelope that `Store.Search` builds.
- `internal/store/cursor.go` already has an opaque cursor, `listCursor{C, Seen}`: a position plus
  the ids already returned at exactly that position. It has a fuzz target.
- Tool handlers read the caller with `callerFromContext(ctx)`, which reads the verified
  `TokenInfo` from the request context.

### go-sdk status (checked 2026-11-30)

- go-sdk has no typed support for the Events extension in v1.8.0 or v1.9.0. Its `ROADMAP.md` names
  only Tasks and Enterprise Managed Authorization.
- The one open issue, modelcontextprotocol/go-sdk#1325, is labeled P3 and has no maintainer reply.
  It asks for a top-level `events` capability field. That field belongs to an older draft.
- The Final SEP-3415 advertises Events as `capabilities.extensions["io.modelcontextprotocol/events"]`.
  go-sdk v1.8.0 can already emit that key: `ServerCapabilities.Extensions` and
  `ServerCapabilities.AddExtension` exist (`mcp/protocol.go`).
- go-sdk v1.8.0 also has `AddReceivingCustomMethod` (`mcp/server.go`). It serves any method that is
  not a standard MCP method, so it can serve `events/list` and `events/poll`.

## Goals / Non-Goals

**Goals:**

- A stateless poll: every answer is a function of the request, the caller and the store.
- The recall read rules, unchanged, decide which occurrences a caller sees.
- The cursor reuses the existing `listCursor` encoding and its fuzz target.

**Non-Goals:**

- A new payload key, a new index or a migration.
- An event history table. The store's current state is the event source.
- Typed Events helpers inside engram that duplicate a future go-sdk API.

## Decisions

### D1: Wait for go-sdk, with a documented earlier path

The default plan waits for a tagged go-sdk release with Events support, per rule `xvqj44e5mk`.
Task group 1 is that blocker.

The earlier path is the user's choice: advertise with `ServerCapabilities.AddExtension` and serve
the two methods with `AddReceivingCustomMethod`. Both are public go-sdk API in v1.8.0, so this is
not a hand-rolled transport. It does mean engram defines its own Go types for the poll request and
result, which a later go-sdk release can replace. If the user picks this path, task 1.1 changes
from "wait" to "record the decision", and the rest of the tasks hold.

- Alternative: hand-roll JSON-RPC handling in front of go-sdk. Rejected. It bypasses the SDK's
  dispatch, auth context and error encoding.

### D2: One server per protocol generation

The stateless handler gets a server that advertises Events and registers the two methods. The
stateful handler gets a server without them. One constructor registers the tools on both, so the
tool set stays identical (mcp-transport, "Tool behavior is the same on both generations").

- Alternative: one server that checks the protocol version inside each `events/*` handler.
  Rejected. The `initialize` result then still advertises the extension to legacy clients,
  because capabilities are per server, not per request.

### D3: The store is the event log

A `memory.revealed` occurrence is a record whose `not_before` lies in (cursor position, poll
instant]. The poll runs one filtered, ordered read:

- the read envelope and recall gate that `search_memory` uses, built by the same store helper,
- `not_before` greater than or equal to the cursor second,
- `scope` and `tags` from the arguments, with the same semantics as `list_memory`,
- ordered by `not_before` ascending, with ties sorted by id in Go within one second.

The recall gate already holds `not_before <= now`, so the upper bound needs no extra condition.

- Alternative: at each `not_before`, write a reveal row. Rejected. It needs a background
  writer, which breaks the stateless goal and adds a write the user did not ask for.

### D4: Cursor is `listCursor` over `not_before`

The cursor is `encodeCursor(listCursor{C: <not_before second>, Seen: <ids returned at C>})`.
A null cursor returns a cursor at the poll instant with an empty `Seen`. A malformed cursor fails
`decodeCursor` and maps to `field=cursor hint=format`. The `Seen` bound that `decodeCursor`
already enforces (`MaxRecallLimit`) caps one second's backlog at 1000 ids.

- Alternative: a new cursor format. Rejected. The existing one has the same shape and a fuzz target.

### D5: Errors and hint codes

Each rejection uses the existing envelope (`field=<name> hint=<code>: <text>`) as the JSON-RPC
error message. The JSON-RPC code follows SEP-3415: `-32602` for a bad cursor, bad arguments or an
out-of-range `maxEvents`, and `-32023` for an unknown event name. No new hint code is needed.

### D6: Settings

| Key | Default | Validation | Helm value |
| --- | --- | --- | --- |
| `ENGRAM_MCP_EVENTS` | `false` | boolean | `config.mcp.events.enabled` |
| `ENGRAM_MCP_EVENTS_POLL_INTERVAL` | `60s` | duration from `1s` to `1h` | `config.mcp.events.pollInterval` |

Both load through `internal/config` (koanf, env first, `--flag` override). The extension is off
by default because the extension is Beta and client support is not verified.

### D7: Test kinds

| Requirement | Test kind |
| --- | --- |
| events/list offers one poll-only event type | scenario, `internal/server` |
| A null cursor starts from now | scenario |
| A poll returns each reveal after the cursor in reveal order | `TestModel` state machine against the real store |
| An occurrence carries a minimal payload and no content | scenario |
| A poll applies the recall read rules at poll time | scenario, one subtest per derived state and caller |
| Arguments narrow the occurrences | scenario |
| maxEvents bounds a page and hasMore drains the rest | `TestModel`, same model |
| maxAgeMs caps replay and reports a gap | scenario |
| Invalid poll requests are rejected without partial results | scenario, plus `FuzzEventsPollParams` |
| Polling never writes | `TestModel`, payload snapshot before and after |
| mcp-transport requirements | scenario, `cmd/engram` transport tests with raw 2026-07-28 POSTs |

The model for the state machine is an in-memory list of records with owner, visibility, scope,
tags, `not_before`, `not_after` and derived states. Its operations are store, schedule, archive,
supersede, set visibility and poll. The property holds for a cursor that is never older than `maxAgeMs`. All
occurrences that one caller receives, in order, equal the model's ordered list of matching records.
A matching record is one that the caller can read at a poll and whose `not_before` passed. Each
appears exactly once.

## Risks / Trade-offs

- [Ordering by `not_before` relies on Qdrant `order_by` over the integer index.] → Measurement to
  take before shipping: the poll latency at production shape with an empty result, which is the
  common case, compared with an unordered `Count`.
- [Some clients do not support Events yet.] → The extension is off by default. Make sure that one
  client works before the docs call it supported.
- [Occurrence `summary` text is user-authored and can carry prompt injection.] → The payload is
  minimal, and the skill tells the agent to treat it as untrusted data, as SEP-3415 requires.

## Requirement map

| Requirement | Decision |
|---|---|
| events/list offers one poll-only event type | D1, D3 |
| A null cursor starts from now | D4 |
| A poll returns each reveal after the cursor in reveal order | D3, D4 |
| An occurrence carries a minimal payload and no content | D3 |
| A poll applies the recall read rules at poll time | D3 |
| Arguments narrow the occurrences | D3 |
| maxEvents bounds a page and hasMore drains the rest | D3, D4 |
| maxAgeMs caps replay and reports a gap | D4 |
| Invalid poll requests are rejected without partial results | D5 |
| Polling never writes | D3 |
| The Events extension follows the operator setting on the 2026-07-28 generation | D2, D6 |
| A legacy session never offers the Events extension | D2 |
| A disabled Events extension answers method not found | D2, D6 |

## Reuse

- The two generation servers follow `cmd/engram/serve.go` (`newMCPServer`, `mcpTransport`) and the
  router in `cmd/engram/mcpprotocol.go`.
- The reveal read follows `internal/store/store.go` (`activeWindowConditions`, the read envelope of
  `Store.Search`, the `not_before` index in `ensureIndexes`).
- The cursor reuses `internal/store/cursor.go` (`listCursor`, `encodeCursor`, `decodeCursor`) and
  its fuzz target `internal/store/cursor_fuzz_test.go`.
- The caller comes from `internal/server/identity.go` (`callerFromContext`).
- The events handlers live in `internal/server/events.go` (new), beside `internal/server/tools.go`.
- The settings follow `internal/config/registry.go` and `internal/config/validate.go`, and the chart
  follows `charts/engram/values.yaml` and `charts/engram/templates/memory-mcp.yaml`.
- The reference page follows `docs-site/src/content/docs/reference/tools.md`, and the new page is
  `docs-site/src/content/docs/reference/events.md` (new).

## Invariants

- I1: A poll never writes to the store. Enforced: `internal/server/events.go`. Test: `TestModelEventsPoll`.
- I2: A caller receives an occurrence only for a record that the same caller can read through recall at the poll instant. Enforced: `internal/store/store.go`. Test: `TestEventsPollRecallRules`.
- I3: A malformed cursor or argument returns an error and no occurrences. Enforced: `internal/server/events.go`. Test: `FuzzEventsPollParams`.
- I4: A legacy session never sees the Events extension or its methods. Enforced: `cmd/engram/serve.go`. Test: `TestEventsLegacyNeverOffered`.

## Not covered

- A record stored with `not_before` already in the past, but after the client's cursor, is reported
  as a reveal although it was never hidden. The event says that the record is now visible, which is
  true, and the skill text says so.
- A record whose window opens and closes between two polls is never reported. It is expired at poll
  time, and the recall gate hides it. The docs state this.
- Push (`events/stream`) and webhook (`events/subscribe`) delivery, and any event other than
  `memory.revealed`. The first slice is poll-only.

## Migration Plan

No data migration. Deploy with `ENGRAM_MCP_EVENTS` false, then enable it per environment. Roll
back by setting it to false: clients see no extension and get `-32601`.

## Open Questions

- Which client to use for the first live check (Claude Code or ChatGPT). This does not change the
  specs or the tasks.
