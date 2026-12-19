---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-19T01:29:52+00:00
head: 77cbb29232b71cb730c606912300c596091e9bff
round: 4
next_id: 15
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
| R-13 | verify | blocker | in-change | The read check of task 4.1 says that a reader learns an agent stores at once only on a request of the user, and that each other fact is a proposal. At head, the section Proposing a rule of curating-memory still tells the agent to store a rule-declined decision record as soon as the user declines a rule. That is a store with no request and no yes. It contradicts the When to store section and the ask of proposal.md: the agent stores at once on a request "and in no other case". | tasks.md > 4. The capture rule — "a reader learns that a fact with a home does not go to engram and what counts as a home, that an agent stores at once on" | In skill/engram/skills/curating-memory/SKILL.md, step 4 of Proposing a rule and the paragraph at line 143: either drop the rule-declined store, or make it a proposal that waits for a yes, as When to store says for each other fact. Run task skills:vendor so internal/skills/data/curating-memory/SKILL.md follows. |  | severity? should-fix 0.69 | unmet-requirement |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 4d61d3eec2171b710eea35fe1a0e8e215f53ad01 | d7ab1311977958a6a4a1d17b26b3247c3d90fe05a8e5e2736950807921567462 | 40df94b04781 | changes-requested | 12 | 0 | 0 | 0 |  |
| 2 | plan | check | f69d2640fe24efd29821ac9eff157f6384ab11a2 | a7e4fa3455f8088b0db8a33ea90a408ec46b3f84490751407e39d6de7db95811 | 40df94b04781 | approve | 0 | 0 | 0 | 0 |  |
| 3 | plan | check | d26ddeb5fc9dbfa4bad34ec7b5ae276cfaa7d9af | 36ac6524f09b709a2def006f71ee03cfdbbd755015de1df6a7f86837289e34c3 | 40df94b04781 | approve | 0 | 0 | 0 | 0 |  |
| 4 | implementation | pass | 77cbb29232b71cb730c606912300c596091e9bff | fc7e3bf985718922327e42fcd24f862882e631341a915ab21cb01bbef717ea11 | 40df94b04781 | changes-requested | 1 | 0 | 0 | 12 |  |

## Judge

judge: 2 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Each client declares each capability once | MET | internal/surfaces/clients.go:54 — "var capabilities = []string{"; internal/surfaces/clients.go:255 — "if !seen[[2]string{c.ID, capability}] {"; internal/surfaces/clients.go:248 — "if seen[pair] {"; internal/surfaces/clients_test.go:48 — "if n := len(Declarations()); n != 54 {"; internal/surfaces/clients_test.go:56 — "wantInvalid(t, validateClientSet(Clients(), set), "opencode", "skills", "no declaration")"; internal/surfaces/clients_test.go:60 — "wantInvalid(t, validateClientSet(Clients(), append(Declarations(), d)), "codex", "session-primer", "twice")" |  | 4 |
| Declarations agree with our own adapters | MET | internal/setupgen/clients_conformance_test.go:101 — "case surfaces.CapSessionPrimer, surfaces.CapHostHooks:"; internal/setupgen/clients_conformance_test.go:106 — "if (claims && !ships) \|\| (d.Level == surfaces.LevelNone && ships) {"; internal/setupgen/clients_conformance_test.go:116 — "if !filepath.IsLocal(d.Evidence) {"; internal/setupgen/clients_conformance_test.go:164 — "a.hookEvents = []string{"Stop"}"; internal/setupgen/clients_conformance_test.go:187 — "if len(problems) != 1 {"; skill/engram/hooks/hooks.json:3 — ""SessionStart": [" |  | 4 |
| The primer names live handoffs | MET | cmd/engram/prime.go:380 — "wg.Go(func() { handoffs, handoffErr = list(s.spine.Scope, primeHandoffLimit, primeHandoffTag) })"; cmd/engram/prime.go:394 — "r.handoffs = primeHandoffs{Count: len(handoffs), AtLeast: len(handoffs) >= primeHandoffLimit}"; cmd/engram/prime.go:396 — "r.handoffs.Newest = cmp.Or(handoffs[0].GetShortId(), handoffs[0].GetId())"; cmd/engram/prime.go:503 — "fmt.Fprintf(b, "\\nHandoffs: %s live in this repository, newest %s.\\n", count, consoleText(h.Newest, false))"; cmd/engram/prime.go:390 — "if err := cmp.Or(rulesErr, userRulesErr, spineErr, overlayErr, userErr, handoffErr); err != nil {"; cmd/engram/prime_test.go:1303 — "want := &engramv1.ListMemoriesRequest{Scope: spine, Tags: []string{primeHandoffTag}, Limit: 100}"; cmd/engram/prime_test.go:1324 — "wantInOrder(t, out, handoffLine+" 3 live in this repository, newest hand000000.\\n")"; cmd/engram/prime_test.go:1373 — "wantInOrder(t, out, handoffLine+" at least 100 live in this repository, newest hand000000.\\n")"; cmd/engram/prime_test.go:1387 — "wantExit(t, err, exitAuth)" |  | 4 |
| The digest leaves out handoff records | MET | cmd/engram/prime.go:427 — "if !slices.Contains(m.GetTags(), primeHandoffTag) {"; cmd/engram/prime.go:431 — "return kept, len(kept) == primeDigestLimit"; cmd/engram/prime.go:38 — "const primeDigestPage = primeDigestLimit + primeHandoffLimit"; internal/store/boundedread.go:307 — "selector:       qdrant.NewWithPayloadExclude("content", "citations"),"; cmd/engram/prime_test.go:1483 — "if !slices.Equal(spine, plainIDs(4)) {"; cmd/engram/prime_test.go:1491 — "if strings.Contains(text, "mem0000010") \|\| !slices.Equal(spine, plainIDs(10)) \|\| !full {"; cmd/engram/prime_test.go:1518 — "!slices.Equal(ws, []string{"wsmem00001"}) \|\| !slices.Equal(user, []string{"usmem00001"})"; cmd/engram/prime_test.go:1615 — "if !slices.Equal(textGroup, wantGroup) \|\| !slices.Equal(jsonGroup, wantGroup) {" |  | 4 |
| Prime emits a session primer | MET | cmd/engram/prime.go:560 — "writePrimeGroup(&b, "User-wide memories", r.user, r.userFull)"; cmd/engram/prime.go:561 — "writePrimeHandoffs(&b, r.handoffs)"; cmd/engram/prime.go:562 — "writePrimeDue(&b, r.due)"; cmd/engram/prime_test.go:240 — "wantInOrder(t, out,"; cmd/engram/prime_test.go:1404 — "wantInOrder(t, out, "## Repo-wide memories", handoffLine, "Due in other scopes:", "Machine-readable command catalog: ")"; cmd/engram/prime_test.go:868 — "wantInOrder(t, out, "## Repo-wide memories", dueLine, "Machine-readable command catalog:")"; cmd/engram/prime_test.go:742 — "out, err := primeRun(t, repo, nil, "--server", f.start(t))" |  | 4 |
| Recall digest | MET | cmd/engram/prime.go:358 — "return list(memoryScope, primeDigestPage)"; cmd/engram/prime.go:398 — "r.spine, r.spineFull = primeDigest(r.spine)"; cmd/engram/prime.go:413 — "r.spine = keepUnseen(r.spine)"; cmd/engram/prime_test.go:520 — ""- (10 shown; older memories are reachable with search_memory or a higher list_memory limit)\\n","; cmd/engram/prime_test.go:1037 — "if lr.GetIncludeArchived() \|\| lr.GetIncludeSuperseded() \|\| lr.GetIncludeScheduled() {"; cmd/engram/prime_test.go:1048 — "if lr.GetCrossSpine() \|\| lr.GetVisibility() != "" {"; cmd/engram/prime_test.go:1094 — "if got := strings.Contains(group, fullNote); got != c.wantNote {"; cmd/engram/prime_test.go:1131 — "if lr.GetCrossSpine() \|\| lr.GetIncludeArchived() \|\| lr.GetIncludeSuperseded() \|\| lr.GetIncludeScheduled() \|\| lr.GetLimit" |  | 4 |
| Primer output format | MET | cmd/engram/prime.go:179 — "Newest  string `json:"newest,omitempty"`"; cmd/engram/prime.go:630 — "Handoffs:       r.handoffs,"; cmd/engram/prime.go:198 — "if output != "text" && output != "json" {"; cmd/engram/prime_test.go:641 — "if h := primeHandoffsDoc(t, out); h.Count == nil \|\| *h.Count != 2 \|\| h.AtLeast == nil \|\| *h.AtLeast \|\| h.Newest == nil \|"; cmd/engram/prime_test.go:650 — "if h := primeHandoffsDoc(t, out); h.Count == nil \|\| *h.Count != 0 \|\| h.Newest != nil {"; cmd/engram/prime_test.go:885 — "if doc.Due.Count != 2 \|\| !slices.Equal(doc.Due.Scopes, []string{"repo:b"}) {"; cmd/engram/prime_test.go:589 — "if !strings.HasPrefix(out, "# engram session primer\\n") {" |  | 4 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Complete table | internal/surfaces/clients_test.go: TestValidateClients/Complete table | covered | pass | 4 |
| Missing pair | internal/surfaces/clients_test.go: TestValidateClients/Missing pair | covered | pass | 4 |
| Duplicate pair | internal/surfaces/clients_test.go: TestValidateClients/Duplicate pair | covered | pass | 4 |
| Declared hook without the hook | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Declared hook without the hook | covered | pass | 4 |
| Supported hook cell without a plugin | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Supported hook cell without a plugin | covered | pass | 4 |
| Evidence path does not exist | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Evidence path does not exist; internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Evidence path does not exist/outside the repository | covered | pass | 4 |
| Shipped adapter declared as none | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Shipped adapter declared as none | covered | pass | 4 |
| Skills delivery agrees with setup | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Skills delivery agrees with setup | covered | pass | 4 |
| Live handoffs | cmd/engram/prime_test.go: TestPrimeHandoffs/Live_handoffs | covered | pass | 4 |
| No handoff | cmd/engram/prime_test.go: TestPrimeHandoffs/No_handoff | covered | pass | 4 |
| Derived states are not counted | cmd/engram/prime_test.go: TestPrimeHandoffs/Derived_states_are_not_counted | covered | pass | 4 |
| Handoffs of another caller | cmd/engram/prime_test.go: TestPrimeHandoffs/Handoffs_of_another_caller | covered | pass | 4 |
| A handoff outside the spine scope | cmd/engram/prime_test.go: TestPrimeHandoffs/A_handoff_outside_the_spine_scope | covered | pass | 4 |
| Full handoff page | cmd/engram/prime_test.go: TestPrimeHandoffs/Full_handoff_page | covered | pass | 4 |
| The handoff read fails | cmd/engram/prime_test.go: TestPrimeHandoffs/The_handoff_read_fails | covered | pass | 4 |
| Handoff records are left out | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Handoff_records_are_left_out | covered | pass | 4 |
| Handoffs do not shorten a full group | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Handoffs_do_not_shorten_a_full_group | covered | pass | 4 |
| A handoff in the workspace or the user scope | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/A_handoff_in_the_workspace_or_the_user_scope | covered | pass | 4 |
| Another caller's shared handoff | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Another_caller's_shared_handoff | covered | pass | 4 |
| Primer in a repository with rules and memories | cmd/engram/prime_test.go: TestPrimeOrderAndOriginSource | covered | pass | 4 |
| Prime never waits for input | cmd/engram/prime_test.go: TestPrimeStdinNeverRead | covered | pass | 4 |
| The due line comes before the catalog line | cmd/engram/prime_test.go: TestPrimeDue/The_due_line_comes_before_the_catalog_line | covered | pass | 4 |
| The handoff line comes before the due line | cmd/engram/prime_test.go: TestPrimeHandoffs/The_handoff_line_comes_before_the_due_line | covered | pass | 4 |
| Full spine | cmd/engram/prime_test.go: TestPrimeFullSpineFooter; TestPrimeUserTierDigest/Full_spine | covered | pass | 4 |
| Derived states are not shown | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Derived_states_are_not_shown | covered | pass | 4 |
| Records the caller does not own | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Records_the_caller_does_not_own | covered | pass | 4 |
| Empty workspace overlay | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Empty_workspace_overlay; TestPrimeEmptyOverlayOmitted | covered | pass | 4 |
| User-wide group | cmd/engram/prime_test.go: TestPrimeUserTierDigest/User-wide_group | covered | pass | 4 |
| Full user-wide group | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Full_user-wide_group | covered | pass | 4 |
| User-wide derived states and other owners | cmd/engram/prime_test.go: TestPrimeUserTierDigest/User-wide_derived_states_and_other_owners | covered | pass | 4 |
| Spine override names the user scope | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Spine_override_names_the_user_scope | covered | pass | 4 |
| Piped output stays text | cmd/engram/prime_test.go: TestPrimeOutputFormats/piped_output_stays_text | covered | pass | 4 |
| JSON on request | cmd/engram/prime_test.go: TestPrimeOutputFormats/json_on_request; TestPrimeLinkedWorktreeJSON | covered | pass | 4 |
| Unknown format | cmd/engram/prime_test.go: TestPrimeRejections/unknown_output_format | covered | pass | 4 |
| JSON carries the due count | cmd/engram/prime_test.go: TestPrimeDue/JSON_carries_the_due_count | covered | pass | 4 |
| JSON carries the handoff count | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON_carries_the_handoff_count | covered | pass | 4 |
| JSON with no handoff | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON_with_no_handoff | covered | pass | 4 |

### Not run

None.

## Verification runs

- exit 0: `go test -v ./cmd/engram -run 'TestPrimeHandoffs|TestPrimeRequestShape|TestPrimeUserTierDigest'` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeHandoffs|TestPrimeOutputFormats'` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeDigestLeavesOutHandoffs|TestPrimeRequestShape|TestPrimeFullSpineFooter|TestPrimeUserTierDigest'` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPropertyPrimeDigestHasNoHandoff` (round 4)
- exit 0: `go build -o /tmp/engram-change ./cmd/engram` (round 4)
- exit 0: `task surfaces:gen && go test -v ./internal/surfaces -run TestValidateClients` (round 4)
- exit 0: `go test -v ./internal/setupgen -run TestClientCapabilityConformance && task test:python && task license:check` (round 4)
- exit 0: `go test ./internal/surfaces ./internal/setupgen ./cmd/engram` (round 4)
- exit 0: `task skills:vendor && go test ./internal/skills && awk '/^description:/ { exit (length($0) > 1549) }' skill/engram/skills/curating-memory/SKILL.md` (round 4)
- exit 0: `task test:python && task lint` (round 4)
- exit 0: `task surfaces:gen && go test ./internal/server ./internal/surfaces ./cmd/engram` (round 4)
- exit 0: `openspec validate --all` (round 4)
- exit 0: `gh issue list --search "second scan capture in:title" --state open --json number,title,body` (round 4)
- exit 0: `task` (round 4)
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Complete table'` (round 4)
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Missing pair'` (round 4)
- exit 0: `go test -v ./internal/surfaces -run 'TestValidateClients/Duplicate pair'` (round 4)
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Declared hook without the hook'` (round 4)
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Supported hook cell without a plugin'` (round 4)
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Shipped adapter declared as none'` (round 4)
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Skills delivery agrees with setup'` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/Live_handoffs` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/No_handoff` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/Derived_states_are_not_counted` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/Handoffs_of_another_caller` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/A_handoff_outside_the_spine_scope` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/Full_handoff_page` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/The_handoff_read_fails` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeDigestLeavesOutHandoffs/Handoff_records_are_left_out` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeDigestLeavesOutHandoffs/Handoffs_do_not_shorten_a_full_group` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeDigestLeavesOutHandoffs/A_handoff_in_the_workspace_or_the_user_scope` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeDigestLeavesOutHandoffs/Another_caller'"'"'s_shared_handoff'` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeOrderAndOriginSource` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeStdinNeverRead` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeDue/The_due_line_comes_before_the_catalog_line` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeHandoffs/The_handoff_line_comes_before_the_due_line` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeFullSpineFooter` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/Full_spine` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/Derived_states_are_not_shown` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/Records_the_caller_does_not_own` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/Empty_workspace_overlay` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeEmptyOverlayOmitted` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/User-wide_group` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/Full_user-wide_group` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/User-wide_derived_states_and_other_owners` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest/Spine_override_names_the_user_scope` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeOutputFormats/piped_output_stays_text` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeOutputFormats/json_on_request` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeLinkedWorktreeJSON` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeRejections/unknown_output_format` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeDue/JSON_carries_the_due_count` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeOutputFormats/JSON_carries_the_handoff_count` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeOutputFormats/JSON_with_no_handoff` (round 4)
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Evidence path does not exist'` (round 4)
- exit 0: `go test -v ./internal/setupgen -run 'TestClientCapabilityConformance/Evidence path does not exist/outside the repository'` (round 4)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDigestLeavesOutHandoffs/Another_caller's_shared_handoff"` (round 4)

## Dropped

None.

## Lens notes

- verify: Each client declares each capability once: the registry at head holds the 6 clients and the 9 capabilities, and capture-nudge is gone from all Go code and from the generated reference/clients.md. The count of 54 in Complete table fails if the capability or its six declarations come back.
- verify: Declarations agree with our own adapters: Declared hook without the hook sets the hook events to Stop. claude-code session-primer then fails, host-hooks stays true, and the codex cells are unknown, so the case gives exactly one problem, as task 3.2 asks. No case of the conformance test can pass with its check removed: each check is the only code that yields its problem.
- verify: The read checks of tasks 2.4 (guides/cli.md), 3.4 (guides/plugin.md, guides/upgrade.md), 4.2 (session-start-memory-recall), 4.3 (internal/server/tools.go, reference/tools.md) and 4.4 (openspec/config.yaml, CLAUDE.md) hold at head.
- verify: Task 5.1 verifies by the output of gh issue list, which is not a read of a repository path, so it is not a read check of this batch.
- verify: openspec/specs/client-capabilities/spec.md still names capture-nudge. The archive of the change applies the delta, so this is expected before the archive.
- verify: Stale __pycache__ files of the removed test test_posttooluse_memory_capture_nudge.py sit under skill/engram/hooks/tests/__pycache__. They are untracked build output, not part of the change.
- verify: D1, D2 and D3 match the code at head: a parallel handoff read of 100 on the spine scope, digest pages of 110 filtered before the full mark, the Handoffs line between the digest and the due line, and the handoffs JSON key with newest omitted at count 0.
- verify: I1 and I2 are enforced in cmd/engram/prime.go (primeDigest, fetchPrimeRecall) and tested by TestPropertyPrimeDigestHasNoHandoff, which draws 0 to 100 handoffs and 0 to 15 other records, so every drawn store stays within the 110 page the design guarantees.
- verify: The digest filter depends on the server returning tags in the compact list shape; the store's summaryView excludes only content and citations (internal/store/boundedread.go:307), so tags reach prime.
- verify: The handoff read failure subtest asserts the exit code and empty stdout but not the stderr text; stderr comes from the shared CLI error path, which other failure tests already exercise.
- verify: The new tests have no waits: each primeRun returns after wg.Wait in fetchPrimeRecall, and listAnswered is incremented before the stub writes its response.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The description of the `store_memory` tool gets one sentence with the test and the rule,"] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.61 | The What Changes item for the store_memory description has no requirement and no read check. The one read check in task 4.3 reads reference/tools.md and only says that it does not contradict the description. It never states that the description in internal/server/tools.go holds the home test and the store rule. |
| R-2 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The apply guidance of this repository loses its entry about engram, which tells an agent to store each decision at once."] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.67 | The What Changes item that removes the engram apply-guidance entry from openspec/config.yaml has no requirement and no read check. Task 4.4 runs `openspec validate --all`, which passes with the entry still there. Its only read check is of CLAUDE.md. |
| R-3 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"A GitHub issue asks for a second scan of the transcripts two weeks after the release. If the numbers did not move, a consent gate at the tool is the next change."] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.68 | The What Changes item for the GitHub issue about a second scan has no requirement and no read check. Task 5.1 checks only that an open issue matches a title search. Nothing checks that the issue gives the baseline numbers of proposal.md or names a consent gate at the tool as the next change. |
| R-4 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Scenario: Declared hook without the hook"],"the conformance test fails and names `claude-code` and `session-primer`"] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.64 | The planned conformance case for 'Declared hook without the hook' removes SessionStart, which empties hookEvents once PostToolUse is gone, so host-hooks of claude-code also fails and the harness's exactly-one check stops the case. |
| R-5 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["design.md","D4: Remove the capability from the registry"],"its case of a declared hook without the hook removes the SessionStart hook"] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | D4 and task 3.2 rewrite the conformance case 'Declared hook without the hook' so that it removes the SessionStart hook. At head, that leaves no hook event once PostToolUse is gone. The supported claude-code host-hooks cell then fails as well. The case asserts exactly one problem, so the rewritten case fails even though the behaviour is intact. |
| R-6 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["specs/session-primer/spec.md","Scenario: The handoff read fails"],"stdout is empty, stderr reports the failure, and the command exits with the CLI's exit code for that failure class"] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | The fixture's listErr fails every ListMemories call, so a subtest for 'The handoff read fails' also fails the digest reads and passes even when prime swallows a handoff read error the way it swallows a due read error. |
| R-7 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["specs/session-primer/spec.md","Scenario: Handoffs of another caller"],"the line counts 2 handoffs: the caller's own record and the `shared` record, and never the `private` record"] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | The subtests for derived states and another caller prove their THEN only by the handoff request shape, yet the shape TestPrimeRequestShape checks omits tags, scope and visibility, and the fixture ignores tags, so a request with no tag filter or visibility private passes. |
| R-8 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: The digest reads a larger page and drops handoffs"],"A group that keeps 10 records is full."] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | No test covers a group that keeps fewer than 10 records while its page holds 10 or more because of handoffs; prime sets the full flag from the length of what it read, so a filter placed after that line prints the older-records note on 9 records. |
| R-9 | 1 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Scenario: Full handoff page"],"the line gives the page size as a lower bound, and the JSON document marks the count as a lower bound"] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | The JSON half of 'Full handoff page' has no planned assertion: task 1.1 covers the scenario before the handoffs key exists, and task 1.2 adds only the subtests for count 2 and count 0. |
| R-10 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["design.md","D2: The digest reads a larger page and drops handoffs"],"The result is the same while a scope holds at most 100 live handoffs."] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | D2 guarantees the digest is right while a scope holds at most 100 handoffs, but every planned digest case holds 5 or fewer handoffs, and task 2.2 names no generator bounds, so the 110 page edge is never reached. |
| R-11 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I2: The text primer and the JSON document give the same handoff count and the same newest id for the same store."] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.63 | A newest handoff without a short_id renders as its UUID in text through primeHandle, but D3 makes the JSON newest the short id and omits an empty one, so I2 breaks for such a record, and Not covered does not list it. |
| R-12 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","D7: The rule in the skill"],"a durable fact that the user states is a trigger for a proposal, not for a store."] | resolved | resolved in round 4 from fixed f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.63 | D7 rewrites the curating-memory description, which is about 1500 characters today, against the 1536-character listing cap of Claude Code; nothing checks the length, so added proposal text can push its last triggers past the cap. |
| R-13 | 4 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","4. The capture rule"],"a reader learns that a fact with a home does not go to engram and what counts as a home, that an agent stores at once only on a request of the user, that each other fact is a proposal"] | fixed | 5a219fe9efacaac48352c13eb9b9346e24bd04c2 | 4 |  | severity? should-fix 0.69 | The read check of task 4.1 says that a reader learns an agent stores at once only on a request of the user, and that each other fact is a proposal. At head, the section Proposing a rule of curating-memory still tells the agent to store a rule-declined decision record as soon as the user declines a rule. That is a store with no request and no yes. It contradicts the When to store section and the ask of proposal.md: the agent stores at once on a request "and in no other case". |

## Reviewed files

| path | content | patch |
|---|---|---|
| .licenserc.yaml | 1547f0bc3c3a7eb5fd95d480d04b8c302afdc4d2 | sha256:293d4856f638827f5dc6a7a25c6091a453b4d43999ea2740b1e794a6cbb6340f |
| CLAUDE.md | 2cafb6da1a66f3b3211fe790a147b7f9c18101f5 | sha256:956ddd94a37dec9dfdbf3bae877a18fa1baefbaec78842c0b797642a59a957e0 |
| cmd/engram/prime.go | b42bc7ef76a2e7d77cace0bcd0a566db7355968b | sha256:5f73088192000b4ad73ab2fddfa7d86e4f1817a6cb47e70defd15a6a6cccb367 |
| cmd/engram/prime_test.go | 9d54a425d2b51b8765742c92175a3efc6199f648 | sha256:982d2b87a22b178161406324d2980521744aa41ef6656d8bf202b2c10090555c |
| docs-site/src/content/docs/contributing/testing.md | c2c66074ff1b97f6686192c6fe4e2bd16d4ab5ac | sha256:1ec5e9c88a49a35560440a93b7f4eee7d86a036720b24b28be4423669abbf47a |
| docs-site/src/content/docs/guides/cli.md | 1140eaa38bbd7210d578a50ef6cfe5650239b35b | sha256:aa2c3d011a9ce908a992b000579c3a251ee80b8490c20c7939b04c8b995d2c6a |
| docs-site/src/content/docs/guides/plugin.md | c83fd578414af50b1e45686b75d810e300db4496 | sha256:2b3d090c68f1641607194be97b532d9f5062a0d9bc8c305f572eaec312fd3794 |
| docs-site/src/content/docs/guides/upgrade.md | b025a427ba40cc3ceeee1aaff32d78a0c137db66 | sha256:945e44e0a5973a74189d83c41e903ebf86e478bd58f0d61d9fcb94d9cc67cec7 |
| docs-site/src/content/docs/reference/clients.md | 221323cff57704128499def46f260e6399153fe0 | sha256:24a685d1a4eafedbb8353a58f8aa0e4d1d928428f373b7cb297c4f96993d4cf4 |
| docs-site/src/content/docs/reference/tools.md | bb0c8d476fcbbeac923dfb1e75603c14a75183ca | sha256:77b1fb395d029055dedc107348d60c6df18f629ece700f4bd59f57831c457750 |
| internal/server/tools.go | 53566c89d2850c719c45a9e2505de6032eb03fe3 | sha256:d3b34c5ad722481eb96d82891140d63c8be5910481e2968700fe1e198759f6ec |
| internal/setupgen/clients_conformance_test.go | 86e02290aa2e2072d6e7ff1824b72a79dccb8443 | sha256:e7d21ff0474317f290865793a6bcb3f2390ee248319aedd326fd53b3b436aee7 |
| internal/skills/data/curating-memory/SKILL.md | bf20ab107ed461671b8ab29e16099a79b4a545de | sha256:877239f86a920cb5114ab8e266b8adb55859115b3ec61e455a1f2a6d39fbaa35 |
| internal/surfaces/clients.go | 7f995c7728506cf9ea2c42e0f50eb3ee45ae7d38 | sha256:4bf94e584fe184ad910c848fceb5b1993647500ec1a3e6d5e2740b7724ed3f0e |
| internal/surfaces/clients_test.go | a0a93eee0d2284d19455c9477e2250738f0c6164 | sha256:2bea1d5bded817eae68b2b5ebe203be38110fc173337f4cb00d06983bf396b54 |
| internal/surfacesgen/main_test.go | 00c7428ee8f8fab88e3d516dc94c68216466b7f2 | sha256:206a81d033757e2c77882b732cc99203a6f49526565f34eee40d08b5f7b53b37 |
| openspec/changes/memory-capture-restraint/.openspec.yaml | 35128021f6961aa79bb37d1c457adf3bb4c80b88 |  |
| openspec/changes/memory-capture-restraint/clarify.md | 9cf25623a34fcd387196158731286f320f6a9a81 |  |
| openspec/changes/memory-capture-restraint/design.md | b4e427b76b12b3d48097c07bf43e355c5440e70a |  |
| openspec/changes/memory-capture-restraint/explore.md | 6525112ddc8a639e25688190a150dc823dab5ef5 |  |
| openspec/changes/memory-capture-restraint/proposal.md | b063cc546f91ad1991f6d9a9e27c03e9789cc85c |  |
| openspec/changes/memory-capture-restraint/specs/client-capabilities/spec.md | 4c38b602f61b879fe288a9aa4320e7152559d246 |  |
| openspec/changes/memory-capture-restraint/specs/session-primer/spec.md | feee36a5bddda8acdb9d9c66e527f6ec92ad4748 |  |
| openspec/changes/memory-capture-restraint/tasks.md | sha256:456b459e2e605522c0c8db65c2b0220da9e1c27b303b24354d5fe35a6291750f |  |
| openspec/config.yaml | e65f194cdbc1b24e4d825512a57c7b02995d1525 | sha256:a3313bf74b632eaad376160ddfe86aa16f3ad085248f63f9e11f8a01cee3a092 |
| openspec/review.json | absent |  |
| skill/engram/hooks/hooks.json | 06ae90a24b584b470c2de6b4dd297a25cfbee816 | sha256:ae0bce96a353b4f9d14f2e665ce3698f3b5a00e8970583c3f91a224369134e4c |
| skill/engram/hooks/posttooluse-memory-capture-nudge | absent | sha256:d203e6409cf3edd0af1857d2a5c268266a9dc2dbffe4835e8e841317eea92043 |
| skill/engram/hooks/session-start-memory-recall | a8e512264294978f56d383c58364d0c06ac3f18f | sha256:773c209d10ddef75e46841c745af7f6372b6f1cd406b2ed3ff6ce985f2203dd4 |
| skill/engram/hooks/tests/test_plugin_config.py | 099e530dc43ffa3627b47dade3901b57e83b3a37 | sha256:46533d54d4409c528beea5523f088a24d8e49c82969c7301aa52353f75a6f0d3 |
| skill/engram/hooks/tests/test_posttooluse_memory_capture_nudge.py | absent | sha256:5de5fc0c069b08a130034439ca7cfe9195ec490ab8d7c1c632a959d0590af50d |
| skill/engram/hooks/tests/test_session_start_memory_recall.py | 99daf44825cac1f1a965e23ff33a189c352bddc4 | sha256:20b771b913950cfece040286b693b3f21c89417cf37461847afbd122c9b287ae |
| skill/engram/skills/curating-memory/SKILL.md | bf20ab107ed461671b8ab29e16099a79b4a545de | sha256:877239f86a920cb5114ab8e266b8adb55859115b3ec61e455a1f2a6d39fbaa35 |

## Plan review (2026-12-18)

Verdict approve at head d26ddeb5fc9dbfa4bad34ec7b5ae276cfaa7d9af.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
