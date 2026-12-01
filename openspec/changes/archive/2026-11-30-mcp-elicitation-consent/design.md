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
- No mutation without an accepted answer to a request the server issued.
- No change for clients that do not declare form elicitation.

**Non-Goals:**

- A gate in the core methods. The Connect and CLI lanes keep their own confirmation.
- Single-use request states. All four tools are idempotent, so a replayed accepted answer within
  its lifetime repeats an effect that already happened.
- An operator setting to turn the gate off.

## Decisions

### D1: A consent step in the MCP handler, after a read-only preview in the store

Each of the four handlers first asks the store what the call will change, without writing. If
nothing changes, the handler returns the result that the call returns today and does not call the
write, so a record that arrives after the preview is not changed without a form. Otherwise it runs
the consent step. If the step passes, the handler calls the core method unchanged.

Today no such preview exists. The owner gate and the already-archived check run inside
`Store.ArchiveAs` and `Store.RestoreAs` in `internal/store/spine.go`, under the record lock, as
part of the write. `Store.Delete` in `internal/store/store.go` checks ownership through
`getWritable` with `authz.ActionDelete` as part of the delete. The handler cannot reuse a
classification that it never sees.

The change adds one read-only preview in `internal/store/preview.go`:

- `PreviewArchive` and `PreviewRestore` return the outcome that each id would get (`archived`,
  `already_archived`, `restored`, `not_archived` or `not_found`).
- `PreviewDelete` returns whether the caller can delete the id.
- `PreviewDeleteAll` returns the ids of the records in the scope that the caller owns.

Each preview resolves the record through `getWritable` with the same action as the write, so a
record the caller cannot write, including another caller's `shared` record, reads `not_found`.
The write paths call the same classification function after they take the lock. The preview and
the write therefore share one copy of the rule and cannot drift. `TestStorePreviewMatchesWrite`
runs each preview and then the write on the same records, and asserts equal outcomes.

The handler previews again on the retry, and the request state binds the previewed ids (D4). If
the set changed while the form was open, the answer does not count.

The last preview runs without the record lock, so a record can still change in the moment between
that preview and the write. The write applies its own ownership check, but it can then act on a
record of the same call that the form did not list. See Not covered.

Alternative rejected: elicit before any preview. Then the form cannot name the records, and a call
that changes nothing still interrupts the user.

Alternative rejected: a second copy of the classification in `internal/server`. Two copies of an
ownership rule drift, and the server package must never hold an ownership check.

Alternative rejected: put the gate in the core methods. The Connect lane serves the console, which
has its own dialogs. The CLI previews by default. A core gate double-prompts there or needs a
bypass flag on every lane.

### D2: Return input requests, let go-sdk carry them

The consent step returns a `CallToolResult` with one `ElicitParams` input request in form mode and
a signed `RequestState`. It never calls `ServerSession.Elicit` directly. go-sdk delivers the form
as `input_required` on 2026-07-28, and as `elicitation/create` on a legacy session. This follows
rule `xvqj44e5mk`: the SDK's multi-round-trip path is the maintained mechanism.

The form schema has no properties. The message names the tool, the records (`short_id` and
summary, at most 20 lines, then "and N more") or the scope and owned-record count for
`delete_all`.

Consent is `action: accept`. `decline` and `cancel` are a refusal. A missing answer is no consent,
and the server sends a new form request.

go-sdk validates an accepted answer's content against the form schema before the handler runs.
With a required field, an accept that leaves the field unset fails inside go-sdk with a generic
error, so the call can never reach `consent_declined`. An empty schema gives go-sdk nothing to
reject.

Alternative rejected: a required boolean `confirm` field. go-sdk rejects an accept without it
before the handler runs, which turns a refusal into a generic error.

### D3: Detect form support from the client capabilities

The handler reads `req.ClientCapabilities()`. Form support means that `Elicitation` is non-nil and
either `Form` is set, or both `Form` and `URL` are nil. The empty object means form mode for
backward compatibility in the 2026-07-28 specification. A check of `Form != nil` alone treats
that client as unable to elicit and lets it mutate with no form, so a scenario test covers the
empty object. If the client lacks form support, the handler skips the consent step.

### D4: A signed, bound, expiring request state

The request state is a base64 value with an HMAC-SHA256 tag. The decoder is
`base64.RawURLEncoding.Strict()`. The default decoders map two strings that differ only in their
trailing bits to the same bytes, so a mutated value can verify. The strict decoder rejects it. It carries six values:

- the tool name,
- the caller's owner value,
- a SHA-256 hash of the canonical tool arguments,
- a SHA-256 hash of the sorted ids that the preview says the call changes,
- the input request id,
- an expiry ten minutes after issue.

If all of the following hold, a retry counts as consent:

- the tag verifies,
- the state is not expired,
- tool, owner, argument hash and the hash of the previewed ids match the current call,
- `InputResponses` holds an accepting answer under the issued request id.

Any other retry gets a fresh input request and changes nothing. The spec scenarios list the cases:
no state, a state for another record, another caller, a changed record set, or an expired state.

A retry that carries a decline or cancel fails with `consent_declined` before the capability
check, the preview and the state check. A refusal can only prevent a write, so it needs no
verification.

The id set is bound rather than a count, because one record that leaves and one that arrives keep
the count. For `delete_all`, the preview therefore reads every id that the caller owns in the
scope.

Alternative rejected: bind only tool, caller and arguments. An accept then applies to whatever the
call would change at that moment, up to ten minutes after the form.

The expiry check reads the time through an injected clock, so that tests can step it to one
second before and one second after the ten-minute limit.

On a legacy session, go-sdk elicits during the call and runs the handler again, once for each new
input request. The gate shows at most one form for each call: if the state expired, the record set
changed or no decision arrived, the handler returns the `consent_declined` refusal. A session is
legacy when the request `_meta` names no protocol version of 2026-07-28 or later. The version that
a client asks for in `initialize` does not tell, because go-sdk negotiates it down.

A rejected answer is logged with its reason, never with the state.

The key is an HKDF-SHA256 sub-key with its own info label. The change adds
`webauth.DeriveKey(cookieKey, label)` next to `DeriveCSRFKey` in `internal/webauth/csrf.go`, and
`DeriveCSRFKey` calls it with its existing label. The HMAC tag and its constant-time compare follow
`CSRFSigner.Token` and `CSRFSigner.Verify` in the same file. If `ENGRAM_UI_COOKIE_KEY` is set, the
key derives from it. Otherwise, the server generates a random 32-byte key at startup.

Alternative rejected: an unsigned state. With it, a client can forge consent for any call by
sending `inputResponses` on its first request. The go-sdk comment on `setMultiRoundTripRetryParams` names
this exact risk.

Alternative rejected: a server-side store of pending requests. The 2026-07-28 path is stateless,
and a store needs sharing across replicas.

Alternative rejected: a new `ENGRAM_` key for the request-state secret. The cookie key already
exists for deployments that run several replicas, and a per-process key covers the single-replica
default. If a later deployment needs a separate secret, a key can be added then.

### D5: A refusal is a tool error with a new hint code

A refusal returns the standard rejection envelope with `hint=consent_declined`. The field is the
tool's target field: `ids` for archive and restore, `id` for `delete_memory`, `scope` for
`delete_all`. The text says whether the user declined or cancelled, or, on a legacy session, why
the answer did not count. Success output stays the same,
so no structured output schema changes. The Connect mapping of this code is not needed, because
Connect never elicits. `reference/errors.md` lists the code as MCP-only.

Alternative rejected: a success result with a `declined` flag. That changes four output shapes and
an agent can miss it. An error is the clearest signal that nothing happened.

### Test kinds

- Scenario tests in `internal/server` drive an in-memory go-sdk client with an elicitation handler
  that accepts, declines or cancels. Subtests use the spec scenario titles. One set runs with a
  2026-07-28 client and one with a legacy session client. The set includes a client that declares
  elicitation as an empty object, and another caller's `shared` record in the archive and delete
  previews.
- Scenario tests call the handler with hand-built `InputResponses` and `RequestState` to cover the
  forged, foreign and other-caller cases. The expiry cases step the injected clock to one second
  before and one second after ten minutes. The legacy late-answer case steps it past ten minutes
  before the client answers.
- `TestStorePreviewMatchesWrite` (rapid) runs each store preview and then its write on the same
  records, and asserts that they give the same outcome per id.
- `TestPropertyConsentRequestState` (rapid): a state verifies only for the exact tool, owner,
  argument hash and record set it was issued for, and only before expiry. Distinct id lists give distinct
  argument hashes.
- `TestModelConsentGate` (rapid state machine against the real store): random sequences of the
  four tools with random answers. The model maps each record id to its state: live, archived,
  superseded, expired, scheduled or deleted. Only accepted calls change it. After each step,
  `get_memory` by id matches the model, so that recall-hidden records count. Records of a second
  caller never change.
- `FuzzConsentRequestState`: the request-state decoder never panics and never verifies a mutated
  value. A seed corpus entry flips the trailing bits of a valid state.

## Risks / Trade-offs

- [A host that shows the form poorly or auto-accepts it] → The gate is only as strong as the host.
  The skill's consent rule stays in place as a second gate.
- [Several replicas without `ENGRAM_UI_COOKIE_KEY`] → A retry that lands on another replica fails
  verification and gets a fresh form, and the user can loop. The docs tell operators who run
  several replicas to set the cookie key. The chart runs one replica by default.
- [An agent that retries after `consent_declined`] → The skill tells the agent to report a decline
  and never retry it. A retry shows the user a new form, so it cannot mutate silently.
- [Clients that declare form elicitation but cannot answer in a headless run] → The call waits for
  the client. The docs-site tools reference states that a headless agent that cannot elicit must
  not declare the capability.

## Migration Plan

No data migration. A set `ENGRAM_UI_COOKIE_KEY` is now checked with the web UI off, so a malformed
value stops startup. Deploy as a normal release. To roll back, deploy the previous release. A request
state from the new release that reaches an old server is ignored, and the call runs as before.

## Requirement map

| Requirement | Decision |
|---|---|
| Consent-gated tools ask the user before they mutate | D1, D2 |
| The form names what the call changes | D1, D2 |
| An accepted form runs the call unchanged | D1, D2 |
| A declined or cancelled form changes nothing | D2, D5 |
| A call that changes nothing shows no form | D1, D2 |
| A client without form elicitation keeps today's behavior | D3 |
| Only an answer to the server's own request counts as consent | D3, D4 |
| A changed record set voids the answer | D1, D4 |
| Consent works on both protocol generations | D2 |
| No sequence of calls mutates without consent | D1, D4 |

## Reuse

- The consent step follows the tool registration in `internal/server/tools.go`.
- The store preview shares its classification with `Store.ArchiveAs` and `Store.RestoreAs` in
  `internal/store/spine.go`, and with `Store.Delete`, `Store.DeleteAll` and `getWritable` in
  `internal/store/store.go`.
- The preview lives in `internal/store/preview.go` (new).
- The `consent_declined` hint code joins the hint vocabulary in `internal/server/argerror.go`.
- The protocol routing that serves both generations stays in `cmd/engram/serve.go`.
- The request-state key derives through `webauth.DeriveKey`, added beside `DeriveCSRFKey` in
  `internal/webauth/csrf.go`, from the `ENGRAM_UI_COOKIE_KEY` entry of `internal/config/registry.go`.
- The multi-round-trip types come from the go-sdk library file mrtr.go in its mcp package.
- `TestModelConsentGate` follows the rapid state machine in `internal/server/model_lanes_test.go`.
- The hint code is documented in `docs-site/src/content/docs/reference/errors.md`.
- The tool behavior and the headless rule are documented in
  `docs-site/src/content/docs/reference/tools.md`.
- The multi-replica note goes into `docs-site/src/content/docs/guides/configure.md`.
- The agent guidance changes in `skill/engram/skills/curating-memory/SKILL.md`.
- The consent helper lives in `internal/server/consent.go` (new).

## Invariants

- I1: A consent-gated tool never mutates a record unless the client accepted a form, or the client declared no form elicitation. Enforced: `internal/server/consent.go`. Test: `TestModelConsentGate`.
- I2: A request state verifies only for the tool, owner, argument hash, record set and request id it was issued for, and only before it expires. Enforced: `internal/server/consent.go`. Test: `TestPropertyConsentRequestState`.
- I3: The request-state decoder never panics and never verifies a mutated value. Enforced: `internal/server/consent.go`. Test: `FuzzConsentRequestState`.
- I4: Records of another caller never change, whatever the answers. Enforced: `internal/store/store.go`. Test: `TestModelConsentGate`.
- I5: A store preview gives each id the outcome that the write gives it. Enforced: `internal/store/preview.go`. Test: `TestStorePreviewMatchesWrite`.

## Not covered

- A host that renders the form poorly or accepts it without the user. The gate is only as strong
  as the host, and the skill's consent rule stays as a second gate.
- A replayed accepted answer inside its ten-minute lifetime. It applies again if the same records
  can change again, for example after an archive and then a restore. Only the client that holds the
  answer can replay it.
- The summary on the form is the caller's own record text. `update_memory` changes it with no form.
- A retry that reaches another replica when `ENGRAM_UI_COOKIE_KEY` is not set. Verification fails
  and the user sees a new form. Nothing mutates.
- A record of the call that changes in the moment between the last preview and the write. The write
  keeps its ownership check, but it can act on a record that the form did not list. Closing this
  needs a write that checks the expected set under its lock, and a `delete_all` by id instead of by
  filter.
