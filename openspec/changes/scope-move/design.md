# Design

## Context

See proposal.md for the reason. `explore.md` holds the decisions C1 to C17 that bind this design.

The facts that shape the approach:

- A record holds its scope in the payload key `scope`. The id of a record does not depend on its
  scope, with one exception: the point id of a keyed write is a hash of the owner, the scope and
  the key (`internal/server/idempotency.go`).
- The store writes a record in two ways. `Store.Upsert` and `Store.Update` write the whole payload
  from the `Memory` struct, so a payload key that the struct does not hold is lost on the next
  whole write. Every other write sets named keys and leaves the rest (`Store.SetVisibility`, the
  due marks, the archive mark, the supersession links, `Store.RemapOwner`).
- `Store.Update` holds a lock for the record, and the lock lives in the server process. An
  operator command runs in another process and cannot take it.
- `Store.RemapOwner` in `internal/store/store.go` is the one command today that rewrites a key on
  the records of every owner: one exact count, then one filtered write.
- `Store.ListScopes` reads at most 1000 points, so it can miss a scope. The facet call of
  `internal/store/migrate_status.go` counts the distinct values of a key over the whole
  collection, up to a limit that the caller sets.
- Qdrant has no prefix match on a keyword key (`explore.md`, F-rows on Qdrant).
- `engram prime` reads the server with several calls in parallel under one deadline, and the
  session-start hook gives it 3 seconds (`skill/engram/hooks/session-start-memory-recall`).
- The Connect list request already holds fields that the MCP `list_memory` tool does not, such as
  `include_archived` (`internal/server/connectapi.go`).

## Goals / Non-Goals

**Goals:**

- One write path for the move that cannot lose a record: a write changes two keys of a record in
  place, and never deletes or copies a record.
- `former_scopes` survives every later write of the record, with no step that a builder can
  forget.
- The primer learns about a move with one more read, and an older server gives no wrong line.

**Non-Goals:**

- No lock between the operator command and a running server. The second count reports what a
  concurrent write left behind (C14).
- No new setting, no feature flag and no migration step. The move is an explicit operator command,
  and a record with no `former_scopes` never moved (C17).
- No change to the scope of a keyed write. A retry with the old key after a move stores a second
  record under the new scope (R3 of `explore.md`, accepted).

## Decisions

### D1: The record holds `former_scopes` in its struct

`store.Memory` gets the field `FormerScopes []string`, with the payload key `former_scopes` and
the JSON tag `former_scopes,omitempty`. `payload()` writes the key only for a list that holds a
scope, and `fromPayload()` reads it. So `Store.Upsert` keeps the list of the struct that it gets.

Each path that builds a new struct for a record that exists takes the list from the stored record:

- `Store.Update` reads the record again inside its lock. It takes `Scope` and `FormerScopes` from
  that read, as it takes the supersession links and the window today. So an update that started
  before a move and writes after it keeps the new scope.
- A replace by id (`store_discovery` and `store_rule` with `id`) carries `FormerScopes` from the
  current record, as `internal/server/tools.go` carries the external origin (`carriedExternal`).
  A replace by id cannot name another scope than the scope of the record, so the scope of the
  request and the list stay in step.
- `Store.Reindex` copies the raw payload of each point, so it needs no change.

No request type gets the field: the MCP write tools, the Connect write messages and the CLI write
verbs have no `former_scopes` input.

Alternatives:

- Keep the key out of the struct, and set it again after each whole write. Rejected, because it
  needs two writes for one update, and a crash between them loses the list.
- Change `Store.Upsert` to merge into the stored payload. Rejected, because every caller of
  `Upsert` depends on a whole write to clear keys.
- Store the history in a second record or a second collection. Rejected in `explore.md` (options
  of C4): the list filter and the primer then need a join.

### D2: The move lists the scopes of a repository with a facet

`Store.MoveScope` in `internal/store/movescope.go` (new) first lists the distinct values of
`scope` with an exact facet, as `Store.MigrateStatus` lists schema versions. The limit starts at
1024. WHILE the answer holds as many values as the limit, the store doubles the limit and asks
again. The result is every scope of the collection with its exact count, for every owner.

From that list the store takes the source scopes by exact comparison: `repo:<old>`,
`rule:repo:<old>`, `discovery:repo:<old>`, and each value that starts with `repo:<old>:ws:`. The
last form is a prefix test in Go on a value that ends the id with `:ws:`, so `repo:<old>-ui` and
`repo:<old>/sub` never match. The target of a source scope is the same string with `<new>` in
place of `<old>`. The count of each target scope comes from the same facet answer.

Alternatives:

- `Store.ListScopes`. Rejected: it stops after 1000 points and can miss an overlay (R4).
- A scroll over every point with only `scope` in the payload. Rejected: it reads every record of
  the store to learn a list that the facet gives in one call.
- A fixed facet limit and an error for a full answer. Rejected: a store with many scopes then has
  no way to move one.
- A prefix filter in Qdrant. Not possible on a keyword key.

### D3: A move is a filtered write of two keys

For each source scope `S` with the target `T`, the store writes in two steps.

1. Records with no list. One `SetPayload` with the payload `{scope: T, former_scopes: [S]}` and
   the filter `scope == S` and `former_scopes` is empty. This is the form of `Store.RemapOwner`.
   A first move of a repository needs only this step.
2. Records with a list. The store scrolls the records that are still in `S` with only
   `former_scopes` in the payload, groups the ids by their list, and writes each group with the
   payload `{scope: T, former_scopes: <list> + [S]}`. A write names at most
   `qdrantPayloadOpBatchSize` ids, and its filter also holds `scope == S`, as the guarded write
   of `internal/store/due.go` does. So a record that left `S` or was deleted in between is not
   written.

If the list already holds `S`, the move still appends `S`. So a move back gives a list that reads
as the history of the record. The move does not stamp `schema_version`, because no partial write
does. It does not embed again, because the embedded text holds no scope
(`store.EmbedText`).

After the writes, the store counts each source scope again with an exact count. The result holds,
for each scope, the count before, the count of the target before, and the count that remains.
The preview runs D2 and returns the same result with no write.

Alternatives:

- Read each record and write it whole with `Upsert`. Rejected: it rewrites the vector, it widens
  the race with a server write to the whole record, and a bug in it can lose content.
- Copy each record to the new scope and delete the old one. Rejected: the record gets a new id,
  which breaks handles, links and C4.
- Only step 2 for every record. Rejected: the common case is then many writes by id where one
  filtered write does the work.
- Take the lock of `Store.Update`. Not possible from another process.

### D4: Validation and the merge gate come before any write

`cmd/engram/scope_move.go` (new) validates the two arguments before it opens the store: each is
present, is not blank, holds no colon, and the two differ. A failure is a usage error
(`usageErrorf`, exit 2) that names `<old-id>` or `<new-id>`.

With `--apply` and without `--merge`, the command runs the listing of D2 first. If a target scope
holds a record, the command makes no write, names `--merge` and each such target scope, and exits
2. The gate looks at all target scopes of the run and not at one pair, so a run never moves the
spine and then stops at the rule scope.

Alternatives:

- Look at each pair just before its write. Rejected: it can leave a repository half moved for a
  reason that the preview can show.
- Refuse a used target always. Rejected by C1: a merge into a used scope is one of the two events.
- Exit 1 for the refusal. Rejected: exit 2 is the code for a request that the command will not
  run as given, and the preview exits 0 in the same state.

### D5: The command, its output and its exit codes

`engram scope` is a new command group with one verb, `move <old-id> <new-id>`, registered with
`registerDestructive` from `cmd/engram/destructive.go`. So it previews by default and writes
under `--apply`. It opens the store with `server.StoreFromEnv()`, as `cmd/engram/migrate.go`
does, and takes `--timeout` and `--output` from the same helpers.

`internal/surfaces/toolclass.go` gets the row `CLICommand: "scope move"` with the class not
read-only, destructive and idempotent. It is destructive because it overwrites `scope` in place.
It is idempotent because a second run finds no record in the old scopes.

Text output has one line for each source scope that holds records, then a total line, then for a
preview the hint to run with `--apply` and, with a used target, the hint for `--merge`. JSON
output is one document:

```json
{
  "dry_run": true,
  "old_repo": "github.com/a/app",
  "new_repo": "github.com/b/app",
  "scopes": [
    {"from": "repo:github.com/a/app", "to": "repo:github.com/b/app",
     "records": 77, "target_records": 0, "remaining": 0}
  ],
  "would_move": 82,
  "moved": 0,
  "remaining": 0
}
```

An apply sets `dry_run` to false, `would_move` to 0, and `moved` and `remaining` to the counts.
`moved` is the count before minus the count that remains. IF `remaining` is above 0, THEN the
command prints the report and exits 8, the code for a partial result in
`cmd/engram/client_common.go`. A store error is classified by `cmd/engram/operror.go`.

Alternatives:

- A flat name such as `migrate-move-scope`. Rejected by C10: the owner chose a `scope` group.
- Exit 7 for records that remain. Rejected: 7 belongs to a check flag that the caller opts into.
- An MCP tool or an RPC. Rejected by C3: the move covers the records of every owner, and no caller
  identity has that right.

### D6: The former-scope filter of the list read

`proto/engram/v1/engram.proto` gets two fields: `repeated string former_scopes = 16` on
`ListMemoriesRequest`, and `repeated string former_scopes = 43` on `Memory`.

The Connect handler passes the request field to the shared list core as a new field of
`coreListRequest`, and the core passes it to `store.ListOptions.FormerScopes`. The store adds
one `Must` condition, a match of `former_scopes` against any of the values, to the filter that
`listFilter` builds. The owner condition, the recall gate, the paging, the total and the hidden
counts all read the same filter, so they need no other change. The MCP tool builds its core
request with no former scopes, and its input schema does not change.

The core rejects a list with an empty string (`field=former_scopes hint=format`) and a list of
more than 16 scopes (`field=former_scopes hint=too_many`), as an `invalid_argument`. Sixteen is a
constant in code: the primer sends at most four, and a match of more values has no use that this
change knows.

`engram list` gets `--former-scope`, a flag that can repeat. It is a `StringArray`
flag, so it never splits a value at a comma.

Alternatives:

- A new RPC that returns the scopes that a scope moved to. Rejected: the list read already has
  the owner rules and the gate, and C8 names it.
- The same filter on `search_memory` and on the MCP `list_memory`. Rejected by C8: the MCP input
  schemas stay as they are.
- A single string field. Rejected: the primer then needs one call for each derived scope.

### D7: Where a record shows its former scopes

`memoryToProto` in `internal/server/connectapi.go` fills the new field of `Memory`. The MCP lane
returns `store.Memory` as JSON for `get_memory` and for the full shape, so the JSON tag of D1
is the whole change there. The compact shape `recallView` in `internal/server/summary.go` does
not get the field. `engram get` prints one line `Former scopes: <scope>, <scope>` under the scope
of the record, only for a record with a list, and passes each value through `consoleText`. Its
JSON output is the message, so it holds the field with no more work.

Alternatives:

- Show the list in the compact shape too. Rejected: it adds text to every recall line for a fact
  that a reader needs for one record at a time.

### D8: The moved read of the primer

`fetchPrimeRecall` in `cmd/engram/prime.go` makes one more `ListMemories` call beside the others,
only for a spine scope of the form `repo:<id>` with no further colon-separated part. The request
sets `cross_spine`, a limit of 20, no `full`, and `former_scopes` to the derived scopes: the
spine scope, the overlay scope of a clone that has one, `rule:repo:<id>` and
`discovery:repo:<id>`.

Prime trusts no record of the answer until it passes two checks:

1. The `former_scopes` of the record holds one of the scopes that prime sent. An older server
   ignores the field of the request and answers with records of any scope. Those records fail
   this check, so an older server gives no moved line.
2. The present scope of the record has one of the four repository shapes, and its repository id
   is not `<id>`. A record that moved away and back fails this check (C16).

Prime maps each record that passes to `repo:<its id>`, and keeps the distinct values in the order
of the answer, which is newest first.

IF the read fails, THEN prime keeps the primer and writes no moved line, as it does for the due
read. This differs from the handoff read, which fails the primer. The reason is the same as for
the due read: the moved read spans every scope and adds to the primer, and a failure of it says
nothing about the reads of the scope in use. The JSON document names the failure.

Measurement to take before shipping: the time of `engram prime` against the live server with the
binary of `main` and with the binary of the change. A cross-spine list also runs the scope
listing of the server for `searched_scopes`. The read runs in parallel, so the primer gets slower
only when this read is the slowest one. The pull request body holds both times.

Alternatives:

- Fail the primer on a failed moved read. Rejected for the reason above.
- A read for each derived scope with `scope` set. Not possible: the records are in another scope
  now, and prime does not know which.
- Ask the server for a count only. Rejected: prime needs the present scope of a record to name
  the new scope.
- Run the read only for an empty spine scope. Rejected by C9: a repository that is made
  again at the old id is told too.

### D9: The moved line and the JSON key

`renderPrimeText` writes the moved line directly after the last line of the scope header and
before `## Rules`. The text names at most three new scopes:

```text
Scope moved: records of repo:github.com/a/app are now in repo:github.com/b/app. Update the origin remote of this clone.
```

With more than three new scopes, the line names three and then `and <n> more`. The last sentence
depends on the source of the spine scope. For the source `git origin remote` it is the sentence
above. For every other source it is `Pass the new scope to engram.` and names no remote. Each
scope goes through `consoleText`.

`primeDoc` gets the key `moved`, an object with `scopes` (always present, an empty list for no
move) and `error` (the Connect code of a failed read, left out otherwise), as `primeDue` holds its
error. The session-start hook prints the primer as it is, so the hook needs no change.

Alternatives:

- One line for each new scope. Rejected: the header grows for a rare case.
- Put the line after the digest, with the handoff and due lines. Rejected by C15: the line
  explains why the digest under it can be empty, so it stands above it.

### D10: The index of `former_scopes`

`ensureIndexes` in `internal/store/store.go` gets a keyword index on `former_scopes`. Every
provisioning adds it to a collection that lacks it, and `server.StoreFromEnv()` provisions the collection, so the operator
command creates the index on its first run against an older collection. No data migration is
needed: a record with no key is not in the index, and that is the right answer for the filter.

Alternatives:

- No index. Rejected: the filter of D6 then scans the payload of every readable record, on every
  session start.
- A migration step that adds the index. Rejected: the registry holds payload steps only, and the
  provisioning already adds a missing index.

### D11: Documents and generated files

- A new guide `docs-site/src/content/docs/guides/move-repository.md` (new) describes the event,
  the preview, the apply, the merge, the report and what an old clone sees.
- `docs-site/src/content/docs/reference/memory-record.md` gets the row of `former_scopes`.
- `docs-site/src/content/docs/guides/cli.md` gets the command, the flag `--former-scope` and the
  moved line of the primer.
- `docs-site/src/content/docs/guides/upgrade.md` gets the order of the roll-out (Migration Plan).
- `CLAUDE.md` gets the move, the key and the filter in its memory contract.
- `task proto:gen` writes `gen/go`, `gen/ts` and the copy under `ui/src/lib/gen`. `task
  surfaces:gen` writes the anchored regions and the help and catalog files.

The user-tier rule "No tool, RPC, CLI verb or migration step SHALL move records between tiers" of
the `user-scope-tier` spec stays true: a move maps a repository shape to the same shape, and no
argument can name a user-tier scope, because a repository id holds no colon.

## Risks / Trade-offs

- [A server write races the move, R2] → The filtered write of D3 changes two keys and nothing
  else, `Store.Update` takes the scope from its read inside the lock (D1), and the second count
  reports each record that a whole write put back. The command then exits 8, and a second run
  moves the record.
- [A later whole write drops the list, R1] → The list is a field of the struct (D1), and the
  model test of I1 runs every write operation against a moved record.
- [An overlay scope is missed, R4] → The facet listing of D2 is complete, and a scenario test
  holds an overlay among 1500 scopes.
- [A repository with only rules gives no line, R5] → The moved read names the rule scope and the
  discovery scope too (D8), with a scenario for it.
- [A keyed retry after the move stores a second record, R3] → Accepted by the owner. The guide
  says it.
- [The moved read makes session start slower] → It runs in parallel, and the measurement of D8
  comes before shipping. A failed read keeps the primer.
- [An older server updates a moved record and drops the list] → The Migration Plan puts the
  server first. See Not covered.
- [The page of 20 moved records hides a second new scope] → See Not covered.

## Migration Plan

1. Deploy the server with this change. From then on, every write of the server keeps
   `former_scopes`.
2. Run `engram scope move <old-id> <new-id>` with a CLI of the same version, read the preview,
   and run it again with `--apply`. The command creates the index on a collection that lacks it.
3. Update the `origin` remote of each clone. An old clone shows the moved line until then.

Rollback: an older server and CLI read a moved record under its new scope and ignore the key
`former_scopes`. To put the records back, run the move with the two ids in the other order. No
step removes the key.

## Requirement map

| Requirement | Decision |
|---|---|
| A move covers the four scope shapes of a repository | D2, D3 |
| A move keeps every other part of a record | D3 |
| A moved record lists its former scopes | D1, D3 |
| Only a move changes former scopes | D1 |
| A fetched record shows its former scopes | D1, D6, D7 |
| A move previews by default | D2, D5 |
| A target that holds records needs the merge flag | D4 |
| Repository ids are validated before any store call | D4 |
| The apply reports what moved and what remains | D3, D5 |
| The move is an operator command only | D5 |
| A list read filters by former scope | D6, D10 |
| The primer says that the scope moved | D8 |
| The moved line says what to do | D9 |
| The JSON primer holds the moved scopes | D9 |
| A failed moved read keeps the primer | D8, D9 |
| Prime emits a session primer | D9 |
| Prime failures | D8 |
| Recall payload indexes ensured on every provisioning | D10 |

Test kinds: each scenario of the `scope-move` requirements on the move itself is a scenario test
of the store or of the command against a real Qdrant, through the Qdrant fixture of
`internal/store/storetest`. The list filter and the fetched record are scenario tests of the
server lanes in `internal/server`. Each primer scenario is a scenario test against the fake
Connect server of `cmd/engram/prime_test.go`. The stateful invariants I1 and I2 are model tests
with `pgregory.net/rapid`: the model is a map from record id to its scope, its list of former
scopes and a copy of its other keys, and each step is one named operation.

## Reuse

- `Store.MoveScope` in `internal/store/movescope.go` (new) follows `Store.RemapOwner` in
  `internal/store/store.go` for the count and the filtered write, the facet call of
  `internal/store/migrate_status.go` for the listing, and the guarded write by id of
  `internal/store/due.go` for records with a list.
- Its tests in `internal/store/movescope_test.go` (new) use the Qdrant fixture of
  `internal/store/storetest/storetest.go`.
- The field `FormerScopes` follows the other server-set fields of `Memory` in
  `internal/store/store.go`, and the carry across a replace by id follows `carriedExternal` in
  `internal/server/tools.go`.
- The command in `cmd/engram/scope_move.go` (new) follows the owner remap command in
  `cmd/engram/migrate.go`: `registerDestructive` from `cmd/engram/destructive.go`, the output
  helpers of `cmd/engram/operator_output.go`, and the error classes of `cmd/engram/operror.go`.
- Its tests in `cmd/engram/scope_move_test.go` (new) follow `cmd/engram/migrate_test.go`.
- The catalog row goes into `internal/surfaces/toolclass.go`.
- The request field follows `include_archived` in `proto/engram/v1/engram.proto` and its path
  through `internal/server/connectapi.go`. The descriptor test
  `internal/server/connectdescriptor_test.go` and the parity test
  `internal/server/connectapi_parity_test.go` get the new fields.
- The flag follows the list flags of `cmd/engram/client_list.go`, and the line of `engram get`
  follows `getHeadline` in `cmd/engram/client_get.go`.
- The moved read, its type and its line follow the due read, `primeDue` and `writePrimeDue` in
  `cmd/engram/prime.go`, and the tests use the fake Connect server of
  `cmd/engram/prime_test.go`.
- The model test of I1 extends `TestModelStore` in `internal/store/model_store_test.go`.
- No new library.

## Invariants

- I1: After any sequence of store, update, replace by id, supersede, set visibility, archive,
  restore, mark due and move, the `former_scopes` of each record is the list of the scopes that
  its moves left, in order, and its scope is the target of its last move or the scope of its
  first store. Enforced: `internal/store/store.go`. Test: `TestModelStore` in
  `internal/store/model_store_test.go`, with a move step and a check of scope and list after
  each step.
- I2: A move changes no key of a record other than `scope` and `former_scopes`, creates no record
  and deletes none, for any mix of owners, categories, derived states and scopes, including
  scopes whose repository id only starts with the old id. Enforced:
  `internal/store/movescope.go` (new). Test: `TestPropertyMoveScopeKeepsRecords` in
  `internal/store/movescope_test.go` (new), which compares every record before and after a drawn
  move.
- I3: The text primer and the JSON primer name the same moved scopes for the same answers of the
  server, and neither names a scope of the derived repository id. Enforced: `cmd/engram/prime.go`.
  Test: `TestPropertyPrimeMovedScopes` in `cmd/engram/prime_test.go`, which draws records with and
  without `former_scopes` and renders both forms.

## Not covered

- A server older than this change that updates or replaces a moved record writes the record
  without `former_scopes`. The record stays in its new scope, and it no longer counts for the
  moved line. The Migration Plan puts the server first, and the upgrade guide says so.
- A keyed write that is tried again with its old key after the move stores a second record under
  the new scope (R3, accepted).
- A client with no session-start hook and no `engram prime` call is not told about a move (O1,
  accepted).
- Text inside a record that names the old repository id stays as it is: content, tags, citation
  refs and the `repo` key (C11).
- The moved line names the new scopes of the 20 newest moved records that recall shows the
  caller. A second new repository id that only older records hold is not named. This needs two
  moves from one old id to two different ids, with the old id used again in between.
- Two moves that run at the same time are not ordered. Each one is a set of filtered writes, so
  no record is lost, and the second count of each run reports what it left.
- The command gives no progress output during a long apply. The writes of step 1 are one call for
  each scope.
- An exact-scope move, a fold of an overlay into the spine and a copy for a fork are out of scope
  (C1, C5).
