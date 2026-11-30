# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/mcp-events/spec.md` and the
`specs/mcp-transport/spec.md` delta.

- `cmd/engram/serve.go` builds one `*mcp.Server` (`newMCPServer`) and serves it through two
  handlers. `protocolRouter` sends a 2026-07-28 request to a stateless handler and a legacy request
  to a stateful handler (PR #914). The server advertises only `tools`.
- `schedule_memory` stores `not_before` as epoch seconds in the payload. `internal/store` indexes
  `not_before` as an integer (`ensureIndexes`), so a range filter on it runs from RAM.
- The recall gate is not one helper today. `activeWindowConditions(now)` builds the window
  conditions, and `Store.Search`, `Store.List` and the other recall reads each append the
  `archived_at` and `superseded_by` emptiness conditions inline, inside the owner or shared read
  envelope (`ownerScopeFilter`).
- `internal/store/cursor.go` has an opaque cursor, `listCursor{C, Seen}`, for `list_memory`. Its
  `C` is an RFC 3339 `created_at` string, its helpers are unexported, and `decodeCursor` accepts
  any JSON object. Each caller checks the `Seen` bound itself. It does not fit an events cursor.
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
- One recall-gate helper, used by `search_memory` and the reveal read alike.
- A cursor that rejects every token that `events/poll` did not produce.

**Non-Goals:**

- A new payload key, a new index or a migration.
- A change to the `list_memory` cursor.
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

### D3: The store is the event log, read in a total order

A `memory.revealed` occurrence is a record whose `not_before` lies after the cursor position and
at or before the poll instant. The recall gate already holds `not_before <= now`, so the upper
bound needs no extra condition.

The change first extracts one store helper, `recallGateConditions(now)`. It returns the window
conditions of `activeWindowConditions` plus the `archived_at` and `superseded_by` emptiness
conditions. `Store.Search`, `Store.List` and the new reveal read use it, so the gate has one copy.

The reveal read takes a cursor `(S, Seen)`, the arguments and a page size N. It works in two steps:

1. A Qdrant read inside the read envelope and `recallGateConditions(now)`, with
   `not_before >= S`, a `must_not` `has_id` condition for the `Seen` ids, the `scope` and `tags`
   filters of `list_memory`, `order_by` `not_before` ascending, and limit N plus one.
2. Let L be the `not_before` second of the last record of step 1. Every record of step 1 below L
   is complete, because the order is ascending. A second filtered read fetches every matching
   record at exactly second L, minus `Seen`, up to 1001 records. The read joins both sets, sorts
   them by `not_before` and then by record id in Go, and cuts the page at N.

The id order inside a second is therefore total and stable across pages, because a page only cuts
inside a second whose records are all in hand. `hasMore` is true when the joined set holds more
than N records.

- Alternative: sort ties by id in Go after the limited read alone. Rejected. Qdrant returns ties
  in no fixed order, so a cut inside a second can emit a higher id before a lower one.
- Alternative: at each `not_before`, write a reveal row. Rejected. It needs a background
  writer, which breaks the stateless goal and adds a write the user did not ask for.

### D4: An events cursor of its own, with a floor

The cursor is new code in `internal/server/events_cursor.go`. It is base64url JSON of
`{"v":"ev1","s":<epoch second>,"seen":[<record ids>]}`. `s` is the `not_before` second of the
last returned occurrence, and `seen` holds the ids returned at exactly that second.

The decoder is strict. It rejects any token that does not decode to that shape with
`field=cursor hint=format`. This covers `{}`, `null`, a missing or wrong `v`, a non-integer or
negative `s`, unknown fields, an id that is not a UUID, and more than 1000 `seen` ids. A
`list_memory` cursor has no `v`, so it fails. `FuzzEventsCursor` holds the round trip and the
rejection rule.

A null cursor returns `s` equal to the poll instant, rounded down to a whole second. Its `seen`
holds the ids of the readable, matching records whose `not_before` is that second. A record
revealed in the null poll's own second is therefore never reported later.

The floor is the poll instant minus `maxAgeMs`, rounded down to a whole second. When `maxAgeMs`
is set and `s` is below the floor, the read starts at the floor with an empty `seen`, and
`truncated` is true. When `s` equals the floor, the cursor is used as it is, and `truncated` is
false. A null cursor ignores `maxAgeMs`. `maxAgeMs` must be a positive integer.

If one second holds more than 1000 matching records, `seen` cannot hold them all. The poll then
returns the first page, moves the cursor to the next second with an empty `seen`, and sets
`truncated` true. Not covered names this gap.

- Alternative: reuse `listCursor`. Rejected. Its position is a `created_at` string, its decoder
  accepts any JSON object, and its helpers are unexported in `internal/store`.

### D5: Errors and hint codes

Each rejection uses the existing envelope (`field=<name> hint=<code>: <text>`) as the JSON-RPC
error message. The JSON-RPC code follows SEP-3415: `-32602` for a bad cursor, bad arguments or an
out-of-range `maxEvents`, and `-32023` for an unknown event name. No new hint code is needed.

### D6: Settings

| Key | Default | Validation | Helm value |
| --- | --- | --- | --- |
| `ENGRAM_MCP_EVENTS` | `false` | boolean | `memory.mcpEvents` |
| `ENGRAM_MCP_EVENTS_POLL_INTERVAL` | `60s` | duration from `1s` to `1h` | `memory.mcpEventsPollInterval` |

Both load through `internal/config` (koanf, env first, `--flag` override). The extension is off
by default because the extension is Beta and client support is not verified. The chart renders
both in `engram.containerEnv` in `charts/engram/templates/_helpers.tpl`, beside the other
`ENGRAM_MCP_*` keys. The boolean renders through a nil check, not a `with` block, so an explicit
`false` still renders.

### D7: Test kinds

| Requirement | Test kind |
| --- | --- |
| events/list offers one poll-only event type | scenario, `internal/server` |
| A null cursor starts from now | scenario, with a fixed sub-second clock |
| A poll returns each reveal after the cursor in reveal order | `TestModel` state machine against the real store, plus a scenario for a page cut inside a tie |
| An occurrence carries a minimal payload and no content | scenario |
| A poll applies the recall read rules at poll time | scenario, one subtest per derived state and caller |
| Arguments narrow the occurrences | scenario |
| maxEvents bounds a page and hasMore drains the rest | scenario for 0, -1, 1, 1000, 1001, the default and `nextPollMs`, plus the `TestModel` |
| maxAgeMs caps replay and reports a gap | scenario on both sides of the floor |
| Invalid poll requests are rejected without partial results | scenario, plus `FuzzEventsPollParams` and `FuzzEventsCursor` |
| Polling never writes | `TestModel`, payload snapshot before and after |
| mcp-transport requirements | scenario, `cmd/engram` transport tests with raw 2026-07-28 POSTs |

The model for the state machine is an in-memory list of records with owner, visibility, scope,
tags, `not_before`, `not_after` and derived states. Its operations are store, schedule, archive,
supersede, set visibility, advance the clock and poll. The generator draws `not_before` values
from a few shared seconds, so ties are common. Each poll draws a `maxEvents`. The property holds
for a cursor that is never older than `maxAgeMs`. All occurrences that one caller receives, in
order, equal the model's ordered list of matching records, each exactly once. A matching record is
one that the caller can read at a poll and whose `not_before` passed. Each poll result holds
exactly `min(maxEvents, due)` occurrences, and `hasMore` is true exactly when more are due.

### D8: The occurrence shape

The reveal read returns the summary view of each record, never `content`. The handler maps one
record to one occurrence:

- `name` is `memory.revealed`.
- `timestamp` is `not_before` in RFC 3339, UTC, whole seconds.
- `eventId` is the record id, `@`, then the `not_before` epoch seconds. A superseding record has a
  new id, so a reschedule makes a new `eventId`.
- `data` holds `id`, `short_id`, `scope`, `category` and `not_before` (RFC 3339), plus `summary`
  when the record has one. It never holds `content`, `owner` or `actor`.

The `payloadSchema` of `events/list` describes exactly these fields.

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
| events/list offers one poll-only event type | D1, D8 |
| A null cursor starts from now | D4 |
| A poll returns each reveal after the cursor in reveal order | D3, D4 |
| An occurrence carries a minimal payload and no content | D8 |
| A poll applies the recall read rules at poll time | D3 |
| Arguments narrow the occurrences | D3 |
| maxEvents bounds a page and hasMore drains the rest | D3, D5, D6 |
| maxAgeMs caps replay and reports a gap | D4 |
| Invalid poll requests are rejected without partial results | D4, D5 |
| Polling never writes | D3 |
| The Events extension follows the operator setting on the 2026-07-28 generation | D2, D6 |
| A legacy session never offers the Events extension | D2 |
| A disabled Events extension answers method not found | D2, D6 |

## Reuse

- The two generation servers follow `cmd/engram/serve.go` (`newMCPServer`, `mcpTransport`) and the
  router in `cmd/engram/mcpprotocol.go`.
- The reveal read follows `internal/store/store.go` (`activeWindowConditions`, `ownerScopeFilter`,
  the `not_before` index in `ensureIndexes`). The extracted `recallGateConditions` replaces the
  inline gate in `Store.Search` and `Store.List` in the same file.
- The events cursor is new code in `internal/server/events_cursor.go` (new). It does not reuse
  `internal/store/cursor.go`, which keeps serving `list_memory` unchanged.
- The caller comes from `internal/server/identity.go` (`callerFromContext`).
- The events handlers live in `internal/server/events.go` (new), beside `internal/server/tools.go`.
- The settings follow `internal/config/registry.go` and `internal/config/validate.go`. The chart
  values go in `charts/engram/values.yaml` under `memory`, and the env renders in
  `charts/engram/templates/_helpers.tpl`.
- The reference page follows `docs-site/src/content/docs/reference/tools.md`, and the new page is
  `docs-site/src/content/docs/reference/events.md` (new).

## Invariants

- I1: A poll never writes to the store. Enforced: `internal/server/events.go`. Test: `TestModelEventsPoll`.
- I2: A caller receives an occurrence only for a record that the same caller can read through recall at the poll instant. Enforced: `internal/store/store.go`. Test: `TestEventsPollRecallRules`.
- I3: A malformed cursor or argument returns an error and no occurrences. Enforced: `internal/server/events.go`. Test: `FuzzEventsPollParams`.
- I4: A legacy session never sees the Events extension or its methods. Enforced: `cmd/engram/serve.go`. Test: `TestEventsLegacyNeverOffered`.
- I5: The cursor decoder accepts only tokens that its encoder produced, and decode after encode is the identity. Enforced: `internal/server/events_cursor.go`. Test: `FuzzEventsCursor`.
- I6: Within one `not_before` second, occurrences reach a caller in ascending id order across pages. Enforced: `internal/store/store.go`. Test: `TestRevealed`.

## Not covered

- A record stored with `not_before` already in the past, but after the client's cursor, is reported
  as a reveal although it was never hidden. The event says that the record is now visible, which is
  true, and the skill text says so.
- A record whose window opens and closes between two polls is never reported. It is expired at poll
  time, and the recall gate hides it. The docs state this.
- A single second with more than 1000 matching reveals. The poll returns the first page, skips the
  rest of that second and sets `truncated` true (D4).
- Push (`events/stream`) and webhook (`events/subscribe`) delivery, and any event other than
  `memory.revealed`. The first slice is poll-only.

## Migration Plan

No data migration. Deploy with `ENGRAM_MCP_EVENTS` false, then enable it per environment. Roll
back by setting it to false: clients see no extension and get `-32601`.

## Open Questions

- Which client to use for the first live check (Claude Code or ChatGPT). This does not change the
  specs or the tasks.
