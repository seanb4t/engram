# scope-move Specification

## Purpose

Moves the records of a repository to another repository id after a transfer or a rename, keeps on each record the scopes that it was in, and lets a caller find the records that left a scope.

## Requirements

### Requirement: A move covers the four scope shapes of a repository

WHEN an operator runs `engram scope move <old-id> <new-id> --apply`, engram SHALL set the scope of every record in `repo:<old-id>`, in each `repo:<old-id>:ws:<name>`, in `rule:repo:<old-id>` and in `discovery:repo:<old-id>` to the same shape of `<new-id>`. It SHALL do so for the records of every owner. An overlay SHALL keep its workspace name. A record in any other scope SHALL stay where it is.

#### Scenario: Each record family moves

- **GIVEN** `repo:github.com/a/app` holds a memory and a handoff with a validity window, `repo:github.com/a/app:ws:feature` holds a memory, `rule:repo:github.com/a/app` holds a rule, and `discovery:repo:github.com/a/app` holds a discovery
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** the memory and the handoff are in `repo:github.com/b/app`, the overlay memory is in `repo:github.com/b/app:ws:feature`, the rule is in `rule:repo:github.com/b/app`, and the discovery is in `discovery:repo:github.com/b/app`
- **AND** none of the four old scope shapes holds a record

#### Scenario: Records of two owners

- **GIVEN** `repo:github.com/a/app` holds a record of owner A and a record of owner B
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** both records are in `repo:github.com/b/app`, and each keeps its owner

#### Scenario: A repository id that only starts the same

- **GIVEN** `repo:github.com/a/app-ui`, `repo:github.com/a/app/sub` and `repo:github.com/a/application:ws:feature` each hold a record
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** the three records are in the scopes where they were

#### Scenario: Scopes with no repository id

- **GIVEN** `user`, `rule:user`, `discovery:user`, `project:app` and `rule:project:app` each hold a record
- **WHEN** `engram scope move app github.com/b/app --apply` runs
- **THEN** the five records are in the scopes where they were

#### Scenario: A short-name repository id

- **GIVEN** `repo:app` holds a record, and `rule:repo:app` holds a rule
- **WHEN** `engram scope move app github.com/b/app --apply` runs
- **THEN** the record is in `repo:github.com/b/app`, and the rule is in `rule:repo:github.com/b/app`

#### Scenario: An overlay among many scopes

- **GIVEN** the store holds records in 1500 scopes, and `repo:github.com/a/app:ws:feature` holds one record
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** that record is in `repo:github.com/b/app:ws:feature`

#### Scenario: Nothing to move

- **GIVEN** no scope of `github.com/a/app` holds a record
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** the command says that it moved 0 records, changes no record, and exits 0

### Requirement: A move keeps every other part of a record

A move SHALL change only the `scope` and the `former_scopes` of a record. The id, the `short_id`, the content, the owner, the actor, the visibility, the category, the tags, the supersession links, the citations, the validity window, the archived state, the due state and the creation time SHALL stay as they were. A caller SHALL read a moved record under the new scope by the same rules as before the move.

#### Scenario: A rule keeps its handle

- **GIVEN** `rule:repo:github.com/a/app` holds a `shared` rule with the `short_id` `n6m4as49mr`
- **WHEN** the repository moves to `github.com/b/app`
- **THEN** `list_rules` for `rule:repo:github.com/b/app` returns the rule with the `short_id` `n6m4as49mr`, and another authenticated caller can read it

#### Scenario: Supersession links stay

- **GIVEN** `repo:github.com/a/app` holds a record and the record that supersedes it
- **WHEN** the repository moves to `github.com/b/app`
- **THEN** both records keep their ids, the predecessor still names its successor, and the successor still names its predecessor

#### Scenario: Each derived state stays

- **GIVEN** `repo:github.com/a/app` holds an archived record, a superseded record, an expired record and a scheduled record that is not yet active
- **WHEN** the repository moves to `github.com/b/app`
- **THEN** `get_memory` returns each of the four records with the same derived state and the scope `repo:github.com/b/app`
- **AND** a `list_memory` call for `repo:github.com/b/app` returns none of the four

#### Scenario: A caller who does not own the record

- **GIVEN** `repo:github.com/a/app` holds a `private` record and a `shared` record of owner A
- **WHEN** the repository moves to `github.com/b/app` and owner B lists `repo:github.com/b/app`
- **THEN** the result holds the `shared` record and never the `private` record

#### Scenario: A search finds a moved record

- **GIVEN** `repo:github.com/a/app` holds a record about the retry policy of the queue
- **WHEN** the repository moves to `github.com/b/app` and its owner searches `repo:github.com/b/app` for the retry policy of the queue
- **THEN** the result holds that record

#### Scenario: Text that names the old id stays

- **GIVEN** a record in `repo:github.com/a/app` whose content, one tag and one citation ref hold the text `github.com/a/app`
- **WHEN** the repository moves to `github.com/b/app`
- **THEN** the content, the tags and the citations of the record are the same as before

### Requirement: A moved record lists its former scopes

WHEN a move changes the scope of a record, engram SHALL add the scope that the record leaves to the end of the `former_scopes` list of that record. A record that no move changed SHALL have no `former_scopes`.

#### Scenario: The first move

- **GIVEN** a record in `repo:github.com/a/app` that never moved
- **WHEN** the repository moves to `github.com/b/app`
- **THEN** the `former_scopes` of the record is `["repo:github.com/a/app"]`

#### Scenario: A second move

- **GIVEN** a record in `repo:github.com/b/app` with the `former_scopes` `["repo:github.com/a/app"]`
- **WHEN** the repository moves to `github.com/c/app`
- **THEN** the `former_scopes` of the record is `["repo:github.com/a/app", "repo:github.com/b/app"]`

#### Scenario: A move back

- **GIVEN** a record that moved from `repo:github.com/a/app` to `repo:github.com/b/app`
- **WHEN** the repository moves back to `github.com/a/app`
- **THEN** the record is in `repo:github.com/a/app` with the `former_scopes` `["repo:github.com/a/app", "repo:github.com/b/app"]`

#### Scenario: Records with and without former scopes in one run

- **GIVEN** `repo:github.com/b/app` holds one record that moved there from `repo:github.com/a/app` and one record that was stored there
- **WHEN** the repository moves to `github.com/c/app`
- **THEN** the first record lists `["repo:github.com/a/app", "repo:github.com/b/app"]`, and the second lists `["repo:github.com/b/app"]`

#### Scenario: A record that never moved

- **WHEN** a caller stores a record and fetches it
- **THEN** the record has no `former_scopes`

### Requirement: Only a move changes former scopes

After any sequence of the operations store, schedule, update, replace by id, supersede, set visibility, archive, restore, mark due and reindex, the `former_scopes` of a record SHALL be the list that the moves of that record wrote, with one exception. IF a replace by id names a scope that is not a scope of the repository that the record is in, and not a scope of a repository of one of its `former_scopes`, THEN the server SHALL write the record with no `former_scopes`. No request of a client SHALL carry the list, add a scope to it or change a scope in it.

#### Scenario: An update of a moved record

- **GIVEN** a record with the `former_scopes` `["repo:github.com/a/app"]`
- **WHEN** its owner updates its content, its tags and its summary
- **THEN** the record still has the `former_scopes` `["repo:github.com/a/app"]` and the scope that the move gave it

#### Scenario: A discovery replaced by id

- **GIVEN** a discovery with the `former_scopes` `["discovery:repo:github.com/a/app"]`
- **WHEN** its owner replaces it with `store_discovery` and its id
- **THEN** the discovery still has the `former_scopes` `["discovery:repo:github.com/a/app"]`

#### Scenario: A rule replaced by id

- **GIVEN** a rule with the `former_scopes` `["rule:repo:github.com/a/app"]`
- **WHEN** its owner replaces it with `store_rule` and its id
- **THEN** the rule still has the `former_scopes` `["rule:repo:github.com/a/app"]`

#### Scenario: A rule replaced by id with its old scope

- **GIVEN** a rule in `rule:repo:github.com/b/app` with the `former_scopes` `["rule:repo:github.com/a/app"]`
- **WHEN** its owner replaces it with `store_rule`, its id and the scope `rule:repo:github.com/a/app`
- **THEN** the rule is in `rule:repo:github.com/a/app` and still has the `former_scopes` `["rule:repo:github.com/a/app"]`

#### Scenario: A rule replaced by id into a scope of another repository

- **GIVEN** a rule in `rule:repo:github.com/b/app` with the `former_scopes` `["rule:repo:github.com/a/app"]`
- **WHEN** its owner replaces it with `store_rule`, its id and the scope `rule:repo:github.com/c/other`
- **THEN** the rule is in `rule:repo:github.com/c/other` and has no `former_scopes`

#### Scenario: A discovery replaced by id into a scope of another repository

- **GIVEN** a discovery in `discovery:repo:github.com/b/app` with the `former_scopes` `["discovery:repo:github.com/a/app"]`
- **WHEN** its owner replaces it with `store_discovery`, its id and the scope `discovery:repo:github.com/c/other`
- **THEN** the discovery is in `discovery:repo:github.com/c/other` and has no `former_scopes`

#### Scenario: A rule replaced by id into the user tier

- **GIVEN** a rule in `rule:repo:github.com/b/app` with the `former_scopes` `["rule:repo:github.com/a/app"]`
- **WHEN** its owner replaces it with `store_rule`, its id and the scope `rule:user`
- **THEN** the rule is in `rule:user` and has no `former_scopes`

#### Scenario: A reindex

- **GIVEN** a record with the `former_scopes` `["repo:github.com/a/app"]`
- **WHEN** `engram reindex` copies the collection to a new collection
- **THEN** the copy of the record has the `former_scopes` `["repo:github.com/a/app"]`

#### Scenario: No write request carries the field

- **WHEN** the input schema of each MCP write tool and each write request message of Connect is read
- **THEN** none of them holds a `former_scopes` field

### Requirement: A fetched record shows its former scopes

WHEN a caller fetches a moved record that they can read, the record SHALL carry its `former_scopes`: in the result of `get_memory`, in the full shape of a recall result, in the record message of Connect and in the text of `engram get`. The compact recall shape of MCP SHALL NOT carry it.

#### Scenario: Fetch by id on MCP

- **GIVEN** a record that moved from `repo:github.com/a/app`
- **WHEN** its owner calls `get_memory` with its id
- **THEN** the result holds `former_scopes` with `repo:github.com/a/app`

#### Scenario: Fetch on Connect and on the CLI

- **GIVEN** a record that moved from `repo:github.com/a/app`
- **WHEN** its owner runs `engram get <id>`
- **THEN** the text names `repo:github.com/a/app` as a former scope, and `engram get <id> --output json` holds `former_scopes` with that scope

#### Scenario: The compact recall shape

- **GIVEN** a record that moved from `repo:github.com/a/app`
- **WHEN** its owner calls `list_memory` without `full`
- **THEN** the entry of the record holds no `former_scopes`

#### Scenario: A shared record read by another caller

- **GIVEN** a `shared` rule of owner A that moved from `rule:repo:github.com/a/app`
- **WHEN** owner B calls `get_memory` with its id
- **THEN** the result holds `former_scopes` with `rule:repo:github.com/a/app`

#### Scenario: A record that never moved is fetched

- **WHEN** a caller runs `engram get <id>` for a record that never moved
- **THEN** the text holds no line about former scopes

### Requirement: A move previews by default

WHEN `engram scope move` runs without `--apply`, it SHALL change no record. It SHALL show, for each old scope that holds records, the number of records there, the target scope and the number of records in the target scope, and it SHALL show the total. With `--output json` it SHALL write one JSON document with the same facts and a `dry_run` value of true.

#### Scenario: A preview

- **GIVEN** `repo:github.com/a/app` holds 77 records, `rule:repo:github.com/a/app` holds 5 rules, and no scope of `github.com/b/app` holds a record
- **WHEN** `engram scope move github.com/a/app github.com/b/app` runs
- **THEN** the output names both old scopes with 77 and 5 records, their target scopes with 0 records, and a total of 82
- **AND** the output names `--apply`, every record is where it was, and the command exits 0

#### Scenario: A preview with a target that holds records

- **GIVEN** `repo:github.com/a/app` holds 4 records, and `repo:github.com/b/app` holds 9 records
- **WHEN** `engram scope move github.com/a/app github.com/b/app` runs
- **THEN** the output gives 9 records for the target scope and names `--merge`, and the command exits 0

#### Scenario: A preview as JSON

- **GIVEN** `repo:github.com/a/app` holds 77 records
- **WHEN** `engram scope move github.com/a/app github.com/b/app --output json` runs
- **THEN** stdout is one JSON document with `dry_run` true, one entry for the scope with its target and both counts, and a count of 77 records to move

### Requirement: A target that holds records needs the merge flag

IF a target scope of the move holds a record and the operator did not pass `--merge`, THEN `engram scope move --apply` SHALL change no record, SHALL exit 2, and SHALL name `--merge` and each target scope that holds records on stderr. WHERE the operator passes `--merge`, the move SHALL put the records of the old scopes beside the records of the target scopes.

#### Scenario: A used target without the flag

- **GIVEN** `repo:github.com/a/app` holds 4 records, and `repo:github.com/b/app` holds 9 records
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** the command exits 2, stderr names `--merge` and `repo:github.com/b/app`, and every record is where it was

#### Scenario: Only the rule scope of the target holds records

- **GIVEN** `repo:github.com/a/app` holds 4 records and `rule:repo:github.com/a/app` holds 2 rules, `repo:github.com/b/app` holds none, and `rule:repo:github.com/b/app` holds 1 rule
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** the command exits 2, stderr names `rule:repo:github.com/b/app`, and every record is where it was

#### Scenario: A merge

- **GIVEN** `repo:github.com/a/app` holds 4 records, and `repo:github.com/b/app` holds 9 records
- **WHEN** `engram scope move github.com/a/app github.com/b/app --merge --apply` runs
- **THEN** `repo:github.com/b/app` holds 13 records, each with the id that it had
- **AND** the 4 moved records list `repo:github.com/a/app` in `former_scopes`, and the other 9 have no `former_scopes`

#### Scenario: The flag with an empty target

- **GIVEN** `repo:github.com/a/app` holds 4 records, and no scope of `github.com/b/app` holds a record
- **WHEN** `engram scope move github.com/a/app github.com/b/app --merge --apply` runs
- **THEN** the 4 records are in `repo:github.com/b/app`, and the command exits 0

### Requirement: Repository ids are validated before any store call

IF `<old-id>` or `<new-id>` is missing, empty or blank, holds a colon, or both are the same, THEN `engram scope move` SHALL make no store call, SHALL exit 2, and SHALL name the argument on stderr. The same SHALL hold for a `<new-id>` that is not in the form that engram derives from a remote, and the message SHALL then name the id in that form.

#### Scenario: A scope in place of an id

- **WHEN** `engram scope move repo:github.com/a/app github.com/b/app` runs
- **THEN** the command exits 2, and stderr names `<old-id>` and says that a repository id holds no scope prefix

#### Scenario: A colon in the new id

- **WHEN** `engram scope move github.com/a/app rule:user --apply` runs
- **THEN** the command exits 2, stderr names `<new-id>`, and no record changes

#### Scenario: An empty id

- **WHEN** `engram scope move "" github.com/b/app` runs
- **THEN** the command exits 2, and stderr names `<old-id>`

#### Scenario: The same id twice

- **WHEN** `engram scope move github.com/a/app github.com/a/app` runs
- **THEN** the command exits 2, and stderr says that the two ids are the same

#### Scenario: A new id with a suffix that no clone derives

- **WHEN** `engram scope move github.com/a/app github.com/b/app.git --apply` runs
- **THEN** the command exits 2, stderr names `<new-id>` and `github.com/b/app`, and no record changes

#### Scenario: A new id with a slash at its end

- **WHEN** `engram scope move github.com/a/app github.com/b/app/` runs
- **THEN** the command exits 2, and stderr names `<new-id>` and `github.com/b/app`

#### Scenario: An old id in a form that no clone derives

- **GIVEN** `repo:github.com/a/app.git` holds a record
- **WHEN** `engram scope move github.com/a/app.git github.com/a/app --apply` runs
- **THEN** the record is in `repo:github.com/a/app`, and the command exits 0

#### Scenario: One argument

- **WHEN** `engram scope move github.com/a/app` runs
- **THEN** the command exits 2, and stderr names `<new-id>`

### Requirement: The apply reports what moved and what remains

WHEN `engram scope move --apply` finishes its writes, it SHALL count the records in the old scopes again and SHALL report the number of records that it moved and the number that remain. IF any record remains, THEN the command SHALL exit 8 and SHALL name `--merge`, and a later run of the same command with `--merge` SHALL move the records that remain. With `--output json` the command SHALL write one JSON document with the same facts and a `dry_run` value of false.

#### Scenario: A clean apply

- **GIVEN** the old scopes of `github.com/a/app` hold 82 records
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs and no other write happens
- **THEN** the output says that 82 records moved and that 0 remain, and the command exits 0

#### Scenario: A record enters an old scope during the move

- **GIVEN** the old scopes of `github.com/a/app` hold 82 records
- **WHEN** the apply runs, and a caller stores one record in `repo:github.com/a/app` after the writes of the move and before its second count
- **THEN** the output says that 82 records moved and that 1 record remains, it names `--merge`, and the command exits 8

#### Scenario: More records enter than were there

- **GIVEN** `repo:github.com/a/app` holds 1 record
- **WHEN** the apply runs, and a caller stores 3 records in `repo:github.com/a/app` after the writes of the move and before its second count
- **THEN** the output says that 1 record moved and that 3 records remain, and the command exits 8

#### Scenario: A second run

- **GIVEN** an apply left 1 record in `repo:github.com/a/app`
- **WHEN** `engram scope move github.com/a/app github.com/b/app --merge --apply` runs
- **THEN** that record is in `repo:github.com/b/app`, the output says that 1 record moved and that 0 remain, and the command exits 0

#### Scenario: A second run without the merge flag

- **GIVEN** an apply left 1 record in `repo:github.com/a/app` and moved the others to `repo:github.com/b/app`
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply` runs
- **THEN** the command exits 2, stderr names `--merge`, and the record is still in `repo:github.com/a/app`

#### Scenario: An apply as JSON

- **GIVEN** the old scopes of `github.com/a/app` hold 82 records
- **WHEN** `engram scope move github.com/a/app github.com/b/app --apply --output json` runs
- **THEN** stdout is one JSON document with `dry_run` false, a moved count of 82 and a remaining count of 0

### Requirement: A failed apply says how to finish

IF a store call of `engram scope move --apply` fails after the command sent its first write, THEN the command SHALL exit with the code of that failure, and SHALL say on stderr that some records may have moved and that the next run needs `--merge`. A write whose answer is lost counts as sent.

#### Scenario: The store fails after the first scope

- **GIVEN** `repo:github.com/a/app` holds 4 records, and `rule:repo:github.com/a/app` holds 2 rules
- **WHEN** the apply runs, and the store becomes unreachable after the write of the first scope
- **THEN** the command exits 5, and stderr says that some records may have moved and names `--merge`

#### Scenario: The first write lands and its answer is lost

- **GIVEN** `repo:github.com/a/app` holds 4 records
- **WHEN** the apply runs, the store applies the first write, and the answer of that write does not arrive
- **THEN** the store call returns an error and the mark that a write was sent, and the 4 records are in `repo:github.com/b/app`

#### Scenario: The store fails before any write

- **WHEN** the apply runs, and the store is unreachable from the start
- **THEN** the command exits 5, and stderr does not name `--merge`

### Requirement: The move is an operator command only

The move of a scope SHALL exist as the operator command `engram scope move` only. No MCP tool and no Connect RPC SHALL move a scope. `engram catalog` SHALL list the command with a blast radius that is mutating, destructive and idempotent.

#### Scenario: The catalog entry

- **WHEN** `engram catalog` runs
- **THEN** the document holds the command `scope move` with a blast radius that is not read-only, is destructive and is idempotent

#### Scenario: No tool and no RPC

- **WHEN** the MCP tool list and the Connect service descriptor are read
- **THEN** no tool and no RPC moves a scope

### Requirement: A list read filters by former scope

WHERE a Connect list request names scopes in `former_scopes`, or `engram list` names them with `--former-scope`, engram SHALL return only records whose `former_scopes` holds one or more of the named scopes. The owner rules, the recall gate, the paging and every other filter of the list SHALL apply as without the filter. The `list_memory` tool of MCP SHALL take no such argument.

#### Scenario: Records that left a scope

- **GIVEN** the caller owns 3 records that moved from `repo:github.com/a/app` to `repo:github.com/b/app`, and 2 records that were stored in `repo:github.com/b/app`
- **WHEN** the caller runs `engram list --cross-spine --former-scope repo:github.com/a/app`
- **THEN** the result holds exactly the 3 moved records

#### Scenario: Two former scopes

- **GIVEN** a memory that moved from `repo:github.com/a/app` and a rule that moved from `rule:repo:github.com/a/app`
- **WHEN** the caller lists across every readable scope with the former scopes `repo:github.com/a/app` and `rule:repo:github.com/a/app`
- **THEN** the result holds both records

#### Scenario: The filter with a scope

- **GIVEN** a record that moved from `repo:github.com/a/app` to `repo:github.com/b/app`
- **WHEN** the caller lists `repo:github.com/c/app` with the former scope `repo:github.com/a/app`
- **THEN** the result holds no record

#### Scenario: Derived states

- **GIVEN** an archived, a superseded, an expired and a not-yet-active scheduled record that each moved from `repo:github.com/a/app`
- **WHEN** their owner lists across every readable scope with the former scope `repo:github.com/a/app`
- **THEN** the result holds none of the four
- **AND** the same list with the include flag of a state holds the records of that state

#### Scenario: Records of another caller

- **GIVEN** a `private` record and a `shared` record of owner A that each moved from `repo:github.com/a/app`
- **WHEN** owner B lists across every readable scope with the former scope `repo:github.com/a/app`
- **THEN** the result holds the `shared` record and never the `private` record

#### Scenario: An empty former scope

- **WHEN** a Connect list request holds an empty string in `former_scopes`
- **THEN** the server rejects it with `invalid_argument` and `field=former_scopes hint=format`, and `engram list --cross-spine --former-scope ""` exits 2 with the same envelope

#### Scenario: Too many former scopes

- **WHEN** a Connect list request holds 17 scopes in `former_scopes`
- **THEN** the server rejects it with `invalid_argument` and `field=former_scopes hint=too_many`

#### Scenario: The MCP tool has no such argument

- **WHEN** the input schema of the `list_memory` tool is read
- **THEN** it holds no `former_scopes` property
