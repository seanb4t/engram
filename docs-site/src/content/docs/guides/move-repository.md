---
title: Move a repository
description: Move the records of a repository to a new repository id with engram scope move, after the repository changed its owner or its name.
---

A repository scope holds the repository id, which a clone derives from its
`origin` remote: `git@github.com:a/app.git` gives `github.com/a/app`. When a
repository changes its owner or its name, a clone with the new remote derives
a new id, so it reads a new and empty scope. The records stay under the old
id, and no session of the new clone recalls them.

`engram scope move <old-id> <new-id>` moves those records to the new id. It
is an operator command: it reads and writes Qdrant directly, with the same
`ENGRAM_QDRANT_*` configuration as `engram serve`, and it moves the records
of every owner. No MCP tool and no Connect call moves a scope.

## What the move covers

The command moves the records of four scope shapes, for every owner:

| Old scope | New scope |
|---|---|
| `repo:<old-id>` | `repo:<new-id>` |
| `repo:<old-id>:ws:<workspace>` | `repo:<new-id>:ws:<workspace>` |
| `rule:repo:<old-id>` | `rule:repo:<new-id>` |
| `discovery:repo:<old-id>` | `discovery:repo:<new-id>` |

It moves a record in every state: archived, superseded, scheduled and expired
records move too. A scope of another repository whose id only starts with the
same text does not move.

A scope with another tail after the id stays where it is, and the preview
does not list it. Examples are `repo:<old-id>:<tail>` with a tail other than
`ws:<workspace>`, and `discovery:repo:<old-id>:<topic>`. To find such scopes,
run `engram list --cross-spine --output json` and read the `searched_scopes`
of the answer.

Both arguments are repository ids, not scopes. An id holds no colon, so
`repo:github.com/a/app` is a usage error (exit `2`). The new id must be in
the form that a clone derives. `github.com/b/app.git` and `github.com/b/app/`
are usage errors, and the message names the id to use. The old id has no such
rule, because it names what the store holds.

## Before the first move

Upgrade the server first. A server from before this command writes a moved
record without its `former_scopes` list on the next update of that record.
The record stays in its new scope, but the session primer no longer counts it
for the moved line. See the [upgrade guide](/guides/upgrade/).

Run the command with a CLI of the same release as the server.

Run the move while no session writes to the repository. A write during the
move is not lost, but it can leave a record in an old scope (see
[exit code 8](#exit-code-8-records-remain)), and a write that a client tries
again across the move can store a second record (see
[Effects to expect](#effects-to-expect)).

Finish an interrupted `engram reindex` before the move. `engram reindex
--resume` skips each record whose content, tags and embedder identity match,
so a record that moved after the first run keeps its old scope in the new
collection. If a move ran in between, run the move again with `--merge
--apply` against the new collection after the cutover.

## 1. Preview

```sh
engram scope move github.com/a/app github.com/b/app
```

Without `--apply` the command changes no record. It shows one row for each
old scope that holds records: the old scope (`from`), the target scope
(`to`), the number of records in the old scope (`records`) and the number of
records that the target scope holds now (`target_records`). The headline
gives the total. With `--output json` the same facts are one JSON document
with `dry_run` set to `true` and the total in `would_move`.

If no scope of the old id holds a record, the preview says so, and an apply
moves nothing and exits `0`.

## 2. Apply

```sh
engram scope move github.com/a/app github.com/b/app --apply
```

The apply moves the records, then counts the old scopes again and reports two
numbers: `moved` and `remaining`. When `remaining` is `0`, the command exits
`0` and the move is complete.

## A target that holds records: `--merge`

If a target scope already holds a record, an apply without `--merge` changes
no record. It exits `2` and names each such target scope. This protects a
repository id that is in use: for example, a session of a new clone stored a
record before the move ran.

To put the moved records beside the records of the target, add `--merge`:

```sh
engram scope move github.com/a/app github.com/b/app --merge --apply
```

The records that the target held stay as they are. They get no
`former_scopes` list.

## Exit code 8: records remain

A server write can put a record into an old scope while the move runs. The
second count finds it. The command then reports the number in `remaining`,
exits `8`, and prints the command for the next run.

The next run needs `--merge`, because the target scopes now hold the records
of the first run:

```sh
engram scope move github.com/a/app github.com/b/app --merge --apply
```

Run it until it exits `0`.

If a store call fails after the command sent its first write, the command
exits with the code of that failure, for example `5` for an unreachable
Qdrant. The error says that some records may have moved, because a write
whose answer was lost can still be applied. Run the preview to see what
remains, then run the command again with `--merge --apply` after the fault
clears. A second run is safe: it moves only the records that are still in
the old scopes.

| Exit code | Meaning |
|---|---|
| `0` | The preview ran, or the apply moved every record |
| `2` | A usage error, or a target scope holds records and `--merge` is absent. No record changed |
| `5` | Qdrant is unreachable. The error says whether a write was sent, so that some records may have moved |
| `8` | The apply ran, and records remain in an old scope. Run it again with `--merge --apply` |

## 3. Update each clone

Change the `origin` remote of each clone to the new address:

```sh
git remote set-url origin git@github.com:b/app.git
```

Until then, a clone derives the old id. Its session primer shows one line
that names the old scope and the new scope, and tells the user to update the
remote. See [Session primer](/guides/cli/#session-primer-engram-prime). The
old scope is empty for that clone, so its sessions recall nothing from the
repository until the remote changes.

## What stays as it is

- Each record keeps its id, its `short_id`, its owner, its visibility, its
  content, its vector and every other key. A supersession link still points
  at the same record.
- Text inside a record that names the old repository id stays: content,
  tags, citation refs and the `repo` key. The move changes the scope and
  `former_scopes`, and nothing else.
- A moved record lists the scope that it left in `former_scopes`, oldest
  first. See the [memory record reference](/reference/memory-record/).
  `engram get <id>` shows the list, and
  `engram list --former-scope <scope>` finds the records that left a scope.

## Effects to expect

- A write with an `idempotency_key` that a client tries again after the move
  can store a second record. The id of a keyed write comes from the owner,
  the scope and the key, so the same key under the new scope is a new write.
  Delete the second record. The same key under the old scope answers with
  the moved record, or with a conflict if the content differs.
- A replace by `id` from an old clone puts the record back. `store_discovery`
  and `store_rule` with an `id` write the scope of the request, and an old
  clone sends the old scope. The record keeps its `former_scopes` list. The
  next run of the move, with `--merge`, moves it again.
- A replace by `id` into a scope of a third repository, or into a scope of
  no repository such as `rule:user`, removes the `former_scopes` list of the
  record. The record then no longer counts for the moved line. So no client
  request puts a moved record into a repository that no move gave it.
- A client that does not run `engram prime` at session start gets no moved
  line. Tell the users of such a client to update the remote.

## Undo a move

Run the move with the two ids in the other order:

```sh
engram scope move github.com/b/app github.com/a/app --apply
```

Each record that goes back gets the scope that it left added to its
`former_scopes` list. No command removes the list.
