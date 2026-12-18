# Proposal

## Why

The plugin tells an agent to store each durable fact at once. A scan of two weeks of Claude Code
sessions of the owner (2026-12-03 to 2026-12-18) found 146 writes to engram in 141 sessions. 52
were handoffs. Of the 94 others, 9 followed a request of the user, about 25 came from an
end-of-session skill that asks first, and about 60 were stored in the middle of a session with no
question. Most of the 60 repeat a spec, an issue or a merged fix, and 55 of the 74 live records of
that period were never opened in full. The session primer then spends its digest on such records
and on handoffs: in this repository, 5 of its 10 lines are handoffs.

The design intent of engram is explicit, zero-junk and correctable. The capture guidance works
against it, so this change replaces the guidance. The exploration record `explore.md` holds the
facts and the decisions of the owner. There is no originating GitHub issue.

## What Changes

- The `curating-memory` skill gets a test for a fact that already has a home. A home is a place
  that a later session reads for work in that area: a spec, a design, the code, an
  instruction file or an open issue. A fact with a home does not go to engram. A pull request or
  a commit is a home for what was done. It is no home for a standing decision about what to do
  next.
- The skill gets a rule for the moment of a store. If the user asks an agent to remember something, the agent stores it at once, and in no
  other case. Any other fact that passes the test is a proposal of one line
  in the report on the work, and the agent stores it after a yes. A proposal never stops work in
  progress. The agent drops a proposal that gets no answer, and does not repeat it.
- A supersede or an update that the user did not ask for is a proposal too. A rule proposal gets
  the same timing. Only the user blesses a rule, as before.
- The session-start hook keeps its two guidance paragraphs with new text. The precedence
  paragraph keeps the routing: engram, and not beads, is the store for durable memory. It loses
  the words about the moment and the afterthought. The capture paragraph states the new rule and
  the test, and loses the sentence that tells the agent to store what is still unsaved before it
  finishes.
- The PostToolUse capture reminder goes away: the hook, its entry in `hooks.json`, its tests and
  its documents.
- The capability `capture-nudge` goes away: in the client capability registry, the conformance
  test and the generated reference page. The registry then holds 9 capabilities. The
  `capabilities` string of each `engram setup` row loses its `capture-nudge` pair.
- `engram prime` leaves each record with the tag `handoff` out of the recall digest. One line
  after the digest gives the count of live handoffs of the repository and the id of the newest
  one. The JSON document gets the same facts in a new key.
- The description of the `store_memory` tool gets one sentence with the test and the rule,
  because a client without the plugin reads only that description.
- The apply guidance of this repository loses its entry about engram, which tells an agent to
  store each decision at once.
- The documents follow: the plugin guide, the upgrade guide, the CLI guide, the tools reference
  and the memory contract in `CLAUDE.md`.
- A GitHub issue asks for a second scan of the transcripts two weeks after the release. If the
  numbers did not move, a consent gate at the tool is the next change.

Out of scope:

- The records that exist. A curation sweep with the consent of the owner comes later.
- A consent form before each store, and any other server gate.
- The skills that write handoffs and that close a session. They live in another repository.
- A filter in `ListMemories` that excludes a tag or a category.
- The same guidance line in the OpenSpec configuration of other repositories.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `session-primer`: the recall digest leaves out handoff records, the primer gets a handoff
  line, and the JSON document carries the handoff count and the newest id.
- `client-capabilities`: the capability `capture-nudge` is removed, so the registry holds 9
  capabilities and 54 declarations, and the conformance test no longer compares a PostToolUse
  hook.

The new text of the skill, of the hook paragraphs and of the tool description changes no
requirement. The tasks give each of these items a read check.

## Impact

- MCP tool schemas: the input schemas are unchanged. The description of `store_memory` changes.
- Connect proto: deliberately unchanged. The digest filter runs in `engram prime`.
- CLI: affected. `engram prime` changes its digest and gains the handoff line. `engram setup`
  reports one capability less.
- Console (`ui/`): deliberately unchanged.
- Helm chart: deliberately unchanged.
- docs-site: affected. `guides/plugin.md`, `guides/upgrade.md`, `guides/cli.md`,
  `reference/tools.md` and the generated `reference/clients.md`.
- engram skill: affected. The `curating-memory` skill and its vendored copy, the session-start
  hook, and the removed PostToolUse hook with its tests. `.licenserc.yaml` loses the entry of
  the removed hook.

Compatibility decisions:

- The JSON document of `engram prime --output json` gains the key `handoffs`. No existing key
  changes its name or its shape. The digest arrays hold fewer kinds of record than before.
- The `capabilities` string of `engram setup --output json` loses the pair `capture-nudge=<level>`.
  A reader that looks for this pair finds none.
- No proto field, no MCP input schema, no error hint code, no `ENGRAM_` configuration key and no
  stored payload key changes.

Three active changes touch the same skill: `review-queue`, `mcp-skills-extension` and
`mcp-events-memory-revealed`. This change lands first, and they build on its text.
