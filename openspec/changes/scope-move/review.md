---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-22T02:43:17+00:00
head: 020e99d4337d682a210b1a378a66b29a2bc8f1c5
round: 4
next_id: 18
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
| R-16 | verify | blocker | in-change | The second count reads only the old scopes that held a record at the start of the run. A record that enters an old scope that was empty then is not counted, so the apply says that 0 remain and exits 0 while a record is left behind. Example: only repo:<old> holds records, and during the run a linked worktree stores one in repo:<old>:ws:feature, or a caller stores the first rule in rule:repo:<old>. | internal/store/movescope.go:154 — "for i := range res.Scopes {" | After the writes, run scopeCounts again and take Remaining from every scope that parses to the old id. Append a ScopeMove entry with Records 0 for an old scope that the first listing did not hold, also when the first listing found none. Add a TestMoveScopeRecount subtest that stores a record in a new overlay at moveScopeStageWritten and wants remaining 1. |  |  | wrong-behaviour |
| R-17 | verify | blocker | in-change | the requirement 'The apply reports what moved and what remains' is PARTIAL: Each scenario holds and has a test, but the code breaks the sentence "IF any record remains, THEN the command SHALL exit 8 and SHALL name `--merge`". Input: only repo:<old> holds records, and during the run a caller stores one record in repo:<old>:ws:feature, which was empty at the listing. The second count loops over the scopes of the first listing only, so the command reports 0 remaining and exits 0. See ver-1. | review > requirement — "The apply reports what moved and what remains" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |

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
| 4 | implementation | pass | 020e99d4337d682a210b1a378a66b29a2bc8f1c5 | ed3ce0d133bc96fc9e290e5dabfb36d39f6d9bff399a366a09b4fe927fb5861e | a4175b3795b8 | changes-requested | 2 | 0 | 0 | 15 |  |

## Judge

judge: 2 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Recall payload indexes ensured on every provisioning | MET | internal/store/store.go:820 — "{formerScopesKey, qdrant.FieldType_FieldTypeKeyword, nil},"; internal/store/store.go:838 — "status.Code(err) != grpccodes.AlreadyExists {"; internal/store/provision.go:125 — "return s.ensureIndexes(ctx, s.collection)"; internal/store/store_test.go:256 — "if got := after["former_scopes"]; got != qdrant.PayloadSchemaType_Keyword {"; internal/store/store_test.go:260 — "if !reflect.DeepEqual(after, before) {"; internal/store/store_test.go:267 — "if !reflect.DeepEqual(got, stored) {"; internal/store/store_test.go:3115 — "if err := s.EnsureCollection(ctx, 3); err != nil {"; internal/store/provision_test.go:310 — "check("second provisioning (already present)", logged(), "DEBUG")" |  | 4 |
| A move covers the four scope shapes of a repository | MET | internal/store/movescope.go:127 — "if shape, ok := scope.ParseRepoScope(text); ok && shape.ID == oldID {"; internal/store/movescope.go:184 — "if uint64(len(hits)) >= limit {"; internal/store/movescope_test.go:159 — "wantIn(t, s, ms[2].ID, "repo:"+b+":ws:feature", "repo:"+a+":ws:feature")"; internal/store/movescope_test.go:251 — "wantIn(t, many, overlay.ID, "repo:"+b+":ws:feature", "repo:"+a+":ws:feature")"; cmd/engram/scope_move_test.go:349 — "wantHolds(t, "stdout", stdout, "moved 0 record(s)")" |  | 4 |
| A move keeps every other part of a record | MET | internal/store/movescope.go:236 — "Payload: qdrant.NewValueMap(map[string]any{"scope": m.To, formerScopesKey: append(list, m.From)}),"; internal/store/movescope_test.go:673 — "if !proto.Equal(got[key], w) {"; internal/server/formerscopes_test.go:349 — "wantMoved(t, before[i], mustGetMemory(t, cd, o.c, id), to)"; internal/server/formerscopes_test.go:373 — "if got := recordIDsOf(res.Memories); !slices.Equal(got, []string{shared}) {" |  | 4 |
| A moved record lists its former scopes | MET | internal/store/movescope.go:245 — "if err := write(nil, qdrant.NewIsEmpty(formerScopesKey)); err != nil {"; internal/store/movescope.go:282 — "if err := write(g.former, qdrant.NewHasID(ids...)); err != nil {"; internal/store/movescope_test.go:276 — "wantIn(t, s, m.ID, "repo:"+c, "repo:"+a, "repo:"+b)"; internal/store/movescope_test.go:284 — "wantIn(t, s, m.ID, "repo:"+a, "repo:"+a, "repo:"+b)"; internal/store/movescope_test.go:308 — "if got := mustGetMoved(t, s, m.ID); got.FormerScopes != nil {" |  | 4 |
| Only a move changes former scopes | MET | internal/store/movescope.go:218 — "if r, ok := scope.ParseRepoScope(s); ok && r.ID == target.ID {"; internal/store/store.go:1161 — "m.FormerScopes = keptFormerScopes(fresh, m.Scope)"; internal/store/store.go:1189 — "m.FormerScopes = keptFormerScopes(fresh, m.Scope)"; internal/store/store.go:2818 — "cur.Scope, cur.FormerScopes = fresh.Scope, fresh.FormerScopes"; internal/server/formerscopes_test.go:115 — "wantScopeAndFormer(t, mustGetRecord(t, d, m.ID), other)"; internal/server/formerscopes_test.go:136 — "wantScopeAndFormer(t, mustGetRecord(t, d, m.ID), "rule:user")"; internal/store/model_store_test.go:385 — "if got.Scope != r.scope \|\| !slices.Equal(got.FormerScopes, r.former) {" |  | 4 |
| A fetched record shows its former scopes | MET | internal/store/store.go:208 — "FormerScopes []string `json:"former_scopes,omitempty"`"; internal/server/connectapi.go:136 — "FormerScopes:    m.FormerScopes,"; cmd/engram/client_get.go:105 — "if err := put("former_scopes", line); err != nil {"; internal/server/formerscopes_test.go:702 — "strings.Contains(compact, "former_scopes") {"; internal/server/connectapi_parity_test.go:671 — "if !slices.Equal(msg.FormerScopes, m.FormerScopes) {"; cmd/engram/client_get_test.go:284 — "strings.Contains(strings.ToLower(text), "former") {" |  | 4 |
| A move previews by default | MET | cmd/engram/scope_move.go:195 — "return renderOperator(cmd, format, scopeMovePreviewHeadline(doc), doc)"; internal/store/movescope.go:138 — "if !apply {"; cmd/engram/scope_move_test.go:199 — "wantHolds(t, "stdout", stdout, "82 record(s)", "--apply", "repo:"+a, "rule:repo:"+a, "repo:"+b, "rule:repo:"+b)"; cmd/engram/scope_move_test.go:220 — "wantHolds(t, "stdout", stdout, "target_records=9", "--merge")" |  | 4 |
| A target that holds records needs the merge flag | MET | cmd/engram/scope_move.go:197 — "if used := usedTargets(listed.Scopes); len(used) > 0 {"; cmd/engram/scope_move_test.go:248 — "wantHolds(t, "stderr", stderr, "--merge", "repo:"+b)"; cmd/engram/scope_move_test.go:261 — "wantHolds(t, "stderr", stderr, "--merge", "rule:repo:"+b)"; internal/store/movescope_test.go:318 — "if n := countIn(t, s, "repo:"+b); n != 13 {" |  | 4 |
| Repository ids are validated before any store call | MET | cmd/engram/scope_move.go:79 — "case strings.Contains(args[i], ":"):"; cmd/engram/scope_move.go:88 — "if derived := scope.NormalizeRemote(newID); derived != newID {"; cmd/engram/scope_move_test.go:69 — "if code != exitUsage {"; cmd/engram/scope_move_test.go:365 — "wantAllIn(t, st, ids, "repo:"+b, "repo:"+b+".git")" |  | 4 |
| The apply reports what moved and what remains | PARTIAL | internal/store/movescope.go:154 — "for i := range res.Scopes {"; cmd/engram/scope_move.go:211 — "if doc.Remaining > 0 {"; internal/store/movescope_test.go:429 — "if moved, remaining := totals(mustMove(t, s, a, b)); moved != 82 \|\| remaining != 1 {"; cmd/engram/scope_move_test.go:381 — "wantHolds(t, "the headline", headline, "moved 82 record(s)", "1 remain", "--merge --apply")" | Each scenario holds and has a test, but the code breaks the sentence "IF any record remains, THEN the command SHALL exit 8 and SHALL name `--merge`". Input: only repo:<old> holds records, and during the run a caller stores one record in repo:<old>:ws:feature, which was empty at the listing. The second count loops over the scopes of the first listing only, so the command reports 0 remaining and exits 0. See ver-1. | 4 |
| A failed apply says how to finish | MET | internal/store/movescope.go:233 — "*sent = true"; cmd/engram/scope_move.go:164 — "code: exitCodeFromError(err),"; cmd/engram/scope_move_test.go:434 — "wantHolds(t, "stderr", stderr, "some records may have moved", "--merge")"; internal/store/movescope_test.go:548 — "if err == nil \|\| !res.WriteSent {"; cmd/engram/scope_move_test.go:446 — "if strings.Contains(stderr, "--merge") {" |  | 4 |
| The move is an operator command only | MET | internal/surfaces/toolclass.go:258 — "MCPTool: "", CLICommand: "scope move","; cmd/engram/scope_move_test.go:467 — "if got, want := doc.Commands[i].BlastRadius, (catalogBlastRadius{Destructive: true, Idempotent: true}); got != want {"; cmd/engram/scope_move_test.go:495 — "if name := ms.Get(j).Name(); movesScope(string(name)) {"; internal/server/formerscopes_test.go:474 — "if name := strings.ToLower(tool.Name); strings.Contains(name, "scope") && strings.Contains(name, "move") {" |  | 4 |
| A list read filters by former scope | MET | internal/store/store.go:2038 — "must = append(must, qdrant.NewMatchKeywords(formerScopesKey, opts.FormerScopes...))"; internal/server/tools.go:2024 — "if len(scopes) > maxFormerScopes {"; cmd/engram/client_list.go:72 — "FormerScopes:      listFormerScopes,"; internal/server/formerscopes_test.go:549 — "wantListed(t, listFormer(t, d, o, []string{former}, nil).GetMemories(), moved...)"; cmd/engram/client_list_test.go:686 — "assertExitCode(t, err, exitUsage)" |  | 4 |
| The primer says that the scope moved | MET | cmd/engram/prime.go:495 — "r, ok := scope.ParseRepoScope(s.spine.Scope)"; cmd/engram/prime.go:539 — "if !left \|\| !ok \|\| now.ID == id {"; cmd/engram/prime.go:570 — "fmt.Fprintf(b, "Scope moved: records of %s are now in %s. %s\\n""; internal/store/store.go:2038 — "must = append(must, qdrant.NewMatchKeywords(formerScopesKey, opts.FormerScopes...))"; cmd/engram/prime_test.go:1846 — "if got := primeMovedLine(out); got != originLine \|\| strings.Count(out, primeMovedHead) != 1 {"; cmd/engram/prime_test.go:1992 — "if !proto.Equal(reqs[0], want) {"; cmd/engram/prime_test.go:2113 — "if line == nil \|\| line[1] != wantList \|\| strings.Count(text, primeMovedHead) != 1 {"; internal/server/formerscopes_test.go:600 — "wantListed(t, listFormer(t, d, other, []string{former}, nil).GetMemories(), shared)" |  | 4 |
| The moved line says what to do | MET | cmd/engram/prime.go:567 — "if s.spine.Source == primeSourceOrigin {"; cmd/engram/prime.go:566 — "action := "Pass the new scope to engram.""; cmd/engram/prime_test.go:1846 — "if got := primeMovedLine(out); got != originLine \|\| strings.Count(out, primeMovedHead) != 1 {"; cmd/engram/prime_test.go:1943 — "" are now in " + primeNewRepo + ". Pass the new scope to engram."" |  | 4 |
| The JSON primer holds the moved scopes | MET | cmd/engram/prime.go:738 — "doc.Moved.Scopes = append([]string{}, doc.Moved.Scopes...)"; cmd/engram/prime_test.go:707 — "scopes != `["`+primeNewRepo+`"]` \|\| failure != nil {"; cmd/engram/prime_test.go:716 — "if scopes, failure := primeMovedDoc(t, out); scopes != "[]" \|\| failure != nil {"; cmd/engram/prime_test.go:2098 — "if !slices.Equal(got, want) {" |  | 4 |
| A failed moved read keeps the primer | MET | cmd/engram/prime.go:525 — "return primeMoved{Error: connect.CodeOf(err).String()}"; cmd/engram/prime.go:418 — "if err := cmp.Or(rulesErr, userRulesErr, spineErr, overlayErr, userErr, handoffErr); err != nil {"; cmd/engram/prime_test.go:1963 — "if strings.Contains(out, primeMovedHead) {"; cmd/engram/prime_test.go:727 — "scopes != "[]" \|\| failure == nil \|\| *failure != "internal" {" |  | 4 |
| Prime emits a session primer | MET | cmd/engram/prime.go:643 — "writePrimeMoved(&b, s, r.moved)"; cmd/engram/prime.go:660 — "writePrimeHandoffs(&b, r.handoffs)"; cmd/engram/prime_test.go:1976 — "wantInOrder(t, out, "Rule scopes: rule:"+primeOldRepo+", rule:user\\n"+originLine+"\\n", "## Rules")"; cmd/engram/prime_test.go:281 — "wantInOrder(t, out,"; cmd/engram/prime_test.go:1521 — "handoffLine, "Due in other scopes:", "Machine-readable command catalog: ")"; cmd/engram/prime_test.go:830 — "os.Stdin = r"; cmd/engram/clienttest_test.go:189 — "s.readOnly.Errorf("the server received the write RPC %s", procedure)" |  | 4 |
| Prime failures | MET | cmd/engram/prime.go:258 — "if recall, err = fetchPrimeRecall(ctx, client, scopes); err != nil {"; cmd/engram/prime.go:465 — "if connect.CodeOf(err) == connect.CodeUnimplemented {"; cmd/engram/prime_test.go:803 — "wantExit(t, err, c.want)"; cmd/engram/prime_test.go:804 — "if out != "" {"; cmd/engram/prime_test.go:994 — "if strings.Contains(out, dueLine) \|\| !strings.Contains(out, "## Repo-wide memories") {"; cmd/engram/prime_test.go:1954 — "wantExit(t, err, exitOK)" |  | 4 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Existing collection missing an index | internal/store/store_test.go: TestEnsureIndexesFormerScopes | covered | pass | 4 |
| All indexes already present | internal/store/store_test.go: TestEnsureCollectionCreatesIndexes | covered | pass | 4 |
| Each record family moves | internal/store/movescope_test.go: TestMoveScope/Each record family moves | covered | pass | 4 |
| Records of two owners | internal/store/movescope_test.go: TestMoveScope/Records of two owners | covered | pass | 4 |
| A repository id that only starts the same | internal/store/movescope_test.go: TestMoveScope/A repository id that only starts the same | covered | pass | 4 |
| Scopes with no repository id | internal/store/movescope_test.go: TestMoveScope/Scopes with no repository id | covered | pass | 4 |
| A short-name repository id | internal/store/movescope_test.go: TestMoveScope/A short-name repository id | covered | pass | 4 |
| An overlay among many scopes | internal/store/movescope_test.go: TestMoveScope/An overlay among many scopes | covered | pass | 4 |
| Nothing to move | cmd/engram/scope_move_test.go: TestScopeMoveRun/Nothing to move | covered | pass | 4 |
| A rule keeps its handle | internal/server/formerscopes_test.go: TestMovedRecordsReadUnderNewScope/A rule keeps its handle | covered | pass | 4 |
| Supersession links stay | internal/server/formerscopes_test.go: TestMovedRecordsReadUnderNewScope/Supersession links stay | covered | pass | 4 |
| Each derived state stays | internal/server/formerscopes_test.go: TestMovedRecordsReadUnderNewScope/Each derived state stays | covered | pass | 4 |
| A caller who does not own the record | internal/server/formerscopes_test.go: TestMovedRecordsReadUnderNewScope/A caller who does not own the record | covered | pass | 4 |
| A search finds a moved record | internal/server/formerscopes_test.go: TestMovedRecordsReadUnderNewScope/A search finds a moved record | covered | pass | 4 |
| Text that names the old id stays | internal/server/formerscopes_test.go: TestMovedRecordsReadUnderNewScope/Text that names the old id stays | covered | pass | 4 |
| The first move | internal/store/movescope_test.go: TestMoveScope/The first move | covered | pass | 4 |
| A second move | internal/store/movescope_test.go: TestMoveScope/A second move | covered | pass | 4 |
| A move back | internal/store/movescope_test.go: TestMoveScope/A move back | covered | pass | 4 |
| Records with and without former scopes in one run | internal/store/movescope_test.go: TestMoveScope/Records with and without former scopes in one run | covered | pass | 4 |
| A record that never moved | internal/store/movescope_test.go: TestMoveScope/A record that never moved | covered | pass | 4 |
| An update of a moved record | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/An update of a moved record | covered | pass | 4 |
| A discovery replaced by id | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A discovery replaced by id | covered | pass | 4 |
| A rule replaced by id | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A rule replaced by id | covered | pass | 4 |
| A rule replaced by id with its old scope | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A rule replaced by id with its old scope | covered | pass | 4 |
| A rule replaced by id into a scope of another repository | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A rule replaced by id into a scope of another repository | covered | pass | 4 |
| A discovery replaced by id into a scope of another repository | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A discovery replaced by id into a scope of another repository | covered | pass | 4 |
| A rule replaced by id into the user tier | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A rule replaced by id into the user tier | covered | pass | 4 |
| A reindex | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/A reindex | covered | pass | 4 |
| No write request carries the field | internal/server/formerscopes_test.go: TestFormerScopesSurviveWrites/No write request carries the field | covered | pass | 4 |
| Fetch by id on MCP | internal/server/formerscopes_test.go: TestFetchedRecordShowsFormerScopes/Fetch by id on MCP | covered | pass | 4 |
| Fetch on Connect and on the CLI | cmd/engram/client_get_test.go: TestGetShowsFormerScopes/Fetch on Connect and on the CLI | covered | pass | 4 |
| The compact recall shape | internal/server/formerscopes_test.go: TestFetchedRecordShowsFormerScopes/The compact recall shape | covered | pass | 4 |
| A shared record read by another caller | internal/server/formerscopes_test.go: TestFetchedRecordShowsFormerScopes/A shared record read by another caller | covered | pass | 4 |
| A record that never moved is fetched | cmd/engram/client_get_test.go: TestGetShowsFormerScopes/A record that never moved is fetched | covered | pass | 4 |
| A preview | cmd/engram/scope_move_test.go: TestScopeMoveRun/A preview | covered | pass | 4 |
| A preview with a target that holds records | cmd/engram/scope_move_test.go: TestScopeMoveRun/A preview with a target that holds records | covered | pass | 4 |
| A preview as JSON | cmd/engram/scope_move_test.go: TestScopeMoveRun/A preview as JSON | covered | pass | 4 |
| A used target without the flag | cmd/engram/scope_move_test.go: TestScopeMoveRun/A used target without the flag | covered | pass | 4 |
| Only the rule scope of the target holds records | cmd/engram/scope_move_test.go: TestScopeMoveRun/Only the rule scope of the target holds records | covered | pass | 4 |
| A merge | cmd/engram/scope_move_test.go: TestScopeMoveRun/A merge | covered | pass | 4 |
| The flag with an empty target | cmd/engram/scope_move_test.go: TestScopeMoveRun/The flag with an empty target | covered | pass | 4 |
| A scope in place of an id | cmd/engram/scope_move_test.go: TestScopeMoveValidation/A scope in place of an id | covered | pass | 4 |
| A colon in the new id | cmd/engram/scope_move_test.go: TestScopeMoveValidation/A colon in the new id | covered | pass | 4 |
| An empty id | cmd/engram/scope_move_test.go: TestScopeMoveValidation/An empty id | covered | pass | 4 |
| The same id twice | cmd/engram/scope_move_test.go: TestScopeMoveValidation/The same id twice | covered | pass | 4 |
| A new id with a suffix that no clone derives | cmd/engram/scope_move_test.go: TestScopeMoveValidation/A new id with a suffix that no clone derives | covered | pass | 4 |
| A new id with a slash at its end | cmd/engram/scope_move_test.go: TestScopeMoveValidation/A new id with a slash at its end | covered | pass | 4 |
| An old id in a form that no clone derives | cmd/engram/scope_move_test.go: TestScopeMoveRun/An old id in a form that no clone derives | covered | pass | 4 |
| One argument | cmd/engram/scope_move_test.go: TestScopeMoveValidation/One argument | covered | pass | 4 |
| A clean apply | cmd/engram/scope_move_test.go: TestScopeMoveRun/A clean apply | covered | pass | 4 |
| A record enters an old scope during the move | internal/store/movescope_test.go: TestMoveScopeRecount/A record enters an old scope during the move | covered | pass | 4 |
| More records enter than were there | internal/store/movescope_test.go: TestMoveScopeRecount/More records enter than were there | covered | pass | 4 |
| A second run | cmd/engram/scope_move_test.go: TestScopeMoveRun/A second run | covered | pass | 4 |
| A second run without the merge flag | cmd/engram/scope_move_test.go: TestScopeMoveRun/A second run without the merge flag | covered | pass | 4 |
| An apply as JSON | cmd/engram/scope_move_test.go: TestScopeMoveRun/An apply as JSON | covered | pass | 4 |
| The store fails after the first scope | cmd/engram/scope_move_test.go: TestScopeMoveFailedApply/The store fails after the first scope | covered | pass | 4 |
| The first write lands and its answer is lost | internal/store/movescope_test.go: TestMoveScopeRecount/The first write lands and its answer is lost | covered | pass | 4 |
| The store fails before any write | cmd/engram/scope_move_test.go: TestScopeMoveFailedApply/The store fails before any write | covered | pass | 4 |
| The catalog entry | cmd/engram/scope_move_test.go: TestScopeMoveIsOperatorOnly/The catalog entry | covered | pass | 4 |
| No tool and no RPC | cmd/engram/scope_move_test.go: TestScopeMoveIsOperatorOnly/No tool and no RPC | covered | pass | 4 |
| Records that left a scope | internal/server/formerscopes_test.go: TestListFormerScopes/Records that left a scope | covered | pass | 4 |
| Two former scopes | internal/server/formerscopes_test.go: TestListFormerScopes/Two former scopes | covered | pass | 4 |
| The filter with a scope | internal/server/formerscopes_test.go: TestListFormerScopes/The filter with a scope | covered | pass | 4 |
| Derived states | internal/server/formerscopes_test.go: TestListFormerScopes/Derived states | covered | pass | 4 |
| Records of another caller | internal/server/formerscopes_test.go: TestListFormerScopes/Records of another caller | covered | pass | 4 |
| An empty former scope | internal/server/formerscopes_test.go: TestListFormerScopes/An empty former scope | covered | pass | 4 |
| Too many former scopes | internal/server/formerscopes_test.go: TestListFormerScopes/Too many former scopes | covered | pass | 4 |
| The MCP tool has no such argument | internal/server/formerscopes_test.go: TestListFormerScopes/The MCP tool has no such argument | covered | pass | 4 |
| A moved repository | cmd/engram/prime_test.go: TestPrimeMoved/A moved repository | covered | pass | 4 |
| No move | cmd/engram/prime_test.go: TestPrimeMoved/No move | covered | pass | 4 |
| A repository that holds only rules | cmd/engram/prime_test.go: TestPrimeMoved/A repository that holds only rules | covered | pass | 4 |
| Only overlay records moved | cmd/engram/prime_test.go: TestPrimeMoved/Only overlay records moved | covered | pass | 4 |
| The old scope holds records again | cmd/engram/prime_test.go: TestPrimeMoved/The old scope holds records again | covered | pass | 4 |
| A move back | cmd/engram/prime_test.go: TestPrimeMoved/A move back | covered | pass | 4 |
| Derived states are not counted | cmd/engram/prime_test.go: TestPrimeMoved/Derived states are not counted; internal/server/formerscopes_test.go: TestListFormerScopes/Derived states | covered | pass | 4 |
| A shared rule of another caller | cmd/engram/prime_test.go: TestPrimeMoved/A shared rule of another caller; internal/server/formerscopes_test.go: TestListFormerScopes/Records of another caller | covered | pass | 4 |
| Only private records of another caller moved | cmd/engram/prime_test.go: TestPrimeMoved/Only private records of another caller moved; internal/server/formerscopes_test.go: TestListFormerScopes/Records of another caller | covered | pass | 4 |
| Records in several repository ids | cmd/engram/prime_test.go: TestPrimeMoved/Records in several repository ids | covered | pass | 4 |
| A server that does not know the filter | cmd/engram/prime_test.go: TestPrimeMoved/A server that does not know the filter | covered | pass | 4 |
| A spine scope with no repository id | cmd/engram/prime_test.go: TestPrimeMoved/A spine scope with no repository id; cmd/engram/prime_test.go: TestPrimeScopeOverrides | covered | pass | 4 |
| The scope came from the origin remote | cmd/engram/prime_test.go: TestPrimeMoved/The scope came from the origin remote | covered | pass | 4 |
| The scope came from a flag | cmd/engram/prime_test.go: TestPrimeMoved/The scope came from a flag | covered | pass | 4 |
| JSON carries the moved scopes | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON carries the moved scopes | covered | pass | 4 |
| JSON with no move | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON with no move | covered | pass | 4 |
| The moved read fails | cmd/engram/prime_test.go: TestPrimeMoved/The moved read fails | covered | pass | 4 |
| JSON names the failure | cmd/engram/prime_test.go: TestPrimeOutputFormats/JSON names the failure | covered | pass | 4 |
| Primer in a repository with rules and memories | cmd/engram/prime_test.go: TestPrimeOrderAndOriginSource | covered | pass | 4 |
| Prime never waits for input | cmd/engram/prime_test.go: TestPrimeStdinNeverRead | covered | pass | 4 |
| The due line comes before the catalog line | cmd/engram/prime_test.go: TestPrimeDue/The due line comes before the catalog line | covered | pass | 4 |
| The handoff line comes before the due line | cmd/engram/prime_test.go: TestPrimeHandoffs/The handoff line comes before the due line | covered | pass | 4 |
| The moved line comes directly after the scope header | cmd/engram/prime_test.go: TestPrimeMoved/The moved line comes directly after the scope header | covered | pass | 4 |
| No credential for a server that requires one | cmd/engram/prime_test.go: TestPrimeFailures/authentication | covered | pass | 4 |
| Server unreachable | cmd/engram/prime_test.go: TestPrimeFailures/unavailable | covered | pass | 4 |
| Deadline exceeded | cmd/engram/prime_test.go: TestPrimeFailures/deadline | covered | pass | 4 |
| No server configured | cmd/engram/prime_test.go: TestPrimeFailures/no server configured | covered | pass | 4 |
| An older server without the due read | cmd/engram/prime_test.go: TestPrimeDue/An older server without the due read | covered | pass | 4 |

### Not run

None.

## Verification runs

- exit 0: `go test -v ./internal/scope -run 'TestPropertyRepoScopeRoundTrip|TestParseRepoScope|TestDeriveLayouts'` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestSameRepoAsCWD|TestPrimeRulesIndex|TestPrimeLinkedWorktree$|TestPrimeScopeOverrides'` (round 4)
- exit 0: `go test -v ./internal/store -run 'TestEnsureIndexesFormerScopes|TestEnsureCollectionCreatesIndexes'` (round 4)
- exit 0: `go test -v ./internal/server -run TestFormerScopesSurviveWrites` (round 4)
- exit 0: `go test -v ./internal/store -run 'TestMoveScope$'` (round 4)
- exit 0: `go test -v ./internal/store -run TestMoveScopeRecount` (round 4)
- exit 0: `go test -v ./internal/store -run TestModelMoveScopeKeepsRecords` (round 4)
- exit 0: `go test -v ./internal/store -run TestModelStore` (round 4)
- exit 0: `go test -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope|TestFormerScopesSurviveReplaceRace'` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestScopeMoveValidation` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestScopeMoveRun` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestScopeMoveFailedApply` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestScopeMoveIsOperatorOnly|TestCatalogBlastRadiusMatchesToolClasses|TestCatalogEnumeratesEveryCommand|TestCatalogExitCodesMatchMapper'` (round 4)
- exit 0: `task proto:lint && go test -v ./internal/server -run TestEngramServiceDescriptor_ReadLaneUnaffectedAndNoSideEffectsRPCs` (round 4)
- exit 0: `go test -v ./internal/server -run TestListFormerScopes` (round 4)
- exit 0: `go test -v ./internal/server -run 'TestFetchedRecordShowsFormerScopes|TestConnectMemoryParityDetector'` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestGetShowsFormerScopes|TestListFormerScopeFlag'` (round 4)
- exit 0: `go test -v ./cmd/engram -run 'TestPrimeMoved|TestPrimeFailures|TestPrimeOrderAndOriginSource|TestPrimeDue'` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPrimeOutputFormats` (round 4)
- exit 0: `go test -v ./cmd/engram -run TestPropertyPrimeMovedScopes` (round 4)
- exit 0: `go build -o /tmp/engram-change ./cmd/engram` (round 4)
- exit 0: `go test -v ./internal/skills -run TestSkillsEmbedMatchesVendored` (round 4)
- exit 0: `task` (round 4)
- exit 0: `RAPID_CHECKS=1000 RAPID_STEPS=100 go test -count=1 -timeout 30m -run 'TestModelStore|TestModelMoveScopeKeepsRecords|TestPropertyPrimeMovedScopes|TestPropertyRepoScopeRoundTrip' ./internal/store/... ./cmd/engram/... ./internal/scope/...` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestEnsureIndexesFormerScopes'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestEnsureCollectionCreatesIndexes'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/Each record family moves'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/Records of two owners'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/A repository id that only starts the same'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/Scopes with no repository id'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/A short-name repository id'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/An overlay among many scopes'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/Nothing to move'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope/A rule keeps its handle'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope/Supersession links stay'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope/Each derived state stays'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope/A caller who does not own the record'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope/A search finds a moved record'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestMovedRecordsReadUnderNewScope/Text that names the old id stays'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/The first move'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/A second move'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/A move back'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/Records with and without former scopes in one run'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScope/A record that never moved'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/An update of a moved record'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A discovery replaced by id'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A rule replaced by id'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A rule replaced by id with its old scope'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A rule replaced by id into a scope of another repository'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A discovery replaced by id into a scope of another repository'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A rule replaced by id into the user tier'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/A reindex'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFormerScopesSurviveWrites/No write request carries the field'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchedRecordShowsFormerScopes/Fetch by id on MCP'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestGetShowsFormerScopes/Fetch on Connect and on the CLI'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchedRecordShowsFormerScopes/The compact recall shape'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestFetchedRecordShowsFormerScopes/A shared record read by another caller'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestGetShowsFormerScopes/A record that never moved is fetched'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A preview'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A preview with a target that holds records'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A preview as JSON'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A used target without the flag'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/Only the rule scope of the target holds records'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A merge'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/The flag with an empty target'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/A scope in place of an id'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/A colon in the new id'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/An empty id'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/The same id twice'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/A new id with a suffix that no clone derives'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/A new id with a slash at its end'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/An old id in a form that no clone derives'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveValidation/One argument'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A clean apply'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScopeRecount/A record enters an old scope during the move'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScopeRecount/More records enter than were there'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A second run'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/A second run without the merge flag'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveRun/An apply as JSON'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveFailedApply/The store fails after the first scope'` (round 4)
- exit 0: `go test -count=1 -v ./internal/store -run 'TestMoveScopeRecount/The first write lands and its answer is lost'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveFailedApply/The store fails before any write'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveIsOperatorOnly/The catalog entry'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestScopeMoveIsOperatorOnly/No tool and no RPC'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/Records that left a scope'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/Two former scopes'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/The filter with a scope'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/Derived states'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/Records of another caller'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/An empty former scope'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/Too many former scopes'` (round 4)
- exit 0: `go test -count=1 -v ./internal/server -run 'TestListFormerScopes/The MCP tool has no such argument'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/A moved repository'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/No move'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/A repository that holds only rules'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/Only overlay records moved'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/The old scope holds records again'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/A move back'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/Derived states are not counted'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/A shared rule of another caller'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/Only private records of another caller moved'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/Records in several repository ids'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/A server that does not know the filter'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/A spine scope with no repository id'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeScopeOverrides'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/The scope came from the origin remote'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/The scope came from a flag'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeOutputFormats/JSON carries the moved scopes'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeOutputFormats/JSON with no move'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/The moved read fails'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeOutputFormats/JSON names the failure'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeOrderAndOriginSource'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeStdinNeverRead'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeDue/The due line comes before the catalog line'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeHandoffs/The handoff line comes before the due line'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeMoved/The moved line comes directly after the scope header'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeFailures/authentication'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeFailures/unavailable'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeFailures/deadline'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeFailures/no server configured'` (round 4)
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestPrimeDue/An older server without the due read'` (round 4)

## Dropped

None.

## Lens notes

- verify: Read checks: the documents of tasks 2.3, 4.5, 4.6, 5.5, 6.5 and 6.6 each make their statement at head.
- verify: Batch 1 read the enforcing code and the named test of I1 to I4. The other batches grade the scenario tests of the scope-move and session-primer requirements.
- verify: Task 6.4 puts two times into the pull request body, which is not in the repository, so this review did not see them.
- verify: unlisted-edge: a replace by id into a tailed scope of the same repository, such as discovery:repo:<id>:<topic>, drops former_scopes, because keptFormerScopes accepts only the four parsed shapes.
- verify: unlisted-edge: a replace by id into a tailed scope of the same repository, such as rule:repo:<id>:<tail>, drops former_scopes, because the scope is none of the four repository shapes. store_rule accepts such a scope.
- verify: This batch read the tests of its own requirements and the two store gate tables and destructive-command tests that the diff touches. The primer, list filter and provisioning tests belong to the other batches.
- verify: The test "A colon in the new id" uses rule:user, which the derived-form check also refuses. The colon check runs in one loop for both ids, and "A scope in place of an id" fails without it, so this is no masked check. A new id such as github.com/b/app:ws:x passes NormalizeRemote unchanged and would test the colon check for the new id alone.
- verify: unlisted-edge: the new id github.com/b/app.git/ is refused, and the message names github.com/b/app.git, which the next run refuses too, because NormalizeRemote removes the suffix before the slashes.
- verify: The JSON key moved.scopes holds every new scope, also when the text line names three and counts the rest. The delta spec says that the list holds the scopes that the moved line names. Task 6.3, TestPropertyPrimeMovedScopes and the CLI guide all state the full list, and the first requirement says that the line stands for each such id, so this is a wording point of the spec and not a defect.
- verify: The subtest 'A spine scope with no repository id' counts only requests that hold former_scopes. An unfiltered cross-spine read for such a spine passes it. TestPrimeScopeOverrides and TestPrimeUserTierDigest assert the exact list of the other ListMemories requests, so they catch that read.
- verify: TestPrimeFailures checks the returned error and the exit code. The print of that error to stderr is one line in Execute of cmd/engram/root.go, shared by every command and not changed here.
- verify: No task of apply.json is open. The read checks of tasks.md belong to batch 1.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/scope-move/spec.md","Requirement: The apply reports what moved and what remains"],"A later run of the same command SHALL move the records that remain."] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? should-fix 0.65 | pap-1: After a partial apply without --merge, a second run of the same command exits 2 and moves nothing, because the first run filled the target scope and the merge gate of D4 then refuses. The requirement says that the same command moves the rest.; ped-1: A rerun of the same command without --merge does not move the remainder: the first apply filled the target, so the merge gate refuses with exit 2. The same happens after an apply that fails between its writes. |
| R-2 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["specs/scope-move/spec.md","Requirement: The apply reports what moved and what remains"],"SHALL print the number of records that it moved and the number that remain"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | pap-3: D5 computes moved as the count before minus the count that remains. In the scenario where a record enters an old scope after the writes, 82 records move and 1 remains, and the report says that 81 moved.; ped-2: The moved count is wrong when a record enters an old scope during the apply. With 82 records before and 1 new one, 82 move but the report says 81. If more records enter than were there before, the difference is negative, and wraps in an unsigned count. |
| R-3 | 1 | 4 | blocker | in-change | wrong-behaviour | ["artifact",["proposal.md","Impact"],"engram skill: affected. The guidance for the session primer says what the moved line means and"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? should-fix 0.77 | The proposal says that the engram skill changes to explain the moved line to the agent. D11 does not list the skill, and no task edits it or runs its regeneration, so the agent gets no guidance on the line. |
| R-4 | 1 | 4 | blocker | in-change | drift | ["artifact",["specs/scope-move/spec.md","Requirement: A move covers the four scope shapes of a repository"],"in each `repo:<old-id>:ws:<name>`, in `rule:repo:<old-id>` and in `discovery:repo:<old-id>` to the same shape of `<new-id>`."] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | The design writes the repository scope shapes and the repository-id parse again, in movescope.go and in prime.go. Two parsers of the id of a scope already exist (primeRuleScopes, sameRepoAsCWD), and internal/scope already builds the spine and overlay forms. No decision or Reuse row names any of them. |
| R-5 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The record holds `former_scopes` in its struct"],"A replace by id cannot name another scope than the scope of the record, so the scope of the"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | scope? deviates-design 0.86 | pap-2: D1 says that a replace by id cannot name another scope. At head, store_discovery and store_rule write the scope of the request, and a current spec has a scenario that does it. So a replace from an old clone puts a moved record back in the old scope, and I1 is false.; ped-3: D1 rests on a guard that does not exist: a replace by id takes the scope of the request, and the live rule-memory spec requires that. An old clone that replaces a moved rule with its old scope puts it back there, so the scope half of I1 is false. |
| R-6 | 1 | 4 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","D1: The record holds `former_scopes` in its struct"],"current record, as `internal/server/tools.go` carries the external origin (`carriedExternal`)."] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | scope? in-change 0.90; severity? blocker 0.62 | The carry across a replace by id reads the list in the handler, before the embed call. A move that lands between that read and the write loses its `former_scopes` entry. `Store.Replace` already reads the record again under its lock, but the plan does not use that read. |
| R-7 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The move in the store"],"Record that the test fails with the old `Store.Update`, which writes the scope of its argument."] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | Task 2.4 adds only a move step to `TestModelStore`, which has no update, replace by id or mark due step. So the test of I1 never runs the writes that could drop the list, and it cannot fail with the old `Store.Update` as the task says. |
| R-8 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The move in the store"],"The subtest \\"An overlay among many scopes\\" seeds 1500 scopes."] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | The test with 1500 scopes can pass with a fixed facet limit of 1024. Nothing in the task puts the overlay past the first 1024 values, so the doubled limit of D2 can be absent and the test still passes. |
| R-9 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["design.md","D3: A move is a filtered write of two keys"],"`qdrantPayloadOpBatchSize` ids, and its filter also holds `scope == S`, as the guarded write"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | No test drives step 2 of the move past one write of 32 ids. The scenarios with a list hold one record, and the generator of the property test draws no `former_scopes`, so it runs step 1 only. A move that writes only the first batch passes. |
| R-10 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["design.md","D6: The former-scope filter of the list read"],"more than 16 scopes (`field=former_scopes hint=too_many`), as an `invalid_argument`. Sixteen is a"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | The limit of 16 former scopes is tested on one side only. The plan sends 17 and expects a rejection, but no test sends 16 and expects an answer, so a check that rejects 16 passes. |
| R-11 | 1 | 4 | should-fix | in-change | drift | ["artifact",["design.md","D9: The moved line and the JSON key"],"With more than three new scopes, the line names three and then `and <n> more`."] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? suggestion 0.76 | The moved line's rule (name three scopes, then count the rest, each through consoleText) re-does the capped scope list of writePrimeDue in the same file. The design gives it its own wording and no shared helper. |
| R-12 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The command, its output and its exit codes"],"Text output has one line for each source scope that holds records, then a total line, then for a"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | D5 plans its own text report (scope lines, then total, then hints). Operator commands render text through renderOperator, a headline plus a sanitized view of the JSON document. D5 names no reason to differ and no consoleText for scope names, which hold client-supplied workspace names. |
| R-13 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The command, its output and its exit codes"],"command prints the report and exits 8, the code for a partial result in"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | D5 reuses exit code 8 without the wiring each non-mapper exit code has. The catalog and its allowlist say 8 comes from `engram setup` only, so `engram catalog` would misstate what 8 from `scope move` means. No decision or task changes either. |
| R-14 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","D8: The moved read of the primer"],"sets `cross_spine`, a limit of 20, no `full`, and `former_scopes` to the derived scopes: the"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  | severity? should-fix 0.70 | If the 20 newest moved records are all back in the derived repository, prime shows no moved line although older records are in another repository. Not covered names a missing second id, not a missing line. |
| R-15 | 1 | 4 | suggestion | in-change |  | ["artifact",["specs/scope-move/spec.md","Requirement: Repository ids are validated before any store call"],"is missing, empty or blank, holds a colon, or both are the same"] | resolved | resolved in round 4 from fixed 03808cfcb304b5facd018e49b12695421cf3a83d | 1 |  |  | An id that no clone can derive passes the validation: `github.com/b/app.git`, `github.com/b/app/` or an id with a space at an end. The apply then moves every record to a scope that no session reads. |
| R-16 | 4 | 4 | blocker | in-change | wrong-behaviour | ["path","internal/store/movescope.go",154] | fixed | 18d08466e3cb45b8167574e23c717c4108ec919e | 4 |  |  | The second count reads only the old scopes that held a record at the start of the run. A record that enters an old scope that was empty then is not counted, so the apply says that 0 remain and exits 0 while a record is left behind. Example: only repo:<old> holds records, and during the run a linked worktree stores one in repo:<old>:ws:feature, or a caller stores the first rule in rule:repo:<old>. |
| R-17 | 4 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The apply reports what moved and what remains"] | fixed | 18d08466e3cb45b8167574e23c717c4108ec919e | 4 |  |  | the requirement 'The apply reports what moved and what remains' is PARTIAL: Each scenario holds and has a test, but the code breaks the sentence "IF any record remains, THEN the command SHALL exit 8 and SHALL name `--merge`". Input: only repo:<old> holds records, and during the run a caller stores one record in repo:<old>:ws:feature, which was empty at the listing. The second count loops over the scopes of the first listing only, so the command reports 0 remaining and exits 0. See ver-1. |

## Reviewed files

| path | content | patch |
|---|---|---|
| CLAUDE.md | 6b7f3e3043f9709cffde343f6ced12dfeb740cad | sha256:3acdd19df501452a7331a12297f8f652cbe0851dd2340fed6ea2efd1f5e77cba |
| cmd/engram/catalog.go | 750326d0af3e913f39614acdf7bd182b11b8f2a7 | sha256:ed4f00cdb0c162c54a0b99139828451b33426770fc84f4dfb53dc5862c7589b5 |
| cmd/engram/catalog_test.go | d42bfdd0c4ff1c1c536349d5b5f6caccf4b5a54c | sha256:70365bf16d22b26b36a4ac9685ef4c1688a04ae71b2b818c5f2715394ae16b7a |
| cmd/engram/client_common.go | 2f23ffda9ec393a1403fe4bdf6db7a98e01d6cab | sha256:4e49a76a10f78f3733a19471e93294778e03a48371e347e11c1a453810e4ce1f |
| cmd/engram/client_get.go | 42c7a4f50532aefeb74e1327ef8c0f79f1e2db79 | sha256:d0b1583ded7d1feb2c67f63f9967b8a7cf9736b547fa459ca026ed842dee090b |
| cmd/engram/client_get_test.go | f541a70dfb22d3841b8fa4e876872eb2843f3474 | sha256:4cac5209d25f39961ca21ab3a0c7eeff942d3bf506e555743014f096e3a2e8f9 |
| cmd/engram/client_list.go | d85e83fa9a2b1d149378e019395a6d8592edb3b2 | sha256:93559ba2e4622f6f2a1598bd55503a311b56f0b7efda9afeed0bc3c61a8893c6 |
| cmd/engram/client_list_test.go | 13f0084fd9e83043a3ae758fc07c425727315cdd | sha256:f2ab46b24b9a1f3b03065ac8a2d98037b6c9fed420577278300ef0352c6fa7e8 |
| cmd/engram/clienttest_test.go | db6de8586b83c304d3090766108b9c32a8895ab7 | sha256:fba2760f3aa3966eabcc52ce9630a3d2167fe64edcd3635ae5e90ecca9874154 |
| cmd/engram/cmdwalk_test.go | 3c7e6f2a9f400b8b6d55d2efb651cd6a1f1228e9 | sha256:645cbb134c17acbc7911ab94fce4a014c9917de72f373131768866848d7b743d |
| cmd/engram/destructive_test.go | 3e25ba043b2872b08cefb1b0a105a41f0f23f828 | sha256:f1904e775a0ebf933e178dba3b6e18c2e67c0dafff0a4427cd7fdf708ef69043 |
| cmd/engram/main_test.go | 30583ffa249cbd50f68a9d59257e9428c07a246a | sha256:f24fd63adca5dd126357f2da5f4f19d7c4de22ff1df0bdd4fb13e9a96d674009 |
| cmd/engram/operator_output_test.go | 138a6591bd15ba567fc5d8abc58b85515e21ff15 | sha256:559fb68fd9b50f5aa1a3d3ba4f46db799681afcfefc286b59bc5f04f3389bc53 |
| cmd/engram/prime.go | fcf81648b6f555ff1484be23b65045b4a13b4f20 | sha256:2a9bd573f877a34faa4d17bdfe3aa88d35b25c1b3dfd9be1336b531815d57519 |
| cmd/engram/prime_test.go | 02ab92058789659813629d0a69bc4ca378949472 | sha256:79d6ab5c0f0aaad98e0ac7d8ec4630d44628655bb848cd0a5b4187a7827234c6 |
| cmd/engram/scope_move.go | 746b7d02593c22aa7d86c88e26bfa10c3fad8548 | sha256:6760eacf296cb63f9862bf943847b97872860bbc5e6b839a8be8490395fbabb2 |
| cmd/engram/scope_move_test.go | 99cd98fa20d515e819c852f5af7805adb91e2d74 | sha256:3ac4da5fa837ad01a61656c35860c8fe4176a0ee9dc0ca6703c4896418a0eac9 |
| cmd/engram/spine_review_verify.go | e406fab8f093589a5056218dd0e08aea572fcd4c | sha256:da6c036134ec96700f05cbe9aefe3bb8c8365c46193a42ac69ba70ab2d42678b |
| cmd/engram/spine_review_verify_test.go | 2842a23e9eb7ff07ea15c65f6612abfb802ba2e1 | sha256:ac0360a8feaf18ab6b9b8f635365edd550744d6fcb3de53b2d8868afaec2391c |
| cmd/engram/testdata/catalog.golden | 3ea46e2416b1c0f4bfc0f50afd584bc4f25a80bb | sha256:c910c89e5817a4a281258ebc87be0527365b85f75326f96dc4daa9038aaed2d3 |
| cmd/engram/testdata/help.golden | 54c214e3ec22df38ac23bdc10b8b710b12ec5fbc | sha256:5b6d80c34c2a13bf15be935931a9beff80091986bda590e92360669c7db94d65 |
| docs-site/src/content/docs/guides/cli.md | 9a029363a6b3fddf505cfcc78aed0f65212f6e14 | sha256:4004b9f504b3ca74bfed2a22350a6212bdfc11558b04b78b3524b3a318f16364 |
| docs-site/src/content/docs/guides/move-repository.md | 89784b07920f4a1073c2c7d63e4e7a6a3a86139e | sha256:0f4e2991bcd3cb3b5c4742e41bf1168fe1320b8d29d9e5709329fa88234c0761 |
| docs-site/src/content/docs/guides/upgrade.md | f3b77a5898e37355b843cfff43ba3cf8fcdc54c8 | sha256:31cbbbe7fda6a68c1bb687fef1af17651ce8e2a18633354fb5dcc121f9fc8334 |
| docs-site/src/content/docs/reference/memory-record.md | 89ada5ad32c777db7cf245f04ab328af568abe04 | sha256:3235fbe5e04189a03f4e8b305600410625a01b75a42fde89214cdf432ad4920e |
| gen/go/engram/v1/engram.pb.go | c7073de9f73f70721f0c1ce1ff3bb6c56b6f43ee | sha256:a57e67704e5e2a2592875bed16c0e63498d3217b8960981a967220ddddec0551 |
| gen/ts/engram/v1/engram_pb.ts | efb618942edf33e0ce50356854cc299bb9fc0559 | sha256:c828f3c5d60cd62e852eae29c7cae500bb35c96faa88d9322378b55eac5b893d |
| internal/scope/repo.go | eccf7f66cad4b81ce1b866822a304efd2cc03aae | sha256:b7e320f8747ef7842aaa1161513a1848e61b9f6552d6b790c429cc011e3be00f |
| internal/scope/repo_test.go | ba0af488193c5085e255f0a656ec15ebd9cf14dd | sha256:1e72494b34de722072fbf4d2e1f51e6bcafd785aaaadc93f30d1805c436d7b81 |
| internal/scope/scope.go | 023aa05fde77327692961a079360918b4c754694 | sha256:b27447895b2c860c47baa35e7876d44d71d84d16f407881062891218d4371993 |
| internal/server/connectapi.go | 0ae3b6f39916e03f418dff3c0981fe90123ea4f6 | sha256:ae3511c17183c9775e52431c0b939c2c6f7b756bb233586b4e1290c83af09984 |
| internal/server/connectapi_parity_test.go | 68360750a53a09481517c9399f26e1453a7b7e88 | sha256:d25a08d8284854c7859664ea0bd0611ee05ca351cc452f14cc5fbd6c8819ef8b |
| internal/server/connectdescriptor_test.go | 0f9ee2b2a52aedc2ff7c3374b0c119e69768613c | sha256:c94e67f3ceabfc66892dcf23d680480f0eade3781e1dc1e20c1a27cbdd461fea |
| internal/server/formerscopes_test.go | 64010657f2697b8e87845f2af82f55686e51e0dd | sha256:b491fab807a737835598f96e5219976fc8852209790c8cdbef1cc4c9d43d7326 |
| internal/server/tools.go | 8764e317a1dd6d0211833c4a64db92a5cb172281 | sha256:30b706562af1446f76b05abc170d6d9dab044ec0539167c7ec14de45de20b957 |
| internal/skills/data/curating-memory/SKILL.md | 7d77c1fac17fbe67dec2a39dc20bc18ac6d9b2d5 | sha256:f3740c514ec70e848f61c2d775bf40832a31b78c8934cb9fa9dda5c146055d2b |
| internal/store/model_store_test.go | d61f1940b03981be41517cc8c287c1538a0f4ba1 | sha256:6deb39dbefe7ebf3c6050977b5acea403fbcf9f43dadaf913a84ca0b8e297ab5 |
| internal/store/movescope.go | 6fa55bb3d588e48ed7adfce53e96ea3b2fc1852e | sha256:576d58b9275885f3d7e56c7d0ff36c5719f15f8ef7bfa1e18968709658c4fa5f |
| internal/store/movescope_test.go | 3251341f4ccf97472e77054c2d6c33ba1a37bd47 | sha256:7891521e52ac69fe45598cbc27840d8f2ee18f745fd5d662cdacbd6c8ee62b32 |
| internal/store/provision_test.go | 4f33ae41b7aa7740fb30e77535281b900ab6f593 | sha256:f4c120943f2049bc0e7df7b1b8c3576d0d7973f9eff75f3e268b952dcd9ac575 |
| internal/store/schemaversion_recallgate_test.go | 537ffbf8e3b2399b78070f2fc5e2d7213f3f1e22 | sha256:ad92ef6fa7ef5906c20329ae93dc2be2df0752af40ae97c362f705d6e1edfaac |
| internal/store/schemaversion_stamp_gate_test.go | ac2caad726fc86f97262c8890ea5fe74b613cdb5 | sha256:ffd0f00da6b9fc1350256490b1f76ae610b1daa23fe0eab22894600da1f1d59c |
| internal/store/store.go | f363eb14aae2dec76e110f7368e14638ea8d9569 | sha256:df30bbcc47913c391eb85e275716f3356f983f882805f3f5c0dddd75fec86803 |
| internal/store/store_test.go | dabc1d14e4a3763fbacdc1c566c3d2b01b20aaa9 | sha256:a8c72507916de552a753cb57151e7d552e6a5320b3c2ae14b4654c1db1f68836 |
| internal/surfaces/toolclass.go | 290bf973fa369e9d37db357a016fbcfe7ead21e0 | sha256:09d295afc0642e73777c6349e133e0993f37dc4cac377deebc4a2e383c277e0a |
| internal/webauth/static/_app/immutable/chunks/4TtI6Ce4.js | absent | sha256:6cb4f3981d3471258bcb48012bcb304e013cf243be0df2746048f872789effa8 |
| internal/webauth/static/_app/immutable/chunks/B0TdvCCG.js | absent | sha256:2227e652b729ee249258c3f6316400b7ae9c2441d2f6578d4e774233637dacf6 |
| internal/webauth/static/_app/immutable/chunks/B7wzTqOD.js | d73541eedba95dfff56e966698c752f4328d739c | sha256:f2ea3851c306654910dd5397603e91bdbb413cecc19c209e4d0ed7d48d2fd0cf |
| internal/webauth/static/_app/immutable/chunks/B82I6Pkz.js | 3dc566a103a654ab4a808e3b8b1f5a2070ec61e4 | sha256:15b7d813c12f8b0c78a23a4d88e04351ad03d15d38f50a4c2f9aec78232587b8 |
| internal/webauth/static/_app/immutable/chunks/BAAFJpY4.js | c32d3183e345c6f0bb82cf218bf93e186284c241 | sha256:ef32d54d65c82ac1a3c3684307988a54931216bfc29fd0aded9073da58baaa5c |
| internal/webauth/static/_app/immutable/chunks/BDfylAO6.js | absent | sha256:9bfa0a36a984112e5439b5335e19fe02d561bf56bc22224665fd08331357f4cd |
| internal/webauth/static/_app/immutable/chunks/BEIvnpc-.js | 662a707bccefff5585fdd620e8c5229ae6f42ff4 | sha256:3c8006eca96e98d706318b4ebe44fd7db1de0eeda51476d5acd7692ac9a653b9 |
| internal/webauth/static/_app/immutable/chunks/BG2PxuHv.js | absent | sha256:1458d4b1860b9bd6c0fa1b258a37661b19654da8204a7332d17cc420fe602bef |
| internal/webauth/static/_app/immutable/chunks/BMXZLyBc.js | absent | sha256:1fdd1436bdb0e2ae233dbcc78bf3cb770687e5a94672402d3e04fab19fb4944d |
| internal/webauth/static/_app/immutable/chunks/BNxgvSfb.js | 1faca5926164026569b6b68620d14b8665b8f4c2 | sha256:47d5995ae28f698a8f3b0e003f17f7637ff89372fade26878bd7dede5d0f6690 |
| internal/webauth/static/_app/immutable/chunks/BamsIISw.js | ecf5b0e8a84c1f74127b147a58cb7e4ba512ee2e | sha256:18b06112466d8dbaf398184044e5670318382258a1c5cc661c8433664e3b7200 |
| internal/webauth/static/_app/immutable/chunks/BfcqGuLN.js | f37032d23cd535224c7481893b227cfff125777f | sha256:8ef64ed0ee01391a384e1d7670d765f9d825571d15df54e85c6c24b2fd522ac7 |
| internal/webauth/static/_app/immutable/chunks/BfyptTES.js | 8901446704ba94c99437339158a8f6ded12e823c | sha256:3d65214a0d9b08a7d0238aa7bfd49368541e0935d10eb82939e9b280c65ceb8f |
| internal/webauth/static/_app/immutable/chunks/BhJKxoCa.js | 8c9bb3310a4b2eb0711d364f7e1cb8fa0432e93b | sha256:710a280076e34899b56b73c2a38a467c58f880ccae3b06db6d4ac00e086e3514 |
| internal/webauth/static/_app/immutable/chunks/BqbZic_K.js | absent | sha256:4ac6e4f8ec8363933341767c04acc15f73f78dab94610434a7f81b0bb3ddec75 |
| internal/webauth/static/_app/immutable/chunks/C4FOhX9k.js | absent | sha256:4ca8bcce36c72c9f501f435acaa103aa0d47761a2dd1eda9d543a7a0d6046867 |
| internal/webauth/static/_app/immutable/chunks/C4RcYttr.js | 30a42787c04e26063fbd7626ff96bd479c80ffe2 | sha256:c0b61be351340015cc606d8b9ca4beb1ae774d23ed04eef6a732724f7dc21cc1 |
| internal/webauth/static/_app/immutable/chunks/CDGnxR55.js | absent | sha256:bd44623097f4b1de7b34ab1bc8e969e6670b53802289e6e93d83b5b52ec45378 |
| internal/webauth/static/_app/immutable/chunks/CDaj9Rnn.js | absent | sha256:456c2b4d8b50e81fb2dabce407c433c4de006f9bb606e6f7894e33e27c0c203e |
| internal/webauth/static/_app/immutable/chunks/CJqt0Yfa.js | 6ffdc62e96e22dc626375b312c003c9196d77c1e | sha256:5425b0e1f90553d1e61faac038eb1db558d3ae73d137ec154381a35bbc1ad615 |
| internal/webauth/static/_app/immutable/chunks/COqAEVZl.js | absent | sha256:035e34beb3dc1dccf9e1ee68eb9c2d59565f5e1fee34f391c80b4bda66173c65 |
| internal/webauth/static/_app/immutable/chunks/COzIvBOx.js | absent | sha256:4b10489b7b006e148072b92c56cef6956b3b9021e3ab0f8dcfdf4fd6bdb2daa3 |
| internal/webauth/static/_app/immutable/chunks/CQtaYDxD.js | 25edd13c21df1ec0f3773cacfbf2adbc8d6dbe52 | sha256:e09488759cfb8709aec68e5fd5684c131df3624082a65c1c610d700eadd99b31 |
| internal/webauth/static/_app/immutable/chunks/CRNhd3Gm.js | absent | sha256:f0e050edd86541b9f6f4388768805c205641c8e837b3b34aefc5affb186945f4 |
| internal/webauth/static/_app/immutable/chunks/CV2O3Lyp.js | absent | sha256:2675e749e87464953bbc748c5aa54de82aa8750e125320df8e6c58356a993bbe |
| internal/webauth/static/_app/immutable/chunks/Ca91mn74.js | absent | sha256:a4cb1f5cd626f2db284ccad2e6826c7ea7ef756c1d35a83c94742ff7c0edc6e5 |
| internal/webauth/static/_app/immutable/chunks/CjTRW2cv.js | absent | sha256:5e70a757e82e4992f44d4c31762d958d6b4df19be13bb1030906569bebb84247 |
| internal/webauth/static/_app/immutable/chunks/Cl6bb0Fh.js | 8e886addaab218d614a3b26de75e8b43b4ded8ec | sha256:d3ecb661c82b617f218e5cf27350a1ed5e89ddc658dc8b3cd8cf2bf60c163843 |
| internal/webauth/static/_app/immutable/chunks/CosdMQPG.js | 29a6b3f863f36e15e44b381fc7e6705abd2c37c8 | sha256:757111ec6056563dca75fc5d61b182192c5ec551720674d8bb75d28fc42265de |
| internal/webauth/static/_app/immutable/chunks/Cq3otYxc.js | cf5b9ff9f460c0be9e7eddf3c40687008e4961af | sha256:eef4d8e934a108af5cde8dcc228a54ebec883521bd6ed05b4599781389d3abd8 |
| internal/webauth/static/_app/immutable/chunks/CqBk8oAX.js | 539825949d0895cb679d9ae26decdddb962ebe19 | sha256:305ca7b2705ef964701ae710a9079ba141cd5c805bff55e677236a80ef2a8af6 |
| internal/webauth/static/_app/immutable/chunks/Cru5F6i5.js | b56c712dc30bf155b2ec90f9c66f2a097041f66d | sha256:66ccbef5a9490ab62a81f0274590e9511bbbbc0d7af112cab018b03b8ce1be75 |
| internal/webauth/static/_app/immutable/chunks/Cv1RosN_.js | absent | sha256:31f27465e686853fb196bc463cbcbfecbc711dc4e811f030d09027db19cf25cc |
| internal/webauth/static/_app/immutable/chunks/D0Pw9spK.js | absent | sha256:013b4e159d163f7c44d075dd4c05c5f3f7fca741687558ad3cee827919ec2ea3 |
| internal/webauth/static/_app/immutable/chunks/D1lk2ZA8.js | 6b32e8ac3b59d342302dc68c0a135ee9ac90301b | sha256:d70f01c6bcdbf5ab2fba08a467ceaebae04c844cf6d9c2abb5f8db01a6665a52 |
| internal/webauth/static/_app/immutable/chunks/D4nT6tpR.js | absent | sha256:84f886bc143d91359eb7527ebddec023bfafcd12860cc2c6679cc7099b6e0973 |
| internal/webauth/static/_app/immutable/chunks/D5u4bD3G.js | absent | sha256:ebccfa5643553ea45962c7f5051cf3dc223c2246441424cb73eb39cd5c409275 |
| internal/webauth/static/_app/immutable/chunks/D74Z_pWp.js | 1b904aef5356ae72236b9e5caca6c82f14caa817 | sha256:30bbc9f7c8d2d3ea137b3118d3a4fec84ebeabb19eae0d9e2cb86962569d8e02 |
| internal/webauth/static/_app/immutable/chunks/DC-8fA8m.js | 73daee0f99d28e3c3cbaede4ce81b49c7627b1df | sha256:f9c72c9ad0c7327029c0edb20cac67e6e216ef716bc898b9a321fafb9b02d7ff |
| internal/webauth/static/_app/immutable/chunks/DDLJVZSp.js | absent | sha256:c664e441b83492543ace325551082996223c35318c7a8056354915ee73b57556 |
| internal/webauth/static/_app/immutable/chunks/DHpssSQH.js | de6bd9c1cee261139452c426bad361d18f4b50ac | sha256:ecd6675bbbc0bd26915a37da44b37fd176593c8d12d3f6abecf8cbfcdda55065 |
| internal/webauth/static/_app/immutable/chunks/DLueD418.js | 74d43b9b2d753ad218c6cf89a686f6c3372871be | sha256:1eeca9275c9f69e0b51aa65d515cf7b2fcb33f09d34bcc955b1f4dbe214491cb |
| internal/webauth/static/_app/immutable/chunks/DM6iH4Hs.js | absent | sha256:d2586d827433f456ef692f3f0fbf698d27dbca561a6984e93f583522cf3206be |
| internal/webauth/static/_app/immutable/chunks/DUiWk7V1.js | 179aa1b38f63409e17e4e076d763f30a40197e5d | sha256:1cc86f1a0a5b3ea695c894e089ee80bc5cfbe82128ec6dade95736222b677341 |
| internal/webauth/static/_app/immutable/chunks/DVHts8zE.js | absent | sha256:17340e50fd01f6ed3c0e2cb8a9c9286619d66169a09025809e3fc7d8e7bc3cdc |
| internal/webauth/static/_app/immutable/chunks/D_hlDEKv.js | 635c6d22b2c758ebe3fb04fbdc6a391a59fe2bf6 | sha256:0a873b007ba7c3a21957dada099af9dd78f8daf6716a22e89c1ecb9f49ea639a |
| internal/webauth/static/_app/immutable/chunks/D_v-rUnr.js | a6bcb462fe357eb549ba3788afcebaabc54005a3 | sha256:02b51c13b041de80d3e6edf9f2e784e886ee3b81398cdf153c14e00506445beb |
| internal/webauth/static/_app/immutable/chunks/DrPMroCS.js | c3f6c13f5401acddf8197af50182b8e2ffa49091 | sha256:1153781948d2bb88e622afc152ef0b0746bd366cf9b8ad965abd632c296a418b |
| internal/webauth/static/_app/immutable/chunks/Ds4XlY1L.js | 001ad1505f796cdbc3d2b79c9ed7fb77e92eb49e | sha256:52977d5e320fcc70bf3a3741742db8106ef11fd226ed106ebef3d7856877e541 |
| internal/webauth/static/_app/immutable/chunks/Dy2mw8R6.js | e08d17b324914fc44ba5a7e62cf84353e6fa9181 | sha256:8fbe333c4bba5f7783db01b45488bb9ba27c86d95fa6c1aa8506f65a1662c7e4 |
| internal/webauth/static/_app/immutable/chunks/RbTOYph5.js | absent | sha256:afcec2914d8bae8a5dbc257c393ed2a2c995de8a82722d0e0b1e000c9f875904 |
| internal/webauth/static/_app/immutable/chunks/Wq9kDRKg.js | absent | sha256:cbdcc3216ff20e913eeee4d0acd5b4d7cfb634d22e41a45d6329946ae13c77e4 |
| internal/webauth/static/_app/immutable/chunks/fvwvF_hB.js | absent | sha256:988a4f979d0e104fd3c4206e0f9fefb0b12b8a39135048219f81f88a6ca0f17b |
| internal/webauth/static/_app/immutable/chunks/g0eUNoar.js | absent | sha256:2617fb6a00d74ab74914d97a9a63d2ad0eb274aa140776864d169ff15d22fe53 |
| internal/webauth/static/_app/immutable/chunks/jJuzPQWH.js | absent | sha256:9aff8e2888f7a860c56f98d22215c97efa86b1b4fb5d530480a8f90baa495ec0 |
| internal/webauth/static/_app/immutable/chunks/nH91fxkX.js | absent | sha256:ae84c9a372a8a9dc4a115eeaa92f831571204a8d502579b469c7e66249d3f74d |
| internal/webauth/static/_app/immutable/entry/app.OJb0nRn8.js | 47ad04209fe533dda20e29f0f19475e823639d29 | sha256:330f78f00b49b83e3f0b5c3b4a1569a06c4f5970e4edc46f3118d2225014ed0a |
| internal/webauth/static/_app/immutable/entry/app.jlotfk__.js | absent | sha256:54f261b77bbe26562c5276f66cecac7d80c04e514ec0532c1ee52d06511ed313 |
| internal/webauth/static/_app/immutable/nodes/0.CNPXOQ1B.js | absent | sha256:cdcea4528f9323d06db2d73dd597c979670dfe9618f016574f6a119baeb6f461 |
| internal/webauth/static/_app/immutable/nodes/0.ml-82SKt.js | 7cd7f341b8d6c9b8e5a876f59c4a5829635588d4 | sha256:e4a408bb3012b5758b709deefb8c95426d0775135e77a8c0013c40098e2f911b |
| internal/webauth/static/_app/immutable/nodes/2.CDTI_WGO.js | 5eb48fff0cab15037583786a1dcf7693b346533e | sha256:bdb45072b617f2e67425d34a6bbcb11d8dbc917cfc4fa7f05fcd129a821448c8 |
| internal/webauth/static/_app/immutable/nodes/2.DP8dh5dj.js | absent | sha256:7d8be3a5086f6ba3b432368a8cebc8a0905fbf2541b5eec8cf3efa94b619671e |
| internal/webauth/static/_app/immutable/nodes/3.CsumDPpZ.js | absent | sha256:4376f91e728ebc57fdf947d8be5a6eab884485c7f459ca34c0bb662401e2539c |
| internal/webauth/static/_app/immutable/nodes/3.k0PU8yXm.js | c5b82a7c0796e98d870ddb5543e9439165427527 | sha256:d0e00cf3a74b26e27c9308512ba54bbe6eee508c6d8c329cdec90af2240cf311 |
| internal/webauth/static/_app/immutable/nodes/4.B2hfo8x3.js | c53c18dd60e849a82551770f315ff55f65a4e6de | sha256:a27e1124b6f089a6f39fedc839f253009a1701cf9172dfed42c04e1096039fbd |
| internal/webauth/static/_app/immutable/nodes/4.B7MOZmQ0.js | absent | sha256:5566ba4af299e935b9f1c7b325e6fd2f7af5607bdf540fb6d950e85b7dfc5b5d |
| internal/webauth/static/_app/immutable/nodes/5.BCag8MKP.js | d6d18665ad6805252c59ff82a16c47c87df71966 | sha256:8b2225d2deb56f9b98a782f179559ce60bd5220c284d9bb11f631097ae08386f |
| internal/webauth/static/_app/immutable/nodes/5.ClKW-TGg.js | absent | sha256:3741ab5b7758094258ddca9bd402fd363c503f4a4ea0ab70cfbe442ffce8a168 |
| internal/webauth/static/_app/immutable/nodes/6.CEg8Aya7.js | absent | sha256:827d2b71c8034e10058772fcb2ecf4c11d905769c2604793f5626a057d815dc0 |
| internal/webauth/static/_app/immutable/nodes/6.CJL4nwy7.js | cf4811159df149adca4e6387e543ea98cf59fc52 | sha256:dfc613ec60891818ab601522b4f051911fe1d75ad52ee0b7d9fce6d584812c38 |
| internal/webauth/static/_app/immutable/nodes/7.Be2oSxJO.js | absent | sha256:09e75306d78d37880ffa9b8b12ca15eabd39f14a6a8219d44bf82aee2b388899 |
| internal/webauth/static/_app/immutable/nodes/7.Wyc8Zf7k.js | 2d8780d582e2301b726231f8e43a2c9dac6e23e3 | sha256:787d535b5ca0c92114abd28be2c258ab1ebd7e03db0d11e506bc005ae4890e90 |
| internal/webauth/static/index.html | ea9c2ac1b9698c8340bd2f900e49b5a0c8efc090 | sha256:ea5d77c199f4468d1b29d94f246e4fe14b455839fb7df895f2bde9428c69a523 |
| openspec/changes/scope-move/.openspec.yaml | 3f5a7d47a2c564542ae7d03b7488fb3f186bbef9 |  |
| openspec/changes/scope-move/clarify.md | a4db183279e59021a461de62ac7e3320334d85c2 |  |
| openspec/changes/scope-move/design.md | 57136fde297b1b68ca81ea69c7d70a0ffa1690b5 |  |
| openspec/changes/scope-move/explore.md | bb43bbc61912b19d927053ef404029ae0206df25 |  |
| openspec/changes/scope-move/proposal.md | 98f293b3891eb58809f09ac2fd4c91385907cefc |  |
| openspec/changes/scope-move/specs/collection-provisioning/spec.md | 229605a3d460d5e352d608fa1d04e1f18bc128ba |  |
| openspec/changes/scope-move/specs/scope-move/spec.md | dc7abceaabd08e12086f31af79c3a983b4600c15 |  |
| openspec/changes/scope-move/specs/session-primer/spec.md | 2c0d2983bca8b0f041d2e334ded95343d2c1bcec |  |
| openspec/changes/scope-move/tasks.md | sha256:66dcbcb702758595cd11f8081d3508541cc2f8e5339ff5e8701f52e6ec3d3e94 |  |
| openspec/review.json | absent |  |
| proto/engram/v1/engram.proto | 8399b6bfa5216129b0a94a086db9f5e54ca7f3c8 | sha256:4b5b247a2d5c23fd4e7252154baba498a7ac668daf1c306c147718a315fd98bb |
| skill/engram/skills/curating-memory/SKILL.md | 7d77c1fac17fbe67dec2a39dc20bc18ac6d9b2d5 | sha256:f3740c514ec70e848f61c2d775bf40832a31b78c8934cb9fa9dda5c146055d2b |
| ui/src/lib/gen/engram/v1/engram_pb.ts | efb618942edf33e0ce50356854cc299bb9fc0559 | sha256:c828f3c5d60cd62e852eae29c7cae500bb35c96faa88d9322378b55eac5b893d |

## Plan review (2026-12-21)

Verdict approve at head 97c24a6780caf3a8caee50f6c7368edcfae57521.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
