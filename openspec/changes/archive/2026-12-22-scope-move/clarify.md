# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words. The issue that the requester
means is #1289.

## Questions

None.

The owner answered each question of behavior in four rounds on 2026-12-21, and `explore.md` holds
the answers as the choices C1 to C6 and C8 to C10. The owner also saw and accepted the choices
that the agent made, C7 and C11 to C15, the risks R3, R6 and R7, and the objection O1.

Four points that the exploration left open have an answer in a file.

- The index of `former_scopes`. engram ensures its recall payload indexes on every provisioning
  of a collection (`openspec/specs/collection-provisioning/spec.md`), and an operator command
  provisions the collection as it opens the store (`StoreFromEnv` in `internal/server/tools.go`).
  So no separate step creates the index.
- An older server. It ignores a request field that it does not know, so it answers the moved read
  of the primer with records of any scope. Its records carry no `former_scopes`. So the primer
  takes a record as moved only if the record itself lists a derived scope in `former_scopes`.
- The exit codes. `cmd/engram/client_common.go` holds the taxonomy: 2 for a usage or validation
  error, and 8 for a partial result. A refused move exits 2. An apply that leaves records in the
  old scopes exits 8.
- A record that moved before. One filtered write cannot append to a list, so the move writes such
  records in groups that share the same list. design.md describes it.
