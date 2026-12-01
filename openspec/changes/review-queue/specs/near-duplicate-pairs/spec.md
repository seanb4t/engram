# Spec Delta

## Purpose

A caller-scoped read of near-duplicate record pairs. Each pair can carry the advisory verdict of
the decision provider. The read lets an agent or a person see duplicate candidates without the
operator-tier CLI.

## ADDED Requirements

### Requirement: The near-duplicate read lists pairs among the caller's own records

The server SHALL offer `list_near_duplicates` on MCP and `ListNearDuplicates` on Connect. Each
pair SHALL carry `a`, `b`, `a_short_id`, `b_short_id`, `a_scope`, `b_scope` and `score`. Both
records of each pair SHALL be records that the caller owns and that `search_memory` shows.

#### Scenario: Two close records of the owner

- **GIVEN** the caller owns two records in scope S whose stored vectors score 0.96
- **WHEN** the caller calls `list_near_duplicates` with scope S and `min_score` 0.9
- **THEN** the result holds one pair for the two records, with score 0.96

#### Scenario: A shared record of another owner is not paired

- **GIVEN** caller A owns a `shared` record in scope S
- **AND** authenticated caller B owns a record in S that scores 0.99 to it
- **WHEN** caller B calls `list_near_duplicates` with scope S
- **THEN** no pair names the record of A

#### Scenario: An archived record is not paired

- **GIVEN** the caller owns two records in scope S that score 0.99, and one of them is archived
- **WHEN** the caller calls `list_near_duplicates` with scope S
- **THEN** no pair names the archived record

#### Scenario: A superseded record is not paired

- **GIVEN** the caller owns two records in scope S that score 0.99, and one of them is superseded
- **WHEN** the caller calls `list_near_duplicates` with scope S
- **THEN** no pair names the superseded record

#### Scenario: An expired or scheduled record is not paired

- **GIVEN** the caller owns an expired record and a scheduled record in scope S, and each scores 0.99 to a third owned record
- **WHEN** the caller calls `list_near_duplicates` with scope S
- **THEN** no pair names the expired record or the scheduled record

### Requirement: The near-duplicate read is bounded and ordered

The read SHALL take `scope` (required unless `cross_spine` is true), `min_score` (0 to 1, default
0.9) and `limit` (1 to 100, default 20). It SHALL return pairs by score, highest first, with ties
in id order. WHEN pairs past the limit exist, the result SHALL carry `more` equal to true.

#### Scenario: A missing scope is rejected

- **WHEN** the caller calls `list_near_duplicates` with no `scope` and no `cross_spine`
- **THEN** the call fails with `field=scope hint=required`

#### Scenario: A limit above 100 is rejected

- **WHEN** the caller calls `list_near_duplicates` with `limit` 101
- **THEN** the call fails with `field=limit hint=out_of_range`

#### Scenario: A min_score above 1 is rejected

- **WHEN** the caller calls `list_near_duplicates` with `min_score` 1.5
- **THEN** the call fails with `field=min_score hint=out_of_range`

#### Scenario: Ties keep a stable order

- **GIVEN** two pairs with the same score
- **WHEN** the caller reads twice
- **THEN** both reads hold the two pairs in the same order, by the id of the first record and then the id of the second

### Requirement: With a decision provider a pair carries the advisory verdict

WHERE `ENGRAM_DECISIONS_PROVIDER` is set, each pair SHALL carry `verdict` with `relation`,
`probabilities`, `same_subject`, `needs_review` and `model`. IF the decision fails for a pair, THEN
that pair SHALL carry `verdict` with only `error`. WHERE no provider is set, no pair SHALL carry
`verdict`.

#### Scenario: A verdict with a provider

- **GIVEN** a decision provider is set and answers
- **WHEN** the caller reads near-duplicate pairs
- **THEN** each pair carries `verdict` with `relation`, `probabilities`, `same_subject`, `needs_review` and `model`

#### Scenario: A failed decision

- **GIVEN** a decision provider is set and times out for one pair
- **WHEN** the caller reads near-duplicate pairs
- **THEN** that pair carries `verdict` with only `error`, and the call succeeds

#### Scenario: No provider, no verdict

- **GIVEN** no decision provider is set
- **WHEN** the caller reads near-duplicate pairs
- **THEN** no pair carries a `verdict` key

### Requirement: A verdict never filters or orders the pairs

Take one caller, one argument set and one store state. The set and the order of the pairs SHALL
be the same with and without a decision provider. A verdict SHALL never remove a pair, add a pair or
move a pair.

#### Scenario: Same pairs with and without a provider

- **GIVEN** a store state where one pair gets the verdict `unrelated`
- **WHEN** the caller reads with no provider and then with a provider
- **THEN** both reads hold the same pairs in the same order, and the `unrelated` pair is still present

### Requirement: The near-duplicate read never writes

The read SHALL change no record, no payload and no point count, with and without a decision
provider.

#### Scenario: A read with verdicts writes nothing

- **GIVEN** a decision provider is set
- **WHEN** the caller reads near-duplicate pairs
- **THEN** every record payload and point count is the same as before the read
