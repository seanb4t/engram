# Design

## Context

See proposal.md for the motivation and explore.md for the facts and the decisions of the owner.

The capture guidance has four sources: two paragraphs that the session-start hook adds to the
primer, a PostToolUse hook that sends one reminder per session, the `curating-memory` skill, and
one apply guidance entry in `openspec/config.yaml`. The description of the `store_memory` tool
excludes transient state, secrets and timestamps, and says nothing more.

`engram prime` reads each scope with one `ListMemories` call of 10 records and no filter. A
handoff is a record with the tag `handoff` and an expiry, which a skill outside this repository
writes to the spine scope. The due records of engram already depend on this tag.
`ListMemoriesRequest` has filters that include, and none that excludes.

The capability `capture-nudge` is one of 10 names in the client capability registry. The registry
feeds the conformance test, the generated reference page and the `capabilities` string of
`engram setup`.

## Goals / Non-Goals

**Goals:**

- The digest filter and the handoff line need no change to the API.
- The session start makes no more round trips in sequence than today.
- Each surface that states the capture rule states the same rule.

**Non-Goals:**

- A check at the tool that an agent followed the rule.
- A requirement or a test for the words of the guidance.

## Decisions

### D1: One handoff read on the spine scope

`engram prime` makes one more `ListMemories` call: the spine scope, the tag `handoff`, and a page
of 1 record. It runs beside the other reads. The count is the `total` of the answer, which the
server counts exactly over the filter of the page, and the newest handoff is the one record. The
read uses the recall gate and the owner rules of every other list, so it asks for no derived
state. If the read fails, prime fails, as the requirement "Prime failures" states for a server
call. The due read stays the only exception.

Alternatives:

- `ListTags` for an exact count. Rejected, because the id of the newest handoff then needs a
  second read.
- A page of 100 handoffs, with the size of the page as the count and a lower-bound mark for a
  full page. The first implementation did this. The suite review found that the list answer
  already carries the exact total, and the owner chose the total.
- Count the handoffs inside the digest read. Rejected, because a handoff that is older than the
  page is then not counted.
- Read the workspace scope too. Rejected, because the handoff convention stores a handoff in the
  spine scope only (clarify.md).

### D2: The digest reads a larger page and drops handoffs

Each digest group reads 110 records, which is the 10 places of a group plus room for 100
handoffs. Prime drops each record with the tag `handoff` and keeps the first 10. A group that keeps
10 records is full. If the page that prime read was full, the group is also full, because older
records can then exist that prime did not read. The list result carries the tags of each record,
so prime needs no other call.

explore.md C9 describes two reads in sequence: the handoffs first, then 10 plus their count. This
design uses a fixed page, so the reads stay parallel. The result is the same while a scope holds
at most 100 live handoffs.

Alternatives:

- An include list of categories in the request. Rejected, because it also drops each record
  with no category, and each category that a later change adds.
- A new exclude filter in `ListMemories`. Rejected, because it changes the proto for one caller.

Measurement to take before shipping: the time of `engram prime` against the live server, before
and after the change, in a scope with more than 110 records.

### D3: The handoff line and the JSON key

The text primer gets one line after the digest groups and before the due line:

```text
Handoffs: 5 live in this repository, newest h1ts0v91hh.
```

The id passes through the same sanitizer as each other server value of the primer. With no
handoff, the primer has no line.

The JSON document gets the key `handoffs` with `count` and `newest`. `newest` is the same handle
as the text line gives: the full short id, or the id of a record that has none. With a count of
0, the document omits it.

### D4: Remove the capability from the registry

The constant of `capture-nudge` and its six declarations leave `internal/surfaces/clients.go`.
The text of the Codex `host-hooks` cell that says how to test it then names the session-primer
step only. The
conformance test drops its PostToolUse comparison. Its case of a declared hook without the hook
replaces the hook events with one event that is not SessionStart. The plugin then still ships a
hook, so the `host-hooks` cell stays true, and the case gives exactly one problem. `task surfaces:gen` writes the reference page again. The
issues that the six declarations name stay open, because each one tracks other cells too.

Alternative: keep the name with the level `none` for each client. The owner rejected it
(explore.md C5), because the registry then lists a capability that engram no longer wants.

### D5: Remove the PostToolUse hook

The hook file, its entry in `hooks.json`, its test file and its entry in `.licenserc.yaml` go.
The plugin configuration test then expects the SessionStart hook only. An installed copy of the
plugin holds `hooks.json` and the hook file of one version, so no copy names a missing file.

### D6: New text in the session-start hook

The hook builds its context from the constants `PRECEDENCE` and `CAPTURE`, on the primer path and
on the fallback path. Both constants get new text, so both paths state the same rule. The
precedence text keeps the routing to engram. The capture text states the rule of D7 in a few
sentences and names the skill. The hook test drops its assertions on words that the old text
held. No requirement fixes the words: the requirement "Session-start hook uses the primer" asks
for guidance on store precedence and memory capture, and the hook still gives both.

### D7: The rule in the skill

`skill/engram/skills/curating-memory/SKILL.md` changes in these places:

- The front matter description. It no longer names a capture nudge as a trigger, and a durable
  fact that the user states is a trigger for a proposal, not for a store. The description is 1503
  characters today, and Claude Code cuts a description in its skill listing at 1536 characters, so
  the new text stays at or below that limit.
- The routing bullet that tells the agent to capture a fact the moment it is established.
- The junk taxonomy. It gets the home test of explore.md C1.
- A new section on the moment of a store: at once on a request of the user, and otherwise a
  proposal of one line in the report on the work. A proposal never stops work in progress. A
  proposal with no answer is dropped and not repeated.
- The sections on supersede and update. A correction that the user did not ask for is a proposal.
- The two places that tell the agent to propose a rule inline. A rule proposal waits for the
  report on the work.

`task skills:vendor` writes the vendored copy.

### D8: The rule in the tool description

The description of `store_memory` in `internal/server/tools.go` gets the rule in short: store on
a request of the user or after a yes, and not a fact that a spec, a design, the code, an
instruction file or an open issue holds. It also says not to store what a pull request or a
commit records as done, and that a standing decision about what to do next is not such a fact.
A client without the plugin reads only this description, so it must hold the whole home test.
The input schema does not change. The other write tools keep their descriptions, because the
skill covers them and their descriptions hold no capture guidance today.

### D9: Documents and follow-up

- `docs-site/src/content/docs/guides/plugin.md` and `guides/upgrade.md` lose the reminder hook.
- `docs-site/src/content/docs/guides/cli.md` describes the digest without handoffs, the handoff
  line and the key `handoffs`.
- `docs-site/src/content/docs/reference/tools.md` follows the new description where it repeats
  it.
- `CLAUDE.md` states the capture rule in the memory contract.
- `openspec/config.yaml` loses the apply guidance entry about engram.
- One GitHub issue asks for the second scan of the transcripts.

## Risks / Trade-offs

- [The restraint is only text, and an agent does not follow it] → The owner accepted this risk
  (explore.md R1). The rule also stands in the tool description (D8), and the second scan shows
  whether it held.
- [A fact that matters is lost, because nobody proposes it or nobody answers] → The owner accepted
  this risk (explore.md R2). A standing decision with no home can still be a proposal.
- [Sessions in a repository with beads memory stop using engram] → The precedence text keeps the
  routing (D6), and the digest still shows that recall ran.
- [The larger digest page makes the session start slower] → The reads stay parallel (D2), and
  the measurement of D2 runs before shipping.
- [A reader of the `capabilities` string expects `capture-nudge`] → The proposal states the
  removal as a compatibility decision. No code of this repository reads the pair.

## Migration Plan

No stored data changes. The release ships the binary and the plugin in one version. An older
plugin with a newer binary keeps its reminder and gets the new primer. A newer plugin with an
older binary gets the new text and the old digest. Rollback is a revert of the change.

## Requirement map

| Requirement | Decision |
|---|---|
| The primer names live handoffs | D1, D3 |
| The digest leaves out handoff records | D2 |
| Prime emits a session primer | D3 |
| Recall digest | D2 |
| Primer output format | D3 |
| Each client declares each capability once | D4 |
| Declarations agree with our own adapters | D4, D5 |

## Reuse

- The handoff read and its type follow the due read and `primeDue` in `cmd/engram/prime.go`.
- The handoff line follows `writePrimeDue` in `cmd/engram/prime.go`.
- The new prime tests use the fake Connect server of `cmd/engram/prime_test.go`.
- The registry change edits `internal/surfaces/clients.go` and its test `internal/surfaces/clients_test.go`.
- The conformance change edits `internal/setupgen/clients_conformance_test.go`.
- The hook text change edits `skill/engram/hooks/session-start-memory-recall` and its test `skill/engram/hooks/tests/test_session_start_memory_recall.py`.
- `skill/engram/hooks/posttooluse-memory-capture-nudge` (removed)
- `skill/engram/hooks/tests/test_posttooluse_memory_capture_nudge.py` (removed)
- The plugin configuration test `skill/engram/hooks/tests/test_plugin_config.py` and `skill/engram/hooks/hooks.json` lose the PostToolUse entry.

## Invariants

- I1: No record with the tag `handoff` appears in a digest group, for any mix and any order of records in a scope. Enforced: `cmd/engram/prime.go`. Test: `TestPropertyPrimeDigestHasNoHandoff` in `cmd/engram/prime_test.go`, a property test that compares the digest with a model: the records without the tag, newest first, cut to 10, and a group that is full exactly when the model keeps 10. The test draws 0 to 100 handoffs and 0 to 15 other records in a drawn order, some of them with no short id.
- I2: The text primer and the JSON document give the same handoff count and the same newest id for the same store. Enforced: `cmd/engram/prime.go`. Test: `TestPropertyPrimeDigestHasNoHandoff` in `cmd/engram/prime_test.go`, which renders both forms from one drawn store.

## Not covered

- A scope whose newest 110 records hold more than 100 handoffs. Its group then shows fewer than 10 records and the note that older records exist, and prime reads no second page to fill the group. A handoff expires after 14 days, so a scope does not reach this number in normal use.
- A handoff that its writer stored without the tag `handoff`. Prime treats it as any other record.
- Whether an agent follows the new text. The second scan measures it after the release.
- The fallback path of the session-start hook, with no `engram` binary. The agent then lists the records itself, handoffs included, and gets no handoff line.
- An installed plugin of an older version. It keeps the reminder until its update.
- The behavior of a client that engram does not own.
