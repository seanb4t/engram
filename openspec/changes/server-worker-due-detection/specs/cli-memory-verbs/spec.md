# Spec Delta

## ADDED Requirements

### Requirement: Due records are listed across the caller's scopes

`engram due` SHALL call `ListDue` with optional `--scope`, `--kind`, repeated `--tag`,
`--include-acknowledged`, `--limit` and `--cursor`. It SHALL render each record with its handle,
scope, due kind, due time and summary, plus `next_page_token` for paging.

#### Scenario: Every scope by default

- **GIVEN** the caller owns a due record in `repo:a` and one in `repo:b`
- **WHEN** `engram due` runs with no `--scope`
- **THEN** stdout lists both records with their scopes, and the command exits 0

#### Scenario: Unknown kind

- **WHEN** `engram due --kind overdue` runs
- **THEN** stderr carries `field=kind hint=enum` and the command exits with code 2

#### Scenario: Nothing is due

- **WHEN** `engram due` runs and the caller has no due record
- **THEN** stdout states that no record is due, and the command exits 0

### Requirement: Due records are acknowledged, snoozed and marked done by id

`engram due ack <id>...`, `engram due snooze <id>...` and `engram due done <id>...` SHALL call
`MarkDue` once with the ids in order. Each SHALL render one outcome per id in that order. Snooze
SHALL take exactly one of `--until` (RFC 3339) or `--for` (a duration from now). None of the
three SHALL preview, because none deletes or overwrites content.

#### Scenario: Acknowledge two records

- **GIVEN** the caller owns two revealed records
- **WHEN** `engram due ack <id1> <id2>` runs
- **THEN** stdout shows `acknowledged` for each id in the given order, and the command exits 0

#### Scenario: Snooze for a duration

- **GIVEN** the caller owns a revealed record with no `not_after`
- **WHEN** `engram due snooze <id> --for 2h` runs
- **THEN** stdout shows `snoozed`, and `engram get <id>` shows `not_before` about two hours after the call

#### Scenario: Snooze with both time flags

- **WHEN** `engram due snooze <id> --until 2027-01-01T00:00:00Z --for 2h` runs
- **THEN** the command exits 2, its stderr names both flags, and no request is sent

#### Scenario: Snooze with no time flag

- **WHEN** `engram due snooze <id>` runs
- **THEN** the command exits 2, its stderr names `--until` and `--for`, and no request is sent

#### Scenario: Done for a record of another caller

- **WHEN** `engram due done <id>` runs for a record that the caller does not own
- **THEN** stdout shows `not_found` for that id

## MODIFIED Requirements

### Requirement: Every new verb is catalogued with its blast radius

`engram catalog` SHALL list each verb in this capability with a blast radius that holds for
every invocation. The five read verbs, `due` and `fetch` SHALL be read-only. No write verb SHALL
be read-only, and that includes `supersede` under `--validate-only`. `archive`, `restore`,
`set-visibility`, `update`, `fetch`, `due ack` and `due done` SHALL be idempotent. `delete` and
`update` SHALL be destructive, each with the row of its MCP tool, so each previews by default.
Only `fetch` SHALL be open-world.

#### Scenario: Read verb row

- **WHEN** an agent reads the `related` entry
- **THEN** it has `read_only: true`, `destructive: false`, `idempotent: true`, `open_world: false`

#### Scenario: Delete row

- **WHEN** an agent reads the `delete` entry
- **THEN** it has `read_only: false`, `destructive: true`, `open_world: false`, and lists the `apply` flag

#### Scenario: Fetch row

- **WHEN** an agent reads the `fetch` entry
- **THEN** it has `read_only: true`, `destructive: false`, `idempotent: true`, `open_world: true`

#### Scenario: Due done row

- **WHEN** an agent reads the `due done` entry
- **THEN** it has `read_only: false`, `destructive: false`, `idempotent: true`, `open_world: false`, and lists no `apply` flag
