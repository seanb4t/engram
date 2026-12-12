# Design

## Context

See proposal.md for the motivation. The requirements are in the `specs/rule-memory/spec.md` and
`specs/discovery-memory/spec.md` deltas.

- `deps.storeRule` (`internal/server/rules.go`) and `deps.storeDiscovery`
  (`internal/server/tools.go`) resolve `id`, call `Store.OwnedOrAbsent`, and read the record with
  `Store.Get`. They use the record for its `short_id` and its origin. Neither reads its category.
- The writes are `Store.UpsertRule` and `Store.Replace` (`internal/store/store.go`). Each takes the
  per-record lock and reads the record again. Each has one caller. `UpsertRule` already returns
  `store.ErrExternalOriginRule` from inside the lock.
- `Store.Get` is not gated by recall, so both reads see an archived, superseded, expired or
  scheduled record.
- The handlers decide ownership before the lock only. A caller can choose the UUID of a new record,
  so a second call can write that UUID between the check and the write.
- `TestNoUnregisteredConditionalRejection` (`internal/server/conditionalsweep_test.go`) allows
  `HintNotApplicable` only from a declared rule of `internal/surfaces/rules.go`. A declared rule
  whose field is `id` cannot bind: the conformance gate requires its sentence on `Rule.id` of the
  imported `buf/validate` proto, which engram cannot edit (engram decision `2qwgm6n9q7`).

## Goals / Non-Goals

**Goals:**

- One error value, one text and one Connect mapping for both verbs.
- The same decision before the embed call and under the lock.
- A small edit in `Store.Replace`, because #1225 changes the same function.

**Non-Goals:**

- A shared handler helper for the two resolve-and-check blocks. They differ in what they carry
  forward, and #1225 changes one of them.

## Decisions

### D1: Reject, and do not convert or create

Each verb rejects a target of another category. The owner accepted this direction on 2026-12-11.

- Alternative: ignore `id` and create a new record. Rejected: the caller named a target, and a
  silent second record hides the mistake.
- Alternative: allow the replace and keep history. Rejected: a rule cannot be superseded, and a
  category change is not a correction.

### D2: One typed sentinel, `store.ErrReplaceCategory`

The text is "a replace by id never changes the category of a record; omit id to store a new one".
`connectError` maps it to `failed_precondition` beside `errExternalOriginRule`. The CLI maps that
code to exit 2. The text names no value, so it is fixed and safe to log.

- Alternative: `field=id hint=not_applicable` from a declared rule. Rejected: the rule cannot bind,
  as Context states.
- Alternative: the same envelope from `argErrf`, with an entry in `conformanceExcludedSites`.
  Rejected: the list is pinned at one clock-dependent site, and this limit is a true conditional
  rule, so the exclusion has no honest reason.
- Alternative: one sentinel per verb. Rejected: both state the same fact, and two values need two
  mappings and two entries in the reference.

### D3: The first check runs after the owner gate and before the embed call

Each handler compares the category of the record that it already reads. A record of another owner
never reaches the comparison, because `OwnedOrAbsent` gives not found first. In `storeRule`, the
external-origin check stays first, so the existing requirement and its text do not change.

- Alternative: check only under the lock. Rejected: a doomed call then pays for an embed.

### D4: The second check runs under the lock, on owner and category

`Store.UpsertRule` and `Store.Replace` call one unexported function, `checkReplace`, on the record
that they read under the lock. It returns `ErrNotFound` if the owner differs from the owner of the
new record, and `ErrReplaceCategory` if the category differs. The order is owner, then (in
`UpsertRule`) external origin, then category.

The owner comparison is needed here. Without it, the category error tells a caller that another
owner holds a record under that UUID. A record of the same category is also overwritten across
owners today in that window. Both handlers render the not-found error with the caller's own input,
as they do for `OwnedOrAbsent`.

- Alternative: pass the `Subject` and run the policy decision again. Rejected: it changes two
  signatures, and the only writer of `owner` on this path is the authenticated caller, whose own
  records the policy always allows.
- Alternative: the category alone. Rejected for the leak above.

### D5: Tests

Scenario tests run against the real store, on the core and on the Connect handler, with the
scenario titles as subtests. The race scenarios use an embedder that writes the competing record
during the embed call. That call sits between the two checks, so the order is fixed and needs no
wait. The CLI scenarios use the stub service and prove the passthrough and the exit code.

The invariant has a rapid state machine, `TestModelReplaceCategory`. Its model is a map from id to
category, content and archived state.

## Risks / Trade-offs

- [A caller that converts records on purpose now fails] → The text names the remedy: omit `id`. The
  caller can then delete the old record. The pull request carries a release note.
- [Conflict with #1225 in `Store.Replace`] → The edit there is one call. The pull request names the
  overlap.
- [The error has no `field` and `hint`] → `reference/errors.md` documents the fixed text beside the
  external-origin rejection.

## Migration Plan

No stored data changes. A rollback restores the old behavior with no repair.

## Requirement map

| Requirement | Decision |
|---|---|
| store_rule replaces only a rule | D1, D2, D3 |
| A concurrent write never lets store_rule replace another record | D2, D4 |
| store_discovery replaces only a discovery | D1, D2, D3 |
| A concurrent write never lets store_discovery replace another record | D2, D4 |
| No operation changes the category of a record | D1, D3, D4, D5 |

## Reuse

- The sentinel follows `ErrExternalOriginRule` in `internal/store/store.go`.
- The Connect mapping follows the `errExternalOriginRule` case in `internal/server/connecterror.go`.
- The scenario tests follow `TestStoreRuleRejectsExternalOrigin` in
  `internal/server/discoverynotes_origin_test.go`, in `internal/server/replacecategory_test.go` (new).
- The embed count follows `countingEmbedder` in `internal/server/tools_test.go`.
- The state machine follows `TestModelExternalOrigin` in
  `internal/server/discoverynotes_origin_test.go`.
- The CLI tests follow `TestStoreRuleCLITier` in `cmd/engram/client_writes_test.go`.

## Invariants

- I1: No operation changes the category of a stored record. Enforced: `internal/store/store.go`. Test: `TestModelReplaceCategory`.
- I2: A replace by id never writes over a record of another owner. Enforced: `internal/store/store.go`. Test: `TestReplaceCategoryRace`.
- I3: A rejected replace makes no embed call. Enforced: `internal/server/rules.go`, `internal/server/tools.go`. Test: `TestStoreRuleReplacesOnlyRule`, `TestStoreDiscoveryReplacesOnlyDiscovery`.

## Not covered

- A record of category `rule` outside a rule scope. `store_memory` accepts `category` `rule` in any
  scope, so `store_rule` with `id` still replaces such a record and gives it the visibility of the
  new tier. The category is the same, so this change leaves it alone.
- A delete between the check and the write. The call then creates the record again, as today.
- The locks are in one process. Two server processes can still race between the read under the
  lock and the write, as every locked write can today.
- The `archived_at` and `visibility` that a replace in the same category drops. #1225 holds that.
