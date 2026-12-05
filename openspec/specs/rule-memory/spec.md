# rule-memory Specification

## Purpose

How a rule, the normative always-shared memory category, is written and read on each lane. This
slice covers writing a rule over the Connect `EngramService`; the MCP `store_rule` and
`list_rules` behaviour is unchanged and not restated here.

## Requirements

### Requirement: A rule is stored over Connect

The Connect `EngramService` SHALL offer a `StoreRule` RPC that takes `content`, `scope`,
`summary`, `tags` and an optional `id`, stores the rule through the same core the `store_rule`
MCP tool uses, and returns the rule's `id` and `short_id`. The rule SHALL be always-shared, its
`actor` and `owner` server-set, and the response SHALL be identical in meaning to the MCP tool's.

#### Scenario: Rule stored

- **WHEN** an authenticated caller sends `StoreRule` with `scope: rule:repo:x`, a one-line `summary` and non-empty `content`
- **THEN** the rule is stored as `shared`, and the response carries its `id` and `short_id`

#### Scenario: Replace in place

- **WHEN** `id` names a rule the caller owns
- **THEN** the rule's content, summary and tags are replaced and its `short_id` is preserved

#### Scenario: Replace a rule the caller does not own

- **WHEN** `id` names a rule owned by another caller
- **THEN** the call fails as not found and never echoes the rule's UUID

### Requirement: StoreRule rejects the same inputs as the MCP tool

`StoreRule` SHALL reject an input with the same `field` and `hint` envelope the `store_rule` MCP
tool returns, carried as a Connect `invalid_argument` (or `out_of_range`) error.

#### Scenario: Missing summary

- **WHEN** `summary` is empty
- **THEN** the error carries `field=summary hint=required`

#### Scenario: Multi-line summary

- **WHEN** `summary` contains a newline
- **THEN** the error carries `field=summary hint=format`

#### Scenario: Summary too long

- **WHEN** `summary` exceeds 256 bytes
- **THEN** the error carries `field=summary hint=too_long`

#### Scenario: Content too large

- **WHEN** `content` exceeds 8192 bytes
- **THEN** the error carries `field=content hint=too_long`

#### Scenario: Scope with the wrong prefix

- **WHEN** `scope` is `repo:x`
- **THEN** the error carries `field=scope hint=prefix`

#### Scenario: Missing content

- **WHEN** `content` is empty
- **THEN** the error carries `field=content hint=required`

### Requirement: StoreRule is a CSRF-gated write

`StoreRule` SHALL be gated the same way every other Connect write is: a cookie-session caller
MUST present the session-bound double-submit CSRF token, and a bearer caller is exempt.

#### Scenario: Cookie session without the token

- **WHEN** a console session calls `StoreRule` without the CSRF header
- **THEN** the call is rejected before any write, with the same error the other write RPCs return in that case

#### Scenario: Bearer caller

- **WHEN** a bearer-authenticated caller calls `StoreRule`
- **THEN** no CSRF token is required and the call proceeds

#### Scenario: Anonymous caller

- **WHEN** the call carries no credential and the server has an issuer configured
- **THEN** the call fails as unauthenticated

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

#### Scenario: A legacy external record is protected

- **GIVEN** a legacy `fact` discovery with a `url` citation and no stored `origin` key
- **WHEN** its owner calls `store_rule` with `id` naming it
- **THEN** the call fails with "a record with external origin never becomes a rule"

#### Scenario: An internal record can still be replaced

- **GIVEN** the caller owns a rule with no `origin`
- **WHEN** the caller calls `store_rule` with `id` naming that rule
- **THEN** the rule is replaced in place, as today
