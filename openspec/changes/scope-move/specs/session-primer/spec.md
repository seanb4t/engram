# Spec Delta

## ADDED Requirements

### Requirement: The primer says that the scope moved

WHILE the spine scope has the form `repo:<id>`, `engram prime` SHALL read the records that recall shows the caller and whose `former_scopes` holds the spine scope, the overlay scope of the clone, or the rule scope or the discovery scope of `<id>`. WHEN one or more of those records are in a scope of another repository id, the primer SHALL hold one moved line that names the spine scope and `repo:<new-id>` for each such id. Otherwise the primer SHALL hold no moved line.

#### Scenario: A moved repository

- **GIVEN** the caller owns a record that moved from `repo:github.com/a/app` to `repo:github.com/b/app`
- **WHEN** `engram prime` runs in a clone whose `origin` remote gives the id `github.com/a/app`
- **THEN** the primer holds one moved line that names `repo:github.com/a/app` and `repo:github.com/b/app`

#### Scenario: No move

- **GIVEN** the caller can read no record whose `former_scopes` holds a scope of `github.com/a/app`
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the primer holds no moved line

#### Scenario: A repository that holds only rules

- **GIVEN** the only records of `github.com/a/app` were rules, and they moved to `rule:repo:github.com/b/app`
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the moved line names `repo:github.com/a/app` and `repo:github.com/b/app`

#### Scenario: Only overlay records moved

- **GIVEN** the only records of `github.com/a/app` were in `repo:github.com/a/app:ws:feature`, and they moved to `repo:github.com/b/app:ws:feature`
- **WHEN** `engram prime` runs in a linked worktree `feature` of a clone with the id `github.com/a/app`
- **THEN** the moved line names `repo:github.com/a/app` and `repo:github.com/b/app`

#### Scenario: The old scope holds records again

- **GIVEN** the records of `github.com/a/app` moved to `github.com/b/app`, and a handoff was stored in `repo:github.com/a/app` after the move
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the primer holds the moved line

#### Scenario: A move back

- **GIVEN** each record of `github.com/a/app` moved to `github.com/b/app` and then back to `github.com/a/app`
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the primer holds no moved line

#### Scenario: Derived states are not counted

- **GIVEN** the only records that moved from `repo:github.com/a/app` are an archived, a superseded, an expired and a not-yet-active scheduled record
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the primer holds no moved line

#### Scenario: A shared rule of another caller

- **GIVEN** owner A owns a `shared` rule that moved from `rule:repo:github.com/a/app` to `rule:repo:github.com/b/app`, and owner B owns no moved record
- **WHEN** owner B runs `engram prime` in a clone with the id `github.com/a/app`
- **THEN** the primer of owner B holds the moved line

#### Scenario: Only private records of another caller moved

- **GIVEN** owner A owns a `private` record that moved from `repo:github.com/a/app`, and owner B can read no moved record
- **WHEN** owner B runs `engram prime` in a clone with the id `github.com/a/app`
- **THEN** the primer of owner B holds no moved line

#### Scenario: Records in several repository ids

- **GIVEN** the caller can read records that moved from `repo:github.com/a/app` to four repository ids
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the moved line names three of the new scopes and the number of the rest

#### Scenario: A server that does not know the filter

- **GIVEN** the server ignores the former-scope filter and answers with records of other scopes that carry no `former_scopes`
- **WHEN** `engram prime` runs in a clone with the id `github.com/a/app`
- **THEN** the primer holds no moved line

#### Scenario: A spine scope with no repository id

- **WHEN** `engram prime --scope project:app` runs
- **THEN** prime makes no moved read, and the primer holds no moved line

### Requirement: The moved line says what to do

WHERE the spine scope came from the `origin` remote, the moved line SHALL tell the user to update the `origin` remote of the clone. WHERE the spine scope came from another source, the moved line SHALL tell the user to pass the new scope to engram.

#### Scenario: The scope came from the origin remote

- **GIVEN** the records of `github.com/a/app` moved to `github.com/b/app`
- **WHEN** `engram prime` runs in a clone whose `origin` remote gives the id `github.com/a/app`
- **THEN** the moved line tells the user to update the `origin` remote

#### Scenario: The scope came from a flag

- **GIVEN** the records of `github.com/a/app` moved to `github.com/b/app`
- **WHEN** `engram prime --scope repo:github.com/a/app` runs
- **THEN** the moved line tells the user to pass `repo:github.com/b/app`, and it does not name the `origin` remote

### Requirement: The JSON primer holds the moved scopes

WHEN `engram prime --output json` runs, the document SHALL hold the list of the scopes that the moved line names, and that list SHALL be empty when the text primer holds no moved line.

#### Scenario: JSON carries the moved scopes

- **GIVEN** the caller can read a record that moved from the spine scope `repo:github.com/a/app` to `repo:github.com/b/app`
- **WHEN** `engram prime --output json` runs
- **THEN** the document carries the moved scope list `["repo:github.com/b/app"]`

#### Scenario: JSON with no move

- **GIVEN** the caller can read no record that moved from a scope of the repository
- **WHEN** `engram prime --output json` runs
- **THEN** the document carries an empty moved scope list and no failure of the moved read

### Requirement: A failed moved read keeps the primer

IF the moved read fails, THEN the primer SHALL still hold its other parts, SHALL hold no moved line, and SHALL exit 0 if no other call failed. The JSON primer SHALL name the failure of the moved read.

#### Scenario: The moved read fails

- **GIVEN** the server answers the moved read with Connect code `internal` and every other call of prime with its result
- **WHEN** `engram prime` runs
- **THEN** stdout holds the primer with no moved line, and the command exits 0

#### Scenario: JSON names the failure

- **GIVEN** the server answers the moved read with Connect code `internal`
- **WHEN** `engram prime --output json` runs
- **THEN** the document carries an empty moved scope list and names `internal` as the failure of the moved read

## MODIFIED Requirements

### Requirement: Prime emits a session primer

`engram prime` SHALL write a session primer to stdout with, in this order: a scope header, the moved line, a rules index, a recall digest, the handoff line, the due line for other scopes and a pointer to the machine-readable command catalog. It SHALL only read: it SHALL NOT write to the store, start a login, prompt, or read stdin.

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

#### Scenario: The handoff line comes before the due line

- **GIVEN** the spine scope holds a record with the tag `handoff` that recall shows the caller, and the caller owns a due record in another scope
- **WHEN** `engram prime` runs
- **THEN** the handoff line comes after the recall digest and before the due line

#### Scenario: The moved line comes directly after the scope header

- **GIVEN** the caller can read a record that moved from the spine scope to another repository id, and the caller has rules in the rule scope
- **WHEN** `engram prime` runs
- **THEN** the moved line comes after the last line of the scope header and before the rules index

### Requirement: Prime failures

IF a server call fails, THEN `engram prime` SHALL write nothing to stdout. It SHALL write the error to stderr and exit with the CLI's exit code for that failure class. It SHALL resolve its server and credential the same way as every other client command, and SHALL NOT start a login. The due read and the moved read are the exceptions: IF one of them fails, THEN prime SHALL still succeed, as the requirements "A failed due read keeps the primer" and "A failed moved read keeps the primer" state.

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
