---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T16:36:50+00:00
head: 0055aa02a2f6111ce7db7c5971107579d7d316d3
round: 3
next_id: 42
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
| R-17 | verify | blocker | in-change | Task 1.1 (preflight counts of user-tier and tailed-scope records per deployment) is not done. | tasks.md > 1. Preflight counts — "- [ ] 1.1 In each deployment, run a Qdrant facet query on `scope`. Count the records in `user`, `rule:user` and `discove" | Run the facet query in each deployment, post the counts on #1077, and tick 1.1. |  | severity? should-fix 0.65 | unmet-requirement |
| R-18 | verify | blocker | in-change | Task 3.5 (latency of search_memory and list_memory with and without the scope exclusion) is not done. | tasks.md > 3. Owner-only reads — "- [ ] 3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion, as" | Take the measurement, record the numbers on #1077, and tick 3.5. |  | severity? should-fix 0.66 | unmet-requirement |
| R-19 | verify | blocker | in-change | Task 8.1 (dev-deployment run of engram prime with a rule:user rule as two owners) is not done. | tasks.md > 8. Integration — "- [ ] 8.1 In a dev deployment, store one rule in `rule:user` as one owner. Run `engram prime` in two repositories as tha" | Run the dev-deployment check, record the result on #1077, and tick 8.1. |  |  | unmet-requirement |
| R-20 | verify | blocker | in-change | Task 8.2 (full gates and the release note heading in the pull request body) is not done. | tasks.md > 8. Integration — "- [ ] 8.2 Run the full gates. Verify with `task`. In the pull request body, add a release note heading that names the re" | Run task, write the release note heading in the pull request body, and tick 8.2. |  | severity? should-fix 0.68 | unmet-requirement |
| R-21 | verify | blocker | in-change | Task 1.1 is not done: the preflight counts of user-tier and tailed-scope records per deployment are not recorded. | tasks.md > 1. Preflight counts — "1.1 In each deployment, run a Qdrant facet query on `scope`." | Run the facet query in each deployment, record the counts on #1077, and tick 1.1. |  | severity? should-fix 0.75 | unmet-requirement |
| R-22 | verify | blocker | in-change | Task 3.5 is not done: the latency of search_memory and list_memory with and without the scope exclusion is not measured. | tasks.md > 3. Owner-only reads — "3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion" | Take the measurement, record it on #1077, and tick 3.5. |  | severity? should-fix 0.73 | unmet-requirement |
| R-23 | verify | blocker | in-change | Task 8.1 is not done: the dev-deployment run of engram prime in two repositories as two owners is not recorded. | tasks.md > 8. Integration — "8.1 In a dev deployment, store one rule in `rule:user` as one owner. Run `engram prime` in two repositories as that owne" | Run the dev-deployment check, record the result on #1077, and tick 8.1. |  | severity? should-fix 0.64 | unmet-requirement |
| R-24 | verify | blocker | in-change | Task 8.2 is not done: the full gates step and the release note heading in the pull request body are not ticked. | tasks.md > 8. Integration — "8.2 Run the full gates. Verify with `task`. In the pull request body, add a release note heading" | Add the release note heading to the pull request body, confirm task passes, and tick 8.2. |  | severity? should-fix 0.69 | unmet-requirement |
| R-25 | verify | blocker | in-change | Task 1.1 is not done: the per-deployment counts of user-tier and tailed-scope records, which design.md Risks relies on before shipping, are not recorded. | tasks.md > 1. Preflight counts — "- [ ] 1.1 In each deployment, run a Qdrant facet query on `scope`." | Run the facet query in each deployment, post the counts on #1077, and tick 1.1. |  |  | unmet-requirement |
| R-26 | verify | blocker | in-change | Task 3.5 is not done: the latency of search_memory and list_memory with the new shared-bucket scope exclusion is not measured. | tasks.md > 3. Owner-only reads — "- [ ] 3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion" | Take the measurement at production shape, post it on #1077, and tick 3.5. |  | severity? should-fix 0.68 | unmet-requirement |
| R-27 | verify | blocker | in-change | Task 8.1 is not done: the dev-deployment run of engram prime as two owners with a rule:user rule is not recorded. | tasks.md > 8. Integration — "- [ ] 8.1 In a dev deployment, store one rule in `rule:user` as one owner." | Run the two-owner prime check in a dev deployment, post the result on #1077, and tick 8.1. |  | severity? should-fix 0.69 | unmet-requirement |
| R-28 | verify | blocker | in-change | Task 8.2 is not done: the full-gate run and the release note heading in the pull request body are not recorded. | tasks.md > 8. Integration — "- [ ] 8.2 Run the full gates. Verify with `task`." | Run task, add the release note heading on the rejected tailed scopes and hidden shared user-tier records to the PR body, and tick 8.2. |  | severity? should-fix 0.75 | unmet-requirement |
| R-39 | verify | blocker | in-change | a verification run failed and matches no matrix row: exit 1 | review > unmatched-failure — "go test ./internal/store -count=1" | map the run to a scenario or fix it |  |  | unmet-requirement |
| R-40 | verify | blocker | in-change | the requirement 'Recall digest' is PARTIAL: Seven of eight scenarios hold. Full user-wide group runs in text and in JSON, and its THEN asks for the full-group note; the JSON primer carries no note or full flag, and the JSON half of the test checks only the record count (ver-1). Either the spec or the JSON document must change. | review > requirement — "Recall digest" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-41 | verify | blocker | in-change | the requirement 'A duplicate rule moves to the user tier only by consent' is PARTIAL: The skill text at head names the one-rule proposal, the wait for the user's yes, store_rule into rule:user and then archive_memory, and the catalog has no move verb. But no test asserts the skill scenario, and the task 7.1 review record lives in the PR body, which is not readable at head. TestCatalogGolden pins the catalog without checking that no entry moves records. | review > requirement — "A duplicate rule moves to the user tier only by consent" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-29 | verify | should-fix | in-change | The store_rule MCP tool description, which every MCP client reads, still names only rule:repo and rule:project scopes and says rules are always shared, so an agent is told a rule:user rule is shared, contrary to the tier rule this change ships. | internal/server/tools.go:3355 — "scope=rule:repo:<repo> or rule:project:<project>." | Change the store_rule Description in internal/server/tools.go to name rule:user and to say that repository and project rules are shared and rule:user rules are private. |  |  | wrong-behaviour |
| R-30 | verify | should-fix | in-change | The scenario Full user-wide group runs in text and in JSON, and its THEN asks for the full-group note on the first run. The JSON primer has no note and no full flag for any group, so the JSON half of the THEN does not hold. The JSON half of TestPrimeUserTierDigest asserts only the record count, which passes with or without a note. | specs/session-primer/spec.md > Scenario: Full user-wide group — "the user-wide group of the first run ends with the note that older records exist, and the group of the second run has no" | Either carry the full state in the JSON primer (for example a per-group full flag or note beside memories.user, set from r.userFull) and assert it for 10 and 9 records in the JSON half of the test, or narrow the scenario to the text primer and state in the spec that the JSON document carries records only. |  |  | unmet-requirement |

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-41 | blocker | accepted | Both scenarios are checked by reading, not by a behavior test: the curating-memory skill names the one-rule consented move (SKILL.md:295), and engram catalog (49 verbs, pinned by TestCatalogGolden) has no verb that moves a record between scopes. The task 7.1 record is now readable as a comment on #1077 (issuecomment-7595547281). |  |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | e909a628d0dd8fc474252df6c8347b3abacf7f1c | 5a01eff802c2f9b6d817d63f698765cd26062fe735bf28eefafed91bccafdd07 | 3c766f418f52 | changes-requested | 16 | 0 | 0 | 0 |  |
| 2 | plan | check | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 17efbf14ca77c8cc44df4bfe0596edfdcf378f481129a1ac5ef743a30ecb5532 | c37fff651b86 | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 0055aa02a2f6111ce7db7c5971107579d7d316d3 | 6392fed8a6adf11df7a7bf9f6c980b44daa0ac8c14f91efaaf878eb43f2ab6dc | c37fff651b86 | changes-requested | 17 | 0 | 0 | 0 |  |

## Judge

judge: 28 questions, 0.001 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A rule is stored only on the user's say-so | MET | cmd/engram/client_store_rule.go:54 — "return renderIDLine(cmd.OutOrStdout(), "stored rule", resp.Msg.GetShortId(), resp.Msg.GetId())"; cmd/engram/client_store_rule.go:63 — ""rule scope: rule:repo:<repo>, rule:project:<project> or rule:user (required)""; internal/server/rules.go:165 — "Visibility:       ruleVisibility(a.Scope),"; internal/server/rules.go:181 — "if scope.IsUserTier(s) {"; internal/server/rules.go:85 — "return argErrf(classMalformed, HintPrefix, "scope", "scope must be rule:repo:<repo>, rule:project:<project> or rule:user"; internal/server/rules.go:104 — "return argErrf(classMalformed, HintFormat, "summary", "rule summary must be a single line (no newlines); it is the index"; cmd/engram/client_writes_test.go:722 — "if !strings.Contains(stdout, "stored rule: "+tc.shortID+" (11111111-1111-1111-1111-111111111111)") {"; cmd/engram/client_writes_test.go:739 — "assertEnvelopePassthrough(t, err, tc.envelope)"; internal/server/usertier_test.go:532 — "if resp.Msg.GetShortId() == "" \|\| getVisibility(t, d, a, resp.Msg.GetId()) != "shared" {"; internal/server/usertier_test.go:541 — "if resp.Msg.GetShortId() == "" \|\| getVisibility(t, d, a, resp.Msg.GetId()) != "" {" |  | 3 |
| A rule is stored over Connect | MET | internal/server/connectapi.go:526 — "id, shortID, err := a.d.storeRule(ctx, c, storeRuleRequestToArgs(req.Msg))"; internal/server/rules.go:165 — "Visibility:       ruleVisibility(a.Scope),"; internal/server/usertier_test.go:541 — "if resp.Msg.GetShortId() == "" \|\| getVisibility(t, d, a, resp.Msg.GetId()) != "" {"; internal/server/usertier_test.go:570 — "if got := connect.CodeOf(err); got != connect.CodeNotFound {" |  | 3 |
| A rule's visibility follows its tier on every lane | MET | internal/server/rules.go:181 — "if scope.IsUserTier(s) {"; internal/server/tools.go:3361 — "id, sid, err := d.storeRule(ctx, c, a)"; internal/server/usertier_test.go:512 — "if gotSID != sid \|\| m.Scope != "rule:user" \|\| m.Visibility != "" {"; internal/server/usertier_test.go:498 — "if v := getVisibility(t, d, a, id); v != "shared" {" |  | 3 |
| A rule's visibility cannot change | MET | internal/server/tools.go:2367 — "if a.Shared != nil && *a.Shared != (ruleVisibility(cur.Scope) == "shared") {"; internal/server/tools.go:2537 — "return mutationResult{}, fmt.Errorf("%w — delete the rule instead of changing its visibility", errRuleImmutable)"; internal/server/identity.go:153 — "var errRuleImmutable = errors.New("a rule's visibility follows its tier")"; internal/server/connecterror.go:80 — "case errors.Is(err, errRuleImmutable), errors.Is(err, errRuleNotSupersedable):"; internal/server/usertier_test.go:593 — "if !strings.Contains(err.Error(), "a rule's visibility follows its tier") {"; internal/server/usertier_test.go:637 — "if got := connect.CodeOf(err); got != connect.CodeFailedPrecondition {" |  | 3 |
| The console shows each rule's visibility | MET | ui/src/routes/rules/+page.svelte:202 — "<Badge variant="outline">{m.visibility === 'shared' ? 'shared' : 'private'}</Badge>"; ui/src/lib/curation/supersede-rejection.ts:32 — "const RULE_RE = /^rules cannot be superseded: (.+) — delete the rule instead$/;"; internal/server/tools.go:2737 — "return fmt.Errorf("%w — delete the rule instead", renderTargetRejection(errRuleNotSupersedable, ruleInputs))"; ui/src/routes/rules/rules.browser.test.ts:170 — "expect(rowOf('user rule')?.textContent).not.toContain('shared');"; ui/src/lib/curation/supersede-rejection.test.ts:13 — "expect(parseSupersedeRejection(err)).toEqual({ kind: 'targets', issue: 'rule', inputs: ['r1', 'r2'] });" |  | 3 |
| The cross-scope rule read includes the caller's user tier | MET | internal/server/rules.go:55 — "if s == scope.RuleUser {"; internal/store/store.go:986 — "MustNot: []*qdrant.Condition{qdrant.NewMatchKeywords("scope", scope.UserTierScopes...)},"; internal/server/usertier_test.go:689 — "if !slices.Contains(scopes, "rule:user") \|\| !slices.Contains(scopes, repo) {"; internal/server/usertier_test.go:698 — "if slices.Contains(scopes, "rule:user") {"; internal/server/usertier_test.go:713 — "if len(ms) != 1 \|\| ms[0].ID != live {" |  | 3 |
| Rules index | MET | cmd/engram/prime.go:208 — "return append(scopes, scope.RuleUser)"; cmd/engram/prime.go:281 — "wg.Go(func() { userRules, userRulesErr = listRules([]string{scope.RuleUser}) })"; cmd/engram/prime.go:291 — "if userRulesErr != nil && predatesUserTier(userRulesErr) {"; cmd/engram/prime.go:150 — "scopes.ruleScopes = slices.DeleteFunc(scopes.ruleScopes, func(sc string) bool { return sc == scope.RuleUser })"; cmd/engram/prime_test.go:629 — "wantInOrder(t, out, "Rule scopes: ", ", rule:user\\n", "## Rules", "- urule00001 — ALWAYS use bash for pasted snippets [s"; cmd/engram/prime_test.go:639 — "if strings.Contains(out, "rule:user") {"; internal/server/usertier_test.go:713 — "if len(ms) != 1 \|\| ms[0].ID != live {" |  | 3 |
| Recall digest | PARTIAL | cmd/engram/prime.go:288 — "wg.Go(func() { r.user, userErr = listRecent(scope.User) })"; cmd/engram/prime.go:300 — "r.userFull = len(r.user) >= primeDigestLimit"; cmd/engram/prime.go:370 — "writePrimeGroup(&b, "User-wide memories", r.user, r.userFull)"; cmd/engram/prime.go:403 — "type primeMemoriesDoc struct {"; cmd/engram/prime_test.go:760 — "if got := strings.Contains(group, fullNote); got != c.wantNote {"; cmd/engram/prime_test.go:775 — "if len(doc.Memories.User) != c.n \|\| doc.Memories.User[0].ShortID != "user000000" {" | Seven of eight scenarios hold. Full user-wide group runs in text and in JSON, and its THEN asks for the full-group note; the JSON primer carries no note or full flag, and the JSON half of the test checks only the record count (ver-1). Either the spec or the JSON document must change. | 3 |
| Hook fallback names the user tier | MET | skill/engram/hooks/session-start-memory-recall:92 — "scopes.append("rule:user")"; skill/engram/hooks/session-start-memory-recall:100 — "lines.append("Memory user scope: user")"; skill/engram/hooks/session-start-memory-recall:71 — ""Repository and project rules are shared; rule:user rules are yours alone ""; skill/engram/hooks/tests/test_session_start_memory_recall.py:250 — "assert "scopes=[rule:repo:github.com/org/repo, rule:user]" in ctx"; skill/engram/hooks/tests/test_session_start_memory_recall.py:249 — "assert "mcp__engram__list_memory once per scope above (the spine and user)" in ctx"; skill/engram/hooks/tests/test_session_start_memory_recall.py:259 — "assert_no_always_shared(ctx)" |  | 3 |
| Three exact scope strings name the user tier | MET | internal/scope/tier.go:21 — "func IsUserTier(s string) bool {"; internal/server/rules.go:85 — ""scope must be rule:repo:<repo>, rule:project:<project> or rule:user""; internal/server/rules.go:181 — "if scope.IsUserTier(s) {"; internal/server/usertier_test.go:166 — "if m.Scope != "user" \|\| m.Owner != a.name \|\| m.Visibility != "" {"; internal/server/usertier_test.go:196 — "if slices.Contains(listIDs(t, d, a, coreListRequest{Scope: "user"}), id) {"; internal/server/model_usertier_test.go:74 — "if err != nil {" |  | 3 |
| A user-tier scope takes no tail | MET | internal/scope/tier.go:30 — "if strings.HasPrefix(s, t+":") {"; internal/server/tools.go:1322 — "if err := rejectUserTierTail(a.Scope); err != nil {"; internal/server/tools.go:1387 — "if err := rejectUserTierTail(a.Scope); err != nil {"; internal/server/rules.go:81 — "if err := rejectUserTierTail(a.Scope); err != nil {"; internal/server/usertier_test.go:210 — "wantArgErr(t, err, "scope", HintFormat)"; internal/server/usertier_test.go:239 — "if !strings.Contains(err.Error(), "field=scope hint=format") {"; internal/server/usertier_test.go:260 — "if !slices.Contains(listIDs(t, d, b, coreListRequest{Scope: "user:dotfiles"}), m.ID) {" |  | 3 |
| Only the owner can read a user-tier record | MET | internal/store/store.go:986 — "MustNot: []*qdrant.Condition{qdrant.NewMatchKeywords("scope", scope.UserTierScopes...)},"; internal/authz/policies/user_tier_private.cedar:18 — "resource.owner != principal.owner"; internal/authz/policies.go:34 — ""policies/user_tier_private.cedar":   "user-tier-private","; internal/server/usertier_test.go:307 — "if slices.Contains(listIDs(t, d, b, coreListRequest{CrossSpine: true}), m.ID) {"; internal/server/usertier_test.go:346 — "wantNotFoundNoEcho(t, err, m.ID)"; internal/server/usertier_test.go:393 — "if !errors.Is(err, store.ErrNotFound) {"; internal/server/usertier_test.go:401 — "if !slices.Contains(listIDs(t, d, anon, coreListRequest{Scope: "user"}), id) {" |  | 3 |
| A user-tier record never becomes shared | MET | internal/server/tools.go:2542 — "if *a.Shared && scope.IsUserTier(rec.Scope) {"; internal/server/tools.go:2370 — "} else if a.Shared != nil && *a.Shared && scope.IsUserTier(cur.Scope) {"; internal/server/usertier_test.go:445 — "wantArgErr(t, err, "shared", HintNotApplicable)"; internal/server/usertier_test.go:462 — "if after.Visibility != "" \|\| after.Content != before.Content {"; internal/server/usertier_test.go:478 — "wantNotFoundNoEcho(t, err, id)"; cmd/engram/client_writes_test.go:757 — "assertEnvelopePassthrough(t, err, envelope)" |  | 3 |
| Cross-spine coverage names the user tier only for its owner | MET | internal/store/store.go:986 — "MustNot: []*qdrant.Condition{qdrant.NewMatchKeywords("scope", scope.UserTierScopes...)},"; internal/server/usertier_test.go:425 — "if !slices.Contains(got, "user") \|\| !slices.Contains(got, repo) {"; internal/server/usertier_test.go:431 — "if got := search(b); slices.Contains(got, "user") {"; internal/server/usertier_test.go:319 — "if slices.Contains(resp.Msg.GetSearchedScopes(), "user") {" |  | 3 |
| The user tier stays private under any sequence of operations | MET | internal/store/store.go:986 — "MustNot: []*qdrant.Condition{qdrant.NewMatchKeywords("scope", scope.UserTierScopes...)},"; internal/authz/policies/user_tier_private.cedar:18 — "resource.owner != principal.owner"; internal/server/tools.go:2542 — "if *a.Shared && scope.IsUserTier(rec.Scope) {"; internal/server/model_usertier_test.go:84 — "if scope.IsUserTier(rec.scope) && !errors.Is(err, store.ErrNotFound) {"; internal/server/model_usertier_test.go:112 — "if !readable(r, owner) {"; internal/server/model_usertier_test.go:77 — "if scope.IsUserTier(got.Scope) && !rec.seeded && got.Visibility != "" {" |  | 3 |
| A duplicate rule moves to the user tier only by consent | PARTIAL | skill/engram/skills/curating-memory/SKILL.md:296 — "2. Propose the move for that one rule. Do not propose a batch."; skill/engram/skills/curating-memory/SKILL.md:302 — "Never start a move on your own judgement. No tool, CLI verb or migration moves"; cmd/engram/golden_test.go:356 — "checkGolden(t, filepath.Join("testdata", "catalog.golden"), buildCatalogGoldenContent)" | The skill text at head names the one-rule proposal, the wait for the user's yes, store_rule into rule:user and then archive_memory, and the catalog has no move verb. But no test asserts the skill scenario, and the task 7.1 review record lives in the PR body, which is not readable at head. TestCatalogGolden pins the catalog without checking that no entry moves records. | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Rule stored | cmd/engram/client_writes_test.go: TestStoreRuleCLITier/Rule stored; internal/server/usertier_test.go: TestStoreRuleConnectTier/Rule stored | covered | pass | 3 |
| User-tier rule stored | cmd/engram/client_writes_test.go: TestStoreRuleCLITier/User-tier rule stored; internal/server/usertier_test.go: TestStoreRuleConnectTier/User-tier rule stored | covered | pass | 3 |
| Multi-line summary | cmd/engram/client_writes_test.go: TestStoreRuleCLITier/Multi-line summary | covered | pass | 3 |
| Wrong scope prefix | cmd/engram/client_writes_test.go: TestStoreRuleCLITier/Wrong scope prefix | covered | pass | 3 |
| Rule stored | internal/server/usertier_test.go: TestStoreRuleConnectTier/Rule stored | covered | pass | 3 |
| User-tier rule stored | internal/server/usertier_test.go: TestStoreRuleConnectTier/User-tier rule stored | covered | pass | 3 |
| Replace in place | internal/server/usertier_test.go: TestStoreRuleConnectTier/Replace in place | covered | pass | 3 |
| Replace a rule the caller does not own | internal/server/usertier_test.go: TestStoreRuleConnectTier/Replace a rule the caller does not own | covered | pass | 3 |
| MCP store_rule in the user tier | internal/server/usertier_test.go: TestRuleVisibilityFollowsTier/MCP store_rule in the user tier | covered | pass | 3 |
| MCP store_rule in the project tier | internal/server/usertier_test.go: TestRuleVisibilityFollowsTier/MCP store_rule in the project tier | covered | pass | 3 |
| Replace moves a rule into the user tier | internal/server/usertier_test.go: TestRuleVisibilityFollowsTier/Replace moves a rule into the user tier | covered | pass | 3 |
| Share a user-tier rule | internal/server/usertier_test.go: TestRuleVisibilityCannotChange/Share a user-tier rule | covered | pass | 3 |
| Make a repository rule private | internal/server/usertier_test.go: TestRuleVisibilityCannotChange/Make a repository rule private | covered | pass | 3 |
| set_visibility on a user-tier rule | internal/server/usertier_test.go: TestRuleVisibilityCannotChange/set_visibility on a user-tier rule | covered | pass | 3 |
| Keep a user-tier rule private | internal/server/usertier_test.go: TestRuleVisibilityCannotChange/Keep a user-tier rule private | covered | pass | 3 |
| Keep a repository rule shared | internal/server/usertier_test.go: TestRuleVisibilityCannotChange/Keep a repository rule shared | covered | pass | 3 |
| Another caller targets a user-tier rule | internal/server/usertier_test.go: TestRuleVisibilityCannotChange/Another caller targets a user-tier rule | covered | pass | 3 |
| A user-tier rule shows private | ui/src/routes/rules/rules.browser.test.ts: A user-tier rule shows private | covered | pass | 3 |
| Supersede of a rule names the rule | ui/src/lib/curation/supersede-rejection.test.ts: Supersede of a rule names the rule | covered | pass | 3 |
| Owner lists every rule | internal/server/usertier_test.go: TestListRulesUserTier/Owner lists every rule | covered | pass | 3 |
| Another caller lists every rule | internal/server/usertier_test.go: TestListRulesUserTier/Another caller lists every rule | covered | pass | 3 |
| Explicit user-tier scope | internal/server/usertier_test.go: TestListRulesUserTier/Explicit user-tier scope | covered | pass | 3 |
| Repository and project rules | cmd/engram/prime_test.go: TestPrimeRulesIndex/repository and project rules; TestPrimeUserTierRules/Repository and project rules | covered | pass | 3 |
| User-tier rules in every repository | cmd/engram/prime_test.go: TestPrimeUserTierRules/User-tier rules in every repository | covered | pass | 3 |
| A server that predates the user tier | cmd/engram/prime_test.go: TestPrimeUserTierRules/A server that predates the user tier | covered | pass | 3 |
| Another owner's user-tier rule | internal/server/usertier_test.go: TestListRulesUserTier/Explicit user-tier scope; cmd/engram/prime_test.go: TestPrimeUserTierRules/Another owner's user-tier rule | covered | pass | 3 |
| No rules | cmd/engram/prime_test.go: TestPrimeUserTierRules/No rules | covered | pass | 3 |
| Full spine | cmd/engram/prime_test.go: TestPrimeFullSpineFooter; TestPrimeUserTierDigest/Full spine | covered | pass | 3 |
| Derived states are not shown | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Derived states are not shown; TestPrimeRequestShape | covered | pass | 3 |
| Records the caller does not own | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Records the caller does not own | covered | pass | 3 |
| Empty workspace overlay | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Empty workspace overlay; TestPrimeEmptyOverlayOmitted | covered | pass | 3 |
| User-wide group | cmd/engram/prime_test.go: TestPrimeUserTierDigest/User-wide group | covered | pass | 3 |
| Full user-wide group | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Full user-wide group | partial | pass | 3 |
| User-wide derived states and other owners | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Derived states for the owner, /Another caller searches the user scope, /A user-tier record stored shared before this change; cmd/engram/prime_test.go: TestPrimeUserTierDigest/User-wide derived states and other owners | covered | pass | 3 |
| Spine override names the user scope | cmd/engram/prime_test.go: TestPrimeUserTierDigest/Spine override names the user scope | covered | pass | 3 |
| Binary missing | skill/engram/hooks/tests/test_session_start_memory_recall.py: test_binary_missing_names_the_user_tier | covered | pass | 3 |
| Primer guidance | skill/engram/hooks/tests/test_session_start_memory_recall.py: test_primer_guidance_does_not_say_always_shared | covered | pass | 3 |
| A preference in the user tier | internal/server/usertier_test.go: TestUserTierScopes/A preference in the user tier | covered | pass | 3 |
| A rule in the user tier | internal/server/usertier_test.go: TestUserTierScopes/A rule in the user tier | covered | pass | 3 |
| A discovery in the user tier | internal/server/usertier_test.go: TestUserTierScopes/A discovery in the user tier | covered | pass | 3 |
| A scheduled record in the user tier | internal/server/usertier_test.go: TestUserTierScopes/A scheduled record in the user tier; internal/server/model_usertier_test.go: TestModelUserTier (schedule action, owner get_memory check) | covered | pass | 3 |
| Memory scope with a tail | internal/server/usertier_test.go: TestUserTierScopeTail/Memory scope with a tail | covered | pass | 3 |
| Rule scope with a tail | internal/server/usertier_test.go: TestUserTierScopeTail/Rule scope with a tail | covered | pass | 3 |
| Discovery scope with a tail | internal/server/usertier_test.go: TestUserTierScopeTail/Discovery scope with a tail | covered | pass | 3 |
| Same rejection on Connect | internal/server/usertier_test.go: TestUserTierScopeTail/Same rejection on Connect | covered | pass | 3 |
| A scope that only starts with the word user | internal/server/usertier_test.go: TestUserTierScopeTail/A scope that only starts with the word user | covered | pass | 3 |
| A prefix with an empty tail | internal/server/usertier_test.go: TestUserTierScopeTail/A prefix with an empty tail | covered | pass | 3 |
| A record that already carries a tailed scope | internal/server/usertier_test.go: TestUserTierScopeTail/A record that already carries a tailed scope | covered | pass | 3 |
| Another caller searches the user scope | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Another caller searches the user scope | covered | pass | 3 |
| Shared records in the rule and discovery user tier | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Shared records in the rule and discovery user tier | covered | pass | 3 |
| Another caller fetches the record by id | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Another caller fetches the record by id | covered | pass | 3 |
| A user-tier record stored shared before this change | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/A user-tier record stored shared before this change | covered | pass | 3 |
| Derived states for the owner | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Derived states for the owner | covered | pass | 3 |
| Derived states for another caller | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Derived states for another caller | covered | pass | 3 |
| Auth disabled | internal/server/usertier_test.go: TestUserTierOwnerOnlyRead/Auth disabled | covered | pass | 3 |
| set_visibility shared on a user-tier memory | internal/server/usertier_test.go: TestUserTierNeverShared/set_visibility shared on a user-tier memory | covered | pass | 3 |
| update_memory shared on a user-tier discovery | internal/server/usertier_test.go: TestUserTierNeverShared/update_memory shared on a user-tier discovery | covered | pass | 3 |
| Same rejection from the CLI | cmd/engram/client_writes_test.go: TestUserTierNeverShared/set-visibility shared on a user-tier memory | covered | pass | 3 |
| Private stays private | internal/server/usertier_test.go: TestUserTierNeverShared/Private stays private | covered | pass | 3 |
| Another caller tries to share the record | internal/server/usertier_test.go: TestUserTierNeverShared/Another caller tries to share the record | covered | pass | 3 |
| Owner sees the user scope | internal/server/usertier_test.go: TestUserTierCrossSpineCoverage/Owner sees the user scope | covered | pass | 3 |
| Another caller does not see it | internal/server/usertier_test.go: TestUserTierCrossSpineCoverage/Another caller does not see it | covered | pass | 3 |
| Random operation sequence | internal/server/model_usertier_test.go: TestModelUserTier | covered | pass | 3 |
| The skill names the consented move | none | missing | not-run | 3 |
| No surface moves records between tiers | cmd/engram/golden_test.go: TestCatalogGolden | partial | pass | 3 |

### Not run

- The skill names the consented move: The text holds at skill/engram/skills/curating-memory/SKILL.md:291-302, but no test asserts it and the PR-body review record of task 7.1 is not readable at head.

## Verification runs

- exit 0: `go test -v ./internal/scope -run TestPropertyUserTierScope -count=1`
- exit 0: `go test -v ./internal/authz -run TestPropertyAuthz -count=1`
- exit 1: `go test ./internal/store -count=1`
- exit 0: `go test -v ./internal/server -run TestUserTierOwnerOnlyRead -count=1`
- exit 0: `go test -v ./internal/server -run TestUserTierCrossSpineCoverage -count=1`
- exit 0: `go test -v ./internal/server -run TestUserTierScopes -count=1`
- exit 0: `go test -v ./internal/server -run TestRuleVisibilityFollowsTier -count=1`
- exit 0: `go test -v ./internal/server -run TestStoreRuleConnectTier -count=1`
- exit 0: `go test -v ./internal/server -run TestUserTierScopeTail -count=1`
- exit 0: `go test -v ./internal/server -run TestRuleVisibilityCannotChange -count=1`
- exit 0: `go test -v ./internal/server -run TestUserTierNeverShared -count=1`
- exit 0: `go test -v ./cmd/engram -run TestUserTierNeverShared -count=1`
- exit 0: `task surfaces:gen && task proto:gen && git diff --exit-code`
- exit 0: `go test -v ./internal/server -run TestNoUnregisteredConditionalRejection -count=1`
- exit 0: `go test -v ./internal/server -run TestListRulesUserTier -count=1`
- exit 0: `go test -v ./internal/server -run TestModelUserTier -count=1`
- exit 0: `task lint:markdown`
- exit 0: `go test -v ./cmd/engram -run TestStoreRuleCLITier -count=1`
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierRules -count=1`
- exit 0: `go test -v ./cmd/engram -run TestPrimeUserTierDigest -count=1`
- exit 0: `task test:python`
- exit 0: `cd ui && pnpm exec vitest run --project browser src/routes/rules`
- exit 0: `cd ui && pnpm exec vitest run src/lib/curation/supersede-rejection.test.ts`
- exit 0: `task ui:build && git diff --exit-code -- internal/webauth/static`
- exit 0: `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored -count=1`
- exit 0: `task`
- exit 0: `go test -v ./cmd/engram -run '^TestCatalogGolden$' -count=1 # TestCatalogGolden`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeFullSpineFooter$' -count=1 # TestPrimeFullSpineFooter`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeRulesIndex$/^repository_and_project_rules$' -count=1 # TestPrimeRulesIndex/repository and project rules`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^Derived_states_are_not_shown$' -count=1 # TestPrimeUserTierDigest/Derived states are not shown`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^Empty_workspace_overlay$' -count=1 # TestPrimeUserTierDigest/Empty workspace overlay`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^Full_user\-wide_group$' -count=1 # TestPrimeUserTierDigest/Full user-wide group`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^Records_the_caller_does_not_own$' -count=1 # TestPrimeUserTierDigest/Records the caller does not own`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^Spine_override_names_the_user_scope$' -count=1 # TestPrimeUserTierDigest/Spine override names the user scope`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^User\-wide_derived_states_and_other_owners$' -count=1 # TestPrimeUserTierDigest/User-wide derived states and other owners`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^User\-wide_group$' -count=1 # TestPrimeUserTierDigest/User-wide group`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierRules$/^A_server_that_predates_the_user_tier$' -count=1 # TestPrimeUserTierRules/A server that predates the user tier`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierRules$/^Another_owner's_user\-tier_rule$' -count=1 # TestPrimeUserTierRules/Another owner's user-tier rule`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierRules$/^No_rules$' -count=1 # TestPrimeUserTierRules/No rules`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierRules$/^User\-tier_rules_in_every_repository$' -count=1 # TestPrimeUserTierRules/User-tier rules in every repository`
- exit 0: `go test -v ./cmd/engram -run '^TestStoreRuleCLITier$/^Multi\-line_summary$' -count=1 # TestStoreRuleCLITier/Multi-line summary`
- exit 0: `go test -v ./cmd/engram -run '^TestStoreRuleCLITier$/^Rule_stored$' -count=1 # TestStoreRuleCLITier/Rule stored`
- exit 0: `go test -v ./cmd/engram -run '^TestStoreRuleCLITier$/^User\-tier_rule_stored$' -count=1 # TestStoreRuleCLITier/User-tier rule stored`
- exit 0: `go test -v ./cmd/engram -run '^TestStoreRuleCLITier$/^Wrong_scope_prefix$' -count=1 # TestStoreRuleCLITier/Wrong scope prefix`
- exit 0: `go test -v ./cmd/engram -run '^TestUserTierNeverShared$/^set\-visibility_shared_on_a_user\-tier_memory$' -count=1 # TestUserTierNeverShared/set-visibility shared on a user-tier memory`
- exit 0: `go test -v ./internal/server -run '^TestListRulesUserTier$/^Another_caller_lists_every_rule$' -count=1 # TestListRulesUserTier/Another caller lists every rule`
- exit 0: `go test -v ./internal/server -run '^TestListRulesUserTier$/^Explicit_user\-tier_scope$' -count=1 # TestListRulesUserTier/Explicit user-tier scope`
- exit 0: `go test -v ./internal/server -run '^TestListRulesUserTier$/^Owner_lists_every_rule$' -count=1 # TestListRulesUserTier/Owner lists every rule`
- exit 0: `go test -v ./internal/store -count=1 -timeout 20m`
- exit 0: `go test -v ./internal/server -run '^TestModelUserTier$' -count=1 # TestModelUserTier`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityCannotChange$/^Another_caller_targets_a_user\-tier_rule$' -count=1 # TestRuleVisibilityCannotChange/Another caller targets a user-tier rule`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityCannotChange$/^Keep_a_repository_rule_shared$' -count=1 # TestRuleVisibilityCannotChange/Keep a repository rule shared`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityCannotChange$/^Keep_a_user\-tier_rule_private$' -count=1 # TestRuleVisibilityCannotChange/Keep a user-tier rule private`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityCannotChange$/^Make_a_repository_rule_private$' -count=1 # TestRuleVisibilityCannotChange/Make a repository rule private`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityCannotChange$/^Share_a_user\-tier_rule$' -count=1 # TestRuleVisibilityCannotChange/Share a user-tier rule`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityCannotChange$/^set_visibility_on_a_user\-tier_rule$' -count=1 # TestRuleVisibilityCannotChange/set_visibility on a user-tier rule`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityFollowsTier$/^MCP_store_rule_in_the_project_tier$' -count=1 # TestRuleVisibilityFollowsTier/MCP store_rule in the project tier`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityFollowsTier$/^MCP_store_rule_in_the_user_tier$' -count=1 # TestRuleVisibilityFollowsTier/MCP store_rule in the user tier`
- exit 0: `go test -v ./internal/server -run '^TestRuleVisibilityFollowsTier$/^Replace_moves_a_rule_into_the_user_tier$' -count=1 # TestRuleVisibilityFollowsTier/Replace moves a rule into the user tier`
- exit 0: `go test -v ./internal/server -run '^TestStoreRuleConnectTier$/^Replace_a_rule_the_caller_does_not_own$' -count=1 # TestStoreRuleConnectTier/Replace a rule the caller does not own`
- exit 0: `go test -v ./internal/server -run '^TestStoreRuleConnectTier$/^Replace_in_place$' -count=1 # TestStoreRuleConnectTier/Replace in place`
- exit 0: `go test -v ./internal/server -run '^TestStoreRuleConnectTier$/^Rule_stored$' -count=1 # TestStoreRuleConnectTier/Rule stored`
- exit 0: `go test -v ./internal/server -run '^TestStoreRuleConnectTier$/^User\-tier_rule_stored$' -count=1 # TestStoreRuleConnectTier/User-tier rule stored`
- exit 0: `go test -v ./internal/server -run '^TestUserTierCrossSpineCoverage$/^Another_caller_does_not_see_it$' -count=1 # TestUserTierCrossSpineCoverage/Another caller does not see it`
- exit 0: `go test -v ./internal/server -run '^TestUserTierCrossSpineCoverage$/^Owner_sees_the_user_scope$' -count=1 # TestUserTierCrossSpineCoverage/Owner sees the user scope`
- exit 0: `go test -v ./internal/server -run '^TestUserTierNeverShared$/^Another_caller_tries_to_share_the_record$' -count=1 # TestUserTierNeverShared/Another caller tries to share the record`
- exit 0: `go test -v ./internal/server -run '^TestUserTierNeverShared$/^Private_stays_private$' -count=1 # TestUserTierNeverShared/Private stays private`
- exit 0: `go test -v ./internal/server -run '^TestUserTierNeverShared$/^set_visibility_shared_on_a_user\-tier_memory$' -count=1 # TestUserTierNeverShared/set_visibility shared on a user-tier memory`
- exit 0: `go test -v ./internal/server -run '^TestUserTierNeverShared$/^update_memory_shared_on_a_user\-tier_discovery$' -count=1 # TestUserTierNeverShared/update_memory shared on a user-tier discovery`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^A_user\-tier_record_stored_shared_before_this_change$' -count=1 # /A user-tier record stored shared before this change | TestUserTierOwnerOnlyRead/A user-tier record stored shared before this change`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^Another_caller_fetches_the_record_by_id$' -count=1 # TestUserTierOwnerOnlyRead/Another caller fetches the record by id`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^Another_caller_searches_the_user_scope$' -count=1 # /Another caller searches the user scope | TestUserTierOwnerOnlyRead/Another caller searches the user scope`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^Auth_disabled$' -count=1 # TestUserTierOwnerOnlyRead/Auth disabled`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^Derived_states_for_another_caller$' -count=1 # TestUserTierOwnerOnlyRead/Derived states for another caller`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^Derived_states_for_the_owner$' -count=1 # TestUserTierOwnerOnlyRead/Derived states for the owner`
- exit 0: `go test -v ./internal/server -run '^TestUserTierOwnerOnlyRead$/^Shared_records_in_the_rule_and_discovery_user_tier$' -count=1 # TestUserTierOwnerOnlyRead/Shared records in the rule and discovery user tier`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^A_prefix_with_an_empty_tail$' -count=1 # TestUserTierScopeTail/A prefix with an empty tail`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^A_record_that_already_carries_a_tailed_scope$' -count=1 # TestUserTierScopeTail/A record that already carries a tailed scope`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^A_scope_that_only_starts_with_the_word_user$' -count=1 # TestUserTierScopeTail/A scope that only starts with the word user`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^Discovery_scope_with_a_tail$' -count=1 # TestUserTierScopeTail/Discovery scope with a tail`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^Memory_scope_with_a_tail$' -count=1 # TestUserTierScopeTail/Memory scope with a tail`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^Rule_scope_with_a_tail$' -count=1 # TestUserTierScopeTail/Rule scope with a tail`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopeTail$/^Same_rejection_on_Connect$' -count=1 # TestUserTierScopeTail/Same rejection on Connect`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopes$/^A_discovery_in_the_user_tier$' -count=1 # TestUserTierScopes/A discovery in the user tier`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopes$/^A_preference_in_the_user_tier$' -count=1 # TestUserTierScopes/A preference in the user tier`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopes$/^A_rule_in_the_user_tier$' -count=1 # TestUserTierScopes/A rule in the user tier`
- exit 0: `go test -v ./internal/server -run '^TestUserTierScopes$/^A_scheduled_record_in_the_user_tier$' -count=1 # TestUserTierScopes/A scheduled record in the user tier`
- exit 0: `uv run --with pytest pytest skill/engram/hooks/tests/test_session_start_memory_recall.py::test_binary_missing_names_the_user_tier -q`
- exit 0: `uv run --with pytest pytest skill/engram/hooks/tests/test_session_start_memory_recall.py::test_primer_guidance_does_not_say_always_shared -q`
- exit 0: `cd ui && pnpm exec vitest run src/lib/curation/supersede-rejection.test.ts -t 'Supersede of a rule names the rule'`
- exit 0: `cd ui && pnpm exec vitest run --project browser src/routes/rules/rules.browser.test.ts -t 'A user-tier rule shows private'`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierRules$/^Repository_and_project_rules$' -count=1 # TestPrimeUserTierRules/Repository and project rules`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeUserTierDigest$/^Full_spine$' -count=1 # TestPrimeUserTierDigest/Full spine`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeRequestShape$' -count=1 # TestPrimeRequestShape`
- exit 0: `go test -v ./cmd/engram -run '^TestPrimeEmptyOverlayOmitted$' -count=1 # TestPrimeEmptyOverlayOmitted`

## Dropped

None.

## Lens notes

- verify: The stored-as-shared and stored-as-private halves of the two store scenarios are asserted on the Connect lane (TestStoreRuleConnectTier, run passed); the CLI test asserts scope passthrough and the id line against a stub, which is the CLI's own share of the THEN.
- verify: The CLI rejection subtests pass a stub envelope through; its text matches validateStoreRule at head (rules.go:85, :104), but the server-side TestValidateStoreRule cases assert only err != nil, so a change to the server's field or hint on these two inputs would not fail a test.
- verify: Verification run 'go test ./internal/store -count=1' exited 1 while task 3.2, whose verify command it is, is ticked; run 26 ('task', which includes the store suite) exited 0, so the failure may be flaky. The cause was not located from reading; the batch that grades 'Only the owner can read a user-tier record' owns it.
- verify: Tasks 8.1 and 8.2 form the final group that the apply instruction runs after this review; they are raised as open-task per the completeness rule.
- verify: verification-runs.txt records one failed run, go test ./internal/store (exit 1), and run.log holds only the last run, so the failing store test is not named. The later task run (go test ./...) exited 0. No store test pins the shared-bucket filter shape or seeds a user-tier scope, so the failure is not traced to this change here; batch 4 grades the store filter requirements.
- verify: Open tasks 1.1, 3.5, 8.1 and 8.2 belong to no requirement of this batch and are left to batch 1, which reads requirement-less rows.
- verify: The supersede rule rejection text is pinned in the console test by a literal fixture. That literal matches what validateSupersedeTargetState renders at head (tools.go 2737 via renderTargetRejection), but the Go parity row for the rule class runs with exactRender false, so no test fails if the server text and RULE_RE drift apart.
- verify: Stale comments still say rules are always shared at internal/server/tools.go 2358 and 2520 to 2524 (the latter claims rules are unconditionally readable) and internal/server/connectapi.go 518. Behaviour at head is correct.
- verify: The MCP lane of the list_rules scenarios is checked through listRuleRecords and the shared ruleScopeCoverage, which the MCP handler (tools.go 3383) also calls; searched_scopes is asserted on the Connect response only.
- verify: The verification run go test ./internal/store -count=1 exited 1, while task (which runs go test ./...) exited 0. No store test is in this batch's requirements; batch 1, which grades the read filter, owns that evidence.
- verify: The primer and hook scenarios about ownership and recall gating rest on a stub server in cmd/engram; their THEN is proven by pairing the primer's request-shape assertions with the server tests in internal/server/usertier_test.go.
- verify: Open tasks 1.1, 3.5, 8.1 and 8.2 are change-wide; they may also appear in the other batches' envelopes.
- verify: The verification run `go test ./internal/store -count=1` exited 1, and the record does not name the failing test. No store test seeds a user-tier scope, and the `task` run (go test ./...) exited 0, so the failure could not be tied to this change. The store filter's grade rests on the internal/server tests, which passed. Task 3.2's own Verify step failed in this run, so rerun it before archive.
- verify: cmd/engram/client_writes_test.go:753 stubs the user-tier rejection as invalid_argument, but deps.setVisibility raises it with classPrecondition (failed_precondition). Exit 2 holds at head, because exitCodeForConnectErr maps both codes to exitUsage. A stub with the real code would make the CLI row prove the real path.
- verify: Prior rows R-1, R-6, R-7, R-8 and R-9 are fixed at head: the consent requirement exists, UserTierTail matches the bare prefixes, a tailed shared record stays readable (TestUserTierScopeTail), TestModelUserTier seeds shared user-tier records, and TestUserTierOwnerOnlyRead seeds rule:user and discovery:user shared records.
- verify: Open-task findings ver-1 to ver-4 cover the whole change, not batch 4 alone. Another batch may raise them too, so the merge should dedupe them.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",[".openspec.yaml","goal"],"A duplicate rule moves to the user tier by proposal, one at a time, with consent. There is no bulk migration."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.67 | No requirement states the consented, one-rule-at-a-time move of a duplicate rule to the user tier. Only D8 and task 7.1 (Covers: none) carry it. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The console `/rules` route shows each rule's real visibility. A user-tier rule shows `private`."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.70 | No requirement states that the console /rules route shows each rule's real visibility. Task 6.1 maps it to a requirement whose lanes are the three writes only. |
| R-3 | 1 | 3 | blocker | deviates-design | wrong-behaviour | ["artifact",["specs/rule-memory/spec.md","Requirement: A rule's visibility cannot change"],"The message SHALL say that a rule's visibility follows its tier."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | scope? in-change 0.99 | D2 changes the errRuleImmutable text, which the supersede rule rejection also wraps; the console's supersede parser matches the old text, so a rule target falls to an opaque error, and its test still passes on a literal fixture. |
| R-4 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: A rule's visibility follows its tier"],"`errRuleImmutable` keeps its sentinel and its Connect mapping. Its text changes to \\"a rule's visibility follows its tier\\"."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | D2 changes the errRuleImmutable text as if only set_visibility and update_memory use it. The supersede rejection wraps it too, and the console's supersede dialog parses its exact text, so a rule target falls to an opaque error. |
| R-5 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Migration Plan"],"To roll back, deploy the previous server. It reads a user-tier rule as a private rule of its owner, and no data changes."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The rollback step reverts the server only. The new engram prime and hook send rule:user, which the old server rejects. prime then fails as a whole, and the fallback's list_rules call fails too, so no repository shows its rules. |
| R-6 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/user-scope-tier/spec.md","Requirement: A user-tier scope takes no tail"],"The prefixes `user:`, `rule:user:` and `discovery:user:` are tailed user-tier forms."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? blocker 0.65 | D9 defines UserTierTail as true only for a non-empty tail, so `user:` and `discovery:user:` pass the tail guard and are stored, while the spec makes every scope that starts with a tailed prefix a rejection; the property test would assert the wrong side of the edge. |
| R-7 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["proposal.md","Impact"],"Records that already carry such a scope stay readable and are not changed."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The user-tier read rule must match the three exact strings only, but no planned test reads a legacy shared record in a tailed scope such as `user:x`; a prefix-based filter or Cedar condition would hide those records and every planned test would still pass. |
| R-8 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I1: A read by one owner never returns a user-tier record of another owner."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? blocker 0.70 | TestModelUserTier, the named test of I1, cannot fail without the D3 enforcement: the D4 guard keeps every model-made user-tier record private, so the owner filter and shared-read already hide it, and the Risks claim that the model catches a Go/Cedar list drift does not hold. |
| R-9 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","3. Owner-only reads"],"Seed the \\"stored shared before this change\\" record with a direct store upsert."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | Task 3.3 seeds the pre-existing shared record only in `user`, and the by-id scenario uses a `rule:user` rule that D2 stores private, so no server test reaches the shared-bucket exclusion for `rule:user` or `discovery:user`, or the Cedar forbid through get_memory. |
| R-10 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: A rule's visibility follows its tier"],"`deps.updateMemory` rejects a `shared` value that differs from the tier's value. Today it rejects only `shared: false`."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | D2 changes the update_memory rule guard from rejecting `shared: false` to rejecting a value that differs from the tier, but the planned subtests cover only the differing side; a guard that still rejects `shared: false` on every rule passes them and wrongly rejects it on a `rule:user` rule. |
| R-11 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Requirement: Recall digest"],"A full group SHALL end with a note that older records exist."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The new user-wide digest group needs its own full flag at primeDigestLimit, but the only user-group scenario holds 3 records, so a missing or off-by-one full note on that group passes TestPrimeUserTierDigest. |
| R-12 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Requirement: Hook fallback names the user tier"],"The fallback guidance SHALL NOT say that every rule is shared."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | The hook requirement forbids the fallback from saying every rule is shared, and the fallback says so today, but task 5.3 names a case for the user-tier scopes only, with no assertion on that text. |
| R-13 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D2: A rule's visibility follows its tier"],"Its text changes to \\"a rule's visibility follows its tier\\"."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  |  | D2 rewords the shared errRuleImmutable sentinel to a visibility message, but the supersede guard also wraps it and its text would no longer fit. |
| R-14 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D4: The write guard for user-tier memories and discoveries"],"`task surfaces:gen` composes the sentence onto the `shared` fields of the `set_visibility` and `update_memory` schemas"] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.66 | D4 says task surfaces:gen composes the new sentence onto the shared fields' schemas and the CLI usage. At head it rewrites only anchored regions registered in ruleTargets. jsonschema tags and cobra usage are written by hand, and no conformance test covers updateArgs or setVisibilityArgs. |
| R-15 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"This is the intent of D3. Task 1.1 reports the count, and the release note names the change."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.79 | The mitigation for records that vanish from other owners' reads names a release note, but no task writes one. |
| R-16 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Migration Plan"],"An older server rejects `rule:user` on `ListRules` with `field=scopes hint=prefix`, and the hook then uses its fallback."] | fixed | 8a5193908f5ce9fc620ce5224c5f648923a25330 | 1 |  | severity? should-fix 0.72 | On an older server (the rollback path), the primer's one ListRules call with `rule:user` fails, so the whole primer fails, and the fallback also names `rule:user`, so the agent gets no repository rules either; no scenario or Not covered entry names this. |
| R-17 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","1. Preflight counts"],"- [ ] 1.1 In each deployment, run a Qdrant facet query on `scope`. Count the records in `user`, `rule:user` and `discovery:user`."] | fixed | 05c90a87df143fdd6e9bccc7ec8279f8683bcf5a | 3 |  | severity? should-fix 0.65 | Task 1.1 (preflight counts of user-tier and tailed-scope records per deployment) is not done. |
| R-18 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","3. Owner-only reads"],"- [ ] 3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion, as design.md Risks names."] | fixed | 05c90a87df143fdd6e9bccc7ec8279f8683bcf5a | 3 |  | severity? should-fix 0.66 | Task 3.5 (latency of search_memory and list_memory with and without the scope exclusion) is not done. |
| R-19 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","8. Integration"],"- [ ] 8.1 In a dev deployment, store one rule in `rule:user` as one owner. Run `engram prime` in two repositories as that owner."] | fixed | 05c90a87df143fdd6e9bccc7ec8279f8683bcf5a | 3 |  |  | Task 8.1 (dev-deployment run of engram prime with a rule:user rule as two owners) is not done. |
| R-20 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","8. Integration"],"- [ ] 8.2 Run the full gates. Verify with `task`. In the pull request body, add a release note heading that names the rejected tailed scopes"] | fixed | 07961d59ac6eef858825d10699e03e95d8c3a250 | 3 |  | severity? should-fix 0.68 | Task 8.2 (full gates and the release note heading in the pull request body) is not done. |
| R-21 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","1. Preflight counts"],"1.1 In each deployment, run a Qdrant facet query on `scope`."] | duplicate | R-17 |  | operator override | severity? should-fix 0.75 | Task 1.1 is not done: the preflight counts of user-tier and tailed-scope records per deployment are not recorded. |
| R-22 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","3. Owner-only reads"],"3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion"] | duplicate | R-18 |  | operator override | severity? should-fix 0.73 | Task 3.5 is not done: the latency of search_memory and list_memory with and without the scope exclusion is not measured. |
| R-23 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","8. Integration"],"8.1 In a dev deployment, store one rule in `rule:user` as one owner. Run `engram prime` in two repositories as that owner."] | duplicate | R-19 |  | operator override | severity? should-fix 0.64 | Task 8.1 is not done: the dev-deployment run of engram prime in two repositories as two owners is not recorded. |
| R-24 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","8. Integration"],"8.2 Run the full gates. Verify with `task`. In the pull request body, add a release note heading"] | duplicate | R-20 |  | operator override | severity? should-fix 0.69 | Task 8.2 is not done: the full gates step and the release note heading in the pull request body are not ticked. |
| R-25 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","1. Preflight counts"],"- [ ] 1.1 In each deployment, run a Qdrant facet query on `scope`."] | duplicate | R-17 |  | operator override |  | Task 1.1 is not done: the per-deployment counts of user-tier and tailed-scope records, which design.md Risks relies on before shipping, are not recorded. |
| R-26 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","3. Owner-only reads"],"- [ ] 3.5 Measure `search_memory` and `list_memory` latency at production shape with and without the scope exclusion"] | duplicate | R-18 |  | operator override | severity? should-fix 0.68 | Task 3.5 is not done: the latency of search_memory and list_memory with the new shared-bucket scope exclusion is not measured. |
| R-27 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","8. Integration"],"- [ ] 8.1 In a dev deployment, store one rule in `rule:user` as one owner."] | duplicate | R-19 |  | operator override | severity? should-fix 0.69 | Task 8.1 is not done: the dev-deployment run of engram prime as two owners with a rule:user rule is not recorded. |
| R-28 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","8. Integration"],"- [ ] 8.2 Run the full gates. Verify with `task`."] | duplicate | R-20 |  | operator override | severity? should-fix 0.75 | Task 8.2 is not done: the full-gate run and the release note heading in the pull request body are not recorded. |
| R-29 | 3 | 3 | should-fix | in-change | wrong-behaviour | ["path","internal/server/tools.go",3355] | fixed | cd4c05298a157985935b58bc649725ae7b7e312d | 3 |  |  | The store_rule MCP tool description, which every MCP client reads, still names only rule:repo and rule:project scopes and says rules are always shared, so an agent is told a rule:user rule is shared, contrary to the tier rule this change ships. |
| R-30 | 3 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/session-primer/spec.md","Scenario: Full user-wide group"],"the user-wide group of the first run ends with the note that older records exist, and the group of the second run has no note"] | fixed | ede211ed071a4c581703d1e6b9ae11dc25181509 | 3 |  |  | The scenario Full user-wide group runs in text and in JSON, and its THEN asks for the full-group note on the first run. The JSON primer has no note and no full flag for any group, so the JSON half of the THEN does not hold. The JSON half of TestPrimeUserTierDigest asserts only the record count, which passes with or without a note. |
| R-39 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","unmatched-failure"],"go test ./internal/store -count=1"] | refuted | go test ./internal/store -count=1 does not reproduce: it passes on main (309s) and at head 05c90a87 (344s, exit 0). The round 3 failure matches the known load-sensitive run that exceeds the default 10-minute timeout or loses its Qdrant test container (PR #1129 Verification, #646). |  | operator override |  | a verification run failed and matches no matrix row: exit 1 |
| R-40 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Recall digest"] | fixed | ede211ed071a4c581703d1e6b9ae11dc25181509 | 3 |  |  | the requirement 'Recall digest' is PARTIAL: Seven of eight scenarios hold. Full user-wide group runs in text and in JSON, and its THEN asks for the full-group note; the JSON primer carries no note or full flag, and the JSON half of the test checks only the record count (ver-1). Either the spec or the JSON document must change. |
| R-41 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A duplicate rule moves to the user tier only by consent"] | accepted | ticket: none; reason: Both scenarios are checked by reading, not by a behavior test: the curating-memory skill names the one-rule consented move (SKILL.md:295), and engram catalog (49 verbs, pinned by TestCatalogGolden) has no verb that moves a record between scopes. The task 7.1 record is now readable as a comment on #1077 (issuecomment-7595547281). |  | operator override |  | the requirement 'A duplicate rule moves to the user tier only by consent' is PARTIAL: The skill text at head names the one-rule proposal, the wait for the user's yes, store_rule into rule:user and then archive_memory, and the catalog has no move verb. But no test asserts the skill scenario, and the task 7.1 review record lives in the PR body, which is not readable at head. TestCatalogGolden pins the catalog without checking that no entry moves records. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 2cd47f6e9afd6fca5683f6d267e7b07a5322fec6 |
| cmd/engram/client_rules.go | e609ea682fe7ffe07c3611ee459c632591813f39 |
| cmd/engram/client_set_visibility.go | 656ad8a46f593c92856c7b2515834daa92c30cc4 |
| cmd/engram/client_store_rule.go | db25f0acd339ee7bf4a3c43a7031be6c5323e5fb |
| cmd/engram/client_update.go | f7e53294c38566c16b0706758d98fcdcb9017460 |
| cmd/engram/client_writes_test.go | 809976997627dd48408ddfeaa32c8d5b6c3bbbe7 |
| cmd/engram/prime.go | 2f555d5354bf232ba2a128d22c31305869b7e13a |
| cmd/engram/prime_test.go | 1d41e5a79f590a90adfe8edf873311aea7874204 |
| cmd/engram/testdata/catalog.golden | 8e87022166cbe438b4cf50563c18a2e29ba35510 |
| cmd/engram/testdata/help.golden | 6f7d3493cee1c7b8bc7f505185be71a34b420771 |
| docs-site/src/content/docs/guides/cli.md | 61ed4ab304f5502c8f5c52db385cbcaedca6cdaa |
| docs-site/src/content/docs/reference/errors.md | 36111ab97cdcf2fd5b3d0a99d2f0e6e8b99714b8 |
| docs-site/src/content/docs/reference/memory-record.md | 5fa5f5303f7153836cab89510ab0b4f2d8548f1b |
| docs-site/src/content/docs/reference/tools.md | c508b3850ec2d1d13c7a954b6c3f7fe693e64e5f |
| docs/adr/engram-iedk-rules-are-always-shared-server-set-immutable-visibility-set.md | df62f1133a209ee1a892a2f0ed538e5acd05b5b5 |
| gen/go/engram/v1/engram.pb.go | d618e0182c08e41d6281ac2488b054c9ea2d10d8 |
| gen/ts/engram/v1/engram_pb.ts | cc776478d8fb8d2ec53cfdf1c681dac08162d42b |
| internal/authz/authz_property_test.go | 2129243543a32b04eda3baf8aeb9d281481c4bfb |
| internal/authz/policies.go | d6641f0eec9d6c6519443f98365221c5051b6991 |
| internal/authz/policies/user_tier_private.cedar | 5e92bec75fa231243ba8eb851d103db0adcddb39 |
| internal/scope/tier.go | 6b9768ee20e56e91c683a09680d577c4bfb21c26 |
| internal/scope/tier_property_test.go | acdfb391134a5622c25bbe5cfd53d2ac8d2181cd |
| internal/server/connecterror.go | 3570b653370443212d60ab8867c66ba6b69589ca |
| internal/server/identity.go | a79d58795ba856e1dc4595da791f4ddd7e3a820f |
| internal/server/model_derived_test.go | f38f1180f3affb6aec3d508ce61ca6665d1897bc |
| internal/server/model_usertier_test.go | e29237c6abe6e9a2657bf6063281cf55ed9a4993 |
| internal/server/rules.go | ae4f7cf110bfd2d6327d7755674f508796d12c44 |
| internal/server/rules_test.go | 501b8d180b5a682d0bf27f3f8a6d26e9b595949e |
| internal/server/supersedepreview_test.go | 7c46c6094d2bd0793e7bb9f5e7e8a5d7e36c0440 |
| internal/server/tools.go | fac704a4e61508fc51a032a670257b5461fa6503 |
| internal/server/tools_test.go | 6e3df606694840f02ecbfc2e7d37aeb0c14dbee2 |
| internal/server/usertier_test.go | d9b6f78b0ec4d4c01a678c33ec039748fddd8c83 |
| internal/skills/data/curating-memory/SKILL.md | e95bbcd22246bc11220c53e06a62bb8be69300e3 |
| internal/store/store.go | afea297d03c85e701a381a37282c1ef2519072a8 |
| internal/surfaces/normalize_test.go | 52f6adf38f8098ead65af8f5f27fac9a7fd7c477 |
| internal/surfaces/rules.go | 986934f97272dd2e889191476678a812dba33381 |
| internal/surfacesgen/main.go | d5aaf1ab31d1073bf89b9d56b6523d38413cdbbf |
| internal/webauth/static/_app/immutable/chunks/DK1MYlg3.js | 9089c96ec137be6ff44617bb4144ee81e74b27ff |
| internal/webauth/static/_app/immutable/chunks/DTmCHmhP.js | absent |
| internal/webauth/static/_app/immutable/entry/app.CVGM-4I4.js | 2d509258b9347de01c9ae00b6b187b77f288c780 |
| internal/webauth/static/_app/immutable/entry/app.CyXYp36G.js | absent |
| internal/webauth/static/_app/immutable/nodes/5.Bh-lAFgE.js | absent |
| internal/webauth/static/_app/immutable/nodes/5.DWsxV1-U.js | 3864274a9c7a82574af7b504c3edb6e7670f8054 |
| internal/webauth/static/_app/immutable/nodes/6.CFkKsn0P.js | absent |
| internal/webauth/static/_app/immutable/nodes/6.CUSL9R4e.js | a9ccc886b92b4748c8427af1c4e52db706e3a61e |
| internal/webauth/static/_app/immutable/nodes/7.DRofsPF9.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.Dy_Fxhl9.js | 1ab0b2ea947d8cf88eb936223d67000b60e4dce8 |
| internal/webauth/static/index.html | 2887d45bb1788f916d56759b8d71e49e3cfb891a |
| openspec/changes/user-scope-tier/.openspec.yaml | 815d3d8c1b3302f3d0d0b099d7ccc5a310a3edfa |
| openspec/changes/user-scope-tier/clarify.md | 0665316efa2f96313a79f41945642b8a73c3f346 |
| openspec/changes/user-scope-tier/design.md | 3a2cf09135425db257244dc2305f6fc9b3be430b |
| openspec/changes/user-scope-tier/proposal.md | 757019918c1206ab43538eb4643cb87de6b075e9 |
| openspec/changes/user-scope-tier/specs/cli-memory-verbs/spec.md | 69eb12f4f9eae7acbd464d58292a4d2fa71cb5f9 |
| openspec/changes/user-scope-tier/specs/rule-memory/spec.md | 688ed0d020f333f773fc8b0ae3a1c64bcc89a293 |
| openspec/changes/user-scope-tier/specs/session-primer/spec.md | 2aff1810371735f67f5cdf8fce6066e9f88b1593 |
| openspec/changes/user-scope-tier/specs/user-scope-tier/spec.md | e3645e5ca09d12c1cca995b407372bad9ecdbf86 |
| openspec/changes/user-scope-tier/tasks.md | sha256:0e35216b93a71573bd191af81f37666040a7f94e8bf2e59e84457e739642451e |
| openspec/review.json | absent |
| proto/engram/v1/engram.proto | d4a4f558ddc8d868115b3805b09b65430d834d2e |
| skill/engram/hooks/session-start-memory-recall | 89117c7c6c63b88c14058c07813b47b575a73fc3 |
| skill/engram/hooks/tests/test_session_start_memory_recall.py | 2fa18070cdebb23524c5619feae61c95ffd6c648 |
| skill/engram/skills/curating-memory/SKILL.md | e95bbcd22246bc11220c53e06a62bb8be69300e3 |
| ui/src/lib/curation/supersede-rejection.test.ts | bfde19b5941eb979f42c4d9e996b043caa90303e |
| ui/src/lib/curation/supersede-rejection.ts | ca9bc9bf4d2569e1600a1d75aae7db56b838fea7 |
| ui/src/lib/gen/engram/v1/engram_pb.ts | cc776478d8fb8d2ec53cfdf1c681dac08162d42b |
| ui/src/routes/rules/+page.svelte | 287c54a5397d61948c0eb6ccbf937d89d40908df |
| ui/src/routes/rules/rules.browser.test.ts | 681cbc272f62b980bad29b64c7bfa4b0e55cccae |

## Plan review (2026-12-02)

Verdict approve at head 8a5193908f5ce9fc620ce5224c5f648923a25330.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
