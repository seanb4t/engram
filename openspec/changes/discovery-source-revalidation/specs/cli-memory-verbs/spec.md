# Spec Delta

## ADDED Requirements

### Requirement: Client verbs show the stale state

`engram search-discovery`, `engram get`, `engram list` and `engram search` SHALL render the `stale` word in the canonical state order for a record that carries `stale_at`. `engram get` and `engram search-discovery` SHALL also render `stale_reason`. JSON output SHALL carry `stale_at` and `stale_reason` as the server sent them.

#### Scenario: Stale discovery in text output

- **WHEN** `engram search-discovery --query "net/http timeouts" --scope discovery:repo:x` returns a record with `stale_reason` `changed`
- **THEN** its row carries the state word `stale` and the reason `changed`

#### Scenario: Stale discovery in JSON output

- **WHEN** `engram get <id> --output json` fetches a stale record
- **THEN** the JSON document carries `stale_at` and `stale_reason`

#### Scenario: Expired and stale in the state column

- **WHEN** `engram list --include-scheduled` lists a record whose window closed and that carries `stale_at`
- **THEN** its state cell reads `expired,stale`
