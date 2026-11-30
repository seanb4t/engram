# Tasks

## 1. Prerequisite

- [ ] 1.1 Make sure that go-sdk v1.9.0 is merged on `main` (the Renovate upgrade). Verify that `rg -n 'modelcontextprotocol/go-sdk v1.9' go.mod` prints one line.

## 2. Consent request state

- [ ] 2.1 Add the signed request-state helper (design D4). It binds tool, owner, argument hash and request id, and it expires after ten minutes. Its key derives from `ENGRAM_UI_COOKIE_KEY` or a random startup key. Verify with `go test ./internal/server -run 'TestPropertyConsentRequestState' -v` and its `--- PASS: TestPropertyConsentRequestState` line.
- [ ] 2.2 Add `FuzzConsentRequestState` for the decoder. Verify with `go test ./internal/server -run '^$' -fuzz FuzzConsentRequestState -fuzztime 30s` with no failure.
- [ ] 2.3 Add the `consent_declined` hint code to the rejection envelope vocabulary and to docs-site `reference/errors.md`, marked as MCP-only. Verify that the hint-code table test passes with `-v` and that `task lint:markdown` is clean.

## 3. Consent step in the four MCP tools

- [ ] 3.1 Expose a read-only preview of the archive and restore outcomes (design D1). Expose the `delete_memory` ownership resolution without a write. Verify with the existing archive, restore and delete tests passing with `-v`.
- [ ] 3.2 Add the consent step (design D2, D3): form detection from the client capabilities, the `confirm` form with the record or scope message, and the accept, decline and cancel handling. Wire it into `archive_memory`, `restore_memory`, `delete_memory` and `delete_all`. Verify with the scenario tests in 3.3.
- [ ] 3.3 Add scenario tests with a 2026-07-28 in-memory client and with a legacy session client, one subtest per spec scenario title listed below. Verify each `--- PASS:` line with `go test ./internal/server -run 'TestConsent' -v`.
  - "archive_memory asks first", "delete_all asks first", "delete_memory asks first", "restore_memory asks first"
  - "Archive form lists only the caller's records that change", "delete_all form names the scope"
  - "Accepted archive", "Accepted delete_all"
  - "Declined archive", "Cancelled delete_all", "Declined delete_memory", "Accepted without confirm"
  - "Every id is not found", "Every id is already archived", "delete_memory for a record the caller does not own"
  - "Client without elicitation archives", "Client with only URL elicitation deletes"
  - "2026-07-28 call gets an input-required result", "Legacy session gets an elicitation request"
- [ ] 3.4 Add scenario tests that send hand-built input responses and request states: "Answer without a server request", "Request state from a different call", "Request state from another caller", "Expired request state". Verify each `--- PASS:` line with `-v`.
- [ ] 3.5 Add `TestModelConsentGate` (design, Test kinds), a rapid state machine against the real store for "Mixed answers over many calls". Verify with `go test ./internal/server -run TestModelConsentGate -v` and its `--- PASS:` line, with Qdrant running.
- [ ] 3.6 Update the four tool descriptions: if the client supports elicitation, the server asks the user. Run `task surfaces:gen` and verify that `git diff --exit-code` is clean after a second run.

## 4. Guidance and documentation

- [ ] 4.1 Update docs-site `reference/tools.md` for `archive_memory`, `restore_memory`, `delete_memory` and `delete_all`: the form, the `consent_declined` refusal, and the behavior for clients without elicitation. Add the multi-replica note on `ENGRAM_UI_COOKIE_KEY` to the configure guide. Verify that `task lint:markdown` is clean.
- [ ] 4.2 Update the `curating-memory` skill: the server can ask the user directly, the skill's consent rule still applies, and the agent reports a `consent_declined` result and never retries it. Run `task skills:vendor` and verify that `TestSkillsEmbedMatchesVendored` passes with `-v`.
- [ ] 4.3 Add one sentence on the server-side consent gate to the CLAUDE.md memory contract, next to the archive consent text. Verify by review of the diff.

## 5. Quality gate

- [ ] 5.1 Run `task` (lint and test). Verify that it exits 0.

## Workflow follow-up

- Run the change review before archive.
- After the release ships, call `archive_memory` from Claude Code and make sure that the form appears and that a decline changes nothing.
- Archive the change and verify the archived spec under `openspec/specs/mcp-consent-elicitation/`.
