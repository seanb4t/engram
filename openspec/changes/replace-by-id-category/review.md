---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-12T03:32:11+00:00
head: ca4b2b148cb3b1d3edda7426575e4e5e576df10c
round: 2
next_id: 19
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-9 | verify | blocker | in-change | Task 4.1 is not done. Its gate half has evidence: the recorded run of `task` exited 0. What remains is the pull request body, with the release note for the new rejection and the overlap with #1225. | tasks.md > 4. Integration — "- [ ] 4.1 Run the full gates. Verify with `task`. In the pull request body, add a release note for the new rejection and" | Write the pull request body with the release note and the #1225 overlap, then tick 4.1. No code change is needed. |  | severity? should-fix 0.70 | unmet-requirement |
| R-10 | verify | blocker | in-change | Task 4.1 is not done. Its gate half has a recorded run of `task` with exit code 0, but its box is open, and the release note and the #1225 overlap of the pull request body remain. | tasks.md > 4. Integration — "- [ ] 4.1 Run the full gates. Verify with `task`." | Write the pull request body with the release note and the #1225 overlap, then tick 4.1. The code needs no change for this. |  | severity? should-fix 0.65 | unmet-requirement |
| R-11 | verify | blocker | in-change | covered row 'A memory appears under the id of a store_discovery call' failed its verification run | review > verification-failed — "A memory appears under the id of a store_discovery call: internal/server/replacecategory_test.go: TestReplaceCategoryRac" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-12 | verify | blocker | in-change | covered row 'A discovery of another owner appears under the id of a store_discovery call' failed its verification run | review > verification-failed — "A discovery of another owner appears under the id of a store_discovery call: internal/server/replacecategory_test.go: Te" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-13 | verify | blocker | in-change | covered row 'A memory of another owner appears under the id of a store_discovery call' failed its verification run | review > verification-failed — "A memory of another owner appears under the id of a store_discovery call: internal/server/replacecategory_test.go: TestR" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-14 | verify | blocker | in-change | covered row 'A memory appears under the id of a store_rule call' failed its verification run | review > verification-failed — "A memory appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A m" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-15 | verify | blocker | in-change | covered row 'A rule of another owner appears under the id of a store_rule call' failed its verification run | review > verification-failed — "A rule of another owner appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceC" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-16 | verify | blocker | in-change | covered row 'A source appears under the id of a store_rule call' failed its verification run | review > verification-failed — "A source appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A s" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-17 | verify | blocker | in-change | covered row 'A memory of another owner appears under the id of a store_rule call' failed its verification run | review > verification-failed — "A memory of another owner appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplac" | fix the test or the code, then rerun the review |  |  | unmet-requirement |
| R-18 | verify | blocker | in-change | covered row 'A source of another owner appears under the id of a store_rule call' failed its verification run | review > verification-failed — "A source of another owner appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplac" | fix the test or the code, then rerun the review |  |  | unmet-requirement |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 9f5cbbd453431c0873d44b3d0c0d13937a02093e | 11f5b8bc1483e94740d2b2f7bb7b3b15ee748bb4c8934ca6651d88f9770d044d | d0d7046cfd66 | approve-with-notes | 8 | 0 | 0 | 0 |  |
| 2 | implementation | pass | ca4b2b148cb3b1d3edda7426575e4e5e576df10c | 891c324bcbdfcdca0719529c6188f242bda268f89ffb75da4d2565d404fec1b2 | 10b07331343d | changes-requested | 10 | 0 | 0 | 8 |  |

## Judge

judge: 4 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| store_discovery replaces only a discovery | MET | internal/server/tools.go:1855 — "if err := store.CheckReplace(existing, target); err != nil {"; internal/store/store.go:1113 — "case fresh.Category != m.Category:"; internal/server/connecterror.go:83 — "errors.Is(err, errReplaceCategory):"; internal/server/replacecategory_test.go:226 — "if em.calls != 0 {"; internal/server/replacecategory_test.go:352 — "verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "rule", nil), replaceCategoryText)"; cmd/engram/client_writes_test.go:779 — "assertEnvelopePassthrough(t, err, text)" |  | 2 |
| A concurrent write never lets store_discovery replace another record | MET | internal/store/store.go:1133 — "if err := CheckReplace(fresh, m); err != nil {"; internal/store/store.go:1109 — "case fresh.Owner != m.Owner:"; internal/server/tools.go:1925 — "return m.ID, m.ShortID, replaceNotFound(d.st.Replace(ctx, m, vec), a.ID)"; internal/server/replacecategory_test.go:436 — "wantUnchanged(t, d, landed)"; internal/server/replacecategory_test.go:441 — "!errors.Is(err, store.ErrNotFound) \|\| err.Error() != want {" |  | 2 |
| No operation changes the category of a record | MET | internal/store/store.go:1114 — "return ErrReplaceCategory"; internal/store/store.go:1160 — "if err := CheckReplace(fresh, m); err != nil {"; internal/server/replacecategory_test.go:481 — "wantUnchanged(t, d, before)"; internal/server/replacecategory_test.go:599 — "if got.Category != want.category \|\| got.Content != want.content \|\| (got.ArchivedAt != nil) != want.archived {" |  | 2 |
| store_rule replaces only a rule | MET | internal/server/rules.go:135 — "if err := store.CheckReplace(existing, target); err != nil {"; internal/store/store.go:1113 — "case fresh.Category != m.Category:"; internal/server/connecterror.go:83 — "errors.Is(err, errReplaceCategory):"; cmd/engram/client_common.go:679 — "case connect.CodeInvalidArgument, connect.CodeFailedPrecondition, connect.CodeOutOfRange:"; internal/server/replacecategory_test.go:306 — "verb.wantRejected(t, d, o, seedReplaceTarget(t, d, o.name, "decision", nil), replaceCategoryText)"; internal/server/replacecategory_test.go:226 — "if em.calls != 0 {"; cmd/engram/client_writes_test.go:764 — "assertEnvelopePassthrough(t, err, text)" |  | 2 |
| A concurrent write never lets store_rule replace another record | MET | internal/store/store.go:1160 — "if err := CheckReplace(fresh, m); err != nil {"; internal/store/store.go:1109 — "case fresh.Owner != m.Owner:"; internal/server/rules.go:174 — "return m.ID, m.ShortID, replaceNotFound(d.st.UpsertRule(ctx, m, vec), a.ID)"; internal/server/replacecategory_test.go:436 — "wantUnchanged(t, d, landed)"; internal/server/replacecategory_test.go:441 — "!errors.Is(err, store.ErrNotFound) \|\| err.Error() != want {" |  | 2 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| store_discovery cannot replace a memory | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/store_discovery cannot replace a memory | covered | pass | 2 |
| store_discovery cannot replace a rule | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/store_discovery cannot replace a rule | covered | pass | 2 |
| StoreDiscovery cannot replace a rule | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/StoreDiscovery cannot replace a rule | covered | pass | 2 |
| engram store-discovery reports the category error | cmd/engram/client_writes_test.go: TestReplaceCategoryCLI/engram store-discovery reports the category error | covered | pass | 2 |
| A hidden memory is protected from store_discovery | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/A hidden memory is protected from store_discovery | covered | pass | 2 |
| A rule of another owner reads as not found to store_discovery | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/A rule of another owner reads as not found to store_discovery | covered | pass | 2 |
| A discovery is still replaced by id | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/A discovery is still replaced by id | covered | pass | 2 |
| store_discovery still creates a discovery at a new id | internal/server/replacecategory_test.go: TestStoreDiscoveryReplacesOnlyDiscovery/store_discovery still creates a discovery at a new id | covered | pass | 2 |
| A memory appears under the id of a store_discovery call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory appears under the id of a store_discovery call | covered | fail | 2 |
| A discovery of another owner appears under the id of a store_discovery call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A discovery of another owner appears under the id of a store_discovery call | covered | fail | 2 |
| A memory of another owner appears under the id of a store_discovery call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory of another owner appears under the id of a store_discovery call | covered | fail | 2 |
| A rejected replace between other operations | internal/server/replacecategory_test.go: TestModelReplaceCategory/A rejected replace between other operations | covered | pass | 2 |
| store_rule cannot replace a memory | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/store_rule cannot replace a memory | covered | pass | 2 |
| store_rule cannot replace a discovery | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/store_rule cannot replace a discovery | covered | pass | 2 |
| StoreRule cannot replace a memory | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/StoreRule cannot replace a memory | covered | pass | 2 |
| engram store-rule reports the category error | cmd/engram/client_writes_test.go: TestReplaceCategoryCLI/engram store-rule reports the category error | covered | pass | 2 |
| A hidden memory is protected from store_rule | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/A hidden memory is protected from store_rule | covered | pass | 2 |
| A memory of another owner reads as not found to store_rule | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/A memory of another owner reads as not found to store_rule | covered | pass | 2 |
| A target with external origin keeps its own error | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/A target with external origin keeps its own error | covered | pass | 2 |
| A rule is still replaced by id | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/A rule is still replaced by id | covered | pass | 2 |
| store_rule still creates a rule at a new id | internal/server/replacecategory_test.go: TestStoreRuleReplacesOnlyRule/store_rule still creates a rule at a new id | covered | pass | 2 |
| A memory appears under the id of a store_rule call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory appears under the id of a store_rule call | covered | fail | 2 |
| A rule of another owner appears under the id of a store_rule call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A rule of another owner appears under the id of a store_rule call | covered | fail | 2 |
| A source appears under the id of a store_rule call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A source appears under the id of a store_rule call | covered | fail | 2 |
| A memory of another owner appears under the id of a store_rule call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory of another owner appears under the id of a store_rule call | covered | fail | 2 |
| A source of another owner appears under the id of a store_rule call | internal/server/replacecategory_test.go: TestReplaceCategoryRace/A source of another owner appears under the id of a store_rule call | covered | fail | 2 |

### Not run

None.

## Verification runs

- exit 0: `go test -v -count=1 ./internal/server -run TestReplaceCategoryRace`
- exit 0: `go test -v -count=1 ./internal/server -run TestConnectError`
- exit 0: `go test -v -count=1 ./internal/server -run TestStoreRuleReplacesOnlyRule`
- exit 0: `go test -v -count=1 ./internal/server -run TestStoreDiscoveryReplacesOnlyDiscovery`
- exit 0: `go test -v -count=1 ./cmd/engram -run TestReplaceCategoryCLI`
- exit 0: `go test -v -count=1 ./internal/server -run TestModelReplaceCategory`
- exit 0: `task lint:markdown`
- exit 0: `task skills:vendor && go test ./internal/skills`
- exit 0: `GOFLAGS=-timeout=40m task`
- exit 0: `task surfaces:gen && go test -timeout 40m ./internal/server ./internal/surfaces ./cmd/engram`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/store_discovery cannot replace a memory'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/store_discovery cannot replace a rule'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/StoreDiscovery cannot replace a rule'`
- exit 0: `go test -v -count=1 ./cmd/engram -run 'TestReplaceCategoryCLI/engram store-discovery reports the category error'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/A hidden memory is protected from store_discovery'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/A rule of another owner reads as not found to store_discovery'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/A discovery is still replaced by id'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreDiscoveryReplacesOnlyDiscovery/store_discovery still creates a discovery at a new id'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A memory appears under the id of a store_discovery call'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A discovery of another owner appears under the id of a store_discovery call'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A memory of another owner appears under the id of a store_discovery call'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestModelReplaceCategory/A rejected replace between other operations'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/store_rule cannot replace a memory'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/store_rule cannot replace a discovery'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/StoreRule cannot replace a memory'`
- exit 0: `go test -v -count=1 ./cmd/engram -run 'TestReplaceCategoryCLI/engram store-rule reports the category error'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/A hidden memory is protected from store_rule'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/A memory of another owner reads as not found to store_rule'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/A target with external origin keeps its own error'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/A rule is still replaced by id'`
- exit 0: `go test -v -count=1 ./internal/server -run 'TestStoreRuleReplacesOnlyRule/store_rule still creates a rule at a new id'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A memory appears under the id of a store_rule call'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A rule of another owner appears under the id of a store_rule call'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A source appears under the id of a store_rule call'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A memory of another owner appears under the id of a store_rule call'`
- exit 1: `go test -v -count=1 ./internal/server -run 'TestReplaceCategoryRace/A source of another owner appears under the id of a store_rule call'`

## Dropped

None.

## Lens notes

- verify: The CLI scenario test uses a stub service, as D5 states. It proves the text passthrough and exit code 2. The server decision and the Connect code are proven by TestStoreDiscoveryReplacesOnlyDiscovery.
- verify: A text search for the category rule also returned matching lines of review.md of the change. They were not used for any grade.
- verify: The server tests skip when no Qdrant is available and ENGRAM_REQUIRE_QDRANT is not set. verification-runs.txt records exit codes only, so it does not show whether these tests ran or skipped. The grades take the zero exit codes as passes.
- verify: The open task 4.1 is change-wide, so batch 1 can report the same finding.
- verify: The planned fixes of the fixed rows R-1 to R-8 are in the artifacts at head, so this batch raises none of them again.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 2 | should-fix | in-change | next-change | ["artifact",["design.md","D2: One typed sentinel, `store.ErrReplaceCategory`"],"from a declared rule. Rejected: the rule cannot bind,"] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | D2 rejects a declared rule with field=id because it cannot bind on the imported Rule.id. At head the proto gate skips a message that lacks any of the rule's SurfaceFields. Rule has only id, message and expression, so SurfaceFields such as id, content, scope and summary exclude it. |
| R-2 | 1 | 2 | should-fix | in-change | false-test | ["artifact",["design.md","D4: The second check runs under the lock, on owner and category"],"The owner comparison is needed here. Without it, the category error tells a caller that another"] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | No planned race test for store_rule lands another owner's record that also fails the category or external-origin check. The only cross-owner race lands a rule, which passes both. A build that checks external origin or category before owner passes every planned test and tells the caller what another owner holds under that UUID. |
| R-3 | 1 | 2 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Scenario: A discovery of another owner appears under the id of a store_discovery call"],"**WHEN** a discovery of another owner lands under that UUID before the write"] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? blocker 0.71 | No planned race test for store_discovery lands another owner's record of another category. The cross-owner race lands a discovery, which passes the category check, so a build that compares category before owner passes every planned test and leaks the record's existence. |
| R-4 | 1 | 2 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: No operation changes the category of a record"],"replace by `id` from the verb of another category SHALL change no field of the record."] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | The requirement says a rejected replace changes no field, but the planned state machine compares only category, content and archived state. The helper of the test that Reuse names as the pattern also skips visibility, archived_at, superseded_by and the validity window, which the 'unchanged' scenarios depend on. |
| R-5 | 1 | 2 | suggestion | in-change |  | ["artifact",["design.md","Invariants"],"I1: No operation changes the category of a stored record."] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? should-fix 0.60 | pap-2: I1 says no operation changes a stored category. A store_memory or schedule_memory with idempotency_key writes a deterministic UUID with Upsert, with no lock and no second check, so it can overwrite a rule or discovery that landed under that UUID during its embed. Not covered does not list it.; ped-4: A keyed store_memory or schedule_memory writes at a deterministic id through Store.Upsert, with no lock and no second check. If a record lands there after its replay check, for example from a concurrent call with the same key and another category, the write replaces it and changes its category. I1 says no operation does this. |
| R-6 | 1 | 2 | suggestion | in-change |  | ["artifact",["design.md","Not covered"],"A record of category `rule` outside a rule scope. `store_memory` accepts `category` `rule` in any"] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? should-fix 0.65 | MCP store_memory checks only that category is present, so it can store category `discovery` in any scope, and store_discovery with id then replaces that memory. `## Not covered` lists only the same gap for category `rule`. |
| R-7 | 1 | 2 | suggestion | in-change |  | ["artifact",["specs/rule-memory/spec.md","Requirement: A concurrent write never lets store_rule replace another record"],"not a rule SHALL give the category error."] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  | severity? should-fix 0.67 | Both store_rule requirements say that each record of the caller that is not a rule gives the category error. A record with external origin is not a rule and gives the external-origin error, as D3, D4 and one scenario say. The race requirement has no scenario for this input. |
| R-8 | 1 | 2 | suggestion | in-change |  | ["path","internal/server/rules.go",159] | resolved | resolved in round 2 from fixed c4461c7bd2186ece8c4ec582ff82945d0611f106 | 1 |  |  | If a record of the same owner and the same category lands between the checks, the write goes through with a newly minted short_id. The short_id that the other call returned then names no record. No scenario and no `## Not covered` item states this. |
| R-9 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","4. Integration"],"- [ ] 4.1 Run the full gates. Verify with `task`. In the pull request body, add a release note for the new rejection and name the overlap with #1225."] | fixed | 7b2801ac61c07ce5ec88b746199454b28370fa5f | 2 |  | severity? should-fix 0.70 | Task 4.1 is not done. Its gate half has evidence: the recorded run of `task` exited 0. What remains is the pull request body, with the release note for the new rejection and the overlap with #1225. |
| R-10 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","4. Integration"],"- [ ] 4.1 Run the full gates. Verify with `task`."] | fixed | 7b2801ac61c07ce5ec88b746199454b28370fa5f | 2 |  | severity? should-fix 0.65 | Task 4.1 is not done. Its gate half has a recorded run of `task` with exit code 0, but its box is open, and the release note and the #1225 overlap of the pull request body remain. |
| R-11 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A memory appears under the id of a store_discovery call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory appears under the id of a store_discovery call"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A memory appears under the id of a store_discovery call' failed its verification run |
| R-12 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A discovery of another owner appears under the id of a store_discovery call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A discovery of another owner appears under the id of a sto"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A discovery of another owner appears under the id of a store_discovery call' failed its verification run |
| R-13 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A memory of another owner appears under the id of a store_discovery call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory of another owner appears under the id of a store_dis"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A memory of another owner appears under the id of a store_discovery call' failed its verification run |
| R-14 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A memory appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory appears under the id of a store_rule call"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A memory appears under the id of a store_rule call' failed its verification run |
| R-15 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A rule of another owner appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A rule of another owner appears under the id of a store_rule call"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A rule of another owner appears under the id of a store_rule call' failed its verification run |
| R-16 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A source appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A source appears under the id of a store_rule call"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A source appears under the id of a store_rule call' failed its verification run |
| R-17 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A memory of another owner appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A memory of another owner appears under the id of a store_rule cal"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A memory of another owner appears under the id of a store_rule call' failed its verification run |
| R-18 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","verification-failed"],"A source of another owner appears under the id of a store_rule call: internal/server/replacecategory_test.go: TestReplaceCategoryRace/A source of another owner appears under the id of a store_rule cal"] | fixed | b33e4b46e40f867c61340d199d76038191ce5588 | 2 |  |  | covered row 'A source of another owner appears under the id of a store_rule call' failed its verification run |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 0e90d735ee6b6b90021fb40fd7e5731511211fbb |
| cmd/engram/client_writes_test.go | 469c8b37048902aab12257df77bc839036a304cc |
| docs-site/src/content/docs/guides/cli.md | 67f7f73c388ccffb70a81df80ffe206188b72e0b |
| docs-site/src/content/docs/guides/upgrade.md | 7a956b484fdbc14eb761e6a4a7b55943fe54fafb |
| docs-site/src/content/docs/reference/errors.md | 55a6b48f6a6c0aeec60c5568a3e0a85545b0bccb |
| docs-site/src/content/docs/reference/tools.md | b452c61b3d84476f4efd1d8a152b24e74fa45d53 |
| internal/server/connecterror.go | 9f8628e8078badd89585757258dfc845cf63b873 |
| internal/server/connecterror_test.go | 59c4d67b6f355d56918e77edffa0dd7009a4385c |
| internal/server/fakestore_test.go | c9111d88ef5806d8ca145c461c95b6f3f8338228 |
| internal/server/identity.go | d8110b60353297ff1215f28ba52c35ddfb84bf94 |
| internal/server/replacecategory_test.go | cbc59926ac373620fe64a49ae4dc1af3bf9ec717 |
| internal/server/rules.go | 828510cbabcbf3a7f3b85e218bddfba8a9e463dd |
| internal/server/tools.go | e1e251e82cf0936b580f67fc1beaceccfe80cb99 |
| internal/skills/data/curating-memory/SKILL.md | 14d6af0fb51128dfba9cc07ae812a22590d6ff45 |
| internal/skills/data/discovering/SKILL.md | b7eb5d3b077aec244ea36b556617feaa4ac58801 |
| internal/store/schemaversion_stamp_gate_test.go | 9a81a7c61b8d654eacdd916b33df1b0ff7d8f9de |
| internal/store/store.go | 202b49debf7bcc375f45a3937398bdb81eabf088 |
| openspec/changes/replace-by-id-category/.openspec.yaml | 68ea67f95c4aed9bcafc2303a84bcb5947515397 |
| openspec/changes/replace-by-id-category/clarify.md | 250bd29500d3018dd02ca6199a00a16122d94904 |
| openspec/changes/replace-by-id-category/design.md | 8cd537f3e4faba360ec0c56964369bbfdbda4bb1 |
| openspec/changes/replace-by-id-category/proposal.md | e980215fcd50b1e2cf345b0662dbddc18a393f19 |
| openspec/changes/replace-by-id-category/specs/discovery-memory/spec.md | a97f8014f15a88992b5397a9847f73c01b4d173f |
| openspec/changes/replace-by-id-category/specs/rule-memory/spec.md | 06457187675327fa15a8a3f3385008d048fad46a |
| openspec/changes/replace-by-id-category/tasks.md | sha256:0704fe2c897cb5dcd86b3b7a2e19768d813aca4c5cac2350a0bd7fc168584c2f |
| openspec/review.json | absent |
| skill/engram/skills/curating-memory/SKILL.md | 14d6af0fb51128dfba9cc07ae812a22590d6ff45 |
| skill/engram/skills/discovering/SKILL.md | b7eb5d3b077aec244ea36b556617feaa4ac58801 |

## Plan review (2026-12-12)

Verdict approve-with-notes at head 9f5cbbd453431c0873d44b3d0c0d13937a02093e.

### Findings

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

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
