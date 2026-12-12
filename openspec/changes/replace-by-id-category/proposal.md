# Proposal

## Why

`store_rule` with `id` replaces any record that the caller owns. A wrong id turns a memory or a
discovery into a rule in place. The earlier content is lost with no history, and a private record
becomes `shared` in a repository or project tier. `store_discovery` with `id` has the same hole:
it replaces a memory or a rule with a discovery. This change comes from #1104.

## What Changes

- **BREAKING**: `store_rule` with `id` rejects a target that is not a rule, and writes nothing.
- **BREAKING**: `store_discovery` with `id` rejects a target that is not a discovery, and writes
  nothing.
- Both rejections are one typed error with one fixed text. Connect returns `failed_precondition`,
  and the CLI exits with code 2.
- The check runs after the owner gate and before the embed call. It runs again under the
  per-record lock, together with the owner, so a record that a concurrent call writes is safe too.
- A replace of a record of the same category does not change. An `id` that names no record still
  creates one. A target with external origin still gives `store_rule` the external-origin error.

Out of scope:

- The query that a concurrent `add_queries` can lose, and the `archived_at` and `visibility` that a
  replace by `id` drops (#1225). That work edits the same store function.
- History for a replace by `id`. A replace in the same category still overwrites the content.
- A change to the `category` of a record through any other verb. No verb offers one.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `rule-memory`: `store_rule`, `StoreRule` and `engram store-rule` replace only a rule.
- `discovery-memory`: `store_discovery`, `StoreDiscovery` and `engram store-discovery` replace only
  a discovery.

## Impact

- MCP tool schemas: affected in text only. The `id` descriptions of `store_rule` and
  `store_discovery` state the limit. No field changes.
- Connect proto: deliberately unchanged. The comments on both `id` fields already say "an existing
  rule" and "an existing discovery". `StoreRule` and `StoreDiscovery` return a new
  `failed_precondition` case.
- CLI: no new flag and no new text. `--id` already says "an existing rule" and "an existing
  discovery". The server error passes through, with exit code 2.
- Console (`ui/`): deliberately unchanged. It never sends an `id` on `StoreDiscovery`, and it does
  not call `StoreRule`.
- Helm chart: deliberately unchanged.
- docs-site: affected. `reference/tools.md`, `reference/errors.md`, `guides/cli.md` and
  `guides/upgrade.md`.
- engram skill: affected. `curating-memory` and `discovering` state the limit where they describe
  a replace by `id`.
- CLAUDE.md memory contract: affected. One sentence.
- Wire contract (compatibility decision): a call that succeeded before now fails. That call
  destroyed a record of another category, so no caller can depend on it safely. No hint code, no
  proto field, no configuration key and no stored payload key changes, so no migration.
- Siblings: `client-capability-table` (#1087) can edit `reference/tools.md` and the
  `curating-memory` skill. Neither change must land first.
