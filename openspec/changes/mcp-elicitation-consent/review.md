---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-11-30T21:56:03+00:00
head: 42bf7521ea62ae467302066d9572c8de621ce99c
round: 5
next_id: 63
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
| R-61 | verify | blocker | in-change | the requirement 'A declined or cancelled form changes nothing' is PARTIAL: The code refuses before any read or write, and five scenarios are asserted with state checks. The only test of 'Cancel after the form expired' checks the refusal but not that no record changed (ver-1). | review > requirement — "A declined or cancelled form changes nothing" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-62 | verify | blocker | in-change | the requirement 'A call that changes nothing shows no form' is PARTIAL: The code returns today's results and never reaches a write (TestConsentNothingToChangeNeverWrites), and both archive rows assert the exact outcomes. The two delete_memory rows do not assert today's failure (ver-2), and the delete_all row does not assert 'scope cleared' (ver-3). | review > requirement — "A call that changes nothing shows no form" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-58 | verify | should-fix | in-change | The only test of 'Cancel after the form expired' asserts the refusal but never checks that the seeded record still exists, so it passes if delete_all ran before refusing. | internal/server/consent_gate_test.go:200 — "e.seed(t, seedOpts{owner: "alice"})" | Keep the record that line 200 seeds and assert e.wantStates(t, "live", m) after wantRefusal, for each spoil case. |  |  | false-test |
| R-59 | verify | should-fix | in-change | The two delete_memory no-form rows assert only isError and that the text lacks 'consent'; neither checks the call fails as it does today (the not-found error echoing only the input), so a gate error that reveals the record would pass. | internal/server/consent_scenarios_test.go:449 — "if res.IsError != tc.isError {" | Make the same delete_memory call from a client with no elicitation capability and assert the two result texts are equal, or assert the exact not-found text naming only the input id. |  | severity? blocker 0.65 | false-test |
| R-60 | verify | should-fix | in-change | The 'delete_all on a scope with no owned record' row sets no outcome, so the test checks only that the call is not an error and never that the result is today's 'scope cleared'. | internal/server/consent_scenarios_test.go:433 — "{name: "delete_all on a scope with no owned record", tool: "delete_all", seed: seedOpts{owner: "bob"}}," | Assert resultText(res) == "scope cleared" for the delete_all row, or compare it with the same call from a client without elicitation. |  |  | false-test |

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
| 4 | implementation | retry | 00eba52736754e9d87b5238e84d98354fe9d84e7 | f8351bdd0506fc2ca64d689380db0c991ff2a3a44e4e4fde0bb2f3d8d3572e37 | cafa017dbeb4 | approve | 0 | 0 | 0 | 23 |  |
| 5 | implementation | pass | 42bf7521ea62ae467302066d9572c8de621ce99c | a8a3f3ea862165e32b52990eb2ac2108d6cd75fed9e4d2b9d93d8f8a51731d64 | daacd7dba823 | changes-requested | 5 | 0 | 0 | 0 |  |

## Judge

judge: 6 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Consent-gated tools ask the user before they mutate | MET | internal/server/tools.go:3275 — "if reply, err := d.archiveConsent(ctx, req, c, "archive_memory", "archive", outcomeAlreadyArchived, a, d.st.PreviewArchi"; internal/server/consent.go:257 — "return &mcp.CallToolResult{"; internal/server/consent_scenarios_test.go:328 — "if want := slices.Repeat([]string{g.before}, len(targets)); !slices.Equal(open, want) {" |  | 5 |
| The form names what the call changes | MET | internal/server/consent.go:367 — "lines = append(lines, d.consentRecordLine(m))"; internal/store/preview.go:50 — "cur, err = s.getWritable(ctx, id, subj, authz.ActionArchive)"; internal/server/consent_scenarios_test.go:377 — "if strings.Contains(form, shared.ShortID) \|\| strings.Contains(form, shared.Summary) {"; internal/server/consent_gate_test.go:366 — "case n > consentFormMaxRecords && (len(got) != consentFormMaxRecords+2 \|\| got[len(got)-1] != "and "+strconv.Itoa(n-conse" |  | 5 |
| An accepted form runs the call unchanged | MET | internal/server/tools.go:3279 — "rs, err := d.archiveMemory(ctx, c, a)"; internal/server/consent_scenarios_test.go:403 — "if got := results(t, res); !slices.Equal(got, want) {"; internal/server/consent_scenarios_test.go:416 — "if got := resultText(res); got != "scope cleared" {" |  | 5 |
| A declined or cancelled form changes nothing | PARTIAL | internal/server/consent.go:404 — "if err := refusedAnswer(req, "scope"); err != nil {"; internal/server/consent_scenarios_test.go:344 — "wantRefusal(t, c.tool(t, g.tool, g.args(e, m)), g.field)"; internal/server/consent_gate_test.go:207 — "wantRefusal(t, res, "scope")" | The code refuses before any read or write, and five scenarios are asserted with state checks. The only test of 'Cancel after the form expired' checks the refusal but not that no record changed (ver-1). | 5 |
| A call that changes nothing shows no form | PARTIAL | internal/server/consent.go:415 — "return &gateReply{result: textResult("scope cleared")}, nil"; internal/server/consent.go:394 — "return nil, fmt.Errorf("%w: %s", store.ErrNotFound, a.ID)"; internal/server/consent_scenarios_test.go:452 — "if tc.isError && strings.Contains(resultText(res), "consent") {" | The code returns today's results and never reaches a write (TestConsentNothingToChangeNeverWrites), and both archive rows assert the exact outcomes. The two delete_memory rows do not assert today's failure (ver-2), and the delete_all row does not assert 'scope cleared' (ver-3). | 5 |
| A client without form elicitation keeps today's behavior | MET | internal/server/consent.go:172 — "return caps.Elicitation.Form != nil \|\| caps.Elicitation.URL == nil"; internal/server/consent_scenarios_test.go:482 — "wantOK(t, c.tool(t, "delete_memory", map[string]any{"id": m.ID}))"; internal/server/consent_scenarios_test.go:494 — "wantForms(t, c, 1)" |  | 5 |
| Only an answer to the server's own request counts as consent | MET | internal/server/consent.go:152 — "if s.now().UnixNano() >= st.Expires {"; internal/server/consent.go:239 — "if answer, ok := req.Params.InputResponses[requestID].(*mcp.ElicitResult); ok && answer.Action == "accept" {"; internal/server/consent_scenarios_test.go:683 — "wantFreshForm(t, res, first)"; internal/server/consent_test.go:81 — "if got != want {" |  | 5 |
| A changed record set voids the answer | MET | internal/server/consent.go:221 — "return consentBinding{Tool: c.tool, Owner: c.owner, ArgsHash: args, Targets: set}, nil"; internal/server/consent.go:250 — "return nil, consentRefusal(call.field, why)"; internal/server/consent_scenarios_test.go:648 — "wantFreshForm(t, retry(t, c, "delete_all", args, first), first)"; internal/server/consent_scenarios_test.go:531 — "wantRefusal(t, c.tool(t, "archive_memory", ids(named, later)), "ids")" |  | 5 |
| Consent works on both protocol generations | MET | internal/server/consent.go:181 — "return version < multiRoundTripVersion"; internal/server/consent_scenarios_test.go:505 — "if !res.NeedsInput() \|\| len(res.InputRequests) != 1 \|\| res.RequestState == "" {"; internal/server/consent_scenarios_test.go:541 — "wantRefusal(t, c.tool(t, "archive_memory", ids(m)), "ids")"; internal/server/consent_gate_test.go:289 — "if !strings.Contains(string(m.Result), "hint=consent_declined") {" |  | 5 |
| No sequence of calls mutates without consent | MET | internal/store/store.go:3110 — "qdrant.NewMatch("owner", owner),"; internal/server/model_consent_test.go:168 — "res := m.call(t, r.owner, &mcp.CallToolParams{Name: "get_memory", Arguments: map[string]any{"id": r.id}})"; internal/server/model_consent_test.go:183 — "if (got.ArchivedAt != nil) != r.archived \|\| (got.SupersededBy != nil) != r.superseded {" |  | 5 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| archive_memory asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/archive_memory asks first | covered | pass | 5 |
| delete_all asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all asks first | covered | pass | 5 |
| delete_memory asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory asks first | covered | pass | 5 |
| restore_memory asks first | internal/server/consent_scenarios_test.go: TestConsent/<version>/restore_memory asks first | covered | pass | 5 |
| Archive form lists only the caller's records that change | internal/server/consent_scenarios_test.go: TestConsent/<version>/Archive form lists only the caller's records that change | covered | pass | 5 |
| Archive form leaves out another caller's shared record | internal/server/consent_scenarios_test.go: TestConsent/<version>/Archive form leaves out another caller's shared record | covered | pass | 5 |
| delete_all form names the scope | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all form names the scope | covered | pass | 5 |
| Accepted archive | internal/server/consent_scenarios_test.go: TestConsent/<version>/Accepted archive | covered | pass | 5 |
| Accepted delete_all | internal/server/consent_scenarios_test.go: TestConsent/<version>/Accepted delete_all | covered | pass | 5 |
| Declined archive | internal/server/consent_scenarios_test.go: TestConsent/<version>/Declined archive | covered | pass | 5 |
| Cancelled delete_all | internal/server/consent_scenarios_test.go: TestConsent/<version>/Cancelled delete_all | covered | pass | 5 |
| Declined delete_memory | internal/server/consent_scenarios_test.go: TestConsent/<version>/Declined delete_memory | covered | pass | 5 |
| Declined restore_memory | internal/server/consent_scenarios_test.go: TestConsent/<version>/Declined restore_memory | covered | pass | 5 |
| Cancel after the form expired | internal/server/consent_gate_test.go: TestConsentRefusalIsAlwaysHonored/Cancel after the form expired | partial | pass | 5 |
| Decline from a retry without the capability | internal/server/consent_gate_test.go: TestConsentRefusalIsAlwaysHonored/Decline from a retry without the capability | covered | pass | 5 |
| Every id is not found | internal/server/consent_scenarios_test.go: TestConsent/<version>/Every id is not found | covered | pass | 5 |
| Every id is already archived | internal/server/consent_scenarios_test.go: TestConsent/<version>/Every id is already archived | covered | pass | 5 |
| delete_memory for a record the caller does not own | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory for a record the caller does not own | partial | pass | 5 |
| delete_memory for another caller's shared record | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_memory for another caller's shared record | partial | pass | 5 |
| delete_all on a scope with no owned record | internal/server/consent_scenarios_test.go: TestConsent/<version>/delete_all on a scope with no owned record | partial | pass | 5 |
| Client without elicitation archives | internal/server/consent_scenarios_test.go: TestConsent/<version>/Client without elicitation archives | covered | pass | 5 |
| Client with only URL elicitation deletes | internal/server/consent_scenarios_test.go: TestConsent/<version>/Client with only URL elicitation deletes | covered | pass | 5 |
| Client with an empty elicitation object | internal/server/consent_scenarios_test.go: TestConsent/<version>/Client with an empty elicitation object | covered | pass | 5 |
| Answer without a server request | internal/server/consent_scenarios_test.go: TestConsentForgedState/Answer without a server request | covered | pass | 5 |
| Request state from a different call | internal/server/consent_scenarios_test.go: TestConsentForgedState/Request state from a different call | covered | pass | 5 |
| Request state from another caller | internal/server/consent_scenarios_test.go: TestConsentForgedState/Request state from another caller | covered | pass | 5 |
| Request state just inside its lifetime | internal/server/consent_scenarios_test.go: TestConsentForgedState/Request state just inside its lifetime | covered | pass | 5 |
| Expired request state | internal/server/consent_scenarios_test.go: TestConsentForgedState/Expired request state | covered | pass | 5 |
| Records changed since the form | internal/server/consent_scenarios_test.go: TestConsentForgedState/Records changed since the form | covered | pass | 5 |
| delete_all scope changed since the form | internal/server/consent_scenarios_test.go: TestConsentForgedState/delete_all scope changed since the form | covered | pass | 5 |
| Declined after the records stopped changing | internal/server/consent_scenarios_test.go: TestConsentForgedState/Declined after the records stopped changing | covered | pass | 5 |
| Legacy session sees the records change | internal/server/consent_scenarios_test.go: TestConsent/Legacy session sees the records change | covered | pass | 5 |
| 2026-07-28 call gets an input-required result | internal/server/consent_scenarios_test.go: TestConsent/2026-07-28 call gets an input-required result | covered | pass | 5 |
| Legacy session gets an elicitation request | internal/server/consent_scenarios_test.go: TestConsent/Legacy session gets an elicitation request | covered | pass | 5 |
| Legacy session answers after expiry | internal/server/consent_scenarios_test.go: TestConsent/Legacy session answers after expiry | covered | pass | 5 |
| Legacy initialize that asks for the current version | internal/server/consent_gate_test.go: TestConsentLegacyInitialize/Legacy initialize that asks for the current version | covered | pass | 5 |
| Mixed answers over many calls | internal/server/model_consent_test.go: TestModelConsentGate | covered | pass | 5 |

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
- exit 0: `go test ./internal/server -run 'TestConsent' -v`
- exit 0: `task lint:markdown`
- exit 0: `go test ./internal/skills -run TestSkillsEmbedMatchesVendored -v`
- exit 0: `task`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^archive_memory_asks_first$"  # TestConsent/<version>/archive_memory asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_all_asks_first$"  # TestConsent/<version>/delete_all asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_memory_asks_first$"  # TestConsent/<version>/delete_memory asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^restore_memory_asks_first$"  # TestConsent/<version>/restore_memory asks first`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Archive_form_lists_only_the_caller's_records_that_change$"  # TestConsent/<version>/Archive form lists only the caller's records that change`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Archive_form_leaves_out_another_caller's_shared_record$"  # TestConsent/<version>/Archive form leaves out another caller's shared record`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^delete_all_form_names_the_scope$"  # TestConsent/<version>/delete_all form names the scope`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Accepted_archive$"  # TestConsent/<version>/Accepted archive`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Accepted_delete_all$"  # TestConsent/<version>/Accepted delete_all`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Declined_archive$"  # TestConsent/<version>/Declined archive`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Cancelled_delete_all$"  # TestConsent/<version>/Cancelled delete_all`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Declined_delete_memory$"  # TestConsent/<version>/Declined delete_memory`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^(2026-07-28|2025-11-25)$/^Declined_restore_memory$"  # TestConsent/<version>/Declined restore_memory`
- exit 0: `go test ./internal/server -v -run "^TestConsentRefusalIsAlwaysHonored$/^Cancel_after_the_form_expired$"  # TestConsentRefusalIsAlwaysHonored/Cancel after the form expired`
- exit 0: `go test ./internal/server -v -run "^TestConsentRefusalIsAlwaysHonored$/^Decline_from_a_retry_without_the_capability$"  # TestConsentRefusalIsAlwaysHonored/Decline from a retry without the capability`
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
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Records_changed_since_the_form$"  # TestConsentForgedState/Records changed since the form`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^delete_all_scope_changed_since_the_form$"  # TestConsentForgedState/delete_all scope changed since the form`
- exit 0: `go test ./internal/server -v -run "^TestConsentForgedState$/^Declined_after_the_records_stopped_changing$"  # TestConsentForgedState/Declined after the records stopped changing`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^Legacy_session_sees_the_records_change$"  # TestConsent/Legacy session sees the records change`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^2026-07-28_call_gets_an_input-required_result$"  # TestConsent/2026-07-28 call gets an input-required result`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^Legacy_session_gets_an_elicitation_request$"  # TestConsent/Legacy session gets an elicitation request`
- exit 0: `go test ./internal/server -v -run "^TestConsent$/^Legacy_session_answers_after_expiry$"  # TestConsent/Legacy session answers after expiry`
- exit 0: `go test ./internal/server -v -run "^TestConsentLegacyInitialize$/^Legacy_initialize_that_asks_for_the_current_version$"  # TestConsentLegacyInitialize/Legacy initialize that asks for the current version`
- exit 0: `go test ./internal/server -v -run "^TestModelConsentGate$"  # TestModelConsentGate`

## Dropped

None.

## Lens notes

- verify: verification-runs.txt records exit codes only. The Qdrant-backed consent tests skip via storetest.SkipOrFailNoQdrant when no Qdrant is reachable and ENGRAM_REQUIRE_QDRANT is unset, so an exit 0 does not by itself show that they ran; grades assume the controller ran them with Qdrant up.
- verify: The 'Every id is not found' subtest uses only an id that another caller owns; the nonexistent-id branch (ResolvePointID ErrNotFound in archiveConsent) has no no-form test, though the scenario's WHEN is met by the foreign id alone.
- verify: All 17 tasks are done in apply.json; no open-task finding.
- verify: Invariants I1-I5 are enforced at their Enforced paths (consent.go ask/verify, store.go deleteAllFilter and getWritable, preview.go previewArchiveState) and each named Test exists.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The four tool descriptions, the docs-site reference pages and the `curating-memory` skill name"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.75 | The What Changes item on the four tool descriptions, docs-site pages and curating-memory skill has no requirement; only tasks 3.6, 4.1 and 4.2 carry it, so no scenario holds it. |
| R-2 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: A call that changes nothing shows no form"],"When a consent-gated call changes no record, the server SHALL send no form and SHALL return the"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.67 | D1 always elicits for delete_all because it resolves only the scope, so a delete_all on a scope where the caller owns no record shows a form, against the requirement that a call that changes nothing shows none. |
| R-3 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Accepted without confirm"],"**THEN** no record changes, and the call fails with `field=ids hint=consent_declined`"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.63 | On a legacy session, an accept that leaves the required confirm unset fails go-sdk schema validation inside ServerSession.Elicit, and the middleware returns that error; the handler never runs, so the call cannot fail with field=ids hint=consent_declined. |
| R-4 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Accepted without confirm"],"no record changes, and the call fails with `field=ids hint=consent_declined`"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D2 marks confirm required, so go-sdk schema validation refuses an accept with confirm unset before the handler runs; the call fails with a generic error, not consent_declined. |
| R-5 | 1 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"classify each id into an outcome before they write."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 and Reuse say archiveMemory/restoreMemory classify each id before writing in internal/server/archive.go. At head, the owner gate and the already-archived check run inside store.ArchiveAs/RestoreAs, under the lock, as part of the write. No read-only owner-gated preview exists to reuse. |
| R-6 | 1 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"`deleteMemory` already resolves ownership before it deletes."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 says deleteMemory already resolves ownership before it deletes. It only resolves the point id; ownership is checked inside store.Delete with ActionDelete, so the dry ownership check that the 'delete_memory for a record the caller does not own' scenario needs does not exist yet. |
| R-7 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I3: The request-state decoder never panics and never verifies a mutated value."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.64 | Go's default base64 decoders map distinct strings to the same bytes, so a request state with changed trailing bits verifies and I3 is false unless the decoder is strict. |
| R-8 | 1 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: A call that changes nothing shows no form"],"When a consent-gated call changes no record, the server SHALL send no form"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | No task gives delete_all a no-change check: D1 uses the scope alone, so delete_all on a scope with no owned records shows a form, against the no-form requirement. |
| R-9 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Detect form support from the client capabilities"],"The empty object means form mode for backward compatibility in the 2026-07-28 specification."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D3 treats an empty elicitation object as form support, but no scenario or task tests that edge; a check of Form != nil alone would let such a client mutate with no form. |
| R-10 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: The form names what the call changes"],"The form SHALL never name a record that the caller does not own."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.92 | The archive form scenario uses an id another caller owns but not a shared one; a preview read through GetReadable passes a private foreign id test yet names another caller's shared record. |
| R-11 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: delete_memory for a record the caller does not own"],"the server sends no form, and the call fails as it does today, with no sign that the record exists"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? blocker 0.79 | delete_memory today checks ownership only inside store.Delete; the new preview is untested on another caller's shared record, where a readable-based check shows a form for a record the caller cannot delete. |
| R-12 | 1 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: Only an answer to the server's own request counts as consent"],"An answer counts as consent if it answers a request that the server issued within the last ten"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | The ten-minute expiry has no planned test on both sides of the limit and no clock seam; the 'Expired request state' case can be met by any far-past expiry. |
| R-13 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-consent-elicitation/spec.md","Scenario: Legacy session gets an elicitation request"],"the server sends `elicitation/create` before it writes, and the tool call completes after the client answers"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | On a legacy session go-sdk reinvokes the handler once; a user who answers after expiry gets a fresh input request returned as a contentless non-error result, which reads as success. No task tests it. |
| R-14 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["specs/mcp-consent-elicitation/spec.md","Requirement: No sequence of calls mutates without consent"],"This holds for archived, superseded, expired and scheduled records, and"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | The requirement covers archived, superseded, expired and scheduled records, but the TestModelConsentGate model knows only live, archived and deleted, and list checks cannot see recall-hidden records. |
| R-15 | 1 | 4 | should-fix | in-change | drift | ["artifact",["design.md","D1: A consent step in the MCP handler, after a dry resolution"],"`archiveMemory` and `restoreMemory` already classify each id into an outcome before they write."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | D1 says archiveMemory already classifies ids before it writes, but the outcome comes from ArchiveAs/RestoreAs, which write. A preview must re-implement that classification, so two copies can drift. |
| R-16 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I4: Records of another caller never change, whatever the answers. Enforced: `internal/server/archive.go`."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | scope? deviates-design 0.82 | I4 names internal/server/archive.go as the place that keeps other callers' records unchanged. That file says it must never hold an ownership check. The store's getWritable gate enforces it. |
| R-17 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"`TestModelConsentGate` follows the rapid model tests in `internal/server/model_derived_test.go`."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.77 | Reuse cites internal/server/model_derived_test.go for the rapid model tests, but that file holds lane-parity fixtures and no rapid test. The rapid TestModel* tests are in other model_*_test.go files. |
| R-18 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"A headless agent that cannot elicit must not declare the capability."] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | severity? should-fix 0.85 | The headless-client risk is mitigated by a rule that a headless agent must not declare the capability, but no task documents that rule anywhere. |
| R-19 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","D4: A signed, bound, expiring request state"],"a SHA-256 hash of the canonical tool arguments,"] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  |  | Argument binding rests on the canonical-argument hash, but the planned property test starts from a hash, so a canonicalizer that merges distinct id lists passes it. |
| R-20 | 1 | 4 | suggestion | in-change |  | ["path","internal/webauth/csrf.go",30] | resolved | resolved in round 4 from fixed 89f53541ed8bfcd4681e966e4c619454743b52a3 | 1 |  | scope? beyond-scope 0.61 | The request-state key derivation repeats DeriveCSRFKey with another info label, and the HMAC tag and verify repeat CSRFSigner. The design names neither as reused. |
| R-21 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-approach partial"] | accepted | ticket: none; reason: Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |  |  | lens plan-approach reported partial, gaps: 1 |
| R-22 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"plan-edges partial"] | accepted | ticket: none; reason: Both lenses were partial only because go-sdk v1.9.0 is not in the module cache; the findings cite v1.8.0, and task 1.1 re-verifies on upgrade. |  |  |  | lens plan-edges reported partial, gaps: 1 |
| R-23 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","5. Quality gate"],"- [ ] 5.1 Run lint and the tests. Verify with `task`. Covers: none"] | resolved | resolved in round 4 from fixed d0157a883c860637aded0ac657132c9f8d9b0dba | 3 |  |  | Task 5.1 is not done in tasks.md. verification-runs.txt records `task` with exit 0, so only the box is left open. |
| R-24 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/server/consent_scenarios_test.go",366] | resolved | resolved in round 4 from fixed d0157a883c860637aded0ac657132c9f8d9b0dba | 3 |  |  | The 'Accepted archive' subtest passes ids (b, a) but checks only the outcome words, both 'archived'. It cannot fail if the result lists the ids in another order, but the scenario requires the caller's order. |
| R-57 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"An accepted form runs the call unchanged"] | resolved | resolved in round 4 from fixed d0157a883c860637aded0ac657132c9f8d9b0dba | 3 |  |  | the requirement 'An accepted form runs the call unchanged' is PARTIAL: The code calls the unchanged core method after an accept, and 'Accepted delete_all' is asserted. The only test of 'Accepted archive' does not check that results follow the caller's id order (ver-2). |
| R-58 | 5 | 5 | should-fix | in-change | false-test | ["path","internal/server/consent_gate_test.go",200] | fixed | 61c1ae5dd515726a78af72a866cb8b202ca3e789 | 5 |  |  | The only test of 'Cancel after the form expired' asserts the refusal but never checks that the seeded record still exists, so it passes if delete_all ran before refusing. |
| R-59 | 5 | 5 | should-fix | in-change | false-test | ["path","internal/server/consent_scenarios_test.go",449] | fixed | 61c1ae5dd515726a78af72a866cb8b202ca3e789 | 5 |  | severity? blocker 0.65 | The two delete_memory no-form rows assert only isError and that the text lacks 'consent'; neither checks the call fails as it does today (the not-found error echoing only the input), so a gate error that reveals the record would pass. |
| R-60 | 5 | 5 | should-fix | in-change | false-test | ["path","internal/server/consent_scenarios_test.go",433] | fixed | 61c1ae5dd515726a78af72a866cb8b202ca3e789 | 5 |  |  | The 'delete_all on a scope with no owned record' row sets no outcome, so the test checks only that the call is not an error and never that the result is today's 'scope cleared'. |
| R-61 | 5 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A declined or cancelled form changes nothing"] | fixed | 61c1ae5dd515726a78af72a866cb8b202ca3e789 | 5 |  |  | the requirement 'A declined or cancelled form changes nothing' is PARTIAL: The code refuses before any read or write, and five scenarios are asserted with state checks. The only test of 'Cancel after the form expired' checks the refusal but not that no record changed (ver-1). |
| R-62 | 5 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A call that changes nothing shows no form"] | fixed | 61c1ae5dd515726a78af72a866cb8b202ca3e789 | 5 |  |  | the requirement 'A call that changes nothing shows no form' is PARTIAL: The code returns today's results and never reaches a write (TestConsentNothingToChangeNeverWrites), and both archive rows assert the exact outcomes. The two delete_memory rows do not assert today's failure (ver-2), and the delete_all row does not assert 'scope cleared' (ver-3). |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 5cb39ffaeda09b9343cfaebd47bcc924de1b3609 |
| charts/engram/values.yaml | a058994cd2192f8b47873cdf5a82ad32b6c8bd96 |
| cmd/engram/serve.go | 3a69d8ba51836c1416ad95afd4e048e76a0283ab |
| docs-site/src/content/docs/guides/configure.md | c5b18956622181959e1f8f85081671d26d3b3991 |
| docs-site/src/content/docs/guides/upgrade.md | 0d877bad7e8b9f4ac4fe31d8117c247652930e02 |
| docs-site/src/content/docs/reference/errors.md | 2f58170bedbf8dfd79095f14e39ea3f13a7186df |
| docs-site/src/content/docs/reference/tools.md | 7b541329ece0f91c768d8c3bc0bc0ccd845e7ba9 |
| go.mod | 5760ecf8c30d524c0a43c46bda4a1917af21e791 |
| go.sum | f0a4d8caa3d62ac558f2cda28a4b91a393fa016f |
| internal/server/argerror.go | cb2c7f16afbf8e6924fd7b2c1f8042428922a157 |
| internal/server/connectcsrf.go | f0eae3ba8e90d910b205dfbd893fa36c0876235f |
| internal/server/connectcsrf_test.go | 5b2ab5f7046c911d8efd8c6b905417211cc95ffe |
| internal/server/connectreseal_test.go | 77ac524f8e40203661ba385b7d867f60d0e2e2ae |
| internal/server/connectreseal_wire_test.go | f131a73473eb24fcc5b63e3472204fc1f453074d |
| internal/server/consent.go | e25ecb32445fd569fdc280cb4afc181e4db5ab98 |
| internal/server/consent_gate_test.go | 8b3b392ef01e1ec21ec3efcadb669a191a2f832a |
| internal/server/consent_scenarios_test.go | 5301315813145167f061be3a547178b9847d2b84 |
| internal/server/consent_test.go | a7d471255fbca67509bde7990f51a7de69e8b7ba |
| internal/server/fakestore_test.go | 298709ee1b08c0ed475de09fd9e03b34454f2eec |
| internal/server/hiddencount_test.go | 04b40948be629ade15226351be46a00c29b43a48 |
| internal/server/model_consent_test.go | a456bd85675cb1a8d6a8411de4fbf37a1961eda9 |
| internal/server/store_iface.go | 57199fd4bfbd3186844f80a51a2751398c335780 |
| internal/server/tags_test.go | 4d1a11b8250157907527c5de809b5023916b49a3 |
| internal/server/tools.go | a6c3d3f58034be3cbf3aef786fa11abbce3fa1fe |
| internal/skills/data/curating-memory/SKILL.md | 76326b75f156370018dcb6fc13df98f498084e70 |
| internal/store/preview.go | cab1c3ad9216c1b72a3f3a44e17fafa97d2e5a92 |
| internal/store/preview_test.go | 757e8d33f0c18e56bdb813bcaae357cd21978d9d |
| internal/store/schemaversion_recallgate_test.go | 45611df35622525600d814bfc763de39b0c014ea |
| internal/store/spine.go | 872923e7998a47f7ae173756f82af5e81ac09641 |
| internal/store/store.go | f54d616377013c0dd3866d8a7277acc25e175bb1 |
| internal/store/store_test.go | 7d924efecb21a6a952bff2e9373db28cee865ad1 |
| internal/webauth/csrf.go | 730ad3ae8e064313de3e566a5c0e87d3e574d34a |
| internal/webauth/csrf_test.go | 797a82e4e6d4fb98de34ea4acc256936bcaf4d46 |
| openspec/changes/mcp-elicitation-consent/.openspec.yaml | 004b30b04944de31f4c51d5c5330eb664585fd06 |
| openspec/changes/mcp-elicitation-consent/clarify.md | fc8267336b7fa0701f09a25a48127e527aa86978 |
| openspec/changes/mcp-elicitation-consent/design.md | 9e84322646701cc5db2759172eac6b0199efe9b9 |
| openspec/changes/mcp-elicitation-consent/proposal.md | 34b5f72dbc8674a632cf3eab67adb341c3405c52 |
| openspec/changes/mcp-elicitation-consent/specs/mcp-consent-elicitation/spec.md | fc5694902ee1e4b4e0af9e4c2b939a4d79675c4d |
| openspec/changes/mcp-elicitation-consent/tasks.md | sha256:6e15afb91c153d8d1156e4e9c2f2a61ddff1700267df64f553fa97cc4889a375 |
| openspec/config.yaml | d5dcdf6049da5e22bea9e972357a0dab5e20ac11 |
| openspec/review.json | absent |
| skill/engram/skills/curating-memory/SKILL.md | 76326b75f156370018dcb6fc13df98f498084e70 |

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
