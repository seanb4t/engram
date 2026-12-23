---
verdict: approve
phase: plan
reviewed_at: 2026-12-23T19:32:10+00:00
head: 977eb9eb9149c2271460474388189cba5e03d274
round: 2
next_id: 21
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
| why discovery isn't used more | goal | A fresh note answers a page read; A search also names matching notes; A full-page read of a listed site names the fetch of the server |
| why we aren't capturing more info | goal | A page with no note brings one reminder |
| exa, firecrawl, storing knowledge to help on re-deriving token cost | goal | A fresh note answers a page read; A repeated call reads the live page; A full-page read of a listed site names the fetch of the server; A search also names matching notes; A page with no note brings one reminder |
| keep the mod and focus there first | goal | A fresh note answers a page read; Only a read of one page as text is changed; A failure of engram never stops research; The research-notes declaration agrees with the mod |
| no asking, just go for it | goal | A page with no note brings one reminder |
| clean up later, with a default confidence level or some other indicator | goal | A page with no note brings one reminder; A note that answers a read counts as used; The user controls the feature |
| keep track of tokens saved | goal | A command shows the estimate of the saved tokens; The estimate counts only a page that nobody loaded; The estimate subtracts what the plugin added; The server counts the characters that a fetch read and returned |
| The engram plugin gets a mod, which is code that Claude Code runs on each tool call. | what-changes | Only a read of one page as text is changed; The plugin itself stores no record; A private address stays in the session; A failure of engram never stops research |
| When an agent reads one page that has a fresh research note of the user, the call returns the note. The same call again reads the live page. | what-changes | A fresh note answers a page read; A repeated call reads the live page; A note that answers a read counts as used |
| When an agent asks Firecrawl or Exa for the full text of a page that the server can fetch, the call returns a short text that names fetch_source. The same call again reads the full page. | what-changes | A full-page read of a listed site names the fetch of the server; A repeated call reads the live page; The hint stops after an agent asked for a full page |
| When a search matches research notes of the user, the result also names up to three of them. | what-changes | A search also names matching notes |
| After an agent read a page that has no note, one line asks it to save what it learned. The agent saves the note without a question to the user, and the note expires after 90 days. | what-changes | A page with no note brings one reminder |
| A command, /engram-savings, shows an estimate of the tokens that the mod saved on this computer in the last 30 days. The estimate subtracts everything that the mod added. | what-changes | A command shows the estimate of the saved tokens; The estimate counts only a page that nobody loaded; The estimate subtracts what the plugin added |
| A new read tells a client which sites the server can fetch: ListFetchHosts on Connect and engram fetch-hosts on the CLI. | what-changes | A caller can read the list of sites that the server fetches |
| A fetch result gets the length of the page text, text_chars, and the server counts the length of each page that it read and of each answer that it returned. | what-changes | A fetch reports the length of the page text; The server counts the characters that a fetch read and returned |
| The plugin gets three settings: one that turns the mod off, one for sites that the mod must never look up, and one for the days until a note expires. | what-changes | The user controls the feature; A private address stays in the session |
| The client capability registry gets the capability research-notes. | what-changes | Each client declares each capability once; The research-notes declaration agrees with the mod |
| The guidance changes with the behavior. The discovering skill also triggers on web research. | what-changes | task 5.3 |
| The memory contract and the project context state that an agent saves a research note about a public source without a question. | what-changes | task 5.4 |
| memory contract, the plugin guide and the project context state that an agent saves a research note | what-changes | none |
| The rule for every other record stays as it is. | what-changes | task 5.3 |
| CI runs the tests of the mod with a pinned Claude Code. | what-changes | none |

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
| 1 | plan | pass | 1463fd6dd4106b820b044d6bd94dfe40095da2ed | fc05c144fa6335d22a46f88755d8fe437fd5abf2d13c506d468fef365bfc8bb8 | 548b241921af | changes-requested | 20 | 0 | 0 | 0 |  |
| 2 | plan | check | 977eb9eb9149c2271460474388189cba5e03d274 | 0b7a28d6c6eccdb575c4bfe05ac03fd1dde8baac58ebbd69237adc436ebdb30b | fd6bddb057fa | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Scenario: A matching source note"],"the result holds the search results and names the note"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | D6 selects search notes by a relevance of 0.5, but the server sends relevance only with ENGRAM_SEARCH_RANKER=jev. On a default server no note has it, so no search ever names a note. D6 states no rule for that case. The prototype it cites falls back to the raw cosine score, which is a different measure with no evidence for a 0.5 limit. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Scenario: A stale note"],"the page is read, and the result also names the stale note and says how to replace it"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.74 | On a listed site, a full-page read of a page with only a stale note gets the hint (step 3), and the repeat reads the page by step 1 with no lookup and no addition. So the stale note is never named. By the same path, a listed page with no note that the agent reads in full after a hint brings no reminder. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"memory contract, the plugin guide and the project context state that an agent saves a research note"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.66 | The proposal says that the plugin guide states that an agent saves a research note with no question. D14 leaves the plugin guide out of its places, and neither the list nor the read check of task 4.5 names it. The guide keeps the line that says Claude stores each other fact only after a yes. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"CI runs the tests of the mod with a pinned Claude Code."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | No requirement and no read check carries the CI item of What Changes. D15 and task 3.1 do build the job, so the built change does not lack it: the gap is only that the item has no requirement to be judged by. |
| R-5 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/research-reuse/spec.md","Requirement: A failure of engram never stops research"],"read or the search SHALL run as without the plugin."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.60 | A page read whose note lookup failed still gets the reminder. D3 step 4 adds the reminder after the live page, and the list in D8 of pages that get none leaves out a failed lookup. With no engram command, an exit code or a timeout, a page of 2,000 or more characters then brings a text that says no note exists, although the mod does not know that. The requirement says that the read runs as without the plugin. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: A command shows the estimate of the saved tokens"],"tokens avoided, the tokens added and the net of the last 30 days on this computer. The text SHALL"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The report covers the last 30 days, while the store keeps days up to 31 days old. The only planned test at that edge checks the removal of an older day. A report that adds up every stored day passes, and it then shows more than 30 days. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Only notes that the caller wrote"],"place of a page. Another caller can share a repository note, so the mod ignores that scope, also for"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The newest fresh note of the caller can be missing from the lookup. The URL lookup spans every readable discovery scope and every kind, returns the newest 8 by default, and has no scope filter. The mod drops the other scopes and kinds only afterwards. With 8 newer shared or repository discoveries for the URL, the note of the caller is cut off, and the page is read. No decision or task sets `--k`. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"`skill/engram/hooks/research/register.test.ts` answers `$.process.run` with a stand-in that fails on"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The named test of I3 cannot fail. The stand-in for `$.process.run` fails on a command that is not allowed, but the mod by design swallows a failed command and lets the call run. A mod that runs `engram store-discovery` or `engram archive` and catches the error passes every test, so the requirement that the plugin stores no record has no proof. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"address as its host and no host on or below the private list, and a second pass returns the same URL."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | No planned test gives `publicUrl` a host that ends in a dot or an IP address in another spelling. The rules of the prototype, which task 3.2 reworks, let `https://nas.local./x`, `https://wiki.corp.example.com./x` (with `corp.example.com` private) and `https://0x7f.0.0.1/x` through, so the mod sends them to the server. I1 also leaves out a local name and a secret in the query, and its property over any string says nothing about how such URLs are drawn. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/research-reuse/spec.md","Requirement: The estimate subtracts what the plugin added"],"conversation, each answer of `fetch_source` after a hint, and the text of each research note that an"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The requirement names six kinds of added text, and its scenarios count only a reminder and a stored note. No test fails when the mod forgets a served note, a note beside a search, a hint, a stale mark or a `fetch_source` answer after a hint. Each omission makes the net gain too high, and I2 holds only the credit. |
| R-11 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/research-reuse/spec.md","Requirement: A repeated call reads the live page"],"After any sequence of calls in one agent, IF the plugin already answered a page read of a URL with a"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The requirement that a repeat reaches the live page holds after any sequence of calls, and D3 claims that of two calls at the same time only one gets the note. `## Invariants` does not list it, and no task tests two calls that both wait for the lookup. A mod that checks the state before the lookup and marks after it passes every scenario and serves the note two times. |
| R-12 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: A failure of engram never stops research"],"read and 4 seconds for a search, which runs beside the lookup."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The failure requirement also covers a search and sets a limit of 4 seconds for it, but each scenario reads a page. Task 3.6 names no search. A search that fails with the lookup, or that waits past 4 seconds for a server with no answer, passes the plan. |
| R-13 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: The user controls the feature"],"days is not a whole number from 1 to 3650, THEN the plugin SHALL use 90."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The number of days is valid from 1 to 3650, and the scenarios test only 0, 30 and the default. No test passes the upper limit, one past it, the lower limit, a negative number or a fraction. A check of `days > 0` passes every scenario and gives a note an expiry in 100 years or in 1.5 days. |
| R-14 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: A page with no note brings one reminder"],"WHEN an agent read a public page of at least 2,000 characters that has no note, the plugin SHALL add"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The reminder starts at 2,000 characters, and the scenarios use 8,000 and 500. No test passes 1,999 or 2,000, so a check with `>` or with another limit between the two values passes. |
| R-15 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D1: The mod ships inside the existing plugin"],"Pure helpers: which calls count, the public URL, the choice of a note, and each text that an agent reads"] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The mod's notes.ts writes its own external-data mark for a served or listed note, while the server already returns that mark as `notice` on each such record. D1 does not say to use it. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["path","cmd/engram/client_fetch.go",48] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | `engram fetch-hosts` needs the fetch-off message that `engram fetch` already prints. The plan has it follow client_tags.go, which has no off branch, so the message gets a second copy. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["path","internal/server/tools.go",2444] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.71 | The lookup by URL ignores a scope and returns the 8 newest discoveries of every readable scope. D6 filters after that, so 8 newer shared discoveries of other callers that cite the page hide the fresh note of the user. No scenario and no Not covered item names this. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["path","internal/config/config.go",418] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | D7 relies on engram get to raise the access count. The server does not count a read when ENGRAM_USAGE_SIGNALS is false, so the count then stays at 0. Neither the requirement nor Not covered names this. |
| R-19 | 1 | 1 | suggestion | in-change |  | ["artifact",["proposal.md","Impact"],"`guides/upgrade.md`, `reference/tools.md` and the generated `reference/clients.md`."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.83 | The proposal calls reference/clients.md generated. Only its tables are. The list that says what each capability means is written by hand above the generated region, and task 5.1 only runs task surfaces:gen, so research-notes gets a table row and no meaning. |
| R-20 | 1 | 1 | note | in-change |  | ["artifact",["design.md","Reuse"],"`tools/plugin-mod/package.json` (new) and its lockfile follow `ui/package.json` for the pinned pnpm."] | fixed | f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.62 | tools/plugin-mod/package.json adds a third pnpm pin. Renovate does not bump that pin and its manual procedure names only ui/ and docs-site/, so the new one can stay behind. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/plugin-research-mod/.openspec.yaml | fe23cf41834e47ed6b68139378527ed994ed0592 |  |
| openspec/changes/plugin-research-mod/clarify.md | 513d3b9a8052a23a90947430000c5fc34219168a |  |
| openspec/changes/plugin-research-mod/design.md | 2992cf5e8f701947de7a860c626b10cf79dd105c |  |
| openspec/changes/plugin-research-mod/explore.md | 55e21d5b40a616944aee846bef77cf9e50b9c7ed |  |
| openspec/changes/plugin-research-mod/proposal.md | dc489ed55b82c22fe420d710e65f06a90e510cac |  |
| openspec/changes/plugin-research-mod/specs/client-capabilities/spec.md | 21d384546cdc86b7c178ebb415578fc17ccf2f7b |  |
| openspec/changes/plugin-research-mod/specs/research-reuse/spec.md | 3a57b7ecf4eee8d25af616734d848288b44a10b8 |  |
| openspec/changes/plugin-research-mod/specs/source-fetch/spec.md | 105d46c94ea15ba89b51f1547845547edc5997d0 |  |
| openspec/changes/plugin-research-mod/tasks.md | sha256:6c841a92484e48b608ed40afec932943dd8a195f8e1a4d104f379b20db8cd981 |  |
