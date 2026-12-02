---
verdict: approve
phase: plan
reviewed_at: 2026-12-02T15:31:58+00:00
head: 8a5193908f5ce9fc620ce5224c5f648923a25330
round: 2
next_id: 17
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
| Add a user tier above the repository spine: a rule, a preference or a research note in the user tier applies in every repository of its owner. | goal | Three exact scope strings name the user tier; Rules index; Recall digest |
| A user form of the rule scope, the discovery scope and the memory spine. | goal | Three exact scope strings name the user tier; A user-tier scope takes no tail |
| The session primer shows user-tier rules and recent user-tier records in every repository. | goal | Rules index; Recall digest; Hook fallback names the user tier |
| A user-tier rule is readable only by its owner. | goal | Only the owner can read a user-tier record; A rule's visibility follows its tier on every lane; A rule is stored over Connect; The cross-scope rule read includes the caller's user tier; Cross-spine coverage names the user tier only for its owner; The user tier stays private under any sequence of operations |
| Today every rule is stored as shared, so "rules are always shared" stays true for the repository and project tiers only. | goal | A rule's visibility follows its tier on every lane; A rule is stored over Connect; A rule's visibility cannot change |
| A duplicate rule moves to the user tier by proposal, one at a time, with consent. There is no bulk migration. | goal | none |
| Out of scope: sharing user-tier records with other owners. | goal | A user-tier record never becomes shared |
| Three exact scope strings name the user tier: `user` for ordinary memories, `rule:user` for rules and `discovery:user` for discoveries. The user tier takes no tail. The owner field, not the scope string, says whose user tier a record is in. | what-changes | Three exact scope strings name the user tier; A user-tier scope takes no tail |
| `store_rule` accepts `rule:user`. A rule in `rule:user` is stored `private`. A rule in `rule:repo:*` or `rule:project:*` stays `shared`. "Rules are always shared" stays true for the repository and project tiers only. | what-changes | Three exact scope strings name the user tier; A rule's visibility follows its tier on every lane; A rule is stored over Connect |
| `store_discovery` accepts `discovery:user`. `store_memory`, `schedule_memory` and `supersede_memory` accept `user` as before, because a memory scope is free text today. Each write rejects a user-tier scope with a tail (`user:x`, `rule:user:x`, `discovery:user:x`) with `field=scope hint=format`. | what-changes | Three exact scope strings name the user tier; A user-tier scope takes no tail |
| A user-tier record is readable only by its owner. The read filter and the Cedar policy exclude a user-tier record from the `shared` read grant, so even a record that is stored `shared` by mistake stays owner-only. | what-changes | Only the owner can read a user-tier record; Cross-spine coverage names the user tier only for its owner; The user tier stays private under any sequence of operations |
| A user-tier record cannot become `shared`. `set_visibility` and `update_memory` reject `shared: true` on a user-tier memory or discovery with `field=shared hint=not_applicable`. The existing rule guard keeps every rule's visibility fixed. Its message now says that a rule's visibility follows its tier. | what-changes | A user-tier record never becomes shared; A rule's visibility cannot change |
| `list_rules` with no scopes returns the caller's own `rule:user` rules beside the readable repository and project rules, and `searched_scopes` names `rule:user` only for its owner. | what-changes | The cross-scope rule read includes the caller's user tier |
| `engram prime` reads `rule:user` in every repository and adds a user-wide digest group with the most recent records of the `user` scope. The session-start hook fallback names the same two scopes. | what-changes | Rules index; Recall digest; Hook fallback names the user tier |
| The console `/rules` route shows each rule's real visibility. A user-tier rule shows `private`. | what-changes | none |
| The `curating-memory` skill gains the user tier: when to store there, and how to move a duplicate rule to the user tier. A move is a proposal for one rule at a time. Each move needs the user's consent in the conversation. The agent stores the rule in `rule:user` and then archives each repository copy with `archive_memory`, which asks for consent again. | what-changes | none |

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
| 1 | plan | pass | e909a628d0dd8fc474252df6c8347b3abacf7f1c | 5a01eff802c2f9b6d817d63f698765cd26062fe735bf28eefafed91bccafdd07 | 3c766f418f52 | changes-requested | 16 | 0 | 0 | 0 |  |
| 2 | plan | check | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 17efbf14ca77c8cc44df4bfe0596edfdcf378f481129a1ac5ef743a30ecb5532 | c37fff651b86 | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",[".openspec.yaml","goal"],"A duplicate rule moves to the user tier by proposal, one at a time, with consent. There is no bulk migration."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.67 | No requirement states the consented, one-rule-at-a-time move of a duplicate rule to the user tier. Only D8 and task 7.1 (Covers: none) carry it. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The console `/rules` route shows each rule's real visibility. A user-tier rule shows `private`."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.70 | No requirement states that the console /rules route shows each rule's real visibility. Task 6.1 maps it to a requirement whose lanes are the three writes only. |
| R-3 | 1 | 1 | blocker | deviates-design | wrong-behaviour | ["artifact",["specs/rule-memory/spec.md","Requirement: A rule's visibility cannot change"],"The message SHALL say that a rule's visibility follows its tier."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | scope? in-change 0.99 | D2 changes the errRuleImmutable text, which the supersede rule rejection also wraps; the console's supersede parser matches the old text, so a rule target falls to an opaque error, and its test still passes on a literal fixture. |
| R-4 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: A rule's visibility follows its tier"],"`errRuleImmutable` keeps its sentinel and its Connect mapping. Its text changes to \\"a rule's visibility follows its tier\\"."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | D2 changes the errRuleImmutable text as if only set_visibility and update_memory use it. The supersede rejection wraps it too, and the console's supersede dialog parses its exact text, so a rule target falls to an opaque error. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Migration Plan"],"To roll back, deploy the previous server. It reads a user-tier rule as a private rule of its owner, and no data changes."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The rollback step reverts the server only. The new engram prime and hook send rule:user, which the old server rejects. prime then fails as a whole, and the fallback's list_rules call fails too, so no repository shows its rules. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/user-scope-tier/spec.md","Requirement: A user-tier scope takes no tail"],"The prefixes `user:`, `rule:user:` and `discovery:user:` are tailed user-tier forms."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? blocker 0.65 | D9 defines UserTierTail as true only for a non-empty tail, so `user:` and `discovery:user:` pass the tail guard and are stored, while the spec makes every scope that starts with a tailed prefix a rejection; the property test would assert the wrong side of the edge. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["proposal.md","Impact"],"Records that already carry such a scope stay readable and are not changed."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The user-tier read rule must match the three exact strings only, but no planned test reads a legacy shared record in a tailed scope such as `user:x`; a prefix-based filter or Cedar condition would hide those records and every planned test would still pass. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I1: A read by one owner never returns a user-tier record of another owner."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? blocker 0.70 | TestModelUserTier, the named test of I1, cannot fail without the D3 enforcement: the D4 guard keeps every model-made user-tier record private, so the owner filter and shared-read already hide it, and the Risks claim that the model catches a Go/Cedar list drift does not hold. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","3. Owner-only reads"],"Seed the \\"stored shared before this change\\" record with a direct store upsert."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | Task 3.3 seeds the pre-existing shared record only in `user`, and the by-id scenario uses a `rule:user` rule that D2 stores private, so no server test reaches the shared-bucket exclusion for `rule:user` or `discovery:user`, or the Cedar forbid through get_memory. |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: A rule's visibility follows its tier"],"`deps.updateMemory` rejects a `shared` value that differs from the tier's value. Today it rejects only `shared: false`."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | D2 changes the update_memory rule guard from rejecting `shared: false` to rejecting a value that differs from the tier, but the planned subtests cover only the differing side; a guard that still rejects `shared: false` on every rule passes them and wrongly rejects it on a `rule:user` rule. |
| R-11 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Requirement: Recall digest"],"A full group SHALL end with a note that older records exist."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The new user-wide digest group needs its own full flag at primeDigestLimit, but the only user-group scenario holds 3 records, so a missing or off-by-one full note on that group passes TestPrimeUserTierDigest. |
| R-12 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Requirement: Hook fallback names the user tier"],"The fallback guidance SHALL NOT say that every rule is shared."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The hook requirement forbids the fallback from saying every rule is shared, and the fallback says so today, but task 5.3 names a case for the user-tier scopes only, with no assertion on that text. |
| R-13 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: A rule's visibility follows its tier"],"Its text changes to \\"a rule's visibility follows its tier\\"."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | D2 rewords the shared errRuleImmutable sentinel to a visibility message, but the supersede guard also wraps it and its text would no longer fit. |
| R-14 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D4: The write guard for user-tier memories and discoveries"],"`task surfaces:gen` composes the sentence onto the `shared` fields of the `set_visibility` and `update_memory` schemas"] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.66 | D4 says task surfaces:gen composes the new sentence onto the shared fields' schemas and the CLI usage. At head it rewrites only anchored regions registered in ruleTargets. jsonschema tags and cobra usage are written by hand, and no conformance test covers updateArgs or setVisibilityArgs. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"This is the intent of D3. Task 1.1 reports the count, and the release note names the change."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.79 | The mitigation for records that vanish from other owners' reads names a release note, but no task writes one. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Migration Plan"],"An older server rejects `rule:user` on `ListRules` with `field=scopes hint=prefix`, and the hook then uses its fallback."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.72 | On an older server (the rollback path), the primer's one ListRules call with `rule:user` fails, so the whole primer fails, and the fallback also names `rule:user`, so the agent gets no repository rules either; no scenario or Not covered entry names this. |
