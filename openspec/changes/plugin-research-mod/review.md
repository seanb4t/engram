---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-23T22:39:08+00:00
head: 6f9ca7c14ad6a6999074b2f7e9aaa2190e30913f
round: 4
next_id: 141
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
| R-25 | verify | blocker | in-change | A note that cites the exact URL of the page never answers when that URL differs from its publicUrl form. The mod looks up only the rewritten URL, while the server stores and matches a citation byte for byte. For https://en.wikipedia.org/wiki/Moore's_law the lookup asks for Moore%27s_law, so the note is not found, the page is loaded again, and the reminder says that engram holds no note. The same happens with an http URL. The discovering skill tells an agent to cite the URL that it asked for, and the refusal of D17 lets such a note through, because it compares the rewritten form. | skill/engram/hooks/research/notes.ts:261 — "c.ref === url" | When the URL of the call differs from its publicUrl form, also look up the URL as the agent wrote it, inside the same 1.5 seconds. In noteForPage, compare publicUrl(c.ref) with the page URL. Add a test with a note that cites https://en.wikipedia.org/wiki/Moore's_law and one that cites an http URL. |  | severity? should-fix 0.65 | wrong-behaviour |
| R-26 | verify | blocker | in-change | The refusal of a note names at most 10 of the unread pages. It uses urlList, which cuts the list at MAX_LISTED_URLS and writes the rest as a number. The spec asks for each page and gives the limit of 10 only to the reminder. The server takes 50 citations, so a note that cites 11 unread pages gets a refusal that names 10 and says '1 more'. | skill/engram/hooks/research/notes.ts:340 — "It cites pages that this conversation did not read: ${urlList(urls)}." | In refusal of notes.ts, list every URL and keep the cut at 10 in reminder only. Add a test that stores a note with 11 unread citations and expects all 11 URLs in the refusal. |  | severity? should-fix 0.74 | unmet-requirement |
| R-27 | verify | blocker | in-change | The test for a write that loses the version race passes with no retry. A served note queues two events for today: first the credit (countNote), then the added text (countAdded). The one lost race hits the credit. With STORE_TRIES = 1 the credit is dropped, the second event writes `added` as normal, and the test asserts only `added`. The second event masks the lost one. | skill/engram/hooks/research/register.test.ts:1069 — "expect(await today($, w)).toMatchObject({ added: text.length })" | Assert the event that loses the race too: expect `{ notePages: 1, unknownPages: 1, added: text.length }` in this test, and check that it fails with STORE_TRIES = 1. |  | severity? should-fix 0.66 | false-test |
| R-28 | verify | blocker | in-change | When the store fails for reads as well as writes, `/engram-savings` hides the number of lost events. Each event raises `lost`, but the catch branch of savingsReport returns a fixed text without it. The requirement asks for the number whenever the plugin could not store events of the session. No test runs this branch. | skill/engram/hooks/research/register.ts:211 — "return 'engram research savings: the plugin cannot read its numbers on this computer.'" | Add the line on lost events to the text of the catch branch, through one helper that `report` in savings.ts also uses. Add a test whose store throws on reads and writes, and assert the number. |  | severity? should-fix 0.76 | unmet-requirement |
| R-138 | verify | blocker | in-change | the requirement 'A fresh note answers a page read' is PARTIAL: 'WHEN an agent makes a page read of a URL that has a fresh note, the plugin SHALL return the note as the result of the call', and a fresh note 'cites the exact URL of the page'. Input: a note cites https://en.wikipedia.org/wiki/Moore's_law and an agent reads https://en.wikipedia.org/wiki/Moore's_law. The mod looks up Moore%27s_law, the server matches the citation byte for byte and finds nothing, and the page is loaded. An http URL cited as http fails the same way. Every listed scenario holds. See ver-1. | review > requirement — "A fresh note answers a page read" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-139 | verify | blocker | in-change | the requirement 'A new note cites only pages that the conversation read' is PARTIAL: Each scenario holds and has a test. The sentence 'The refusal SHALL name each such page and SHALL say how to read it.' does not hold for a note with 11 unread url citations: the refusal names 10 of them and says '1 more', because refusal uses the list with the limit of the reminder (notes.ts 334 and 340). The server takes up to 50 citations. | review > requirement — "A new note cites only pages that the conversation read" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-140 | verify | blocker | in-change | the requirement 'A command shows the estimate of the saved tokens' is PARTIAL: Each scenario holds and has a test. One part of the sentence does not hold for each input: 'IF the plugin could not store events of the session, THEN the text SHALL show their number.' With a store that throws on reads and writes, the events are lost, and the command says only that it cannot read its numbers, with no number (ver-2). | review > requirement — "A command shows the estimate of the saved tokens" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-137 | verify | should-fix | in-change | delta scenario 'A page that a subagent read' has 1 matrix rows for 2 requirements | review > absent-row — "A page that a subagent read" | add the row with its covering task or test |  |  | unmet-requirement |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 1463fd6dd4106b820b044d6bd94dfe40095da2ed | fc05c144fa6335d22a46f88755d8fe437fd5abf2d13c506d468fef365bfc8bb8 | 548b241921af | changes-requested | 20 | 0 | 0 | 0 |  |
| 2 | plan | check | 977eb9eb9149c2271460474388189cba5e03d274 | 0b7a28d6c6eccdb575c4bfe05ac03fd1dde8baac58ebbd69237adc436ebdb30b | fd6bddb057fa | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | e511ca8b7eacb5d94d9a9ec15f4a2aee6bfa4b80 | 5130b59d5c3a08b2320505782bb8dd8710d4badfe9df58636681534d4d15db75 | c9187f5ef054 | changes-requested | 4 | 0 | 0 | 20 |  |
| 4 | implementation | pass | 6f9ca7c14ad6a6999074b2f7e9aaa2190e30913f | 0c727e2b6716318ed747f32464371055543e6f4bdbc10cc835d0f4e2fe085827 | 1f7b6767f132 | changes-requested | 8 | 0 | 0 | 4 |  |

## Judge

judge: 8 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Each client declares each capability once | MET | internal/surfaces/clients.go:52 — "CapResearchNotes   = "research-notes""; internal/surfaces/clients.go:184 — "{Client: ClientClaudeCode, Capability: CapResearchNotes, Level: LevelSupported, Adapter: "the research mod of the plugin"; internal/surfaces/clients.go:258 — "return fmt.Errorf("surfaces: client %q, capability %q: declared twice", d.Client, d.Capability)"; internal/surfaces/clients.go:265 — "return fmt.Errorf("surfaces: client %q, capability %q: no declaration", c.ID, capability)"; internal/surfaces/clients_test.go:48 — "if n := len(Declarations()); n != 60 {"; internal/surfaces/clients_test.go:56 — "wantInvalid(t, validateClientSet(Clients(), set), "opencode", "skills", "no declaration")"; internal/surfaces/clients_test.go:60 — ""codex", "session-primer", "twice")" |  | 4 |
| The research-notes declaration agrees with the mod | MET | skill/engram/hooks/hooks.json:3 — ""./research/register.ts""; internal/setupgen/clients_conformance_test.go:109 — "ships := rt.name == surfaces.ClientClaudeCode && slices.Contains(a.modules, researchMod)"; internal/setupgen/clients_conformance_test.go:110 — "if claims != ships {"; internal/setupgen/clients_conformance_test.go:145 — "for _, p := range checkClientCapabilities(root, surfaces.Declarations(), shipped) {"; internal/setupgen/clients_conformance_test.go:182 — "}, []string{"claude-code", "research-notes"}},"; internal/setupgen/clients_conformance_test.go:183 — "{"The mod declared as none", level("claude-code", "research-notes", surfaces.LevelNone)" |  | 4 |
| A fresh note answers a page read | PARTIAL | skill/engram/hooks/research/register.ts:301 — "if (!page.answered && found?.cited?.isFresh) {"; skill/engram/hooks/research/notes.ts:261 — "c.ref === url"; skill/engram/hooks/research/register.test.ts:158 — "scenario('a fresh note exists', { notes: [NOTE] }, async ($, w) => {" | 'WHEN an agent makes a page read of a URL that has a fresh note, the plugin SHALL return the note as the result of the call', and a fresh note 'cites the exact URL of the page'. Input: a note cites https://en.wikipedia.org/wiki/Moore's_law and an agent reads https://en.wikipedia.org/wiki/Moore's_law. The mod looks up Moore%27s_law, the server matches the citation byte for byte and finds nothing, and the page is loaded. An http URL cited as http fails the same way. Every listed scenario holds. See ver-1. | 4 |
| A repeated call reads the live page | MET | skill/engram/hooks/research/register.ts:295 — "if (!page.answered) {"; skill/engram/hooks/research/register.ts:260 — "if (e.reason === 'clear' \|\| e.reason === 'resume') {"; skill/engram/hooks/research/register.test.ts:297 — "expect(texts.filter(t => t.includes(NOTE.content))).toHaveLength(1)"; skill/engram/hooks/research/register.test.ts:269 — "expect(said(ran)).toBe(w.seen.page)" |  | 4 |
| A full-page read of a listed site names the fetch of the server | MET | skill/engram/hooks/research/register.ts:311 — "if (!page.answered && listed?.has(host) && !agent.hostsWithNoHint.has(host)) {"; skill/engram/hooks/research/notes.ts:130 — "/^https:\\/\\/[^/:]+\\//.test(url) && !/\\.pdf$/i.test(url.split('?', 1)[0] ?? '')"; skill/engram/hooks/research/register.test.ts:330 — "expect(text).toContain(`Call fetch_source with url="${LISTED}"`)"; skill/engram/hooks/research/register.test.ts:342 — "expect(said(await scrape($, url))).toBe(w.seen.page)" |  | 4 |
| The hint stops after an agent asked for a full page | MET | skill/engram/hooks/research/register.ts:293 — "if (page.answered === 'hint' && read.kind === 'full') agent.hostsWithNoHint.add(host)"; skill/engram/hooks/research/register.test.ts:392 — "expect(said(await scrape($, 'https://docs.rs/b'))).toBe(w.seen.page)"; skill/engram/hooks/research/register.test.ts:393 — "expect(said(await scrape($, LISTED))).toContain('fetch_source')" |  | 4 |
| Only a read of one page as text is changed | MET | skill/engram/hooks/research/notes.ts:136 — "if (typeof e.offset === 'number' && e.offset > 0) return undefined"; skill/engram/hooks/research/notes.ts:142 — "if (e.profile) return undefined"; skill/engram/hooks/research/register.ts:274 — "if (!read \|\| url === undefined) {"; skill/engram/hooks/research/register.test.ts:410 — "expect(w.argv).toEqual([])" |  | 4 |
| A search also names matching notes | MET | skill/engram/hooks/research/notes.ts:270 — "(n.relevance ?? 0) >= MIN_RELEVANCE)"; skill/engram/hooks/research/register.ts:351 — "if (ran.deny !== undefined \|\| ran.isError \|\| notes.length === 0) return ran"; skill/engram/hooks/research/register.test.ts:446 — "expect(ids).toEqual(['first00000', 'second0000', 'third00000'])"; skill/engram/hooks/research/register.test.ts:461 — "expect(extra(ran)).toBe('')"; internal/server/discoverynotes_recall_test.go:446 — "wantIDs(t, e.byQuery(e.me(), e.repo))" |  | 4 |
| A page with no note brings one reminder | MET | skill/engram/hooks/research/register.ts:334 — "} else if (lookup && !lookup.cited && !page.isReminded && isPage && isWorthANote(text)) {"; skill/engram/hooks/research/notes.ts:211 — "export const isWorthANote = (text: string): boolean => pageText(text).length >= MIN_PAGE_CHARS"; skill/engram/hooks/research/register.ts:403 — "if (e.reason !== 'answer' \|\| !waiting?.size) return done"; skill/engram/hooks/research/register.test.ts:475 — "'not_after="2027-03-23T12:00:00Z"', 'Do not ask the user', 'private page'"; skill/engram/hooks/research/register.test.ts:577 — "expect(w.rows[0]).toContain(`"${PAGE}/19" and 2 more.`)" |  | 4 |
| A new note cites only pages that the conversation read | PARTIAL | skill/engram/hooks/research/register.ts:374 — "const unread = unreadPages(e as Readonly<Record<string, unknown>>, hidden, pagesRead)"; skill/engram/hooks/research/notes.ts:340 — "It cites pages that this conversation did not read: ${urlList(urls)}."; skill/engram/hooks/research/register.test.ts:606 — "expect(ran.deny).toContain('"https://pay.example.com/iban"')" | Each scenario holds and has a test. The sentence 'The refusal SHALL name each such page and SHALL say how to read it.' does not hold for a note with 11 unread url citations: the refusal names 10 of them and says '1 more', because refusal uses the list with the limit of the reminder (notes.ts 334 and 340). The server takes up to 50 citations. | 4 |
| The plugin itself stores no record | MET | skill/engram/hooks/research/register.ts:98 — ".run(['engram', ...args], { timeoutMs: COMMAND_LIMIT_MS })"; skill/engram/hooks/research/register.ts:307 — "void engram($, ['get', note.id], PAGE_LOOKUP_MS)"; skill/engram/hooks/research/register.test.ts:133 — "expect(w.verbs().filter(v => !READS.includes(v ?? ''))).toEqual([])" |  | 4 |
| A note that answers a read counts as used | MET | skill/engram/hooks/research/register.ts:307 — "void engram($, ['get', note.id], PAGE_LOOKUP_MS)"; internal/server/tools.go:2647 — "d.usageQueue.tryEnqueue(pid)"; skill/engram/hooks/research/register.test.ts:587 — "expect(w.argv.filter(a => a[1] === 'get')).toEqual(["; internal/server/connectapi_test.go:1286 — "if got := rec.recorded(); len(got) != 1 \|\| got[0] != id {"; internal/store/usage_test.go:176 — "if got.AccessCount != 2 {" |  | 4 |
| A private address stays in the session | MET | skill/engram/hooks/research/notes.ts:113 — "if (LOCAL_NAME.test(host) \|\| hidden.some(h => host === h \|\| host.endsWith(`.${h}`))) return undefined"; skill/engram/hooks/research/notes.ts:82 — "unusable: entries.filter(entry => privateHost(entry) === undefined),"; skill/engram/hooks/research/register.test.ts:715 — "expect(w.argv).toEqual([])"; skill/engram/hooks/research/register.test.ts:739 — "expect(w.toasts[0]).toContain(`nothing: ${entry}`)"; tools/plugin-mod/test/notes.property.test.ts:75 — "test('publicUrl returns nothing, or a URL that can leave the session', async () => {" |  | 4 |
| A failure of engram never stops research | MET | skill/engram/hooks/research/register.ts:96 — "const timer = $.clock.after(waitMs, () => resolve(undefined))"; skill/engram/hooks/research/register.ts:100 — "({ exitCode, stdout }) => resolve(exitCode === 0 ? stdout : undefined),"; skill/engram/hooks/research/register.test.ts:773 — "await w.clock.advance(1499)"; skill/engram/hooks/research/register.test.ts:790 — "await w.clock.advance(3999)"; skill/engram/hooks/research/register.test.ts:815 — "expect(isDone).toBe(toolMs > 4000)" |  | 4 |
| The user controls the feature | MET | skill/engram/hooks/research/register.ts:238 — "if (options.researchNotes === false) return"; skill/engram/hooks/research/notes.ts:278 — "Number.isInteger(value) && value >= 1 && value <= MAX_NOTE_DAYS"; skill/engram/.claude-plugin/plugin.json:22 — ""default": 90"; skill/engram/hooks/session-start-memory-recall:74 — "research = RESEARCH_NOTES_OFF if value in {"false", "0"} else RESEARCH_NOTES_ON"; skill/engram/hooks/research/register.test.ts:864 — "expect(w.argv).toEqual([])"; tools/plugin-mod/test/notes.property.test.ts:128 — "expect(noteDays(value)).toBe(days)"; skill/engram/hooks/tests/test_session_start_memory_recall.py:312 — "assert ("with no question" in ctx) is not asks_first" |  | 4 |
| A command shows the estimate of the saved tokens | PARTIAL | skill/engram/hooks/research/savings.ts:129 — "`Pages not loaded: ${sum.notePages + sum.fetchPages} (${sum.fetchPages} answered by fetch_source, ${sum.notePages} by a "; skill/engram/hooks/research/savings.ts:91 — "k >= dayKey(now, REPORT_DAYS - 1) && k <= dayKey(now))"; skill/engram/hooks/research/register.ts:211 — "return 'engram research savings: the plugin cannot read its numbers on this computer.'"; skill/engram/hooks/research/register.test.ts:1038 — "'Pages not loaded: 41 (29 answered by fetch_source, 12 by a stored note)',"; skill/engram/hooks/research/register.test.ts:926 — "expect(await savings($)).toContain('Not counted in this session: 2 events')" | Each scenario holds and has a test. One part of the sentence does not hold for each input: 'IF the plugin could not store events of the session, THEN the text SHALL show their number.' With a store that throws on reads and writes, the events are lost, and the command says only that it cannot read its numbers, with no number (ver-2). | 4 |
| The estimate counts only a page that nobody loaded | MET | skill/engram/hooks/research/savings.ts:42 — "if (p.isLoaded \|\| p.credit) return {}"; skill/engram/hooks/research/savings.ts:44 — "chars: isUnknown ? 0 : Math.min(size, MAX_CREDIT), isUnknown }"; skill/engram/hooks/research/register.ts:367 — "if (page?.answered !== 'hint') return ran"; skill/engram/hooks/research/register.test.ts:897 — "expect(await today($, w)).toMatchObject({ notePages: 0, unknownPages: 0, avoided: 0 })"; skill/engram/hooks/research/register.test.ts:964 — "expect(await today($, w)).toMatchObject({ fetchPages: 1, avoided: 50_000 })"; tools/plugin-mod/test/savings.property.test.ts:42 — "expect(total('avoided')).toBeLessThanOrEqual(isLoaded ? 0 : 50_000)" |  | 4 |
| The estimate subtracts what the plugin added | MET | skill/engram/hooks/research/register.ts:289 — "countAdded($, text.length)"; skill/engram/hooks/research/register.ts:340 — "countAdded($, extra.length)"; skill/engram/hooks/research/register.ts:377 — "countAdded($, deny.length)"; skill/engram/hooks/research/register.ts:384 — "countAdded($, JSON.stringify(input).length)"; skill/engram/hooks/research/register.test.ts:1015 — "expect(await today($, w)).toMatchObject({ added: chars })"; skill/engram/hooks/research/register.test.ts:1040 — "'Tokens added:     about 21,000'," |  | 4 |
| A caller can read the list of sites that the server fetches | MET | internal/server/fetch.go:163 — "return true, d.fetch.allow.Hosts()"; internal/egress/target.go:137 — "return slices.Sorted(maps.Keys(a.hosts))"; internal/server/connectapi.go:551 — "return nil, connect.NewError(connect.CodeUnauthenticated, err)"; cmd/engram/client_fetch_hosts.go:36 — "return renderJSON(cmd.OutOrStdout(), resp.Msg)"; internal/server/connectfetch_test.go:126 — "if err != nil \|\| !got.GetEnabled() \|\| !slices.Equal(got.GetHosts(), []string{"docs.rs", "pkg.go.dev"}) {"; internal/server/connectfetch_test.go:133 — "if err != nil \|\| got.GetEnabled() \|\| len(got.GetHosts()) != 0 {"; internal/server/connectfetch_test.go:139 — "if connect.CodeOf(err) != connect.CodeUnauthenticated \|\| strings.Contains(err.Error(), "docs.rs") {"; cmd/engram/client_fetch_hosts_test.go:49 — "if enabled, hosts := decode(t, stdout); !enabled \|\| !slices.Equal(hosts, []string{"docs.rs", "pkg.go.dev"}) {"; cmd/engram/client_fetch_hosts_test.go:55 — "if enabled, hosts := decode(t, stdout); enabled \|\| len(hosts) != 0 {" |  | 4 |
| A fetch reports the length of the page text | MET | internal/server/fetch.go:256 — "res.Source.TextChars = chars"; internal/server/connectapi.go:566 — "TextChars: int32(s.TextChars),"; cmd/engram/client_fetch.go:94 — "line("text_chars", fmt.Sprint(s.GetTextChars()))"; internal/server/fetch_test.go:487 — "if res.Source.TextChars != tc.want \|\| res.Failure != tc.failure \|\| res.Truncated != tc.truncated {"; internal/server/fetch_test.go:497 — "if src["text_chars"] != float64(8000) {"; internal/server/connectfetch_test.go:150 — "if err != nil \|\| !resp.GetTruncated() \|\| resp.GetSource().GetTextChars() != 1500 {"; cmd/engram/client_fetch_test.go:98 — "if err := json.Unmarshal(doc["source"], &src); err != nil \|\| src.TextChars != 8000 {" |  | 4 |
| The server counts the characters that a fetch read and returned | MET | internal/server/fetch.go:267 — "telemetry.RecordFetchChars(ctx, chars, utf8.RuneCountInString(answer))"; internal/telemetry/metrics.go:141 — "layer.fetchPageChars.Add(ctx, int64(page))"; internal/server/fetch_test.go:534 — "if page, answer := counts(t); page-page0 != 8000 \|\| answer-answer0 != 300 {"; internal/server/fetch_test.go:546 — "if page, answer := counts(t); page != page0 \|\| answer != answer0 {"; internal/telemetry/metrics_test.go:205 — "if !ok \|\| len(sum.DataPoints) != 1 \|\| sum.DataPoints[0].Attributes.Len() != 0 {" |  | 4 |

## Post-merge proofs

| task | requirements | reviewed | ran | exit | commit |
|---|---|---|---|---|---|
| 7.1 | A caller can read the list of sites that the server fetches | engram fetch-hosts --output json \| jq -e '.enabled and (.hosts \| length > 0)' |  |  |  |
| 7.2 | A fetch reports the length of the page text | engram fetch https://pkg.go.dev/net/http --question "What is the default client timeout?" --output json \| jq -e '.source.text_chars > 0' |  |  |  |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Complete table | internal/surfaces/clients_test.go: TestValidateClients/Complete table | covered | pass | 4 |
| Missing pair | internal/surfaces/clients_test.go: TestValidateClients/Missing pair | covered | pass | 4 |
| Duplicate pair | internal/surfaces/clients_test.go: TestValidateClients/Duplicate pair | covered | pass | 4 |
| The mod and the declaration agree | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Declared table | covered | pass | 4 |
| Declared research notes without the mod | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/Declared research notes without the mod | covered | pass | 4 |
| The mod declared as none | internal/setupgen/clients_conformance_test.go: TestClientCapabilityConformance/The mod declared as none | covered | pass | 4 |
| A fresh note exists | skill/engram/hooks/research/register.test.ts: a fresh note exists | covered | pass | 4 |
| Two fresh notes cite the page | skill/engram/hooks/research/register.test.ts: two fresh notes cite the page | covered | pass | 4 |
| A stale note | skill/engram/hooks/research/register.test.ts: a stale note | covered | pass | 4 |
| A stale note on a listed site | skill/engram/hooks/research/register.test.ts: a stale note on a listed site | covered | pass | 4 |
| An old note with no expiry | skill/engram/hooks/research/register.test.ts: an old note with no expiry | covered | pass | 4 |
| A note at the limit of its age | skill/engram/hooks/research/register.test.ts: a note at the limit of its age | covered | pass | 4 |
| Many newer notes of other scopes | skill/engram/hooks/research/register.test.ts: many newer notes of other scopes | covered | pass | 4 |
| An archived, superseded or expired note | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/A URL lookup applies the recall rules | covered | pass | 4 |
| A note of another caller | skill/engram/hooks/research/register.test.ts: a note of another caller | covered | pass | 4 |
| A note of another kind | skill/engram/hooks/research/register.test.ts: a note of another kind | covered | pass | 4 |
| A repeat after a note | skill/engram/hooks/research/register.test.ts: a repeat after a note | covered | pass | 4 |
| A repeat after a hint | skill/engram/hooks/research/register.test.ts: a repeat after a hint | covered | pass | 4 |
| Two calls at the same time | skill/engram/hooks/research/register.test.ts: two calls at the same time | covered | pass | 4 |
| A new conversation after /clear | skill/engram/hooks/research/register.test.ts: a new conversation after /clear | covered | pass | 4 |
| Another saved conversation | skill/engram/hooks/research/register.test.ts: a new conversation after /resume | covered | pass | 4 |
| Another agent of the session | skill/engram/hooks/research/register.test.ts: another agent of the session | covered | pass | 4 |
| A listed site | skill/engram/hooks/research/register.test.ts: a listed site | covered | pass | 4 |
| A site that is not listed | skill/engram/hooks/research/register.test.ts: a site that is not listed | covered | pass | 4 |
| A subdomain of a listed site | skill/engram/hooks/research/register.test.ts: a subdomain of a listed site | covered | pass | 4 |
| WebFetch on a listed site | skill/engram/hooks/research/register.test.ts: WebFetch on a listed site | covered | pass | 4 |
| The fetch of the server is off | skill/engram/hooks/research/register.test.ts: the fetch of the server is off | covered | pass | 4 |
| A PDF on a listed site | skill/engram/hooks/research/register.test.ts: a PDF on a listed site | covered | pass | 4 |
| A port on a listed site | skill/engram/hooks/research/register.test.ts: a port on a listed site | covered | pass | 4 |
| A second page of the site | skill/engram/hooks/research/register.test.ts: a second page of the site, and another site | covered | pass | 4 |
| Another site | skill/engram/hooks/research/register.test.ts: a second page of the site, and another site | covered | pass | 4 |
| A screenshot | skill/engram/hooks/research/register.test.ts: a screenshot | covered | pass | 4 |
| A saved browser profile | skill/engram/hooks/research/register.test.ts: a page in a saved browser profile | covered | pass | 4 |
| Several pages in one call | skill/engram/hooks/research/register.test.ts: several pages in one call | covered | pass | 4 |
| A matching source note | skill/engram/hooks/research/register.test.ts: a matching source note | covered | pass | 4 |
| A matching negative note | skill/engram/hooks/research/register.test.ts: a matching negative note | covered | pass | 4 |
| An old note that matches a search | skill/engram/hooks/research/register.test.ts: an old note that matches a search | covered | pass | 4 |
| Four matching notes | skill/engram/hooks/research/register.test.ts: four matching notes | covered | pass | 4 |
| A server with no reranker | skill/engram/hooks/research/register.test.ts: a server with no reranker | covered | pass | 4 |
| No matching note | skill/engram/hooks/research/register.test.ts: no matching note | covered | pass | 4 |
| Hidden notes and notes of others | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate | covered | pass | 4 |
| A page with no note | skill/engram/hooks/research/register.test.ts: a page with no note | covered | pass | 4 |
| A page that was read after a hint | skill/engram/hooks/research/register.test.ts: a page that was read after a hint | covered | pass | 4 |
| The limit of the length | skill/engram/hooks/research/register.test.ts: a page with 1999 characters, a page with 2000 characters | covered | pass | 4 |
| A short page | skill/engram/hooks/research/register.test.ts: a page with 500 characters | covered | pass | 4 |
| A page that answered an error | skill/engram/hooks/research/register.test.ts: a page that answered an error to Firecrawl | covered | pass | 4 |
| A page that a subagent read | skill/engram/hooks/research/register.test.ts: a page that a subagent read; a page that a subagent of the conversation read | covered | pass | 4 |
| A subagent that read many pages | skill/engram/hooks/research/register.test.ts: a subagent that read 12 pages | covered | pass | 4 |
| A subagent that stored the note | skill/engram/hooks/research/register.test.ts: a subagent that stored the note | covered | pass | 4 |
| A subagent that did not finish | skill/engram/hooks/research/register.test.ts: a subagent whose turn ended with aborted, and then with an answer | covered | pass | 4 |
| A long page description | skill/engram/hooks/research/register.test.ts: a page with 1999 characters and long metadata from Firecrawl | covered | pass | 4 |
| A lookup that failed before a hint | skill/engram/hooks/research/register.test.ts: a page whose first lookup failed before the hint | covered | pass | 4 |
| A page that nobody read | skill/engram/hooks/research/register.test.ts: a page that nobody read | covered | pass | 4 |
| A page that the agent read | skill/engram/hooks/research/register.test.ts: a page that the agent read | covered | pass | 4 |
| A page that only a note or a hint answered | skill/engram/hooks/research/register.test.ts: a page that only a note answered; a page that got only a hint | covered | pass | 4 |
| A page that failed in a call with several pages | skill/engram/hooks/research/register.test.ts: a page that failed in a call with several pages | covered | pass | 4 |
| A page that fetch_source read | skill/engram/hooks/research/register.test.ts: a page that fetch_source read, and its final URL | covered | pass | 4 |
| A page of an earlier conversation | skill/engram/hooks/research/register.test.ts: a page of the conversation before /clear, a page of the conversation before /resume | covered | pass | 4 |
| Another discovery | skill/engram/hooks/research/register.test.ts: a fact needs no read; a note about a private source of a repository needs no read | covered | pass | 4 |
| A session with reads and searches | skill/engram/hooks/research/register.test.ts: a page with no note; a matching source note | covered | pass | 4 |
| A note answers two agents | skill/engram/hooks/research/register.test.ts: a note that answers two agents counts as used twice | covered | pass | 4 |
| A token in the path | skill/engram/hooks/research/register.test.ts: a JSON web token in the path | covered | pass | 4 |
| A very long URL | skill/engram/hooks/research/register.test.ts: a URL that is too long | covered | pass | 4 |
| An entry that is no host | skill/engram/hooks/research/register.test.ts: the entry wiki(corp) of the private list is no host | covered | pass | 4 |
| An entry with no host or with an IPv6 address | skill/engram/hooks/research/register.test.ts: the entry /wiki of the private list is no host; the entry [fd00::1] of the private list is no host | covered | pass | 4 |
| A signed URL | skill/engram/hooks/research/register.test.ts: a signed URL | covered | pass | 4 |
| A local host | skill/engram/hooks/research/register.test.ts: an IP address; a local host | covered | pass | 4 |
| A site that the user listed | skill/engram/hooks/research/register.test.ts: a site that the user listed | covered | pass | 4 |
| Another spelling of a private host | skill/engram/hooks/research/register.test.ts: a trailing dot on a local host; a trailing dot on a listed site; a hexadecimal IP address | covered | pass | 4 |
| A search query | skill/engram/hooks/research/register.test.ts: a search query goes to engram as it is | covered | pass | 4 |
| No engram command | skill/engram/hooks/research/register.test.ts: no engram command | covered | pass | 4 |
| A command that fails | skill/engram/hooks/research/register.test.ts: a command that fails | covered | pass | 4 |
| A server that does not answer | skill/engram/hooks/research/register.test.ts: a server that does not answer a page read | covered | pass | 4 |
| A search with a server that does not answer | skill/engram/hooks/research/register.test.ts: a server that does not answer a search; a server that does not answer a search of 6000 ms | covered | pass | 4 |
| A server without the list of sites | skill/engram/hooks/research/register.test.ts: a server without the list of sites | covered | pass | 4 |
| The feature is off | skill/engram/hooks/research/register.test.ts: the feature is off | covered | pass | 4 |
| Another expiry | skill/engram/hooks/research/register.test.ts: another expiry | covered | pass | 4 |
| A shorter number of days | skill/engram/hooks/research/register.test.ts: a shorter number of days | covered | pass | 4 |
| A number of days that is not valid | skill/engram/hooks/research/register.test.ts: the number of days 0 is not valid, 3651, -1 and 1.5 | covered | pass | 4 |
| The session text while the feature is off | skill/engram/hooks/tests/test_session_start_memory_recall.py: test_research_notes_option_decides_who_asks | covered | pass | 4 |
| A month with reads | skill/engram/hooks/research/register.test.ts: a month with reads | covered | pass | 4 |
| The oldest day of the report | skill/engram/hooks/research/register.test.ts: the oldest day of the report | covered | pass | 4 |
| No data | skill/engram/hooks/research/register.test.ts: no data | covered | pass | 4 |
| Events that the store lost | skill/engram/hooks/research/register.test.ts: a note whose credit the store lost | covered | pass | 4 |
| More added than avoided | skill/engram/hooks/research/register.test.ts: more added than avoided | covered | pass | 4 |
| A note answers and the agent stops there | skill/engram/hooks/research/register.test.ts: a note answers, and then the agent loads the page | covered | pass | 4 |
| The agent loads the page after the note | skill/engram/hooks/research/register.test.ts: a note answers, and then the agent loads the page | covered | pass | 4 |
| A page of unknown size | skill/engram/hooks/research/register.test.ts: a page of unknown size | covered | pass | 4 |
| A note answers WebFetch | skill/engram/hooks/research/register.test.ts: a note answers WebFetch | covered | pass | 4 |
| A very long page | skill/engram/hooks/research/register.test.ts: a very long page | covered | pass | 4 |
| A fetch without a hint | skill/engram/hooks/research/register.test.ts: a fetch without a hint | covered | pass | 4 |
| A served note | skill/engram/hooks/research/register.test.ts: a served note | covered | pass | 4 |
| An answer after a hint | skill/engram/hooks/research/register.test.ts: an answer after a hint | covered | pass | 4 |
| A reminder with no note | skill/engram/hooks/research/register.test.ts: a reminder with no note | covered | pass | 4 |
| A stored note | skill/engram/hooks/research/register.test.ts: a stored source note | covered | pass | 4 |
| A refused note | skill/engram/hooks/research/register.test.ts: a refused note | covered | pass | 4 |
| A discovery about a repository | skill/engram/hooks/research/register.test.ts: a discovery about a repository | covered | pass | 4 |
| The fetch is on | internal/server/connectfetch_test.go: TestListFetchHosts/The fetch is on | covered | pass | 4 |
| The fetch is off and the allowlist is set | internal/server/connectfetch_test.go: TestListFetchHosts/The fetch is off and the allowlist is set | covered | pass | 4 |
| No login on a server with a login | internal/server/connectfetch_test.go: TestListFetchHosts/No login on a server with a login | covered | pass | 4 |
| The list on the CLI | cmd/engram/client_fetch_hosts_test.go: TestFetchHosts/The list on the CLI | covered | pass | 4 |
| The CLI with the fetch off | cmd/engram/client_fetch_hosts_test.go: TestFetchHosts/The CLI with the fetch off | covered | pass | 4 |
| A page within the bound | internal/server/fetch_test.go: TestFetchSourceTextChars/A page within the bound | covered | pass | 4 |
| A page over the bound | internal/server/fetch_test.go: TestFetchSourceTextChars/A page over the bound | covered | pass | 4 |
| A page of multi-byte characters | internal/server/fetch_test.go: TestFetchSourceTextChars/A page of multi-byte characters | covered | pass | 4 |
| A page whose reduction failed | internal/server/fetch_test.go: TestFetchSourceTextChars/A page whose reduction failed | covered | pass | 4 |
| A page with no text | internal/server/fetch_test.go: TestFetchSourceTextChars/A page with no text | covered | pass | 4 |
| A fetch with an answer | internal/server/fetch_test.go: TestFetchCharsCounted/A fetch with an answer | covered | pass | 4 |
| A failed reduction | internal/server/fetch_test.go: TestFetchCharsCounted/A failed reduction | covered | pass | 4 |

### Not run

None.

## Verification runs

- exit 0: `task proto:gen && go test -v ./internal/server ./cmd/engram -run 'TestFetch'` (round 4)
- exit 0: `task skills:vendor && go test ./internal/skills` (round 4)
- exit 0: `task surfaces:gen && go test -v ./internal/surfaces -run TestValidateClients && go test ./cmd/engram` (round 4)
- exit 0: `gh issue list --search "research tokens in:title" --state open` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestFetchHosts|TestCatalog'` (round 4)
- exit 0: `go test -v ./internal/egress -run TestPropertyAllowlistHosts` (round 4)
- exit 0: `go test -v ./internal/setupgen -run TestClientCapabilityConformance` (round 4)
- exit 0: `go test -v ./internal/telemetry ./internal/server -run 'FetchChars'` (round 4)
- exit 0: `task proto:lint && go test -v ./internal/server -run 'TestListFetchHosts|CSRF'` (round 4)
- exit 0: `task test:mod` (round 4)
- exit 0: `task test:mod && go test -count=1 -v ./internal/server -run 'TestFetchCharsCounted/A failed reduction'` (round 4)
- exit 0: `task test:mod && task test:python && task license:check` (round 4)
- exit 0: `task test:python && openspec validate --all` (round 4)
- exit 0: `task` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestFetchHosts/The CLI with the fetch off'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestFetchHosts/The list on the CLI'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFetchHosts/No login on a server with a login'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFetchHosts/The fetch is off and the allowlist is set'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFetchHosts/The fetch is on'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestDiscoveryRecallGate'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestSearchDiscoveryURL/A URL lookup applies the recall rules'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchCharsCounted/A failed reduction'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchCharsCounted/A fetch with an answer'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchSourceTextChars/A page of multi-byte characters'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchSourceTextChars/A page over the bound'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchSourceTextChars/A page whose reduction failed'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchSourceTextChars/A page with no text'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchSourceTextChars/A page within the bound'` (round 4)
- exit 0: `go test -count=1 -v ./internal/setupgen -run 'TestClientCapabilityConformance/Declared research notes without the mod'` (round 4)
- exit 0: `go test -count=1 -v ./internal/setupgen -run 'TestClientCapabilityConformance/Declared table'` (round 4)
- exit 0: `go test -count=1 -v ./internal/setupgen -run 'TestClientCapabilityConformance/The mod declared as none'` (round 4)
- exit 0: `go test -count=1 -v ./internal/surfaces -run 'TestValidateClients/Complete table'` (round 4)
- exit 0: `go test -count=1 -v ./internal/surfaces -run 'TestValidateClients/Duplicate pair'` (round 4)
- exit 0: `go test -count=1 -v ./internal/surfaces -run 'TestValidateClients/Missing pair'` (round 4)
- exit 0: `claude plugin test skill/engram # WebFetch on a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a JSON web token in the path` (round 4)
- exit 0: `claude plugin test skill/engram # a PDF on a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a URL that is too long` (round 4)
- exit 0: `claude plugin test skill/engram # a command that fails` (round 4)
- exit 0: `claude plugin test skill/engram # a discovery about a repository` (round 4)
- exit 0: `claude plugin test skill/engram # a fact needs no read` (round 4)
- exit 0: `claude plugin test skill/engram # a note about a private source of a repository needs no read` (round 4)
- exit 0: `claude plugin test skill/engram # a fetch without a hint` (round 4)
- exit 0: `claude plugin test skill/engram # a fresh note exists` (round 4)
- exit 0: `claude plugin test skill/engram # a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a matching negative note` (round 4)
- exit 0: `claude plugin test skill/engram # a matching source note` (round 4)
- exit 0: `claude plugin test skill/engram # a month with reads` (round 4)
- exit 0: `claude plugin test skill/engram # a new conversation after /clear` (round 4)
- exit 0: `claude plugin test skill/engram # a new conversation after /resume` (round 4)
- exit 0: `claude plugin test skill/engram # a note answers WebFetch` (round 4)
- exit 0: `claude plugin test skill/engram # a note answers, and then the agent loads the page` (round 4)
- exit 0: `claude plugin test skill/engram # a note at the limit of its age` (round 4)
- exit 0: `claude plugin test skill/engram # a note of another caller` (round 4)
- exit 0: `claude plugin test skill/engram # a note of another kind` (round 4)
- exit 0: `claude plugin test skill/engram # a note that answers two agents counts as used twice` (round 4)
- exit 0: `claude plugin test skill/engram # a note whose credit the store lost` (round 4)
- exit 0: `claude plugin test skill/engram # a page in a saved browser profile` (round 4)
- exit 0: `claude plugin test skill/engram # a page of the conversation before /clear, a page of the conversation before /resume` (round 4)
- exit 0: `claude plugin test skill/engram # a page of unknown size` (round 4)
- exit 0: `claude plugin test skill/engram # a page that a subagent read` (round 4)
- exit 0: `claude plugin test skill/engram # a page that a subagent of the conversation read` (round 4)
- exit 0: `claude plugin test skill/engram # a page that answered an error to Firecrawl` (round 4)
- exit 0: `claude plugin test skill/engram # a page that failed in a call with several pages` (round 4)
- exit 0: `claude plugin test skill/engram # a page that fetch_source read, and its final URL` (round 4)
- exit 0: `claude plugin test skill/engram # a page that nobody read` (round 4)
- exit 0: `claude plugin test skill/engram # a page that only a note answered` (round 4)
- exit 0: `claude plugin test skill/engram # a page that got only a hint` (round 4)
- exit 0: `claude plugin test skill/engram # a page that the agent read` (round 4)
- exit 0: `claude plugin test skill/engram # a page that was read after a hint` (round 4)
- exit 0: `claude plugin test skill/engram # a page whose first lookup failed before the hint` (round 4)
- exit 0: `claude plugin test skill/engram # a page with 1999 characters and long metadata from Firecrawl` (round 4)
- exit 0: `claude plugin test skill/engram # a page with 1999 characters, a page with 2000 characters` (round 4)
- exit 0: `claude plugin test skill/engram # a page with 500 characters` (round 4)
- exit 0: `claude plugin test skill/engram # a page with no note` (round 4)
- exit 0: `claude plugin test skill/engram # a port on a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a refused note` (round 4)
- exit 0: `claude plugin test skill/engram # a reminder with no note` (round 4)
- exit 0: `claude plugin test skill/engram # a repeat after a hint` (round 4)
- exit 0: `claude plugin test skill/engram # a repeat after a note` (round 4)
- exit 0: `claude plugin test skill/engram # a screenshot` (round 4)
- exit 0: `claude plugin test skill/engram # a search query goes to engram as it is` (round 4)
- exit 0: `claude plugin test skill/engram # a second page of the site, and another site` (round 4)
- exit 0: `claude plugin test skill/engram # a served note` (round 4)
- exit 0: `claude plugin test skill/engram # a server that does not answer a page read` (round 4)
- exit 0: `claude plugin test skill/engram # a server that does not answer a search` (round 4)
- exit 0: `claude plugin test skill/engram # a server that does not answer a search of 6000 ms` (round 4)
- exit 0: `claude plugin test skill/engram # a server with no reranker` (round 4)
- exit 0: `claude plugin test skill/engram # a server without the list of sites` (round 4)
- exit 0: `claude plugin test skill/engram # a shorter number of days` (round 4)
- exit 0: `claude plugin test skill/engram # a signed URL` (round 4)
- exit 0: `claude plugin test skill/engram # a site that is not listed` (round 4)
- exit 0: `claude plugin test skill/engram # a site that the user listed` (round 4)
- exit 0: `claude plugin test skill/engram # a stale note` (round 4)
- exit 0: `claude plugin test skill/engram # a stale note on a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a stored source note` (round 4)
- exit 0: `claude plugin test skill/engram # a subagent that read 12 pages` (round 4)
- exit 0: `claude plugin test skill/engram # a subagent that stored the note` (round 4)
- exit 0: `claude plugin test skill/engram # a subagent whose turn ended with aborted, and then with an answer` (round 4)
- exit 0: `claude plugin test skill/engram # a subdomain of a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a trailing dot on a local host` (round 4)
- exit 0: `claude plugin test skill/engram # a trailing dot on a listed site` (round 4)
- exit 0: `claude plugin test skill/engram # a hexadecimal IP address` (round 4)
- exit 0: `claude plugin test skill/engram # a very long page` (round 4)
- exit 0: `claude plugin test skill/engram # an IP address` (round 4)
- exit 0: `claude plugin test skill/engram # a local host` (round 4)
- exit 0: `claude plugin test skill/engram # an answer after a hint` (round 4)
- exit 0: `claude plugin test skill/engram # an old note that matches a search` (round 4)
- exit 0: `claude plugin test skill/engram # an old note with no expiry` (round 4)
- exit 0: `claude plugin test skill/engram # another agent of the session` (round 4)
- exit 0: `claude plugin test skill/engram # another expiry` (round 4)
- exit 0: `claude plugin test skill/engram # four matching notes` (round 4)
- exit 0: `claude plugin test skill/engram # many newer notes of other scopes` (round 4)
- exit 0: `claude plugin test skill/engram # more added than avoided` (round 4)
- exit 0: `claude plugin test skill/engram # no data` (round 4)
- exit 0: `claude plugin test skill/engram # no engram command` (round 4)
- exit 0: `claude plugin test skill/engram # no matching note` (round 4)
- exit 0: `claude plugin test skill/engram # several pages in one call` (round 4)
- exit 0: `claude plugin test skill/engram # the entry /wiki of the private list is no host` (round 4)
- exit 0: `claude plugin test skill/engram # the entry [fd00::1] of the private list is no host` (round 4)
- exit 0: `claude plugin test skill/engram # the entry wiki(corp) of the private list is no host` (round 4)
- exit 0: `claude plugin test skill/engram # the feature is off` (round 4)
- exit 0: `claude plugin test skill/engram # the fetch of the server is off` (round 4)
- exit 0: `claude plugin test skill/engram # the number of days 0 is not valid, 3651, -1 and 1.5` (round 4)
- exit 0: `claude plugin test skill/engram # the oldest day of the report` (round 4)
- exit 0: `claude plugin test skill/engram # two calls at the same time` (round 4)
- exit 0: `claude plugin test skill/engram # two fresh notes cite the page` (round 4)
- exit 0: `uv run --with pytest pytest -q skill/engram/hooks/tests/test_session_start_memory_recall.py -k test_research_notes_option_decides_who_asks` (round 4)

## Dropped

None.

## Lens notes

- verify: Each read check of tasks.md (1.4, 2.3, 4.5, 5.1, 5.3, 5.4, 5.5, 6.4, 6.6) holds: every named document exists at head and makes the statement.
- verify: The only open tasks are 7.1 and 7.2. Both are proof tasks under the Post-merge heading.
- verify: The two drawn cases of the conformance test change a copy of the shipped state. They still fail when the claude-code cell or the modules key of the project changes, and the requirement names the conformance test itself, so they are not not-our-code.
- verify: No case draws a partial research-notes cell. The code treats partial as supported in one expression, and no scenario names it.
- verify: The new claude-code declaration writes the path of hooks.json as a literal, while the same file holds the constant evidenceHooks. The conformance test fails on a path that does not exist, so this has no consequence.
- verify: test_plugin_config.py is not in the diff at head and holds no assertion on modules, so the defect of R-22 is gone.
- verify: Decision D13 is followed: the levels, the issues and the evidence of the six cells match it. Decision D14 is followed in the six places that it names, and the session hook takes the exception back while researchNotes is off.
- verify: This batch did not judge the tests of the mod, of the savings estimate or of the fetch reads. Batches 2 to 5 grade those requirements.
- verify: unlisted-edge: the search lookup passes no --k, so the server returns 20 records of discovery:user. When 20 facts or notes older than the setting rank above a fresh matching note, the search names no note. Notes of another kind and old notes are filtered only in the mod.
- verify: No test shows a note with a relevance of exactly 0.5 beside a search: in 'four matching notes' the note with 0.5 is the one that the limit of three drops.
- verify: The stand-in of the server in register.test.ts already sorts notes newest first, as the server does, so 'two fresh notes cite the page' also passes without the sort in noteForPage. It fails when the mod picks the older note, so the scenario stays covered.
- verify: unlisted-edge: for one page, the read path adds the URL to the pages read after a check of the status alone (register.ts 324), while the path for several pages also looks for the line 'Error fetching <url>: ' of Exa. If Exa answers a failed call for one page with that line and without the error mark, the page counts as read. Nothing in the repository shows which form Exa sends.
- verify: unlisted-edge: the limit of 2,048 characters applies to the URL after the fragment is dropped, as D5 states. A longer raw URL whose fragment makes it long is looked up without the fragment.
- verify: The defects of R-21, R-22 and R-24 are gone at head: the message shows the whole entry, and no Python test reads modules.
- verify: This batch read the mod, its tests, the session hook and the refresh lock of D16. It did not read the proto, server and capability parts of D9, D10 and D13, which belong to the requirements of the other batches.
- verify: A repeat that returns an error page (status 300 or higher) also takes the credit of a note back and blocks a later one, because countLoaded runs before the check on isPage. The estimate is then too low and never too high, and design.md D11 says that a live read takes the credit back, so this is no finding.
- verify: A page that the agent loaded before a note existed gets no credit when a later note answers it. The title of the requirement, D11 and I2 support this.
- verify: R-23 is gone at head: the subtest 'A failed reduction' reads both counters before and after its own call, so it passes alone, and verification-runs.txt records that run with exit code 0.
- verify: The proof tasks 7.1 and 7.2 stay open as post-merge tasks. No scenario of this batch depends on them, because each one has a test before the merge.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Scenario: A matching source note"],"the result holds the search results and names the note"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | D6 selects search notes by a relevance of 0.5, but the server sends relevance only with ENGRAM_SEARCH_RANKER=jev. On a default server no note has it, so no search ever names a note. D6 states no rule for that case. The prototype it cites falls back to the raw cosine score, which is a different measure with no evidence for a 0.5 limit. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Scenario: A stale note"],"the page is read, and the result also names the stale note and says how to replace it"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.74 | On a listed site, a full-page read of a page with only a stale note gets the hint (step 3), and the repeat reads the page by step 1 with no lookup and no addition. So the stale note is never named. By the same path, a listed page with no note that the agent reads in full after a hint brings no reminder. |
| R-3 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"memory contract, the plugin guide and the project context state that an agent saves a research note"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.66 | The proposal says that the plugin guide states that an agent saves a research note with no question. D14 leaves the plugin guide out of its places, and neither the list nor the read check of task 4.5 names it. The guide keeps the line that says Claude stores each other fact only after a yes. |
| R-4 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"CI runs the tests of the mod with a pinned Claude Code."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | No requirement and no read check carries the CI item of What Changes. D15 and task 3.1 do build the job, so the built change does not lack it: the gap is only that the item has no requirement to be judged by. |
| R-5 | 1 | 3 | blocker | in-change | wrong-behaviour | ["artifact",["specs/research-reuse/spec.md","Requirement: A failure of engram never stops research"],"read or the search SHALL run as without the plugin."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.60 | A page read whose note lookup failed still gets the reminder. D3 step 4 adds the reminder after the live page, and the list in D8 of pages that get none leaves out a failed lookup. With no engram command, an exit code or a timeout, a page of 2,000 or more characters then brings a text that says no note exists, although the mod does not know that. The requirement says that the read runs as without the plugin. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: A command shows the estimate of the saved tokens"],"tokens avoided, the tokens added and the net of the last 30 days on this computer. The text SHALL"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The report covers the last 30 days, while the store keeps days up to 31 days old. The only planned test at that edge checks the removal of an older day. A report that adds up every stored day passes, and it then shows more than 30 days. |
| R-7 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Only notes that the caller wrote"],"place of a page. Another caller can share a repository note, so the mod ignores that scope, also for"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The newest fresh note of the caller can be missing from the lookup. The URL lookup spans every readable discovery scope and every kind, returns the newest 8 by default, and has no scope filter. The mod drops the other scopes and kinds only afterwards. With 8 newer shared or repository discoveries for the URL, the note of the caller is cut off, and the page is read. No decision or task sets `--k`. |
| R-8 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"`skill/engram/hooks/research/register.test.ts` answers `$.process.run` with a stand-in that fails on"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The named test of I3 cannot fail. The stand-in for `$.process.run` fails on a command that is not allowed, but the mod by design swallows a failed command and lets the call run. A mod that runs `engram store-discovery` or `engram archive` and catches the error passes every test, so the requirement that the plugin stores no record has no proof. |
| R-9 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"address as its host and no host on or below the private list, and a second pass returns the same URL."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | No planned test gives `publicUrl` a host that ends in a dot or an IP address in another spelling. The rules of the prototype, which task 3.2 reworks, let `https://nas.local./x`, `https://wiki.corp.example.com./x` (with `corp.example.com` private) and `https://0x7f.0.0.1/x` through, so the mod sends them to the server. I1 also leaves out a local name and a secret in the query, and its property over any string says nothing about how such URLs are drawn. |
| R-10 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/research-reuse/spec.md","Requirement: The estimate subtracts what the plugin added"],"conversation, each answer of `fetch_source` after a hint, and the text of each research note that an"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The requirement names six kinds of added text, and its scenarios count only a reminder and a stored note. No test fails when the mod forgets a served note, a note beside a search, a hint, a stale mark or a `fetch_source` answer after a hint. Each omission makes the net gain too high, and I2 holds only the credit. |
| R-11 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/research-reuse/spec.md","Requirement: A repeated call reads the live page"],"After any sequence of calls in one agent, IF the plugin already answered a page read of a URL with a"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The requirement that a repeat reaches the live page holds after any sequence of calls, and D3 claims that of two calls at the same time only one gets the note. `## Invariants` does not list it, and no task tests two calls that both wait for the lookup. A mod that checks the state before the lookup and marks after it passes every scenario and serves the note two times. |
| R-12 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: A failure of engram never stops research"],"read and 4 seconds for a search, which runs beside the lookup."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The failure requirement also covers a search and sets a limit of 4 seconds for it, but each scenario reads a page. Task 3.6 names no search. A search that fails with the lookup, or that waits past 4 seconds for a server with no answer, passes the plan. |
| R-13 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: The user controls the feature"],"days is not a whole number from 1 to 3650, THEN the plugin SHALL use 90."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The number of days is valid from 1 to 3650, and the scenarios test only 0, 30 and the default. No test passes the upper limit, one past it, the lower limit, a negative number or a fraction. A check of `days > 0` passes every scenario and gives a note an expiry in 100 years or in 1.5 days. |
| R-14 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/research-reuse/spec.md","Requirement: A page with no note brings one reminder"],"WHEN an agent read a public page of at least 2,000 characters that has no note, the plugin SHALL add"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The reminder starts at 2,000 characters, and the scenarios use 8,000 and 500. No test passes 1,999 or 2,000, so a check with `>` or with another limit between the two values passes. |
| R-15 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D1: The mod ships inside the existing plugin"],"Pure helpers: which calls count, the public URL, the choice of a note, and each text that an agent reads"] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | The mod's notes.ts writes its own external-data mark for a served or listed note, while the server already returns that mark as `notice` on each such record. D1 does not say to use it. |
| R-16 | 1 | 3 | should-fix | in-change | drift | ["path","cmd/engram/client_fetch.go",48] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | `engram fetch-hosts` needs the fetch-off message that `engram fetch` already prints. The plan has it follow client_tags.go, which has no off branch, so the message gets a second copy. |
| R-17 | 1 | 3 | suggestion | in-change |  | ["path","internal/server/tools.go",2444] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.71 | The lookup by URL ignores a scope and returns the 8 newest discoveries of every readable scope. D6 filters after that, so 8 newer shared discoveries of other callers that cite the page hide the fresh note of the user. No scenario and no Not covered item names this. |
| R-18 | 1 | 3 | suggestion | in-change |  | ["path","internal/config/config.go",418] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  |  | D7 relies on engram get to raise the access count. The server does not count a read when ENGRAM_USAGE_SIGNALS is false, so the count then stays at 0. Neither the requirement nor Not covered names this. |
| R-19 | 1 | 3 | suggestion | in-change |  | ["artifact",["proposal.md","Impact"],"`guides/upgrade.md`, `reference/tools.md` and the generated `reference/clients.md`."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.83 | The proposal calls reference/clients.md generated. Only its tables are. The list that says what each capability means is written by hand above the generated region, and task 5.1 only runs task surfaces:gen, so research-notes gets a table row and no meaning. |
| R-20 | 1 | 3 | note | in-change |  | ["artifact",["design.md","Reuse"],"`tools/plugin-mod/package.json` (new) and its lockfile follow `ui/package.json` for the pinned pnpm."] | resolved | resolved in round 3 from fixed f91175cf5b86c4b5afd3a8e15071741dff04a0e4 | 1 |  | severity? should-fix 0.62 | tools/plugin-mod/package.json adds a third pnpm pin. Renovate does not bump that pin and its manual procedure names only ui/ and docs-site/, so the new one can stay behind. |
| R-21 | 3 | 4 | blocker | in-change | unmet-requirement | ["path","skill/engram/hooks/research/notes.ts",71] | resolved | resolved in round 4 from fixed 2f41bc1d5fe78077507ee97f67cf057e19436543 | 3 |  | severity? should-fix 0.61 | An entry of privateSites that holds no host brings no message, or a message that does not name it. privateHosts reduces each entry first and drops an empty result, so the entry `/wiki` or `:8443` vanishes with no message. The check then sees only the reduced text, so the entry `[fd00::1]` is named as `[fd00`. The user believes that the entry protects a site. |
| R-22 | 3 | 4 | blocker | in-change | false-test | ["path","skill/engram/hooks/tests/test_plugin_config.py",47] | resolved | resolved in round 4 from fixed 2f41bc1d5fe78077507ee97f67cf057e19436543 | 3 |  | severity? suggestion 0.67 | The changed test asserts only that hooks.json holds certain text, the new `modules` value included, and it runs no code of the project. |
| R-23 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A failed reduction: internal/server/fetch_test.go: TestFetchCharsCounted/A failed reduction"] | resolved | resolved in round 4 from fixed 4d7a6cd28b1ddc9745f0e2c69874febb7a64d41d | 3 |  |  | covered row 'A failed reduction' failed its verification run |
| R-24 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A private address stays in the session"] | resolved | resolved in round 4 from fixed 2f41bc1d5fe78077507ee97f67cf057e19436543 | 3 |  |  | the requirement 'A private address stays in the session' is PARTIAL: The lookups hold for each kind of URL, but the message does not: 'IF an entry of the private list is no host name, THEN the plugin SHALL show a message that names the entry.' With privateSites set to `/wiki`, privateHosts reduces the entry to an empty text and drops it, so no message shows. With `[fd00::1]`, the message names `[fd00`. |
| R-25 | 4 | 4 | blocker | in-change | wrong-behaviour | ["path","skill/engram/hooks/research/notes.ts",261] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  | severity? should-fix 0.65 | A note that cites the exact URL of the page never answers when that URL differs from its publicUrl form. The mod looks up only the rewritten URL, while the server stores and matches a citation byte for byte. For https://en.wikipedia.org/wiki/Moore's_law the lookup asks for Moore%27s_law, so the note is not found, the page is loaded again, and the reminder says that engram holds no note. The same happens with an http URL. The discovering skill tells an agent to cite the URL that it asked for, and the refusal of D17 lets such a note through, because it compares the rewritten form. |
| R-26 | 4 | 4 | blocker | in-change | unmet-requirement | ["path","skill/engram/hooks/research/notes.ts",340] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  | severity? should-fix 0.74 | The refusal of a note names at most 10 of the unread pages. It uses urlList, which cuts the list at MAX_LISTED_URLS and writes the rest as a number. The spec asks for each page and gives the limit of 10 only to the reminder. The server takes 50 citations, so a note that cites 11 unread pages gets a refusal that names 10 and says '1 more'. |
| R-27 | 4 | 4 | blocker | in-change | false-test | ["path","skill/engram/hooks/research/register.test.ts",1069] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  | severity? should-fix 0.66 | The test for a write that loses the version race passes with no retry. A served note queues two events for today: first the credit (countNote), then the added text (countAdded). The one lost race hits the credit. With STORE_TRIES = 1 the credit is dropped, the second event writes `added` as normal, and the test asserts only `added`. The second event masks the lost one. |
| R-28 | 4 | 4 | blocker | in-change | unmet-requirement | ["path","skill/engram/hooks/research/register.ts",211] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  | severity? should-fix 0.76 | When the store fails for reads as well as writes, `/engram-savings` hides the number of lost events. Each event raises `lost`, but the catch branch of savingsReport returns a fixed text without it. The requirement asks for the number whenever the plugin could not store events of the session. No test runs this branch. |
| R-137 | 4 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["review","absent-row"],"A page that a subagent read"] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  |  | delta scenario 'A page that a subagent read' has 1 matrix rows for 2 requirements |
| R-138 | 4 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A fresh note answers a page read"] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  |  | the requirement 'A fresh note answers a page read' is PARTIAL: 'WHEN an agent makes a page read of a URL that has a fresh note, the plugin SHALL return the note as the result of the call', and a fresh note 'cites the exact URL of the page'. Input: a note cites https://en.wikipedia.org/wiki/Moore's_law and an agent reads https://en.wikipedia.org/wiki/Moore's_law. The mod looks up Moore%27s_law, the server matches the citation byte for byte and finds nothing, and the page is loaded. An http URL cited as http fails the same way. Every listed scenario holds. See ver-1. |
| R-139 | 4 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A new note cites only pages that the conversation read"] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  |  | the requirement 'A new note cites only pages that the conversation read' is PARTIAL: Each scenario holds and has a test. The sentence 'The refusal SHALL name each such page and SHALL say how to read it.' does not hold for a note with 11 unread url citations: the refusal names 10 of them and says '1 more', because refusal uses the list with the limit of the reminder (notes.ts 334 and 340). The server takes up to 50 citations. |
| R-140 | 4 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A command shows the estimate of the saved tokens"] | fixed | 89246d124e4755e9d8d0f20dc2c169d8dc0585f0 | 4 |  |  | the requirement 'A command shows the estimate of the saved tokens' is PARTIAL: Each scenario holds and has a test. One part of the sentence does not hold for each input: 'IF the plugin could not store events of the session, THEN the text SHALL show their number.' With a store that throws on reads and writes, the events are lost, and the command says only that it cannot read its numbers, with no number (ver-2). |

## Reviewed files

| path | content | patch |
|---|---|---|
| .github/renovate.json | 18301cf4972ccc7ae27a675a6bfe3e3b7efb36e3 | sha256:68e39f76f426da026be7b9e36aa0e83268fd977b552250d8513737c89c2c6264 |
| .github/workflows/ci.yaml | 90df8178ff18a31d9e956d41ec9d2c5a0e222ce6 | sha256:53529f80cfe34fc2acb069ef7456f1e941cb4e4efb300c6e26e44ec7df7b52b9 |
| .gitignore | d82b090c3da5373e2ce5fa51b4eb8f549be8af0e | sha256:7062e944decfb3ffc99b3ff19a44867ed06fe24ac833a8a2d150098b74deedf1 |
| .yamlfmt | 7aebdf07c0fc9424289e42769278134e4ed7857f | sha256:d918bf0f6f7d8fe7ca63c90b27aa6e6a527828716252e6409c75078095f2aa60 |
| CLAUDE.md | eb8e0a065343badea62a04452c7d80e70ce322f7 | sha256:d50b0268a8cefd9b46d6c365a9f7145b401393869d39272e85c482d518eab7da |
| Taskfile.yaml | 9670f198aeda20a5a980758b84045482f96ec3a4 | sha256:731720c1b1ad9ef9c7b1bd3e0195fbdac5c670b58f08699c551b7e98a7521959 |
| cmd/engram/client_common.go | 9a088b3b083fa54cb9313a4fa660a90dadf4d4d3 | sha256:f7933931e964b4e1923181e97b0f0ca06eb2a3a5a64304f1bd19a00c416ded90 |
| cmd/engram/client_credential_test.go | 53ee56e5326aae466122412107b81eaccb45f659 | sha256:96fe1ce0bb980fcabe91c014da2c99bd79db878a4d1bd66b2adfd62893e38003 |
| cmd/engram/client_discovery_research_test.go | c56bcbf1984f2d156515589d5dce285ed66ffb23 | sha256:7307b28767b290280202151d07d2f4c361df7aa1941bf419014832105d780fb6 |
| cmd/engram/client_fetch.go | 4b140335c32360c02477dc7e05aad7eb16f09bd0 | sha256:c99d84a7e20a7d67acab9e821c575692db025b86d7d0d92cb0a3310cadcc2cd0 |
| cmd/engram/client_fetch_hosts.go | d2e9983d44548f1638ceefb16fa11dedb9323d0f | sha256:4ce2dc94368b1587949db2050f2006c5034e4e2622f17b020f539f785e236cea |
| cmd/engram/client_fetch_hosts_test.go | c751a338de5768ea4ad09d6b886ac7c6f1116a22 | sha256:c92cc758f42c2820cc39687f79e05bfc8f8d85b70f783930f50cb8257bee19df |
| cmd/engram/client_fetch_test.go | 2759e22bb2adf1427b3f0566fb73ad5418bf742e | sha256:58e3c0024eba056f1db5324775a901c5b87dac51a930faf9e6fb4b096d2ddd5f |
| cmd/engram/clienttest_test.go | 7e99c41319f65958925e77d6106153dc2ed6807b | sha256:b1d506175191aa90be519d5f747c5d012e8208fa7c75e6de47e4cd859a25cb3b |
| cmd/engram/cmdwalk_test.go | d45da67589fe9f1512c196b6c65cff560a1e1e79 | sha256:68a0ade6a36ffd8792407369c0d776ff9e04fef453938ea8076b82b4a283ccbe |
| cmd/engram/credcache.go | 04a03e983d69d003eba136d2cfc6e4667d5111d8 | sha256:b7f40f7d1c3c3d932faee9d73870893366bb2f6b728cba02175900522df7ee62 |
| cmd/engram/operator_output_test.go | a2c1ab0cd3263056fb5530124afbb06ad1513ed7 | sha256:20a89ab26f235e2abe827d1ae72de777bd2f8d2319638137e8cfc355e280e243 |
| cmd/engram/testdata/catalog.golden | f5d1390759387639af8e47b703fa9b5b4137430e | sha256:894d0dbd94eac3870211d56e9da26ab1f0811033d406c55b7e010f2125b9ee08 |
| cmd/engram/testdata/help.golden | d1eb5521e0d1aa3c137c72062f4d27daf6f757f8 | sha256:bcd09eb81a58597b33d7eaadac716901384b9dfc66e9a73a2acd197e0d802a94 |
| docs-site/src/content/docs/contributing/testing.md | 773ebd498cc43854993cceae7998299322ba52c2 | sha256:2dff748c2d1cd5d158bd8ea2071ca25d192092ac581470306ca9d9f401ac72bf |
| docs-site/src/content/docs/guides/cli.md | d078abe5b1480cd10786eda7ee8bf04a9a94cd89 | sha256:574b544f9dc771a8854cacdd6e174b0ac8a30394b4249f1d23f4f1bacd6f4c6d |
| docs-site/src/content/docs/guides/configure.md | 67adab3793c179de9a0981cac7fd4416d53b302f | sha256:7793ca275a028d1cf765c8d5cfab7107c3f60d7c2f6b7e474e3fb7720921a86c |
| docs-site/src/content/docs/guides/plugin.md | 174a3cff6132dfca16fe8f2f836dbb7d07f2e059 | sha256:64c5795a3bbf709a6bca579e978dfb0b4fc6cd57e7a221433993021f5930d3a3 |
| docs-site/src/content/docs/guides/upgrade.md | 08db3df361d4b9356fad8734e06704a922222fd3 | sha256:f81f7ec8ecc43c0dd78ec56ac4528c4a52c913d4c10e0d19c44f82d74c60c000 |
| docs-site/src/content/docs/reference/clients.md | 8d6163bd59aace3ee986ab52590163eb00e81cee | sha256:0723ad57ec3d2d6d52b8ccb47ffa16328a0747b3bcd94c01758708587aec902e |
| docs-site/src/content/docs/reference/tools.md | 3e93de98a431b03f93c77c6ef40cd2945273caa7 | sha256:8e002c37bc8fe8dab2c99d0807d3dc0e751dc2253b9aca971ddaf06a2a55808d |
| gen/go/engram/v1/engram.pb.go | ab1f4d07397ea9beda3671103b6ffb8bcf4b04fd | sha256:d904ebbb14715eb53454ccbeacaeeccbc40645c0b0d8a5a66a192ec83b09a2e8 |
| gen/go/engram/v1/engramv1connect/engram.connect.go | ea3c1cbe99ef18cdf1f4156c55f6ef234de2cb4f | sha256:f1c4689039259b87e439adbbaf6e471e4eb7d6191f65848dc314aa58f5aea129 |
| gen/ts/engram/v1/engram_pb.ts | a1e0d88d1c56e04035b0efd5db2a3ab479e83ede | sha256:e421022de1a9e72f4aac34042f2ff690e754a70c5dca008605f19bbc6958a5fb |
| go.mod | 79f5508d77c0bfe0ab2f4e8db8fec4d14f5b5ed8 | sha256:6b77e7a2f84d45ade206c53ea93b6931bdee4410d14d01fb49529746e42c958f |
| internal/egress/target.go | 2ca9609ae640a9ae418df718d8f54de917a215aa | sha256:2a0d60d885c78396951451551f17352eea3a8d198010400596c2694788982d91 |
| internal/egress/target_test.go | 441baf5098c39c7afddbf0e6e628a333889e61e0 | sha256:65856348bfb338d504474d1b2a1b730068b6fec5ce91e21c44c2d0f819295d4a |
| internal/server/connectapi.go | 9cca1872e7eed84b74473f727588d66b3d56db1b | sha256:7393d1c913c180a6118324d46be08f4e45d021d65d73327ba789ffa367580bde |
| internal/server/connectcsrf_test.go | e9e7a5daf0a0bf72f1905076512d672a7a69f959 | sha256:16495c1b08f00d5c47593227dc2448e7730eee6cd97900c077f325b2f3ed9995 |
| internal/server/connectfetch_test.go | 5abdac46db2095aed9e81787fa006bc15cdf227f | sha256:554aee53d017d9d629f8c3b2da9501eb55eb674a41f425465fd1132ea97844d4 |
| internal/server/fetch.go | 4b3beca403f9bad9f716c6dea6502f5fd0a6c716 | sha256:bb762b773750ea4fd5bd1fe22ef5333c17d555963d9e7357af795d587843792a |
| internal/server/fetch_test.go | eb2bbf92775edc6eaa18863d762ea40c24763ab3 | sha256:534bf46bb123d267f223fe912aef58556ee4ae7bcf7d67edd237f430f3b3b65e |
| internal/server/tools.go | 721eb2aca9a3598e916eb5050ba15179202ee52f | sha256:883cb6d14f025229e35ba2b0ce338c695caa488fefbade223dbeb7df98a732ad |
| internal/setupgen/clients_conformance_test.go | 9f6a51669767b82216d928fdafc4d5dc0dede5e5 | sha256:cf682e7a5b555aaaea5f9b53b364efb6b6910c272eab691fe4924a5225d3e0c0 |
| internal/skills/data/curating-memory/SKILL.md | 2bcacd799891cded98b0b706924af9612488d59e | sha256:3b976409e656b92caac823863262e79a504689662138b3cadeff3162061e352a |
| internal/skills/data/discovering/SKILL.md | aeca5684e817edadfe74dc60c6f526711c3e23dd | sha256:53bbbb094bdce2c223a384ac5dcc36749d5a4919468ba942674e4599b7d36a47 |
| internal/surfaces/clients.go | 02fc6ea4e854e7a504ee4f62c44e1ac32e3cb9f0 | sha256:12cd6b409a8d55da3aa37dacd9b48098b8071a22f910f5f84deb9187e615723d |
| internal/surfaces/clients_test.go | c29b1fa4e733c0adca2d27d811d659830724f7d1 | sha256:044aa00dd3ee8711d7093e764fd3d4563c3a5cb2fd6dd646b83da1b3f542840d |
| internal/surfaces/toolclass.go | f16eea4cea5eb73e0efbad0c9d7f6de210a20d7e | sha256:590d217079c7a6077a383f8fb98b78192f95de8b26450fd50f37579f0602a06b |
| internal/surfacesgen/main_test.go | b43c9d1b50a9ec1d739fcf4b98a49411f16ac005 | sha256:7280002b6a9a97614bf8f63e8b7840e2ceed2e886e7d21b1ac938739b63cacdb |
| internal/telemetry/metrics.go | 9136e29b7e432b3b629f4a307323d3c066da46dc | sha256:1665b5d111bed93024b0b1ca7b64e9506249562be8a056bb7fffe0a43b0c01b2 |
| internal/telemetry/metrics_test.go | 3ffd1c3f3c540543bc7d5a654698d040f7305c08 | sha256:ba8fe53d0d7f327f460134fd96b35de9c7c22af94504ba639acf3af18b5d0f70 |
| openspec/changes/plugin-research-mod/.openspec.yaml | 59a7f7b52d421249fbb2b91b2d3bb932c883ab1e |  |
| openspec/changes/plugin-research-mod/clarify.md | d3c0a6d1034691d8f02405ff2fd8752da8175058 |  |
| openspec/changes/plugin-research-mod/design.md | 37eab16e0438f284315800f3fd447e741117e65a |  |
| openspec/changes/plugin-research-mod/explore.md | 55e21d5b40a616944aee846bef77cf9e50b9c7ed |  |
| openspec/changes/plugin-research-mod/proposal.md | 3edbbeeb9e113ba3584227dd66ec0f5941c4ebdf |  |
| openspec/changes/plugin-research-mod/specs/client-capabilities/spec.md | 21d384546cdc86b7c178ebb415578fc17ccf2f7b |  |
| openspec/changes/plugin-research-mod/specs/research-reuse/spec.md | 52e39c7dfbb829ae5273f69030cd165930a761cf |  |
| openspec/changes/plugin-research-mod/specs/source-fetch/spec.md | 105d46c94ea15ba89b51f1547845547edc5997d0 |  |
| openspec/changes/plugin-research-mod/tasks.md | sha256:506a88a58a1dec4361f680edc03291ef5955d4519b49c8c99ec1be7e072c6649 |  |
| openspec/config.yaml | 8c7f290b8aa46175e0cb7f9d9596025153018a7e | sha256:b32c787b7b9efee09950fcdc8d6f6606feaed9d14574329e506e6e892f6d2581 |
| openspec/review.json | absent |  |
| proto/engram/v1/engram.proto | f6ab8b4513db1c977e5f22bef0c894f20602e04f | sha256:fde7b49902576715181a0010f2e914906d40f65c62128719981e68ae18a846b8 |
| skill/engram/.claude-plugin/plugin.json | c074b870f8467ee5d1299b943d3b4b100ab91662 | sha256:b43f43df7fcad1b3aabccb37b37be33c0c4397ec366a7a97d0fe39034ec68c70 |
| skill/engram/hooks/hooks.json | 4586890eb98b484ecd449140ef8e4284d693e49b | sha256:bfb2476992c53e77164b45455ca6ba55e6df5925efaf56156342509650dc537a |
| skill/engram/hooks/research/notes.ts | 9f11ab4698516d6badc77e4941435955ad5b8204 | sha256:5266f6e394f1eec51c180ab0593aba1698a4f35075b7f300986f8d4495fb1df6 |
| skill/engram/hooks/research/register.test.ts | 2e6f4958c4d70fa33cf1bb003075ec80afa16fef | sha256:d989b30d6e6741b77f2fc5c55b3b9cc7cd9431885a0f405fe3c6905f008d33e6 |
| skill/engram/hooks/research/register.ts | 428a61c6369b31e3290c9b3689de4a0bc6adb420 | sha256:9056ed024779593d2177f40f48fde778f7aff5370f6bc52d17ac31b8257baea0 |
| skill/engram/hooks/research/savings.ts | 23207f6ad65ccf729c4f342cdb47e94475807bce | sha256:8762f7ea694173a4665258ea6462e92d99123d335bd0a69239192c112072ae67 |
| skill/engram/hooks/session-start-memory-recall | 1f102b467834bde1b7e46fb377b893132edf0fe2 | sha256:0ae6e6aafb296a8f445c612dd45eed0da566be87ce2f20107bc5fcad2376cb4a |
| skill/engram/hooks/tests/test_session_start_memory_recall.py | 2127e08df85043959241b3f4a48cfaf0c405b3bc | sha256:141103a5bdf4b3f842f05d94fb3d64bb776a92922c394b8e25abe79283f435a2 |
| skill/engram/skills/curating-memory/SKILL.md | 2bcacd799891cded98b0b706924af9612488d59e | sha256:3b976409e656b92caac823863262e79a504689662138b3cadeff3162061e352a |
| skill/engram/skills/discovering/SKILL.md | aeca5684e817edadfe74dc60c6f526711c3e23dd | sha256:53bbbb094bdce2c223a384ac5dcc36749d5a4919468ba942674e4599b7d36a47 |
| tools/plugin-mod/package.json | 2962931a936ffb5b02282b6cbfa07476ec1c6fda | sha256:6c6e0f7bd5c1385220f35f2a0c86383c2b94dafd3f13cd5cf8f91bf7a41ee8f7 |
| tools/plugin-mod/pnpm-lock.yaml | 7a2005a41386744a08b488787f999bdca16a5e77 | sha256:319f6d689799ee1edd8c7b676e3b3eb34cf60ef260859764193083bf75eee1a5 |
| tools/plugin-mod/pnpm-workspace.yaml | 4ac0bd0cbdd54d3d864b77ac6554d1c5769ae9c1 | sha256:0cc09a7bfd1e891f78c3f40761d88d1b24ff8366a29efb3a924f76aa17fa8c5d |
| tools/plugin-mod/test/notes.property.test.ts | 3a7f1e8871cd83ba6559eacc3a50f7382d1a1545 | sha256:55a7ecd77306e40d91d1177cf56523f0cf73d1738c65b4499d883510b60fcbcb |
| tools/plugin-mod/test/savings.property.test.ts | 662a24346c4952b090fa98884651efe6cc9e73fe | sha256:9398bcfac619ce7a362a4d5240b64aa81632ccd099cc8933f3347a53912b1a76 |
| tools/plugin-mod/tsconfig.json | 6baa72bc426a662486df8fc79ea965109828a59a | sha256:44fb2873992d1ac9919e96d8af003918cf87725c4901b83cb19e286b3044c790 |
| ui/src/lib/gen/engram/v1/engram_pb.ts | a1e0d88d1c56e04035b0efd5db2a3ab479e83ede | sha256:e421022de1a9e72f4aac34042f2ff690e754a70c5dca008605f19bbc6958a5fb |

## Plan review (2026-12-23)

Verdict approve at head 977eb9eb9149c2271460474388189cba5e03d274.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
