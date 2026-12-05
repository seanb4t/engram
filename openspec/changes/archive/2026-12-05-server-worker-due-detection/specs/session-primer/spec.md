# Spec Delta

## ADDED Requirements

### Requirement: The primer counts due records in other scopes

The primer SHALL hold one line that counts the caller's due records outside the spine and
overlay scopes. The line SHALL name up to three of those scopes and the number of the rest, and
SHALL name `engram due`. It SHALL omit acknowledged records. WHEN no such record is due, the
primer SHALL omit the line. IF the one due page is full and holds no record of another scope,
THEN the line SHALL say that the count is unknown and SHALL name `engram due`.

#### Scenario: Due records elsewhere

- **GIVEN** the spine scope is `repo:a`, and the caller owns two due records in `repo:b` and one in `repo:c`
- **WHEN** `engram prime` runs
- **THEN** the primer holds one line that counts 3 due records in `repo:b` and `repo:c` and names `engram due`

#### Scenario: Due records only in the spine scope

- **GIVEN** the caller's only due record is in the spine scope
- **WHEN** `engram prime` runs
- **THEN** the primer holds no due line

#### Scenario: Acknowledged records do not count

- **GIVEN** the caller acknowledged its only due record in `repo:b`
- **WHEN** `engram prime` runs in `repo:a`
- **THEN** the primer holds no due line

#### Scenario: A full page from the spine scope

- **GIVEN** the caller's newest 1000 due records are in the spine scope, and the caller owns an older due record in `repo:b`
- **WHEN** `engram prime` runs
- **THEN** the primer holds one due line that says the count of due records in other scopes is unknown and names `engram due`

#### Scenario: Many scopes

- **GIVEN** the caller owns one due record in each of five scopes outside the spine scope
- **WHEN** `engram prime` runs
- **THEN** the due line names three scopes and states that 2 more scopes hold due records

### Requirement: A failed due read keeps the primer

IF the server answers the due read with Connect code `unimplemented`, THEN the primer SHALL omit
the due line. IF the due read fails in any other way, THEN the primer SHALL still hold its other
parts, and the due line SHALL say that the count is unknown, SHALL name the failure and SHALL
name `engram due`.

#### Scenario: The due read fails

- **GIVEN** the server answers the rules and recall reads, and fails `ListDue` with Connect code `unavailable`
- **WHEN** `engram prime` runs
- **THEN** the primer holds the rules index and the digest, and one due line that says the count is unknown, names `unavailable` and names `engram due`
- **AND** the command exits 0

## MODIFIED Requirements

### Requirement: Prime emits a session primer

`engram prime` SHALL write a session primer to stdout with, in this order: a scope header, a rules index, a recall digest, the due line for other scopes and a pointer to the machine-readable command catalog. It SHALL only read: it SHALL NOT write to the store, start a login, prompt, or read stdin.

#### Scenario: Primer in a repository with rules and memories

- **WHEN** `engram prime` runs in a clone whose `origin` remote is `https://github.com/org/repo.git`, and the caller has rules in `rule:repo:github.com/org/repo` and memories in `repo:github.com/org/repo`
- **THEN** stdout holds the scope header, then the rules index, then the recall digest
- **AND** a line naming the catalog command follows, and the command exits 0

#### Scenario: Prime never waits for input

- **WHEN** `engram prime` runs with stdin attached to an open pipe that never closes
- **THEN** the command completes without reading stdin

#### Scenario: The due line comes before the catalog line

- **GIVEN** the caller owns a due record in another scope
- **WHEN** `engram prime` runs
- **THEN** the due line comes after the recall digest and before the line naming the catalog command

### Requirement: Primer output format

`engram prime` SHALL write the text primer by default, whether or not stdout is a terminal. With `--output json` it SHALL write one JSON document that holds the same facts: each scope with its source, the rule scopes, the rules, the digest records and the due count for other scopes with those scopes, or the failure of the due read. Any other `--output` value SHALL be rejected with exit code 2.

#### Scenario: Piped output stays text

- **WHEN** `engram prime | cat` runs in a repository
- **THEN** the output is the text primer, not JSON

#### Scenario: JSON on request

- **WHEN** `engram prime --output json` runs in a repository
- **THEN** stdout is one JSON document with the spine scope and its source
- **AND** the document holds the overlay scope and its source, for a clone that has one
- **AND** the document holds the rule scopes, the rules and the digest records

#### Scenario: Unknown format

- **WHEN** `engram prime --output yaml` runs
- **THEN** the command exits 2 and stderr names `--output`

#### Scenario: JSON carries the due count

- **GIVEN** the caller owns two due records in `repo:b` and the spine scope is `repo:a`
- **WHEN** `engram prime --output json` runs
- **THEN** the document carries a due count of 2 and the scope list `["repo:b"]`

### Requirement: Prime failures

IF a server call fails, THEN `engram prime` SHALL write nothing to stdout. It SHALL write the error to stderr and exit with the CLI's exit code for that failure class. It SHALL resolve its server and credential the same way as every other client command, and SHALL NOT start a login. The due read is the exception: IF it fails, THEN prime SHALL still succeed, as the requirement "A failed due read keeps the primer" states.

#### Scenario: No credential for a server that requires one

- **WHEN** `engram prime` runs in a repository with no credential against a server that enforces OIDC
- **THEN** stdout is empty, stderr reports the authentication failure, and the command exits 3

#### Scenario: Server unreachable

- **WHEN** the server cannot be reached
- **THEN** stdout is empty and the command exits 5

#### Scenario: Deadline exceeded

- **WHEN** the server does not answer within `--timeout`
- **THEN** stdout is empty and the command exits 6

#### Scenario: No server configured

- **WHEN** `engram prime` runs in a repository with no `--server`, no `ENGRAM_SERVER_URL` and no other configured server
- **THEN** stdout is empty, stderr names `--server` and `ENGRAM_SERVER_URL`, and the command exits 2

#### Scenario: An older server without the due read

- **GIVEN** the server answers `ListDue` with Connect code `unimplemented`
- **WHEN** `engram prime` runs in a repository
- **THEN** stdout holds the primer without a due line, and the command exits 0
