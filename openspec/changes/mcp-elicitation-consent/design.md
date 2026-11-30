# Design

## Context

See proposal.md for the motivation. The four tools are registered in `internal/server/tools.go`
with `mcp.AddTool`. Each handler resolves the caller and calls one core method:
`deleteMemory`, `deleteAll`, `archiveMemory` or `restoreMemory`. The Connect handlers and the CLI
call the same core methods.

`cmd/engram/serve.go` routes each request by its `Mcp-Protocol-Version` header (PR #914). A
2026-07-28 request goes to a stateless `StreamableHTTPHandler`. A legacy request goes to the
stateful handler with sessions. Both handlers share one `mcp.Server` and one tool set.

go-sdk v1.8.0 already holds the parts that this change needs:

- Multi-round-trip requests (SEP-2322, `mcp/mrtr.go`). A tool handler returns a
  `CallToolResult` with `InputRequests` and `RequestState` instead of content. A 2026-07-28 client
  gets `resultType: input_required`, answers, and retries the call with `InputResponses` and the
  echoed `RequestState`.
- For a legacy session, the server middleware `serverMultiRoundTripMiddleware` fulfils the same
  `InputRequests` itself. It sends `elicitation/create` on the session and calls the handler again
  with the answers. One handler shape therefore serves both generations.
- `ServerRequest.ClientCapabilities()` reads the capabilities from the per-request `_meta` on
  2026-07-28, and from the session's `initialize` parameters on a legacy session.

The go-sdk v1.9.0 release notes list multi-round-trip compliance fixes and a new
`allowmissingclientparams` behavior for elicitation messages. The change lands on v1.9.0 so that
its tests run against the fixed behavior.

## Goals / Non-Goals

**Goals:**

- One consent step in the MCP tool layer, used by the four tools, that works on both generations.
- No mutation without an accepted and confirmed answer to a request the server issued.
- No change for clients that do not declare form elicitation.

**Non-Goals:**

- A gate in the core methods. The Connect and CLI lanes keep their own confirmation.
- Single-use request states. All four tools are idempotent, so a replayed accepted answer within
  its lifetime repeats an effect that already happened.
- An operator setting to turn the gate off.

## Decisions

### D1. A consent step in the MCP handler, after a dry resolution

Each of the four handlers first resolves what the call will change, without writing. For
`archive_memory` and `restore_memory`, it resolves the ids that will change state. For
`delete_memory`, it makes sure that the caller owns the id. For `delete_all`, it uses the scope. If
nothing changes, the handler calls the core method as today and returns its result. Otherwise it
runs the consent step. If the step passes, the handler calls the core method unchanged.

The core methods need a read-only resolve path. `archiveMemory` and `restoreMemory` already
classify each id into an outcome before they write. The change exposes that classification as a
preview that the handler can call. `deleteMemory` already resolves ownership before it deletes.

Alternative rejected: elicit before any resolution. Then the form cannot name the records, and a
call that changes nothing still interrupts the user.

Alternative rejected: put the gate in the core methods. The Connect lane serves the console, which
has its own dialogs. The CLI previews by default. A core gate double-prompts there or needs a
bypass flag on every lane.

### D2. Return input requests, let go-sdk carry them

The consent step returns a `CallToolResult` with one `ElicitParams` input request in form mode and
a signed `RequestState`. It never calls `ServerSession.Elicit` directly. go-sdk delivers the form
as `input_required` on 2026-07-28, and as `elicitation/create` on a legacy session. This follows
rule `xvqj44e5mk`: the SDK's multi-round-trip path is the maintained mechanism.

The form schema has one required boolean property, `confirm`, with default false. The message
names the tool, the records (`short_id` and summary, at most 20 lines, then "and N more") or the
scope for `delete_all`.

Consent is `action: accept` with `content.confirm == true`. Any other answer is a refusal:
`decline`, `cancel`, accept without `confirm`, or a malformed answer.

Alternative rejected: an empty form schema with accept and decline buttons only. Some hosts render
an empty form poorly, and an explicit `confirm` field makes an accidental accept less likely.

### D3. Detect form support from the client capabilities

The handler reads `req.ClientCapabilities()`. Form support means that `Elicitation` is non-nil and
either `Form` is set, or both `Form` and `URL` are nil. The empty object means form mode for
backward compatibility in the 2026-07-28 specification. If the client lacks form support, the
handler skips the consent step.

### D4. A signed, bound, expiring request state

The request state is a base64 value with an HMAC-SHA256 tag. It carries five values:

- the tool name,
- the caller's owner value,
- a SHA-256 hash of the canonical tool arguments,
- the input request id,
- an expiry ten minutes after issue.

If all of the following hold, a retry counts as consent:

- the tag verifies,
- the state is not expired,
- tool, owner and argument hash match the current call,
- `InputResponses` holds an accepting answer under the issued request id.

Any other retry gets a fresh input request and changes nothing. The spec scenarios list the cases:
no state, a state for another record, another caller, or an expired state.

The key is an HKDF-SHA256 sub-key with its own info label. If `ENGRAM_UI_COOKIE_KEY` is set, the
key derives from it, as `webauth.DeriveCSRFKey` derives the CSRF key. Otherwise, the server
generates a random 32-byte key at startup.

Alternative rejected: an unsigned state. With it, a client can forge consent for any call by
sending `inputResponses` on its first request. The go-sdk comment on `setMultiRoundTripRetryParams` names
this exact risk.

Alternative rejected: a server-side store of pending requests. The 2026-07-28 path is stateless,
and a store needs sharing across replicas.

Alternative rejected: a new `ENGRAM_` key for the request-state secret. The cookie key already
exists for deployments that run several replicas, and a per-process key covers the single-replica
default. If a later deployment needs a separate secret, a key can be added then.

### D5. A refusal is a tool error with a new hint code

A refusal returns the standard rejection envelope with `hint=consent_declined`. The field is the
tool's target field: `ids` for archive and restore, `id` for `delete_memory`, `scope` for
`delete_all`. The text says whether the user declined or cancelled. Success output stays the same,
so no structured output schema changes. The Connect mapping of this code is not needed, because
Connect never elicits. `reference/errors.md` lists the code as MCP-only.

Alternative rejected: a success result with a `declined` flag. That changes four output shapes and
an agent can miss it. An error is the clearest signal that nothing happened.

### Test kinds

- Scenario tests in `internal/server` drive an in-memory go-sdk client with an elicitation handler
  that accepts, declines, cancels or omits `confirm`. Subtests use the spec scenario titles. One
  set runs with a 2026-07-28 client and one with a legacy session client.
- Scenario tests call the handler with hand-built `InputResponses` and `RequestState` to cover the
  forged, foreign, other-caller and expired cases.
- `TestPropertyConsentRequestState` (rapid): a state verifies only for the exact tool, owner and
  argument hash it was issued for, and only before expiry.
- `TestModelConsentGate` (rapid state machine against the real store): random sequences of the
  four tools with random answers. The model is a map of record id to state (live, archived,
  deleted), changed only on accepted and confirmed calls. After each step, list and get results
  match the model. Records of a second caller never change.
- `FuzzConsentRequestState`: the request-state decoder never panics and never verifies a mutated
  value.

## Risks / Trade-offs

- [A host that shows the form poorly or auto-accepts it] → The gate is only as strong as the host.
  The skill's consent rule stays in place as a second gate.
- [Several replicas without `ENGRAM_UI_COOKIE_KEY`] → A retry that lands on another replica fails
  verification and gets a fresh form, and the user can loop. The docs tell operators who run
  several replicas to set the cookie key. The chart runs one replica by default.
- [An agent that retries after `consent_declined`] → The skill tells the agent to report a decline
  and never retry it. A retry shows the user a new form, so it cannot mutate silently.
- [Clients that declare form elicitation but cannot answer in a headless run] → The call waits for
  the client. A headless agent that cannot elicit must not declare the capability.

## Migration Plan

No data migration. Deploy as a normal release. To roll back, deploy the previous release. A request
state from the new release that reaches an old server is ignored, and the call runs as before.
