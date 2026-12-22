---
verdict: approve
phase: plan
reviewed_at: 2026-12-21T22:55:19+00:00
head: 97c24a6780caf3a8caee50f6c7368edcfae57521
round: 3
next_id: 16
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| There is an issue open about copying/moving a repo I believee. lets explore a change for this | goal | A move covers the four scope shapes of a repository; A move keeps every other part of a record; The primer says that the scope moved |
| A new operator command, `engram scope move <old-id> <new-id>`, moves every record of one repository id to another repository id. It acts on the whole store, for every owner, like `engram migrate-remap-owner`. It previews by default and writes only with `--apply`. | what-changes | A move covers the four scope shapes of a repository; A move previews by default; Repository ids are validated before any store call; The move is an operator command only |
| One run moves the four scope shapes of a repository together: the spine (`repo:<id>`), each workspace overlay (`repo:<id>:ws:<name>`), the rule scope (`rule:repo:<id>`) and the discovery scope (`discovery:repo:<id>`). An overlay keeps its workspace name. The command has no form for one exact scope, so it cannot move a record between record families or into the user tier. | what-changes | A move covers the four scope shapes of a repository; Repository ids are validated before any store call |
| The move rewrites `scope` in place. The id, the `short_id`, the supersession links, the citations, the validity window and every other key of a record stay as they are. | what-changes | A move keeps every other part of a record |
| Each moved record gets a new server-set payload key, `former_scopes`: the list of the scopes that the record was in, oldest first. A fetched record shows it, read-only, in each lane. No client can set it. | what-changes | A moved record lists its former scopes; Only a move changes former scopes; A fetched record shows its former scopes |
| If a target scope already holds records, the command refuses unless the operator passes `--merge`. The preview shows the record count on both sides for each scope. | what-changes | A target that holds records needs the merge flag; A move previews by default |
| The apply reports how many records moved and how many remain in the old scopes. A server write can race the move, so if any records remain, the apply exits non-zero. A second run is safe. | what-changes | The apply reports what moved and what remains |
| The list read of Connect and `engram list` get an optional former-scope filter. It returns the records that the caller can read and that formerly were in the named scope. | what-changes | A list read filters by former scope; Recall payload indexes ensured on every provisioning |
| `engram prime` gets a moved line directly under the scope header. The line shows as long as the caller can read a record that formerly was in the derived scope and is now in another scope. It names the present scope and tells the user to update the `origin` remote of the clone. The JSON primer holds the same fact. | what-changes | The primer says that the scope moved; The moved line says what to do; The JSON primer holds the moved scopes; A failed moved read keeps the primer; Prime emits a session primer; Prime failures; Recall payload indexes ensured on every provisioning |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | a3bcf077ad53a3ea170668d097c6093918ccc13c | 45386cd4812f9a88d862cd05e6bd2e21c2dd604c054bc4493b360fc1defb65f4 | e023332a4e30 | changes-requested | 15 | 0 | 0 | 0 |  |
| 2 | plan | check | 246ecade645eaaf62ab280c843b5d2a0f8b6e66e | 21e6bfbd87fa3758cfa2d57b7b4ab3592e7a895cf163204151e844767994b36c | 0ccf5775df16 | approve | 0 | 0 | 0 | 0 |  |
| 3 | plan | check | 97c24a6780caf3a8caee50f6c7368edcfae57521 | 0a4c2f3f59d35c8309d2ddc9152db81d6f930c930cb1de77621b24afb62c63f8 | 0ccf5775df16 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/scope-move/spec.md","Requirement: The apply reports what moved and what remains"],"A later run of the same command SHALL move the records that remain."] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? should-fix 0.65 | pap-1: After a partial apply without --merge, a second run of the same command exits 2 and moves nothing, because the first run filled the target scope and the merge gate of D4 then refuses. The requirement says that the same command moves the rest.; ped-1: A rerun of the same command without --merge does not move the remainder: the first apply filled the target, so the merge gate refuses with exit 2. The same happens after an apply that fails between its writes. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/scope-move/spec.md","Requirement: The apply reports what moved and what remains"],"SHALL print the number of records that it moved and the number that remain"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | pap-3: D5 computes moved as the count before minus the count that remains. In the scenario where a record enters an old scope after the writes, 82 records move and 1 remains, and the report says that 81 moved.; ped-2: The moved count is wrong when a record enters an old scope during the apply. With 82 records before and 1 new one, 82 move but the report says 81. If more records enter than were there before, the difference is negative, and wraps in an unsigned count. |
| R-3 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["proposal.md","Impact"],"engram skill: affected. The guidance for the session primer says what the moved line means and"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? should-fix 0.77 | The proposal says that the engram skill changes to explain the moved line to the agent. D11 does not list the skill, and no task edits it or runs its regeneration, so the agent gets no guidance on the line. |
| R-4 | 1 | 1 | blocker | in-change | drift | ["artifact",["specs/scope-move/spec.md","Requirement: A move covers the four scope shapes of a repository"],"in each `repo:<old-id>:ws:<name>`, in `rule:repo:<old-id>` and in `discovery:repo:<old-id>` to the same shape of `<new-id>`."] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | The design writes the repository scope shapes and the repository-id parse again, in movescope.go and in prime.go. Two parsers of the id of a scope already exist (primeRuleScopes, sameRepoAsCWD), and internal/scope already builds the spine and overlay forms. No decision or Reuse row names any of them. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The record holds `former_scopes` in its struct"],"A replace by id cannot name another scope than the scope of the record, so the scope of the"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | scope? deviates-design 0.86 | pap-2: D1 says that a replace by id cannot name another scope. At head, store_discovery and store_rule write the scope of the request, and a current spec has a scenario that does it. So a replace from an old clone puts a moved record back in the old scope, and I1 is false.; ped-3: D1 rests on a guard that does not exist: a replace by id takes the scope of the request, and the live rule-memory spec requires that. An old clone that replaces a moved rule with its old scope puts it back there, so the scope half of I1 is false. |
| R-6 | 1 | 1 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","D1: The record holds `former_scopes` in its struct"],"current record, as `internal/server/tools.go` carries the external origin (`carriedExternal`)."] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | scope? in-change 0.90; severity? blocker 0.62 | The carry across a replace by id reads the list in the handler, before the embed call. A move that lands between that read and the write loses its `former_scopes` entry. `Store.Replace` already reads the record again under its lock, but the plan does not use that read. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The move in the store"],"Record that the test fails with the old `Store.Update`, which writes the scope of its argument."] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | Task 2.4 adds only a move step to `TestModelStore`, which has no update, replace by id or mark due step. So the test of I1 never runs the writes that could drop the list, and it cannot fail with the old `Store.Update` as the task says. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The move in the store"],"The subtest \\"An overlay among many scopes\\" seeds 1500 scopes."] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | The test with 1500 scopes can pass with a fixed facet limit of 1024. Nothing in the task puts the overlay past the first 1024 values, so the doubled limit of D2 can be absent and the test still passes. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D3: A move is a filtered write of two keys"],"`qdrantPayloadOpBatchSize` ids, and its filter also holds `scope == S`, as the guarded write"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | No test drives step 2 of the move past one write of 32 ids. The scenarios with a list hold one record, and the generator of the property test draws no `former_scopes`, so it runs step 1 only. A move that writes only the first batch passes. |
| R-10 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D6: The former-scope filter of the list read"],"more than 16 scopes (`field=former_scopes hint=too_many`), as an `invalid_argument`. Sixteen is a"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | The limit of 16 former scopes is tested on one side only. The plan sends 17 and expects a rejection, but no test sends 16 and expects an answer, so a check that rejects 16 passes. |
| R-11 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D9: The moved line and the JSON key"],"With more than three new scopes, the line names three and then `and <n> more`."] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? suggestion 0.76 | The moved line's rule (name three scopes, then count the rest, each through consoleText) re-does the capped scope list of writePrimeDue in the same file. The design gives it its own wording and no shared helper. |
| R-12 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The command, its output and its exit codes"],"Text output has one line for each source scope that holds records, then a total line, then for a"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | D5 plans its own text report (scope lines, then total, then hints). Operator commands render text through renderOperator, a headline plus a sanitized view of the JSON document. D5 names no reason to differ and no consoleText for scope names, which hold client-supplied workspace names. |
| R-13 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The command, its output and its exit codes"],"command prints the report and exits 8, the code for a partial result in"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | D5 reuses exit code 8 without the wiring each non-mapper exit code has. The catalog and its allowlist say 8 comes from `engram setup` only, so `engram catalog` would misstate what 8 from `scope move` means. No decision or task changes either. |
| R-14 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D8: The moved read of the primer"],"sets `cross_spine`, a limit of 20, no `full`, and `former_scopes` to the derived scopes: the"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? should-fix 0.70 | If the 20 newest moved records are all back in the derived repository, prime shows no moved line although older records are in another repository. Not covered names a missing second id, not a missing line. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/scope-move/spec.md","Requirement: Repository ids are validated before any store call"],"is missing, empty or blank, holds a colon, or both are the same"] | fixed | 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | An id that no clone can derive passes the validation: `github.com/b/app.git`, `github.com/b/app/` or an id with a space at an end. The apply then moves every record to a scope that no session reads. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/scope-move/.openspec.yaml | 3f5a7d47a2c564542ae7d03b7488fb3f186bbef9 |  |
| openspec/changes/scope-move/clarify.md | a4db183279e59021a461de62ac7e3320334d85c2 |  |
| openspec/changes/scope-move/design.md | 82a8a807d21410b12a8f58e337739e8a5eac3ffb |  |
| openspec/changes/scope-move/explore.md | bb43bbc61912b19d927053ef404029ae0206df25 |  |
| openspec/changes/scope-move/proposal.md | 98f293b3891eb58809f09ac2fd4c91385907cefc |  |
| openspec/changes/scope-move/specs/collection-provisioning/spec.md | 229605a3d460d5e352d608fa1d04e1f18bc128ba |  |
| openspec/changes/scope-move/specs/scope-move/spec.md | 87389be64eb80d1dcff5b6bd15255e285d728fb9 |  |
| openspec/changes/scope-move/specs/session-primer/spec.md | 2c0d2983bca8b0f041d2e334ded95343d2c1bcec |  |
| openspec/changes/scope-move/tasks.md | sha256:095066f229de792b2cf06e12d1768f98ec006ed84f16759a81dc278730ec92cc |  |
