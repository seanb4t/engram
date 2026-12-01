# Tasks

## 1. Prerequisite

- [x] 1.1 Make sure that go-sdk v1.9.0 is merged on `main` (the Renovate upgrade). Verify with `rg -n 'modelcontextprotocol/go-sdk v1.9' go.mod`. Covers: none

## 2. Consent request state

- [x] 2.1 Add `webauth.DeriveKey(cookieKey, label)` beside `DeriveCSRFKey` in `internal/webauth/csrf.go`, and make `DeriveCSRFKey` call it with its existing label. Verify with `go test ./internal/webauth -v`. Covers: none
- [x] 2.2 Add the signed request-state helper in `internal/server/consent.go` (design D4). It binds tool, owner, argument hash and request id, and it expires after ten minutes by an injected clock. It decodes with `base64.RawURLEncoding.Strict()`. Its key derives through `webauth.DeriveKey` from `ENGRAM_UI_COOKIE_KEY` or a random startup key. Add `TestPropertyConsentRequestState`, including distinct id lists giving distinct hashes. Verify with `go test ./internal/server -run TestPropertyConsentRequestState -v`. Covers: Only an answer to the server's own request counts as consent
- [x] 2.3 Add `FuzzConsentRequestState` for the decoder, with a seed that flips the trailing bits of a valid state. Verify with `go test ./internal/server -run '^$' -fuzz FuzzConsentRequestState -fuzztime 30s`. Covers: Only an answer to the server's own request counts as consent
- [x] 2.4 Add the `consent_declined` hint code to `internal/server/argerror.go` and to docs-site `reference/errors.md`, marked as MCP-only. Verify with `go test ./internal/server -run TestArgError -v`. Covers: A declined or cancelled form changes nothing

## 3. Consent step in the four MCP tools

- [x] 3.1 Add the read-only store preview in `internal/store/preview.go` (design D1): `PreviewArchive`, `PreviewRestore`, `PreviewDelete` and `PreviewDeleteAll`. Move the outcome classification into one function that the previews and `ArchiveAs`, `RestoreAs` and `Delete` share. Add `TestStorePreviewMatchesWrite`. Run it with Qdrant up. Verify with `go test ./internal/store -run 'TestStorePreviewMatchesWrite|TestArchive|TestRestore|TestDelete' -v`. Covers: A call that changes nothing shows no form
- [x] 3.2 Add the consent step (design D2, D3): form detection from the client capabilities with the empty object counted as form support, the field-less form with the record or scope message, and the accept, decline and cancel handling. On a legacy retry with an expired state, return the `consent_declined` refusal. Wire it into `archive_memory`, `restore_memory`, `delete_memory` and `delete_all`. Verify with `go build ./...`. Covers: Consent-gated tools ask the user before they mutate; The form names what the call changes; An accepted form runs the call unchanged; A declined or cancelled form changes nothing; A client without form elicitation keeps today's behavior
- [x] 3.3 Add scenario tests with a 2026-07-28 in-memory client and with a legacy session client. Give each scenario title of the covered requirements its own subtest, including "Client with an empty elicitation object", "Archive form leaves out another caller's shared record", "delete_memory for another caller's shared record", "delete_all on a scope with no owned record" and "Legacy session answers after expiry". Verify with `go test ./internal/server -run TestConsent -v`. Covers: Consent-gated tools ask the user before they mutate; The form names what the call changes; An accepted form runs the call unchanged; A declined or cancelled form changes nothing; A call that changes nothing shows no form; A client without form elicitation keeps today's behavior; Consent works on both protocol generations
- [x] 3.4 Add scenario tests that send hand-built input responses and request states: "Answer without a server request", "Request state from a different call", "Request state from another caller", "Request state just inside its lifetime", "Expired request state". Step the injected clock for the two expiry cases. Verify with `go test ./internal/server -run TestConsentForgedState -v`. Covers: Only an answer to the server's own request counts as consent
- [x] 3.5 Add `TestModelConsentGate`, a rapid state machine against the real store for "Mixed answers over many calls" (design, Test kinds). The model holds live, archived, superseded, expired, scheduled and deleted states, and checks each record by id with `get_memory`. Run it with Qdrant up. Verify with `go test ./internal/server -run TestModelConsentGate -v`. Covers: No sequence of calls mutates without consent
- [x] 3.6 Update the four tool descriptions: if the client supports elicitation, the server asks the user. Run the generator twice. Verify with `task surfaces:gen && git diff --exit-code`. Covers: none
- [x] 3.7 Bind the sorted ids that the preview says the call changes into the request state (design D4), with `PreviewDeleteAll` returning ids. A changed set gets a fresh form, or `consent_declined` on a legacy session, and a refusal with nothing left to change stays a refusal. Verify with `go test ./internal/server -run 'TestConsent|TestModelConsentGate|TestPropertyConsentRequestState' -v`. Covers: A changed record set voids the answer; No sequence of calls mutates without consent
- [x] 3.8 Close the suite review gaps (design D1, D4): a call that changes nothing never reaches a write, a decline or cancel is always a refusal, and a legacy session is told apart by the request `_meta`. Verify with `go test ./internal/server -run 'TestConsent' -v`. Covers: A declined or cancelled form changes nothing; A call that changes nothing shows no form; Consent works on both protocol generations

## 4. Guidance and documentation

- [x] 4.1 Update docs-site `reference/tools.md` for `archive_memory`, `restore_memory`, `delete_memory` and `delete_all`: the form, the `consent_declined` refusal, and the behavior for clients without elicitation. State that a headless agent that cannot answer a form must not declare form elicitation. Add the multi-replica note on `ENGRAM_UI_COOKIE_KEY` to the configure guide. Verify with `task lint:markdown`. Covers: none
- [x] 4.2 Update the `curating-memory` skill: the server can ask the user directly, the skill's consent rule still applies, and the agent reports a `consent_declined` result and never retries it. Run `task skills:vendor`. Verify with `go test ./internal/skills -run TestSkillsEmbedMatchesVendored -v`. Covers: none
- [x] 4.3 Add one sentence on the server-side consent gate to the CLAUDE.md memory contract, next to the archive consent text. Verify with `task lint:markdown`. Covers: none

## 5. Quality gate

- [x] 5.1 Run lint and the tests. Verify with `task`. Covers: none

## Workflow follow-up

- Run the change review before archive.
- After the release ships, call `archive_memory` from Claude Code and make sure that the form appears and that a decline changes nothing.
- Archive the change and verify the archived spec under `openspec/specs/mcp-consent-elicitation/`.
