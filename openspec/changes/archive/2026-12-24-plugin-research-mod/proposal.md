# Proposal

## Why

Agents pay again for web research that an agent already did. In 30 days, web research used about
2.05M tokens in the sessions of the owner. Full pages from Firecrawl and Exa used 514k of them. In
the same time agents stored no research note, although the notes, the lookup by URL and
`fetch_source` all shipped. The tools wait for an agent to choose them, and no agent does.

This change comes from #1095. A prototype of the client part ran in real sessions first, and
`explore.md` holds what it showed and the decisions of the owner.

## What Changes

- The engram plugin gets a mod, which is code that Claude Code runs on each tool call. The mod does
  four things:
  - When an agent reads one page that has a fresh research note of the user, the call returns the
    note. The same call again reads the live page.
  - When an agent asks Firecrawl or Exa for the full text of a page that the server can fetch, the
    call returns a short text that names `fetch_source`. The same call again reads the full page.
  - When a search matches research notes of the user, the result also names up to three of them.
    This needs a server with the reranker on (`ENGRAM_SEARCH_RANKER=jev`).
  - After an agent read a page that has no note, one line asks it to save what it learned. The agent
    saves the note without a question to the user, and the note expires after 90 days.
- Two limits protect the user from a false note. The mod refuses a note that cites a page that Claude did
  not read in the conversation, and it does not use a note that is older than the number of days in the
  settings.
- A command, `/engram-savings`, shows an estimate of the tokens that the mod saved on this computer
  in the last 30 days. The estimate subtracts everything that the mod added.
- A new read tells a client which sites the server can fetch: `ListFetchHosts` on Connect and
  `engram fetch-hosts` on the CLI.
- A fetch result gets the length of the page text, `text_chars`, and the server counts the length of
  each page that it read and of each answer that it returned.
- The plugin gets three settings: one that turns the mod off, one for sites that the mod must never
  look up, and one for the days until a note expires and until the mod stops to use it.
- The client capability registry gets the capability `research-notes`.
- The guidance changes with the behavior. The `discovering` skill also triggers on web research. The
  memory contract, the plugin guide and the project context state that an agent saves a research note
  about a public source without a question. The rule for every other record stays as it is.

Out of scope:

- The review pane, the band for due records and the ask dialog (#1090). This change needs none of
  them, so the dependency of #1095 on #1090 goes away.
- A confidence level on a note. An agent would grade its own work.
- A sweep that deletes notes that nobody used. The access count and the expiry prepare it.
- A mod or a hook for a client other than Claude Code.
- Fewer tokens for searches with no matching note. Searches are the largest part of the cost.
- A prompt to store a `negative` note after a search that found nothing.
- A trial that compares paired runs with the token counters of the provider.

## Capabilities

### New Capabilities

- `research-reuse`: how the engram plugin for Claude Code reuses research notes, sends page reads to
  the fetch of the server, asks for new notes and reports the tokens that this saved.

### Modified Capabilities

- `source-fetch`: a caller can read the list of sites, a result carries the length of the page text,
  and the server counts the characters that it read and returned.
- `client-capabilities`: the registry gets the capability `research-notes`, so it holds 10
  capabilities and 60 declarations, and the conformance test compares it with the mod that the plugin
  ships.

## Impact

- MCP tool schemas: the input schemas are deliberately unchanged. The result of `fetch_source` gets
  the key `source.text_chars`. No MCP tool lists the sites. An agent with only MCP learns that a
  site is not on the list from the error `field=url hint=enum`, which costs no fetch.
- Connect proto: affected. The RPC `ListFetchHosts` and the field `FetchedSource.text_chars` are new.
- CLI: affected. The command `engram fetch-hosts` is new, and `engram fetch` shows `text_chars`.
  `engram setup` reports one capability more in its `capabilities` string. Only one command at a time
  refreshes a saved login, because the mod runs commands at the same time.
- Console (`ui/`): deliberately unchanged, except the generated Connect client.
- Helm chart: deliberately unchanged. No new server setting.
- docs-site: affected. `guides/plugin.md`, `guides/configure.md`, `guides/cli.md`,
  `guides/upgrade.md`, `reference/tools.md` and `reference/clients.md`, whose tables are generated.
- engram skill and plugin: affected. The mod, its settings, the `discovering` and `curating-memory`
  skills and their vendored copies.
- CI: a new job that installs a pinned Claude Code from npm and runs the tests of the mod.
- Compatibility: each wire change adds something, and nothing changes its meaning. The new names stay
  once a release ships them: the RPC, the field, the command, the capability, the three plugin
  settings and `/engram-savings`. Stored payload keys and error hint codes are unchanged. The mod
  needs Claude Code 2.1.287 in a terminal. An older version keeps the session hook and the skills.
- Order with the active changes: `mcp-skills-extension` moves the skill files later, and this change
  only edits their text.
