# Proposal

## Why

A scheduled memory is a deferred reveal: `schedule_memory` with `not_before` hides a record until
that time. Today an agent sees the record only when it recalls after `not_before`. A reminder that
comes due while no session is open goes unnoticed. The MCP Events extension (SEP-3415,
`io.modelcontextprotocol/events`) lets a client poll a server for occurrences. When one occurs,
the client can wake an agent. This change comes from issue #1061.

## What Changes

- The MCP server offers the Events extension on protocol 2026-07-28 and later, in poll mode only.
  It advertises `io.modelcontextprotocol/events` with an empty settings object (no `listChanged`).
- `events/list` returns one event type, `memory.revealed`, with `delivery: ["poll"]`, an
  `inputSchema` for its arguments and a `payloadSchema` for its data.
- `events/poll` returns a `memory.revealed` occurrence for each record whose `not_before` passed
  after the cursor position, that the caller can read, and that recall shows at poll time.
- The cursor is an opaque position derived from stored `not_before` values. The server keeps no
  subscription or cursor state, and each poll re-checks the caller with the recall read rules.
- An occurrence carries a minimal payload: the record's id, short id, scope, category, summary and
  `not_before`. It never carries `content`. The agent fetches the record with `get_memory`.
- The extension is off by default. A new `ENGRAM_MCP_EVENTS` setting turns it on, and
  `ENGRAM_MCP_EVENTS_POLL_INTERVAL` sets the recommended `nextPollMs`.
- Legacy protocol sessions do not see the extension and get `-32601` for any `events/*` request.
- Implementation waits on go-sdk support for the Events extension. The design records an
  alternative path that uses go-sdk's existing extension points, for a user who wants to start
  earlier.

Out of scope:

- Push (`events/stream`) and webhook (`events/subscribe`) delivery.
- A `memory.stored` event for shared records.
- `notifications/events/list_changed`.
- Any event on the Connect API or the CLI.
- Any write. An event never creates, changes or promotes a record.

## Capabilities

### New Capabilities

- `mcp-events`: the MCP Events extension on engram: which event types the server offers, how a
  client polls them, what an occurrence carries, how the cursor behaves, and who sees which
  occurrence.

### Modified Capabilities

- `mcp-transport`: with the operator setting on, the server's advertised capabilities on the
  2026-07-28 generation gain the Events extension. A legacy request for `events/*` gets method
  not found.

## Impact

- MCP tool schemas: deliberately unchanged. Events are protocol methods, not tools.
- MCP wire contract (compatibility decision): with `ENGRAM_MCP_EVENTS` true, 2026-07-28 sessions
  get two new methods and one advertised extension. The `memory.revealed` `inputSchema`
  and `payloadSchema` become a contract that evolves additively only, as SEP-3415 requires.
- Error hint codes: no new codes. Rejections reuse `format`, `out_of_range` and `enum` inside the
  standard envelope, carried on the JSON-RPC codes that SEP-3415 names.
- `ENGRAM_` configuration keys (compatibility decision): new `ENGRAM_MCP_EVENTS` and
  `ENGRAM_MCP_EVENTS_POLL_INTERVAL`.
- Stored payload keys: deliberately unchanged. The cursor reads the existing indexed
  `not_before` key. No migration.
- Connect proto: deliberately unchanged.
- CLI: deliberately unchanged.
- Console (`ui/`): deliberately unchanged.
- Helm chart: affected. Two new values map to the new settings.
- docs-site: affected. A new reference page for the event, plus the configure guide.
- engram skill: affected. `curating-memory` gains a short section on how an agent treats a
  `memory.revealed` occurrence.
- Dependency: go-sdk (`github.com/modelcontextprotocol/go-sdk`). Implementation is blocked until a
  tagged release supports the Events extension, unless the user chooses the earlier path in
  design.md.
