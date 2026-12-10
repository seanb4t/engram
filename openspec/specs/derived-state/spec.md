# derived-state Specification

## Purpose

Defines the derived states of a record that every surface shows, and their canonical order.
It also says which states hide a record from recall and which states dim it in a list.

## Requirements

### Requirement: Five derived states in one canonical order

Every surface that renders derived state SHALL render up to five words in the order `archived`, `superseded`, `expired`, `stale`, `scheduled`. `expired` SHALL suppress `scheduled`. `stale` SHALL appear exactly for a record that carries `stale_at`.

#### Scenario: A stale record alone

- **WHEN** a surface renders a record that carries `stale_at` and no other derived state
- **THEN** its state reads `stale`

#### Scenario: Archived and stale

- **WHEN** a surface renders a record that is archived and carries `stale_at`
- **THEN** its state reads `archived stale`, in that order

#### Scenario: Expired and stale

- **WHEN** a surface renders a record whose `not_after` passed and that carries `stale_at`
- **THEN** its state reads `expired stale`, in that order

#### Scenario: Stale and scheduled

- **WHEN** a surface renders a record whose `not_before` is in the future and that carries `stale_at`
- **THEN** its state reads `stale scheduled`, in that order

#### Scenario: All five conditions

- **WHEN** a surface renders an archived, superseded record with `stale_at`, a passed `not_after` and a future `not_before`
- **THEN** its state reads `archived superseded expired stale`, and `scheduled` is suppressed

### Requirement: Stale never hides a record from recall

The recall gate SHALL treat `stale_at` as absent. `search_memory`, `list_memory`, `search_discovery` and `list_scheduled` SHALL return or hide a stale record by its other states only. `recall_gate_hidden` SHALL never count a record because it is stale.

#### Scenario: A stale record of the owner is recalled

- **GIVEN** the caller owns a discovery that carries `stale_at` and no other derived state
- **WHEN** the caller runs `search_discovery` with a query that matches it
- **THEN** the result holds the record, with `stale_at` and `stale_reason`

#### Scenario: A stale record in each hidden state stays hidden

- **GIVEN** the caller owns four stale records that are archived, superseded, expired and scheduled
- **WHEN** the caller runs `list_memory` on their scope with no include option
- **THEN** none of the four is returned, and `recall_gate_hidden` counts one in each of its four states and four in `total`

#### Scenario: Stale adds no hidden count

- **GIVEN** the caller owns one stale record and no record in another derived state
- **WHEN** the caller runs `list_memory` on its scope
- **THEN** the record is returned, and `recall_gate_hidden.total` is 0

#### Scenario: A shared stale record of another owner is recalled

- **GIVEN** owner A has a `shared` stale discovery
- **WHEN** an authenticated caller B runs `search_discovery` with a query that matches it
- **THEN** the result holds the record with its `stale_at` and `stale_reason`

#### Scenario: A private stale record of another owner stays invisible

- **GIVEN** owner A has a `private` stale discovery
- **WHEN** caller B runs `search_discovery` with a query that matches it
- **THEN** the result does not hold the record, and `recall_gate_hidden` does not count it

### Requirement: Stale never dims a record

A list row or card that carries `archived`, `superseded` or `expired` SHALL be drawn muted, and no other row SHALL be. `stale` alone SHALL NOT dim a record, and SHALL NOT remove a dim that another state adds.

#### Scenario: A stale row is not muted

- **WHEN** the web console or the terminal console shows a record whose only state is `stale`
- **THEN** the row is drawn at full strength with a `stale` chip

#### Scenario: An expired and stale row is muted

- **WHEN** a console shows a record whose state is `expired stale`
- **THEN** the row is drawn muted

### Requirement: Record shapes carry the stale fields

WHEN a record carries `stale_at`, each record shape SHALL carry `stale_at` in RFC 3339 UTC and `stale_reason`. The shapes are the MCP full record, the MCP compact recall view and the Connect `Memory` message. A record without `stale_at` SHALL carry neither field.

#### Scenario: Compact recall view of a stale record

- **WHEN** `search_discovery` returns a stale record without `full`
- **THEN** its result object carries `stale_at` and `stale_reason`

#### Scenario: Connect get of a stale record

- **WHEN** a Connect client calls `GetMemory` for a stale record that it can read
- **THEN** the `Memory` message carries `stale_at` and `stale_reason`

#### Scenario: A record that was never stale

- **WHEN** `get_memory` returns a record with no `stale_at`
- **THEN** the result has no `stale_at` key and no `stale_reason` key
