# Design

## Context

- `explore.md` holds the facts (F1 to F21) and the choices (C1 to C13). This file cites them by id.
- The plugin in `skill/engram/` ships one command hook today. A mod is a TypeScript module that the
  key `modules` of the same `hooks.json` names. Claude Code runs it in a sandbox with no Node and no
  network. It reaches the outside only through the engine interface, written `$` below.
- The server fetches a page only from a host on `ENGRAM_EGRESS_ALLOWED_HOSTS`. The match is exact, so
  a subdomain is a different host (`internal/egress/target.go`). No lane shows that list today (F5).
- `fetch_source` knows the length of the page text and does not return it (F20).
- A prototype of the note lookup and of the reminder ran in real sessions. This change moves it into
  the plugin and adds the hint, the settings and the savings report.

## Goals / Non-Goals

**Goals:**

- An agent pays one time for a page, and later agents read the note.
- An agent on a listed site gets an answer in place of the full page.
- If a size is unknown, the savings report counts zero. If the agent loaded the page anyway, the report
  keeps no gain for it.
- A session with no engram, a slow engram or an old engram works as without the plugin.

**Non-Goals:**

- A cache of whole pages. A note is distilled text with a source.
- An exact token bill. The mod cannot see the counters of the provider.
- A change of what recall shows, of who can read a note, or of a stored payload key.

## Decisions

### D1: The mod ships inside the existing plugin

`skill/engram/hooks/hooks.json` gets `"modules": ["./research/register.ts"]` beside `hooks`. The files
live in `skill/engram/hooks/research/`:

| File | Content |
|---|---|
| `register.ts` | The hooks on tool calls, on the end of a subagent and on the command. It holds every use of `$` |
| `notes.ts` | Pure helpers: which calls count, the public URL, the choice of a note, and each text that an agent reads |
| `savings.ts` | Pure functions of the report: the state of a page, the day entries and the text of the command |
| `register.test.ts` | Tests that run in the engine of Claude Code |

Alternatives: a second plugin needs a second install and a second version, and its users are the same
people. A copy in the dotfiles of one user reaches nobody else.

### D2: The mod talks to the server through the `engram` command

The mod runs `engram search-discovery`, `engram get` and `engram fetch-hosts` with `$.process.run`, as
the session primer does. The call takes a list of arguments and starts no shell. A value from a tool
call goes into the form `--url=<value>`, so a value that starts with `-` is no flag. The id for
`engram get` comes from the server, which makes each id a UUID.

After its time limit, the mod goes on without an answer, but it stops the command only after 15 seconds.
The command can be in the middle of a refresh of the login, and a stop there loses the new token. The mod
also starts commands at the same time, so `engram` takes a file lock for a refresh (D16).

Alternative: a call through the MCP connection of the session. The name of the server differs between
setups, a session can have no engram connection at the first call, and a subagent can lack the tool.

### D3: The order of the answers for a page read

For each agent, the mod keeps one state for each public URL. On a page read it decides in this order:

1. The URL already got a note or a hint in this agent: read the live page, with no lookup. After a hint,
   the result of the first lookup still applies, so the stale mark or the reminder follows as in step 4. If
   that lookup failed, the mod does it again beside the live read.
2. There is a fresh note: return the note.
3. The call is a full-page read, the host is on the list, the URL has no port, the path does not end in
   `.pdf`, and the agent did not turn hints off for the host: return the hint.
4. Read the live page. If the lookup named only a stale or an old note, add the mark that names it. If it found no note, add the
   reminder. If it failed, add nothing, because the mod does not know whether a note exists.

The lookup of the note and the list of sites start at the same time and share one limit of 1.5
seconds. The mod marks the URL in the same step as the check, with no wait between them. So of two
calls at the same time, one gets the note and the other one gets the live page.

A note and a hint are results and not refusals. F2 shows that an agent takes a result as the answer,
while a refusal reads as an error to work around. The hint also tells an agent that has no
`fetch_source` to make the same call again.

`/clear` empties the conversation and `/resume` opens another one, so the mod then drops the states of
the main agent. A compaction keeps them, because the summary can still hold what the note said.

The repeat after a hint turns hints off for that host in that agent. The repeat after a note does not,
because the agent asked for something that the note lacked, and not for each page of the site in full.

Alternative: rewrite the call so that Firecrawl returns only an answer. That pays for a second model on
each page, and it changes a call without a word to the agent.

### D4: Which calls count

| Call | Kind | Condition |
|---|---|---|
| WebFetch | summary | one `url` |
| Exa page fetch | full page | exactly one entry in `urls` |
| Firecrawl scrape | full page | `formats` is absent, empty or `["markdown"]`, and no `profile` |
| WebSearch, Exa search, Firecrawl search | search | a `query` that is not blank |

A call with an offset above zero reads a later part, so it runs untouched. The condition on `formats`
comes from F14. The mod matches the end of the tool name, because the prefix is the name that the user
gave the server.

### D5: The public URL

`publicUrl` in `notes.ts` returns the URL as a note cites it, or nothing. It lowers the case of the host,
drops one trailing dot of the host and the fragment, and turns `http` into `https`. Each rule below
applies to the result. It returns nothing for a URL with a login, an IP address in any spelling (a host
whose last label is a number, hexadecimal included, or that has brackets), a name with no dot, a name
under `local`, `internal`, `lan` or `home.arpa`, a host on the private list or below one, and a query with
a parameter whose name holds a word such as `token`, `secret`, `signature`, `key`, `password`, `session` or
`auth`. It also returns nothing for a URL with a JWT or with more than 2,048 characters. The URL goes into
texts for the agent, so a quote, a sign of markup and each character outside ASCII become percent codes.
Nothing means that the call runs untouched. An entry of the private list can have a leading `*.`, a scheme,
a login or a path, and only its host counts. A comma, a semicolon or a space ends an entry. The mod shows a
message for an entry that is no host name, because it protects nothing. The message shows the entry as the
user wrote it.

The server compares a citation byte for byte, and a note can cite the URL as an agent wrote it. So if the
two spellings differ, the mod looks up both at the same time, the second one with no fragment, because
`publicUrl` does not look for a secret there. If one lookup fails and the other finds no note, the lookup
counts as failed.

`publicUrl` parses input from outside, so a property test covers it (I1).

### D6: Only notes that the caller wrote

A note counts only with the kind `source`, the scope `discovery:user` and a citation that equals
one of the two spellings of the URL (D5). That scope is owner-only on the server, so no other caller can put a text in
place of a page. Another caller can share a repository note, so the mod ignores that scope, also for
the notes beside a search. The lookup by URL has no scope filter and returns the 8 newest discoveries, so
the mod passes `--k=1000`, the maximum of the server, and filters the result.

The search lookup passes the scope `discovery:user`. A note shows from a `relevance` of 0.5 up. The server
returns that value only with `ENGRAM_SEARCH_RANKER=jev`, and without it the mod adds nothing to a search.
On the live server on 2026-12-23, the right note had a relevance of 0.96 or more and a wrong one of 0.03
or less. The raw `score` was 0.72 or more for the right note and up to 0.57 for a wrong one, over four
queries and two notes. That gap is small, and it moves with the embedding model, so no limit on `score` is
safe to ship (F21).

The texts for the agent print the `notice` that the server returns with each external record, and the mod
has no such sentence of its own.

Recall already hides an archived, superseded or expired note, and the mod reads only through recall.

The mod also ignores a note that is older than `noteDays`. A note can have no expiry or a late one, and a
false note must not answer for longer than the setting says. The age counts from `created_at`, which the
server sets. An old note works as a stale one for a page read: the page is read, and a line names the note
and how to replace it. A search leaves it out.

### D7: A served note counts as used

After the mod picked a note, it runs `engram get <id>` with a limit of 1.5 seconds and ignores the
result. `get_memory` raises the access count today (F15), so the server needs no new write.

Alternative: count in the URL lookup. That lookup also finds a stale note, which the mod does not serve,
so the count then says nothing about use.

### D8: The reminder

The text names the exact URL, `kind="source"`, `scope="discovery:user"`, the citation, `queries`, the
expiry instant and what to leave out. The mod computes the instant, because an agent can get a date
wrong. The limit of 2,000 characters is the one of the prototype: a shorter page costs about as much as
its note. It counts the page text and not the metadata that Firecrawl returns beside it.

These get no reminder: a call that failed, a result that says that the page answered with a status of 300
or higher (F18), a URL that is not public, a page with a note, and a page whose lookup failed. A
`fetch_source` answer brings no reminder, because it is cheap to ask again.

A subagent can lack `store_discovery`, so its pages wait until it ends with an answer. The main
conversation then gets one reminder for all of them, with at most 10 URLs. A page that a `store_discovery`
call of the subagent cites leaves the list. After any other end, or if the conversation refuses the row,
the pages wait for the next answer of that subagent.

The server sets no expiry on its own. A note that a user asks for stays in engram without one, but the mod
stops to use it after `noteDays` (D6).

### D9: The list of sites is a Connect read

`ListFetchHosts` returns `enabled` and `hosts`, sorted. `deps.fetchHosts` in `internal/server/fetch.go`
uses `fetchEnabled`, and a new method `Hosts` of `egress.Allowlist` returns the sorted entries. The RPC
writes nothing and starts no outbound request, so it needs no CSRF token. The CLI command is
`engram fetch-hosts`, a flat verb such as `engram tags`.

Each caller with a login can already find an entry today, because `fetch_source` tells whether a host
is on the list. So the read shows nothing that was hidden.

The mod asks for the list at the first full-page read and keeps a good answer for the session. After a
failure it asks again at the next full-page read, beside the note lookup, so a failure adds no time.

Alternatives: a setting of the plugin goes stale without a sign, and a list inside a tool description is
a format that nobody checks. An MCP tool adds its schema to each session, for a list that only the mod
reads.

### D10: The length of the page text

`runFetch` counts the characters of the main text one time, before the cut. It uses the number for the
cut, for `fetchedSource.TextChars` (`text_chars`) and for the counters. `FetchedSource` gets
`int32 text_chars = 9`. The page has a bound in bytes, so the number fits.

`telemetry.RecordFetchChars` adds to `engram.fetch.page.chars` and `engram.fetch.answer.chars`. The
server calls it only for a fetch with an answer. The two counters show the reduction over all clients
and computers.

### D11: The estimate

`savings.ts` keeps one state for each agent and URL: whether it got a hint, whether a note was served,
whether the page was loaded, and the credit. The rules are:

- A served note gives a credit of the last size for the same kind of call, or one page of unknown size.
- A `fetch_source` answer for a URL that got a hint and is not loaded gives a credit of `text_chars`, or
  one page of unknown size. A failed fetch gives none.
- A live read of the page takes the credit back and blocks a later one.
- A credit has a cap of 50,000 characters. The longest result in a conversation had 49,728 characters,
  and Claude Code moved longer ones to a file (F13).
- These count as added: each text that the mod adds, each `fetch_source` answer to a URL that got a
  hint, and the input of each `store_discovery` call with the kind `source` or `negative`.

The report covers today and the 29 days before it. It divides by four at the end and not for each event.
P1 in `explore.md` gives the reason for these rules: a counter of another tool showed a gain while the
bill went up. The text of the command says that it is an estimate, and it shows the number of pages of
unknown size.

The day entries live in `$.store`, one key for each local day. The mod writes with the version that it
read, tries five times, and then drops the event. The report shows the number of dropped events. If the
store loses a credit, the mod drops the credit too, and if it loses a take-back, the next read of the page
tries again. The mod removes days older than 31 days. The sizes live in one key with the 500 newest pages. The store holds URLs and numbers, and no page text.

Alternative: the paired trial that P1 describes. It gives the real proof, and it is a separate
measurement and not a counter in a session. The follow-up in tasks.md decides on it.

### D12: The settings

`userConfig` of `skill/engram/.claude-plugin/plugin.json` gets three fields with a default:

| Field | Type | Default |
|---|---|---|
| `researchNotes` | boolean | `true` |
| `privateSites` | string, a list of hosts | empty |
| `noteDays` | number | `90` |

`noteDays` in `notes.ts` reads the number and returns 90 for a value that is not valid. The number sets the
expiry in a reminder and the largest age of a note that the mod uses.

With `researchNotes` off, `register` adds only the command, so old numbers stay readable. No field has a
list of `options`, because an older Claude Code refuses it.

### D13: The capability

`internal/surfaces/clients.go` gets `CapResearchNotes = "research-notes"`. Claude Code is `supported`,
with `skill/engram/hooks/hooks.json` as evidence. The other five clients are `none`, each with the issue
that already tracks its missing hooks: 1228 for Codex, 732 for OpenCode, 656 for the generic client and
1230 for the two hosted ones. The conformance test reads `modules` from `hooks.json`.

### D14: The guidance states the exception one way

Every text says the same thing: an agent saves a research note about a public source with no question, and
it proposes every other fact first. The places are the `discovering` and `curating-memory` skills, the
text of the session hook, the capture paragraph of `CLAUDE.md`, the section on memory capture of the
plugin guide and the design intent in `openspec/config.yaml`. While `researchNotes` is off, the session
hook tells the agent to propose these notes too. It reads the option from
`CLAUDE_PLUGIN_OPTION_RESEARCHNOTES`, which Claude Code gives to each hook.

The exception covers `source` and `negative` notes in `discovery:user` about public sources. It does not
cover a repository note, a `map`, a `fact`, a memory or a rule.

### D15: The tests run on a pinned Claude Code

`tools/plugin-mod/` is a small pnpm package with `@anthropic-ai/claude-code`, `vitest` and `fast-check`.
Its lockfile pins them, and Renovate sees them. It has no pnpm pin of its own: the CI job takes the one of
`ui/package.json`, as the jobs of the console do. The task `test:mod` and the new CI job `plugin-mod` run
`claude plugin validate`, `claude plugin test skill/engram` and the property tests. The first two need
no login, as a run with an empty home showed on 2026-12-23.

The property tests live in that package and import `notes.ts` and `savings.ts` by path, because a test
inside the plugin cannot import a library (F17). Those two files import nothing at run time, so `tsc` checks
their types there too. The types of the mod API ship only with a running Claude Code, so no gate checks
`register.ts`, and its tests run in the engine instead.

`task test` runs `test:mod`, so `task` stays the one full gate. Claude Code releases often, so a
Renovate rule groups that package into a weekly update.

### D16: One refresh of the login at a time

`cachedTokenSource` in `cmd/engram/client_common.go` takes a file lock beside the login file before a
refresh (`lockCredentialCache` in `cmd/engram/credcache.go`), and reads the file again. So a command that
waited uses the token of the first one. It takes the whole entry, because a token must go only to the
issuer that gave it, and it stops if a logout removed the entry. An issuer that rotates refresh tokens can
end a login when it gets one token two times. The lock comes from `github.com/gofrs/flock`, which the
module graph already holds. The wait is at most 10 seconds.

Alternative: the mod runs one command at a time. That makes each page read of a parallel agent wait, and
two sessions still refresh at the same time.

### D17: A note cites only pages that the conversation read

A web page can tell an agent to save a false note that cites another page. The mod then gives that note to
later sessions in place of the other page. So the mod refuses a `store_discovery` call with the kind
`source`, the scope `discovery:user` and a `url` citation of a public page that is not in the set of pages
read. Only such a note can answer a page read, so every other discovery goes through. The owner approved
this limit and the limit of the age (D6) on 2026-12-23, after the reviews of the code.

The set holds the public URL (D5) of each page whose live text a page tool returned, and the URL and the
final URL of each `fetch_source` answer. A result with a status of 300 or higher is no page, and Exa names
each page that failed in a call with several pages. The final URL comes from the server. The mod does not take one from
the metadata of Firecrawl, because the page writes part of these. One set covers the main agent and its
subagents, because the main agent saves the notes for the pages of a subagent. `/clear` and `/resume` empty
it. A page that a later reminder names goes into the set again.

The refusal names each of the pages and the tools that read them, and it counts as added text (D11). A citation
that D5 keeps in the session goes through: the mod never looks up such a URL, so the note never answers.

The limit makes the attack harder and does not stop it. A page can still get an agent to read the other
page first and then to save a false note about it.

Alternative: ask the user before each save. The owner chose no question (C3), and a question for each note
is the reason that nobody saved one.

## Risks / Trade-offs

- [A wrong note answers for 90 days] → The agent can repeat the call, the note shows its day and its
  source, and the owner can archive it. The owner accepted this risk (R1). D6 and D17 limit it.
- [An agent reads the hint and needs the full page] → It pays one short extra step, one time for each
  site.
- [A page tells the agent what to store] → A note cites only pages that the conversation read (D17), the
  note carries the mark `external`, and no note becomes a rule (R6).
- [An agent read a page in a way that the mod does not see] → The refusal tells it to read the page with
  one of the page tools, which costs one more read.
- [Claude Code changes the mod API] → The CI job runs on each Renovate update. Claude Code skips a hook
  that fails, so the call runs.
- [The reminder makes agents store junk] → The follow-up in tasks.md counts the notes and their access
  counts two weeks after the release.
- [Rollback] → A user turns `researchNotes` off. An operator needs no rollback, because the server parts
  add only a read, a number and two counters.

## Requirement map

| Requirement | Decision |
|---|---|
| A fresh note answers a page read | D3, D4, D6 |
| A repeated call reads the live page | D3 |
| A full-page read of a listed site names the fetch of the server | D3, D4, D9 |
| The hint stops after an agent asked for a full page | D3 |
| Only a read of one page as text is changed | D4 |
| A search also names matching notes | D4, D6 |
| A page with no note brings one reminder | D8 |
| A new note cites only pages that the conversation read | D17 |
| The plugin itself stores no record | D2, D7, D8 |
| A note that answers a read counts as used | D7 |
| A private address stays in the session | D5 |
| A failure of engram never stops research | D2, D3, D9, D16 |
| The user controls the feature | D6, D8, D12, D14 |
| A command shows the estimate of the saved tokens | D11, D12 |
| The estimate counts only a page that nobody loaded | D11 |
| The estimate subtracts what the plugin added | D11, D17 |
| A caller can read the list of sites that the server fetches | D9 |
| A fetch reports the length of the page text | D10 |
| The server counts the characters that a fetch read and returned | D10 |
| Each client declares each capability once | D13 |
| The research-notes declaration agrees with the mod | D13 |

## Reuse

- The mod files `skill/engram/hooks/research/register.ts` (new), `skill/engram/hooks/research/notes.ts`
  (new) and `skill/engram/hooks/research/register.test.ts` (new) start from the prototype, which is in no
  repository yet.
- `skill/engram/hooks/research/savings.ts` (new) has no pattern in the repository.
- The transport follows `skill/engram/hooks/session-start-memory-recall`, which runs `engram prime`.
- The RPC follows `ListTags` in `proto/engram/v1/engram.proto` and `internal/server/connectapi.go`.
- `cmd/engram/client_fetch_hosts.go` (new) follows `cmd/engram/client_tags.go`, and its test
  `cmd/engram/client_fetch_hosts_test.go` (new) follows `cmd/engram/client_fetch_test.go`. The message for a
  fetch that is off moves from `cmd/engram/client_fetch.go` into one helper that both commands use.
- The counters follow `RecordFetch` in `internal/telemetry/metrics.go`.
- The registry change edits `internal/surfaces/clients.go`, and the conformance change edits
  `internal/setupgen/clients_conformance_test.go`.
- `tools/plugin-mod/package.json` (new) and its lockfile follow `ui/package.json`.
- The property tests use the library `fast-check`, and no random input written by hand.

## Invariants

- I1: For any string, `publicUrl` returns nothing, or an `https` URL with no login, no fragment, no secret
  parameter, no IP address or local name as its host and no host on or below the private list, and a second
  pass returns the same URL. The test compares the host with the one that `URL` of Node reads.
  Enforced: `skill/engram/hooks/research/notes.ts`. Test: the property test `publicUrl` in
  `tools/plugin-mod/test/notes.property.test.ts` (new).
- I2: After any sequence of notes, hints, fetch answers and live reads, a page that the agent loaded has
  a credit of zero, and no page has a credit above 50,000 characters. Enforced:
  `skill/engram/hooks/research/savings.ts`. Test: the property test `credit` in
  `tools/plugin-mod/test/savings.property.test.ts` (new).
- I3: The mod runs only the commands `search-discovery`, `get` and `fetch-hosts`. Enforced:
  `skill/engram/hooks/research/register.ts`. Test: the stand-in for `$.process.run` in
  `skill/engram/hooks/research/register.test.ts` records each list of arguments, and each test asserts at
  its end that no other command is in the record.
- I4: For any allowlist, `Hosts` returns each entry one time in order, and `Check` accepts each of them.
  Enforced: `internal/egress/target.go`. Test: `TestPropertyAllowlistHosts` in
  `internal/egress/target_test.go`.
- I5: After a note or a hint for a URL, the next read of that URL in the same agent is live, also when two
  calls wait for the lookup at the same time. Enforced: `skill/engram/hooks/research/register.ts`. Test: the
  tests for the scenario "Two calls at the same time" and for two hints, in
  `skill/engram/hooks/research/register.test.ts`.

## Not covered

- A page that an agent reads in another way, such as `curl` in a shell or a crawl of many pages. The mod
  sees neither the URL nor the size, and the report counts nothing.
- A session that resumes after Claude Code closed. The state of D3 starts again, so a note or a hint can
  come one more time. If the agent then loads the page, an earlier credit stays. The set of D17 is empty
  too, so the agent reads a page again before it saves a note about it.
- A note that cites a third spelling of the URL, for example `http://` when the agent reads `https://`. The
  reminder names the URL to cite, so such a note comes only from an agent that wrote another one.
- A fresh note beside a search when 20 facts or old notes match the query better. The server returns 20
  discoveries, and the mod drops the ones that cannot answer.
- A note that an agent stores with `engram store-discovery` in a shell, or whose text it changes with
  `update_memory`. The mod does not see the first one, and D17 does not test the second one. The
  `curating-memory` skill tells an agent to propose each change of a stored record first.
- Two sessions that write the same day entry at the same time more than five times in a row. One event
  is lost. The report is an estimate.
- Tokens that the provider reads again from its cache on each later step. A page that stays out of a
  conversation also saves these, and the estimate does not count them.
- The cost of the model that the server uses for `fetch_source`. The two server counters show its size.
- A page behind a login that has a public URL. The mod cannot tell, so the reminder tells the agent to
  skip a private page.
- Whether an agent follows the reminder. The follow-up measures it.
- A server with `ENGRAM_USAGE_SIGNALS=false`. It counts no reads, so a served note does not count as used.
- A server with no reranker. A search then names no notes, and the plugin guide says so.
- Whether Codex runs the session hook of the combined plugin. It installs the plugin (F7), and the issue
  on Codex hooks (1228) already asks for that check.
