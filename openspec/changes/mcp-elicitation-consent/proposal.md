# Proposal

## Why

Issue #1060. Today only skill text enforces user consent for `archive_memory` and
`restore_memory`. The `curating-memory` skill says "consent, every time". No gate at all
protects `delete_memory` and `delete_all`. An agent that skips or misreads the skill can archive,
restore or delete records that the user never agreed to. MCP Elicitation is part of the 2026-07-28
core specification and is generally available in Claude and Claude Code. With it, the server can
ask the user directly and make the gate hold for every client that supports it.

## What Changes

- If the calling client declares form elicitation, `archive_memory`, `restore_memory`,
  `delete_memory` and `delete_all` ask the user for consent through a form before they change
  anything.
- The form names what the call will change: the records that `archive_memory`, `restore_memory`
  or `delete_memory` will act on (by `short_id` and summary), or the scope that `delete_all` will
  clear.
- The form has no fields. Accepting it is consent. An accepted form runs the call as it runs
  today. A declined or cancelled form, or a missing answer, changes nothing. A declined or cancelled form fails the call with the new hint code
  `consent_declined`.
- If a call changes no record, the server shows no form. Examples are a call where every id is
  `not_found` or `already_archived`, and a `delete_all` on a scope where the caller owns no record. The call returns its outcomes as today.
- A client that does not declare form elicitation keeps today's behavior. The call runs without a
  form, and the skill's consent rule stays the only gate.
- An answer that the server did not ask for, or an answer for a different call, never counts as
  consent. Examples are an `inputResponses` entry without a matching server-issued request, or a
  request state for another tool, caller, argument set or set of records to change.

Out of scope:

- `supersede_memory`, `update_memory`, `set_visibility` and every other tool. They do not elicit.
- URL-mode elicitation. Only the form mode is used.
- Refusing a call from a client that cannot elicit. The user chose to keep today's behavior there.
- The Connect `EngramService` and the CLI. The console has its own confirmation dialogs. The CLI
  previews by default and writes under `--apply` (`delete_all` has no CLI verb).

## Capabilities

### New Capabilities

- `mcp-consent-elicitation`: when and how a consent-gated MCP tool asks the user before it
  mutates, which answers count as consent, and what happens for clients that cannot elicit.

### Modified Capabilities

None. `mcp-transport` keeps its requirements: tool input and output stay the same on both
protocol generations. The elicitation round trip runs on each generation through its own
mechanism, and the new requirements state both.

## Impact

- MCP tool schemas: input schemas are unchanged. `inputResponses` and `requestState` are protocol
  fields that the SDK carries, not tool arguments. Success output is unchanged.
- Error contract: one new hint code, `consent_declined`, in `reference/errors.md`. This is a wire
  contract addition. Existing codes keep their meaning.
- MCP server: the four tool handlers in `internal/server`, a signed request-state helper, and a
  read-only owner-gated preview in `internal/store` that the write path also uses.
  The server capabilities stay the same, because elicitation is a client capability.
- Configuration: no new `ENGRAM_` key. The request-state key derives from `ENGRAM_UI_COOKIE_KEY`
  when it is set, and otherwise from a per-process random key.
- Dependencies: go-sdk v1.8.0 already offers multi-round-trip requests and per-request client
  capabilities. The change lands after the go-sdk v1.9.0 upgrade, which tightens multi-round-trip
  compliance.
- Connect proto: deliberately unchanged.
- CLI: deliberately unchanged.
- Console (`ui/`): deliberately unchanged.
- Helm chart: deliberately unchanged.
- Tool descriptions and docs: the four tool descriptions, docs-site `reference/tools.md` and the
  `curating-memory` skill name the server-side gate. `reference/errors.md` lists the new hint code.
  The docs also state that a headless agent that cannot answer a form must not declare form
  elicitation.
- engram skill: `curating-memory` explains the server-side gate and how to report a declined
  call. CLAUDE.md memory contract: one sentence on the gate.
