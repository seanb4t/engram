# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/user-scope-tier/spec.md`, the
`specs/rule-memory/spec.md` delta and the `specs/session-primer/spec.md` delta.

- `validRuleScope` in `internal/server/rules.go` accepts only `rule:repo:<tail>` and
  `rule:project:<tail>` with a non-empty tail. `validateStoreRule` and `listRuleRecords` use it,
  and `ruleScopeCoverage` filters `searched_scopes` with it.
- `deps.storeRule` in `internal/server/rules.go` sets `Visibility: "shared"` on every rule.
- `validateStoreDiscovery` in `internal/server/tools.go` checks only the `discovery:` prefix.
  `validateStoreArgs` checks only that a memory scope is not empty. A memory scope is free text.
- `deps.storeDiscovery` and the memory writes store no visibility, so the record is private.
- The read filter is `Store.ownerOrSharedCondition` in `internal/store/store.go`:
  `owner == caller OR visibility == "shared"`, each bucket allowed by `PDP.DecideBucket`.
  `ownerScopeFilter`, `listFilter` and `Store.ListScopes` build on it. The id-addressed reads
  (`GetReadable`, `getWritable`) call `Store.decideRecord`. It evaluates the Cedar corpus in
  `internal/authz/policies` with the record's owner, category, visibility and scope.
- `internal/authz/policies/shared_read.cedar` grants `read` on any `shared` record to any caller
  with a non-empty owner. `own_records.cedar` grants every action to the owner.
- The rule guards: `deps.setVisibility` rejects any visibility change on a rule, and
  `deps.updateMemory` rejects `shared: false` on a rule. Both return `errRuleImmutable` ("rules
  are always shared") from `internal/server/identity.go`, which Connect maps to
  `failed_precondition`. `validateSupersedeTargetState` rejects a rule as a supersede target.
- `primeRuleScopes` in `cmd/engram/prime.go` builds `rule:repo:<id>` from the spine and adds
  `rule:project:<ENGRAM_PROJECT>`. `fetchPrimeRecall` lists the spine and the overlay and
  removes a record of the overlay that is also in the spine.
- `Scopes.Spine` in `internal/scope/scope.go` derives `repo:<RepoID>` on the client.
- The `/rules` route in `ui/src/routes/rules/+page.svelte` renders a fixed `shared` chip on every
  row. `Memory.visibility` (proto field 13) already reaches the console.
- `policyFiles` in `internal/authz/policies.go` names each embedded policy file. `loadDefault`
  loads only the files that the map names.
- `errRuleImmutable` also backs the supersede rule rejection in
  `validateSupersedeTargetState`. The console supersede dialog parses that text with `RULE_RE` in
  `ui/src/lib/curation/supersede-rejection.ts`.
- ADR `engram-iedk` records that rules are always shared.
- The prefix rejection text of `validateStoreRule` and of `listRuleRecords`, and the `--scope`
  usage of `engram store-rule` and `engram rules`, name only `rule:repo` and `rule:project`.
- `HintNotApplicable` is one of four cross-field hints. `conditionalsweep_test.go` requires each
  rejection with it to come from a declared rule in `internal/surfaces/rules.go`.

## Goals / Non-Goals

**Goals:**

- One definition of the user tier, used by the server writes, the read filter, the Cedar policy,
  the primer and the hook.
- An owner-only user tier that holds even for a record that is stored `shared` by mistake.
- No new payload key, no migration and no new proto field.

**Non-Goals:**

- A per-owner scope string. The owner field already says whose record it is.
- A change to how a scoped `search_memory` or `list_memory` selects records.
- A tool that moves records between tiers.

## Decisions

### D1: The scope strings are `user`, `rule:user` and `discovery:user`

Each family gets one exact string with no tail. The owner field isolates one owner's user tier
from another's, as it already isolates private records in a repository scope.

Reasons:

- A client can name the scope with no knowledge of its owner-claim value. `engram prime` and the
  hook do not know that value, and they must add `rule:user` in every repository.
- No owner value (often an email address) appears in a scope string. Scope strings reach
  `searched_scopes`, traces, logs and the console.
- `engram migrate-remap-owner` keeps working. It rewrites `owner` and leaves `scope` alone, so a
  per-owner scope string goes stale after an IdP change.
- The family prefixes stay as they are: `rule:` for rules and `discovery:` for discoveries. The
  memory spine `repo:<id>` gets the sibling `user`.

A user-tier scope takes no tail. A write that names `user:<x>`, `rule:user:<x>` or
`discovery:user:<x>` fails with `field=scope hint=format`. A tail adds a topic scope inside the
user tier, and the owner's direction of 2026-12-01 rules out topic scopes. Tags already group
records inside one scope.

The constants and two pure helpers go in `internal/scope`: `IsUserTier(scope)` for the three
exact strings, and `UserTierTail(scope)` for a tailed form. `UserTierTail` is a prefix match on
`user:`, `rule:user:` and `discovery:user:`, and an empty tail also matches. The scope `user:`
is a tailed form, not a fourth user-tier string. Server, store and CLI import them.

- Alternative: `rule:user:<owner>`. Rejected for the four reasons above.
- Alternative: `rule:global` or `rule:me`. Rejected. `global` reads as shared by everyone, and
  `me` names nothing in the memory family.
- Alternative: a `tier` payload key beside `scope`. Rejected. It adds a payload key, a migration
  and a second axis that every read must combine with scope.

### D2: A rule's visibility follows its tier

`deps.storeRule` sets `Visibility` to private (the empty string) for `rule:user` and to `shared`
for the repository and project tiers. `validRuleScope` accepts `rule:user`. A replace in place
takes the visibility of the new scope, because `storeRule` writes the whole record.

`errRuleImmutable` keeps its sentinel and its Connect mapping. Its text changes to "a rule's
visibility follows its tier". The supersede rule rejection stops using it. A new sentinel
`errRuleNotSupersedable` with the text "rules cannot be superseded" backs that rejection, and
`connectError` maps it to `failed_precondition` as before. `RULE_RE` in
`ui/src/lib/curation/supersede-rejection.ts` and its test change to the new text. The console is
embedded in the server binary, so the parser and the text ship together.

The prefix rejections of `validateStoreRule` and `listRuleRecords` and the `--scope` usage of
`engram store-rule` and `engram rules` name `rule:user` too. This change amends ADR
`engram-iedk`: a note in that ADR names #1077 and the user tier. `deps.updateMemory` rejects a `shared` value that differs from the
tier's value. Today it rejects only `shared: false`. `deps.setVisibility` keeps rejecting any
change on any rule. It reads the record with `GetReadable` first, and D3 makes another owner's
user-tier rule unreadable, so that caller gets not found, not the immutability error.

- Alternative: keep one sentinel with a neutral text for both rejections. Rejected. The text
  then says nothing useful to either caller, and the console parser changes anyway.
- Alternative: let the owner choose a rule's visibility. Rejected. Sharing user-tier records is
  out of scope, and the repository tier must stay shared.

### D3: Owner-only reads through the filter and the policy

Two places change, and they must agree.

1. Store filter. `Store.ownerOrSharedCondition` builds the shared bucket as
   `visibility == "shared" AND NOT scope IN (user, rule:user, discovery:user)`. The own bucket
   is unchanged. Every list, search, scope and tag read that builds on it inherits the rule.
2. Cedar. A new policy `internal/authz/policies/user_tier_private.cedar` forbids every action
   when `resource.scope` is one of the three strings and `resource.owner != principal.owner`.
   The id-addressed reads get the rule through `Store.decideRecord`. The file gets an entry
   `user-tier-private` in `policyFiles`, or `loadDefault` never loads it. The policy compares
   `resource.scope` with each of the three strings by `==`, joined by `||`. It does not use `in`
   on a string set, because a policy that errors at evaluation is skipped.

`PDP.DecideBucket` probes with an empty scope, so the bucket decisions do not change. The scope
exclusion is a fixed part of the shared bucket filter, like the visibility match itself.

When auth is disabled, the anonymous bucket keeps its records. The forbid compares the owners
with `!=`, and the owner is `""` on both sides.

- Alternative: rely on the write guards alone (D4). Rejected. A record stored `shared` in scope
  `user` before this change becomes readable by every owner. Task 1.1 counts such records, but a
  read rule costs one condition and closes the gap for good.
- Alternative: express the rule only in Cedar. Rejected. The list and search reads use a Qdrant
  filter, not a per-record decision, so Cedar alone does not reach them.

### D4: The write guard for user-tier memories and discoveries

A new conditional rule `user-tier-not-shareable` in `internal/surfaces/rules.go` has field
`shared`, hint `not_applicable` and the sentence "a user-tier record stays private". It is raised
through `conditionalErrf(classPrecondition, rule)` in `deps.setVisibility` and
`deps.updateMemory`, after the owner gate and before any write. The rule check runs first for a
rule (D2). A `shared: false` request on a user-tier record passes through and changes nothing.

`task surfaces:gen` rewrites only the anchored regions that `ruleTargets` in
`internal/surfacesgen/main.go` registers. The change adds a `ruleTargets` entry for the new rule
where an anchored region exists, and edits the rest by hand: the jsonschema tags of
`updateArgs.Shared` and `setVisibilityArgs.Shared`, and the `--shared` usage of
`engram set-visibility` and `engram update`, which reads the sentence through
`surfaces.RuleByID`. Any proto comment change is comments only.

- Alternative: a new hint code such as `user_tier_private`. Rejected. The agent's action is the
  same as for any `not_applicable`: drop the field. A new code adds a wire contract value for no
  new behavior.
- Alternative: return `errRuleImmutable` for memories too. Rejected. Its text and its lack of a
  field envelope fit rules only, and the spec rule asks for a `field` and a `hint`.

### D5: The tail check on writes

`validateStoreArgs`, `validateStoreDiscovery` and `validateStoreRule` call `scope.UserTierTail`
after the required check and before the prefix check. A hit returns
`argErrf(classMalformed, HintFormat, "scope", ...)`. `supersede_memory` and `schedule_memory`
reach the same check through `validateStoreArgs`. Connect reaches it through the same core
methods, so the lanes agree without new code.

### D6: The primer and the hook

When the spine is set, `primeRuleScopes` appends `rule:user` after the repository and project
scopes. `fetchPrimeRecall` reads `rule:user` in its own `ListRules` call, in parallel with the
others. If that call fails with `invalid_argument` and `field=scopes`, an older server is
answering: the primer drops `rule:user` from the rules index and the scope header, and goes on.
Any other failure fails the primer, as today. `fetchPrimeRecall` lists `user` with `primeDigestLimit` in parallel with the spine and the
overlay, and removes a record that is already in an earlier group. When the spine itself is
`user`, it skips the user-wide read. The text and JSON renderers add the user-wide group after
the workspace group. The JSON key is `memories.user`, beside `memories.spine` and `memories.overlay`.

The hook's `_rule_scopes` in `skill/engram/hooks/session-start-memory-recall` appends
`rule:user`, and `_fallback_context` names `user` as a scope to list. The hook's guidance texts,
`PRIMER_GUIDANCE` and the fallback text, drop "always-shared" and say that repository rules are
shared and user rules are private.

Outside a repository the primer stays as it is: no scope, no server call (Not covered).

### D7: The console `/rules` route

The row trailing chip renders `private` or `shared` from `Memory.visibility`, through the same
`Badge` the route uses now. The header comment and the route's test drop "always-shared". The supersede dialog parser
changes as D2 says. The
scope grouping is unchanged, so `rule:user` forms its own group. Other routes already render
visibility from the record and stay unchanged.

### D8: Moving a duplicate rule is guidance, not a tool

The `curating-memory` skill gains a short procedure. When the agent sees the same rule text in
more than one repository, it can propose one move to the user. With a yes, it stores the rule in
`rule:user` with `store_rule`, then archives each repository copy with `archive_memory`. That
tool asks for consent in a form on clients that declare form elicitation. The agent proposes one
rule at a time and never starts a move on its own judgement. Archive is reversible, so a wrong
move is undone with `restore_memory` and `delete_memory` of the user-tier copy.

- Alternative: an operator verb that finds and moves duplicates. Rejected. The issue rules out a
  bulk migration, and the design intent rules out automatic rule changes.
- Alternative: supersede the repository rule with the user rule. Rejected. Rules cannot be
  superseded, by design.

### D9: Test kinds

- Scenario tests in `internal/server` for each scenario of the three deltas, titled by scenario,
  against the real store. The Connect parity tests extend `connectapi_write_parity_test.go`.
- `TestPropertyAuthz` in `internal/authz/authz_property_test.go` gains the user-tier policy: for
  random owner, principal, action, visibility and scope, a user-tier resource is allowed only
  when the owners are equal. The scope pool adds `user`, `rule:user`, `discovery:user` and the
  near misses `user:x`, `rule:user:x`, `discovery:user:x` and `users`. For a near miss the
  expected decision is the one of today.
- `TestPropertyUserTierScope` in `internal/scope`: `IsUserTier` holds for exactly three strings,
  and `UserTierTail` holds exactly for the strings that start with one of the three prefixes,
  the bare prefixes included.
- `TestModelUserTier` in `internal/server`: a rapid state machine against the real store. The
  model is a map from record id to owner, scope, visibility and derived state. Before the
  operations, the test seeds one `shared` record per owner in each of `user`, `rule:user` and
  `discovery:user` with a direct store upsert, and the model carries them as `shared`. Two owners
  then run the operations that the invariant requirement names. After each step, the test reads as each owner. The
  expected set is the model's records that the owner owns, plus the `shared` records outside the
  user tier. The recall gate applies to both sets.
- Prime and hook scenarios: new `TestPrimeUserTier` tests in `cmd/engram/prime_test.go` and cases in
  `skill/engram/hooks/tests/test_session_start_memory_recall.py`.
- Console: a case in `ui/src/routes/rules/rules.browser.test.ts`, and the updated case in
  `ui/src/lib/curation/supersede-rejection.test.ts`.
- Skill: a review step on the `curating-memory` text, and `engram catalog` for the absence of a
  move verb. The consent rule is guidance, so no Go test can observe it.
- No fuzz target. The change adds no parser. `IsUserTier` and `UserTierTail` are exact string
  checks that the property test covers.

## Risks / Trade-offs

- [The `must_not` scope condition can slow the shared bucket.] → Measurement to take before
  shipping: `search_memory` and `list_memory` latency at production shape, with and without the
  condition. `scope` has a keyword index (`ensureIndexes`), so a match-any on three values runs
  from the index.
- [A memory scope that starts with `user:` was valid before.] → Task 1.1 counts such records and
  the records in the three user-tier scopes before shipping. Existing records stay readable and
  unchanged. Only new writes are rejected.
- [A record stored `shared` in a user-tier scope before this change disappears from other
  owners' reads.] → This is the intent of D3. Task 1.1 reports the count, and the pull request body
  names the change under a release note heading, which task 8.2 writes.
- [The Go list and the Cedar list of user-tier strings can drift.] → `TestModelUserTier` seeds
  `shared` user-tier records and reads through both the filter and the id path, so a drift fails
  it. `TestPropertyAuthz` fails if the policy file is not loaded.
- [A client that is newer than the server sends `rule:user`.] → The primer drops that scope on a
  prefix rejection (D6). The hook fallback names `rule:user`, and an agent that calls
  `list_rules` with it on an older server gets the prefix rejection and can retry without it.

## Requirement map

| Requirement | Decision |
|---|---|
| Three exact scope strings name the user tier | D1, D2 |
| A user-tier scope takes no tail | D1, D5 |
| Only the owner can read a user-tier record | D3 |
| A user-tier record never becomes shared | D4 |
| Cross-spine coverage names the user tier only for its owner | D3 |
| The user tier stays private under any sequence of operations | D3, D4, D9 |
| A rule is stored over Connect | D2 |
| A rule's visibility follows its tier on every lane | D2 |
| A rule's visibility cannot change | D2, D3 |
| The cross-scope rule read includes the caller's user tier | D2, D3 |
| Rules index | D6 |
| Recall digest | D6 |
| Hook fallback names the user tier | D6 |
| The console shows each rule's visibility | D2, D7 |
| A duplicate rule moves to the user tier only by consent | D8 |
| A rule is stored only on the user's say-so | D2 |

## Reuse

- The tier helpers follow the pure functions of `internal/scope/scope.go` (`Scopes.Spine`), with
  the property test beside `internal/scope/scope_property_test.go`.
- The rule tier follows `internal/server/rules.go` (`validRuleScope`, `deps.storeRule`,
  `ruleScopeCoverage`).
- The write guard follows the declared rules in `internal/surfaces/rules.go`
  (`RuleDiscoveryNotSchedulable`) and `conditionalErrf` in `internal/server/conditionalerr.go`.
- The read filter changes `Store.ownerOrSharedCondition` in `internal/store/store.go`.
- The policy follows `internal/authz/policies/shared_read.cedar` and
  `internal/authz/policies/defense_empty_owner.cedar`. The new file is
  `internal/authz/policies/user_tier_private.cedar` (new).
- The model test follows `internal/server/model_derived_test.go`.
- The primer follows `cmd/engram/prime.go` (`primeRuleScopes`, `fetchPrimeRecall`).
- The hook follows `skill/engram/hooks/session-start-memory-recall` (`_rule_scopes`).
- The console follows `ui/src/routes/rules/+page.svelte`.
- The skill text goes in `skill/engram/skills/curating-memory/SKILL.md`.

## Invariants

- I1: A read by one owner never returns a user-tier record of another owner. Enforced: `internal/store/store.go`, `internal/authz/policies/user_tier_private.cedar` (new). Test: `TestModelUserTier`.
- I2: No write path stores a user-tier memory or discovery as `shared`. Enforced: `internal/server/tools.go`. Test: `TestModelUserTier`.
- I3: A rule in `rule:user` is private, and a rule in `rule:repo:*` or `rule:project:*` is `shared`. Enforced: `internal/server/rules.go`. Test: `TestModelUserTier`.
- I4: The Cedar policy allows any action on a user-tier resource only for its owner. Enforced: `internal/authz/policies/user_tier_private.cedar` (new). Test: `TestPropertyAuthz`.
- I5: `IsUserTier` is true for exactly three strings, `UserTierTail` is true for exactly the strings with a tailed prefix, and no string is both. Enforced: `internal/scope/scope.go`. Test: `TestPropertyUserTierScope`.

## Not covered

- `engram prime` outside a repository with no `--scope`. It makes no server call today and still
  makes none, so it shows no user-tier rule. An agent there can call `list_rules` with
  `rule:user`.
- A scoped `search_memory` in a repository does not also search `user`. The skill tells the agent
  to search `user` or to use `cross_spine`. A merged search changes the scope contract of every
  recall tool and belongs in its own change.
- A record that another owner stored `shared` in `user` before this change stays in the store,
  invisible to everyone but that owner. No sweep changes its visibility.
- `ListScopes` reads at most 1000 records (`scanCap`). A user-tier scope past that bound can be
  missing from `searched_scopes`, and `scopes_truncated` is then true, as for any scope.

- A record in a tailed scope such as `user:x` keeps its old visibility rules. It is not in the
  user tier, so the shared read grant still reaches it when it is `shared`.

## Migration Plan

No data migration. The change adds no payload key and no schema version step. Deploy the server
first. The primer and the hook name `rule:user` and `user`. An older server rejects `rule:user`
on `ListRules` with `field=scopes hint=prefix`, and the hook then uses its fallback. To roll
back, deploy the previous server. It reads a user-tier rule as a private rule of its owner, and
no data changes. A newer `engram prime` against that server drops `rule:user` (D6), so the
repository rules still show. Roll back the binary and the skill plugin too, to drop the user
tier from the hook fallback text.

## Open Questions

None.
