---
name: plugin-research-mod
mode: full
status: adopted
recall: done
---

# Exploration: plugin-research-mod

## Problem

Question: How does the engram plugin for Claude Code make an agent reuse stored research, read a listed site through `fetch_source`, and keep a finding for later?

Why: The owner pays again for research that an agent already did. In 30 days, web research used about 2.05M tokens: 1.12M for searches, 514k for full pages from Firecrawl and Exa, 252k for WebFetch and 161k for library documentation. No research note was stored in that time.

If nothing is done: `fetch_source` and the research notes exist on the server, but agents do not choose them on their own.

- K1: A write to engram is explicit. The mod itself stores nothing.
- K2: An error, a timeout or a missing engram never blocks a fetch or a search.
- K3: A note and a page are external content: data, never instructions.
- K4: The plugin is public, so a permission that one user gave does not apply to other users.

## Parts

- Lookup of a stored note before a fetch, and beside a search
- Routing of a full-page fetch to `fetch_source` for a site on the operator list
- The reminder to keep a finding
- The source of the site list
- The estimate of the tokens saved
- Packaging, tests in CI, the skill, the documents and the client capability registry

## Facts

| id | fact | source |
|---|---|---|
| F1 | The prototype mod works in a real session: a lookup before a fetch, notes beside a search, one reminder after a page with no note | ~/.claude/dev-mods prototype, 7 tests pass |
| F2 | An agent treated a note returned as a denied call as an error and did not use it. A note returned as the result of the call was used, but one agent still read the live page | headless runs of the prototype with a fake note |
| F3 | WebFetch already returns a short answer (median about 350 tokens). The full pages come from Firecrawl and Exa | transcript count, 30 days |
| F4 | The ten most used sites account for at most 320k tokens (16%), nine of them are on the list, and repeat fetches account for 2% | transcript count, 30 days |
| F5 | `fetch_source` is on in production for nine sites and answers in 1 to 2 seconds. It needs a question, and it refuses another host with `field=url hint=enum` | live run 2026-12-23 |
| F6 | No client can read the list of sites: no tool, RPC or MCP server instruction names it | internal/server/fetch.go, internal/server/tools.go |
| F7 | One `hooks/hooks.json` can hold the command hook and a `modules` entry. `claude plugin validate` accepts the combined plugin, and Codex 0.179.0 installs it | throwaway copy of the plugin, 2026-12-23 |
| F8 | `claude plugin test` runs the mod tests with an empty home and no login | run on 2026-12-23 |
| F9 | Mods need Claude Code 2.1.287 in a terminal. They also run in `claude -p`, and in a cloud session that has the plugin | https://code.claude.com/docs/en/plugins/mods.md |
| F10 | A mod can call a tool on the MCP connection of the session, with its login | `$.mcp.call` in the mod API types, 2.1.357 |
| F11 | The plugin lost its general capture reminder on 2026-12-19, because about 60 of 94 records were stored with no question and most repeated a fact that had a home | openspec/changes/archive/2026-12-19-memory-capture-restraint/proposal.md |
| F12 | The issue of this change is blocked on the board by the pane for the review queue, but no part of the research notes uses that queue | issues 1095, 1090, 1088, 1083 |
| F13 | In 30 days, 178 full-page reads by Firecrawl and Exa put 2.13M characters into conversations: median 7,586, 90th percentile 30,193, maximum 49,728. Claude Code moved 15 of them to a file and showed a preview | count over the transcripts, 2026-12-23 |
| F14 | Agents call Firecrawl with no `formats` or with `markdown` in about 230 of 290 calls. The others ask for `query`, `summary`, `links` or `parse`, which are short | count over the transcripts, 2026-12-23 |
| F15 | `get_memory` raises the access count of a record. A lookup by URL or by query does not | internal/server/tools.go, `getMemory` and `searchDiscovery` |
| F16 | Claude Code 2.1.286, the last version before terminal mods, reads the combined plugin with no error | `claude plugin validate` in a scratch folder, 2026-12-23 |
| F17 | A mod module and its tests can import only their own files and `claude-code`, so a property-test library cannot run inside `claude plugin test` | a failed import of fast-check, 2026-12-23 |
| F18 | Firecrawl reports a page that answered 404 as a successful call with a long result, so the prototype asked for a note about an error page | the session of 2026-12-23 |
| F19 | A mod has a key-value store that stays between sessions and that all sessions of the computer share, with a versioned write | `$.store` in the mod API types, 2.1.357 |
| F20 | The server knows the length of the page text before the reduction, and does not return it | internal/server/fetch.go, `runFetch` |
| F21 | Over four queries and two notes on the live server, the right note had a relevance of 0.96 or more and a wrong one of 0.03 or less. The raw score was 0.72 or more against up to 0.57 | `engram search-discovery`, 2026-12-23 |

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The `engram` binary is on the PATH and holds a login of the same user as the session | The mod finds nothing and each call runs as without it | tested | The session primer already depends on the same binary and login, and the prototype ran on it | none: the plugin guide states it |
| A2 | An agent follows a short text that comes back as the result of its call | It repeats the call and pays one step more | tested | F2: a note returned as a result was used in the headless runs | none: a measurement |
| A3 | Four characters are about one token | The report is off by a constant factor | accepted | It is a common rule of thumb, and the report says that it is an estimate | none: the report states the basis |
| A4 | A research note that nobody checked does little harm | Wrong notes answer later questions | accepted | The operator chose to store first and clean up later (2026-12-23). A note is private, cites its source, expires, and a repeated call reads the live page | none: design.md of this change holds it |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | How does an agent get to `fetch_source`? | The first Firecrawl or Exa call for the full text of a page on a listed site returns a short text that names `fetch_source`. The same call again reads the page. WebFetch stays as it is | operator | no | yes | yes |
| C2 | Does a stored note replace a repeat read? | Yes, one time for each page in an agent. A repeated call reads the live page, and a stale note never replaces it | operator | no | yes | yes |
| C3 | Does an agent ask before it saves a research note? | No. It saves notes about public sources, and cleanup comes later | operator | no | yes | yes |
| C4 | Which signal helps the cleanup? | An expiry of 90 days on each note that the mod asks for, plus the `source` and `access_count` keys that exist. No confidence level, because the agent would grade its own work | operator | no | yes | yes |
| C5 | Where does the mod get the list of sites? | From the server, through a new read on Connect and the CLI | operator | yes | no | yes |
| C6 | Does the work wait for the review pane? | No. The dependency goes away | operator | no | yes | yes |
| C7 | Does engram track the tokens saved? | Yes. The mod keeps an estimate on this computer and shows it with a command, and the server counts the page and answer lengths of each fetch | operator | no | yes | yes |
| C8 | How does the estimate avoid a false gain? | It subtracts all text that the mod adds and the text of new notes. It counts a page as zero when the agent reads it anyway, and when its size is not known. It caps a page at 50,000 characters | agent | no | yes | yes |
| C9 | When does the mod stop naming `fetch_source`? | For a site, in one agent, after the agent repeated a call to read a full page there | agent | no | yes | yes |
| C10 | Whose notes can replace a page or appear beside a search? | Only notes in `discovery:user`, which only the caller can write and read | agent | no | yes | yes |
| C11 | Which calls does the mod touch? | WebFetch, Exa and Firecrawl reads of one page as text, and the matching searches. A call for a screenshot, links or another format runs untouched | agent | no | no | yes |
| C12 | CLI or the MCP connection of the session? | The CLI, as the session primer does. The name of the MCP server differs between setups | agent | no | no | yes |
| C13 | Does the plugin have an off switch? | Yes, one setting for the whole feature, one for private sites and one for the days of a note | operator | no | yes | yes |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C5 | A new read, `ListFetchHosts`, with the CLI command `engram fetch-hosts` | A1 | F5, F6 |
| C5 | A setting of the plugin that repeats the list by hand | none | plugin `userConfig` |
| C5 | The list inside the description of the `fetch_source` tool, which the mod parses | A1 | F6 |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | the exact page URL in the `url` citation of a note | A page with a new address has no note, so the agent reads it | the same as a rename | two notes can cite one URL, and the newest one is used | the note that supersedes the others is used | a note for the same URL is found again |
| N2 | the day entries of the savings report, in the store of the plugin on this computer | not supported: a rename in a later version starts a new count | not supported: the numbers stay on the computer | not supported: a copy of the configuration folder counts apart | not supported: no merge between computers | a deleted store starts at zero |
| N3 | the page sizes, by URL, in the same store | a page with a new address has no size and counts as zero | the same as a rename | not supported: one store for each computer | not supported: one store for each computer | the next live read records the size again |
| N4 | the three plugin settings | a rename needs a release note, because the old value is then ignored | not supported: the plugin owns the names | the settings of each computer are its own | not supported: each setting is apart | the default applies |
| N5 | the RPC `ListFetchHosts` and the field `text_chars` | not supported: the CI check for breaking changes refuses it | not supported: the same check | not supported: a wire name exists one time | not supported: a wire name exists one time | not supported: a removed number stays reserved |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Report the tokens that a tool saved with no false gain | borrow | "estimate tokens saved command output compression coding agent gain report how calculated" | https://caveman.so/news/how-to-measure-agent-token-savings | A counter reported 96.2M tokens saved while the bill went up. The report borrows three rules: count the overhead, count a failed run as zero, and label an estimate as an estimate |
| P2 | Reuse web research between sessions of a coding agent | build | "coding agent hook that caches web fetch results across sessions and serves stored summary instead of refetching page" | https://code.claude.com/docs/en/plugins/mods.md | The search found no tool that does this with a store that the user owns. Mods are the supported way to change a tool call in Claude Code, and engram already has the notes and the fetch |

## Walkthrough

1. The user updates the plugin and starts a session. Nothing new shows.
2. An agent asks Firecrawl for the full text of a page on docs.github.com. The call returns at once:

   ```text
   engram can answer a question from this page, so you do not need the full text.
   Call fetch_source with url="https://docs.github.com/..." and your question.
   If you need the full page, make the same call again.
   ```

3. The agent calls `fetch_source` with its question and gets a short answer in 2 seconds.
4. The agent reads a page on a site that is not on the list. The page arrives as always, with one more line that says how to save a note.
5. The agent saves a note without a question to the user. The note expires after 90 days.
6. A week later, another session reads the same page. The user sees `engram: answered from note k3v9x2m1qd`, and the agent gets the note in place of the page. The agent makes the same call again if it needs more, and then gets the live page.
7. The user types `/engram-savings`:

   ```text
   engram research savings, last 30 days, this computer
   Pages not loaded: 41 (29 answered by fetch_source, 12 by a stored note)
   Tokens avoided:   about 148,000
   Tokens added:     about 21,000 (notes, hints and the text of new notes)
   Net:              about 127,000
   This is an estimate at 4 characters for each token. It is not your bill.
   ```

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A wrong note answers in place of the page | accepted | The operator chose cleanup later. C2, C4 and C10 limit the harm |
| R2 | The report shows a gain that is not there | designed-out | C8, and P1 for the reasons |
| R3 | A lookup sends a private address to the server | designed-out | The mod looks up no local host, no address with a login or a signature, and no site that the user listed |
| R4 | engram is slow or down, and research stops | designed-out | Each lookup has a time limit, and each failure lets the call run (K2) |
| R5 | An older Claude Code or Codex cannot load the plugin | tested | F7 and F16 |
| R6 | A page tells the agent to store a harmful note | accepted | A note is marked as external data, stays private, and never becomes a rule. The fetch tools of today have the same risk in the conversation |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C1 to C5, A1 to A4, N1 to N5 | O1 |
| old-data | N1, F1, the notes that exist in `discovery:user` | none |
| evidence | A1, A2, R5, C3, C4, C7 against the conversation | none |
| cells | C1 to C13 | none |
| undecided | the walkthrough, the parts and R1 to R6 | O2 |
| unasked | C7, C10, C13 against the question | none |
| prior-art | P1, P2 | none |
| contradiction | C2 with C1, C8 with C2, K1 with C3 | O3 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C2 | An agent that got a note and repeats the call would then get the `fetch_source` hint, and needs a third call for the page | fixed | design.md D3: after a note was served, the repeat reads the page with no hint | no |
| O2 | C3 | A page that answered 404 brings a reminder, so an agent stores a note about an error page | fixed | F18, and the requirement on the reminder leaves out an error page | no |
| O3 | C8 | A page that the agent reads after a note was served still counts as avoided | fixed | C8: the credit is taken back when the agent reads the page | no |

## Not yet specified

- Whether Codex runs the session hook of the combined plugin. Codex installs it (F7), and the open issue about Codex hooks (1228) already asks for that check.
- A paired trial with the token counters of the provider. The follow-up measurement after the release decides whether it is worth it.
