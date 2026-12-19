---
verdict: approve
phase: implementation
reviewed_at: 2026-12-19T02:36:05+00:00
head: ce1847b07ab8dac3fe2be3fd58b1febfda2efad4
round: 6
next_id: 18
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
| 5 | implementation | retry | 2cc6acf0dc30b3e9ab5663bdf7c3976cd42d2881 | fc7e3bf985718922327e42fcd24f862882e631341a915ab21cb01bbef717ea11 | 40df94b04781 | approve | 0 | 0 | 0 | 1 |  |
| 6 | implementation | pass | ce1847b07ab8dac3fe2be3fd58b1febfda2efad4 | 230497243b00690abe83239b7efb0f8acfa7f52e78e663f96bb670cea1caa91c | 51a3f48f1a85 | approve | 0 | 0 | 0 | 0 | The suite review led to two owner decisions that change the delta spec and the code after the approval |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Each client declares each capability once | MET | internal/surfaces/clients.go:54 — "var capabilities = []string{"; internal/surfaces/clients.go:256 — "return fmt.Errorf("surfaces: client %q, capability %q: no declaration", c.ID, capability)"; internal/surfaces/clients.go:249 — "return fmt.Errorf("surfaces: client %q, capability %q: declared twice", d.Client, d.Capability)"; internal/surfaces/clients_test.go:48 — "if n := len(Declarations()); n != 54 {"; internal/surfaces/clients_test.go:56 — "wantInvalid(t, validateClientSet(Clients(), set), "opencode", "skills", "no declaration")"; internal/surfaces/clients_test.go:60 — "wantInvalid(t, validateClientSet(Clients(), append(Declarations(), d)), "codex", "session-primer", "twice")" |  | 6 |
| Declarations agree with our own adapters | MET | internal/setupgen/clients_conformance_test.go:103 — "surfaces.CapSessionPrimer: hook("SessionStart"),"; internal/setupgen/clients_conformance_test.go:106 — "if (claims && !ships) \|\| (d.Level == surfaces.LevelNone && ships) {"; internal/setupgen/clients_conformance_test.go:116 — "if !filepath.IsLocal(d.Evidence) {"; internal/setupgen/clients_conformance_test.go:164 — "a.hookEvents = []string{"Stop"}"; internal/setupgen/clients_conformance_test.go:187 — "if len(problems) != 1 {"; skill/engram/hooks/hooks.json:3 — ""SessionStart": [" |  | 6 |
| The primer names live handoffs | MET | cmd/engram/prime.go:372 — "resp, err := list(s.spine.Scope, 1, primeHandoffTag)"; cmd/engram/prime.go:189 — "return primeHandoffs{Count: max(total, 1), Newest: cmp.Or(page[0].GetShortId(), page[0].GetId())}"; cmd/engram/prime.go:405 — "if err := cmp.Or(rulesErr, userRulesErr, spineErr, overlayErr, userErr, handoffErr); err != nil {"; cmd/engram/prime_test.go:1308 — "want := &engramv1.ListMemoriesRequest{Scope: spine, Tags: []string{primeHandoffTag}, Limit: 1}"; cmd/engram/prime_test.go:1378 — "wantInOrder(t, out, handoffLine+" 150 live in this repository, newest hand000000.\\n")"; cmd/engram/prime_test.go:1396 — "if len(f.handoffReqs()) != 1 \|\| f.listAnswered != 2 {" |  | 6 |
| The digest leaves out handoff records | MET | cmd/engram/prime.go:438 — "if !slices.Contains(m.GetTags(), primeHandoffTag) {"; cmd/engram/prime.go:442 — "return kept, len(kept) == primeDigestLimit \|\| len(page) >= primeDigestPage"; cmd/engram/prime_test.go:1489 — "wantInOrder(t, text, "## Repo-wide memories", "- mem0000004 — ", "- (5 shown; "+fullNote)"; cmd/engram/prime_test.go:1556 — "if strings.Contains(text, fullNote) \|\| !slices.Equal(spine, plainIDs(9)) \|\| full {" |  | 6 |
| Prime emits a session primer | MET | cmd/engram/prime.go:568 — "writePrimeHandoffs(&b, r.handoffs)"; cmd/engram/prime.go:569 — "writePrimeDue(&b, r.due)"; cmd/engram/prime_test.go:1413 — "wantInOrder(t, out, "## Repo-wide memories", "## This workspace's memories", "## User-wide memories","; cmd/engram/prime_test.go:873 — "wantInOrder(t, out, "## Repo-wide memories", dueLine, "Machine-readable command catalog:")" |  | 6 |
| Recall digest | MET | cmd/engram/prime.go:409 — "r.spine, r.spineFull = primeDigest(r.spine)"; cmd/engram/prime.go:590 — "fmt.Fprintf(b, "- (%d shown; older memories are reachable with search_memory or a higher list_memory limit)\\n", len(mems"; cmd/engram/prime_test.go:522 — ""- (10 shown; older memories are reachable with search_memory or a higher list_memory limit)\\n","; cmd/engram/prime_test.go:1136 — "if lr.GetCrossSpine() \|\| lr.GetIncludeArchived() \|\| lr.GetIncludeSuperseded() \|\| lr.GetIncludeScheduled() \|\| lr.GetLimit" |  | 6 |
| Primer output format | MET | cmd/engram/prime.go:209 — "return usageErrorf(`--output %q: must be "text" or "json"`, output)"; cmd/engram/prime.go:180 — "`json:"newest,omitempty"`"; cmd/engram/prime_test.go:643 — "if h := primeHandoffsDoc(t, out); h.Count == nil \|\| *h.Count != 2 \|\| h.Newest == nil \|\| *h.Newest != "hand000000" {"; cmd/engram/prime_test.go:652 — "if h := primeHandoffsDoc(t, out); h.Count == nil \|\| *h.Count != 0 \|\| h.Newest != nil {" |  | 6 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Complete table | internal/surfaces/clients_test.go: TestValidateClients/Complete_table | covered | pass | 6 |
| Missing pair | internal/surfaces/clients_test.go: TestValidateClients/Missing_pair | covered | pass | 6 |
| Duplicate pair | internal/surfaces/clients_test.go: TestValidateClients/Duplicate_pair | covered | pass | 6 |
| Declared hook without the hook | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Declared_hook_without_the_hook | covered | pass | 6 |
| Supported hook cell without a plugin | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Supported_hook_cell_without_a_plugin | covered | pass | 6 |
| Evidence path does not exist | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Evidence_path_does_not_exist, TestClientCapabilityConformance/Evidence_path_does_not_exist/outside_the_repository | covered | pass | 6 |
| Shipped adapter declared as none | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Shipped_adapter_declared_as_none | covered | pass | 6 |
| Skills delivery agrees with setup | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Skills_delivery_agrees_with_setup | covered | pass | 6 |
| Live handoffs | cmd/engram/prime_test.go: TestPrimeHandoffs/Live handoffs | covered | pass | 6 |
| No handoff | cmd/engram/prime_test.go: TestPrimeHandoffs/No handoff | covered | pass | 6 |
| Derived states are not counted | cmd/engram/prime_test.go: TestPrimeHandoffs/Derived states are not counted | covered | pass | 6 |
| Handoffs of another caller | cmd/engram/prime_test.go: TestPrimeHandoffs/Handoffs of another caller | covered | pass | 6 |
| A handoff outside the spine scope | cmd/engram/prime_test.go: TestPrimeHandoffs/A handoff outside the spine scope | covered | pass | 6 |
| The count is exact for many handoffs | cmd/engram/prime_test.go: TestPrimeHandoffs/The count is exact for many handoffs | covered | pass | 6 |
| The handoff read fails | cmd/engram/prime_test.go: TestPrimeHandoffs/The handoff read fails | covered | pass | 6 |
| Handoff records are left out | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Handoff records are left out | covered | pass | 6 |
| Handoffs do not shorten a full group | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Handoffs do not shorten a full group | covered | pass | 6 |
| Handoffs fill the page of a group | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Handoffs fill the page of a group | covered | pass | 6 |
| A handoff in the workspace or the user scope | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/A handoff in the workspace or the user scope | covered | pass | 6 |
| Another caller's shared handoff | cmd/engram/prime_test.go: TestPrimeDigestLeavesOutHandoffs/Another caller's shared handoff | covered | pass | 6 |
| Primer in a repository with rules and memories | cmd/engram/prime_test.go: TestPrimeOrderAndOriginSource | covered | pass | 6 |
| Prime never waits for input | cmd/engram/prime_test.go: TestPrimeStdinNeverRead | covered | pass | 6 |
| The due line comes before the catalog line | cmd/engram/prime_test.go: TestPrimeDue/The due line comes before the catalog line | covered | pass | 6 |
| The handoff line comes before the due line | cmd/engram/prime_test.go: TestPrimeHandoffs/The handoff line comes before the due line | covered | pass | 6 |
| Full spine | cmd/engram/prime_test.go: TestPrimeFullSpineFooter | covered | pass | 6 |
| Derived states are not shown | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Derived states are not shown | covered | pass | 6 |
| Records the caller does not own | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Records the caller does not own | covered | pass | 6 |
| Empty workspace overlay | cmd/engram/prime_test.go: TestPrimeEmptyOverlayOmitted | covered | pass | 6 |
| User-wide group | cmd/engram/prime_test.go: TestPrimeUserTierDigest/User-wide group | covered | pass | 6 |
| Full user-wide group | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Full user-wide group | covered | pass | 6 |
| User-wide derived states and other owners | cmd/engram/prime_test.go: TestPrimeUserTierDigest/User-wide derived states and other owners | covered | pass | 6 |
| Spine override names the user scope | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Spine override names the user scope | covered | pass | 6 |
| Piped output stays text | cmd/engram/prime_test.go: TestPrimeOutputFormats/piped output stays text | covered | pass | 6 |
| JSON on request | cmd/engram/prime_test.go: TestPrimeOutputFormats/json_on_request, TestPrimeLinkedWorktreeJSON | covered | pass | 6 |
| Unknown format | cmd/engram/prime_test.go: TestPrimeRejections/unknown output format | covered | pass | 6 |
| JSON carries the due count | cmd/engram/prime_test.go: TestPrimeDue/JSON carries the due count | covered | pass | 6 |
| JSON carries the handoff count | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON carries the handoff count | covered | pass | 6 |
| JSON with no handoff | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON with no handoff | covered | pass | 6 |

### Not run

None.

## Verification runs

- exit 0: `go test -v ./cmd/engram -run 'TestPrimeHandoffs|TestPrimeRequestShape|TestPrimeUserTierDigest'` (round 6)
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeHandoffs|TestPrimeOutputFormats'` (round 6)
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeDigestLeavesOutHandoffs|TestPrimeRequestShape|TestPrimeFullSpineFooter|TestPrimeUserTierDigest'` (round 6)
- exit 0: `go test -v ./cmd/engram -run TestPropertyPrimeDigestHasNoHandoff` (round 6)
- exit 0: `go build -o /tmp/engram-change ./cmd/engram` (round 6)
- exit 0: `task surfaces:gen && go test -v ./internal/surfaces -run TestValidateClients` (round 6)
- exit 0: `go test -v ./internal/setupgen -run TestClientCapabilityConformance && task test:python && task license:check` (round 6)
- exit 0: `go test ./internal/surfaces ./internal/setupgen ./cmd/engram` (round 6)
- exit 0: `task skills:vendor && go test ./internal/skills && awk '/^description:/ { exit (length($0) > 1549) }' skill/engram/skills/curating-memory/SKILL.md` (round 6)
- exit 0: `task test:python && task lint` (round 6)
- exit 0: `task surfaces:gen && go test ./internal/server ./internal/surfaces ./cmd/engram` (round 6)
- exit 0: `openspec validate --all` (round 6)
- exit 0: `gh issue list --search "second scan capture in:title" --state open --json number,title,body` (round 6)
- exit 0: `task` (round 6)
- exit 0: `go test -v ./internal/surfaces -run "TestValidateClients/Complete_table"` (round 6)
- exit 0: `go test -v ./internal/surfaces -run "TestValidateClients/Missing_pair"` (round 6)
- exit 0: `go test -v ./internal/surfaces -run "TestValidateClients/Duplicate_pair"` (round 6)
- exit 0: `go test -v ./internal/setupgen -run "TestClientCapabilityConformance/Declared_hook_without_the_hook"` (round 6)
- exit 0: `go test -v ./internal/setupgen -run "TestClientCapabilityConformance/Supported_hook_cell_without_a_plugin"` (round 6)
- exit 0: `go test -v ./internal/setupgen -run "TestClientCapabilityConformance/Evidence_path_does_not_exist"` (round 6)
- exit 0: `go test -v ./internal/setupgen -run "TestClientCapabilityConformance/Evidence_path_does_not_exist/outside_the_repository"` (round 6)
- exit 0: `go test -v ./internal/setupgen -run "TestClientCapabilityConformance/Shipped_adapter_declared_as_none"` (round 6)
- exit 0: `go test -v ./internal/setupgen -run "TestClientCapabilityConformance/Skills_delivery_agrees_with_setup"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/Live handoffs"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/No handoff"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/Derived states are not counted"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/Handoffs of another caller"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/A handoff outside the spine scope"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/The count is exact for many handoffs"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/The handoff read fails"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDigestLeavesOutHandoffs/Handoff records are left out"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDigestLeavesOutHandoffs/Handoffs do not shorten a full group"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDigestLeavesOutHandoffs/Handoffs fill the page of a group"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDigestLeavesOutHandoffs/A handoff in the workspace or the user scope"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDigestLeavesOutHandoffs/Another caller's shared handoff"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeOrderAndOriginSource"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeStdinNeverRead"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDue/The due line comes before the catalog line"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeHandoffs/The handoff line comes before the due line"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeFullSpineFooter"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeUserTierDigest/Derived states are not shown"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeUserTierDigest/Records the caller does not own"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeEmptyOverlayOmitted"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeUserTierDigest/User-wide group"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeUserTierDigest/Full user-wide group"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeUserTierDigest/Spine override names the user scope"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeOutputFormats/piped output stays text"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeOutputFormats/json on request"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeLinkedWorktreeJSON"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeRejections/unknown output format"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeDue/JSON carries the due count"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeOutputFormats/JSON carries the handoff count"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeOutputFormats/JSON with no handoff"` (round 6)
- exit 0: `go test -v ./internal/e2e -run TestPrimeRecallGateAndIsolation` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeUserTierDigest/User-wide derived states and other owners"` (round 6)
- exit 0: `go test -v ./cmd/engram -run "TestPrimeOutputFormats/json_on_request"` (round 6)

## Dropped

None.

## Lens notes

- verify: Read checks of tasks.md (batch 1): 2.4 cli.md, 3.4 plugin.md and upgrade.md, 4.1 curating-memory SKILL.md, 4.2 session-start-memory-recall, 4.3 tools.go and reference/tools.md, 4.4 openspec/config.yaml and CLAUDE.md were each read at head, and each document makes its statement. No unstated-document finding.
- verify: Prior R-13 (rule-declined record stored without a request) is fixed at head: SKILL.md now records a decline only when the user asks for it, and that ask is a request to remember.
- verify: Task 5.1 verifies by a read of gh output, not of a repository path, so it is not a read check in the form that this review checks.
- verify: The registry holds 9 capabilities and 54 declarations at head; no file outside openspec/changes, openspec/specs, .planning and docs/superpowers names capture-nudge or the PostToolUse hook. openspec/specs/client-capabilities/spec.md still names capture-nudge until the archive merges the delta.
- verify: Untracked __pycache__ files of the removed test_posttooluse_memory_capture_nudge.py remain under skill/engram/hooks/tests/__pycache__ in the working tree; pytest does not collect a .pyc without its source, so this has no consequence.
- verify: The verification runs run-05.log and run-06.log record --- PASS for TestValidateClients and each of its subtests, and for TestClientCapabilityConformance and each of its subtests, including Declared_hook_without_the_hook.
- verify: Prior rows R-6 to R-11 (the batch-2 requirements) were read at head and their defects are gone: the fixture fails only the handoff read, honours tags, the 9-record and page-full subtests exist, the lower-bound scenario left the spec with the exact total, and the property draws up to 100 handoffs and records with no short id.
- verify: internal/e2e/prime_test.go TestPrimeRecallGateAndIsolation now seeds handoffs in derived states and of another owner against a real server, but no run in verification-runs.txt names task test:e2e, so it is not counted as evidence of a grade; the unit request-shape assertions carry those scenarios.
- verify: The handoff read fails asserts the exit code of the returned error and empty stdout, not the stderr text; stderr gets the returned error through the shared root command, as in TestPrimeFailures.
- verify: TestPrimeHandoffs/The handoff read fails reads f.listAnswered without f.mu; the read happens after prime waited on every read, so the value is settled, but a -race run could flag it.
- verify: TestPropertyPrimeDigestHasNoHandoff cannot reach the page-full branch of primeDigest with fewer than 10 kept records (100 handoffs at most), so that branch rests on the subtest Handoffs fill the page of a group alone.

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
| R-13 | 4 | 5 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","4. The capture rule"],"a reader learns that a fact with a home does not go to engram and what counts as a home, that an agent stores at once only on a request of the user, that each other fact is a proposal"] | resolved | resolved in round 5 from fixed 5a219fe9efacaac48352c13eb9b9346e24bd04c2 | 4 |  | severity? should-fix 0.69 | The read check of task 4.1 says that a reader learns an agent stores at once only on a request of the user, and that each other fact is a proposal. At head, the section Proposing a rule of curating-memory still tells the agent to store a rule-declined decision record as soon as the user declines a rule. That is a store with no request and no yes. It contradicts the When to store section and the ask of proposal.md: the agent stores at once on a request "and in no other case". |

## Reviewed files

| path | content | patch |
|---|---|---|
| .licenserc.yaml | 1547f0bc3c3a7eb5fd95d480d04b8c302afdc4d2 | sha256:293d4856f638827f5dc6a7a25c6091a453b4d43999ea2740b1e794a6cbb6340f |
| CLAUDE.md | a7eed0c3ca384bef1449cc2ce1925ae3cf2886fd | sha256:c65746171eef09d20cf40a8048c4fb2f5d1872ab8d8d1dbcf336fc542c2a32ba |
| cmd/engram/prime.go | dfa27f01e38c0ebedf340b95cb122caaa53dcaa2 | sha256:8b64dc99d14dc1d4d3fbdc46101adaab7320a8337c821bb3f946401364ca58f7 |
| cmd/engram/prime_test.go | 55dd7fbf64ebc81cff9997a87d6ea48cd93ec209 | sha256:4ed032dd2e50220c4a61d83144a5929423e32ee1144249538658b91e0654f46b |
| docs-site/src/content/docs/contributing/testing.md | c2c66074ff1b97f6686192c6fe4e2bd16d4ab5ac | sha256:1ec5e9c88a49a35560440a93b7f4eee7d86a036720b24b28be4423669abbf47a |
| docs-site/src/content/docs/guides/cli.md | e5f406c998073b90b661e9dc81819f948c3c0a46 | sha256:ed80cd70b54ef6a9b3ee44cda3550cad1b45ad6b497e9c8ca7fcfa7d3cf52acb |
| docs-site/src/content/docs/guides/plugin.md | c83fd578414af50b1e45686b75d810e300db4496 | sha256:2b3d090c68f1641607194be97b532d9f5062a0d9bc8c305f572eaec312fd3794 |
| docs-site/src/content/docs/guides/upgrade.md | b025a427ba40cc3ceeee1aaff32d78a0c137db66 | sha256:945e44e0a5973a74189d83c41e903ebf86e478bd58f0d61d9fcb94d9cc67cec7 |
| docs-site/src/content/docs/reference/clients.md | 221323cff57704128499def46f260e6399153fe0 | sha256:24a685d1a4eafedbb8353a58f8aa0e4d1d928428f373b7cb297c4f96993d4cf4 |
| docs-site/src/content/docs/reference/tools.md | bb0c8d476fcbbeac923dfb1e75603c14a75183ca | sha256:77b1fb395d029055dedc107348d60c6df18f629ece700f4bd59f57831c457750 |
| internal/e2e/prime_test.go | f30a0b404010fbb5a0ba82c28bff358227368ef7 | sha256:8a1dd6397505d63c3677211b08c865404bdda258badff35c81c3db533d0ba163 |
| internal/server/tools.go | 53566c89d2850c719c45a9e2505de6032eb03fe3 | sha256:d3b34c5ad722481eb96d82891140d63c8be5910481e2968700fe1e198759f6ec |
| internal/setupgen/clients_conformance_test.go | 86e02290aa2e2072d6e7ff1824b72a79dccb8443 | sha256:e7d21ff0474317f290865793a6bcb3f2390ee248319aedd326fd53b3b436aee7 |
| internal/skills/data/curating-memory/SKILL.md | 814377624154f6283a1eb70d85da2f5bddc54c07 | sha256:bf21275a3c21a6eced823aac159dd9368cc10faa94443d499e75d36c22fbf0f5 |
| internal/surfaces/clients.go | 7f995c7728506cf9ea2c42e0f50eb3ee45ae7d38 | sha256:4bf94e584fe184ad910c848fceb5b1993647500ec1a3e6d5e2740b7724ed3f0e |
| internal/surfaces/clients_test.go | a0a93eee0d2284d19455c9477e2250738f0c6164 | sha256:2bea1d5bded817eae68b2b5ebe203be38110fc173337f4cb00d06983bf396b54 |
| internal/surfacesgen/main_test.go | 00c7428ee8f8fab88e3d516dc94c68216466b7f2 | sha256:206a81d033757e2c77882b732cc99203a6f49526565f34eee40d08b5f7b53b37 |
| openspec/changes/memory-capture-restraint/.openspec.yaml | 35128021f6961aa79bb37d1c457adf3bb4c80b88 |  |
| openspec/changes/memory-capture-restraint/clarify.md | 9cf25623a34fcd387196158731286f320f6a9a81 |  |
| openspec/changes/memory-capture-restraint/design.md | 6a2209d8dddbc37055cdfab2033c6355b3d9bbd6 |  |
| openspec/changes/memory-capture-restraint/explore.md | 6525112ddc8a639e25688190a150dc823dab5ef5 |  |
| openspec/changes/memory-capture-restraint/proposal.md | b063cc546f91ad1991f6d9a9e27c03e9789cc85c |  |
| openspec/changes/memory-capture-restraint/specs/client-capabilities/spec.md | 4c38b602f61b879fe288a9aa4320e7152559d246 |  |
| openspec/changes/memory-capture-restraint/specs/session-primer/spec.md | d8e6af1ebaaaeca3d322496dacbca59301fada48 |  |
| openspec/changes/memory-capture-restraint/tasks.md | sha256:8dadeea854a5b64caff5291a241cfdbc61dcf055229e575d0ef2ea095c0f937b |  |
| openspec/config.yaml | e65f194cdbc1b24e4d825512a57c7b02995d1525 | sha256:a3313bf74b632eaad376160ddfe86aa16f3ad085248f63f9e11f8a01cee3a092 |
| openspec/review.json | absent |  |
| skill/engram/hooks/hooks.json | 06ae90a24b584b470c2de6b4dd297a25cfbee816 | sha256:ae0bce96a353b4f9d14f2e665ce3698f3b5a00e8970583c3f91a224369134e4c |
| skill/engram/hooks/posttooluse-memory-capture-nudge | absent | sha256:d203e6409cf3edd0af1857d2a5c268266a9dc2dbffe4835e8e841317eea92043 |
| skill/engram/hooks/session-start-memory-recall | 59060a24699965da941406b14a02d16cb6cb8958 | sha256:96331e9e67f39d36d73055d3f49a442b69bef14eafee5738434dfa55db541a90 |
| skill/engram/hooks/tests/test_plugin_config.py | 099e530dc43ffa3627b47dade3901b57e83b3a37 | sha256:46533d54d4409c528beea5523f088a24d8e49c82969c7301aa52353f75a6f0d3 |
| skill/engram/hooks/tests/test_posttooluse_memory_capture_nudge.py | absent | sha256:5de5fc0c069b08a130034439ca7cfe9195ec490ab8d7c1c632a959d0590af50d |
| skill/engram/hooks/tests/test_session_start_memory_recall.py | 99daf44825cac1f1a965e23ff33a189c352bddc4 | sha256:20b771b913950cfece040286b693b3f21c89417cf37461847afbd122c9b287ae |
| skill/engram/skills/curating-memory/SKILL.md | 814377624154f6283a1eb70d85da2f5bddc54c07 | sha256:bf21275a3c21a6eced823aac159dd9368cc10faa94443d499e75d36c22fbf0f5 |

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
