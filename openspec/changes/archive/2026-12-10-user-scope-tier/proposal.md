# Proposal

## Why

Every scope that engram knows today belongs to one repository or to one named project. A rule, a
preference or a research note that holds in every repository of one person has no home. The
owner stores it again in each repository. A store audit of 2026-12-01 found one rule text in 8
repositories and 4 rule texts that repeat across repositories. Every live rule is repository
scoped. This change adds a user tier above the repository spine for rules, ordinary memories and
discoveries. This change comes from #1077.

## What Changes

- Three exact scope strings name the user tier: `user` for ordinary memories, `rule:user` for
  rules and `discovery:user` for discoveries. The user tier takes no tail. The owner field, not
  the scope string, says whose user tier a record is in.
- `store_rule` accepts `rule:user`. A rule in `rule:user` is stored `private`. A rule in
  `rule:repo:*` or `rule:project:*` stays `shared`. "Rules are always shared" stays true for the
  repository and project tiers only.
- `store_discovery` accepts `discovery:user`. `store_memory`, `schedule_memory` and
  `supersede_memory` accept `user` as before, because a memory scope is free text today. Each
  write rejects a user-tier scope with a tail (`user:x`, `rule:user:x`, `discovery:user:x`) with
  `field=scope hint=format`.
- A user-tier record is readable only by its owner. The read filter and the Cedar policy
  exclude a user-tier record from the `shared` read grant, so even a record that is stored
  `shared` by mistake stays owner-only.
- A user-tier record cannot become `shared`. `set_visibility` and `update_memory` reject
  `shared: true` on a user-tier memory or discovery with `field=shared hint=not_applicable`. The
  existing rule guard keeps every rule's visibility fixed. Its message now says that a rule's
  visibility follows its tier.
- `list_rules` with no scopes returns the caller's own `rule:user` rules beside the readable
  repository and project rules, and `searched_scopes` names `rule:user` only for its owner.
- `engram prime` reads `rule:user` in every repository and adds a user-wide digest group with
  the most recent records of the `user` scope. Against a server that predates the user tier, the
  primer drops `rule:user` and shows the other rules. The session-start hook fallback names the
  same two scopes, and no hook text says that every rule is shared.
- The console `/rules` route shows each rule's real visibility. A user-tier rule shows
  `private`. The supersede rule rejection gets its own text, "rules cannot be superseded", and
  the console supersede dialog parses the new text.
- The `curating-memory` skill gains the user tier: when to store there, and how to move a
  duplicate rule to the user tier. A move is a proposal for one rule at a time. Each move needs
  the user's consent in the conversation. The agent stores the rule in `rule:user` and then
  archives each repository copy with `archive_memory`, which asks for consent again.

Out of scope:

- Sharing a user-tier record with another owner.
- A bulk or automatic move of rules, memories or discoveries into the user tier. No migration
  step and no operator verb moves records.
- Research semantics for `discovery:user` (kinds, fields, staleness). Sibling change
  `discovery-research-notes` (#1093) owns them and depends on this change.
- A change to `search_memory` scope semantics. A scoped search reads one scope, as today. Recall
  of the user tier is an explicit `scope: user` or a cross-spine read.
- Tiers for a team or an organization.

## Capabilities

### New Capabilities

- `user-scope-tier`: the user tier across the three record families: its scope strings, which
  writes accept it, who can read a user-tier record, and the rule that a user-tier record never
  becomes `shared`.

### Modified Capabilities

- `rule-memory`: a rule is `shared` in the repository and project tiers and `private` in the
  user tier. The `StoreRule` requirement that says "always-shared" changes.
- `session-primer`: the rules index adds `rule:user`, the recall digest adds a user-wide group,
  and the hook fallback names both user-tier scopes.
- `cli-memory-verbs`: `engram store-rule` accepts `rule:user`, and a repository rule is stored
  `shared`, not "always-shared".

## Impact

- MCP tool schemas: affected in description text only. The `scope` description of `store_rule`
  and `store_discovery` names the user tier. The `shared` description of `set_visibility` and
  `update_memory` gains the sentence of a new declared rule (design.md D4). No input field is
  added or removed.
- Error hint codes (compatibility decision): no new code. `format` on `scope` and
  `not_applicable` on `shared` gain new uses. The text of the rule-immutability rejection
  changes. The supersede rule rejection gets its own text. Both keep the Connect code
  `failed_precondition`.
- Accepted scope values (compatibility decision): `rule:user` and `discovery:user` are new
  accepted values. A memory scope that starts with `user:` and a discovery scope that starts with
  `discovery:user:` were accepted before and are now rejected. Records that already carry such a
  scope stay readable and are not changed. Task 1.1 counts them before shipping.
- Stored payload keys: deliberately unchanged. A user-tier rule uses the existing `visibility`
  key with the existing private value. No migration step.
- `ENGRAM_` configuration keys: deliberately unchanged.
- Authorization: affected. One new Cedar policy in `internal/authz/policies` and one new
  condition in the store's shared read filter.
- Connect proto: deliberately unchanged. `Memory.visibility` already carries the value that the
  console needs.
- CLI: affected. `engram prime` reads the user tier. The `--scope` usage of `engram store-rule`
  and `engram rules` names `rule:user`. `engram store-rule`, `engram rules`,
  `engram set-visibility` and `engram update` reach the new core behavior with no flag change.
- Console (`ui/`): affected. `/rules` renders each rule's visibility instead of a fixed `shared`
  chip. The supersede dialog parser reads the new rule rejection text. Other routes are
  deliberately unchanged.
- Helm chart: deliberately unchanged.
- docs-site: affected. `reference/tools.md`, `reference/memory-record.md`, `reference/errors.md`
  and `guides/cli.md`.
- engram skill: affected. `curating-memory` and the session-start hook fallback.
- CLAUDE.md memory contract: affected. The rule paragraph and the isolation paragraph name the
  user tier.
- ADR `engram-iedk` (rules are always shared): amended by a note that names the user tier.
- Sibling dependency: `discovery-research-notes` (#1093) needs this change first.
