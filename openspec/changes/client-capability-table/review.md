---
verdict: approve
phase: plan
reviewed_at: 2026-12-12T02:14:44+00:00
head: 8ff36d0b4c0713433e1f16d0b389ec29a1ada75c
round: 2
next_id: 15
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

- osr-plan-edges: What do `client` and `rule_enforcement` hold in the JSON primer when no client is named, when no rule is listed, and outside a repository? D6 gives the shape `level` and `line`, but a run with no client has no declared level, and the one JSON scenario covers a named client with rules.

## Intent

| item | source | requirements |
|---|---|---|
| One declaration per client and capability, rendered into the documentation. | goal | Each client declares each capability once; A declaration has exactly one level; The reference page renders the registry |
| `engram setup` reports the level of each client. | goal | Setup rows report client capability levels; Capability levels never change a setup outcome |
| A client with no enforcement says so at session start. | goal | The primer states rule enforcement; The session-start hook names its client; Prime takes a client name; No client is declared to enforce rules until a judge ships |
| A client capability registry in `internal/surfaces`. It holds one declaration for each pair of a client and a capability. A declaration has a level: `supported`, `partial`, `none`, `unknown` or `planned`. It also names the adapter that engram ships, the evidence and the issue that tracks a gap. An `unknown` cell also names how to verify it. | what-changes | Each client declares each capability once; A declaration has exactly one level; An unknown cell names its verification; Each gap names its tracking issue |
| The clients are the four `engram setup` targets (`claude-code`, `codex`, `opencode`, `generic`) and the two hosted connectors that the deploy guide names (`claude-ai`, `chatgpt`). | what-changes | Each client declares each capability once; Client ids are stable |
| Six capabilities exist today: MCP tools, the session primer, the capture nudge, skills delivery, form elicitation for consent, and host hooks. | what-changes | Each client declares each capability once |
| Four capabilities are planned: the rule judge, the in-session review surface, the events consumer, and observation recording. | what-changes | Each client declares each capability once; A declaration has exactly one level; No client is declared to enforce rules until a judge ships |
| `task surfaces:gen` renders the registry into a new reference page, `docs-site/src/content/docs/reference/clients.md`. The existing CI diff gate keeps the page in sync. | what-changes | The reference page renders the registry |
| `engram setup` reports the capability levels of each runtime row, in text and in JSON. | what-changes | Setup rows report client capability levels; Capability levels never change a setup outcome |
| Each entry point that shows the rules says whether the client enforces them. `engram prime` prints one line for a client that does not enforce rules. The session-start hook names its client to prime, and its fallback text carries the same line. The `curating-memory` skill and the `list_rules` tool description name the clients that enforce rules. Today that is no client. | what-changes | list_rules states where rules are enforced; Prime takes a client name; The primer states rule enforcement; The session-start hook names its client; No client is declared to enforce rules until a judge ships |
| A conformance test compares our declarations with our own adapters: the setup runtimes, the plugin hooks, the skill delivery and the rendered lines. It asserts nothing about the behavior of a third-party client. | what-changes | Declarations agree with our own adapters |
| Each gap that an upstream change can close has a GitHub issue that names that change. The registry links the issue. Three issues are new, and the owner sees them before they are filed. | what-changes | Each gap names its tracking issue |
| Each client id is stable, so that the observation lane (#1084) can count corrections per client later. | what-changes | Client ids are stable |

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
| 1 | plan | pass | c5590a445fe9691b95fdfbd58c0e0db59ad8cea7 | eb602d9b6f85c31db795cc2a3490ce7636b72d761421855e21cdf0d32abba0de | d39f029cdc8e | changes-requested | 14 | 0 | 0 | 0 |  |
| 2 | plan | check | 8ff36d0b4c0713433e1f16d0b389ec29a1ada75c | 8758bdf29fca2f61cbc2dc891dba8908cd3a2fc4514fc98fd75043971a5c07a0 | 6cfe666cd70c | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Requirement: Declarations agree with our own adapters"],"`supported` or `partial` cell SHALL have that adapter. A `none` cell SHALL have none. The test"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | D9 compares the hook capabilities with hooks.json for claude-code only, and forbids only `none` for the plugin runtimes. A false `supported` on session-primer, capture-nudge or host-hooks for opencode or generic passes every check of D9, so the requirement that a supported cell has its adapter is not produced, and I2 is not enforced. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Scenario: Unknown cell on the page"],"each `unknown` cell shows its verification steps beside it"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.61 | No task proves that the page shows the verification steps of each `unknown` cell. Task 2.3, the only task that covers the requirement, tests the validator only, and tasks 3.2 and 3.3 check regeneration and drift, never the content. A renderer that drops the steps passes every planned check. |
| R-3 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D3: The first table"],"native copy in `internal/setup/opencode.go`, and the printed guidance in"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | D3 cites printed skill guidance in internal/setup/generic.go as the evidence for generic/skills = partial. That file authors only the MCP config and sets SkillFormatNone. The guidance comes from setupApplySkillsFacet in cmd/engram/setup.go, as skills_content in the JSON report. D9 then asks the level to agree with Plan.Skills.Format, which for generic says that no skills target exists. |
| R-4 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Conformance against our own adapters"],"Factor the comparison into a helper that takes a declaration table. Each subtest then feeds a changed copy."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | Task 4.1 gives the conformance helper only a declaration table to vary, but two of its scenarios vary the adapter: a `hooks.json` with no PostToolUse hook, and an opencode plan with no native skills target. In both, the declaration keeps its real value `supported`, so a changed table cannot build the WHEN step. |
| R-5 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The registry"],"Add the subtest `Rule judge today` to `TestValidateClients`."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The rule that no `rule-judge` cell is `supported` or `partial` has one planned subtest, `Rule judge today`, and the task names no edge value for it. The real table holds only `planned` and `none`, so the subtest passes on it even if `ValidateClients()` never checks the rule. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/client-capabilities/spec.md","Requirement: A declaration has exactly one level"],"`supported` and `partial` SHALL name the adapter that engram ships and its evidence."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The spec requires a `supported` or `partial` declaration to name its adapter, and a `none` declaration to state that there is none. The rule list of `ValidateClients()` in D2 has no check of the `Adapter` field, and no task tests one. A `supported` cell with an empty adapter, or a `none` cell with an adapter, passes validation. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D9: The conformance test reads our adapters only"],"Each `Evidence` path exists in the repository."] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | D9 requires each `Evidence` path to exist, but no subtest of task 4.1 feeds a path that does not exist. The run on the real table passes also when the check is absent or resolves from the wrong directory. This check is the only conformance the hosted `supported` and `partial` cells get. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/rule-memory/spec.md","Scenario: Description and reference agree"],"the sentence in `reference/tools.md` and in the `curating-memory` skill equals the sentence in the `list_rules` description byte for byte"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The scenario needs the same sentence in three places, but task 8.1 compares the description with `reference/tools.md` only. If the `rule-enforcement` target for the skill is missing in the generator, the skill region stays empty, regeneration gives no diff and the test passes. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","3. The generated page and regions"],"run the CI step `go run ./internal/surfacesgen && git diff --exit-code -- docs-site/`"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The `Stale page` check of task 3.3 gives a wrong result on an uncommitted page. `git diff --exit-code` ignores an untracked file, so it exits 0 for the new `clients.md`; a probe confirmed this. Uncommitted edits of task 3.1 to `tools.md` make it exit 1 for the wrong reason. The command also omits the message that the THEN step requires. |
| R-10 | 1 | 1 | should-fix | in-change | next-change | ["artifact",["specs/client-capabilities/spec.md","Requirement: Client ids are stable"],"A client id SHALL NOT change once a release ships it,"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | The spec says that a client id never changes after a release ships it and that the ids are unique. The plan compares only the four setup ids with `setup.Names()`. Nothing pins `claude-ai` and `chatgpt`: a rename to another kebab-case id passes the format check and the pair count. No subtest covers a repeated client id, and `## Invariants` lists neither rule. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","6. The primer"],"`Client that enforces rules` (on a test table)"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  |  | Task 6.2 tests `Client that enforces rules` on a test table from `cmd/engram`, but D7 gives `RuleEnforcementLine` only a client id, so it reads the package literal. A test in another package cannot give it a table, and the real table never holds `supported` for `rule-judge`. The scenario then has no reachable test of the primer. |
| R-12 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Open Questions"],"The key name `ENGRAM_CLIENT`. The key is only read by `engram prime` today, and a later change"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.71 | The key name ENGRAM_CLIENT is listed as an open question, but the session-primer spec and task 6.1 already fix it. A rename would change the spec, so it is not a deferrable question. |
| R-13 | 1 | 1 | suggestion | in-change |  | ["path","docs-site/src/content/docs/guides/agent-setup.md",241] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.68 | A Claude Code whose plugin CLI does not work gets the native skills copy and no hooks, but its setup row still reads session-primer=supported. No scenario covers this row, and Not covered does not list it. |
| R-14 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/session-primer/spec.md","Requirement: Prime takes a client name"],"`--client` SHALL take precedence over `ENGRAM_CLIENT`. An empty"] | fixed | 9e5cc8d44890c4dcff814041af6eb47992101039 | 1 |  | severity? should-fix 0.72 | An explicitly empty `--client ""` with `ENGRAM_CLIENT` set has no scenario and no entry in `## Not covered`. The flag overlay turns it into an empty value, so prime silently drops the variable and names no client. The neighbour `--scope ""` is a usage error. A blank value such as `ENGRAM_CLIENT=" "` is also not stated. |
