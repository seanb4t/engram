---
name: memory-capture-restraint
mode: full
status: adopted
recall: done
---

# Exploration: memory-capture-restraint

## Problem

Question: Which change to the capture guidance of the engram plugin makes an agent store only a fact that no other artifact holds and that the user wants stored?

Why: The plugin tells an agent to store each durable fact at once. The operator read two weeks of sessions and found that most records repeat a spec, an issue, a pull request or a commit, and that nobody reads them later. The session primer then spends its digest on such records and on handoffs.

If nothing is done: The store keeps growing. When the other artifact changes, its copy in the store goes stale. Recall returns them beside the records that matter, each one costs a later curation step, and the digest shows less of what a new session needs.

- K1: The design intent stays: explicit, zero-junk, correctable, and no auto-extraction (CLAUDE.md, "Memory contract").
- K2: engram stays the store for durable memory in a repository that also has beads memory. Only the urgency of the text changes, not the routing (F13).
- K3: The guidance surfaces move together: the skill, its vendored copy, the hooks, CLAUDE.md and docs-site (F15).
- K4: The plugin is for every user of engram. Its text names no skill or tool outside the plugin.
- K5: The rule path keeps its consent: an agent proposes a rule, and only the user blesses it.
- K6: A proposal never stops work that is in progress (the operator, 2026-12-18).

## Parts

- The taxonomy of the `curating-memory` skill: what to store and what not to store.
- The rule for the moment of a store: on a user request, or as a proposal that the user accepts.
- The session-start hook text: the precedence paragraph and the capture paragraph.
- The PostToolUse capture reminder and its capability `capture-nudge`.
- The recall digest of `engram prime`: the place of handoff records.
- The apply guidance line in `openspec/config.yaml` of this repository.
- The description of the `store_memory` tool, which each client reads, with or without the plugin.
- The documents that describe these parts: docs-site guides, the generated client reference, CLAUDE.md.

## Facts

| id | fact | source |
|---|---|---|
| F1 | The session-start hook adds two paragraphs to the primer. The precedence paragraph tells the agent never to "lift" facts into engram "as an afterthought", and to "capture them in engram the moment they are established". The capture paragraph says to store durable facts as the session progresses, and "before you finish take one moment to store anything durable still unsaved". | `skill/engram/hooks/session-start-memory-recall` lines 45 to 73, 149, 241 |
| F2 | A PostToolUse hook with the matcher `Edit\|Write\|NotebookEdit` sends one capture reminder per session, limited by a marker file in the temporary directory. | `skill/engram/hooks/hooks.json` and `skill/engram/hooks/posttooluse-memory-capture-nudge` lines 34 to 91 |
| F3 | The skill says "capture into engram the moment a fact is established". Its junk taxonomy excludes transient state, progress, secrets, timestamps, tool output and "anything trivially re-derivable". It has no test for a fact that another artifact records, and no consent step for an ordinary store. | `skill/engram/skills/curating-memory/SKILL.md` lines 31, 41 to 47 |
| F4 | The skill has a vendored copy that `task skills:vendor` writes. | `internal/skills/data/curating-memory/SKILL.md` |
| F5 | The apply guidance of this repository holds this entry: "Store durable decisions and gotchas in engram when they are established, not at the end." | `openspec/config.yaml` line 119 |
| F6 | The spec requires that the hook injects the primer "together with its guidance on store precedence and memory capture". It does not fix the wording of that guidance. | `openspec/specs/session-primer/spec.md` lines 252 to 257 |
| F7 | The spec requires that the digest lists up to the 10 most recent records that recall shows, per scope. The code asks `ListMemories` with a scope and the limit 10, and no other filter. | `openspec/specs/session-primer/spec.md` lines 132 to 138, and `cmd/engram/prime.go` lines 31 to 34, 324 to 328 |
| F8 | `ListMemoriesRequest` has only filters that include: `categories`, and `tags` that a record must all carry. It has no filter that excludes. | `proto/engram/v1`, message `ListMemoriesRequest` |
| F9 | `capture-nudge` is a declared client capability. `claude-code` is `supported` through the PostToolUse hook, `codex` is `unknown`, and four other clients are `none` with an issue each. If `claude-code` is `supported` and `hooks.json` declares no PostToolUse hook, a conformance scenario fails. | `internal/surfaces/clients.go` lines 45, 114, 136 to 141, and `openspec/specs/client-capabilities/spec.md` lines 16, 151 to 159 |
| F10 | The tag `handoff` is known to the specs of engram: a record with this tag and a `not_after` is a due record. | `openspec/specs/due-records/spec.md` lines 26 to 32, 135 to 138 |
| F11 | Measured in the Claude Code transcripts of the operator from 2026-12-03 to 2026-12-18: 141 sessions, 67 of them wrote to engram, 146 distinct writes. 52 writes were handoffs. Of the 94 others, 9 followed a request of the user to store, about 25 came from an end-of-session skill that asks first, and about 60 were stored in the middle of a session with no question. 75 sessions got the PostToolUse reminder, and 5 writes came within 100 transcript lines of it. | a scan of the transcripts under `~/.claude/projects`, made in the session of 2026-12-18. The scripts and the transcripts are not in the repository |
| F12 | In the store of the operator, of the records created since 2026-12-04: 74 live records are neither handoffs nor rules, and 55 of them have the access count 0. The access count rises on a `get_memory` fetch and on an update, and not when a record shows in a search, a list or the primer. So these 55 were never opened in full. 13 records were superseded in the same period. All 52 handoff records carry the tag `handoff`, the category `handoff` and a `not_after`. | `engram list --cross-spine --created-after 2026-12-04T00:00:00Z --limit 1000 --output json` on 2026-12-18 |
| F13 | A decision of 2026-06-28 added the words "never lift as an afterthought" and the digest. The reason was a repository with beads memory, where sessions did not use engram at all. The digest also served as proof that recall ran. The most recent records were the only cheap order at session start. | engram `cfqq122naz` |
| F14 | A direction that the operator agreed to on 2026-12-01: an observation becomes a record only through a proposal that the user approves. | engram `0x1ds6bb7m` |
| F15 | A convention: guidance for agents ships in the same pull request as the capability, and the skill, CLAUDE.md and docs-site move together. | engram `yaj7dqz9qq` |
| F16 | The primer of this repository on 2026-12-18 shows 5 handoff records in the 10 lines of the repo-wide group. | the output of `engram prime` at the session start |
| F17 | Three changes are active: `review-queue`, `mcp-skills-extension` and `mcp-events-memory-revealed`. Each one changes or delivers the `curating-memory` skill. `review-queue` adds a detector that proposes the delete of an expired handoff. | `openspec list`, the three `proposal.md` files, and `openspec/changes/review-queue/design.md` line 89 |
| F18 | These files describe the reminder hook and move with it: two docs-site guides, the generated client reference, the hook tests and the license scope. | `docs-site/src/content/docs/guides/plugin.md` lines 10, 119 to 121, `guides/upgrade.md` line 317, `reference/clients.md`, `skill/engram/hooks/tests/`, and `.licenserc.yaml` line 99 |
| F20 | The description of `store_memory` says "Persist a deliberate, well-formed memory. Do NOT store transient state, secrets, or timestamps." It has no test for a fact that another artifact records. | `internal/server/tools.go` line 3243 |
| F21 | The skill tells the agent to propose a rule "inline, at the moment the trigger fires", and never in a batch. | `skill/engram/skills/curating-memory/SKILL.md` lines 72, 92 |
| F22 | The registry says that the `host-hooks` cell of Codex is supported "when both hooks run". The conformance scenario "Declared hook without the hook" uses `capture-nudge` as its example. Codex gets the hook tree of the plugin from `engram setup`, so it gets the same hooks as Claude Code. | `internal/surfaces/clients.go` line 114, `openspec/specs/client-capabilities/spec.md` lines 156 to 159, `docs-site/src/content/docs/reference/clients.md` lines 59 to 78 |
| F23 | `engram prime` makes its reads in parallel. | `cmd/engram/prime.go` lines 318 to 340 |
| F19 | No Go test and no hook test pins the words "afterthought" or "before you finish". A Go test compares the rule enforcement line of the hook with `engram prime`. | `rg` over `cmd`, `internal` and `skill/engram/hooks/tests` on 2026-12-18 |

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | An agent follows a restraint that is only text in a skill and in the primer. | The store grows as before, and only a gate at the tool stops it. | accepted | The operator accepted the risk on 2026-12-18, with a second measurement two weeks after the release (R1). P2 is evidence against the assumption. | none: the record of this exploration holds it, and the change adopts the record |
| A2 | The PostToolUse reminder causes few of the writes, so its removal alone changes little. | The removal is the main lever, and the text matters less. | tested | F11: 5 of 146 writes came near the reminder | none: a measurement, not a decision |
| A3 | A record that the user did not ask for and that another artifact holds has no reader later. | The cruft test removes records that recall needs. | accepted | F12 supports it in part: 55 of 74 records were never opened in full. A summary in a search or in the primer leaves no count. The operator accepted on 2026-12-18 that a fact can be lost (R2). | none: the record of this exploration holds it, and the change adopts the record |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Which test separates cruft from a record worth a store? | A fact does not go to engram when it has a home. A home is a place that a later session reads when it works in that area: a spec, a design, the code, an instruction file or an open issue. A pull request or a commit is a home for what was done. It is no home for a standing decision about what to do next, so such a decision can still be a proposal. (First answer of the operator: a pull request and a commit were full homes. O1 changed it.) | operator | no | yes | yes |
| C2 | What does this change do with handoff records? | It changes only their place in the primer digest. The question that the end-of-session skill asks its judge lives in another repository, and becomes an issue there. | operator | no | yes | yes |
| C3 | What happens to the records that exist? | Nothing in this change. A curation sweep with the consent of the operator comes later. | operator | no | yes | yes |
| C4 | When does an agent store in the middle of a session? | At once only when the user asks it to remember something. Any other fact that passes C1 becomes a proposal of one line in the report on the work, and the agent stores it after a yes. A proposal never stops work in progress (K6). The sentence "before you finish, store anything still unsaved" goes away. | operator | no | yes | yes |
| C5 | Does the PostToolUse reminder stay, and does the capability `capture-nudge` stay? | Both go: the hook, its tests and its documents, and the capability in the spec, the registry, the conformance test and the generated reference. | operator | no | yes | yes |
| C6 | Does the primer still say that handoffs exist? | Yes, in one line below the digest: the count of live handoffs of this repository and the id of the newest one. | operator | no | yes | yes |
| C7 | What happens to the apply guidance line of F5? | The change deletes it. The other repositories of the operator that hold the same line are outside this change. | agent | no | no | yes |
| C8 | Does the precedence paragraph keep its routing? | Yes. It keeps "engram, not beads, for durable memory" and loses the words about the moment and the afterthought (K2). | agent | no | no | yes |
| C9 | How does the digest leave handoffs out? | `engram prime` reads the records with the tag `handoff` first, then reads 10 records plus that count, and drops the tagged ones. The API gets no new filter. | agent | no | no | yes |
| C10 | Does the rule also go into the tool? | Yes. The description of `store_memory` gets one sentence with the test of C1 and the rule of C4, because a client without the plugin reads only that. | agent | no | no | yes |
| C11 | Does the server ask the user in a form before each store? | No. This change is text, one hook removal and the digest. A form for each store is a later step, if a new measurement shows that the text did not hold. | agent | no | yes | yes |
| C12 | What happens to a proposal that gets no answer? | The agent stores nothing and does not repeat it. | agent | no | yes | yes |
| C13 | Does a correction of a stored record need a yes? | Yes. A supersede or an update that the user did not ask for is a proposal too. | agent | no | yes | yes |
| C14 | In which order do this change and the three active changes land? | This change first, because it is small. The other three then build on the new text of the skill. | agent | no | no | yes |
| C15 | When does an agent propose a rule? | With the same timing as C4: in the report on the work, and never in the middle of it. Only the user blesses a rule (K5). | operator | no | yes | yes |

## Options

None.

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | the tag `handoff` on a record. A skill outside this repository writes it. | If the writer uses another tag, its handoffs show in the digest again, and the handoff line counts 0. The due records of engram depend on the same tag today (F10). | A record that moves from the workspace scope to the spine keeps its tags, so each group of the digest filters it. | not supported: engram has no copy of a record | The new record of a supersede carries its own tags. With the tag it is a handoff. | A new handoff carries the tag, so the primer leaves it out and counts it. |
| N2 | the capability name `capture-nudge` in the registry, the spec, the conformance test, the generated reference and the `capabilities` string that `engram setup` prints. No record holds it. | not supported: the change deletes the name | not supported: the change deletes the name | not supported: the change deletes the name | not supported: the change deletes the name | A later change can declare it again. Nothing stored refers to the old one. |
| N3 | the hook file `posttooluse-memory-capture-nudge`, which `hooks.json` names | not supported: the change deletes the file and its entry together | not supported: the change deletes the file and its entry together | An installed copy of the plugin holds `hooks.json` and the file of one version, so no copy names a file that is gone. An old copy keeps the reminder until its update. | not supported: the change deletes the file | not supported: the change deletes the file |
| N4 | the marker file `engram-capture-nudge-<session>` in the temporary directory | not supported: nothing reads it after the change | not supported: nothing reads it after the change | not supported: nothing reads it after the change | not supported: nothing reads it after the change | No new marker appears. The old ones stay until the system clears the directory. |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | What a memory feature of a coding agent tells the agent not to save | borrow | "documentation for a coding agent's persistent memory that says what the agent should and should not save, such as not saving what the code, git history or project instruction files already record" | https://code.claude.com/docs/en/memory and https://code.visualstudio.com/docs/agents/run/memory | Claude Code auto memory skips what it can derive from the codebase and what the instruction files already say, and keeps "decisions that Claude can't derive from the code or git history". The VS Code page sends reviewed team knowledge to source-controlled documents, and says to remove the memory after the move. Both are the home test of C1. We borrow the wording pattern and write our own text. |
| P2 | Whether a text rule alone keeps a memory store clean | borrow | "report or post-mortem on agent long-term memory filling with low-value or stale memories, and how write gating or user confirmation before saving fixed it" | https://github.com/NousResearch/hermes-agent/issues/96795 | A user of another agent reports that rules in the prompt did not hold, because "the agent is the actor judging itself", and asks for a mode where the agent writes only on an explicit request of the user. This is evidence against A1, and for a consent step. |

## Walkthrough

1. The user starts a session in a repository with the plugin. The primer shows the rules, then the group "Repo-wide memories" with 10 records, and none of them is a handoff. One line follows the group:

   ```text
   Handoffs: 5 live in this repository, newest h1ts0v91hh. Read it with get_memory.
   ```

2. Below the primer, the precedence paragraph says that engram, and not beads, is the store for durable memory. The capture paragraph reads about like this:

   ```text
   Capturing memory: store a fact when the user asks you to remember it. Propose any
   other fact in one line when you report on your work, and store it after a yes. Never
   stop work to ask. Do not propose or store a fact that a spec, a design, the code, an
   instruction file or an open issue holds or will hold. Most sessions end with no new
   record.
   ```

3. The agent edits files. No reminder arrives.
4. The user decides a point of design that the OpenSpec change records. The agent stores nothing and says nothing about memory.
5. The user says "remember that I never want squash merges here". The agent searches the store, stores the record at once, and reports its id in one line.
6. The agent finds a gotcha that no artifact holds. It goes on with the work. Its report ends with one line:

   ```text
   Memory proposal: <the gotcha in one line>. Store it?
   ```

   On a yes it stores the record. On a no, or with no answer, it stores nothing.
7. The session ends. Nothing sweeps the session for unsaved facts.

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | The restraint is only text, and an agent does not follow it (A1, P2). | accepted | The operator chose "accept and measure" on 2026-12-18. An issue asks for a second scan of the transcripts two weeks after the release. If the numbers did not move, a gate at the tool is the next change (C11). |
| R2 | A fact that matters is lost, because the agent does not propose it or the user does not answer. | accepted | The operator accepted it on 2026-12-18, together with C12. The refined test of C1 keeps a standing decision that has no home as a possible proposal. |
| R3 | In a repository with beads memory, sessions stop using engram, which was the reason for the old wording (F13). | designed-out | C8 keeps the routing, and the digest still shows that recall ran |
| R4 | The reads for the handoff line make the session start slower than the limit of the hook. | designed-out | F23: the reads run in parallel with the others |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C1 to C15, N1 to N4, the walkthrough | O1 |
| old-data | C3, N3, N4, F12: the records that exist stay, an old copy of the plugin keeps the reminder until its update, and old marker files stay in the temporary directory | none |
| evidence | A1 to A3 with F11, F12 and P2, the reference page of the memory record for the access count, and the three rounds of answers of the operator | O2 |
| cells | each choice with hard: no. C5 and C9 are code and spec that a revert restores. C6 adds to the output of `engram prime`. C10 changes one description | none |
| undecided | the walkthrough steps 1 to 7, the parts, R1 to R4. The open points are builder work and stand under Not yet specified | none |
| unasked | the parts against the question of the problem | O4 |
| prior-art | P1 and P2 with the three opened pages | none |
| contradiction | K1 to K6 against C1 to C15, and F21 | O3 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C1 | The first test counted a pull request and a commit as a home. A later session does not read them unless it searches, so a builder who follows the test loses a standing decision whose reason is only there. | fixed | The operator chose the refined test on 2026-12-18. C1 holds it. | yes |
| O2 | A3 | The record said that 55 of 74 records were never read. The access count does not rise when a record shows in a search or in the primer, so the claim was too strong. | fixed | F12 and A3 now say "never opened in full". The reference page `docs-site/src/content/docs/reference/memory-record.md` line 43 defines the count. | yes |
| O3 | C4 | K5 first said that the rule path does not change. The skill proposes a rule in the middle of the work (F21), which contradicts K6. | fixed | The operator chose the same timing for a rule proposal on 2026-12-18. C15 holds it, and K5 now speaks only of the consent. | yes |
| O4 | C10 | The problem asks about the guidance of the plugin. The description of `store_memory` is part of the server. | accepted | The operator accepted C10 on 2026-12-18, because a client without the plugin reads only the description. | yes |

## Not yet specified

- The exact words of the new paragraphs, of the skill and of the tool description.
- The JSON form of the handoff line in `engram prime --output json`.
- Whether the handoff line counts the workspace scope with the spine.
- The new verify text of the Codex `host-hooks` cell, and the new example of the conformance scenario (F22).
- An issue for a second measurement of the transcripts, two weeks after the release.
