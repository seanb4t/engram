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

Each store path that writes a record that exists reads the record again inside its lock, and
takes the list from that read:

- `Store.Update` takes `Scope` and `FormerScopes` from its read inside the lock, as it takes the
  supersession links and the window today. So an update that started before a move and writes
  after it keeps the new scope and the list.
- `Store.Replace` and `Store.UpsertRule`, the two paths of a replace by id, take `FormerScopes`
  from the record that they read inside the lock, as `Store.Replace` takes the supersession links
  and the external origin there. The handlers in `internal/server/tools.go` carry nothing. So a
  move that lands during the embed call of a replace does not lose its entry.
- `Store.Reindex` copies the raw payload of each point, so it needs no change.

A replace by id writes the scope of its request, as it does today. The live spec of the rule
tools has a scenario that moves a rule into the user tier that way, so the store does not take
the scope from the stored record there. The list stays as the moves wrote it when the scope of the
request is a scope of the repository that the record is in, or of a repository of one of its
former scopes. See Not covered for the case of an old clone. For every other scope the store
writes the record with no list (`keptFormerScopes` in `internal/store/movescope.go`). The check
reads the repository id with `scope.RepoID`, so a scope of the same repository with another tail
keeps the list.

The drop closes a forged moved line. A rule or a discovery of a repository is `shared`, and the
moved read of `engram prime` counts the shared records of every owner. Without the drop, an owner
of one moved rule replaces it into `rule:repo:<a text of the owner's choice>`, the record keeps
the list, and the primer of every old clone then names that text as the new scope and tells the
user to update the remote. With the drop, a client request never puts a record with a list into a
repository that no move gave it.

No request type gets the field: the MCP write tools, the Connect write messages and the CLI write
verbs have no `former_scopes` input.

Alternatives:

- Carry the list in the handler, as `carriedExternal` carries the origin. Rejected: the handler
  reads the record before the embed call, and a move in between is lost.
- Keep the key out of the struct, and set it again after each whole write. Rejected, because it
  needs two writes for one update, and a crash between them loses the list.
- Change `Store.Upsert` to merge into the stored payload. Rejected, because every caller of
  `Upsert` depends on a whole write to clear keys.
- Store the history in a second record or a second collection. Rejected in `explore.md` (options
  of C4): the list filter and the primer then need a join.

### D2: The move lists the scopes of a repository with a facet

`Store.MoveScope` in `internal/store/movescope.go` (new) first lists the distinct values of
`scope` with an exact facet, as `Store.MigrateStatus` lists schema versions. The limit starts at
the package variable `moveScopeFacetStart`, 1024. WHILE the answer holds as many values as the
limit, the store doubles the limit and asks again. The result is every scope of the collection
with its exact count, for every owner.

The store parses each value with the scope functions of D12. A value is a source scope when it
has one of the four repository shapes and its id equals `<old>`. So `repo:<old>-ui` and
`repo:<old>/sub` never match. The target of a source scope is the same shape with `<new>` as its
id. The count of each target scope comes from the same facet answer.

Alternatives:

- `Store.ListScopes`. Rejected: it stops after 1000 points and can miss an overlay (R4).
- A scroll over every point with only `scope` in the payload. Rejected: it reads every record of
  the store to learn a list that the facet gives in one call.
- A fixed facet limit and an error for a full answer. Rejected: a store with many scopes then has
  no way to move one.
- A prefix filter in Qdrant. Not possible on a keyword key.

### D3: A move is a filtered write of two keys

For each source scope `S` with the target `T`, the store first counts the records in `T` whose
`former_scopes` holds `S`. Then it writes in two steps.

1. Records with no list. One `SetPayload` with the payload `{scope: T, former_scopes: [S]}` and
   the filter `scope == S` and `former_scopes` is empty. This is the form of `Store.RemapOwner`.
   A first move of a repository needs only this step.
2. Records with a list. The store scrolls the records that are still in `S` with only
   `former_scopes` in the payload, through `Store.scrollAllPoints`, the scroll loop that the
   other sweeps of the store share. Its page is the package variable `spineScrollBatch`. It
   groups the ids by their list, and writes each group with the payload
   `{scope: T, former_scopes: <list> + [S]}`. A write names at most `qdrantPayloadOpBatchSize`
   ids, and its filter also holds `scope == S`, as the guarded write of `internal/store/due.go`
   does. So a record that left `S` or was deleted in between is not written.

If the list already holds `S`, the move still appends `S`. So a move back gives a list that reads
as the history of the record. The move does not stamp `schema_version`, because no partial write
does. It does not embed again, because the embedded text holds no scope (`store.EmbedText`).

After the writes, the store runs the listing of D2 again and takes the count that remains of each
source scope from it, and it counts again the records in `T` whose `former_scopes` holds `S`. A
scope of the old id that the first listing did not hold, such as a new overlay, gets an entry of
its own in the result, with a count before of 0 and its count that remains. The moved count of the pair is the
second target count minus the first one, and never below 0. It does not come from the source
side, because a record that enters `S` during the run then makes the count too low. The result
holds, for each scope, the count before, the count of the target before, the moved count and the
count that remains. The preview runs D2 and returns the same result with no write.

IF a store call fails after the first write, THEN `MoveScope` returns the result so far with the
error, and a mark that a write ran.

Alternatives:

- Moved as the count before minus the count that remains. Rejected: it is wrong, and can be
  negative, for a record that enters an old scope during the run.
- Read each record and write it whole with `Upsert`. Rejected: it rewrites the vector, it widens
  the race with a server write to the whole record, and a bug in it can lose content.
- Copy each record to the new scope and delete the old one. Rejected: the record gets a new id,
  which breaks handles, links and C4.
- Only step 2 for every record. Rejected: the common case is then many writes by id where one
  filtered write does the work.
- Take the lock of `Store.Update`. Not possible from another process.

### D4: Validation and the merge gate come before any write

`cmd/engram/scope_move.go` (new) validates the two arguments before it opens the store: each is
present, is not blank, holds no colon, and the two differ. The new id must also equal
`scope.NormalizeRemote(<new-id>)`, the form that a clone derives. So a new id with a `.git`
suffix, a slash at an end or a space at an end is refused, and the message names the normalized
id. The old id has no such rule, because it names what the store holds. A failure is a usage
error (`usageErrorf`, exit 2) that names `<old-id>` or `<new-id>`.

With `--apply` and without `--merge`, the command runs the listing of D2 first. If a target scope
holds a record, the command makes no write, names `--merge` and each such target scope, and exits
2. The gate looks at all target scopes of the run and not at one pair, so a run never moves the
spine and then stops at the rule scope.

A target scope exists only for a source scope of the listing, and a source scope is an old scope
that holds a record. So a run with no record in the old scopes has no target scope for the gate.
It moves 0 records and exits 0, with or without `--merge`.

The gate does not tell the records of an earlier partial run from other records of the target.
So a second run after a partial apply needs `--merge`, and each report of a partial apply says
so (D5).

Alternatives:

- Let the gate pass a target whose records all came from the source scope. Rejected: it adds a
  second meaning to the gate, and the operator who reads the report already has the command to
  run.
- Look at each pair just before its write. Rejected: it can leave a repository half moved for a
  reason that the preview can show.
- Refuse a used target always. Rejected by C1: a merge into a used scope is one of the two events.
- Exit 1 for the refusal. Rejected: exit 2 is the code for a request that the command will not
  run as given, and the preview exits 0 in the same state.

### D5: The command, its output and its exit codes

`engram scope` is a new command group with one verb, `move <old-id> <new-id>`, registered with
`registerDestructive` from `cmd/engram/destructive.go`. So it previews by default and writes
under `--apply`. It opens the store with `server.StoreFromEnv()`, as `cmd/engram/migrate.go`
does, through a package variable that a test can replace. It takes `--timeout` and `--output`
from the same helpers.

`internal/surfaces/toolclass.go` gets the row `CLICommand: "scope move"` with the class not
read-only, destructive and idempotent. It is destructive because it overwrites `scope` in place.
It is idempotent because a second run finds no record in the old scopes.

The command writes its output through `renderOperator` of `cmd/engram/operator_output.go`, as
every operator command does. So the text form is a headline and a view of the JSON document, and
the view cleans each value for the terminal. That matters here, because a scope holds a
workspace name that a client chose. The document:

```json
{
  "dry_run": true,
  "old_repo": "github.com/a/app",
  "new_repo": "github.com/b/app",
  "scopes": [
    {"from": "repo:github.com/a/app", "to": "repo:github.com/b/app",
     "records": 77, "target_records": 0, "moved": 0, "remaining": 0}
  ],
  "would_move": 82,
  "moved": 0,
  "remaining": 0
}
```

The headline of a preview gives the total, names `--apply`, and names `--merge` for a target that
holds records. An apply sets `dry_run` to false, `would_move` to 0, and `moved` and `remaining`
to the sums of the counts of D3. Its headline gives both numbers.

IF `remaining` is above 0, THEN the headline also gives the command for the next run, with
`--merge --apply`, and the command exits 8. Exit 8 is `exitPartial` in
`cmd/engram/client_common.go`, which today names `engram setup` alone. So the change widens three
places to name `scope move` too: the comment of `exitPartial`, its meaning in
`cmd/engram/catalog.go`, and its entry in `nonConnectProducedCodes` of
`cmd/engram/catalog_test.go`. `task surfaces:gen` then writes
`cmd/engram/testdata/catalog.golden`.

A store error is classified by `cmd/engram/operror.go`. IF `MoveScope` returns an error with the
mark that a write was sent, THEN the error text also says that some records may have moved and
that the next run needs `--merge`. The store sets the mark before the first write goes out, because
a write whose answer is lost can still be applied.

Alternatives:

- A text report of its own, with one line for each scope. Rejected: it is a second format beside
  the view of the document, and it needs its own cleaning of each scope.
- A flat name such as `migrate-move-scope`. Rejected by C10: the owner chose a `scope` group.
- A new exit code for records that remain. Rejected: the meaning is the meaning of 8, a run that
  did part of its work.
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
only for a spine scope that `ParseRepoScope` of D12 reads as a spine. The request
sets `cross_spine`, a limit of 20, no `full`, and `former_scopes` to the derived scopes: the
spine scope, the overlay scope of a clone that has one, `rule:repo:<id>` and
`discovery:repo:<id>`.

Prime trusts no record of the answer until it passes two checks:

1. The `former_scopes` of the record holds one of the scopes that prime sent. An older server
   ignores the field of the request and answers with records of any scope. Those records fail
   this check, so an older server gives no moved line.
2. `ParseRepoScope` reads the present scope of the record as one of the four repository shapes,
   and its repository id is not `<id>`. A record that moved away and back fails this check (C16).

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
before `## Rules`:

```text
Scope moved: records of repo:github.com/a/app are now in repo:github.com/b/app. Update the origin remote of this clone.
```

The list of new scopes comes from one helper in `cmd/engram/prime.go` that the due line uses too.
The change takes the code out of `writePrimeDue`: the helper names at most
`primeScopesShown` scopes, cleans them with `consoleText`, and adds `, and <n> more scopes`
for the rest. The last sentence depends on the source of the spine scope. For the source
`git origin remote` it is the sentence above. For every other source it is
`Pass the new scope to engram.` and names no remote.

`primeDoc` gets the key `moved`, an object with `scopes` (always present, an empty list for no
move) and `error` (the Connect code of a failed read, left out otherwise), as `primeDue` holds its
error. The session-start hook prints the primer as it is, so the hook needs no change.

Alternatives:

- Its own code for the capped list. Rejected: the due line has the same rule in the same file.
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

### D11: Documents, the skill and generated files

- A new guide `docs-site/src/content/docs/guides/move-repository.md` (new) describes the event,
  the preview, the apply, the merge, the report and what an old clone sees.
- `docs-site/src/content/docs/reference/memory-record.md` gets the row of `former_scopes`.
- `docs-site/src/content/docs/guides/cli.md` gets the command, the flag `--former-scope` and the
  moved line of the primer.
- `docs-site/src/content/docs/guides/upgrade.md` gets the order of the roll-out (Migration Plan).
- `CLAUDE.md` gets the move, the key and the filter in its memory contract.
- `skill/engram/skills/curating-memory/SKILL.md` gets a short part on the moved line, beside its
  part on the due line: what the line means, that the agent tells the user to update the
  remote, and that new records go under the new scope after that. `task skills:vendor` copies the skill
  to `internal/skills/data`.
- `task proto:gen` writes `gen/go`, `gen/ts` and the copy under `ui/src/lib/gen`. `task
  surfaces:gen` writes the anchored regions and the help and catalog files.

The user-tier rule "No tool, RPC, CLI verb or migration step SHALL move records between tiers" of
the `user-scope-tier` spec stays true: a move maps a repository shape to the same shape, and no
argument can name a user-tier scope, because a repository id holds no colon.

### D12: One definition of the repository scope shapes

`internal/scope/repo.go` (new) holds the four repository shapes in one place:

- `ParseRepoScope(s)` returns the family (spine, overlay, rule or discovery), the repository id
  and the workspace name of a scope, and false for a scope of no repository shape.
- `RepoScope.String()` builds the scope from those three parts.
- `RepoID(s)` returns the segment after the first `repo` segment of a scope and the text before
  that segment. It ignores a tail after the id.

`Store.MoveScope` parses each scope of the facet answer, compares the id, and builds the target
with the new id (D2). `engram prime` builds the scopes of its moved request and parses the
present scope of each record with the same functions (D8). The two parsers that exist move to
`RepoID`: `primeRuleScopes` in `cmd/engram/prime.go` and `sameRepoAsCWD` in
`cmd/engram/spine_review_verify.go`. They do not use `ParseRepoScope`, because both read scopes
that a move does not cover, such as `repo:<id>:<tail>`, and their behaviour stays as it is. `Scopes.Spine` and `Scopes.Overlay` in
`internal/scope/scope.go` build their text through `RepoScope`.

`internal/scope` imports the standard library only, so `internal/store` can import it.

Alternatives:

- Write the shapes in `movescope.go` and again in `prime.go`. Rejected: that is a third and a
  fourth copy of a parse that two files already hold, and a shape that one copy misses is a
  record that a move leaves behind.
- Leave `primeRuleScopes` and `sameRepoAsCWD` as they are. Rejected: the copies then differ the
  next time a shape changes.

## Risks / Trade-offs

- [A server write races the move, R2] → The filtered write of D3 changes two keys and nothing
  else, the store paths of D1 take the list from their read inside the lock, and the second count
  reports each record that a whole write put back. The command then exits 8 and gives the command
  for the next run, with `--merge`.
- [A later whole write drops the list, R1] → The list is a field of the struct (D1), and the
  model test of I1 runs every write operation against a moved record.
- [An overlay scope is missed, R4] → The facet listing of D2 is complete, and a scenario test
  holds an overlay that sorts after 1024 other scopes.
- [A repository with only rules gives no line, R5] → The moved read names the rule scope and the
  discovery scope too (D8), with a scenario for it.
- [A keyed retry after the move stores a second record, R3] → Accepted by the owner. The guide
  says it.
- [The moved read makes session start slower] → It runs in parallel, and the measurement of D8
  comes before shipping. A failed read keeps the primer.
- [An older server updates a moved record and drops the list] → The Migration Plan puts the
  server first. See Not covered.
- [The page of 20 moved records hides a new scope] → See Not covered.
- [A typing error in the new id moves the records to a scope that no clone reads] → D4 refuses a
  new id that is not in the derived form, and the preview shows each target scope. A second move
  with the right id corrects the rest.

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
| A move covers the four scope shapes of a repository | D2, D3, D12 |
| A move keeps every other part of a record | D3 |
| A moved record lists its former scopes | D1, D3 |
| Only a move changes former scopes | D1 |
| A fetched record shows its former scopes | D1, D6, D7 |
| A move previews by default | D2, D5 |
| A target that holds records needs the merge flag | D4 |
| Repository ids are validated before any store call | D4 |
| The apply reports what moved and what remains | D3, D4, D5 |
| A failed apply says how to finish | D3, D5 |
| The move is an operator command only | D5 |
| A list read filters by former scope | D6, D10 |
| The primer says that the scope moved | D8, D12 |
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
Connect server of `cmd/engram/prime_test.go`. The stateful invariant I1 is a model test with
`pgregory.net/rapid`: the model is a map from record id to its scope and its list of former
scopes, and each step is one named operation. I2, I3 and I4 are property tests with the same
library.

## Reuse

- `internal/scope/repo.go` (new) follows the scope builders `Scopes.Spine` and `Scopes.Overlay`
  in `internal/scope/scope.go`, and takes over the parse of `primeRuleScopes` in
  `cmd/engram/prime.go` and of `sameRepoAsCWD` in `cmd/engram/spine_review_verify.go`. Its tests
  are in `internal/scope/repo_test.go` (new).
- `Store.MoveScope` in `internal/store/movescope.go` (new) follows `Store.RemapOwner` in
  `internal/store/store.go` for the count and the filtered write, the facet call of
  `internal/store/migrate_status.go` for the listing, and the guarded write by id of
  `internal/store/due.go` for records with a list.
- Its tests in `internal/store/movescope_test.go` (new) use the Qdrant fixture of
  `internal/store/storetest/storetest.go`.
- The field `FormerScopes` follows the other server-set fields of `Memory` in
  `internal/store/store.go`, and its carry follows the read inside the lock of `Store.Replace`
  in the same file. The race tests follow `TestReplaceCategoryRace` and its `hookEmbedder` in
  `internal/server/replacecategory_test.go`.
- The command in `cmd/engram/scope_move.go` (new) follows the owner remap command in
  `cmd/engram/migrate.go`: `registerDestructive` from `cmd/engram/destructive.go`,
  `renderOperator` of `cmd/engram/operator_output.go`, and the error classes of
  `cmd/engram/operror.go`.
- Its tests in `cmd/engram/scope_move_test.go` (new) follow `cmd/engram/migrate_test.go`.
- The catalog row goes into `internal/surfaces/toolclass.go`, and the meaning of exit 8 into
  `cmd/engram/catalog.go` and `cmd/engram/catalog_test.go`.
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
  its moves left, in order, since its last replace by id into a scope of a repository that the
  record was never in. Its scope is the scope of its last move, of its last replace by id or
  of its first store, whichever came last. Enforced: `internal/store/store.go`. Test:
  `TestModelStore` in `internal/store/model_store_test.go`, with the steps move, update, replace
  by id and mark due, and a check of scope and list after each step.
- I2: A move changes no key of a record other than `scope` and `former_scopes`, creates no record
  and deletes none, for any mix of owners, categories, derived states, lists of former scopes and
  scopes, including scopes whose repository id only starts with the old id. Enforced:
  `internal/store/movescope.go` (new). Test: `TestModelMoveScopeKeepsRecords` in
  `internal/store/movescope_test.go` (new), which compares every record before and after a drawn
  move.
- I3: The text primer and the JSON primer name the same moved scopes for the same answers of the
  server, and neither names a scope of the derived repository id. Enforced: `cmd/engram/prime.go`.
  Test: `TestPropertyPrimeMovedScopes` in `cmd/engram/prime_test.go`, which draws records with and
  without `former_scopes` and renders both forms.
- I4: For each family, id and workspace name, the parse of a built scope gives the same three
  parts, and a scope of no repository shape does not parse. Enforced: `internal/scope/repo.go`
  (new). Test: `TestPropertyRepoScopeRoundTrip` in `internal/scope/repo_test.go` (new).

## Not covered

- A server older than this change that updates or replaces a moved record writes the record
  without `former_scopes`. The record stays in its new scope, and it no longer counts for the
  moved line. The Migration Plan puts the server first, and the upgrade guide says so.
- A replace by id from an old clone names the old scope, and the record goes back there with its
  list unchanged. `store_discovery` and `store_rule` write the scope of the request, and a live
  spec needs that. The next run of the move finds the record. The guide says it.
- A keyed write that is tried again with its old key after the move stores a second record under
  the new scope (R3, accepted).
- A client with no session-start hook and no `engram prime` call is not told about a move (O1,
  accepted).
- Text inside a record that names the old repository id stays as it is: content, tags, citation
  refs and the `repo` key (C11).
- The moved line reads the 20 newest moved records that recall shows the caller. If all 20 are
  back in the derived repository and only older ones are elsewhere, the primer holds no line. If
  a second new repository id is held only by older records, the line does not name it. Both need
  two or more moves of one old id, with the old id used again in between.
- The moved count is exact only with no other write during the run. A record that another caller
  deletes from the target scope during the run makes the count one too low.
- Two moves that run at the same time are not ordered. Each one is a set of filtered writes, so
  no record is lost, and the second count of each run reports what it left.
- The command gives no progress output during a long apply. The writes of step 1 are one call for
  each scope.
- The old id is not held to the derived form, so a typing error in it finds no record and the
  command reports 0 records.
- An exact-scope move, a fold of an overlay into the spine and a copy for a fork are out of scope
  (C1, C5).
