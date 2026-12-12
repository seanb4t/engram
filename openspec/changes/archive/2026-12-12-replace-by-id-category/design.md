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
  `HintNotApplicable` only from a declared rule of `internal/surfaces/rules.go`.
- The external-origin rejection of `store_rule` is a typed sentinel by the owner's decision of
  2026-12-03 (engram record `2qwgm6n9q7`). That record says that a declared rule on `id` cannot
  bind. This reason no longer holds: since 2026-12-05 the proto gate skips a message that lacks one
  of the `SurfaceFields` of the rule, and a trial on 2026-12-11 raised no violation on the imported
  `buf/validate` proto.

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

The sentinel has three reasons. `store_rule` already rejects one kind of `id` target with a
sentinel, and one verb with two error shapes for the same argument is harder to handle. The second
check runs in `internal/store`, which returns sentinels and does not import `internal/surfaces`.
The remedy is in the text, so a caller needs no hint to correct the call.

- Alternative: one declared rule with `field=id hint=not_applicable` for both verbs. It can bind.
  Rejected: the store still needs the sentinel, and the rule adds anchored text to the proto, the
  generated clients, two tool descriptions, two flag texts and the registry that
  `client-capability-table` (#1087) also edits. A later change can declare it for both `id`
  rejections together.
- Alternative: the same envelope from `argErrf`, with an entry in `conformanceExcludedSites`.
  Rejected: the list is pinned at one clock-dependent site, and this limit is a true conditional
  rule, so the exclusion has no honest reason.
- Alternative: one sentinel per verb. Rejected: both state the same fact, and two values need two
  mappings and two entries in the reference.

### D3: The first check runs after the owner gate and before the embed call

Each handler passes the record that it already reads to `store.CheckReplace`, the decision of D4.
`OwnedOrAbsent` gives not found for a record of another owner, but it makes its own read. A record
can land between that read and the read of the handler, so the decision compares the owner again. In
`storeRule`, the external-origin check stays before the category check, so the existing requirement
and its text do not change.

- Alternative: check only under the lock. Rejected: a doomed call then pays for an embed.

### D4: The second check runs under the lock, on owner and category

`Store.UpsertRule` and `Store.Replace` call the same function, `CheckReplace`, on the record that
they read under the lock. It compares in this order:

1. The owner. A difference returns `ErrNotFound`.
2. The external origin, if the new record is a rule. It returns `ErrExternalOriginRule`. This check
   moves here from `UpsertRule`, so that the owner check comes before it.
3. The category. A difference returns `ErrReplaceCategory`.

The owner comparison is needed here. Without it, the category error tells a caller that another
owner holds a record under that UUID. A record of the same category is also overwritten across
owners today in that window. Both handlers render the not-found error with the caller's own input,
as they do for `OwnedOrAbsent`.

- Alternative: pass the `Subject` and run the policy decision again. Rejected: it changes two
  signatures, and the only writer of `owner` on this path is the authenticated caller, whose own
  records the policy always allows.
- Alternative: the category alone. Rejected for the leak above.
- Alternative: an unexported function, and separate checks in the handlers. Rejected: the first
  version did this, and its handlers compared the category without the owner.

### D5: Tests

Scenario tests run against the real store, on the core and on the Connect handler, with the
scenario titles as subtests. Each race scenario runs in two windows. In the first, a store wrapper
writes the competing record after `OwnedOrAbsent` passed, before the handler reads the record. In
the second, an embedder writes it during the embed call, between the two checks. The order is fixed
in both, so the tests need no wait. A test of a rejected replace compares the whole `store.Memory` that `Store.Get` returns
before and after the call, not a list of fields. The CLI scenarios use the stub service and prove the passthrough and the exit code.

The invariant has a rapid state machine, `TestModelReplaceCategory`. Its model is a map from id to
category, content and archived state. Its step for a rejected replace also compares the whole
record before and after.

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

- I1: A replace by id never changes the category of a stored record. Enforced: `internal/store/store.go`. Test: `TestModelReplaceCategory`.
- I2: A replace by id never writes over a record of another owner. Enforced: `internal/store/store.go`. Test: `TestReplaceCategoryRace`.
- I3: A replace that the first check rejects makes no embed call. Enforced: `internal/server/rules.go`, `internal/server/tools.go`. Test: `TestStoreRuleReplacesOnlyRule`, `TestStoreDiscoveryReplacesOnlyDiscovery`.

## Not covered

- A record of category `rule` outside a rule scope, or of category `discovery` outside a discovery
  scope. `store_memory` accepts both in any scope. `store_rule` or `store_discovery` with `id` then
  still replaces such a record, because the category is the same.
- A `store_memory` or `schedule_memory` call with an `idempotency_key`. It writes a UUID that the
  server derives from the key, with no lock and no second check. A record that lands under that
  UUID during the embed call is overwritten, as today.
- A delete between the check and the write. The call then creates the record again, as today.
- A record of the same owner and category that lands between the check and the write. The call
  replaces it and mints a new `short_id`, so the `short_id` that the other call returned names no
  record, as today.
- The locks are in one process. Two server processes can still race between the read under the
  lock and the write, as every locked write can today.
- The `archived_at` and `visibility` that a replace in the same category drops. #1225 holds that.
