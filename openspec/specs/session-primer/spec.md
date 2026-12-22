# session-primer Specification

## Purpose

Defines `engram prime`, the session primer that gives an agent its memory scope, the repository's rules index and a bounded recall digest in one read, and how the plugin's session-start hook uses it and falls back when it cannot.

## Requirements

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

### Requirement: Scope header states the scope and its source

The primer SHALL start with a line `Memory spine scope: <scope>` and a line naming the source of that scope: `--scope`, `ENGRAM_SCOPE`, `git origin remote`, or the repository-directory-name fallback. When an overlay is derived, it SHALL add `Memory workspace scope: <scope>` and its source. It SHALL name the rule scopes it read.

#### Scenario: Scope derived from the origin remote

- **WHEN** `engram prime` runs without `--scope` or `ENGRAM_SCOPE` in a clone whose `origin` remote is `git@github.com:org/repo.git`
- **THEN** the header contains `Memory spine scope: repo:github.com/org/repo` and names `git origin remote` as its source

#### Scenario: Directory-name fallback is flagged

- **WHEN** `engram prime` runs without an override in a clone named `myrepo` that has no `origin` remote
- **THEN** the header contains `Memory spine scope: repo:myrepo`, names the repository directory name as its source, and states that this is probably not a scope on the server

#### Scenario: Linked worktree

- **WHEN** `engram prime` runs without an override in the linked worktree `feat` of that clone
- **THEN** the header also contains `Memory workspace scope: repo:github.com/org/repo:ws:feat` and names the linked worktree as its source

### Requirement: Scope override precedence

`--scope` SHALL take precedence over `ENGRAM_SCOPE`, and either SHALL take precedence over the derived scope. An overridden scope SHALL be used exactly as given, with no overlay derived. When the scope has the form `repo:<repo-id>[...]`, the repository rule scope SHALL be `rule:repo:<repo-id>`.

#### Scenario: Flag wins over the environment

- **WHEN** `ENGRAM_SCOPE` is `repo:a/b` and `engram prime --scope repo:c/d` runs in a linked worktree
- **THEN** the spine scope is `repo:c/d`, its source is `--scope`, and the primer has no workspace scope

#### Scenario: Environment variable alone

- **WHEN** `ENGRAM_SCOPE` is `repo:a/b` and `engram prime` runs without `--scope`
- **THEN** the spine scope is `repo:a/b` and its source is `ENGRAM_SCOPE`

#### Scenario: Override names a workspace scope

- **WHEN** `engram prime --scope repo:github.com/org/repo:ws:feat` runs
- **THEN** the spine scope is `repo:github.com/org/repo:ws:feat` and the repository rule scope is `rule:repo:github.com/org/repo`

#### Scenario: Override outside a repository

- **WHEN** `engram prime --scope repo:github.com/org/repo` runs outside any git repository
- **THEN** the primer uses `repo:github.com/org/repo` and includes the rules index and the recall digest

### Requirement: Rejected scope values

Before any server call, `engram prime` SHALL reject an empty or blank `--scope`, and a `--scope` or `ENGRAM_SCOPE` that starts with `rule:` or `discovery:`, with exit code 2 and a message that names the flag or variable. A scope the server rejects SHALL be reported with the server's `field=` and `hint=` envelope unchanged.

#### Scenario: Explicitly empty flag

- **WHEN** `engram prime --scope ""` runs
- **THEN** the command exits 2, its stderr names `--scope`, and stdout is empty

#### Scenario: Rule scope passed as the memory scope

- **WHEN** `engram prime --scope rule:repo:github.com/org/repo` runs
- **THEN** the command exits 2, its stderr names `--scope` and says that the rule scope is derived from the memory scope, and no server call is made

#### Scenario: Rule scope in the environment

- **WHEN** `ENGRAM_SCOPE` is `discovery:repo:github.com/org/repo` and `engram prime` runs without `--scope`
- **THEN** the command exits 2 and its stderr names `ENGRAM_SCOPE`

#### Scenario: Server rejects the scope

- **WHEN** the server rejects the scope that `engram prime` sends with `field=scope` and a hint code
- **THEN** stderr carries that `field=scope hint=<code>` envelope unchanged, stdout is empty, and the command exits 2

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

### Requirement: Prime outside a repository

When no scope override is given and no scope can be derived, `engram prime` SHALL write a primer that states that no scope was derived and that `--scope` sets one, SHALL make no server call, and SHALL exit 0.

#### Scenario: Not a git repository

- **WHEN** `engram prime` runs in `/tmp/scratch` without `--scope` or `ENGRAM_SCOPE`
- **THEN** stdout states that no scope was derived and names `--scope`, there is no rules index and no recall digest, no server call is made, and the command exits 0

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

### Requirement: Session-start hook uses the primer

In a git repository, when the `engram` binary is on `PATH`, the session-start hook SHALL run `engram prime` from the session's working directory with a bounded timeout. When prime exits 0 with output, the hook SHALL inject that primer together with its guidance on store precedence and memory capture, and SHALL NOT tell the agent to call `list_memory` or `list_rules` at startup.

#### Scenario: Primer available

- **WHEN** a session starts in a repository, `engram` is on `PATH`, and `engram prime` exits 0 with a primer
- **THEN** the injected context holds that primer, including its `Memory spine scope:` line, and the store-precedence and capture guidance, and holds no instruction to call `list_memory` or `list_rules`

### Requirement: Session-start hook falls back

The hook SHALL inject today's instruction text, with scopes from its own derivation, when the `engram` binary is missing, when `engram prime` exits non-zero, when it does not finish within the hook's prime timeout, or when it writes nothing. The hook SHALL finish within its configured time limit and SHALL NOT fail the session start. Outside a git repository it SHALL inject nothing, as before.

#### Scenario: Binary missing

- **WHEN** a session starts in a repository and `engram` is not on `PATH`
- **THEN** the injected context is the instruction text that tells the agent to call `list_memory` and `list_rules`, with the hook's derived scopes

#### Scenario: No credential

- **WHEN** `engram prime` exits 3 because no credential is available
- **THEN** the hook injects the instruction text

#### Scenario: Older binary without prime

- **WHEN** the installed `engram` has no `prime` command and exits non-zero
- **THEN** the hook injects the instruction text

#### Scenario: Prime does not finish in time

- **WHEN** `engram prime` has not finished when the hook's prime timeout expires
- **THEN** the hook stops waiting for it, injects the instruction text, and finishes within the hook's configured time limit

#### Scenario: Outside a repository

- **WHEN** a session starts outside any git repository
- **THEN** the hook injects nothing and exits 0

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

### Requirement: Prime takes a client name

`engram prime` SHALL accept `--client <id>` and `ENGRAM_CLIENT`, where `<id>` is a client id of
the client capability registry. `--client` SHALL take precedence over `ENGRAM_CLIENT`. An empty
`ENGRAM_CLIENT` SHALL mean that no client is named. Before any server call, prime SHALL reject a
value that is not a declared client id.

#### Scenario: Flag wins over the environment

- **WHEN** `ENGRAM_CLIENT` is `codex` and `engram prime --client claude-code` runs
- **THEN** the primer is written for `claude-code`

#### Scenario: Unknown client in the flag

- **WHEN** `engram prime --client cursor` runs
- **THEN** the command exits 2 with `field=client hint=enum` and makes no server call
- **AND** stderr names `--client` and lists the declared client ids, and stdout is empty

#### Scenario: Unknown client in the environment

- **WHEN** `ENGRAM_CLIENT` is `Claude` and `engram prime` runs without `--client`
- **THEN** the command exits 2 with `field=client hint=enum` and its stderr names `ENGRAM_CLIENT`

#### Scenario: Explicitly empty flag

- **WHEN** `ENGRAM_CLIENT` is `codex` and `engram prime --client ""` runs
- **THEN** the command exits 2 with `field=client hint=enum`, makes no server call, and its stderr names `--client`

#### Scenario: Blank variable

- **WHEN** `ENGRAM_CLIENT` is a single space and `engram prime` runs without `--client`
- **THEN** the command exits 2 with `field=client hint=enum` and its stderr names `ENGRAM_CLIENT`

#### Scenario: Empty variable

- **WHEN** `ENGRAM_CLIENT` is set to an empty string and `engram prime` runs without `--client`
- **THEN** prime treats the run as a run with no client name

### Requirement: The primer states rule enforcement

WHEN the primer writes a Rules section, it SHALL write one enforcement line under the heading.
The exception is a named client with `rule-judge` at `supported`. The line SHALL say
that this client does not enforce the rules at tool time and that the agent must follow them
itself. With no client named, the line SHALL say that the client is not known to enforce rules.

#### Scenario: Claude Code today

- **WHEN** `engram prime --client claude-code` runs in a repository that has two rules
- **THEN** the line under the Rules heading says that `claude-code` does not enforce these rules at tool time

#### Scenario: No client named

- **WHEN** `engram prime` runs without a client name in a repository that has rules
- **THEN** the line under the Rules heading says that this client is not known to enforce rules

#### Scenario: No rules

- **WHEN** no rule scope that prime reads holds a rule, `rule:user` included
- **THEN** the primer has no Rules section and no enforcement line

#### Scenario: Client that enforces rules

- **WHEN** a later release declares `rule-judge` as `supported` for the named client
- **THEN** the primer writes the Rules section with no enforcement line

#### Scenario: JSON primer

- **WHEN** `engram prime --client claude-code --output json` runs in a repository that has rules
- **THEN** the document holds `client` with the value `claude-code`, and `rule_enforcement` with the declared `rule-judge` level and the same line as the text primer

#### Scenario: JSON primer with no client named

- **WHEN** `engram prime --output json` runs without a client name in a repository that has rules
- **THEN** `client` is an empty string, and `rule_enforcement` holds the level `unknown` and the line of the text primer

#### Scenario: JSON primer with no rules

- **WHEN** `engram prime --output json` runs and the primer lists no rule, or runs outside a repository
- **THEN** `rule_enforcement` is `null`, and `client` holds the named client or an empty string

### Requirement: The session-start hook names its client

The session-start hook SHALL run `engram prime` with `ENGRAM_CLIENT` set to `claude-code` in the
environment of that one process. Its fallback text SHALL carry the same enforcement line that
prime writes for `claude-code`, directly before its rules instruction.

#### Scenario: Primer path

- **WHEN** the hook runs `engram prime` in a git repository
- **THEN** the prime process sees `ENGRAM_CLIENT=claude-code`, and the injected primer carries the enforcement line

#### Scenario: Older binary

- **WHEN** the `engram` binary on `PATH` predates `ENGRAM_CLIENT`
- **THEN** prime ignores the variable, exits 0, and the hook injects its primer as before

#### Scenario: Fallback path

- **WHEN** the `engram` binary is missing and the repository has a rule scope
- **THEN** the fallback text carries the enforcement line for `claude-code` before its `list_rules` instruction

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
