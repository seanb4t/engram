# Spec Delta

## MODIFIED Requirements

### Requirement: Rules index

The primer SHALL list every rule in `rule:repo:<repo-id>` and in `rule:user`. When
`ENGRAM_PROJECT` is set, it SHALL also list every rule in `rule:project:<ENGRAM_PROJECT>`. Each rule SHALL take one line with its full
`short_id`, its summary and its tags, and no rule content. When no rule is found, the primer SHALL
omit the rules section.

#### Scenario: Repository and project rules

- **WHEN** `ENGRAM_PROJECT` is `selfhosted-cluster` and both rule scopes hold rules
- **THEN** the rules index has one line per rule from both scopes, each with the rule's full `short_id`, summary and tags

#### Scenario: User-tier rules in every repository

- **GIVEN** the caller owns one rule in `rule:user`
- **WHEN** `engram prime` runs in two different repositories
- **THEN** each primer lists that rule, and each scope header names `rule:user` among the rule scopes

#### Scenario: A server that predates the user tier

- **GIVEN** the server rejects `rule:user` with `field=scopes hint=prefix`
- **WHEN** `engram prime` runs in a repository
- **THEN** the primer lists the repository and project rules, omits `rule:user` from the scope header, and exits 0

#### Scenario: Another owner's user-tier rule

- **GIVEN** another owner owns a rule in `rule:user`
- **WHEN** the caller runs `engram prime`
- **THEN** the rules index does not list that rule

#### Scenario: No rules

- **WHEN** no rule scope holds a rule
- **THEN** the primer has no rules section

### Requirement: Recall digest

The primer SHALL list up to the 10 most recent records that recall shows the caller, per scope.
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

## ADDED Requirements

### Requirement: Hook fallback names the user tier

WHEN the session-start hook injects its fallback text, the text SHALL name `user` among the
scopes to recall and `rule:user` among the rule scopes. No guidance text of the hook, with the
primer or with the fallback, SHALL say that every rule is shared.

#### Scenario: Binary missing

- **WHEN** a session starts in a repository and `engram` is not on `PATH`
- **THEN** the injected context tells the agent to call `list_memory` for the spine and for `user`
- **AND** it tells the agent to call `list_rules` with `rule:user` among its scopes
- **AND** the injected context does not say that rules are always shared

#### Scenario: Primer guidance

- **WHEN** a session starts in a repository and `engram prime` succeeds
- **THEN** the guidance that the hook adds after the primer does not say that rules are always shared
