# Spec Delta

## ADDED Requirements

### Requirement: store_rule replaces only a rule

IF `id` on `store_rule`, `StoreRule` or `engram store-rule` names a record of the caller that is
not a rule, THEN the server SHALL reject the call with "a replace by id never changes the category
of a record; omit id to store a new one". A target with external origin keeps its own error. The
rejected call SHALL write nothing and make no embed call. The error names no field and no hint.
Connect SHALL return `failed_precondition`, and the CLI SHALL exit with code 2.

#### Scenario: store_rule cannot replace a memory

- **GIVEN** the caller owns a private `decision` memory
- **WHEN** the caller calls `store_rule` with `id` naming that memory
- **THEN** the call fails with the category error, makes no embed call, and the memory keeps its content, category and visibility

#### Scenario: store_rule cannot replace a discovery

- **GIVEN** the caller owns a `map` discovery whose citations are all of kind `file`
- **WHEN** the caller calls `store_rule` with `id` naming that discovery
- **THEN** the call fails with the category error, and the discovery is unchanged

#### Scenario: StoreRule cannot replace a memory

- **GIVEN** the caller owns a `decision` memory
- **WHEN** a bearer caller sends `StoreRule` with `id` naming that memory
- **THEN** the error is a Connect `failed_precondition` with the category error text, and the memory is unchanged

#### Scenario: engram store-rule reports the category error

- **WHEN** a logged-in user runs `engram store-rule --id` with the id of a `decision` memory
- **THEN** stderr carries the category error text and the command exits with code 2

#### Scenario: A hidden memory is protected from store_rule

- **GIVEN** the caller owns four memories: one archived, one superseded, one expired and one scheduled
- **WHEN** the caller calls `store_rule` with `id` naming each of them
- **THEN** each call fails with the category error, and each memory is unchanged

#### Scenario: A memory of another owner reads as not found to store_rule

- **GIVEN** another caller owns a `shared` `decision` memory
- **WHEN** the caller calls `store_rule` with the `short_id` of that memory
- **THEN** the call fails as not found, in the same form as a nonexistent id, and never echoes the UUID

#### Scenario: A target with external origin keeps its own error

- **GIVEN** the caller owns a `source` discovery
- **WHEN** the caller calls `store_rule` with `id` naming that discovery
- **THEN** the call fails with "a record with external origin never becomes a rule"

#### Scenario: A rule is still replaced by id

- **GIVEN** the caller owns a rule
- **WHEN** the caller calls `store_rule` with the `short_id` of that rule
- **THEN** the rule has the new content and keeps its `id` and `short_id`

#### Scenario: store_rule still creates a rule at a new id

- **WHEN** the caller calls `store_rule` with a UUID that names no record
- **THEN** the rule is stored under that UUID

### Requirement: A concurrent write never lets store_rule replace another record

WHEN a record appears under the `id` of a `store_rule` call after the server checked that `id`, the
server SHALL decide again on the stored record before it writes. A record of the caller that is
not a rule SHALL give the category error, or the external-origin error if it has external origin.
A record of another owner SHALL give not found, in the form that names only the caller's own
input. No such call SHALL change the stored record.

#### Scenario: A memory appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `decision` memory of the caller lands under that UUID before the write
- **THEN** the call fails with the category error, and the memory is unchanged

#### Scenario: A rule of another owner appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a rule of another owner lands under that UUID before the write
- **THEN** the call fails as not found, and the rule of the other owner is unchanged

#### Scenario: A source appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `source` discovery of the caller lands under that UUID before the write
- **THEN** the call fails with "a record with external origin never becomes a rule", and the discovery is unchanged

#### Scenario: A memory of another owner appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `decision` memory of another owner lands under that UUID before the write
- **THEN** the call fails as not found, not with the category error, and the memory is unchanged

#### Scenario: A source of another owner appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `source` discovery of another owner lands under that UUID before the write
- **THEN** the call fails as not found, not with the external-origin error, and the discovery is unchanged
