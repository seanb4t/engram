# Spec Delta

## Purpose

How a discovery is written, checked, expired, looked up and corrected on each lane. This covers
the research kinds, the `queries`, `providers` and `origin` fields, and the scope of a research
note.

## ADDED Requirements

### Requirement: A discovery kind is map, fact, source or negative

`store_discovery` SHALL accept `kind` equal to `map`, `fact`, `source` or `negative`, and reject
any other value with `field=kind hint=enum`. A `map`, `fact` or `source` discovery SHALL carry at
least one citation. A `negative` discovery SHALL need no citation.

#### Scenario: A source note is stored

- **WHEN** the caller stores a discovery with `kind` `source`, one `url` citation and a scope that the scope rule allows
- **THEN** the call returns an `id` and a `short_id`, and `get_memory` returns the record with `kind` `source`

#### Scenario: An unknown kind is rejected

- **WHEN** the caller stores a discovery with `kind` `page`
- **THEN** the call fails with `field=kind hint=enum` and nothing is stored

#### Scenario: A source note without a citation is rejected

- **WHEN** the caller stores a `source` discovery with no citations
- **THEN** the call fails with `field=citations hint=required`

#### Scenario: A negative note without a citation is stored

- **WHEN** the caller stores a `negative` discovery with no citations, with `queries`, `providers` and a valid `not_after`
- **THEN** the call returns an `id`

### Requirement: A negative note carries its queries and providers

A `negative` discovery SHALL carry at least one entry in `queries` and at least one entry in
`providers`. A missing list SHALL fail with `hint=conditional_required` on that field.
`providers` SHALL be accepted only on a `negative` discovery.

#### Scenario: A negative note without queries is rejected

- **WHEN** the caller stores a `negative` discovery with `providers` and no `queries`
- **THEN** the call fails with `field=queries hint=conditional_required`

#### Scenario: A negative note without providers is rejected

- **WHEN** the caller stores a `negative` discovery with `queries` and no `providers`
- **THEN** the call fails with `field=providers hint=conditional_required`

#### Scenario: Providers on another kind are rejected

- **WHEN** the caller stores a `fact` discovery with `providers`
- **THEN** the call fails with `field=providers hint=not_applicable`

### Requirement: Queries and providers are bounded lists

`queries` SHALL hold at most 32 entries of at most 512 bytes each. `providers` SHALL hold at most
16 entries of at most 128 bytes each. An empty entry SHALL fail with `hint=format`. Too many
entries SHALL fail with `hint=too_many`, and a long entry SHALL fail with `hint=too_long`.

#### Scenario: Too many queries

- **WHEN** the caller stores a discovery with 33 `queries`
- **THEN** the call fails with `field=queries hint=too_many`

#### Scenario: A long query

- **WHEN** the caller stores a discovery with one query of 513 bytes
- **THEN** the call fails with `field=queries hint=too_long`

#### Scenario: An empty provider

- **WHEN** the caller stores a `negative` discovery whose `providers` holds an empty string
- **THEN** the call fails with `field=providers hint=format`

### Requirement: Queries are part of the embedded text

The server SHALL embed a discovery's `queries` together with its `content` and `tags`. A record
with empty `queries` SHALL embed to the same text as before this change, so no reindex is needed.

#### Scenario: A query term finds the note

- **GIVEN** the caller stored a `source` note whose `queries` holds a phrase that its `content` does not contain
- **WHEN** the caller runs `search_discovery` with that phrase
- **THEN** the note is among the results

#### Scenario: A record without queries embeds as before

- **WHEN** the caller stores a discovery with no `queries`
- **THEN** the text sent to the embedder is the same text that the release before this change sent for the same content and tags

### Requirement: An agent appends a later query explicitly

`update_memory` SHALL accept `add_queries` on a discovery the caller owns. The server SHALL
append each entry not already present, keep the existing order and re-embed the record. It SHALL
never append a query on its own, and a search SHALL never write.

#### Scenario: A query is appended

- **GIVEN** the caller owns a `source` note with `queries` `["a"]`
- **WHEN** the caller calls `update_memory` with `add_queries` `["b", "a"]`
- **THEN** the note's `queries` is `["a", "b"]`

#### Scenario: A search leaves queries unchanged

- **GIVEN** the caller owns a `source` note
- **WHEN** the caller runs `search_discovery` with a query that returns the note
- **THEN** the note's `queries` and its vector are unchanged

#### Scenario: add_queries on a curated record is rejected

- **WHEN** the caller calls `update_memory` with `add_queries` on a `decision` record that it owns
- **THEN** the call fails with `field=add_queries hint=not_applicable`

#### Scenario: add_queries past the cap is rejected

- **GIVEN** the caller owns a note with 32 `queries`
- **WHEN** the caller calls `update_memory` with one new entry in `add_queries`
- **THEN** the call fails with `field=add_queries hint=too_many` and the note is unchanged

#### Scenario: add_queries on a record of another owner

- **WHEN** the caller calls `update_memory` with `add_queries` on a `shared` discovery that another caller owns
- **THEN** the call fails as not found and never echoes the record's UUID

### Requirement: The server marks external origin

The server SHALL set `origin` to `external` on a `source` or `negative` discovery and on any
record with a `url` citation. No lane SHALL accept `origin` from a client. When any record that
a correcting record supersedes has `external`, the correcting record SHALL take it.

#### Scenario: A source note is external

- **WHEN** the caller stores a `source` discovery
- **THEN** `get_memory` returns the record with `origin` `external`

#### Scenario: A url citation makes a fact external

- **WHEN** the caller stores a `fact` discovery with one `file` citation and one `url` citation
- **THEN** the record has `origin` `external`

#### Scenario: A map with file citations has no origin

- **WHEN** the caller stores a `map` discovery whose citations are all of kind `file`
- **THEN** the record has no `origin`

#### Scenario: A client-sent origin is ignored

- **WHEN** a Connect client sends a `StoreDiscovery` request with an unknown field named `origin`
- **THEN** the server derives `origin` from the kind and the citations alone

### Requirement: External origin never reverts

The operations are `store_discovery`, `update_memory`, `supersede_memory`, `archive_memory`,
`restore_memory` and `set_visibility`. After any sequence of them, a record with `origin`
`external` SHALL keep it. Each record that supersedes it SHALL have it too.

#### Scenario: Update keeps the mark

- **GIVEN** the caller owns a `source` note with `origin` `external`
- **WHEN** the caller replaces its content and tags with `update_memory`
- **THEN** the record still has `origin` `external`

#### Scenario: Supersession carries the mark

- **GIVEN** the caller owns a `source` note with `origin` `external`
- **WHEN** the caller supersedes it with a `fact` discovery that has only `file` citations
- **THEN** the correcting record has `origin` `external`

### Requirement: A discovery can carry an expiry

`store_discovery` SHALL accept an optional RFC 3339 `not_after`. A malformed value SHALL fail
with `field=not_after hint=format`, and a value not in the future SHALL fail with
`field=not_after hint=ordering`. `store_discovery` SHALL NOT accept `not_before`.

#### Scenario: A fact with an expiry is stored

- **WHEN** the caller stores a `fact` discovery with `not_after` one week ahead
- **THEN** the record carries that `not_after`

#### Scenario: A past expiry is rejected

- **WHEN** the caller stores a discovery with `not_after` one minute ago
- **THEN** the call fails with `field=not_after hint=ordering`

### Requirement: A negative note expires under the operator ceiling

A `negative` discovery SHALL carry `not_after`. A missing value SHALL fail with
`field=not_after hint=conditional_required`. A value later than the store instant plus
`ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL` SHALL fail with `field=not_after hint=out_of_range`.

#### Scenario: A negative note without an expiry is rejected

- **WHEN** the caller stores a `negative` discovery with no `not_after`
- **THEN** the call fails with `field=not_after hint=conditional_required`

#### Scenario: An expiry past the ceiling is rejected

- **GIVEN** the ceiling is 72 hours
- **WHEN** the caller stores a `negative` discovery with `not_after` 73 hours ahead
- **THEN** the call fails with `field=not_after hint=out_of_range`

#### Scenario: An expiry at the ceiling is stored

- **GIVEN** the ceiling is 72 hours
- **WHEN** the caller stores a `negative` discovery with `not_after` 72 hours ahead
- **THEN** the call returns an `id`

### Requirement: An expired discovery leaves recall

Recall SHALL hide a discovery whose `not_after` is in the past: `search_discovery`, `search_memory`
and `list_memory`. `list_scheduled` with `state` `expired` SHALL show it to its owner.
`get_memory` SHALL still return it. Recall SHALL hide archived and superseded discoveries as
today, and SHALL never show a `private` discovery of another owner.

#### Scenario: Search hides an expired negative note

- **GIVEN** the caller owns a `negative` note whose `not_after` passed
- **WHEN** the caller runs `search_discovery` with a query that matched the note before expiry
- **THEN** the note is not among the results

#### Scenario: list_scheduled shows the expired note

- **GIVEN** the caller owns a `negative` note whose `not_after` passed
- **WHEN** the caller calls `list_scheduled` with `state` `expired` and `cross_spine` true
- **THEN** the note is in the result

#### Scenario: get_memory still returns the expired note

- **GIVEN** the caller owns a `negative` note whose `not_after` passed
- **WHEN** the caller calls `get_memory` with its id
- **THEN** the record is returned

#### Scenario: An archived note stays hidden

- **GIVEN** the caller archived a `source` note
- **WHEN** the caller runs `search_discovery` with a query that matches it
- **THEN** the note is not among the results

#### Scenario: A superseded note stays hidden

- **GIVEN** the caller superseded a `source` note
- **WHEN** the caller runs `search_discovery` with a query that matches it
- **THEN** the old note is not among the results, and the correcting note is

#### Scenario: A private note of another owner stays hidden

- **GIVEN** another caller owns a `private` `source` note
- **WHEN** the caller runs `search_discovery` with a query that matches it
- **THEN** the note is not among the results

#### Scenario: prune-expired removes an expired note

- **GIVEN** a `negative` note whose `not_after` passed
- **WHEN** the operator runs `engram prune-expired --apply`
- **THEN** the note is deleted, and a preview without `--apply` counts it and deletes nothing

### Requirement: A lookup by exact URL spans the caller's discovery scopes

`search_discovery` SHALL accept `url` in place of `query`. It SHALL search every discovery scope.
It SHALL return each discovery that recall lets the caller read and that has a `url` citation
whose `ref` equals `url` exactly. Exactly one of `query` and `url` SHALL be set.

#### Scenario: A note is found by its URL

- **GIVEN** the caller owns a `source` note in a user-tier discovery scope with a `url` citation to address U
- **AND** the caller owns a `fact` with the same citation in a repository discovery scope
- **WHEN** the caller runs `search_discovery` with `url` U and no `scope`
- **THEN** both records are returned

#### Scenario: A different URL is not a match

- **GIVEN** the caller owns a note cited to address U
- **WHEN** the caller runs `search_discovery` with `url` equal to U followed by a slash
- **THEN** the note is not returned

#### Scenario: Both query and url are rejected

- **WHEN** the caller runs `search_discovery` with both `query` and `url`
- **THEN** the call fails with `field=url hint=mutually_exclusive`

#### Scenario: Neither query nor url is rejected

- **WHEN** the caller runs `search_discovery` with neither `query` nor `url`
- **THEN** the call fails with `field=query hint=conditional_required`

#### Scenario: A URL lookup applies the recall rules

- **GIVEN** notes cited to address U that are archived, superseded, expired, owned privately by another caller, and shared by another caller
- **WHEN** the caller runs `search_discovery` with `url` U
- **THEN** only the shared note of the other caller is returned

### Requirement: store_discovery supersedes with history

`store_discovery` SHALL accept `supersedes`, a set of discovery ids the caller owns. It SHALL
store the new discovery and link each target to it, with the rules of `supersede_memory`.
`supersedes` and `id` SHALL be mutually exclusive, and each target SHALL be a discovery.

#### Scenario: A changed source keeps its history

- **GIVEN** the caller owns `source` note N1
- **WHEN** the caller stores `source` note N2 with `supersedes` naming N1
- **THEN** N1 carries `superseded_by` N2, N1 leaves recall, and `get_memory` still returns N1

#### Scenario: Both id and supersedes are rejected

- **WHEN** the caller stores a discovery with both `id` and `supersedes`
- **THEN** the call fails with `field=supersedes hint=mutually_exclusive`

#### Scenario: A curated target is rejected

- **WHEN** the caller stores a discovery with `supersedes` naming a `decision` record that it owns
- **THEN** the call fails with `field=supersedes hint=not_applicable` and nothing is written

#### Scenario: A target of another owner is not found

- **WHEN** the caller stores a discovery with `supersedes` naming a `shared` discovery of another owner
- **THEN** the call fails as not found, in the same form as a nonexistent id, and never echoes the record's UUID

### Requirement: supersede_memory does not take a discovery target

`supersede_memory` SHALL reject a target set that holds a discovery with
`field=supersedes hint=not_applicable`, and SHALL name each discovery target. The rejection SHALL
point the caller at `store_discovery` with `supersedes`.

#### Scenario: A discovery target is rejected

- **GIVEN** the caller owns a `fact` discovery
- **WHEN** the caller calls `supersede_memory` with `supersedes` naming it
- **THEN** the call fails with `field=supersedes hint=not_applicable` and nothing is written

### Requirement: A research note has a smaller content cap

The `content` of a `source` or `negative` discovery SHALL be at most
`ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES`, and a longer one SHALL fail with
`field=content hint=too_long`. A `map` or `fact` SHALL keep its current cap.

#### Scenario: A page-sized note is rejected

- **GIVEN** the note cap is 8192 bytes
- **WHEN** the caller stores a `source` discovery with 8193 bytes of content
- **THEN** the call fails with `field=content hint=too_long`

#### Scenario: A map keeps the larger cap

- **GIVEN** the note cap is 8192 bytes
- **WHEN** the caller stores a `map` discovery with 20000 bytes of content
- **THEN** the call returns an `id`

### Requirement: A research note goes to the user tier or one repository

The `scope` of a `source` or `negative` discovery SHALL be the user-tier discovery scope or a
`discovery:repo:` scope. Any other scope SHALL fail with `field=scope hint=prefix`.

#### Scenario: A project scope is rejected for a source note

- **WHEN** the caller stores a `source` discovery in `discovery:project:x`
- **THEN** the call fails with `field=scope hint=prefix`

#### Scenario: A repository scope is accepted

- **WHEN** the caller stores a `source` discovery in `discovery:repo:x`
- **THEN** the call returns an `id`

### Requirement: Every lane applies the same discovery rules

The Connect lane covers `StoreDiscovery`, `SearchDiscoveries` and `UpdateMemory`. The CLI lane
covers `engram store-discovery`, `engram search-discovery` and `engram update`. Each SHALL accept
the fields of its MCP tool. Each SHALL reject the same inputs with the same `field` and `hint`.

#### Scenario: Connect rejects a negative note without an expiry

- **WHEN** a bearer caller sends `StoreDiscovery` with `kind` `negative` and no `not_after`
- **THEN** the error is a Connect `invalid_argument` that carries `field=not_after hint=conditional_required`

#### Scenario: The CLI looks up by URL

- **WHEN** a logged-in user runs `engram search-discovery --url U`
- **THEN** the output lists the same records that `search_discovery` with `url` U returns for that user
