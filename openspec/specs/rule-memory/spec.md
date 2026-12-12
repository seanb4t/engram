# rule-memory Specification

## Purpose

How a rule, the normative memory category, is written and read on each lane. A rule's
visibility follows its tier: a repository or project rule is shared, and a `rule:user` rule is
private to its owner. This spec covers writing a rule over the Connect `EngramService`, the
visibility of a rule on every lane, the console's rule list and the cross-scope rule read.

## Requirements

### Requirement: A rule is stored over Connect

The Connect `EngramService` SHALL offer a `StoreRule` RPC. It takes `content`, `scope`,
`summary`, `tags` and an optional `id`. It stores the rule through the same core that the
`store_rule` MCP tool uses, and returns the rule's `id` and `short_id`. The rule's visibility SHALL follow its
tier: `shared` in `rule:repo:*` and `rule:project:*`, and private in `rule:user`. Its `actor` and
`owner` SHALL be server-set, and the response SHALL be identical in meaning to the MCP tool's.

#### Scenario: Rule stored

- **WHEN** an authenticated caller sends `StoreRule` with `scope: rule:repo:x`, a one-line `summary` and non-empty `content`
- **THEN** the rule is stored as `shared`, and the response carries its `id` and `short_id`

#### Scenario: User-tier rule stored

- **WHEN** an authenticated caller sends `StoreRule` with `scope: rule:user`, a one-line `summary` and non-empty `content`
- **THEN** the rule is stored as private, and the response carries its `id` and `short_id`

#### Scenario: Replace in place

- **WHEN** `id` names a rule the caller owns
- **THEN** the rule's content, summary and tags are replaced and its `short_id` is preserved

#### Scenario: Replace a rule the caller does not own

- **WHEN** `id` names a rule owned by another caller
- **THEN** the call fails as not found and never echoes the rule's UUID

### Requirement: StoreRule rejects the same inputs as the MCP tool

`StoreRule` SHALL reject an input with the same `field` and `hint` envelope the `store_rule` MCP
tool returns, carried as a Connect `invalid_argument` (or `out_of_range`) error.

#### Scenario: Missing summary

- **WHEN** `summary` is empty
- **THEN** the error carries `field=summary hint=required`

#### Scenario: Multi-line summary

- **WHEN** `summary` contains a newline
- **THEN** the error carries `field=summary hint=format`

#### Scenario: Summary too long

- **WHEN** `summary` exceeds 256 bytes
- **THEN** the error carries `field=summary hint=too_long`

#### Scenario: Content too large

- **WHEN** `content` exceeds 8192 bytes
- **THEN** the error carries `field=content hint=too_long`

#### Scenario: Scope with the wrong prefix

- **WHEN** `scope` is `repo:x`
- **THEN** the error carries `field=scope hint=prefix`

#### Scenario: Missing content

- **WHEN** `content` is empty
- **THEN** the error carries `field=content hint=required`

### Requirement: StoreRule is a CSRF-gated write

`StoreRule` SHALL be gated the same way every other Connect write is: a cookie-session caller
MUST present the session-bound double-submit CSRF token, and a bearer caller is exempt.

#### Scenario: Cookie session without the token

- **WHEN** a console session calls `StoreRule` without the CSRF header
- **THEN** the call is rejected before any write, with the same error the other write RPCs return in that case

#### Scenario: Bearer caller

- **WHEN** a bearer-authenticated caller calls `StoreRule`
- **THEN** no CSRF token is required and the call proceeds

#### Scenario: Anonymous caller

- **WHEN** the call carries no credential and the server has an issuer configured
- **THEN** the call fails as unauthenticated

### Requirement: A record with external origin never becomes a rule

`store_rule` and the Connect `StoreRule` RPC SHALL reject an `id` that names a record with
external origin. The error text is "a record with external origin never becomes a rule". Two
cases give a record external origin: its `origin` is `external`, or its kind and citations meet
the rule that sets `origin`. No write on any lane SHALL produce a record of category `rule` from a
record with external origin. The rejection SHALL write nothing.

#### Scenario: store_rule cannot replace a source note

- **GIVEN** the caller owns a `source` discovery with `origin` `external`
- **WHEN** the caller calls `store_rule` with `id` naming that discovery
- **THEN** the call fails with "a record with external origin never becomes a rule", and the discovery is unchanged

#### Scenario: StoreRule cannot replace an external fact

- **GIVEN** the caller owns a `fact` discovery with a `url` citation
- **WHEN** a bearer caller sends `StoreRule` with `id` naming that discovery
- **THEN** the error is a Connect `failed_precondition` with "a record with external origin never becomes a rule"

#### Scenario: A legacy external record is protected

- **GIVEN** a legacy `fact` discovery with a `url` citation and no stored `origin` key
- **WHEN** its owner calls `store_rule` with `id` naming it
- **THEN** the call fails with "a record with external origin never becomes a rule"

#### Scenario: An internal record can still be replaced

- **GIVEN** the caller owns a rule with no `origin`
- **WHEN** the caller calls `store_rule` with `id` naming that rule
- **THEN** the rule is replaced in place, as today

### Requirement: A rule's visibility follows its tier on every lane

The server SHALL store a rule in `rule:repo:*` or `rule:project:*` as `shared`. It SHALL store a
rule in `rule:user` as private. `store_rule`, `StoreRule` and `engram store-rule` SHALL apply the
same rule. A replace in place SHALL keep the visibility of the new scope.

#### Scenario: MCP store_rule in the user tier

- **WHEN** an authenticated caller calls `store_rule` with `scope: rule:user`
- **THEN** the stored rule has `visibility` private

#### Scenario: MCP store_rule in the project tier

- **WHEN** an authenticated caller calls `store_rule` with `scope: rule:project:infra`
- **THEN** the stored rule has `visibility` `shared`

#### Scenario: Replace moves a rule into the user tier

- **GIVEN** the caller owns a `shared` rule in `rule:repo:a/b`
- **WHEN** the caller calls `store_rule` with that `id` and `scope: rule:user`
- **THEN** the rule is stored in `rule:user` as private, with the same `short_id`

### Requirement: A rule's visibility cannot change

IF `set_visibility` names a rule, THEN the server SHALL reject the call with the
rule-immutability error. The rejected call SHALL NOT change the rule. IF `update_memory` names a
`shared` value that differs from the rule's tier, THEN the server SHALL reject it the same way. Connect SHALL map the
rejection to `failed_precondition`. The message SHALL say that a rule's visibility follows its
tier.

#### Scenario: Share a user-tier rule

- **GIVEN** the caller owns a rule in `rule:user`
- **WHEN** the caller calls `update_memory` with that id and `shared: true`
- **THEN** the call fails with the rule-immutability error and the rule stays private

#### Scenario: Make a repository rule private

- **GIVEN** the caller owns a rule in `rule:repo:a/b`
- **WHEN** the caller calls `update_memory` with that id and `shared: false`
- **THEN** the call fails with the rule-immutability error and the rule stays `shared`

#### Scenario: set_visibility on a user-tier rule

- **GIVEN** the caller owns a rule in `rule:user`
- **WHEN** the caller calls `set_visibility` with that id and `shared: false`
- **THEN** the call fails with the rule-immutability error

#### Scenario: Keep a user-tier rule private

- **GIVEN** the caller owns a rule in `rule:user`
- **WHEN** the caller calls `update_memory` with that id and `shared: false`
- **THEN** the call succeeds and the rule stays private

#### Scenario: Keep a repository rule shared

- **GIVEN** the caller owns a rule in `rule:repo:a/b`
- **WHEN** the caller calls `update_memory` with that id and `shared: true`
- **THEN** the call succeeds and the rule stays `shared`

#### Scenario: Another caller targets a user-tier rule

- **GIVEN** caller A owns a rule in `rule:user`
- **WHEN** authenticated caller B calls `set_visibility` with that id
- **THEN** the call fails as not found, not with the rule-immutability error

### Requirement: The console shows each rule's visibility

The console `/rules` route SHALL show each rule's stored visibility: `private` for a rule in
`rule:user` and `shared` for a rule in `rule:repo:*` or `rule:project:*`. The supersede dialog
SHALL keep naming each rule target that the server rejects.

#### Scenario: A user-tier rule shows private

- **GIVEN** the caller owns a rule in `rule:user` and can read a rule in `rule:repo:a/b`
- **WHEN** the caller opens `/rules`
- **THEN** the user-tier row shows `private` and the repository row shows `shared`

#### Scenario: Supersede of a rule names the rule

- **WHEN** the supersede dialog sends a target set that holds a rule
- **THEN** the dialog names that rule target as the reason for the rejection

### Requirement: The cross-scope rule read includes the caller's user tier

WHEN `list_rules` or `ListRules` runs with no scopes, the result SHALL hold the caller's own
`rule:user` rules beside the readable repository and project rules. The result SHALL hold no
user-tier rule of another owner. For a caller who owns a readable rule in `rule:user`,
`searched_scopes` SHALL name it. For any other caller, it SHALL NOT.

#### Scenario: Owner lists every rule

- **GIVEN** caller A owns a rule in `rule:user` and caller B owns a `shared` rule in `rule:repo:a/b`
- **WHEN** caller A calls `list_rules` with no scopes
- **THEN** the result holds both rules and `searched_scopes` names `rule:user` and `rule:repo:a/b`

#### Scenario: Another caller lists every rule

- **GIVEN** caller A owns a rule in `rule:user` and caller B owns no user-tier rule
- **WHEN** caller B calls `list_rules` with no scopes
- **THEN** the result holds no rule of caller A in `rule:user`, and `searched_scopes` does not name `rule:user`

#### Scenario: Explicit user-tier scope

- **GIVEN** caller A owns two rules in `rule:user`, one of them archived
- **WHEN** caller A calls `list_rules` with `scopes: [rule:user]`
- **THEN** the result holds only the rule that is not archived

### Requirement: store_rule replaces only a rule

IF `id` on `store_rule`, `StoreRule` or `engram store-rule` names a record of the caller that is
not a rule, THEN the server SHALL reject the call with "a replace by id never changes the category
of a record; omit id to store a new one". A target with external origin keeps its own error. The
rejected call SHALL write nothing and make no embed call. The error names no field and no hint.
Connect SHALL return `failed_precondition`, and the CLI SHALL exit with code 2.

#### Scenario: store_rule cannot replace a memory

- **GIVEN** the caller owns a private `decision` memory
- **WHEN** the caller calls `store_rule` with `id` naming that memory
- **THEN** the call fails with the category error, makes no embed call, and the memory keeps its content, category and visibility

#### Scenario: store_rule cannot replace a discovery

- **GIVEN** the caller owns a `map` discovery whose citations are all of kind `file`
- **WHEN** the caller calls `store_rule` with `id` naming that discovery
- **THEN** the call fails with the category error, and the discovery is unchanged

#### Scenario: StoreRule cannot replace a memory

- **GIVEN** the caller owns a `decision` memory
- **WHEN** a bearer caller sends `StoreRule` with `id` naming that memory
- **THEN** the error is a Connect `failed_precondition` with the category error text, and the memory is unchanged

#### Scenario: engram store-rule reports the category error

- **WHEN** a logged-in user runs `engram store-rule --id` with the id of a `decision` memory
- **THEN** stderr carries the category error text and the command exits with code 2

#### Scenario: A hidden memory is protected from store_rule

- **GIVEN** the caller owns four memories: one archived, one superseded, one expired and one scheduled
- **WHEN** the caller calls `store_rule` with `id` naming each of them
- **THEN** each call fails with the category error, and each memory is unchanged

#### Scenario: A memory of another owner reads as not found to store_rule

- **GIVEN** another caller owns a `shared` `decision` memory
- **WHEN** the caller calls `store_rule` with the `short_id` of that memory
- **THEN** the call fails as not found, in the same form as a nonexistent id, and never echoes the UUID

#### Scenario: A target with external origin keeps its own error

- **GIVEN** the caller owns a `source` discovery
- **WHEN** the caller calls `store_rule` with `id` naming that discovery
- **THEN** the call fails with "a record with external origin never becomes a rule"

#### Scenario: A rule is still replaced by id

- **GIVEN** the caller owns a rule
- **WHEN** the caller calls `store_rule` with the `short_id` of that rule
- **THEN** the rule has the new content and keeps its `id` and `short_id`

#### Scenario: store_rule still creates a rule at a new id

- **WHEN** the caller calls `store_rule` with a UUID that names no record
- **THEN** the rule is stored under that UUID

### Requirement: A concurrent write never lets store_rule replace another record

WHEN a record appears under the `id` of a `store_rule` call after the server checked that `id`, the
server SHALL decide again on the stored record before it writes. A record of the caller that is
not a rule SHALL give the category error, or the external-origin error if it has external origin.
A record of another owner SHALL give not found, in the form that names only the caller's own
input. No such call SHALL change the stored record.

#### Scenario: A memory appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `decision` memory of the caller lands under that UUID before the write
- **THEN** the call fails with the category error, and the memory is unchanged

#### Scenario: A rule of another owner appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a rule of another owner lands under that UUID before the write
- **THEN** the call fails as not found, and the rule of the other owner is unchanged

#### Scenario: A source appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `source` discovery of the caller lands under that UUID before the write
- **THEN** the call fails with "a record with external origin never becomes a rule", and the discovery is unchanged

#### Scenario: A memory of another owner appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `decision` memory of another owner lands under that UUID before the write
- **THEN** the call fails as not found, not with the category error, and the memory is unchanged

#### Scenario: A source of another owner appears under the id of a store_rule call

- **GIVEN** `store_rule` with a UUID that names no record passed the first check
- **WHEN** a `source` discovery of another owner lands under that UUID before the write
- **THEN** the call fails as not found, not with the external-origin error, and the discovery is unchanged

### Requirement: list_rules states where rules are enforced

The `list_rules` MCP tool description SHALL end with one sentence that the client capability
registry renders. The sentence SHALL name each client whose `rule-judge` level is `supported`, or
SHALL state that no client enforces rules at tool time. The tools reference page and the Rules
section of the `curating-memory` skill SHALL carry the same sentence in an anchored region.

#### Scenario: No client enforces rules

- **WHEN** no client declares `rule-judge` as `supported` and a client lists the MCP tools
- **THEN** the `list_rules` description says that no client enforces rules at tool time and that the agent must follow them itself

#### Scenario: Description and reference agree

- **WHEN** a contributor runs `task surfaces:gen`
- **THEN** the sentence in `reference/tools.md` and in the `curating-memory` skill equals the sentence in the `list_rules` description byte for byte

#### Scenario: Input schema unchanged

- **WHEN** a client lists the MCP tools after this change
- **THEN** the `list_rules` input schema is the same as before this change
