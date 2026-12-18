---
verdict: approve
phase: plan
reviewed_at: 2026-12-18T21:57:39+00:00
head: d26ddeb5fc9dbfa4bad34ec7b5ae276cfaa7d9af
round: 3
next_id: 13
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| Look at the skill that is prompting for memory capture: it encourages way too much cruft storage. | goal | task 4.1 |
| Look at the hook that is prompting for memory capture: it encourages way too much cruft storage. | goal | Each client declares each capability once; Declarations agree with our own adapters; task 4.2 |
| The `curating-memory` skill gets a test for a fact that already has a home. A home is a place that a later session reads for work in that area: a spec, a design, the code, an instruction file or an open issue. A fact with a home does not go to engram. A pull request or a commit is a home for what was done. It is no home for a standing decision about what to do next. | what-changes | task 4.1 |
| The skill gets a rule for the moment of a store. If the user asks an agent to remember something, the agent stores it at once, and in no other case. Any other fact that passes the test is a proposal of one line in the report on the work, and the agent stores it after a yes. A proposal never stops work in progress. The agent drops a proposal that gets no answer, and does not repeat it. | what-changes | task 4.1 |
| A supersede or an update that the user did not ask for is a proposal too. A rule proposal gets the same timing. Only the user blesses a rule, as before. | what-changes | task 4.1 |
| The session-start hook keeps its two guidance paragraphs with new text. The precedence paragraph keeps the routing: engram, and not beads, is the store for durable memory. It loses the words about the moment and the afterthought. The capture paragraph states the new rule and the test, and loses the sentence that tells the agent to store what is still unsaved before it finishes. | what-changes | task 4.2 |
| The PostToolUse capture reminder goes away: the hook, its entry in `hooks.json`, its tests and its documents. | what-changes | Declarations agree with our own adapters; task 3.4 |
| The capability `capture-nudge` goes away: in the client capability registry, the conformance test and the generated reference page. The registry then holds 9 capabilities. The `capabilities` string of each `engram setup` row loses its `capture-nudge` pair. | what-changes | Each client declares each capability once; Declarations agree with our own adapters |
| `engram prime` leaves each record with the tag `handoff` out of the recall digest. One line after the digest gives the count of live handoffs of the repository and the id of the newest one. The JSON document gets the same facts in a new key. | what-changes | The primer names live handoffs; The digest leaves out handoff records; Prime emits a session primer; Recall digest; Primer output format |
| The description of the `store_memory` tool gets one sentence with the test and the rule, because a client without the plugin reads only that description. | what-changes | none |
| The apply guidance of this repository loses its entry about engram, which tells an agent to store each decision at once. | what-changes | none |
| The documents follow: the plugin guide, the upgrade guide, the CLI guide, the tools reference and the memory contract in `CLAUDE.md`. | what-changes | task 2.4; task 3.4; task 4.3; task 4.4 |
| A GitHub issue asks for a second scan of the transcripts two weeks after the release. If the numbers did not move, a consent gate at the tool is the next change. | what-changes | none |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The description of the `store_memory` tool gets one sentence with the test and the rule,"] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.61 | The What Changes item for the store_memory description has no requirement and no read check. The one read check in task 4.3 reads reference/tools.md and only says that it does not contradict the description. It never states that the description in internal/server/tools.go holds the home test and the store rule. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The apply guidance of this repository loses its entry about engram, which tells an agent to store each decision at once."] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.67 | The What Changes item that removes the engram apply-guidance entry from openspec/config.yaml has no requirement and no read check. Task 4.4 runs `openspec validate --all`, which passes with the entry still there. Its only read check is of CLAUDE.md. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"A GitHub issue asks for a second scan of the transcripts two weeks after the release. If the numbers did not move, a consent gate at the tool is the next change."] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.68 | The What Changes item for the GitHub issue about a second scan has no requirement and no read check. Task 5.1 checks only that an open issue matches a title search. Nothing checks that the issue gives the baseline numbers of proposal.md or names a consent gate at the tool as the next change. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Scenario: Declared hook without the hook"],"the conformance test fails and names `claude-code` and `session-primer`"] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.64 | The planned conformance case for 'Declared hook without the hook' removes SessionStart, which empties hookEvents once PostToolUse is gone, so host-hooks of claude-code also fails and the harness's exactly-one check stops the case. |
| R-5 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D4: Remove the capability from the registry"],"its case of a declared hook without the hook removes the SessionStart hook"] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | D4 and task 3.2 rewrite the conformance case 'Declared hook without the hook' so that it removes the SessionStart hook. At head, that leaves no hook event once PostToolUse is gone. The supported claude-code host-hooks cell then fails as well. The case asserts exactly one problem, so the rewritten case fails even though the behaviour is intact. |
| R-6 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/session-primer/spec.md","Scenario: The handoff read fails"],"stdout is empty, stderr reports the failure, and the command exits with the CLI's exit code for that failure class"] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | The fixture's listErr fails every ListMemories call, so a subtest for 'The handoff read fails' also fails the digest reads and passes even when prime swallows a handoff read error the way it swallows a due read error. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/session-primer/spec.md","Scenario: Handoffs of another caller"],"the line counts 2 handoffs: the caller's own record and the `shared` record, and never the `private` record"] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | The subtests for derived states and another caller prove their THEN only by the handoff request shape, yet the shape TestPrimeRequestShape checks omits tags, scope and visibility, and the fixture ignores tags, so a request with no tag filter or visibility private passes. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: The digest reads a larger page and drops handoffs"],"A group that keeps 10 records is full."] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | No test covers a group that keeps fewer than 10 records while its page holds 10 or more because of handoffs; prime sets the full flag from the length of what it read, so a filter placed after that line prints the older-records note on 9 records. |
| R-9 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Scenario: Full handoff page"],"the line gives the page size as a lower bound, and the JSON document marks the count as a lower bound"] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | The JSON half of 'Full handoff page' has no planned assertion: task 1.1 covers the scenario before the handoffs key exists, and task 1.2 adds only the subtests for count 2 and count 0. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D2: The digest reads a larger page and drops handoffs"],"The result is the same while a scope holds at most 100 live handoffs."] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  |  | D2 guarantees the digest is right while a scope holds at most 100 handoffs, but every planned digest case holds 5 or fewer handoffs, and task 2.2 names no generator bounds, so the 110 page edge is never reached. |
| R-11 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I2: The text primer and the JSON document give the same handoff count and the same newest id for the same store."] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.63 | A newest handoff without a short_id renders as its UUID in text through primeHandle, but D3 makes the JSON newest the short id and omits an empty one, so I2 breaks for such a record, and Not covered does not list it. |
| R-12 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D7: The rule in the skill"],"a durable fact that the user states is a trigger for a proposal, not for a store."] | fixed | f69d2640fe24efd29821ac9eff157f6384ab11a2 | 1 |  | severity? should-fix 0.63 | D7 rewrites the curating-memory description, which is about 1500 characters today, against the 1536-character listing cap of Claude Code; nothing checks the length, so added proposal text can push its last triggers past the cap. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/memory-capture-restraint/.openspec.yaml | 35128021f6961aa79bb37d1c457adf3bb4c80b88 |  |
| openspec/changes/memory-capture-restraint/clarify.md | 9cf25623a34fcd387196158731286f320f6a9a81 |  |
| openspec/changes/memory-capture-restraint/design.md | b4e427b76b12b3d48097c07bf43e355c5440e70a |  |
| openspec/changes/memory-capture-restraint/explore.md | 6525112ddc8a639e25688190a150dc823dab5ef5 |  |
| openspec/changes/memory-capture-restraint/proposal.md | b063cc546f91ad1991f6d9a9e27c03e9789cc85c |  |
| openspec/changes/memory-capture-restraint/specs/client-capabilities/spec.md | 4c38b602f61b879fe288a9aa4320e7152559d246 |  |
| openspec/changes/memory-capture-restraint/specs/session-primer/spec.md | feee36a5bddda8acdb9d9c66e527f6ec92ad4748 |  |
| openspec/changes/memory-capture-restraint/tasks.md | sha256:456b459e2e605522c0c8db65c2b0220da9e1c27b303b24354d5fe35a6291750f |  |
