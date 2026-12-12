---
verdict: approve-with-notes
phase: plan
reviewed_at: 2026-12-12T02:13:54+00:00
head: 9f5cbbd453431c0873d44b3d0c0d13937a02093e
round: 1
next_id: 9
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
| Stop store_rule and store_discovery from replacing a record of another category. Each verb rejects a target of another category with a typed error, and writes nothing. | goal | store_rule replaces only a rule; store_discovery replaces only a discovery; No operation changes the category of a record |
| A replace of a record of the same category keeps working, and so does an id that does not exist. | goal | store_rule replaces only a rule; store_discovery replaces only a discovery |
| The check runs after the owner gate, so a record of another owner stays indistinguishable from a missing one. | goal | store_rule replaces only a rule; store_discovery replaces only a discovery; A concurrent write never lets store_rule replace another record; A concurrent write never lets store_discovery replace another record |
| Run the check before the embed call, which costs money, and again under the lock. | goal | store_rule replaces only a rule; store_discovery replaces only a discovery; A concurrent write never lets store_rule replace another record; A concurrent write never lets store_discovery replace another record |
| State the behavior on the MCP, Connect and CLI lanes, and test each. | goal | store_rule replaces only a rule; store_discovery replaces only a discovery |
| **BREAKING**: `store_rule` with `id` rejects a target that is not a rule, and writes nothing. | what-changes | store_rule replaces only a rule; No operation changes the category of a record |
| **BREAKING**: `store_discovery` with `id` rejects a target that is not a discovery, and writes nothing. | what-changes | store_discovery replaces only a discovery; No operation changes the category of a record |
| Both rejections are one typed error with one fixed text. Connect returns `failed_precondition`, and the CLI exits with code 2. | what-changes | store_rule replaces only a rule; store_discovery replaces only a discovery |
| The check runs after the owner gate and before the embed call. It runs again under the per-record lock, together with the owner, so a record that a concurrent call writes is safe too. | what-changes | store_rule replaces only a rule; store_discovery replaces only a discovery; A concurrent write never lets store_rule replace another record; A concurrent write never lets store_discovery replace another record |
| A replace of a record of the same category does not change. An `id` that names no record still creates one. A target with external origin still gives `store_rule` the external-origin error. | what-changes | store_rule replaces only a rule; store_discovery replaces only a discovery |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-1 | plan-approach | should-fix | in-change | D2 rejects a declared rule with field=id because it cannot bind on the imported Rule.id. At head the proto gate skips a message that lacks any of the rule's SurfaceFields. Rule has only id, message and expression, so SurfaceFields such as id, content, scope and summary exclude it. | design.md > D2: One typed sentinel, `store.ErrReplaceCategory` — "from a declared rule. Rejected: the rule cannot bind," | Correct the claim in Context and D2. Either keep the sentinel and give a reason that holds (the owner's decision of 2026-12-03 and parity with the external-origin error), or declare the rule with narrowed SurfaceFields. |  |  | next-change |
| R-2 | plan-edges | should-fix | in-change | No planned race test for store_rule lands another owner's record that also fails the category or external-origin check. The only cross-owner race lands a rule, which passes both. A build that checks external origin or category before owner passes every planned test and tells the caller what another owner holds under that UUID. | design.md > D4: The second check runs under the lock, on owner and category — "The owner comparison is needed here. Without it, the category error tells a caller that another" | Add two scenarios to the requirement, and a subtest for each to TestReplaceCategoryRace in task 1.1: a `decision` memory of another owner, and a `source` discovery of another owner, land under the id of a store_rule call. Assert store.ErrNotFound, neither the category error nor the external-origin error, and an unchanged record. State in D4 that UpsertRule compares the owner before the existing external-origin check. |  |  | false-test |
| R-3 | plan-edges | should-fix | in-change | No planned race test for store_discovery lands another owner's record of another category. The cross-owner race lands a discovery, which passes the category check, so a build that compares category before owner passes every planned test and leaks the record's existence. | specs/discovery-memory/spec.md > Scenario: A discovery of another owner appears under the id of a store_discovery call — "**WHEN** a discovery of another owner lands under that UUID before the write" | Add a scenario to the requirement and its subtest to TestReplaceCategoryRace in task 1.1: a `decision` memory of another owner lands under the id of a store_discovery call. Assert store.ErrNotFound, not store.ErrReplaceCategory, and an unchanged record. |  | severity? blocker 0.71 | false-test |
| R-4 | plan-edges | should-fix | in-change | The requirement says a rejected replace changes no field, but the planned state machine compares only category, content and archived state. The helper of the test that Reuse names as the pattern also skips visibility, archived_at, superseded_by and the validity window, which the 'unchanged' scenarios depend on. | specs/discovery-memory/spec.md > Requirement: No operation changes the category of a record — "replace by `id` from the verb of another category SHALL change no field of the record." | In D5 and tasks 2.1, 2.2 and 2.4, plan a comparison of the whole store.Memory that Store.Get returns before and after each rejected replace, in the scenario subtests and in the rejected-replace step of TestModelReplaceCategory. |  |  | false-test |
| R-5 | plan-approach,plan-edges | suggestion | in-change | pap-2: I1 says no operation changes a stored category. A store_memory or schedule_memory with idempotency_key writes a deterministic UUID with Upsert, with no lock and no second check, so it can overwrite a rule or discovery that landed under that UUID during its embed. Not covered does not list it.; ped-4: A keyed store_memory or schedule_memory writes at a deterministic id through Store.Upsert, with no lock and no second check. If a record lands there after its replay check, for example from a concurrent call with the same key and another category, the write replaces it and changes its category. I1 says no operation does this. | design.md > Invariants — "I1: No operation changes the category of a stored record." | pap-2: Add the keyed store_memory and schedule_memory race to Not covered, or limit I1 to a replace by id.; ped-4: Add this race to `## Not covered`, and limit I1 to a replace by id and to sequential operations. |  | severity? should-fix 0.60 |  |
| R-6 | plan-edges | suggestion | in-change | MCP store_memory checks only that category is present, so it can store category `discovery` in any scope, and store_discovery with id then replaces that memory. `## Not covered` lists only the same gap for category `rule`. | design.md > Not covered — "A record of category `rule` outside a rule scope. `store_memory` accepts `category` `rule` in any" | Extend the first item of `## Not covered` to a record of category `discovery` outside a discovery scope. |  | severity? should-fix 0.65 |  |
| R-7 | plan-edges | suggestion | in-change | Both store_rule requirements say that each record of the caller that is not a rule gives the category error. A record with external origin is not a rule and gives the external-origin error, as D3, D4 and one scenario say. The race requirement has no scenario for this input. | specs/rule-memory/spec.md > Requirement: A concurrent write never lets store_rule replace another record — "not a rule SHALL give the category error." | Except a record with external origin in the text of both store_rule requirements, and add a race scenario in which a `source` discovery of the caller lands under the id and the call gives the external-origin error. |  | severity? should-fix 0.67 |  |
| R-8 | plan-edges | suggestion | in-change | If a record of the same owner and the same category lands between the checks, the write goes through with a newly minted short_id. The short_id that the other call returned then names no record. No scenario and no `## Not covered` item states this. | internal/server/rules.go:159 — "if shortID == "" {" | Add the case to `## Not covered`, next to the delete between the check and the write. |  |  |  |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 9f5cbbd453431c0873d44b3d0c0d13937a02093e | 11f5b8bc1483e94740d2b2f7bb7b3b15ee748bb4c8934ca6651d88f9770d044d | d0d7046cfd66 | approve-with-notes | 8 | 0 | 0 | 0 |  |

## Judge

judge: 16 questions, 0.001 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Lens notes

- plan-approach: D4 puts the external-origin check between the owner check and the category check, but describes checkReplace as one function that returns both of the outer errors. The builder must run the origin check inside checkReplace, or split the call, to get the stated order. The existing subtest 'UpsertRule refuses a stored external record' fails if category runs before origin. No planned scenario fails if origin runs before owner.
- plan-approach: The operation list of 'No operation changes the category of a record' leaves out schedule_memory, which shares the write path of store_memory.
- plan-approach: The cited tests, functions, error mapping, flag texts, proto comments, skill passages and Taskfile targets exist at head and hold what the design says, except the binding claim of pap-1.
- plan-approach: The engram record 2qwgm6n9q7 is not readable from here. Clarify Q7 of the archived change 2026-12-05-discovery-research-notes records the same owner decision of 2026-12-03.
- plan-edges: I1: No operation changes the category of a stored record \| enforced at checkReplace in internal/store/store.go for Replace and UpsertRule, none for a keyed Store.Upsert (ped-4) \| boundary test TestModelReplaceCategory, sequential only
- plan-edges: I2: A replace by id never writes over a record of another owner \| enforced at checkReplace in internal/store/store.go \| boundary test TestReplaceCategoryRace, same-category records only (ped-1, ped-2)
- plan-edges: I3: A rejected replace makes no embed call \| enforced at the first check in rules.go and tools.go \| boundary test the store_rule and store_discovery memory scenarios. It does not hold for a rejection under the lock, which comes after the embed, so I3 reads better as 'a replace that the first check rejects'.
- plan-edges: I4: The owner decision always comes before the external-origin and category decisions \| enforced at OwnedOrAbsent before the first check and at checkReplace under the lock \| boundary test exists for the first check, none under the lock (ped-1, ped-2)
- plan-edges: I5: A not-found error never echoes a resolved UUID \| enforced at the handler re-wrap \| boundary test the short_id scenarios for the first check. In the race only a UUID can name an absent record, so a race subtest proves the re-wrap only if it sends a non-canonical form, such as an uppercase UUID.
- plan-edges: I6: A record with external origin never becomes a rule \| enforced at rules.go and Store.UpsertRule, unchanged \| boundary test 'UpsertRule refuses a stored external record' already pins external origin before category for the caller's own record
- plan-edges: After task 1.1 the store check alone rejects each target, so only the embed count in the two memory scenarios proves the first check of tasks 2.1 and 2.2.
- plan-edges: No existing enforcement script applies to this change, so no probe was run. No test was run.
- plan-fit: Every Reuse row names a pattern that exists and is the closest one: ErrExternalOriginRule (store.go:458), the errExternalOriginRule case in connecterror.go:81, and the named tests. The design places both checks in UpsertRule and Replace, which are the existing under-lock sites, so no new write path appears.
- plan-fit: The server-side alias errExternalOriginRule (identity.go:167) is the pattern the Connect mapping uses. Task 1.2 should add an alias for ErrReplaceCategory the same way, or use the store value directly. The design does not state which.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | should-fix | in-change | next-change | ["artifact",["design.md","D2: One typed sentinel, `store.ErrReplaceCategory`"],"from a declared rule. Rejected: the rule cannot bind,"] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | D2 rejects a declared rule with field=id because it cannot bind on the imported Rule.id. At head the proto gate skips a message that lacks any of the rule's SurfaceFields. Rule has only id, message and expression, so SurfaceFields such as id, content, scope and summary exclude it. |
| R-2 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D4: The second check runs under the lock, on owner and category"],"The owner comparison is needed here. Without it, the category error tells a caller that another"] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | No planned race test for store_rule lands another owner's record that also fails the category or external-origin check. The only cross-owner race lands a rule, which passes both. A build that checks external origin or category before owner passes every planned test and tells the caller what another owner holds under that UUID. |
| R-3 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Scenario: A discovery of another owner appears under the id of a store_discovery call"],"**WHEN** a discovery of another owner lands under that UUID before the write"] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? blocker 0.71 | No planned race test for store_discovery lands another owner's record of another category. The cross-owner race lands a discovery, which passes the category check, so a build that compares category before owner passes every planned test and leaks the record's existence. |
| R-4 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: No operation changes the category of a record"],"replace by `id` from the verb of another category SHALL change no field of the record."] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | The requirement says a rejected replace changes no field, but the planned state machine compares only category, content and archived state. The helper of the test that Reuse names as the pattern also skips visibility, archived_at, superseded_by and the validity window, which the 'unchanged' scenarios depend on. |
| R-5 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I1: No operation changes the category of a stored record."] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? should-fix 0.60 | pap-2: I1 says no operation changes a stored category. A store_memory or schedule_memory with idempotency_key writes a deterministic UUID with Upsert, with no lock and no second check, so it can overwrite a rule or discovery that landed under that UUID during its embed. Not covered does not list it.; ped-4: A keyed store_memory or schedule_memory writes at a deterministic id through Store.Upsert, with no lock and no second check. If a record lands there after its replay check, for example from a concurrent call with the same key and another category, the write replaces it and changes its category. I1 says no operation does this. |
| R-6 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Not covered"],"A record of category `rule` outside a rule scope. `store_memory` accepts `category` `rule` in any"] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? should-fix 0.65 | MCP store_memory checks only that category is present, so it can store category `discovery` in any scope, and store_discovery with id then replaces that memory. `## Not covered` lists only the same gap for category `rule`. |
| R-7 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/rule-memory/spec.md","Requirement: A concurrent write never lets store_rule replace another record"],"not a rule SHALL give the category error."] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? should-fix 0.67 | Both store_rule requirements say that each record of the caller that is not a rule gives the category error. A record with external origin is not a rule and gives the external-origin error, as D3, D4 and one scenario say. The race requirement has no scenario for this input. |
| R-8 | 1 | 1 | suggestion | in-change |  | ["path","internal/server/rules.go",159] | fixed | c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | If a record of the same owner and the same category lands between the checks, the write goes through with a newly minted short_id. The short_id that the other call returned then names no record. No scenario and no `## Not covered` item states this. |
