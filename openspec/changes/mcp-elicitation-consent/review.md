---
verdict: approve
phase: plan
reviewed_at: 2026-11-30T18:21:27+00:00
head: c40a158a47f11c3b8df492964fed4a2fae45edcb
round: 2
next_id: 23
lenses:
  spec-lint: ok
  plan-approach: partial
  plan-fit: ok
  plan-edges: partial
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| propose a change for elicitation (from: open the issues for skills over MCP and elicitation, and events, then let's start proposing a change for each one) | goal | Consent-gated tools ask the user before they mutate; The form names what the call changes; An accepted form runs the call unchanged; A declined or cancelled form changes nothing; A call that changes nothing shows no form; A client without form elicitation keeps today's behavior; Only an answer to the server's own request counts as consent; Consent works on both protocol generations; No sequence of calls mutates without consent |
| If the calling client declares form elicitation, `archive_memory`, `restore_memory`, `delete_memory` and `delete_all` ask the user for consent through a form before they change anything. | what-changes | Consent-gated tools ask the user before they mutate; Consent works on both protocol generations |
| The form names what the call will change: the records that `archive_memory`, `restore_memory` or `delete_memory` will act on (by `short_id` and summary), or the scope that `delete_all` will clear. | what-changes | The form names what the call changes |
| An accepted form runs the call as it runs today. A declined or cancelled form, or a missing answer, changes nothing. A declined or cancelled form fails the call with the new hint code `consent_declined`. | what-changes | An accepted form runs the call unchanged; A declined or cancelled form changes nothing; No sequence of calls mutates without consent |
| If a call changes no record, for example because every id is `not_found` or `already_archived`, the server shows no form. The call returns its outcomes as today. | what-changes | A call that changes nothing shows no form |
| A client that does not declare form elicitation keeps today's behavior. The call runs without a form, and the skill's consent rule stays the only gate. | what-changes | A client without form elicitation keeps today's behavior |
| An answer that the server did not ask for, or an answer for a different call, never counts as consent. | what-changes | Only an answer to the server's own request counts as consent; No sequence of calls mutates without consent |
| The four tool descriptions, the docs-site reference pages and the `curating-memory` skill name the server-side gate. | what-changes | none |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-21 | should-fix | accepted | Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |
| R-22 | should-fix | accepted | Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | b1013d063fab50b05a7ff7cef9bb498d35839a25 | d3589d3cbb7aacbae772e88247b72bbd70c1d821140146af56053b56cbf8f900 | 1e887b0853c0 | changes-requested | 22 | 0 | 0 | 0 |  |
| 2 | plan | check | c40a158a47f11c3b8df492964fed4a2fae45edcb | fa6fb22e48ef1ecf79df3e40a92b8d27f761d0ce4da1cbfa3dbb451f86c4f43a | 9208c8ff7f5a | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The four tool descriptions, the docs-site reference pages and the `curating-memory` skill name"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.75 | The What Changes item on the four tool descriptions, docs-site pages and curating-memory skill has no requirement; only tasks 3.6, 4.1 and 4.2 carry it, so no scenario holds it. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: A call that changes nothing shows no form"],"When a consent-gated call changes no record, the server SHALL send no form and SHALL return the"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.67 | D1 always elicits for delete_all because it resolves only the scope, so a delete_all on a scope where the caller owns no record shows a form, against the requirement that a call that changes nothing shows none. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Accepted without confirm"],"**THEN** no record changes, and the call fails with `field=ids hint=consent_declined`"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.63 | On a legacy session, an accept that leaves the required confirm unset fails go-sdk schema validation inside ServerSession.Elicit, and the middleware returns that error; the handler never runs, so the call cannot fail with field=ids hint=consent_declined. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Accepted without confirm"],"no record changes, and the call fails with `field=ids hint=consent_declined`"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D2 marks confirm required, so go-sdk schema validation refuses an accept with confirm unset before the handler runs; the call fails with a generic error, not consent_declined. |
| R-5 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"classify each id into an outcome before they write."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 and Reuse say archiveMemory/restoreMemory classify each id before writing in internal/server/archive.go. At head, the owner gate and the already-archived check run inside store.ArchiveAs/RestoreAs, under the lock, as part of the write. No read-only owner-gated preview exists to reuse. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"`deleteMemory` already resolves ownership before it deletes."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 says deleteMemory already resolves ownership before it deletes. It only resolves the point id; ownership is checked inside store.Delete with ActionDelete, so the dry ownership check that the 'delete_memory for a record the caller does not own' scenario needs does not exist yet. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I3: The request-state decoder never panics and never verifies a mutated value."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.64 | Go's default base64 decoders map distinct strings to the same bytes, so a request state with changed trailing bits verifies and I3 is false unless the decoder is strict. |
| R-8 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: A call that changes nothing shows no form"],"When a consent-gated call changes no record, the server SHALL send no form"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | No task gives delete_all a no-change check: D1 uses the scope alone, so delete_all on a scope with no owned records shows a form, against the no-form requirement. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Detect form support from the client capabilities"],"The empty object means form mode for backward compatibility in the 2026-07-28 specification."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D3 treats an empty elicitation object as form support, but no scenario or task tests that edge; a check of Form != nil alone would let such a client mutate with no form. |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: The form names what the call changes"],"The form SHALL never name a record that the caller does not own."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.92 | The archive form scenario uses an id another caller owns but not a shared one; a preview read through GetReadable passes a private foreign id test yet names another caller's shared record. |
| R-11 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: delete_memory for a record the caller does not own"],"the server sends no form, and the call fails as it does today, with no sign that the record exists"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.79 | delete_memory today checks ownership only inside store.Delete; the new preview is untested on another caller's shared record, where a readable-based check shows a form for a record the caller cannot delete. |
| R-12 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: Only an answer to the server's own request counts as consent"],"An answer counts as consent if it answers a request that the server issued within the last ten"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | The ten-minute expiry has no planned test on both sides of the limit and no clock seam; the 'Expired request state' case can be met by any far-past expiry. |
| R-13 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Legacy session gets an elicitation request"],"the server sends `elicitation/create` before it writes, and the tool call completes after the client answers"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | On a legacy session go-sdk reinvokes the handler once; a user who answers after expiry gets a fresh input request returned as a contentless non-error result, which reads as success. No task tests it. |
| R-14 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: No sequence of calls mutates without consent"],"This holds for archived, superseded, expired and scheduled records, and"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | The requirement covers archived, superseded, expired and scheduled records, but the TestModelConsentGate model knows only live, archived and deleted, and list checks cannot see recall-hidden records. |
| R-15 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"`archiveMemory` and `restoreMemory` already classify each id into an outcome before they write."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 says archiveMemory already classifies ids before it writes, but the outcome comes from ArchiveAs/RestoreAs, which write. A preview must re-implement that classification, so two copies can drift. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I4: Records of another caller never change, whatever the answers. Enforced: `internal/server/archive.go`."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | scope? deviates-design 0.82 | I4 names internal/server/archive.go as the place that keeps other callers' records unchanged. That file says it must never hold an ownership check. The store's getWritable gate enforces it. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"`TestModelConsentGate` follows the rapid model tests in `internal/server/model_derived_test.go`."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.77 | Reuse cites internal/server/model_derived_test.go for the rapid model tests, but that file holds lane-parity fixtures and no rapid test. The rapid TestModel* tests are in other model_*_test.go files. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"A headless agent that cannot elicit must not declare the capability."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.85 | The headless-client risk is mitigated by a rule that a headless agent must not declare the capability, but no task documents that rule anywhere. |
| R-19 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D4: A signed, bound, expiring request state"],"a SHA-256 hash of the canonical tool arguments,"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | Argument binding rests on the canonical-argument hash, but the planned property test starts from a hash, so a canonicalizer that merges distinct id lists passes it. |
| R-20 | 1 | 1 | suggestion | in-change |  | ["path","internal/webauth/csrf.go",30] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | scope? beyond-scope 0.61 | The request-state key derivation repeats DeriveCSRFKey with another info label, and the HMAC tag and verify repeat CSRFSigner. The design names neither as reused. |
| R-21 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-approach partial"] | accepted | ticket: none; reason: Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |  |  | lens plan-approach reported partial, gaps: 1 |
| R-22 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-edges partial"] | accepted | ticket: none; reason: Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |  |  | lens plan-edges reported partial, gaps: 1 |
