# user-scope-tier Specification

## Purpose

The user tier sits above the repository spine. It holds the rules, memories and discoveries that
apply in every repository of one owner. This capability defines its scope strings, the writes
that accept them, and the rule that only the owner can read a user-tier record.

## Requirements

### Requirement: Three exact scope strings name the user tier

The server SHALL treat exactly three scope strings as the user tier: `user` for a memory,
`rule:user` for a rule and `discovery:user` for a discovery. `store_memory`, `schedule_memory`
and `supersede_memory` SHALL accept `user`. `store_rule` SHALL accept `rule:user`.
`store_discovery` SHALL accept `discovery:user`. The Connect RPC and the CLI verb of each write
SHALL accept the same value.

#### Scenario: A preference in the user tier

- **WHEN** an authenticated caller calls `store_memory` with `scope: user` and `category: preference`
- **THEN** the record is stored with `scope` `user`, `owner` set to the caller's owner value and `visibility` private

#### Scenario: A rule in the user tier

- **WHEN** an authenticated caller calls `store_rule` with `scope: rule:user`, a one-line `summary` and non-empty `content`
- **THEN** the rule is stored with `scope` `rule:user` and the response carries its `id` and `short_id`

#### Scenario: A discovery in the user tier

- **WHEN** an authenticated caller calls `store_discovery` with `scope: discovery:user`, a valid `kind` and one citation
- **THEN** the discovery is stored with `scope` `discovery:user` and `visibility` private

#### Scenario: A scheduled record in the user tier

- **WHEN** an authenticated caller calls `schedule_memory` with `scope: user` and a `not_before` one hour ahead
- **THEN** the record is stored and stays hidden from the owner's recall until `not_before`

### Requirement: A user-tier scope takes no tail

The prefixes `user:`, `rule:user:` and `discovery:user:` are tailed user-tier forms. IF a write
names a scope with a tailed form, THEN the server SHALL reject it with `field=scope hint=format`.
The rejection SHALL come before any embed or write. Connect SHALL carry the same envelope as
`invalid_argument`, and the CLI SHALL exit 2 with it.

#### Scenario: Memory scope with a tail

- **WHEN** a caller calls `store_memory` with `scope: user:dotfiles`
- **THEN** the error carries `field=scope hint=format` and no record is stored

#### Scenario: Rule scope with a tail

- **WHEN** a caller calls `store_rule` with `scope: rule:user:vcs`
- **THEN** the error carries `field=scope hint=format` and no record is stored

#### Scenario: Discovery scope with a tail

- **WHEN** a caller calls `store_discovery` with `scope: discovery:user:golang`
- **THEN** the error carries `field=scope hint=format` and no record is stored

#### Scenario: Same rejection on Connect

- **WHEN** a caller sends `StoreMemory` over Connect with `scope: user:dotfiles`
- **THEN** the call fails with Connect code `invalid_argument` and the message carries `field=scope hint=format`

#### Scenario: A scope that only starts with the word user

- **WHEN** a caller calls `store_memory` with `scope: username-service`
- **THEN** the record is stored, because the scope is not `user` and does not start with `user:`

#### Scenario: A prefix with an empty tail

- **WHEN** a caller calls `store_memory` with `scope: user:`, or `store_discovery` with `scope: discovery:user:`
- **THEN** the error carries `field=scope hint=format` and no record is stored

#### Scenario: A record that already carries a tailed scope

- **GIVEN** caller A owns a `shared` record in `user:dotfiles` that was stored before this change
- **WHEN** authenticated caller B calls `list_memory` with `scope: user:dotfiles`
- **THEN** the result holds that record, because a tailed scope is not a user-tier scope

### Requirement: Only the owner can read a user-tier record

A user-tier record SHALL be readable only by the caller whose owner value equals the record's
`owner`. When the stored `visibility` is `shared`, this SHALL still hold. Every read tool SHALL
apply it, and so SHALL its Connect RPC and its CLI verb. The read tools are `search_memory`,
`list_memory`, `list_rules`, `search_discovery`, `list_scheduled`, `related_memories`,
`list_tags` and `get_memory`.

#### Scenario: Another caller searches the user scope

- **GIVEN** caller A owns a record in `user`
- **WHEN** authenticated caller B calls `search_memory` with `scope: user`
- **THEN** the result holds no record of caller A

#### Scenario: Shared records in the rule and discovery user tier

- **GIVEN** caller A owns a record in `rule:user` and a record in `discovery:user`, each with stored `visibility` `shared`
- **WHEN** authenticated caller B calls `list_rules` with no scopes, `search_discovery` with `scope: discovery:user`, and `get_memory` with the short id of each record
- **THEN** neither list holds a record of caller A, and each `get_memory` call fails as not found

#### Scenario: Another caller fetches the record by id

- **GIVEN** caller A owns a record in `rule:user` with short id S
- **WHEN** authenticated caller B calls `get_memory` with S
- **THEN** the call fails as not found and the error never echoes the record's UUID

#### Scenario: A user-tier record stored shared before this change

- **GIVEN** caller A owns a record in `user` whose stored `visibility` is `shared`
- **WHEN** authenticated caller B calls `list_memory` with `cross_spine: true`
- **THEN** the result holds no record of caller A and `searched_scopes` does not name `user` for that record

#### Scenario: Derived states for the owner

- **GIVEN** caller A owns four records in `user`: one archived, one superseded, one expired and one not yet revealed
- **WHEN** caller A calls `list_memory` with `scope: user`
- **THEN** none of the four appears, and each is still returned to caller A by `get_memory`

#### Scenario: Derived states for another caller

- **GIVEN** caller A owns four records in `user`: one archived, one superseded, one expired and one not yet revealed
- **WHEN** authenticated caller B calls `get_memory` with the id of each
- **THEN** each call fails as not found

#### Scenario: Auth disabled

- **GIVEN** the server runs with no OIDC issuer
- **WHEN** the anonymous caller stores a record in `user` and then lists `user`
- **THEN** the list holds that record, because every anonymous record is in one owner bucket

### Requirement: A user-tier record never becomes shared

This requirement covers `set_visibility` and `update_memory`. IF a call asks to make a
user-tier memory or discovery `shared`, THEN the server SHALL reject it with
`field=shared hint=not_applicable`. The rejected call SHALL NOT change the record. A request for `private` on a user-tier record SHALL succeed and change
nothing.

#### Scenario: set_visibility shared on a user-tier memory

- **GIVEN** the caller owns a record in `user`
- **WHEN** the caller calls `set_visibility` with that id and `shared: true`
- **THEN** the error carries `field=shared hint=not_applicable` and the record stays private

#### Scenario: update_memory shared on a user-tier discovery

- **GIVEN** the caller owns a record in `discovery:user`
- **WHEN** the caller calls `update_memory` with that id and `shared: true`
- **THEN** the error carries `field=shared hint=not_applicable` and no field of the record changes

#### Scenario: Same rejection from the CLI

- **GIVEN** the caller owns a record in `user` with short id S
- **WHEN** the caller runs `engram set-visibility S --shared`
- **THEN** the command exits 2 and stderr carries `field=shared hint=not_applicable`

#### Scenario: Private stays private

- **GIVEN** the caller owns a record in `user`
- **WHEN** the caller calls `set_visibility` with that id and `shared: false`
- **THEN** the call succeeds and the record stays private

#### Scenario: Another caller tries to share the record

- **GIVEN** caller A owns a record in `user`
- **WHEN** authenticated caller B calls `set_visibility` with that id and `shared: true`
- **THEN** the call fails as not found, the same as for an id that does not exist

### Requirement: Cross-spine coverage names the user tier only for its owner

WHEN a cross-spine read reports `searched_scopes`, the list SHALL name a user-tier scope only
for its owner. The caller must own at least one readable record in that scope. When other owners
hold records in a user-tier scope, a caller who owns none there SHALL NOT see that scope.

#### Scenario: Owner sees the user scope

- **GIVEN** caller A owns a record in `user` and a record in `repo:a/b`
- **WHEN** caller A calls `search_memory` with `cross_spine: true`
- **THEN** `searched_scopes` names both `user` and `repo:a/b`

#### Scenario: Another caller does not see it

- **GIVEN** caller A owns a record in `user` and caller B owns no user-tier record
- **WHEN** authenticated caller B calls `search_memory` with `cross_spine: true`
- **THEN** `searched_scopes` does not name `user`

### Requirement: The user tier stays private under any sequence of operations

The named operations are the store, schedule, supersede, update, visibility, archive, restore
and delete tools. Two authenticated owners run any sequence of them. After each step, no read by
one owner SHALL return a user-tier record of the other owner, in any derived state. No step SHALL
store a user-tier memory or discovery as `shared`.

#### Scenario: Random operation sequence

- **WHEN** owners A and B run a random sequence of the named operations on user-tier and repository scopes
- **THEN** after each step, a read by A or by B returns only two kinds of record: records that the caller owns, and `shared` records outside the user tier

### Requirement: A duplicate rule moves to the user tier only by consent

The `curating-memory` skill SHALL tell the agent how to move a rule that repeats across
repositories into `rule:user`. The agent SHALL propose one rule at a time and SHALL act only after
the user agrees in the conversation. The move SHALL store the rule in `rule:user` with
`store_rule` and then archive each repository copy with `archive_memory`. No tool, RPC, CLI verb
or migration step SHALL move records between tiers.

#### Scenario: The skill names the consented move

- **WHEN** a reader opens the `curating-memory` skill
- **THEN** it tells the agent to propose one move per rule, to wait for the user's yes, to store the rule in `rule:user` and then to archive each repository copy

#### Scenario: No surface moves records between tiers

- **WHEN** a reader lists the MCP tools, the Connect RPCs and the CLI verbs with `engram catalog`
- **THEN** no entry moves records between tiers
