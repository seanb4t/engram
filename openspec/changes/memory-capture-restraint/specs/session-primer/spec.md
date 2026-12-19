# Spec Delta

## ADDED Requirements

### Requirement: The primer names live handoffs

The primer SHALL hold one line that gives the number of records with the tag `handoff` that recall shows the caller in the spine scope, and the full `short_id` of the newest of them. WHEN recall shows no such record, the primer SHALL omit the line. The number SHALL be exact for any number of such records.

#### Scenario: Live handoffs

- **GIVEN** the spine scope holds 3 records with the tag `handoff` that the caller owns and can recall
- **WHEN** `engram prime` runs
- **THEN** the primer holds one line that counts 3 handoffs and gives the full `short_id` of the newest one

#### Scenario: No handoff

- **GIVEN** the spine scope holds no record with the tag `handoff`
- **WHEN** `engram prime` runs
- **THEN** the primer holds no handoff line

#### Scenario: Derived states are not counted

- **GIVEN** the spine scope holds an archived, a superseded, an expired and a not-yet-active scheduled record, each with the tag `handoff`, and no other handoff
- **WHEN** `engram prime` runs
- **THEN** the primer holds no handoff line

#### Scenario: Handoffs of another caller

- **GIVEN** the spine scope holds another caller's `shared` record and another caller's `private` record, each with the tag `handoff`, and one handoff that the caller owns
- **WHEN** `engram prime` runs
- **THEN** the line counts 2 handoffs: the caller's own record and the `shared` record, and never the `private` record

#### Scenario: A handoff outside the spine scope

- **GIVEN** the overlay scope holds one record with the tag `handoff`, and the spine scope holds none
- **WHEN** `engram prime` runs in a linked worktree
- **THEN** the primer holds no handoff line

#### Scenario: The count is exact for many handoffs

- **GIVEN** the spine scope holds 150 records with the tag `handoff` that recall shows the caller
- **WHEN** `engram prime` runs, in text and in JSON
- **THEN** the line and the JSON document each give the count 150

#### Scenario: The handoff read fails

- **WHEN** the server rejects the handoff read
- **THEN** stdout is empty, stderr reports the failure, and the command exits with the CLI's exit code for that failure class

### Requirement: The digest leaves out handoff records

The recall digest SHALL leave out each record that carries the tag `handoff`, in each group. A handoff record SHALL NOT take one of the 10 places of a group. IF handoff records fill the page that prime reads for a group, so that the group holds fewer than 10 records, THEN the group SHALL end with the note that older records exist.

#### Scenario: Handoff records are left out

- **GIVEN** the spine scope holds 4 records without the tag `handoff`, and 3 newer records with it, and the caller can recall all 7
- **WHEN** `engram prime` runs, in text and in JSON
- **THEN** the repo-wide group lists the 4 records without the tag, newest first, and none of the 3 handoff records

#### Scenario: Handoffs do not shorten a full group

- **GIVEN** the spine scope holds 12 records without the tag `handoff`, and 5 newer records with it
- **WHEN** `engram prime` runs
- **THEN** the repo-wide group lists the 10 most recent records without the tag, and ends with the note that older records exist

#### Scenario: Handoffs fill the page of a group

- **GIVEN** the spine scope holds 20 records without the tag `handoff`, and 105 newer records with it
- **WHEN** `engram prime` runs, in text and in JSON
- **THEN** the repo-wide group lists the 5 most recent records without the tag, and ends with the note that older records exist

#### Scenario: A handoff in the workspace or the user scope

- **GIVEN** the overlay scope and the `user` scope each hold one record with the tag `handoff` and one record without it
- **WHEN** `engram prime` runs in a linked worktree
- **THEN** the workspace group and the user-wide group each list only the record without the tag

#### Scenario: Another caller's shared handoff

- **WHEN** the spine scope holds another caller's `shared` record with the tag `handoff`
- **THEN** the record does not appear in the digest

## MODIFIED Requirements

### Requirement: Prime emits a session primer

`engram prime` SHALL write a session primer to stdout with, in this order: a scope header, a rules index, a recall digest, the handoff line, the due line for other scopes and a pointer to the machine-readable command catalog. It SHALL only read: it SHALL NOT write to the store, start a login, prompt, or read stdin.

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

### Requirement: Recall digest

The primer SHALL list up to the 10 most recent records that recall shows the caller, per scope, without handoff records.
Each record SHALL take one line with its full `short_id` and its compact summary. The groups SHALL
be repo-wide, workspace and user-wide, in that order. The user-wide group SHALL read the `user`
scope. A record in more than one group SHALL appear only in the first of them. A full group SHALL
end with a note that older records exist. An empty group SHALL be omitted.

#### Scenario: Full spine

- **WHEN** the spine scope holds 25 records the caller can recall
- **THEN** the repo-wide group lists the 10 most recent, newest first
- **AND** the group ends with a note that search or a higher list limit reaches older records

#### Scenario: Derived states are not shown

- **WHEN** the spine scope holds an archived record, a superseded record, an expired record and a not-yet-active scheduled record
- **THEN** none of the four appears in the digest

#### Scenario: Records the caller does not own

- **WHEN** the spine scope holds another caller's `shared` record and another caller's `private` record
- **THEN** the `shared` record can appear in the digest and the `private` record never does

#### Scenario: Empty workspace overlay

- **WHEN** the overlay scope holds no record the caller can recall
- **THEN** the primer has no workspace group

#### Scenario: User-wide group

- **GIVEN** the caller owns 3 records in `user`
- **WHEN** `engram prime` runs in a repository
- **THEN** the digest has a user-wide group after the repo-wide group, and it lists the 3 records newest first

#### Scenario: Full user-wide group

- **GIVEN** the caller owns 10 records in `user`, and in a second run 9 records
- **WHEN** `engram prime` runs, in text and in JSON
- **THEN** the user-wide group of the first run ends with the note that older records exist, and the group of the second run has no note

#### Scenario: User-wide derived states and other owners

- **GIVEN** the caller owns an archived, a superseded, an expired and a not-yet-active record in `user`, and another owner owns a record in `user`
- **WHEN** `engram prime` runs
- **THEN** none of these five records appears in the digest

#### Scenario: Spine override names the user scope

- **WHEN** `engram prime --scope user` runs
- **THEN** the records of `user` appear once, in the repo-wide group, and the primer has no user-wide group

### Requirement: Primer output format

`engram prime` SHALL write the text primer by default, whether or not stdout is a terminal. With `--output json` it SHALL write one JSON document that holds the same facts: each scope with its source, the rule scopes, the rules, the digest records, the handoff count with the newest handoff, and the due count for other scopes with those scopes, or the failure of the due read. Any other `--output` value SHALL be rejected with exit code 2.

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

#### Scenario: JSON carries the handoff count

- **GIVEN** the spine scope holds two records with the tag `handoff` that recall shows the caller
- **WHEN** `engram prime --output json` runs
- **THEN** the document carries a handoff count of 2 and the full `short_id` of the newer record

#### Scenario: JSON with no handoff

- **GIVEN** the spine scope holds no record with the tag `handoff`
- **WHEN** `engram prime --output json` runs
- **THEN** the document carries a handoff count of 0 and no handoff id
