---
name: scope-move
mode: full
status: adopted
recall: done
---

# Exploration: scope-move

## Problem

Question: A repository gets a new owner or name. How does an operator move all its records to the new scope id, and how does a session learn that its scope moved?

Why: The scope id comes from the `origin` URL. After a transfer or a rename, a session derives a new id, and the rules, memories, discoveries, overlays and handoffs under the old id drop out of recall. The rules are MUST-follow, so the loss is silent and it matters. The only fix today is one record at a time, and a rule cannot be superseded. Source: GitHub issue #1289.

If nothing is done: Each moved repository loses its recall until somebody stores each record again by hand. A rule loses its `short_id` and its history. The short-name duplicate spines of #872 stay split.

- K1: Payload changes are additive only. No migration applies automatically. A mutating operator command previews by default and writes only with `--apply`.
- K2: No command moves a record between tiers or between families. A memory stays a memory, a rule stays a rule, a discovery stays a discovery, and nothing enters or leaves the user tier.
- K3: Memory is explicit. The change adds no write and no redirect that the user did not ask for.
- K4: `owner`, `actor` and the authz rules stay as they are.
- K5: Scope derivation uses local git only, with no network call.
- K6: The change states its effect on each lane: MCP, Connect and CLI.

## Parts

- The store operation that moves the scope family of one repository id.
- The operator command, with preview, `--apply` and the gate for a target that holds records.
- The record of where a moved record came from.
- The notice at session start for a clone that still derives the old id.
- The documents: a guide for a repository transfer, the memory contract and the skill.

## Facts

| id | fact | source |
|---|---|---|
| F1 | `scope` is one payload key with a keyword index. | `internal/store/store.go:791`, `internal/store/store.go:849` |
| F2 | `RemapOwner` counts the matching records, then sets `owner` with one filtered `SetPayload` over the whole collection, with no subject. A dry run returns the count only. | `internal/store/store.go:3782` |
| F3 | `migrate-remap-owner` goes through `registerDestructive`: it previews by default and writes with `--apply`. It opens the store from the environment and talks to Qdrant directly. | `cmd/engram/migrate.go:148`, `cmd/engram/destructive.go:133` |
| F4 | Four scope shapes hold a repository id: `repo:<id>`, `repo:<id>:ws:<workspace>`, `rule:repo:<id>` and `discovery:repo:<id>`. | `cmd/engram/spine_review_verify.go:196`, `internal/scope/scope.go:36` |
| F5 | A client derives the id from the `origin` URL. The Go package and the hook script share one case table. | `internal/scope/scope.go:99`, `skill/engram/hooks/lib/scope.py`, `openspec/specs/scope-derivation/spec.md` |
| F6 | The user-tier spec says that no tool, RPC, CLI verb or migration step moves records between tiers. | `openspec/specs/user-scope-tier/spec.md` |
| F7 | The point id of a keyed write is a UUIDv5 of owner, scope and key. The content fingerprint does not hold the scope. | `internal/server/idempotency.go:39`, `internal/server/idempotency.go:93` |
| F8 | The payload keys `repo`, `workspace`, `worktree_path` and `base_dir` come from the client. They were empty in six sampled live records. | `internal/store/store.go:850`, `engram list --full --output json` |
| F9 | A citation has the kind `file`, `commit`, `url` or `repo`, and `citations[].ref` has a keyword index. Live `url` refs hold the GitHub path of the repository. | `internal/server/tools.go:1477`, `internal/store/store.go:808`, `engram list --full --output json` |
| F10 | `Store.Update` reads a record and writes the whole payload back. Its lock is inside one process. | `internal/store/store.go:2721`, engram `86q25vq6jf` |
| F11 | `ListScopes` reads at most 1000 points, so its list of scopes is not complete on a large store. | `internal/store/store.go:2475` |
| F12 | `MigrateStatus` uses a Qdrant facet for exact counts of each value of one key. | `internal/store/migrate_status.go:143` |
| F13 | In the live store, the old scope of the example repository holds memories and rules, the new scope holds none, and the local clone still has the old remote. | `engram list --scope <scope> --output json`, `git remote get-url origin` |
| F14 | #872 lists short-name spines (`repo:<dir>`) beside the full-id spines of the same repositories, and stale overlays. | `gh issue view 872` |
| F15 | The primer reads `rule:repo:<id>`, `rule:user`, the spine, the overlay and `user`. It omits an empty group. | `openspec/specs/session-primer/spec.md` |
| F16 | The server holds no cache that is keyed by scope. | `rg -i cache internal/server` |
| F17 | No stored decision, assumption or `not-building` record is about moving a scope. Related records: `z8kh3h9a38` (owner remap), `e8k7mxb1v6` (additive only, preview and apply), `86q25vq6jf` (whole-payload write). | engram `search_memory` |
| F18 | `Store.Update` builds the payload from the `Memory` struct, so it drops a key that the struct does not hold. `Reindex` copies the raw payload. | `internal/store/store.go:842`, `internal/store/store.go:4164` |
| F19 | The embedded text is the content, the tags and the queries. The scope is not part of it, so a move needs no new vector. | `internal/server/tools.go:1711`, `internal/server/rules.go:144` |
| F20 | The migration registry holds one step, and `CurrentVersion` is 1. The later keys for due state, origin and revalidation came with no step, because a missing key has a meaning. | `internal/migrate/migrate.go:54`, `internal/migrate/registry.go:29` |
| F21 | A filtered set-payload call merges several fields into each matching point. A facet returns the values sorted by count, up to a limit, with no next page. | https://qdrant.tech/documentation/manage-data/payload/ |
| F22 | `listFilter` with an empty scope adds no category condition, so a cross-spine list also reads rule and discovery scopes. | `internal/store/store.go:1996` |
| F23 | A keyed write with the same key and other content is rejected with `ErrIdempotencyConflict`. | `internal/server/connecterror.go:89`, `internal/server/model_idempotency_test.go:105` |
| F24 | The MCP tools declare no output schema. | `rg OutputSchema internal/server` |

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | One filtered set-payload call can set `scope` and `former_scopes` on each matching record. | A record gets the new scope without its origin, and the move needs one write for each record. | tested | F2, F21 | none: tested |
| A2 | No reader needs a record to stay in the scope where it was written, apart from the id of a keyed write. | A moved record breaks a lookup or needs a new vector. | tested | F7, F16, F19 | none: tested |
| A3 | A cross-spine list reads rule and discovery scopes too. | A repository that holds only rules is not told that it moved. | tested | F22 | none: tested |
| A4 | A user updates the remote of a clone after the primer says that the scope moved. | The clone keeps writing to the old scope, and a later run with `--merge` moves those records. | accepted | The operator chose C2 in round 1. | none: C2 is not hard to undo |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Which events does the change handle? | A transfer or rename, and a merge into a scope that already holds records. A copy for a fork is left out. | operator | no | yes | yes |
| C2 | What happens in a clone that still derives the old id after a move? | The session start says that the scope moved and names the new one. No second name for a scope stays in use. | operator | no | yes | yes |
| C3 | Whose records does one run move? | The records of every owner in the scope. It is an operator command over the whole store, like the owner remap. | operator | no | yes | yes |
| C4 | What does a move write to each record? | It rewrites `scope` in place and appends the old scope to a new server-set list key, `former_scopes`, oldest first. The id, the `short_id`, the links, the windows and every other key stay. | operator | yes | yes | yes |
| C5 | Which scopes can one run move? | A whole repository only. The command takes the old and the new repository id and moves the four shapes of F4 together, and an overlay keeps its workspace name. It rejects an id that is empty, that holds a colon, or that equals the other id. There is no form for one exact scope, so folding an overlay into its spine is left out. | operator | no | yes | yes |
| C6 | Does a session in a new, empty scope get a hint before any move ran? | No. It is left out, and a follow-up issue records it, because it first needs a complete scope listing (F11). | operator | no | yes | yes |
| C7 | What happens if the target holds records? | The command refuses unless the operator passes `--merge`. The preview shows the count on both sides for each scope. | agent | no | yes | yes |
| C8 | How does the primer ask the server whether its scope moved? | The list read of Connect and `engram list` get an optional former-scope filter. The primer lists one record that formerly was in its scope and reads its present scope. The MCP input schemas do not change. | operator | yes | yes | yes |
| C9 | When does the primer show the moved line? | As long as the caller can read a record that formerly was in the derived scope. A new repository that takes the old id sees the line too. | operator | no | yes | yes |
| C10 | What is the command? | `engram scope move <old-id> <new-id>`, in a new `scope` group. It previews by default, writes with `--apply`, and takes `--merge`. | operator | no | yes | yes |
| C11 | Does a move rewrite text that names the old id? | No. The content, the tags, the citation refs and the `repo` key stay as written, and the guide says so. | agent | no | yes | yes |
| C12 | Who sees `former_scopes`? | A fetched record shows it, read-only, in each lane. No client can set it. | agent | no | yes | yes |
| C13 | Does the change add an undo command? | No. A move back undoes a plain move. `former_scopes` keeps an undo of a merge possible later. | agent | no | yes | yes |
| C14 | What does the apply report? | The number of records moved and the number that remain in the old scopes. It exits non-zero if any remain, and a second run is safe. | agent | no | yes | yes |
| C15 | Where is the moved line, and what does it say? | Directly under the scope header of the primer: that the records of the old scope are now in the new scope, and that the user updates the origin remote of the clone. The JSON primer holds the same fact. | agent | no | yes | yes |
| C16 | Which present scopes does the moved line name? | Only scopes that differ from the derived scope, so a move back never points a scope at itself. | agent | no | no | no |
| C17 | Does the new key need a migration step? | No. A record with no `former_scopes` never moved, and the schema version does not change (F20). | agent | no | no | no |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C4 | Rewrite `scope` in place and add `former_scopes` to each moved record. The primer notice reads that key. | A1, A2 | F2, P3 |
| C4 | Rewrite `scope` in place and keep a separate table of moves. The records do not know their origin, so a merge cannot be undone. | A2 | F2 |
| C4 | Write a new record in the new scope and supersede the old one. Each id and `short_id` changes, and a rule cannot be superseded. | none | GitHub issue #1289, open point 1 |
| C8 | An optional former-scope filter on the list read. It reuses the authz and the recall gate of the list. | A3 | F22 |
| C8 | A dedicated read that takes a scope and returns the scopes that its records moved to. It needs no list semantics, but it is one more RPC and CLI verb. | none | round 3 of this exploration |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | The repository id in the `scope` of each record (four shapes, F4) | `engram scope move` rewrites the scope in place and adds the old scope to `former_scopes` | The same command, for a transfer to another owner | not supported: a fork derives its own id and starts empty (C1) | With `--merge`. Each record keeps its origin in `former_scopes`, and no id changes, so no two records collide | A new repository at the old id uses the old scope as any scope. Its primer shows the moved line while the caller can read moved records (C9). No read or write is redirected |
| N2 | The payload key `former_scopes` | not supported: the name is fixed after the first move. A new name needs an additive migration step | It stays on the record, and the next move appends to it | `Reindex` copies the raw payload, so the key goes to the new collection (F18) | Each record keeps its own list | A record that is deleted and stored again has no list, which is right, because it never moved |
| N3 | The workspace name in an overlay scope | not supported: a renamed worktree derives another overlay today, and this change does not touch that | The overlay moves with its repository and keeps the name | not supported: no copy (C1) | With `--merge`, an overlay of the same name in the target takes the records | The same name gives the same overlay, as today |
| N4 | The id of a keyed write, made from owner, scope and key (F7) | The id does not change. The same key under the new scope stores a second record (R3) | As for a rename | not supported: no copy (C1) | The ids of both sides differ, so nothing collides | The same key under the old scope answers with the moved record, or with a conflict if the content differs (F23, R3) |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | What happens to an old name after a rename or a transfer | borrow | official documentation of redirects after a repository rename or transfer, and of the reuse of the old name | https://docs.github.com/en/repositories/creating-and-managing-repositories/renaming-a-repository https://docs.github.com/en/repositories/creating-and-managing-repositories/transferring-a-repository | The host redirects the old name and tells the user to update each clone. If a new repository takes the old name, the host deletes the redirect. So an old id can come back as another repository, and a second name must not last. |
| P2 | How a lasting redirect fails | borrow | security write-up of redirect hijacking after a rename, where the old name is registered again | https://checkmarx.com/blog/attacking-the-software-supply-chain-with-a-simple-rename/ https://blog.github.com/security/supply-chain-security/how-to-stay-safe-from-repo-jacking/ | A silent redirect hides the rename from its users, and whoever takes the old name gets their traffic. Telling the user is safer than resolving the old name without a sign. |
| P3 | A command that moves stored data to a new path | borrow | documentation of a command that moves a mounted engine or namespace to a new path, and what happens to references to the old path | https://developer.hashicorp.com/vault/docs/concepts/mount-migration https://developer.hashicorp.com/vault/docs/commands/secrets/move | The move keeps the data and its configuration, the old path stops, and references to the old path in other objects are a documented cleanup for the operator. The move does not rewrite them. |

## Walkthrough

- The operator transfers the repository on the host.
- With the Qdrant environment of the store, the operator runs `engram scope move github.com/old-owner/app github.com/new-owner/app`. The preview prints one line for each scope and a total, and writes nothing (C7, C10):

  ```text
  preview: move github.com/old-owner/app to github.com/new-owner/app
    repo:github.com/old-owner/app               77 -> repo:github.com/new-owner/app (0 there)
    repo:github.com/old-owner/app:ws:feature     3 -> repo:github.com/new-owner/app:ws:feature (0 there)
    rule:repo:github.com/old-owner/app           5 -> rule:repo:github.com/new-owner/app (0 there)
  85 record(s) to move; re-run with --apply to move
  ```

- If a target scope holds records, the preview says so, and `--apply` refuses until the operator adds `--merge` (C7).
- The operator runs the command again with `--apply`. It prints the number moved and the number that remain, and exits non-zero if any remain (C14):

  ```text
  moved 85 record(s) to github.com/new-owner/app; 0 remain in the old scopes
  ```

- A session starts in a clone that still has the old remote. The primer shows the moved line directly under the scope header (C9, C15):

  ```text
  Memory spine scope: repo:github.com/old-owner/app
  Spine scope source: git origin remote
  Scope moved: records of repo:github.com/old-owner/app are now in repo:github.com/new-owner/app. Update the origin remote of this clone.
  ```

- The user runs `git remote set-url origin <new URL>`. The next session derives the new scope and gets its rules and memories as before.
- `engram get <id>` of a moved record shows its former scopes (C12). `engram list --cross-spine` with the former-scope filter lists what a move touched (C8).

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A later update of a moved record drops `former_scopes`, because `Store.Update` writes the whole payload from the struct. | designed-out | The key is a field of the `Memory` codec, and an invariant test holds that no sequence of writes changes it (F10, F18). |
| R2 | A server write races the move, and a record stays in, or returns to, the old scope. | designed-out | The apply counts the old scopes again after the write and reports the remainder with a non-zero exit. A second run moves the rest (C14, F2, F10). |
| R3 | A keyed write is retried across the move: the new scope stores a second record, and the old scope answers with the moved record or a conflict. | accepted | The operator accepted it in round 4. The guide says to run the move while no session writes (F7, F23). |
| R4 | The move misses an overlay scope, because a facet stops at its limit and Qdrant has no prefix match on a keyword. | designed-out | The store operation lists the scopes completely, or it fails if the list reaches the limit. A scenario test holds an overlay (F21). |
| R5 | A repository that holds only rules is not told that it moved. | designed-out | The filter of the primer covers the former spine scope and the former rule scope, and a scenario test holds this case (A3, F22). |
| R6 | A user of a shared server finds their records in another scope that an operator chose. | accepted | The operator chose in round 1 that one run moves the records of every owner (C3). The primer tells each user (C2). |
| R7 | Text that names the old id goes stale, and an old link stops if another repository takes the old name. | accepted | The operator accepted in round 2 that a move rewrites no text (C11, P1). |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C4, C8, the Options rows, N1 to N4, `internal/server/tools.go:1711`, `internal/store/store.go:842` | O1 |
| old-data | C17, F20, N2, `internal/migrate/registry.go`, `internal/store/store.go:789` | none |
| evidence | A1 to A4, R1 to R7, the four rounds of the conversation | none |
| cells | C3, C5, C7, C10, C13, C16, C17 | none |
| undecided | the walkthrough, the parts, R1 to R7 | none |
| unasked | C8, C12, the parts | none |
| prior-art | P1, P2, P3 and their pages | none |
| contradiction | K1 to K6, C2 with C9, C8 with C12, F6 with C5 | O2 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C2 | Only the primer tells. A client with no session hook and no `engram prime` is not told, and a read of the old scope by name returns nothing with no sign, so its user still loses the rules without notice. | accepted | The operator accepted this limit in round 4. A moved field on the read answers is an additive change for later. | yes |
| O2 | C8 | C8 said that the MCP schemas do not change, but C12 adds `former_scopes` to a fetched record in each lane, and the MCP lane is one of them. | fixed | C8 now says that the MCP input schemas do not change. The tools declare no output schema (F24), and the operator accepted C12 in round 3. | yes |

## Not yet specified

- The exit code and the wording of each refusal, and the blast-radius row of the command in `internal/surfaces/toolclass.go`.
- The name of the filter in the proto and of the flag of `engram list`, and the name of the field in the JSON primer.
- Which provisioning step creates the keyword index of `former_scopes` on a collection that exists.
- What the primer does if the server is older and does not know the filter.
- How the move writes `former_scopes` on a record that moved before, where one filtered call cannot append.
