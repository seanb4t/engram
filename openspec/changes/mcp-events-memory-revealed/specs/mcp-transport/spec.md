# Spec Delta

## ADDED Requirements

### Requirement: The Events extension follows the operator setting on the 2026-07-28 generation

With `ENGRAM_MCP_EVENTS` true, the `server/discover` result SHALL carry
`capabilities.extensions["io.modelcontextprotocol/events"]` as an empty object. With the setting
false, the result SHALL carry no such key. The `tools` capability SHALL stay as it is in both
cases.

#### Scenario: Discover advertises Events when enabled

- **WHEN** `ENGRAM_MCP_EVENTS` is true and a 2026-07-28 client calls `server/discover`
- **THEN** the result carries `capabilities.extensions["io.modelcontextprotocol/events"]` equal to `{}`, and `capabilities.tools` without `listChanged: true`

#### Scenario: Discover omits Events when disabled

- **WHEN** `ENGRAM_MCP_EVENTS` is false and a 2026-07-28 client calls `server/discover`
- **THEN** the result carries no `io.modelcontextprotocol/events` key under `capabilities.extensions`

### Requirement: A legacy session never offers the Events extension

A legacy `initialize` result SHALL carry no `io.modelcontextprotocol/events` key, whatever the
value of `ENGRAM_MCP_EVENTS`. A legacy request whose method starts with `events/` SHALL get a
JSON-RPC error with code `-32601`.

#### Scenario: Legacy initialize omits Events

- **WHEN** `ENGRAM_MCP_EVENTS` is true and a legacy client calls `initialize`
- **THEN** the result carries no `io.modelcontextprotocol/events` key

#### Scenario: Legacy events/poll is method not found

- **WHEN** `ENGRAM_MCP_EVENTS` is true and a client with a legacy session calls `events/poll`
- **THEN** the response is a JSON-RPC error with code `-32601`

### Requirement: A disabled Events extension answers method not found

With `ENGRAM_MCP_EVENTS` false, a 2026-07-28 request for `events/list` or `events/poll` SHALL get a
JSON-RPC error with code `-32601`.

#### Scenario: events/list while disabled

- **WHEN** `ENGRAM_MCP_EVENTS` is false and a 2026-07-28 client calls `events/list`
- **THEN** the response is a JSON-RPC error with code `-32601`
