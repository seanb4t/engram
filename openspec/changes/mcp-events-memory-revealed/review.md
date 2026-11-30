---
verdict: approve
phase: plan
reviewed_at: 2026-11-30T18:21:28+00:00
head: c40a158a47f11c3b8df492964fed4a2fae45edcb
round: 2
next_id: 19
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
| open the issue for events, then propose a change for it (the events part of the goal) | goal | events/list offers one poll-only event type; A null cursor starts from now; A poll returns each reveal after the cursor in reveal order; An occurrence carries a minimal payload and no content; A poll applies the recall read rules at poll time; Arguments narrow the occurrences; maxEvents bounds a page and hasMore drains the rest; maxAgeMs caps replay and reports a gap; Invalid poll requests are rejected without partial results; Polling never writes; The Events extension follows the operator setting on the 2026-07-28 generation; A legacy session never offers the Events extension; A disabled Events extension answers method not found |
| The MCP server offers the Events extension on protocol 2026-07-28 and later, in poll mode only. It advertises `io.modelcontextprotocol/events` with an empty settings object (no `listChanged`). | what-changes | The Events extension follows the operator setting on the 2026-07-28 generation; A legacy session never offers the Events extension; events/list offers one poll-only event type |
| `events/list` returns one event type, `memory.revealed`, with `delivery: ["poll"]`, an `inputSchema` for its arguments and a `payloadSchema` for its data. | what-changes | events/list offers one poll-only event type |
| `events/poll` returns a `memory.revealed` occurrence for each record whose `not_before` passed after the cursor position, that the caller can read, and that recall shows at poll time. | what-changes | A null cursor starts from now; A poll returns each reveal after the cursor in reveal order; A poll applies the recall read rules at poll time; Arguments narrow the occurrences; maxEvents bounds a page and hasMore drains the rest; maxAgeMs caps replay and reports a gap |
| The cursor is an opaque position derived from stored `not_before` values. The server keeps no subscription or cursor state, and each poll re-checks the caller with the recall read rules. | what-changes | A null cursor starts from now; A poll returns each reveal after the cursor in reveal order; Invalid poll requests are rejected without partial results; Polling never writes; A poll applies the recall read rules at poll time |
| An occurrence carries a minimal payload: the record's id, short id, scope, category, summary and `not_before`. It never carries `content`. The agent fetches the record with `get_memory`. | what-changes | An occurrence carries a minimal payload and no content |
| The extension is off by default. A new `ENGRAM_MCP_EVENTS` setting turns it on, and `ENGRAM_MCP_EVENTS_POLL_INTERVAL` sets the recommended `nextPollMs`. | what-changes | The Events extension follows the operator setting on the 2026-07-28 generation; A disabled Events extension answers method not found; maxEvents bounds a page and hasMore drains the rest |
| Legacy protocol sessions do not see the extension and get `-32601` for any `events/*` request. | what-changes | A legacy session never offers the Events extension |
| Implementation waits on go-sdk support for the Events extension. The design records an alternative path that uses go-sdk's existing extension points, for a user who wants to start earlier. | what-changes | none |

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
| 1 | plan | pass | b1013d063fab50b05a7ff7cef9bb498d35839a25 | 15ce2d2fc09eade8f8e4332adde6c3b9748baec5c401c805e739507f490e28b6 | db6003bed5b6 | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | c40a158a47f11c3b8df492964fed4a2fae45edcb | 483f0b9e1b2b7760d6d2d1a58861a5661d658cd378b1228411e5e79ddf0abb02 | 7e6bfc873020 | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"Implementation waits on go-sdk support for the Events extension."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | The What Changes item on waiting for go-sdk has no requirement. It is a delivery constraint that D1 and tasks 1.1 and 1.2 carry, and Impact already states it. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-events/spec.md","Requirement: maxAgeMs caps replay and reports a gap"],"The floor is the poll instant minus `maxAgeMs`."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  | severity? should-fix 0.69 | pap-2: The Requirement map assigns the maxAgeMs requirement to D4. D4 says nothing about maxAgeMs, the floor, how the floor relates to the Seen set, or truncated, so no decision produces this requirement.; ped-8: The only maxAgeMs test uses a two-day cursor against a one-hour window, mid-range; neither side of the 'older than the floor' comparison is tested. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-events/spec.md","Requirement: An occurrence carries a minimal payload and no content"],"Its `eventId` SHALL be the record id, `@`, then the `not_before` epoch seconds."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  | severity? should-fix 0.63 | The Requirement map assigns the payload requirement to D3. D3 defines only which records the read returns, not timestamp, eventId or the data fields, so no decision produces the occurrence shape. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-events/spec.md","Requirement: A poll returns each reveal after the cursor in reveal order"],"`not_before` order, ties broken by record id."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  | severity? should-fix 0.68 | D3 sorts ties by id in Go after a limited Qdrant order_by read. Qdrant returns ties in an arbitrary order, so a maxEvents cut inside one second can emit a higher id before a lower one, and that breaks the id tie order across pages. |
| R-5 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-events/spec.md","Scenario: nextPollMs follows the setting"],"the result's `nextPollMs` is 120000"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | The nextPollMs scenario is covered only by the TestModelEventsPoll state machine, whose model has no setting and no nextPollMs check. |
| R-6 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/mcp-events/spec.md","Scenario: maxEvents above the maximum is rejected"],"the response is a JSON-RPC error with code `-32602` and a message that names `field=maxEvents hint=out_of_range`"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | The maxEvents 1001 rejection scenario is covered only by TestModelEventsPoll; the D7 model has no invalid-poll operation, and task 5.5 covers another requirement. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: Cursor is `listCursor` over `not_before`"],"already enforces (`MaxRecallLimit`) caps one second's backlog at 1000 ids."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  | severity? blocker 0.74 | pap-5: D4 says decodeCursor enforces the MaxRecallLimit bound on Seen. It does not: decodeCursor only base64-decodes and unmarshals. The bound is checked by each caller (List, ListScheduled, scrollOrderedPage).; ped-6: D4 says decodeCursor bounds Seen at MaxRecallLimit, but the bound lives in the List callers; decodeCursor accepted a cursor with 1001 Seen ids in the probe. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: Cursor is `listCursor` over `not_before`"],"A malformed cursor fails"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | D4 relies on decodeCursor to reject a malformed cursor. decodeCursor accepts any JSON whose c is a string, including {} and a list_memory cursor that carries an RFC 3339 created_at. A non-second C then passes, where the requirement asks for field=cursor hint=format. |
| R-9 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: The store is the event log"],"the read envelope and recall gate that `search_memory` uses, built by the same store helper,"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | D3 and task 4.1 say one store helper builds the recall gate. Only the envelope has a helper (ownerScopeFilter). Store.Search appends the window, superseded_by and archived_at conditions inline, so a reveal read built as cited would copy them, and the copy can drift from recall (I2). |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["tasks.md","2. Settings"],"Add `TestMCPEvents` with one subtest for the defaults, one for each bound and one for a bad duration."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | Task 2.1 plans one subtest per bound of the 1s to 1h interval, which cannot test both sides of each bound. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/mcp-events/spec.md","Scenario: A backlog drains across polls"],"the polls return all five occurrences once each, in order, across three results"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | The D7 property only checks that the concatenated occurrences equal the model list once each; a server that returns one event per page, or sets hasMore false early, passes it. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/mcp-events/spec.md","Scenario: A reminder comes due between polls"],"the caller polls with cursor C three seconds after the store"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | The D7 model has no operation that advances the clock, so with the fixed WithClock the tests used, no record can come due between two polls. |
| R-13 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-events/spec.md","Requirement: Invalid poll requests are rejected without partial results"],"A poll SHALL reject a malformed cursor with code `-32602` and `field=cursor hint=format`."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  | severity? blocker 0.63 | D4 makes decodeCursor the malformed-cursor gate, but decodeCursor accepts any JSON object: e30, null, a non-integer C and a list_memory cursor all decode without error. |
| R-14 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/mcp-events/spec.md","Requirement: maxEvents bounds a page and hasMore drains the rest"],"`maxEvents` SHALL default to 50 and SHALL accept 1 to 1000."] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | The maxEvents range and default are planned in task 5.2, but no task tests 0, 1, 1000, a negative value or the absent default of 50. |
| R-15 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/mcp-events/spec.md","Requirement: A poll returns each reveal after the cursor in reveal order"],"An `events/poll` SHALL return one occurrence for each readable record whose `not_before` is after"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | D3 reads not_before >= cursor second, and a null cursor carries an empty Seen, so a record revealed in the null poll's own second is reported by the next poll although it is not after the cursor. No test pins that equality. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D3: The store is the event log"],"the read envelope and recall gate that `search_memory` uses, built by the same store helper"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | D3 and task 4.1 say a shared store helper builds the recall gate, but none exists. The gate is inlined in Search, List and others, so the new reveal read adds another copy. |
| R-17 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: Cursor is `listCursor` over `not_before`"],"`encodeCursor(listCursor{C: <not_before second>, Seen: <ids returned at C>})`"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  |  | D4 reuses listCursor as if it fits not_before, but its C is an RFC3339 created_at string and its helpers are unexported in internal/store. The events handler sits in internal/server. The design names neither the encoding change nor an exported wrapper. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D6: Settings"],"\| `ENGRAM_MCP_EVENTS` \| `false` \| boolean \| `config.mcp.events.enabled` \|"] | fixed | c40a158a47f11c3b8df492964fed4a2fae45edcb | 1 |  | severity? should-fix 0.67 | D6 names Helm values under config.mcp.events. The chart has no config root, and every setting lives under memory.* (memory.mcpPath and the rest). The Reuse section says the env goes in memory-mcp.yaml, but env is built in _helpers.tpl engram.containerEnv. |
