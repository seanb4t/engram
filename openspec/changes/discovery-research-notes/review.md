---
verdict: changes-requested
phase: plan
reviewed_at: 2026-12-03T15:26:29+00:00
head: 5151826d86127706f2f12356d42bfbe97a0642d9
round: 2
next_id: 22
lenses:
  spec-lint: blocked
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
| Discovery holds research: a distilled note of what an external source says | goal | A discovery kind is map, fact, source or negative; A research note has a smaller content cap; The server marks external origin; External origin never reverts; A research note goes to the user tier or one repository; A lookup by exact URL spans the caller's discovery scopes; store_discovery supersedes with history; A record with external origin never becomes a rule |
| with the search terms that led to it | goal | Queries are part of the embedded text; Queries and providers are bounded lists; An agent appends a later query explicitly |
| A negative result expires after hours or days. | goal | A negative note carries its queries and providers; A discovery can carry an expiry; A negative note expires under the operator ceiling; An expired discovery leaves recall |
| Two new discovery kinds beside `map` and `fact`. A `source` note is the distilled text of what one external source says. A `negative` note records a search that found nothing. | what-changes | A discovery kind is map, fact, source or negative; Every lane applies the same discovery rules |
| A new `queries` field holds the search terms and the question that led to the note. The server embeds `queries` with `content` and `tags`. An agent appends a later query that found the note with an explicit `update_memory` call. The server never appends on its own. | what-changes | Queries are part of the embedded text; Queries and providers are bounded lists; An agent appends a later query explicitly; Every lane applies the same discovery rules |
| A new server-set `origin` key. The server writes `external` on a `source` note, on a `negative` note and on any record that carries a `url` citation. The mark never goes away, and a record with external origin can never become a rule. | what-changes | The server marks external origin; External origin never reverts; A record with external origin never becomes a rule |
| `store_discovery` accepts an optional `not_after`. A `negative` note must carry one, under a ceiling that the operator sets. `search_discovery` gains the recall-gate window check that it lacks today, so an expired discovery leaves recall. | what-changes | A discovery can carry an expiry; A negative note expires under the operator ceiling; An expired discovery leaves recall; Every lane applies the same discovery rules |
| A `negative` note needs no citation. It must carry its `queries` and a new `providers` field that names the search providers that it tried. | what-changes | A discovery kind is map, fact, source or negative; A negative note carries its queries and providers; Queries and providers are bounded lists |
| `search_discovery` gains a `url` argument. A lookup by exact URL finds every `url`-cited discovery that the caller can read, across all of their discovery scopes. | what-changes | A lookup by exact URL spans the caller's discovery scopes; Every lane applies the same discovery rules |
| `store_discovery` gains `supersedes`, so a changed source keeps its history. `supersede_memory` stops taking a discovery target, because its correcting record has no `kind`. | what-changes | store_discovery supersedes with history; supersede_memory does not take a discovery target |
| A `source` or `negative` note has a smaller content cap than a `map` or `fact`. The note is the distilled text, never the page. | what-changes | A research note has a smaller content cap |
| A `source` or `negative` note goes to the user-tier discovery scope or to one repository's discovery scope. The skill tells the agent to choose by who can read the source. | what-changes | A research note goes to the user tier or one repository |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-19 | spec-lint | blocker | in-change | spec_check.py: covers tasks.md 6.2 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", which is no requirement of the change | review > spec-check — "covers tasks.md 6.2 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", " | fix the artifact so that the rule covers passes |  |  | unmet-requirement |
| R-20 | spec-lint | blocker | in-change | spec_check.py: covers tasks.md 6.3 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", which is no requirement of the change | review > spec-check — "covers tasks.md 6.3 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", " | fix the artifact so that the rule covers passes |  |  | unmet-requirement |
| R-21 | spec-lint | blocker | in-change | spec_check.py: untasked tasks.md "Every lane applies the same discovery rules" no task covers the requirement | review > spec-check — "untasked tasks.md "Every lane applies the same discovery rules" no task covers the requirement" | fix the artifact so that the rule untasked passes |  |  | unmet-requirement |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | eef426f14360e95801b63cae4bf6910576cd6862 | 4f3838f882c5ba76c7364a56be7ba4d6d886ef18012fc14b113c978b05f1abb1 | 310eef2e4f1f | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | 5151826d86127706f2f12356d42bfbe97a0642d9 | 9b838da2b3173999f8b6cc51ad52e3435601483818fde930380f8f90a622a493 | 0ef440f70136 | changes-requested | 3 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/discovery-memory/spec.md","Scenario: A query is appended"],"**WHEN** the caller calls `update_memory` with `add_queries` `[\\"b\\", \\"a\\"]`"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.61 | The MCP update_memory closure requires content, so an update_memory call with add_queries alone fails before D3's merge runs; D3 does not relax that check. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/discovery-memory/spec.md","Requirement: External origin never reverts"],"The operations are `store_discovery`, `update_memory`, `supersede_memory`, `archive_memory`,"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.78 | store_discovery with id rebuilds the record from its arguments, so D4's externalOrigin(kind, citations) drops origin when a source note is replaced in place by a map or fact without a url citation; no decision keeps the stored mark, and the D17 model omits this operation. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["path","proto/engram/v1/engram.proto",315] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | StoreDiscoveryRequest keeps protovalidate citations min_items 1, so the Connect lane and the CLI refuse a negative note with no citation; task 7.1 widens only the kind rule. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D13: Payload keys and the migration step"],"One registered step, v1 to v2, stamps `origin` `external` on each legacy"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? blocker 0.85 | D13's v1 to v2 step adds origin only to url-cited records, but Store.Migrate runs CheckAdditive on every backlog record and requires each declared key to be added or present, so a record without a url citation fails the check and the whole engram migrate call is refused. |
| R-5 | 1 | 1 | should-fix | in-change | next-change | ["artifact",["proposal.md","Impact"],"rule, `external-origin-never-rule`, joins the catalog."] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? blocker 0.85 | The proposal names one new declared rule, but every new conditional_required, mutually_exclusive and not_applicable rejection of D3, D5, D7, D8 and D9 must go through conditionalErrf with a declared surfaces rule, or TestNoUnregisteredConditionalRejection fails the full gate of task 9.2. |
| R-6 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: supersede_memory does not take a discovery target"],"and SHALL name each discovery target. The rejection SHALL"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | supersede_memory SHALL name each discovery target, but task 5.3 plans one test with one target, so a rejection naming only the first discovery passes. |
| R-7 | 1 | 1 | should-fix | in-change | unmet-requirement | ["path","internal/server/tools.go",2410] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | update_memory checks replacement content against the general content cap, so a source or negative note can be grown to 64 KiB after store; no task applies the note cap there. |
| R-8 | 1 | 1 | should-fix | in-change | unmet-requirement | ["path","internal/server/tools.go",1824] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | store_discovery with id replaces a record with a fresh payload and carries only the short_id, so replacing a source note by id with a map of file citations drops origin; task 5.6's model omits replace-by-id. |
| R-9 | 1 | 1 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","D13: Payload keys and the migration step"],"It declares itself reversible, because removing the key"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | scope? in-change 0.76; severity? blocker 0.91 | engram migrate revert to v1 applies the v2 inverse to every v2 record, and every new write is stamped v2, so it strips an inherited origin that kind and citations cannot re-derive, breaking I1 and I2. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: Queries and providers are bounded lists"],"`providers` SHALL hold at most"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | The list-cap tests check only 33 queries, a 513-byte query and an empty provider; the at-cap sides, the provider caps and an empty query are untested, and the fuzz oracle passes a validator that rejects everything. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: A research note has a smaller content cap"],"- **WHEN** the caller stores a `map` discovery with 20000 bytes of content"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | The note cap is tested only one past the limit (8193) and the map side at a mid-range 20000; no test stores a note at exactly the cap, so an off-by-one >= check passes. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: A discovery can carry an expiry"],"and a value not in the future SHALL fail with"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | The ordering rule for not_after is tested only one minute in the past; not_after equal to the store instant, the equality edge of 'not in the future', is untested. |
| R-13 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D3: An explicit append through `update_memory`"],"A merge past 32 entries fails with"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | D3 checks add_queries only for the merged count; no task rejects an empty or over-512-byte entry on the update path, so the per-entry bounds hold only at store time. |
| R-14 | 1 | 1 | should-fix | in-change | false-test | ["path","internal/server/tools.go",2455] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | update_memory re-embeds a content or tags change with EmbedText(content, tags); no task tests that this re-embed keeps the record's queries, so a caller passing nil silently drops them from the vector. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["tasks.md","1. Blocker and measurements before the build"],"Wait for the sibling change `user-scope-tier` (#1077) to merge"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.69 | The sibling change user-scope-tier has already merged at head and defines discovery:user, yet task 1.1 waits for it and D11 leaves the scope name to be recorded later. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D6: The recall gate covers discoveries"],"If the sibling change `mcp-events-memory-revealed` lands first with its extracted"] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.69 | D6 makes recallGateConditions conditional on a sibling change, but the helper already exists at head, and SearchDiscoveryReranked already reads through SearchDiscovery, so the gate belongs in SearchDiscovery alone. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"its promotion, and the skill tells the agent to treat a note as data."] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.64 | The prompt-injection risk relies on the skill telling the agent to treat a note as data, but task 8.1 does not add that step to the discovering skill. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"The skill tells the agent to store the canonical URL. Normalization can come later."] | fixed | 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.87 | The exact-URL risk relies on the skill telling the agent to store the canonical URL, but no task adds that guidance. |
| R-19 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"covers tasks.md 6.2 Covers: names \\"Every lane applies the same discovery rules, A read marks external content as data\\", which is no requirement of the change"] | fixed | 270a5cfe6c66718f716289cba4f9e993d9be47a3 | 2 |  |  | spec_check.py: covers tasks.md 6.2 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", which is no requirement of the change |
| R-20 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"covers tasks.md 6.3 Covers: names \\"Every lane applies the same discovery rules, A read marks external content as data\\", which is no requirement of the change"] | fixed | 270a5cfe6c66718f716289cba4f9e993d9be47a3 | 2 |  |  | spec_check.py: covers tasks.md 6.3 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", which is no requirement of the change |
| R-21 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"untasked tasks.md \\"Every lane applies the same discovery rules\\" no task covers the requirement"] | fixed | 270a5cfe6c66718f716289cba4f9e993d9be47a3 | 2 |  |  | spec_check.py: untasked tasks.md "Every lane applies the same discovery rules" no task covers the requirement |
