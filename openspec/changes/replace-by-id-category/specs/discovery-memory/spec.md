# Spec Delta

## ADDED Requirements

### Requirement: store_discovery replaces only a discovery

IF `id` on `store_discovery`, `StoreDiscovery` or `engram store-discovery` names a record of the
caller that is not a discovery, THEN the server SHALL reject the call with "a replace by id never
changes the category of a record; omit id to store a new one". The rejected call SHALL write
nothing and SHALL make no embed call. The error names no field and no hint. Connect SHALL return
`failed_precondition`, and the CLI SHALL exit with code 2.

#### Scenario: store_discovery cannot replace a memory

- **GIVEN** the caller owns a `decision` memory
- **WHEN** the caller calls `store_discovery` with `id` naming that memory
- **THEN** the call fails with the category error, makes no embed call, and the memory is unchanged

#### Scenario: store_discovery cannot replace a rule

- **GIVEN** the caller owns a `shared` rule in `rule:repo:a/b`
- **WHEN** the caller calls `store_discovery` with `id` naming that rule
- **THEN** the call fails with the category error, and the rule is unchanged

#### Scenario: StoreDiscovery cannot replace a rule

- **GIVEN** the caller owns a rule
- **WHEN** a bearer caller sends `StoreDiscovery` with `id` naming that rule
- **THEN** the error is a Connect `failed_precondition` with the category error text, and the rule is unchanged

#### Scenario: engram store-discovery reports the category error

- **WHEN** a logged-in user runs `engram store-discovery --id` with the id of a rule
- **THEN** stderr carries the category error text and the command exits with code 2

#### Scenario: A hidden memory is protected from store_discovery

- **GIVEN** the caller owns four memories: one archived, one superseded, one expired and one scheduled
- **WHEN** the caller calls `store_discovery` with `id` naming each of them
- **THEN** each call fails with the category error, and each memory is unchanged

#### Scenario: A rule of another owner reads as not found to store_discovery

- **GIVEN** another caller owns a `shared` rule
- **WHEN** the caller calls `store_discovery` with the `short_id` of that rule
- **THEN** the call fails as not found, in the same form as a nonexistent id, and never echoes the UUID

#### Scenario: A discovery is still replaced by id

- **GIVEN** the caller owns a `fact` discovery
- **WHEN** the caller calls `store_discovery` with the `short_id` of that discovery and `kind` `map`
- **THEN** the discovery has the new content and kind, and keeps its `id` and `short_id`

#### Scenario: store_discovery still creates a discovery at a new id

- **WHEN** the caller calls `store_discovery` with a UUID that names no record
- **THEN** the discovery is stored under that UUID

### Requirement: A concurrent write never lets store_discovery replace another record

WHEN a record appears under the `id` of a `store_discovery` call after the server checked that
`id`, the server SHALL decide again on the stored record before it writes. A record of the caller
that is not a discovery SHALL give the category error. A record of another owner SHALL give not
found, in the form that names only the caller's own input. Neither call SHALL change the stored
record.

#### Scenario: A memory appears under the id of a store_discovery call

- **GIVEN** `store_discovery` with a UUID that names no record passed the first check
- **WHEN** a `decision` memory of the caller lands under that UUID before the write
- **THEN** the call fails with the category error, and the memory is unchanged

#### Scenario: A discovery of another owner appears under the id of a store_discovery call

- **GIVEN** `store_discovery` with a UUID that names no record passed the first check
- **WHEN** a discovery of another owner lands under that UUID before the write
- **THEN** the call fails as not found, and the discovery of the other owner is unchanged

#### Scenario: A memory of another owner appears under the id of a store_discovery call

- **GIVEN** `store_discovery` with a UUID that names no record passed the first check
- **WHEN** a `decision` memory of another owner lands under that UUID before the write
- **THEN** the call fails as not found, not with the category error, and the memory is unchanged

### Requirement: No operation changes the category of a record

The operations are `store_memory`, `store_rule` and `store_discovery` (each with and without `id`
where it takes one), `update_memory`, `supersede_memory`, `archive_memory` and `restore_memory`.
After any sequence of completed calls, each record SHALL keep the category that its first write gave it. A
replace by `id` from the verb of another category SHALL change no field of the record.

#### Scenario: A rejected replace between other operations

- **GIVEN** the caller stored a memory, updated it and archived it
- **WHEN** the caller calls `store_rule` and then `store_discovery` with `id` naming that memory
- **THEN** both calls fail, and the memory keeps its category, its content and its archived state
