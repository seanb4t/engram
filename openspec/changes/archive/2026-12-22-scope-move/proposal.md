# Proposal

## Why

The scope of a repository comes from its `origin` URL. After a transfer to another owner or a
rename, a session derives a new scope, and every record under the old scope drops out of recall:
the repository rules, the memories, the discoveries, the workspace overlays and the live handoffs.
The rules are MUST-follow, and nothing tells the session that they are gone. The only fix today is
one record at a time, and a rule cannot be superseded, so a moved rule loses its `short_id` and
its history.

This change comes from #1289. Its decisions are in `explore.md`.

## What Changes

- A new operator command, `engram scope move <old-id> <new-id>`, moves every record of one
  repository id to another repository id. It acts on the whole store, for every owner, like
  `engram migrate-remap-owner`. It previews by default and writes only with `--apply`.
- One run moves the four scope shapes of a repository together: the spine (`repo:<id>`), each
  workspace overlay (`repo:<id>:ws:<name>`), the rule scope (`rule:repo:<id>`) and the discovery
  scope (`discovery:repo:<id>`). An overlay keeps its workspace name. The command has no form for
  one exact scope, so it cannot move a record between record families or into the user tier.
- The move rewrites `scope` in place. The id, the `short_id`, the supersession links, the
  citations, the validity window and every other key of a record stay as they are.
- Each moved record gets a new server-set payload key, `former_scopes`: the list of the scopes
  that the record was in, oldest first. A fetched record shows it, read-only, in each lane. No
  client can set it.
- If a target scope already holds records, the command refuses unless the operator passes
  `--merge`. The preview shows the record count on both sides for each scope.
- The apply reports how many records moved and how many remain in the old scopes. A server write
  can race the move, so if any records remain, the apply exits non-zero. A second run is safe.
- The list read of Connect and `engram list` get an optional former-scope filter. It returns the
  records that the caller can read and that formerly were in the named scope.
- `engram prime` gets a moved line directly under the scope header. The line shows as long as the
  caller can read a record that formerly was in the derived scope and is now in another scope. It
  names the present scope and tells the user to update the `origin` remote of the clone. The JSON
  primer holds the same fact.

Out of scope:

- A copy of the records for a fork. A fork derives its own id and starts empty.
- A move of one exact scope, and so the folding of a stale overlay into its spine. The
  short-name spines of #872 are in scope, and its stale overlays are not.
- A lasting second name for a scope. The old id does not resolve to the moved records, because
  another repository can take the old id later.
- A hint in a new, empty scope before any move ran. It is #1296.
- A rewrite of text that names the old id. The content, the tags, the citation refs and the
  `repo` key of a record stay as written.
- An undo command. A move back undoes a plain move, and `former_scopes` keeps an undo of a merge
  possible later.
- A moved sign on the search and list answers. Only the primer tells, so a client with no session
  hook and no `engram prime` is not told.
- A move by a caller for their own records only, and any MCP tool for the move.
- Any detection of a redirect on the git host. Scope derivation stays local.

## Capabilities

### New Capabilities

- `scope-move`: the move of a repository's records to another repository id. It covers the
  operator command with its preview, its apply and its merge gate, the four scope shapes that
  move together, what a move keeps on a record, the `former_scopes` key and who sees it, and the
  former-scope filter of the list read.

### Modified Capabilities

- `session-primer`: the primer gains the moved line, with its place in the order of the primer,
  its rule for showing and its field in the JSON primer.
- `collection-provisioning`: the recall payload indexes gain `former_scopes`, because the primer
  filters on it at each session start.

## Impact

- MCP tool schemas: the input schemas are deliberately unchanged. No tool moves a scope, and
  `list_memory` gets no new argument. The record that a tool returns gains the optional
  `former_scopes` field.
- Connect proto (compatibility decision): affected, and additive. The request of the list read
  gains an optional former-scope filter, and the record message gains `former_scopes`. No RPC is
  new and no field changes its meaning.
- CLI: affected. The new operator command `engram scope move`, a new flag of `engram list`, the
  former scopes in the render of `engram get`, and the moved line of `engram prime`.
- Console (`ui/`): deliberately unchanged in behavior. The generated client is built again from
  the proto.
- Helm chart: deliberately unchanged. The change adds no setting.
- Error hint codes: no new code is planned. A rejected filter value reuses an existing code.
- `ENGRAM_` setting keys: deliberately unchanged.
- Stored payload keys (compatibility decision): one new server-set key, `former_scopes`. It is
  additive. A record with no such key never moved, so no backfill and no migration step is
  needed, and the `internal/migrate` registry is deliberately unchanged. An update writes the whole
  payload, so if an older server updates a moved record, it drops the key. The operator upgrades
  the server before the first move.
- docs-site: affected. A new guide for a repository transfer or rename, the memory record
  reference, the CLI guide and the session primer page.
- engram skill: affected. The guidance for the session primer says what the moved line means and
  what the agent tells the user.
- CLAUDE.md memory contract: affected. One paragraph on the move, `former_scopes` and the moved
  line.
- Sibling changes: none is needed first. The open change `review-queue` (#1083) proposes a
  `supersede_memory` call for a record in a short-name scope with a full-id twin, one record at a
  time and for the caller's own records. It keeps that path. This change gives the operator a
  second path for the whole scope.
