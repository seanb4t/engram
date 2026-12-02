# Spec Delta

## MODIFIED Requirements

### Requirement: A rule is stored only on the user's say-so

`engram store-rule` SHALL call `StoreRule` with `--content`, `--scope` (a `rule:repo:`,
`rule:project:` or `rule:user` scope), `--summary` (one line), optional `--tags` and `--id`, and
SHALL render the `id` and `short_id`. The verb SHALL carry no automatic promotion path: it runs
only when a person invokes it.

#### Scenario: Rule stored

- **WHEN** `engram store-rule --content ... --scope rule:repo:x --summary "MUST ..."` runs
- **THEN** the rule is stored as `shared` and stdout carries its `id` and `short_id`

#### Scenario: User-tier rule stored

- **WHEN** `engram store-rule --content ... --scope rule:user --summary "MUST ..."` runs
- **THEN** the rule is stored as private and stdout carries its `id` and `short_id`

#### Scenario: Multi-line summary

- **WHEN** `--summary` contains a newline
- **THEN** stderr carries `field=summary hint=format` and the command exits with code 2

#### Scenario: Wrong scope prefix

- **WHEN** `--scope repo:x` is given
- **THEN** stderr carries `field=scope hint=prefix` and the command exits with code 2
