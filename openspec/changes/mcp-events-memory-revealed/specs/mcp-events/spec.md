# Spec Delta

## Purpose

The MCP Events extension on engram: the event types the server offers, how a client polls them,
what an occurrence carries, how the cursor behaves, and which caller sees which occurrence.

## ADDED Requirements

### Requirement: events/list offers one poll-only event type

An `events/list` result SHALL hold exactly one entry, `memory.revealed`, and no `nextCursor`.
The entry SHALL carry `delivery` equal to `["poll"]`, an `inputSchema` and a `payloadSchema`. The `inputSchema` SHALL
accept two optional arguments: `scope` (a string) and `tags` (an array of strings).

#### Scenario: The list names memory.revealed

- **WHEN** a 2026-07-28 client calls `events/list` with Events enabled
- **THEN** the result has one entry whose `name` is `memory.revealed` and whose `delivery` is `["poll"]`, and the result has no `nextCursor`

### Requirement: A null cursor starts from now

An `events/poll` for `memory.revealed` with `cursor` null SHALL return no events, a non-null
cursor for the current instant, `truncated` false and `hasMore` false. It SHALL ignore `maxAgeMs`.
A record revealed in the same whole second as the null poll counts as already seen, and a later
poll with the returned cursor SHALL NOT report it.

#### Scenario: First poll returns no events

- **GIVEN** the caller owns a record whose `not_before` passed one hour ago
- **WHEN** the caller polls `memory.revealed` with `cursor` null and `maxAgeMs` 86400000
- **THEN** the result has an empty `events` array, a non-null `cursor`, `truncated` false and `hasMore` false

#### Scenario: A reveal in the null poll's own second is not reported later

- **GIVEN** the clock reads 12:00:00.500 and the caller owns a record with `not_before` 12:00:00 and another with `not_before` 12:00:01
- **WHEN** the caller polls with `cursor` null and then, at 12:00:02, polls with the returned cursor
- **THEN** the second poll holds an occurrence for the 12:00:01 record and none for the 12:00:00 record

### Requirement: A poll returns each reveal after the cursor in reveal order

An `events/poll` SHALL return one occurrence for each readable record whose `not_before` is after
the cursor position and at or before the poll instant. Occurrences SHALL be in ascending
`not_before` order, ties broken by record id. A record without `not_before` SHALL never appear.

#### Scenario: A reminder comes due between polls

- **GIVEN** a caller polled and holds cursor C, then stored a record with `schedule_memory` and `not_before` two seconds later
- **WHEN** the caller polls with cursor C three seconds after the store
- **THEN** the result holds one `memory.revealed` occurrence for that record

#### Scenario: A pending record is not yet an event

- **GIVEN** the caller holds cursor C and owns a record whose `not_before` is one hour after the poll instant
- **WHEN** the caller polls with cursor C
- **THEN** the result holds no occurrence for that record, and a later poll after `not_before` returns it

#### Scenario: Two reveals in one second keep a stable order

- **GIVEN** two readable records share the same `not_before` second, both after cursor C
- **WHEN** the caller polls with cursor C
- **THEN** both occurrences appear, ordered by record id, and a repeat poll with the returned cursor returns neither

#### Scenario: A page cut inside one second keeps the id order

- **GIVEN** three readable records share the same `not_before` second after cursor C
- **WHEN** the caller polls with `maxEvents` 2 and then polls with the returned cursor
- **THEN** the first result holds the two lowest record ids in id order, and the second result holds the highest

#### Scenario: A record with no window never appears

- **GIVEN** the caller stores a record with `store_memory` after cursor C
- **WHEN** the caller polls with cursor C
- **THEN** the result holds no occurrence for that record

### Requirement: An occurrence carries a minimal payload and no content

Each occurrence SHALL carry `name` `memory.revealed` and `timestamp` equal to `not_before` in
RFC 3339. Its `eventId` SHALL be the record id, `@`, then the `not_before` epoch seconds. Its
`data` SHALL carry `id`, `short_id`, `scope`, `category` and `not_before`. If the record has a
summary, `data` SHALL also carry `summary`. `data` SHALL never carry `content`, `owner` or `actor`.

#### Scenario: Payload fields of a revealed record

- **GIVEN** the caller owns a record with a summary and `not_before` 2026-12-01T09:00:00Z
- **WHEN** a poll returns its occurrence
- **THEN** `timestamp` is `2026-12-01T09:00:00Z` and `eventId` ends in `@1796115600`
- **AND** `data` has `id`, `short_id`, `scope`, `category`, `not_before` and `summary`
- **AND** `data` has no `content`, `owner` or `actor`

#### Scenario: Rescheduling makes a new event

- **GIVEN** a poll returned an occurrence for a record, which the owner then supersedes with a new scheduled record that has a later `not_before`
- **WHEN** a later poll passes the new `not_before`
- **THEN** the occurrence for the new record carries a different `eventId` from the first one

### Requirement: A poll applies the recall read rules at poll time

Each `events/poll` SHALL check the caller anew. An occurrence SHALL appear only for a record the
caller can read through `search_memory` at the poll instant. This covers owner isolation, the
shared read grant for authenticated callers, and the recall gate.

#### Scenario: Another caller's private record never appears

- **GIVEN** caller A owns a private record whose `not_before` passes after caller B's cursor
- **WHEN** caller B polls
- **THEN** the result holds no occurrence for that record

#### Scenario: Another caller's shared record appears to an authenticated caller

- **GIVEN** caller A owns a `shared` record whose `not_before` passes after authenticated caller B's cursor
- **WHEN** caller B polls
- **THEN** the result holds an occurrence for that record

#### Scenario: An anonymous caller does not see shared records of others

- **GIVEN** authentication is disabled and a record with a non-empty `owner` is `shared` and revealed after the cursor
- **WHEN** an anonymous caller polls
- **THEN** the result holds no occurrence for that record

#### Scenario: An archived record is not an event

- **GIVEN** the caller's record is revealed after cursor C and then archived before the poll
- **WHEN** the caller polls with cursor C
- **THEN** the result holds no occurrence for that record

#### Scenario: A superseded record is not an event

- **GIVEN** the caller's record is revealed after cursor C and then superseded before the poll
- **WHEN** the caller polls with cursor C
- **THEN** the result holds no occurrence for that record

#### Scenario: An expired record is not an event

- **GIVEN** the caller's record has `not_before` after cursor C and `not_after` before the poll instant
- **WHEN** the caller polls with cursor C
- **THEN** the result holds no occurrence for that record

### Requirement: Arguments narrow the occurrences

With `scope` set, a poll SHALL return only records in that scope. Without `scope`, it SHALL span
every scope the caller can read. With `tags` set, a poll SHALL return only records that carry
every listed tag.

#### Scenario: Scope filter

- **GIVEN** records of the caller in scopes S1 and S2 are revealed after cursor C
- **WHEN** the caller polls with `arguments` `{"scope": "S1"}`
- **THEN** every occurrence has `data.scope` equal to S1

#### Scenario: Tags filter uses AND

- **GIVEN** revealed records after cursor C carry tags `[a]` and `[a, b]`
- **WHEN** the caller polls with `arguments` `{"tags": ["a", "b"]}`
- **THEN** only the record with tags `[a, b]` appears

### Requirement: maxEvents bounds a page and hasMore drains the rest

`maxEvents` SHALL default to 50 and SHALL accept 1 to 1000. A value outside that range SHALL get
code `-32602` and `field=maxEvents hint=out_of_range`. If more occurrences are due than the
bound, the result SHALL hold the first `maxEvents` occurrences and `hasMore` true. Its cursor SHALL
point after the last returned occurrence. `nextPollMs` SHALL equal `ENGRAM_MCP_EVENTS_POLL_INTERVAL` in milliseconds.

#### Scenario: A backlog drains across polls

- **GIVEN** five records are revealed after cursor C
- **WHEN** the caller polls with `maxEvents` 2 and follows each returned cursor until `hasMore` is false
- **THEN** the polls return all five occurrences once each, in order, across three results

#### Scenario: nextPollMs follows the setting

- **WHEN** `ENGRAM_MCP_EVENTS_POLL_INTERVAL` is `2m` and a caller polls
- **THEN** the result's `nextPollMs` is 120000

#### Scenario: maxEvents above the maximum is rejected

- **WHEN** a caller polls with `maxEvents` 1001
- **THEN** the response is a JSON-RPC error with code `-32602` and a message that names `field=maxEvents hint=out_of_range`

#### Scenario: maxEvents below the minimum is rejected

- **WHEN** a caller polls with `maxEvents` 0 or -1
- **THEN** the response is a JSON-RPC error with code `-32602` and a message that names `field=maxEvents hint=out_of_range`

#### Scenario: maxEvents defaults to 50

- **GIVEN** 60 records are revealed after cursor C
- **WHEN** the caller polls with cursor C and no `maxEvents`
- **THEN** the result holds 50 occurrences and `hasMore` true

### Requirement: maxAgeMs caps replay and reports a gap

The floor is the poll instant minus `maxAgeMs`, rounded down to a whole second. If `maxAgeMs` is
set and the cursor second is older than the floor, the poll SHALL start from the floor and SHALL
set `truncated` true. Otherwise `truncated` SHALL be false. `maxAgeMs` SHALL be a positive
integer, and any other value SHALL get code `-32602` and `field=maxAgeMs hint=out_of_range`.

#### Scenario: An old cursor is truncated

- **GIVEN** the caller holds a cursor from two days ago
- **WHEN** the caller polls with `maxAgeMs` 3600000
- **THEN** the result has `truncated` true and holds only reveals from the last hour

#### Scenario: A cursor at the floor is not truncated

- **GIVEN** the clock reads a whole second T and the caller holds a cursor at T minus one hour
- **WHEN** the caller polls with `maxAgeMs` 3600000
- **THEN** the result has `truncated` false and holds a reveal at T minus one hour plus one second

#### Scenario: A cursor one second before the floor is truncated

- **GIVEN** the clock reads a whole second T and the caller holds a cursor at T minus one hour minus one second
- **WHEN** the caller polls with `maxAgeMs` 3600000
- **THEN** the result has `truncated` true and holds no reveal from before T minus one hour

### Requirement: Invalid poll requests are rejected without partial results

A poll SHALL reject a malformed cursor with code `-32602` and `field=cursor hint=format`. A cursor
is malformed unless `events/poll` produced it. This includes an empty object, a JSON null, a
non-integer position, a `list_memory` cursor and a seen set over 1000 ids. It SHALL
reject an unknown event `name` with code `-32023` and `field=name hint=enum`. It SHALL reject
arguments that do not match the `inputSchema` with code `-32602` and the failing argument in
`field=`.

#### Scenario: Malformed cursor

- **WHEN** a caller polls `memory.revealed` with `cursor` `not-a-cursor`
- **THEN** the response is a JSON-RPC error with code `-32602` and a message that names `field=cursor hint=format`

#### Scenario: A cursor from another verb

- **WHEN** a caller polls with a `next_cursor` from `list_memory`, or with the base64 of `{}` or of `null`
- **THEN** the response is a JSON-RPC error with code `-32602` and a message that names `field=cursor hint=format`

#### Scenario: Unknown event name

- **WHEN** a caller polls with `name` `memory.stored`
- **THEN** the response is a JSON-RPC error with code `-32023` and a message that names `field=name hint=enum`

#### Scenario: Wrong argument type

- **WHEN** a caller polls with `arguments` `{"tags": "a"}`
- **THEN** the response is a JSON-RPC error with code `-32602` and a message that names `field=tags`

### Requirement: Polling never writes

No `events/list` or `events/poll` call SHALL create, change or delete a stored record or any field
of one, `access_count` included. The server SHALL keep no state per subscription or per client
between polls.

#### Scenario: Records are unchanged by any poll sequence

- **GIVEN** a store holds records in every derived state (archived, superseded, expired, scheduled, active), owned by the caller and by another caller
- **WHEN** a caller runs any sequence of `events/list` and `events/poll` calls
- **THEN** every stored record's payload is byte-identical to its payload before the sequence
