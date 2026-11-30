---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-11-30T20:25:13+00:00
head: c3aca55e168b87092165baef10c1faebac643eeb
round: 3
next_id: 58
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-23 | verify | blocker | in-change | Task 5.1 is not done in tasks.md. verification-runs.txt records `task` with exit 0, so only the box is left open. | tasks.md > 5. Quality gate — "- [ ] 5.1 Run lint and the tests. Verify with `task`. Covers: none" | Tick 5.1 in tasks.md, since the recorded `task` run exited 0. If the code changes after that run, run `task` again first. |  |  | unmet-requirement |
| R-57 | verify | blocker | in-change | the requirement 'An accepted form runs the call unchanged' is PARTIAL: The code calls the unchanged core method after an accept, and 'Accepted delete_all' is asserted. The only test of 'Accepted archive' does not check that results follow the caller's id order (ver-2). | review > requirement — "An accepted form runs the call unchanged" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-24 | verify | should-fix | in-change | The 'Accepted archive' subtest passes ids (b, a) but checks only the outcome words, both 'archived'. It cannot fail if the result lists the ids in another order, but the scenario requires the caller's order. | internal/server/consent_scenarios_test.go:366 — "res := c.tool(t, "archive_memory", ids(b, a))" | Decode the result ids too and assert that they equal [b.ID, a.ID] in that order, each with outcome archived. |  |  | false-test |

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
| 3 | implementation | pass | c3aca55e168b87092165baef10c1faebac643eeb | 46221778ba63c926a3a8d2cd46806c5c606f07a5754c9c62acc0c14e5d787156 | cafa017dbeb4 | changes-requested | 3 | 0 | 0 | 0 |  |

## Judge

judge: 4 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Consent-gated tools ask the user before they mutate | MET | internal/server/tools.go:3269 — "if pending, err := d.archiveConsent(ctx, req, c, "archive_memory", "archive", a, d.st.PreviewArchive); pending != nil \|\|"; internal/server/consent.go:241 — "InputRequests: mcp.InputRequestMap{requestID: &mcp.ElicitParams{"; internal/server/consent_scenarios_test.go:301 — "if openState != g.before {" |  | 3 |
| The form names what the call changes | MET | internal/server/consent.go:314 — "if res.Outcome == store.ArchiveOutcomeChanged && !seen[id] {"; internal/store/preview.go:50 — "cur, err = s.getWritable(ctx, id, subj, authz.ActionArchive)"; internal/server/consent_scenarios_test.go:346 — "if strings.Contains(form, shared.ShortID) \|\| strings.Contains(form, shared.Summary) {" |  | 3 |
| An accepted form runs the call unchanged | PARTIAL | internal/server/consent.go:218 — "return nil, nil"; internal/server/consent_scenarios_test.go:368 — "if got := strings.Join(outcomes(t, res), ","); got != "archived,archived" {"; internal/server/consent_scenarios_test.go:381 — "if got := resultText(res); got != "scope cleared" {" | The code calls the unchanged core method after an accept, and 'Accepted delete_all' is asserted. The only test of 'Accepted archive' does not check that results follow the caller's id order (ver-2). | 3 |
| A declined or cancelled form changes nothing | MET | internal/server/consent.go:220 — "return nil, consentRefusal(call.field, "the user declined the request")"; internal/server/consent.go:263 — "return argErrf(classPrecondition, HintConsentDeclined, field, "%s; nothing changed", why)"; internal/server/consent_scenarios_test.go:313 — "wantRefusal(t, c.tool(t, g.tool, g.args(e, m)), g.field)" |  | 3 |
| A call that changes nothing shows no form | MET | internal/server/consent.go:357 — "if len(targets) == 0 {"; internal/store/preview.go:74 — "return s.getWritable(ctx, id, subj, authz.ActionDelete)"; internal/server/consent_scenarios_test.go:413 — "wantForms(t, c, 0)" |  | 3 |
| A client without form elicitation keeps today's behavior | MET | internal/server/consent.go:169 — "return caps.Elicitation.Form != nil \|\| caps.Elicitation.URL == nil"; internal/server/consent_scenarios_test.go:456 — "o.Capabilities = &mcp.ClientCapabilities{Elicitation: &mcp.ElicitationCapabilities{}}"; internal/server/consent_scenarios_test.go:448 — "wantForms(t, c, 0)" |  | 3 |
| Only an answer to the server's own request counts as consent | MET | internal/server/consent.go:146 — "if err := json.Unmarshal(payload, &st); err != nil \|\| st.consentBinding != b {"; internal/server/consent.go:149 — "if s.now().UnixNano() >= st.Expires {"; internal/server/consent_scenarios_test.go:633 — "{name: "Request state just inside its lifetime", age: consentStateTTL - time.Second, restore: true},"; internal/server/consent_test.go:62 — "if got != want {" |  | 3 |
| A changed record set voids the answer | MET | internal/server/consent.go:195 — "slices.Sort(targets)"; internal/server/consent.go:228 — "if legacySession(req) {"; internal/server/consent_scenarios_test.go:613 — "wantFreshForm(t, retry(t, c, "delete_all", args, first), first)"; internal/server/consent_scenarios_test.go:496 — "wantRefusal(t, c.tool(t, "archive_memory", ids(named, later)), "ids")" |  | 3 |
| Consent works on both protocol generations | MET | internal/server/consent.go:247 — "RequestState: state,"; internal/server/consent_scenarios_test.go:470 — "if !res.NeedsInput() \|\| len(res.InputRequests) != 1 \|\| res.RequestState == "" {"; internal/server/consent_scenarios_test.go:506 — "wantRefusal(t, c.tool(t, "archive_memory", ids(m)), "ids")" |  | 3 |
| No sequence of calls mutates without consent | MET | internal/server/consent.go:214 — "if verdict == consentStateValid {"; internal/server/model_consent_test.go:178 — "res := m.call(t, r.owner, &mcp.CallToolParams{Name: "get_memory", Arguments: map[string]any{"id": r.id}})"; internal/server/model_consent_test.go:193 — "if (got.ArchivedAt != nil) != r.archived \|\| (got.SupersededBy != nil) != r.superseded {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| archive_memory asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/archive_memory asks first; TestConsentForgedState/Records changed since the form (one input request for two records) | covered | pass | 3 |
| delete_all asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all asks first | covered | pass | 3 |
| delete_memory asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory asks first | covered | pass | 3 |
| restore_memory asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/restore_memory asks first | covered | pass | 3 |
| Archive form lists only the caller's records that change | internal/server/consent_scenarios_test.go: TestConsent/<version>/Archive form lists only the caller's records that change | covered | pass | 3 |
| Archive form leaves out another caller's shared record | internal/server/consent_scenarios_test.go: TestConsent/<version>/Archive form leaves out another caller's shared record | covered | pass | 3 |
| delete_all form names the scope | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all form names the scope | covered | pass | 3 |
| Accepted archive | internal/server/consent_scenarios_test.go: TestConsent/<version>/Accepted archive | partial | pass | 3 |
| Accepted delete_all | internal/server/consent_scenarios_test.go: TestConsent/<version>/Accepted delete_all | covered | pass | 3 |
| Declined archive | internal/server/consent_scenarios_test.go: TestConsent/<version>/archive_memory decline changes nothing | covered | pass | 3 |
| Cancelled delete_all | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all cancel changes nothing | covered | pass | 3 |
| Declined delete_memory | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory decline changes nothing | covered | pass | 3 |
| Declined restore_memory | internal/server/consent_scenarios_test.go: TestConsent/<version>/restore_memory decline changes nothing | covered | pass | 3 |
| Every id is not found | internal/server/consent_scenarios_test.go: TestConsent/<version>/Every id is not found | covered | pass | 3 |
| Every id is already archived | internal/server/consent_scenarios_test.go: TestConsent/<version>/Every id is already archived | covered | pass | 3 |
| delete_memory for a record the caller does not own | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory for a record the caller does not own | covered | pass | 3 |
| delete_memory for another caller's shared record | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory for another caller's shared record | covered | pass | 3 |
| delete_all on a scope with no owned record | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all on a scope with no owned record | covered | pass | 3 |
| Client without elicitation archives | internal/server/consent_scenarios_test.go: TestConsent/<version>/Client without elicitation archives | covered | pass | 3 |
| Client with only URL elicitation deletes | internal/server/consent_scenarios_test.go: TestConsent/<version>/Client with only URL elicitation deletes | covered | pass | 3 |
| Client with an empty elicitation object | internal/server/consent_scenarios_test.go: TestConsent/<version>/Client with an empty elicitation object | covered | pass | 3 |
| Answer without a server request | internal/server/consent_scenarios_test.go: TestConsentForgedState/Answer without a server request | covered | pass | 3 |
| Request state from a different call | internal/server/consent_scenarios_test.go: TestConsentForgedState/Request state from a different call | covered | pass | 3 |
| Request state from another caller | internal/server/consent_scenarios_test.go: TestConsentForgedState/Request state from another caller | covered | pass | 3 |
| Request state just inside its lifetime | internal/server/consent_scenarios_test.go: TestConsentForgedState/Request state just inside its lifetime | covered | pass | 3 |
| Expired request state | internal/server/consent_scenarios_test.go: TestConsentForgedState/Expired request state | covered | pass | 3 |
| Records changed since the form | internal/server/consent_scenarios_test.go: TestConsentForgedState/Records changed since the form | covered | pass | 3 |
| delete_all scope changed since the form | internal/server/consent_scenarios_test.go: TestConsentForgedState/delete_all scope changed since the form | covered | pass | 3 |
| Declined after the records stopped changing | internal/server/consent_scenarios_test.go: TestConsentForgedState/Declined after the records stopped changing | covered | pass | 3 |
| Legacy session sees the records change | internal/server/consent_scenarios_test.go: TestConsent/Legacy session sees the records change | covered | pass | 3 |
| 2026-07-28 call gets an input-required result | internal/server/consent_scenarios_test.go: TestConsent/2026-07-28 call gets an input-required result | covered | pass | 3 |
| Legacy session gets an elicitation request | internal/server/consent_scenarios_test.go: TestConsent/Legacy session gets an elicitation request | covered | pass | 3 |
| Legacy session answers after expiry | internal/server/consent_scenarios_test.go: TestConsent/Legacy session answers after expiry | covered | pass | 3 |
| Mixed answers over many calls | internal/server/model_consent_test.go: TestModelConsentGate | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `rg -n 'modelcontextprotocol/go-sdk v1.9' go.mod`
- exit 0: `go test ./internal/webauth -v`
- exit 0: `go test ./internal/server -run TestPropertyConsentRequestState -v`
- exit 0: `go test ./internal/server -run '^$' -fuzz FuzzConsentRequestState -fuzztime 30s`
- exit 0: `go test ./internal/server -run TestArgError -v`
- exit 0: `go test ./internal/store -run 'TestStorePreviewMatchesWrite|TestArchive|TestRestore|TestDelete' -v`
- exit 0: `go build ./...`
- exit 0: `go test ./internal/server -run TestConsent -v`
- exit 0: `go test ./internal/server -run TestConsentForgedState -v`
- exit 0: `go test ./internal/server -run TestModelConsentGate -v`
- exit 0: `task surfaces:gen && git diff --exit-code`
- exit 0: `go test ./internal/server -run 'TestConsent|TestModelConsentGate|TestPropertyConsentRequestState' -v`
- exit 0: `task lint:markdown`
- exit 0: `go test ./internal/skills -run TestSkillsEmbedMatchesVendored -v`
- exit 0: `task`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^archive_memory_asks_first$"  # TestConsent/<version>/archive_memory asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Records_changed_since_the_form$"  # TestConsentForgedState/Records changed since the form`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_all_asks_first$"  # TestConsent/<version>/delete_all asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_memory_asks_first$"  # TestConsent/<version>/delete_memory asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^restore_memory_asks_first$"  # TestConsent/<version>/restore_memory asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Archive_form_lists_only_the_caller's_records_that_change$"  # TestConsent/<version>/Archive form lists only the caller's records that change`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Archive_form_leaves_out_another_caller's_shared_record$"  # TestConsent/<version>/Archive form leaves out another caller's shared record`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_all_form_names_the_scope$"  # TestConsent/<version>/delete_all form names the scope`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Accepted_archive$"  # TestConsent/<version>/Accepted archive`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Accepted_delete_all$"  # TestConsent/<version>/Accepted delete_all`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^archive_memory_decline_changes_nothing$"  # TestConsent/<version>/archive_memory decline changes nothing`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_all_cancel_changes_nothing$"  # TestConsent/<version>/delete_all cancel changes nothing`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_memory_decline_changes_nothing$"  # TestConsent/<version>/delete_memory decline changes nothing`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^restore_memory_decline_changes_nothing$"  # TestConsent/<version>/restore_memory decline changes nothing`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Every_id_is_not_found$"  # TestConsent/<version>/Every id is not found`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Every_id_is_already_archived$"  # TestConsent/<version>/Every id is already archived`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_memory_for_a_record_the_caller_does_not_own$"  # TestConsent/<version>/delete_memory for a record the caller does not own`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_memory_for_another_caller's_shared_record$"  # TestConsent/<version>/delete_memory for another caller's shared record`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_all_on_a_scope_with_no_owned_record$"  # TestConsent/<version>/delete_all on a scope with no owned record`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Client_without_elicitation_archives$"  # TestConsent/<version>/Client without elicitation archives`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Client_with_only_URL_elicitation_deletes$"  # TestConsent/<version>/Client with only URL elicitation deletes`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Client_with_an_empty_elicitation_object$"  # TestConsent/<version>/Client with an empty elicitation object`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Answer_without_a_server_request$"  # TestConsentForgedState/Answer without a server request`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Request_state_from_a_different_call$"  # TestConsentForgedState/Request state from a different call`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Request_state_from_another_caller$"  # TestConsentForgedState/Request state from another caller`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Request_state_just_inside_its_lifetime$"  # TestConsentForgedState/Request state just inside its lifetime`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Expired_request_state$"  # TestConsentForgedState/Expired request state`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^delete_all_scope_changed_since_the_form$"  # TestConsentForgedState/delete_all scope changed since the form`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Declined_after_the_records_stopped_changing$"  # TestConsentForgedState/Declined after the records stopped changing`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^Legacy_session_sees_the_records_change$"  # TestConsent/Legacy session sees the records change`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^2026-07-28_call_gets_an_input-required_result$"  # TestConsent/2026-07-28 call gets an input-required result`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^Legacy_session_gets_an_elicitation_request$"  # TestConsent/Legacy session gets an elicitation request`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^Legacy_session_answers_after_expiry$"  # TestConsent/Legacy session answers after expiry`
- exit 0: `go test ./internal/server -v -run "^TestModelConsentGate$"  # TestModelConsentGate`

## Dropped

None.

## Lens notes

- verify: unlisted-edge: when the record set shrinks to empty while a form is open and the user accepts, the gate calls the core method, which changes nothing and returns success, not a new form or consent_declined. D4 states this rule, but the requirement 'A changed record set voids the answer' does not exclude the empty set. Nothing mutates, so this is no blocker.
- verify: cmd/engram/serve.go now decodes ENGRAM_UI_COOKIE_KEY with the web UI off too, so a malformed key that the server used to ignore now stops startup. The configure guide states it, but design.md and the proposal's Impact list do not.
- verify: Invariants I1-I5 checked: consent.go enforces I1-I3 (strict decoder, CR/LF reject, binding compare, expiry). getWritable in internal/store/store.go enforces I4, and preview.go shares archiveOutcome/restoreOutcome and getWritable with the writes for I5. Each named test exists and passed in verification-runs.txt.
- verify: Every R-row of prior.json is fixed or accepted. The cited defects are gone at head: the field-less form (D2), the PreviewDeleteAll id set, the strict decoder, the empty-object detection, shared-record previews, the injected clock and the legacy late-answer refusal.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The four tool descriptions, the docs-site reference pages and the `curating-memory` skill name"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.75 | The What Changes item on the four tool descriptions, docs-site pages and curating-memory skill has no requirement; only tasks 3.6, 4.1 and 4.2 carry it, so no scenario holds it. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: A call that changes nothing shows no form"],"When a consent-gated call changes no record, the server SHALL send no form and SHALL return the"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.67 | D1 always elicits for delete_all because it resolves only the scope, so a delete_all on a scope where the caller owns no record shows a form, against the requirement that a call that changes nothing shows none. |
| R-3 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Accepted without confirm"],"**THEN** no record changes, and the call fails with `field=ids hint=consent_declined`"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.63 | On a legacy session, an accept that leaves the required confirm unset fails go-sdk schema validation inside ServerSession.Elicit, and the middleware returns that error; the handler never runs, so the call cannot fail with field=ids hint=consent_declined. |
| R-4 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Accepted without confirm"],"no record changes, and the call fails with `field=ids hint=consent_declined`"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D2 marks confirm required, so go-sdk schema validation refuses an accept with confirm unset before the handler runs; the call fails with a generic error, not consent_declined. |
| R-5 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"classify each id into an outcome before they write."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 and Reuse say archiveMemory/restoreMemory classify each id before writing in internal/server/archive.go. At head, the owner gate and the already-archived check run inside store.ArchiveAs/RestoreAs, under the lock, as part of the write. No read-only owner-gated preview exists to reuse. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"`deleteMemory` already resolves ownership before it deletes."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 says deleteMemory already resolves ownership before it deletes. It only resolves the point id; ownership is checked inside store.Delete with ActionDelete, so the dry ownership check that the 'delete_memory for a record the caller does not own' scenario needs does not exist yet. |
| R-7 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I3: The request-state decoder never panics and never verifies a mutated value."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.64 | Go's default base64 decoders map distinct strings to the same bytes, so a request state with changed trailing bits verifies and I3 is false unless the decoder is strict. |
| R-8 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: A call that changes nothing shows no form"],"When a consent-gated call changes no record, the server SHALL send no form"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | No task gives delete_all a no-change check: D1 uses the scope alone, so delete_all on a scope with no owned records shows a form, against the no-form requirement. |
| R-9 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Detect form support from the client capabilities"],"The empty object means form mode for backward compatibility in the 2026-07-28 specification."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D3 treats an empty elicitation object as form support, but no scenario or task tests that edge; a check of Form != nil alone would let such a client mutate with no form. |
| R-10 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: The form names what the call changes"],"The form SHALL never name a record that the caller does not own."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.92 | The archive form scenario uses an id another caller owns but not a shared one; a preview read through GetReadable passes a private foreign id test yet names another caller's shared record. |
| R-11 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: delete_memory for a record the caller does not own"],"the server sends no form, and the call fails as it does today, with no sign that the record exists"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.79 | delete_memory today checks ownership only inside store.Delete; the new preview is untested on another caller's shared record, where a readable-based check shows a form for a record the caller cannot delete. |
| R-12 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: Only an answer to the server's own request counts as consent"],"An answer counts as consent if it answers a request that the server issued within the last ten"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | The ten-minute expiry has no planned test on both sides of the limit and no clock seam; the 'Expired request state' case can be met by any far-past expiry. |
| R-13 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Legacy session gets an elicitation request"],"the server sends `elicitation/create` before it writes, and the tool call completes after the client answers"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | On a legacy session go-sdk reinvokes the handler once; a user who answers after expiry gets a fresh input request returned as a contentless non-error result, which reads as success. No task tests it. |
| R-14 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: No sequence of calls mutates without consent"],"This holds for archived, superseded, expired and scheduled records, and"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | The requirement covers archived, superseded, expired and scheduled records, but the TestModelConsentGate model knows only live, archived and deleted, and list checks cannot see recall-hidden records. |
| R-15 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"`archiveMemory` and `restoreMemory` already classify each id into an outcome before they write."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 says archiveMemory already classifies ids before it writes, but the outcome comes from ArchiveAs/RestoreAs, which write. A preview must re-implement that classification, so two copies can drift. |
| R-16 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I4: Records of another caller never change, whatever the answers. Enforced: `internal/server/archive.go`."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | scope? deviates-design 0.82 | I4 names internal/server/archive.go as the place that keeps other callers' records unchanged. That file says it must never hold an ownership check. The store's getWritable gate enforces it. |
| R-17 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"`TestModelConsentGate` follows the rapid model tests in `internal/server/model_derived_test.go`."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.77 | Reuse cites internal/server/model_derived_test.go for the rapid model tests, but that file holds lane-parity fixtures and no rapid test. The rapid TestModel* tests are in other model_*_test.go files. |
| R-18 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"A headless agent that cannot elicit must not declare the capability."] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.85 | The headless-client risk is mitigated by a rule that a headless agent must not declare the capability, but no task documents that rule anywhere. |
| R-19 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D4: A signed, bound, expiring request state"],"a SHA-256 hash of the canonical tool arguments,"] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | Argument binding rests on the canonical-argument hash, but the planned property test starts from a hash, so a canonicalizer that merges distinct id lists passes it. |
| R-20 | 1 | 3 | suggestion | in-change |  | ["path","internal/webauth/csrf.go",30] | fixed | 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | scope? beyond-scope 0.61 | The request-state key derivation repeats DeriveCSRFKey with another info label, and the HMAC tag and verify repeat CSRFSigner. The design names neither as reused. |
| R-21 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-approach partial"] | accepted | ticket: none; reason: Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |  |  | lens plan-approach reported partial, gaps: 1 |
| R-22 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-edges partial"] | accepted | ticket: none; reason: Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |  |  | lens plan-edges reported partial, gaps: 1 |
| R-23 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","5. Quality gate"],"- [ ] 5.1 Run lint and the tests. Verify with `task`. Covers: none"] | fixed | d0157a883c860637aded0ac657132c9f8d9b0dba | 3 |  |  | Task 5.1 is not done in tasks.md. verification-runs.txt records `task` with exit 0, so only the box is left open. |
| R-24 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/server/consent_scenarios_test.go",366] | fixed | d0157a883c860637aded0ac657132c9f8d9b0dba | 3 |  |  | The 'Accepted archive' subtest passes ids (b, a) but checks only the outcome words, both 'archived'. It cannot fail if the result lists the ids in another order, but the scenario requires the caller's order. |
| R-57 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"An accepted form runs the call unchanged"] | fixed | d0157a883c860637aded0ac657132c9f8d9b0dba | 3 |  |  | the requirement 'An accepted form runs the call unchanged' is PARTIAL: The code calls the unchanged core method after an accept, and 'Accepted delete_all' is asserted. The only test of 'Accepted archive' does not check that results follow the caller's id order (ver-2). |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 5cb39ffaeda09b9343cfaebd47bcc924de1b3609 |
| charts/engram/values.yaml | a058994cd2192f8b47873cdf5a82ad32b6c8bd96 |
| cmd/engram/serve.go | 3a69d8ba51836c1416ad95afd4e048e76a0283ab |
| docs-site/src/content/docs/guides/configure.md | d512317f08939bac258ce7c05c587af76c5d579f |
| docs-site/src/content/docs/guides/upgrade.md | 9142c143e7820834af738e1499819ccfdad44a32 |
| docs-site/src/content/docs/reference/errors.md | c8d16bd88a329d4863da99045172761869f5c426 |
| docs-site/src/content/docs/reference/tools.md | aeb56a7e494b9f1de4b03886a340abad61d64182 |
| go.mod | 5760ecf8c30d524c0a43c46bda4a1917af21e791 |
| go.sum | f0a4d8caa3d62ac558f2cda28a4b91a393fa016f |
| internal/server/argerror.go | 334217e473846347e715e7ab8d356fc485d1c689 |
| internal/server/consent.go | 6492649072dd75286d9913fbfee2a5020628623c |
| internal/server/consent_scenarios_test.go | 788d841c6f5f0debeefc6d6f84103bc19449dd37 |
| internal/server/consent_test.go | 8401aa6b7e495ecfd5f6a762cb12bfa8e49f37c6 |
| internal/server/fakestore_test.go | 298709ee1b08c0ed475de09fd9e03b34454f2eec |
| internal/server/hiddencount_test.go | 04b40948be629ade15226351be46a00c29b43a48 |
| internal/server/model_consent_test.go | 9254976717d693fc79a1ebcd0d2b92b1a95da61d |
| internal/server/store_iface.go | 57199fd4bfbd3186844f80a51a2751398c335780 |
| internal/server/tags_test.go | 4d1a11b8250157907527c5de809b5023916b49a3 |
| internal/server/tools.go | 0e04e3f43d8268a565b743f524dde1f5c6d214b6 |
| internal/skills/data/curating-memory/SKILL.md | 062c68d7fd58f8ac1bd1e0773b86ff910b900817 |
| internal/store/preview.go | 3e74a94d15e775608d29e77b1a36d47888c5ca20 |
| internal/store/preview_test.go | 386c993cab6a34502e42188183e2cb9def7fba46 |
| internal/store/schemaversion_recallgate_test.go | 45611df35622525600d814bfc763de39b0c014ea |
| internal/store/spine.go | 872923e7998a47f7ae173756f82af5e81ac09641 |
| internal/store/store.go | f54d616377013c0dd3866d8a7277acc25e175bb1 |
| internal/webauth/csrf.go | 730ad3ae8e064313de3e566a5c0e87d3e574d34a |
| internal/webauth/csrf_test.go | 797a82e4e6d4fb98de34ea4acc256936bcaf4d46 |
| openspec/changes/mcp-elicitation-consent/.openspec.yaml | 004b30b04944de31f4c51d5c5330eb664585fd06 |
| openspec/changes/mcp-elicitation-consent/clarify.md | fc8267336b7fa0701f09a25a48127e527aa86978 |
| openspec/changes/mcp-elicitation-consent/design.md | 053a23094c811eca25d55ffbc6a9031efb2775d3 |
| openspec/changes/mcp-elicitation-consent/proposal.md | 34b5f72dbc8674a632cf3eab67adb341c3405c52 |
| openspec/changes/mcp-elicitation-consent/specs/mcp-consent-elicitation/spec.md | 3c97946d25226ca84d31e2f4cb9f80ec357d4b69 |
| openspec/changes/mcp-elicitation-consent/tasks.md | sha256:3c772dbed372e5a9925032b3c5c74f7acb907344b54c6f358efce0cd580cba60 |
| openspec/config.yaml | d5dcdf6049da5e22bea9e972357a0dab5e20ac11 |
| openspec/review.json | absent |
| skill/engram/skills/curating-memory/SKILL.md | 062c68d7fd58f8ac1bd1e0773b86ff910b900817 |

## Plan review (2026-11-30)

Verdict approve at head c40a158a47f11c3b8df492964fed4a2fae45edcb.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
