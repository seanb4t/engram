# Spec Delta

## ADDED Requirements

### Requirement: A record with external origin never becomes a rule

`store_rule` and the Connect `StoreRule` RPC SHALL reject an `id` that names a record with
external origin. The error text is "a record with external origin never becomes a rule". Two
cases give a record external origin: its `origin` is `external`, or its kind and citations meet
the rule that sets `origin`. No write on any lane SHALL produce a record of category `rule` from a
record with external origin. The rejection SHALL write nothing.

#### Scenario: store_rule cannot replace a source note

- **GIVEN** the caller owns a `source` discovery with `origin` `external`
- **WHEN** the caller calls `store_rule` with `id` naming that discovery
- **THEN** the call fails with "a record with external origin never becomes a rule", and the discovery is unchanged

#### Scenario: StoreRule cannot replace an external fact

- **GIVEN** the caller owns a `fact` discovery with a `url` citation
- **WHEN** a bearer caller sends `StoreRule` with `id` naming that discovery
- **THEN** the error is a Connect `failed_precondition` with "a record with external origin never becomes a rule"

#### Scenario: A legacy external record is protected before the migration

- **GIVEN** a legacy `fact` discovery with a `url` citation and no stored `origin` key
- **WHEN** its owner calls `store_rule` with `id` naming it
- **THEN** the call fails with "a record with external origin never becomes a rule"

#### Scenario: An internal record can still be replaced

- **GIVEN** the caller owns a rule with no `origin`
- **WHEN** the caller calls `store_rule` with `id` naming that rule
- **THEN** the rule is replaced in place, as today
