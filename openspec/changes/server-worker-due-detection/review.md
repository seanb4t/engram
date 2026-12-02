---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T19:17:43+00:00
head: 7321dccb6be3c3c180da9ee32eccacecfabadb1b
round: 3
next_id: 29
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
| R-14 | verify | blocker | in-change | ver-1.2: Task 7.1 is not done: the dev deployment check of the worker, the due stamp and the primer line is not recorded on #1078.; ver-5.1: Task 7.1 is not done: the dev deployment check of the worker and the due line is still open in tasks.md. | tasks.md > 7. Integration — "- [ ] 7.1 Enable the worker and turn `worker.due` on in a dev deployment." | ver-1.2: Enable the worker with worker.due on in a dev deployment, confirm due_noticed_kind within one interval and the due line of engram prime in another repository, record the result on #1078, then tick 7.1.; ver-5.1: Run the dev deployment check of task 7.1, record the result on #1078, and tick the box. |  | severity? should-fix 0.73 | unmet-requirement |
| R-15 | verify | blocker | in-change | I6 gives internal/server/due.go as its Enforced path, but that file only passes the action through to d.st.MarkDue. The key set of each action is chosen and written in Store.MarkDue in internal/store/due.go. | design.md > Invariants — "I6: `mark_due` writes only the keys of its action. Enforced: `internal/server/due.go`. Test: `TestModelDue`." | Change the Enforced path of I6 in design.md to `internal/store/due.go` (Store.MarkDue). |  | severity? should-fix 0.61 | wrong-behaviour |
| R-16 | verify | blocker | in-change | Task 7.1, the dev-deployment check of the due job and the primer line, is not done. | tasks.md > 7. Integration — "7.1 Enable the worker and turn `worker.due` on in a dev deployment." | Run the dev-deployment check of task 7.1, record the result on #1078, and tick the box. |  |  | unmet-requirement |
| R-17 | verify | blocker | in-change | I5 names internal/worker/due.go as its enforcement, but the check that keeps a repeat run from writing (must_not due_noticed_kind equal to the kind, in the scan filter and the write guard) lives in internal/store/due.go. worker/due.go only calls ScanDueUnnoticed and DueUnnoticedMatch, so a change to the store filter breaks I5 with no edit to the named path. | design.md > Invariants — "I5: A due job run after a run with no record change writes nothing. Enforced: `internal/worker/due.go`. Test: `TestModel" | Change the Enforced path of I5 in design.md to internal/store/due.go (ScanDueUnnoticed and DueUnnoticedMatch), or name both paths. TestModelDueJob already exists and passes. |  | severity? should-fix 0.81 | wrong-behaviour |
| R-18 | verify | blocker | in-change | fetchPrimeDue reads one page of 1000 due records across every scope, newest first, and only then drops the spine and overlay records. When the caller has 1000 or more unacknowledged due records in the spine and overlay scopes that are newer than those elsewhere, the page holds none of the other-scope records, Count stays 0 and the primer omits the due line although records are due in other scopes. The design's Not covered lists only more than 1000 due records in other scopes, not this case. | cmd/engram/prime.go:315 — "resp, err := client.ListDue(ctx, connect.NewRequest(&engramv1.ListDueRequest{Limit: primeDueLimit}))" | When the page is full, follow next_page_token until a page is short or other-scope records are found (with a bound), or record this edge in Not covered of design.md and say in the primer that the count is unknown when a full page holds no other-scope record. |  | severity? should-fix 0.76 | wrong-behaviour |
| R-24 | verify | blocker | in-change | the requirement 'The owner verbs change only their own keys' is PARTIAL: 'Done survives an update' holds and its test asserts it. The code of 'Acknowledge keeps the content' is right: a partial SetPayload of the two ack keys. But its only tests, TestDueTools and TestModelDue, compare a subset of the payload where the THEN names every payload key (ver-1). | review > requirement — "The owner verbs change only their own keys" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-25 | verify | blocker | in-change | the requirement 'Primer output format' is PARTIAL: Scenario 'JSON on request' has the THEN clause 'the document holds the overlay scope and its source, for a clone that has one'. The code renders s.overlay, but the only JSON test runs in a primary checkout and asserts overlay is null; no test runs --output json in a linked worktree. Add a subtest that does and asserts overlay {scope: <spine>:ws:feat, source: linked_worktree}. The other three scenarios are covered. | review > requirement — "Primer output format" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-26 | verify | blocker | in-change | the requirement 'The server role runs no job' is PARTIAL: The behaviour holds at head (only cmd/engram/worker.go imports internal/worker), but the only test is a static scan of cmd/engram that a job wired through internal/server would pass (ver-2). | review > requirement — "The server role runs no job" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-27 | verify | blocker | in-change | the requirement 'A failed run does not stop the worker' is PARTIAL: The code logs, counts and reschedules, but the scenario test has no due record, so 'the next run stamps the due records' is not asserted, and no test asserts the error outcome (ver-3). | review > requirement — "A failed run does not stop the worker" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-28 | verify | blocker | in-change | the requirement 'Bad due settings stop the start' is PARTIAL: Worker scenarios hold and are tested end to end, but 'Lead above the ceiling' names engram serve exiting 2 and its only test checks Config.Validate, not the serve exit code (ver-4). | review > requirement — "Bad due settings stop the start" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-19 | verify | should-fix | in-change | The catalog row of `due snooze` says idempotent: true, but `engram due snooze <id> --for 2h` computes until from the clock, so a repeat of the same invocation moves not_before again. The requirement asks for a blast radius that holds for every invocation, and lists only `due ack` and `due done` of the due verbs as idempotent. | specs/cli-memory-verbs/spec.md > Requirement: Every new verb is catalogued with its blast radius — "`engram catalog` SHALL list each verb in this capability with a blast radius that holds for" | Set Idempotent to false on the `due snooze` row of internal/surfaces/toolclass.go, fix its comment, regenerate the surfaces and testdata/catalog.golden, and add a `due snooze` subtest to TestCatalogDueRows that asserts idempotent false. |  |  | wrong-behaviour |
| R-20 | verify | should-fix | in-change | The scenario 'Acknowledge keeps the content' says every payload key except due_ack_kind and due_ack_at stays the same. The test compares only the subset of keys in equalMemories: no category, source, created_at, short_id, actor, schema_version, access_count or last_accessed_at. If acknowledge went through Store.Update, the whole-payload write would bump access_count and last_accessed_at, and this test would still pass. TestModelDue checks an even smaller subset. | internal/server/due_test.go:350 — "if !equalMemories(before, after) {" | In 'Acknowledge keeps the content', read the raw payload map with GetPoints before and after the call. Delete due_ack_kind and due_ack_at from the after map, and compare the two maps whole. |  |  | false-test |
| R-21 | verify | should-fix | in-change | TestServeRunsNoJob only parses the files of cmd/engram. A job wired into serve through internal/server (where the serve background pools live, reached by server.Register) passes it, so the test cannot fail for the scenario's reason in that case. Behaviour at head holds: only cmd/engram/worker.go imports internal/worker. | cmd/engram/worker_serve_test.go:23 — "files, err := filepath.Glob("*.go")" | Widen the check to every non-test Go package of the module: only cmd/engram/worker.go may import internal/worker, and only internal/worker may call Store.SetServerFields and Store.ScanDueUnnoticed. Or run serve against a fake store past one interval and assert no stamp. |  |  | false-test |
| R-22 | verify | should-fix | in-change | The test of 'The store is down for one run' uses a countingStore with no backend and no records, so it never checks that the next run stamps the due records. It passes nil metrics, so no test asserts the run is counted with the outcome error, which the requirement names. | internal/worker/worker_test.go:194 — "fake := &countingStore{}" | Back the countingStore with a real store holding a due record, assert it carries due_noticed_kind after the second run, and pass WorkerMetrics on a manual reader to assert one run with outcome error and one with ok. |  |  | false-test |
| R-23 | verify | should-fix | in-change | The scenario 'Lead above the ceiling' is about engram serve exiting 2, but its only test calls Config.Validate in internal/config and checks the message. No test runs engram serve with ENGRAM_DUE_EXPIRY_LEAD=721h or asserts exit 2. The code path holds at head (Validate in buildDepsFromEnv, classifyOperatorErrConstruction maps it to usage). | internal/config/worker_test.go:40 — "wantRefused(t, c, "ENGRAM_DUE_EXPIRY_LEAD")" | Add a case to TestServeFlagsExit, or a sibling test, that runs engram serve with ENGRAM_DUE_EXPIRY_LEAD=721h and asserts exitUsage and the key in the error. |  |  | false-test |

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 47c2397954ec7b66e89ec50be01dd5164a87b2aa | 976e418e92c46d4ba4a29f6dfcb533a47ecc9731173f75ebea539f99135d0d38 | 76e054f6e22e | changes-requested | 13 | 0 | 0 | 0 |  |
| 2 | plan | check | 928fc19a98570a4d128e9ab30c90b1e1a2d68562 | 0d819b2c041af3c8da920af4d20b3a3c050639dbad4eaa9db8b3fc20d99439f1 | 4204173a88d8 | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 7321dccb6be3c3c180da9ee32eccacecfabadb1b | ecf914f533a7bc18764e57122d4fc23de9ac2b6914755b8b30c12c74dea482e2 | 4204173a88d8 | changes-requested | 15 | 0 | 0 | 13 |  |

## Judge

judge: 20 questions, 0.001 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Due records are listed across the caller's scopes | MET | cmd/engram/client_due.go:46 — "resp, err := client.ListDue(ctx, connect.NewRequest(&engramv1.ListDueRequest{"; cmd/engram/client_due.go:68 — "_, err := fmt.Fprintln(w, "no record is due")"; cmd/engram/client_due.go:72 — "if _, err := fmt.Fprint(tw, "SHORT_ID\\tSCOPE\\tDUE_KIND\\tDUE_AT\\tSUMMARY\\n"); err != nil {"; cmd/engram/client_due_test.go:56 — "for _, want := range []string{"AAAAAAAAAA", "repo:a", "revealed", "BBBBBBBBBB", "repo:b", "expired", "2026-12-01T10:00:0"; cmd/engram/client_due_test.go:91 — "assertEnvelopePassthrough(t, err, envelope)"; cmd/engram/client_due_test.go:103 — "if strings.TrimSpace(stdout) != "no record is due" {" |  | 3 |
| Due records are acknowledged, snoozed and marked done by id | MET | cmd/engram/client_due.go:102 — "resp, err := client.MarkDue(ctx, connect.NewRequest(&engramv1.MarkDueRequest{Ids: ids, Action: action, Until: until}))"; cmd/engram/client_due.go:137 — "return "", usageErrorf("--until and --for are mutually exclusive: give exactly one")"; cmd/engram/client_due.go:139 — "return "", usageErrorf("snooze needs exactly one of --until or --for")"; cmd/engram/client_due_test.go:120 — "if i1 < 0 \|\| i2 < i1 \|\| strings.Count(stdout, "acknowledged") != 2 {"; cmd/engram/client_due_test.go:140 — "if got.GetAction() != "snooze" \|\| got.GetUntil() != "2026-12-02T14:00:00Z" {"; cmd/engram/client_due_test.go:177 — "if svc.writeCalls["MarkDue"] != 0 {"; cmd/engram/client_due_test.go:191 — "if got.GetAction() != "done" \|\| !strings.Contains(stdout, "not_found") {" |  | 3 |
| Every new verb is catalogued with its blast radius | MET | internal/surfaces/toolclass.go:230 — "MCPTool: "", CLICommand: "due done","; internal/surfaces/toolclass.go:133 — "MCPTool: "list_due", CLICommand: "due","; cmd/engram/catalog_test.go:871 — "if b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| b.OpenWorld {"; cmd/engram/catalog_test.go:875 — "if f.Name == "apply" {"; cmd/engram/catalog_test.go:855 — "if !b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| !b.OpenWorld {"; cmd/engram/golden_test.go:356 — "checkGolden(t, filepath.Join("testdata", "catalog.golden"), buildCatalogGoldenContent)" |  | 3 |
| A windowed record becomes due in one of three kinds | MET | internal/store/due.go:64 — "func DueKindOf(notBefore, notAfter *time.Time, now time.Time, lead time.Duration) (kind DueKind, ok bool) {"; internal/store/due.go:104 — "func dueWindowCondition(k DueKind, now time.Time, lead time.Duration) *qdrant.Condition {"; internal/store/due_test.go:110 — "if want := wantDue && k == wantKind; (cnt == 1) != want {"; internal/store/due_test.go:269 — "if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {" |  | 3 |
| Only the owner sees a due record | MET | internal/store/due.go:222 — "must = append(must, s.ownerOnlyCondition(ctx, subj))"; internal/store/due_test.go:310 — "if !slices.Contains(got, mine) \|\| slices.Contains(got, other) \|\| slices.Contains(got, private) {"; internal/store/due_test.go:295 — "wantDueIDs(t, f.list(Authenticated(f.owner+"-b"), "", DueListOptions{}))" |  | 3 |
| The due read follows each derived state | MET | internal/store/due.go:153 — "return append(softHideConditions(), qdrant.NewIsEmpty(dueDoneAtKey))"; internal/store/due_test.go:322 — "wantDueIDs(t, f.list(me(f), "", DueListOptions{}))"; internal/store/due_test.go:339 — "if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {" |  | 3 |
| The due read spans the caller's scopes | MET | internal/store/due.go:226 — "must = append(must, qdrant.NewMatch("tags", t))"; internal/store/due.go:241 — "mems, next, exhausted, err := s.collectOrderedPages(ctx, f, s.summaryView(), qdrant.Direction_Desc, from, limit)"; internal/store/due_test.go:389 — "wantDueIDs(t, append(first, second...), want...)"; internal/store/due_test.go:361 — "wantDueIDs(t, f.list(me(f), "repo:a", DueListOptions{}), a)" |  | 3 |
| Invalid due reads are rejected | MET | internal/server/due.go:60 — "return coreDueResult{}, argErrf(classMalformed, HintEnum, "kind", "kind must be one of revealed\|expiring\|expired")"; internal/server/due.go:66 — "return coreDueResult{}, argErrf(classMalformed, HintFormat, "cursor", "cursor must be a next_cursor from a prior call")"; internal/server/due_test.go:155 — "assertEnvelope(t, err, []string{"limit"}, HintOutOfRange)"; internal/server/due_test.go:165 — "assertEnvelope(t, err, []string{"cursor"}, HintFormat)" |  | 3 |
| Acknowledge hides a due record until its kind changes | MET | internal/store/due.go:136 — "f.MustNot = []*qdrant.Condition{qdrant.NewMatch(markKey, string(k))}"; internal/store/due.go:253 — "it := DueItem{Memory: m, Kind: k, DueAt: DueAt(m, k), Acknowledged: m.DueAckKind == string(k)}"; internal/server/due_test.go:182 — "if !ok \|\| !r.Acknowledged {"; internal/server/due_test.go:192 — "if !ok \|\| r.DueKind != "expiring" \|\| r.Acknowledged {" |  | 3 |
| Snooze moves the reveal time | MET | internal/store/due.go:368 — "if cur.NotAfter != nil && until.Unix() >= cur.NotAfter.Unix() {"; internal/store/due.go:376 — "Keys:           []string{dueAckKindKey, dueAckAtKey, dueNoticedKindKey, dueNoticedAtKey},"; internal/server/due_test.go:217 — "if !ok \|\| r.DueKind != "revealed" \|\| r.Acknowledged {"; internal/server/due_test.go:235 — "wantOutcomes(t, e.mark("snooze", dueRFC(*m.NotAfter), m.ID), "after_expiry")" |  | 3 |
| Done ends the due state | MET | internal/store/due.go:363 — "return DueOutcomeDone, s.setPayloadByID(ctx, id, map[string]any{dueDoneAtKey: now.Unix()})"; internal/server/due_test.go:268 — "if err != nil \|\| got.DueDoneAt == nil {"; internal/server/due_test.go:284 — "if !slices.ContainsFunc(res.Memories, func(r store.Memory) bool { return r.ID == m.ID }) {" |  | 3 |
| mark_due reports one outcome per id | MET | internal/server/due.go:133 — "out = append(out, archiveResult{Requested: token, Outcome: string(store.DueOutcomeNotFound)})"; internal/server/due_test.go:296 — "wantOutcomes(t, rs, "acknowledged", "not_due", "not_found")"; internal/server/due_test.go:318 — "if rs[0].ID != "" \|\| rs[0].Requested != m.ShortID {" |  | 3 |
| The owner verbs change only their own keys | PARTIAL | internal/store/due.go:352 — "return DueOutcomeAcknowledged, s.setPayloadByID(ctx, id, map[string]any{"; internal/store/store.go:2481 — "cur.DueAckKind, cur.DueAckAt, cur.DueDoneAt = fresh.DueAckKind, fresh.DueAckAt, fresh.DueDoneAt"; internal/server/due_test.go:336 — "if after := e.get(m.ID).DueDoneAt; after == nil \|\| !after.Equal(*before) {"; internal/server/due_test.go:401 — "return a.Content == b.Content && a.Summary == b.Summary && slices.Equal(a.Tags, b.Tags) &&" | 'Done survives an update' holds and its test asserts it. The code of 'Acknowledge keeps the content' is right: a partial SetPayload of the two ack keys. But its only tests, TestDueTools and TestModelDue, compare a subset of the payload where the THEN names every payload key (ver-1). | 3 |
| Invalid mark_due calls are rejected | MET | internal/server/due.go:88 — "if err := validateArchiveIDs(a.IDs); err != nil {"; internal/server/due.go:113 — "if err := rejectNotFuture("until", until, now); err != nil {"; internal/server/due.go:124 — "action, until, err := parseMarkDueArgs(a, d.clock())"; internal/server/due_test.go:391 — "assertEnvelope(t, err, []string{tc.field}, tc.hint)"; internal/server/due_test.go:392 — "if after := e.get(m.ID); !equalMemories(before, after) {" |  | 3 |
| The due job notices each due record once per kind | MET | internal/worker/due.go:31 — "if err := st.SetServerFields(rctx, c.ID, store.DueUnnoticedMatch(c.Kind, at, lead), fields); err != nil {"; internal/store/due.go:436 — "f := &qdrant.Filter{Must: append(dueBaseConditions(), dueAnyCondition(DueKinds, now, lead, dueNoticedKindKey))}"; internal/store/due.go:153 — "return append(softHideConditions(), qdrant.NewIsEmpty(dueDoneAtKey))"; internal/worker/due_test.go:144 — "if got := second.stamps.Load(); got != 0 {"; internal/worker/due_test.go:158 — "if got := e.get(id).DueNoticedKind; got != string(store.DueExpiring) {"; internal/worker/due_test.go:172 — "if m.DueNoticedKind != string(store.DueExpiring) \|\| m.DueAckKind != string(store.DueExpiring) {"; internal/worker/model_test.go:157 — "if got := repeat.stamps.Load(); got != 0 {" |  | 3 |
| The Connect lane matches the MCP lane | MET | internal/server/connectapi.go:683 — "res, err := a.d.listDue(ctx, c, listDueRequestToArgs(req.Msg))"; internal/server/connectapi.go:695 — "rs, err := a.d.markDue(ctx, c, markDueArgs{IDs: req.Msg.GetIds(), Action: req.Msg.GetAction(), Until: req.Msg.GetUntil()"; internal/server/connectcsrf.go:47 — "engramv1connect.EngramServiceMarkDueProcedure: true,"; internal/server/due_connect_test.go:43 — "if len(mcpRows) != 3 \|\| !slices.Equal(mcpRows, connRows) {"; internal/server/due_connect_test.go:60 — "if connect.CodeOf(err) != connect.CodePermissionDenied {" |  | 3 |
| The primer counts due records in other scopes | MET | cmd/engram/prime.go:326 — "if sc == s.spine.Scope \|\| (s.overlay != nil && sc == s.overlay.Scope) {"; cmd/engram/prime.go:354 — "where += fmt.Sprintf(", and %d more scopes", rest)"; cmd/engram/prime_test.go:634 — "wantInOrder(t, out, dueLine+" 3 due records in repo:b, repo:c. List them with: engram due\\n")"; cmd/engram/prime_test.go:668 — "wantInOrder(t, out, dueLine+" 5 due records in repo:a, repo:b, repo:c, and 2 more scopes. List them with: engram due\\n")" |  | 3 |
| Prime emits a session primer | MET | cmd/engram/prime.go:404 — "writePrimeDue(&b, r.due)"; cmd/engram/prime.go:406 — "fmt.Fprintf(&b, "\\nMachine-readable command catalog: %s\\n", primeCatalogCommand())"; cmd/engram/prime_test.go:687 — "wantInOrder(t, out, "## Repo-wide memories", dueLine, "Machine-readable command catalog:")"; cmd/engram/prime_test.go:169 — "wantInOrder(t, out," |  | 3 |
| Primer output format | PARTIAL | cmd/engram/prime.go:446 — "Overlay:        s.overlay,"; cmd/engram/prime.go:448 — "Due:            r.due,"; cmd/engram/prime_test.go:704 — "if doc.Due.Count != 2 \|\| !slices.Equal(doc.Due.Scopes, []string{"repo:b"}) {"; cmd/engram/prime_test.go:511 — "if doc.Overlay != nil \|\| doc.Memories.Overlay == nil \|\| len(doc.Memories.Overlay) != 0 {" | Scenario 'JSON on request' has the THEN clause 'the document holds the overlay scope and its source, for a clone that has one'. The code renders s.overlay, but the only JSON test runs in a primary checkout and asserts overlay is null; no test runs --output json in a linked worktree. Add a subtest that does and asserts overlay {scope: <spine>:ws:feat, source: linked_worktree}. The other three scenarios are covered. | 3 |
| Prime failures | MET | cmd/engram/prime.go:316 — "if connect.CodeOf(err) == connect.CodeUnimplemented {"; cmd/engram/prime.go:290 — "if err := cmp.Or(rulesErr, spineErr, overlayErr, dueErr); err != nil {"; cmd/engram/prime_test.go:714 — "if strings.Contains(out, dueLine) \|\| !strings.Contains(out, "## Repo-wide memories") {"; cmd/engram/prime_test.go:556 — "wantExit(t, err, c.want)" |  | 3 |
| The worker runs only the jobs that the operator enables | MET | cmd/engram/worker.go:81 — "if err := cfg.ValidateWorker(); err != nil {"; internal/config/worker.go:84 — "return nil, fmt.Errorf("ENGRAM_WORKER_JOBS: no job is enabled; set it to a comma list of %s", strings.Join(workerJobs, ""; cmd/engram/worker_test.go:251 — "wantUsage(t, err, "ENGRAM_WORKER_JOBS", "revalidate")"; cmd/engram/worker_test.go:243 — "if h.storeCalls.Load() != 0 {" |  | 3 |
| A named job runs only while its flag is on | MET | internal/worker/worker.go:160 — "if !opts.Flags.Bool(ctx, j.Flag, flags.ServerContext()) {"; internal/worker/worker.go:161 — "opts.Metrics.Run(ctx, j.Name, OutcomeDisabled, 0)"; internal/worker/due_test.go:262 — "if got := runOutcomes(t, reader); got[OutcomeDisabled] < 3 \|\| len(got) != 1 {"; internal/worker/due_test.go:291 — "if got := fake.scans.Load(); got != 1 {"; cmd/engram/worker_test.go:312 — "if got := httpStatus(t, http.MethodGet, base+"/livez"); got != http.StatusOK {" |  | 3 |
| The server role runs no job | PARTIAL | cmd/engram/worker.go:25 — ""github.com/seanb4t/engram/internal/worker""; cmd/engram/worker_serve_test.go:23 — "files, err := filepath.Glob("*.go")" | The behaviour holds at head (only cmd/engram/worker.go imports internal/worker), but the only test is a static scan of cmd/engram that a job wired through internal/server would pass (ver-2). | 3 |
| A job writes only server-owned fields | MET | internal/worker/jobstore.go:61 — "if !l.allowed(k) {"; internal/store/due.go:472 — "PointsSelector: qdrant.NewPointsSelectorFilter(&qdrant.Filter{Must: []*qdrant.Condition{"; internal/worker/model_test.go:164 — "if !reflect.DeepEqual(a, b) {"; internal/worker/model_test.go:168 — "if got := m.count(t); got != n {"; internal/worker/due_test.go:224 — "if m.ArchivedAt != nil \|\| m.SupersededBy != nil {"; internal/worker/worker_test.go:232 — "if !slices.Equal(got, want) {" |  | 3 |
| A job run never overlaps itself | MET | internal/worker/worker.go:103 — "gocron.WithSingletonMode(gocron.LimitModeReschedule),"; internal/worker/worker_test.go:181 — "if got := runs.Load(); got != 1 {"; internal/worker/worker_test.go:187 — "if got := most.Load(); got != 1 {" |  | 3 |
| A failed run does not stop the worker | PARTIAL | internal/worker/worker.go:169 — "opts.Metrics.Run(ctx, j.Name, OutcomeError, seconds)"; internal/worker/worker_test.go:194 — "fake := &countingStore{}" | The code logs, counts and reschedules, but the scenario test has no due record, so 'the next run stamps the due records' is not asserted, and no test asserts the error outcome (ver-3). | 3 |
| The worker runs once on request | MET | cmd/engram/worker.go:138 — "if err := worker.RunOnce(cmd.Context(), jobs, opts); err != nil {"; cmd/engram/worker_test.go:264 — "if got := h.fake.stamps[c.ID][store.DueNoticedKindKey]; got != string(c.Kind) {"; cmd/engram/worker_test.go:274 — "if got := exitCodeFromError(err); got != exitUnavailable {" |  | 3 |
| The worker answers health probes | MET | cmd/engram/worker.go:212 — "if h.ok.Load() {"; cmd/engram/worker.go:220 — "http.NotFound(w, r)"; cmd/engram/worker_test.go:293 — "if got := httpStatus(t, http.MethodGet, base+"/readyz"); got != http.StatusServiceUnavailable {"; cmd/engram/worker_test.go:304 — "if got := httpStatus(t, http.MethodPost, base+"/mcp"); got != http.StatusNotFound {" |  | 3 |
| The worker stops cleanly | MET | internal/worker/worker.go:135 — "w.opts.Logger.Warn("worker job did not stop within the wait", "job", name, "timeout", w.opts.StopTimeout)"; internal/store/due.go:438 — "if err := ctx.Err(); err != nil {"; cmd/engram/worker_test.go:332 — "if got := h.fake.scans.Load(); got != 1 {"; cmd/engram/worker_test.go:350 — "if out := h.logs.String(); !strings.Contains(out, "job=due") \|\| !strings.Contains(out, "timeout=10ms") {" |  | 3 |
| Bad due settings stop the start | PARTIAL | internal/config/validate.go:458 — "errs = append(errs, c.validateDue()...)"; cmd/engram/worker_test.go:367 — "wantUsage(t, err, "ENGRAM_DUE_INTERVAL")"; internal/config/worker_test.go:40 — "wantRefused(t, c, "ENGRAM_DUE_EXPIRY_LEAD")" | Worker scenarios hold and are tested end to end, but 'Lead above the ceiling' names engram serve exiting 2 and its only test checks Config.Validate, not the serve exit code (ver-4). | 3 |
| The chart runs the worker only on request | MET | charts/engram/templates/worker.yaml:1 — "{{- if .Values.memory.worker.enabled }}"; charts/engram/templates/worker.yaml:15 — "replicas: 1"; Taskfile.yaml:570 — "if helm template charts/engram \| grep -q 'name: memory-mcp-worker'; then"; Taskfile.yaml:579 — "for WANT in 'kind: Deployment' 'name: memory-mcp-worker' 'replicas: 1' 'type: Recreate' 'command: ["/engram"]' 'args: ["" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Every scope by default | cmd/engram/client_due_test.go: TestClientDue/Every scope by default | covered | pass | 3 |
| Unknown kind | cmd/engram/client_due_test.go: TestClientDue/Unknown kind | covered | pass | 3 |
| Nothing is due | cmd/engram/client_due_test.go: TestClientDue/Nothing is due | covered | pass | 3 |
| Acknowledge two records | cmd/engram/client_due_test.go: TestClientDue/Acknowledge two records | covered | pass | 3 |
| Snooze for a duration | cmd/engram/client_due_test.go: TestClientDue/Snooze for a duration | covered | pass | 3 |
| Snooze with both time flags | cmd/engram/client_due_test.go: TestClientDue/Snooze with both time flags | covered | pass | 3 |
| Snooze with no time flag | cmd/engram/client_due_test.go: TestClientDue/Snooze with no time flag | covered | pass | 3 |
| Done for a record of another caller | cmd/engram/client_due_test.go: TestClientDue/Done for a record of another caller | covered | pass | 3 |
| Read verb row | cmd/engram/golden_test.go: TestCatalogGolden | covered | pass | 3 |
| Delete row | cmd/engram/golden_test.go: TestCatalogGolden | covered | pass | 3 |
| Fetch row | cmd/engram/catalog_test.go: TestCatalogFetchRow/Fetch row | covered | pass | 3 |
| Due done row | cmd/engram/catalog_test.go: TestCatalogDueRows/Due done row | covered | pass | 3 |
| A reminder comes due | internal/store/due_test.go: TestListDue/A reminder comes due | covered | pass | 3 |
| A handoff nears its expiry | internal/store/due_test.go: TestListDue/A handoff nears its expiry | covered | pass | 3 |
| A handoff passed its expiry | internal/store/due_test.go: TestListDue/A handoff passed its expiry | covered | pass | 3 |
| The lead boundary is inclusive | internal/store/due_test.go: TestListDue/The lead boundary is inclusive | covered | pass | 3 |
| The expiry instant is expired | internal/store/due_test.go: TestListDue/The expiry instant is expired | covered | pass | 3 |
| The reveal instant is revealed | internal/store/due_test.go: TestListDue/The reveal instant is revealed | covered | pass | 3 |
| A pending record is not due | internal/store/due_test.go: TestListDue/A pending record is not due | covered | pass | 3 |
| A record with no window is never due | internal/store/due_test.go: TestListDue/A record with no window is never due | covered | pass | 3 |
| Another caller's shared record | internal/store/due_test.go: TestListDue/Another caller's shared record | covered | pass | 3 |
| An anonymous caller | internal/store/due_test.go: TestListDue/An anonymous caller | covered | pass | 3 |
| Another caller's private record | internal/store/due_test.go: TestListDue/Another caller's private record | covered | pass | 3 |
| Archived record | internal/store/due_test.go: TestListDue/Archived record | covered | pass | 3 |
| Superseded record | internal/store/due_test.go: TestListDue/Superseded record | covered | pass | 3 |
| Expired record | internal/store/due_test.go: TestListDue/Expired record | covered | pass | 3 |
| Due records in two scopes | internal/store/due_test.go: TestListDue/Due records in two scopes | covered | pass | 3 |
| One scope | internal/store/due_test.go: TestListDue/One scope | covered | pass | 3 |
| Handoffs only | internal/store/due_test.go: TestListDue/Handoffs only | covered | pass | 3 |
| Paging | internal/store/due_test.go: TestListDue/Paging | covered | pass | 3 |
| Noticed time | internal/store/due_test.go: TestListDue/Noticed time | covered | pass | 3 |
| Limit above the maximum | internal/server/due_test.go: TestDueTools/Limit above the maximum | covered | pass | 3 |
| Unknown kind | internal/server/due_test.go: TestDueTools/Unknown kind | covered | pass | 3 |
| Malformed cursor | internal/server/due_test.go: TestDueTools/Malformed cursor | covered | pass | 3 |
| Acknowledged reminder | internal/server/due_test.go: TestDueTools/Acknowledged reminder | covered | pass | 3 |
| Acknowledged record on request | internal/server/due_test.go: TestDueTools/Acknowledged record on request | covered | pass | 3 |
| A new kind shows the record again | internal/server/due_test.go: TestDueTools/A new kind shows the record again | covered | pass | 3 |
| Snooze a reminder for one day | internal/server/due_test.go: TestDueTools/Snooze a reminder for one day | covered | pass | 3 |
| Snooze an expiring handoff | internal/server/due_test.go: TestDueTools/Snooze an expiring handoff | covered | pass | 3 |
| Snooze up to the expiry | internal/server/due_test.go: TestDueTools/Snooze up to the expiry | covered | pass | 3 |
| Snooze past the expiry | internal/server/due_test.go: TestDueTools/Snooze past the expiry | covered | pass | 3 |
| Snooze an expired record | internal/server/due_test.go: TestDueTools/Snooze an expired record | covered | pass | 3 |
| Done handoff | internal/server/due_test.go: TestDueTools/Done handoff | covered | pass | 3 |
| Done before the reveal | internal/server/due_test.go: TestDueTools/Done before the reveal | covered | pass | 3 |
| Mixed batch | internal/server/due_test.go: TestDueTools/Mixed batch | covered | pass | 3 |
| Acknowledge twice | internal/server/due_test.go: TestDueTools/Acknowledge twice | covered | pass | 3 |
| Done twice | internal/server/due_test.go: TestDueTools/Done twice | covered | pass | 3 |
| A record of another caller does not leak its id | internal/server/due_test.go: TestDueTools/A record of another caller does not leak its id | covered | pass | 3 |
| Done survives an update | internal/server/due_test.go: TestDueTools/Done survives an update | covered | pass | 3 |
| Acknowledge keeps the content | internal/server/due_test.go: TestDueTools/Acknowledge keeps the content | partial | pass | 3 |
| No ids | internal/server/due_test.go: TestDueTools/No ids | covered | pass | 3 |
| Too many ids | internal/server/due_test.go: TestDueTools/Too many ids | covered | pass | 3 |
| Unknown action | internal/server/due_test.go: TestDueTools/Unknown action | covered | pass | 3 |
| Snooze without a time | internal/server/due_test.go: TestDueTools/Snooze without a time | covered | pass | 3 |
| A time on another action | internal/server/due_test.go: TestDueTools/A time on another action | covered | pass | 3 |
| A malformed time | internal/server/due_test.go: TestDueTools/A malformed time | covered | pass | 3 |
| A time equal to now | internal/server/due_test.go: TestDueTools/A time equal to now | covered | pass | 3 |
| A time in the past | internal/server/due_test.go: TestDueTools/A time in the past | covered | pass | 3 |
| Noticed within one interval | internal/worker/due_test.go: TestDueJob/Noticed within one interval | covered | pass | 3 |
| A second run writes nothing | internal/worker/due_test.go: TestDueJob/A second run writes nothing; internal/worker/model_test.go: TestModelDueJob | covered | pass | 3 |
| A new kind is noticed | internal/worker/due_test.go: TestDueJob/A new kind is noticed | covered | pass | 3 |
| An acknowledged record is still noticed | internal/worker/due_test.go: TestDueJob/An acknowledged record is still noticed | covered | pass | 3 |
| Same due records on both lanes | internal/server/due_connect_test.go: TestDueConnectParity/Same due records on both lanes | covered | pass | 3 |
| Cookie write without the CSRF token | internal/server/due_connect_test.go: TestDueConnectParity/Cookie write without the CSRF token | covered | pass | 3 |
| Due records elsewhere | cmd/engram/prime_test.go: TestPrimeDue/Due records elsewhere | covered | pass | 3 |
| Due records only in the spine scope | cmd/engram/prime_test.go: TestPrimeDue/Due records only in the spine scope | covered | pass | 3 |
| Acknowledged records do not count | cmd/engram/prime_test.go: TestPrimeDue/Acknowledged records do not count | covered | pass | 3 |
| Many scopes | cmd/engram/prime_test.go: TestPrimeDue/Many scopes | covered | pass | 3 |
| Primer in a repository with rules and memories | cmd/engram/prime_test.go: TestPrimeOrderAndOriginSource | covered | pass | 3 |
| Prime never waits for input | cmd/engram/prime_test.go: TestPrimeStdinNeverRead | covered | pass | 3 |
| The due line comes before the catalog line | cmd/engram/prime_test.go: TestPrimeDue/The due line comes before the catalog line | covered | pass | 3 |
| Piped output stays text | cmd/engram/prime_test.go: TestPrimeOutputFormats/piped output stays text | covered | pass | 3 |
| JSON on request | cmd/engram/prime_test.go: TestPrimeOutputFormats/json on request | partial | pass | 3 |
| Unknown format | cmd/engram/prime_test.go: TestPrimeRejections/unknown output format | covered | pass | 3 |
| JSON carries the due count | cmd/engram/prime_test.go: TestPrimeDue/JSON carries the due count | covered | pass | 3 |
| No credential for a server that requires one | cmd/engram/prime_test.go: TestPrimeFailures/authentication | covered | pass | 3 |
| Server unreachable | cmd/engram/prime_test.go: TestPrimeFailures/unavailable | covered | pass | 3 |
| Deadline exceeded | cmd/engram/prime_test.go: TestPrimeFailures/deadline | covered | pass | 3 |
| No server configured | cmd/engram/prime_test.go: TestPrimeFailures/no server configured | covered | pass | 3 |
| An older server without the due read | cmd/engram/prime_test.go: TestPrimeDue/An older server without the due read | covered | pass | 3 |
| The due job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/The due job is enabled | covered | pass | 3 |
| No job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/No job is enabled | covered | pass | 3 |
| An unknown job name | cmd/engram/worker_test.go: TestWorkerCommand/An unknown job name | covered | pass | 3 |
| The flag is off by default | internal/worker/due_test.go: TestWorkerDueFlag/The flag is off by default; cmd/engram/worker_test.go: TestWorkerCommand/The flag is off by default | covered | pass | 3 |
| The flag turns off while the worker runs | internal/worker/due_test.go: TestWorkerDueFlag/The flag turns off while the worker runs | covered | pass | 3 |
| Serve ignores the job setting | cmd/engram/worker_serve_test.go: TestServeRunsNoJob/Serve ignores the job setting | partial | pass | 3 |
| A due job run leaves every other key as it was | internal/worker/model_test.go: TestModelWorkerJobLimit | covered | pass | 3 |
| An expired handoff is neither pruned nor archived | internal/worker/due_test.go: TestDueJob/An expired handoff is neither pruned nor archived | covered | pass | 3 |
| A slow run skips a tick | internal/worker/worker_test.go: TestWorkerScheduler/A slow run skips a tick | covered | pass | 3 |
| The store is down for one run | internal/worker/worker_test.go: TestWorkerScheduler/The store is down for one run | partial | pass | 3 |
| One pass for a cron schedule | cmd/engram/worker_test.go: TestWorkerCommand/One pass for a cron schedule | covered | pass | 3 |
| Store unreachable on a single pass | cmd/engram/worker_test.go: TestWorkerCommand/Store unreachable on a single pass | covered | pass | 3 |
| Ready after the store is up | cmd/engram/worker_test.go: TestWorkerCommand/Ready after the store is up | covered | pass | 3 |
| Not ready while the store is down | cmd/engram/worker_test.go: TestWorkerCommand/Not ready while the store is down | covered | pass | 3 |
| No other route | cmd/engram/worker_test.go: TestWorkerCommand/No other route | covered | pass | 3 |
| Signal during a run | cmd/engram/worker_test.go: TestWorkerCommand/Signal during a run | covered | pass | 3 |
| A run outlives the wait | cmd/engram/worker_test.go: TestWorkerCommand/A run outlives the wait | covered | pass | 3 |
| Interval below the floor | cmd/engram/worker_test.go: TestWorkerCommand/Interval below the floor | covered | pass | 3 |
| Lead above the ceiling | internal/config/worker_test.go: TestWorkerSettings/Lead above the ceiling | partial | pass | 3 |
| A bad flag configuration stops the worker | cmd/engram/worker_test.go: TestWorkerCommand/A bad flag configuration stops the worker | covered | pass | 3 |
| Bounds are accepted | cmd/engram/worker_test.go: TestWorkerCommand/Bounds are accepted | covered | pass | 3 |
| Default install | Taskfile.yaml: chart:validate default render has no memory-mcp-worker | covered | pass | 3 |
| Worker enabled | Taskfile.yaml: chart:validate enabled worker Deployment checks | covered | pass | 3 |
| The flag value reaches the worker | Taskfile.yaml: chart:validate ENGRAM_FLAGS in the worker document | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `go mod tidy && go build ./...`
- exit 0: `go test -v ./internal/config -run TestWorkerSettings`
- exit 0: `task lint:markdown`
- exit 0: `go test -v ./internal/flags -run 'TestFlagsReferenceDoc|TestDeclared'`
- exit 0: `go test ./internal/store`
- exit 0: `go test -v ./internal/store -run TestEnsureIndexesDueKeys`
- exit 0: `go test -v ./internal/store -run TestPropertyDueKind`
- exit 0: `go test -v ./internal/store -run TestListDue`
- exit 0: `gh issue view 1078 --comments`
- exit 0: `task proto:lint && task proto:gen && go build ./...`
- exit 0: `go test -v ./internal/server -run TestDueTools`
- exit 0: `go test ./internal/server -run '^$' -fuzz FuzzMarkDueParams -fuzztime 60s`
- exit 0: `go test -v ./internal/server -run TestModelDue$`
- exit 0: `go test -v ./internal/server -run TestDueConnectParity`
- exit 0: `task lint:markdown && go test ./internal/server -run TestHintCodeDocs`
- exit 0: `go test -v ./internal/worker -run 'TestWorkerScheduler|TestJobStoreAllowlist|TestJobStoreMethodSet'`
- exit 0: `go test -v ./internal/worker -run 'TestDueJob$|TestWorkerDueFlag'`
- exit 0: `go test -v ./internal/worker -run 'TestModelWorkerJobLimit|TestModelDueJob'`
- exit 0: `go test -v ./cmd/engram -run TestWorkerCommand`
- exit 0: `go test -v ./cmd/engram -run TestServeRunsNoJob`
- exit 0: `task chart:validate`
- exit 0: `go test -v ./cmd/engram -run TestClientDue`
- exit 0: `task surfaces:gen && go test -v ./cmd/engram -run TestCatalogDueRows`
- exit 0: `go test -v ./cmd/engram -run 'TestPrime'`
- exit 0: `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`
- exit 0: `task && task chart:validate`
- exit 0: `task chart:validate # chart:validate default render has no memory-mcp-worker`
- exit 0: `task chart:validate # chart:validate ENGRAM_FLAGS in the worker document`
- exit 0: `task chart:validate # chart:validate enabled worker Deployment checks`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogDueRows$/^Due[ _]done[ _]row$' # TestCatalogDueRows/Due done row`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogFetchRow$/^Fetch[ _]row$' # TestCatalogFetchRow/Fetch row`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Done[ _]for[ _]a[ _]record[ _]of[ _]another[ _]caller$' # TestClientDue/Done for a record of another caller`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Acknowledge[ _]two[ _]records$' # TestClientDue/Acknowledge two records`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Every[ _]scope[ _]by[ _]default$' # TestClientDue/Every scope by default`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Snooze[ _]with[ _]both[ _]time[ _]flags$' # TestClientDue/Snooze with both time flags`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Nothing[ _]is[ _]due$' # TestClientDue/Nothing is due`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Snooze[ _]for[ _]a[ _]duration$' # TestClientDue/Snooze for a duration`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Snooze[ _]with[ _]no[ _]time[ _]flag$' # TestClientDue/Snooze with no time flag`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogGolden$' # TestCatalogGolden`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Unknown[ _]kind$' # TestClientDue/Unknown kind`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Acknowledged[ _]records[ _]do[ _]not[ _]count$' # TestPrimeDue/Acknowledged records do not count`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^An[ _]older[ _]server[ _]without[ _]the[ _]due[ _]read$' # TestPrimeDue/An older server without the due read`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Due[ _]records[ _]only[ _]in[ _]the[ _]spine[ _]scope$' # TestPrimeDue/Due records only in the spine scope`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Due[ _]records[ _]elsewhere$' # TestPrimeDue/Due records elsewhere`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^JSON[ _]carries[ _]the[ _]due[ _]count$' # TestPrimeDue/JSON carries the due count`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Many[ _]scopes$' # TestPrimeDue/Many scopes`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^The[ _]due[ _]line[ _]comes[ _]before[ _]the[ _]catalog[ _]line$' # TestPrimeDue/The due line comes before the catalog line`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^authentication$' # TestPrimeFailures/authentication`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^deadline$' # TestPrimeFailures/deadline`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^no[ _]server[ _]configured$' # TestPrimeFailures/no server configured`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^unavailable$' # TestPrimeFailures/unavailable`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeOrderAndOriginSource$' # TestPrimeOrderAndOriginSource`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeOutputFormats$/^json[ _]on[ _]request$' # TestPrimeOutputFormats/json on request`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeOutputFormats$/^piped[ _]output[ _]stays[ _]text$' # TestPrimeOutputFormats/piped output stays text`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeRejections$/^unknown[ _]output[ _]format$' # TestPrimeRejections/unknown output format`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeStdinNeverRead$' # TestPrimeStdinNeverRead`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeRunsNoJob$/^Serve[ _]ignores[ _]the[ _]job[ _]setting$' # TestServeRunsNoJob/Serve ignores the job setting`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^A[ _]bad[ _]flag[ _]configuration[ _]stops[ _]the[ _]worker$' # TestWorkerCommand/A bad flag configuration stops the worker`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^An[ _]unknown[ _]job[ _]name$' # TestWorkerCommand/An unknown job name`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^A[ _]run[ _]outlives[ _]the[ _]wait$' # TestWorkerCommand/A run outlives the wait`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Bounds[ _]are[ _]accepted$' # TestWorkerCommand/Bounds are accepted`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Interval[ _]below[ _]the[ _]floor$' # TestWorkerCommand/Interval below the floor`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^No[ _]job[ _]is[ _]enabled$' # TestWorkerCommand/No job is enabled`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^No[ _]other[ _]route$' # TestWorkerCommand/No other route`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Not[ _]ready[ _]while[ _]the[ _]store[ _]is[ _]down$' # TestWorkerCommand/Not ready while the store is down`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^One[ _]pass[ _]for[ _]a[ _]cron[ _]schedule$' # TestWorkerCommand/One pass for a cron schedule`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Ready[ _]after[ _]the[ _]store[ _]is[ _]up$' # TestWorkerCommand/Ready after the store is up`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Signal[ _]during[ _]a[ _]run$' # TestWorkerCommand/Signal during a run`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Store[ _]unreachable[ _]on[ _]a[ _]single[ _]pass$' # TestWorkerCommand/Store unreachable on a single pass`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestWorkerSettings$/^Lead[ _]above[ _]the[ _]ceiling$' # TestWorkerSettings/Lead above the ceiling`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^The[ _]due[ _]job[ _]is[ _]enabled$' # TestWorkerCommand/The due job is enabled`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^The[ _]flag[ _]is[ _]off[ _]by[ _]default$' # TestWorkerCommand/The flag is off by default`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueConnectParity$/^Cookie[ _]write[ _]without[ _]the[ _]CSRF[ _]token$' # TestDueConnectParity/Cookie write without the CSRF token`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueConnectParity$/^Same[ _]due[ _]records[ _]on[ _]both[ _]lanes$' # TestDueConnectParity/Same due records on both lanes`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]malformed[ _]time$' # TestDueTools/A malformed time`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]new[ _]kind[ _]shows[ _]the[ _]record[ _]again$' # TestDueTools/A new kind shows the record again`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]record[ _]of[ _]another[ _]caller[ _]does[ _]not[ _]leak[ _]its[ _]id$' # TestDueTools/A record of another caller does not leak its id`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]time[ _]equal[ _]to[ _]now$' # TestDueTools/A time equal to now`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]time[ _]in[ _]the[ _]past$' # TestDueTools/A time in the past`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]time[ _]on[ _]another[ _]action$' # TestDueTools/A time on another action`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledge[ _]keeps[ _]the[ _]content$' # TestDueTools/Acknowledge keeps the content`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledge[ _]twice$' # TestDueTools/Acknowledge twice`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledged[ _]record[ _]on[ _]request$' # TestDueTools/Acknowledged record on request`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledged[ _]reminder$' # TestDueTools/Acknowledged reminder`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]before[ _]the[ _]reveal$' # TestDueTools/Done before the reveal`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]handoff$' # TestDueTools/Done handoff`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]survives[ _]an[ _]update$' # TestDueTools/Done survives an update`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]twice$' # TestDueTools/Done twice`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Limit[ _]above[ _]the[ _]maximum$' # TestDueTools/Limit above the maximum`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Malformed[ _]cursor$' # TestDueTools/Malformed cursor`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Mixed[ _]batch$' # TestDueTools/Mixed batch`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^No[ _]ids$' # TestDueTools/No ids`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]a[ _]reminder[ _]for[ _]one[ _]day$' # TestDueTools/Snooze a reminder for one day`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]an[ _]expired[ _]record$' # TestDueTools/Snooze an expired record`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]an[ _]expiring[ _]handoff$' # TestDueTools/Snooze an expiring handoff`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]past[ _]the[ _]expiry$' # TestDueTools/Snooze past the expiry`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]up[ _]to[ _]the[ _]expiry$' # TestDueTools/Snooze up to the expiry`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]without[ _]a[ _]time$' # TestDueTools/Snooze without a time`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Too[ _]many[ _]ids$' # TestDueTools/Too many ids`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Unknown[ _]action$' # TestDueTools/Unknown action`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Unknown[ _]kind$' # TestDueTools/Unknown kind`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]handoff[ _]nears[ _]its[ _]expiry$' # TestListDue/A handoff nears its expiry`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]handoff[ _]passed[ _]its[ _]expiry$' # TestListDue/A handoff passed its expiry`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]pending[ _]record[ _]is[ _]not[ _]due$' # TestListDue/A pending record is not due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]record[ _]with[ _]no[ _]window[ _]is[ _]never[ _]due$' # TestListDue/A record with no window is never due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]reminder[ _]comes[ _]due$' # TestListDue/A reminder comes due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^An[ _]anonymous[ _]caller$' # TestListDue/An anonymous caller`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Another[ _]caller'"'"'s[ _]private[ _]record$' # TestListDue/Another caller's private record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Another[ _]caller'"'"'s[ _]shared[ _]record$' # TestListDue/Another caller's shared record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Archived[ _]record$' # TestListDue/Archived record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Due[ _]records[ _]in[ _]two[ _]scopes$' # TestListDue/Due records in two scopes`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Expired[ _]record$' # TestListDue/Expired record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Handoffs[ _]only$' # TestListDue/Handoffs only`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Noticed[ _]time$' # TestListDue/Noticed time`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^One[ _]scope$' # TestListDue/One scope`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Paging$' # TestListDue/Paging`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Superseded[ _]record$' # TestListDue/Superseded record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^The[ _]expiry[ _]instant[ _]is[ _]expired$' # TestListDue/The expiry instant is expired`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^The[ _]lead[ _]boundary[ _]is[ _]inclusive$' # TestListDue/The lead boundary is inclusive`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^The[ _]reveal[ _]instant[ _]is[ _]revealed$' # TestListDue/The reveal instant is revealed`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^A[ _]new[ _]kind[ _]is[ _]noticed$' # TestDueJob/A new kind is noticed`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^A[ _]second[ _]run[ _]writes[ _]nothing$' # TestDueJob/A second run writes nothing`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^An[ _]acknowledged[ _]record[ _]is[ _]still[ _]noticed$' # TestDueJob/An acknowledged record is still noticed`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^An[ _]expired[ _]handoff[ _]is[ _]neither[ _]pruned[ _]nor[ _]archived$' # TestDueJob/An expired handoff is neither pruned nor archived`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^Noticed[ _]within[ _]one[ _]interval$' # TestDueJob/Noticed within one interval`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerDueFlag$/^The[ _]flag[ _]is[ _]off[ _]by[ _]default$' # TestWorkerDueFlag/The flag is off by default`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerDueFlag$/^The[ _]flag[ _]turns[ _]off[ _]while[ _]the[ _]worker[ _]runs$' # TestWorkerDueFlag/The flag turns off while the worker runs`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestModelDueJob$' # TestModelDueJob`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestModelWorkerJobLimit$' # TestModelWorkerJobLimit`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerScheduler$/^A[ _]slow[ _]run[ _]skips[ _]a[ _]tick$' # TestWorkerScheduler/A slow run skips a tick`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerScheduler$/^The[ _]store[ _]is[ _]down[ _]for[ _]one[ _]run$' # TestWorkerScheduler/The store is down for one run`

## Dropped

None.

## Lens notes

- verify: Batch 1 grades the three cli-memory-verbs requirements only; the invariants I1 to I9 of design.md belong to the requirements of the other batches and were not checked here.
- verify: With no --output flag and a non-TTY stdout, `engram due` with nothing due prints the JSON lane, {"records":[],"next_page_token":""}, not the no-record line; this follows the repository-wide output detection, and the Nothing is due test forces --output text.
- verify: Verification runs 22, 23 and 26 (TestClientDue, TestCatalogDueRows and the full `task` gate, which runs TestCatalogGolden and TestCatalogFetchRow) exited 0.
- verify: The ten requirements of this batch pass TestListDue, TestPropertyDueKind, TestDueTools and TestModelDue against a real Qdrant in runs 7, 8, 11 and 13, with every subtest PASS and no SKIP.
- verify: TestModelDueJob (internal/worker/model_test.go:221) also covers the part of 'Snooze moves the reveal time' that clears the noticed keys, which no scenario of TestDueTools asserts.
- verify: Prior rows R-3 (whole-payload Update dropping due keys) and R-13 (one not_after range constructor) are gone at head: store.go 2479-2481 re-reads the due keys and not_before inside the update lock, and notAfterLapsed in internal/store/due.go backs both expiredFilter and the expired kind.
- verify: unlisted-edge: snooze takes an RFC3339 until with a fractional second and stores until.Unix(). An until less than one second after now can store a not_before at or before now, so the record is not hidden. No scenario or Not covered entry names sub-second until.
- verify: Task 7.1 (dev deployment check) is open in apply.json. It is a change-wide completeness item, so this batch leaves the open-task finding to batch 1 to avoid a duplicate.
- verify: I6 names internal/server/due.go as its enforcement, but the per-action writes are in Store.MarkDue (internal/store/due.go:352-380). It belongs to the requirement 'The owner verbs change only their own keys', which another batch grades.
- verify: TestDueJob/Noticed within one interval asserts due_noticed_at at or after not_before, as the THEN says, but sets no upper bound. tickUntil can advance the fake clock more than one interval before the run it reads.
- verify: internal/worker/due.go:34 counts engram.due.noticed after SetServerFields returns, including when the guarded write matched nothing because a snooze, done or archive won the race. The metric can overcount by the number of lost races.
- verify: unlisted-edge: mark_due snooze with a fractional-second until, such as now plus 0.5s, passes the after-now check in parseMarkDueArgs, but Store.MarkDue stores until.Unix(). The new not_before then equals now, so the record is due again at once. No scenario covers a fractional until.
- verify: Task 7.1 (dev deployment check, recorded on #1078) is open in apply.json. It belongs to no requirement of this batch, so it is left to the batch that owns rows outside the requirements rather than raised twice.
- verify: The requirement text excludes the overlay scope too; prime.go line 326 skips it, but no TestPrimeDue subtest runs in a linked worktree with a due record in the overlay scope. No scenario names this, so it does not change a grade.
- verify: D10 says a full page makes the line say at least 1000; the code says at least <other-scope count>, which is the truthful lower bound when spine records share the page. Not raised as drift.
- verify: The cmd/engram subtest 'The flag is off by default' asserts zero scans after a shutdown that can land before the first scheduled run, so that assertion alone cannot fail; the no-store-call part of the scenario rests on TestWorkerDueFlag, which builds the real flag client and asserts three disabled runs.
- verify: On SIGTERM a cancelled due run returns context.Canceled, which run() in internal/worker/worker.go logs as 'worker job run failed' and counts with the outcome error. No requirement forbids it, but a clean stop shows up as a failed run in the metric.
- verify: The chart check in Taskfile.yaml finds both probe paths in the worker document but does not bind /livez to livenessProbe and /readyz to readinessProbe; worker.yaml at head binds them correctly.
- verify: Decisions D1, D2, D3, D11, D13, D14 and D16 match the code at head: gocron with WithSingletonMode, WithStartImmediately and WithStopTimeout, the JobStore with two methods and a constant allowlist, the filter-selector SetPayload, the fixed :8081 listen address, the three worker metrics, and worker.due declared with default off.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/due-records/spec.md","Requirement: Snooze moves the reveal time"],"The record SHALL then be due again as `revealed`."] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  | severity? should-fix 0.67 | Snoozing an expiring record (not_after inside the lead) to a time before not_after: the snooze requirement says it is due again as revealed, the kind table says expiring. Both cannot hold. |
| R-2 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: A narrow store interface enforces the job limit"],"It writes with a partial `SetPayload`, as"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  | severity? blocker 0.66 | D3 and task 2.5 base the due writes on the lock-free partial SetPayload of IncrementAccess. At head, Store.Update upserts the whole payload from the Memory struct and re-reads only four keys in its lock, so update_memory can erase a done, acknowledge or snooze write. |
| R-3 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["path","internal/store/store.go",2460] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | update_memory rewrites the whole payload from store.Memory, so the five due_* keys are dropped by any content or tags update unless they become Memory fields in payload() and fromPayload. No task adds them, and a done record then returns to the due list. |
| R-4 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","D3: A narrow store interface enforces the job limit"],"`TestJobStoreAllowlist` calls `SetServerFields` of the due job with `content`, `summary`,"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | TestJobStoreAllowlist probes only keys far from the allowlist. The nearest neighbours, not_after (named by the spec), due_ack_kind and due_done_at, are not probed, so a prefix rule such as due_* passes every planned test while letting the job hide a record. |
| R-5 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Worker role and the due job"],"Add `TestWorkerDueFlag` on a fake clock with a fake flag client and a fake store that counts calls"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The scenario 'The flag is off by default' has GIVEN ENGRAM_FLAGS empty, but TestWorkerDueFlag uses a fake flag client, and TestDeclared only validates shape. A declaration with default on passes every planned test. The /livez part of the THEN is not reachable from internal/worker. |
| R-6 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. Worker role and the due job"],"rg 'memory-mcp-worker\|Recreate\|ENGRAM_WORKER_JOBS\|ENGRAM_FLAGS\|/readyz'"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The task 4.6 check greps an alternation that already matches the current chart (/readyz, Recreate and ENGRAM_FLAGS render without any worker), so it passes with no worker template. It never checks replicas: 1, the worker argument, ENGRAM_WORKER_JOBS=due, or that ENGRAM_FLAGS sits in the worker container. The negative rg -c exits 1 on success. |
| R-7 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/due-records/spec.md","Requirement: A windowed record becomes due in one of three kinds"],"- `expired`: `not_after` is at or before now."] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The kind table has two equality edges with no planned test: not_after equal to now (expired, not expiring) and not_before equal to now (revealed, not pending). TestPropertyDueKind draws the times independently, so equality is rarely drawn, and the store truncates now to whole seconds. |
| R-8 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D7: One owner verb with an action"],"\| snooze \| has a window, not done, `until` before `not_after` \|"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | Snooze has two equality edges with no planned test: until equal to not_after (D7 says before, so after_expiry) and until equal to now (ordering). The scenarios use 3h against 2h and one minute ago. |
| R-9 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/worker-role/spec.md","Requirement: The worker stops cleanly"],"seconds for each run in progress. It SHALL then exit 0."] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The stop requirement says exit 0 after waiting up to 15 seconds, but gocron's Shutdown returns ErrStopSchedulerTimedOut when a run outlives the timeout, and no task makes the due job take and honour the job context between pages. A run longer than 15 seconds is not tested. |
| R-10 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/due-records/spec.md","Requirement: Only the owner sees a due record"],"An anonymous caller SHALL see only due records of the"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | The requirement names the anonymous bucket (owner empty), and no scenario or task tests it. The no-scope path of ListDue drops the scope match, so only the owner condition keeps an anonymous caller from records of other owners. |
| R-11 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D9: How due detection fits the `memory.revealed` event"],"The two soft-hide conditions move into one helper, `softHideConditions()`, in"] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | D9 adds softHideConditions() but leaves the existing archived_at/superseded_by IsEmpty copies in store.go, which makes a second mechanism for the same soft-hide rule. |
| R-12 | 1 | 3 | should-fix | in-change | next-change | ["artifact",["design.md","D6: The due job scans by filter and stamps in pages"],"It reads 256 records per page, ordered by id, and stamps each with `SetServerFields`."] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  |  | pfi-2: D6 specifies its own 256-record id-ordered paging for the cross-owner due scan. The store already has scrollAllPoints for cross-owner filtered sweeps, with a response-size fallback and a reachable-set test. The URL revalidation job (#1094) needs the same scan.; ped-10: A due job stamp that lands after a concurrent snooze writes the old kind onto the snoozed record. At the new not_before the job sees the kind already noticed and never stamps again, so noticed_at stays before the new not_before. |
| R-13 | 1 | 3 | suggestion | in-change |  | ["path","internal/store/spine.go",128] | resolved | resolved in round 3 from fixed cf61ad329d73acef83d4ed6e3a9af1645cf9f6d6 | 1 |  | severity? should-fix 0.75 | The expired kind of the due job and ListDue filters not_after in the past, as expiredFilter does. That helper is documented as the one constructor of that range. |
| R-14 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","7. Integration"],"- [ ] 7.1 Enable the worker and turn `worker.due` on in a dev deployment."] | fixed | 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  | severity? should-fix 0.73 | ver-1.2: Task 7.1 is not done: the dev deployment check of the worker, the due stamp and the primer line is not recorded on #1078.; ver-5.1: Task 7.1 is not done: the dev deployment check of the worker and the due line is still open in tasks.md. |
| R-15 | 3 | 3 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I6: `mark_due` writes only the keys of its action. Enforced: `internal/server/due.go`. Test: `TestModelDue`."] | fixed | 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  | severity? should-fix 0.61 | I6 gives internal/server/due.go as its Enforced path, but that file only passes the action through to d.st.MarkDue. The key set of each action is chosen and written in Store.MarkDue in internal/store/due.go. |
| R-16 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","7. Integration"],"7.1 Enable the worker and turn `worker.due` on in a dev deployment."] | fixed | 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  |  | Task 7.1, the dev-deployment check of the due job and the primer line, is not done. |
| R-17 | 3 | 3 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I5: A due job run after a run with no record change writes nothing. Enforced: `internal/worker/due.go`. Test: `TestModelDueJob`."] | fixed | 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  | severity? should-fix 0.81 | I5 names internal/worker/due.go as its enforcement, but the check that keeps a repeat run from writing (must_not due_noticed_kind equal to the kind, in the scan filter and the write guard) lives in internal/store/due.go. worker/due.go only calls ScanDueUnnoticed and DueUnnoticedMatch, so a change to the store filter breaks I5 with no edit to the named path. |
| R-18 | 3 | 3 | blocker | in-change | wrong-behaviour | ["path","cmd/engram/prime.go",315] | fixed | 8145bc87f3d1577397d2738e1b872cccc190089a | 3 |  | severity? should-fix 0.76 | fetchPrimeDue reads one page of 1000 due records across every scope, newest first, and only then drops the spine and overlay records. When the caller has 1000 or more unacknowledged due records in the spine and overlay scopes that are newer than those elsewhere, the page holds none of the other-scope records, Count stays 0 and the primer omits the due line although records are due in other scopes. The design's Not covered lists only more than 1000 due records in other scopes, not this case. |
| R-19 | 3 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/cli-memory-verbs/spec.md","Requirement: Every new verb is catalogued with its blast radius"],"`engram catalog` SHALL list each verb in this capability with a blast radius that holds for"] | fixed | 2e054f8d188e64f5b629086011c77d06338e7441 | 3 |  |  | The catalog row of `due snooze` says idempotent: true, but `engram due snooze <id> --for 2h` computes until from the clock, so a repeat of the same invocation moves not_before again. The requirement asks for a blast radius that holds for every invocation, and lists only `due ack` and `due done` of the due verbs as idempotent. |
| R-20 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/server/due_test.go",350] | fixed | 2c28fe0aafb32d24fa09c4fecc711b1829391085 | 3 |  |  | The scenario 'Acknowledge keeps the content' says every payload key except due_ack_kind and due_ack_at stays the same. The test compares only the subset of keys in equalMemories: no category, source, created_at, short_id, actor, schema_version, access_count or last_accessed_at. If acknowledge went through Store.Update, the whole-payload write would bump access_count and last_accessed_at, and this test would still pass. TestModelDue checks an even smaller subset. |
| R-21 | 3 | 3 | should-fix | in-change | false-test | ["path","cmd/engram/worker_serve_test.go",23] | fixed | 5ce1d4d0da70aa8881dbe57e18273cff2b826714 | 3 |  |  | TestServeRunsNoJob only parses the files of cmd/engram. A job wired into serve through internal/server (where the serve background pools live, reached by server.Register) passes it, so the test cannot fail for the scenario's reason in that case. Behaviour at head holds: only cmd/engram/worker.go imports internal/worker. |
| R-22 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/worker/worker_test.go",194] | fixed | fa8f84918a79dbb252f06c9d6da7378fbccda242 | 3 |  |  | The test of 'The store is down for one run' uses a countingStore with no backend and no records, so it never checks that the next run stamps the due records. It passes nil metrics, so no test asserts the run is counted with the outcome error, which the requirement names. |
| R-23 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/config/worker_test.go",40] | fixed | c075b16066a3e6a5b6996ea7c4d0a6208787a9d1 | 3 |  |  | The scenario 'Lead above the ceiling' is about engram serve exiting 2, but its only test calls Config.Validate in internal/config and checks the message. No test runs engram serve with ENGRAM_DUE_EXPIRY_LEAD=721h or asserts exit 2. The code path holds at head (Validate in buildDepsFromEnv, classifyOperatorErrConstruction maps it to usage). |
| R-24 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The owner verbs change only their own keys"] | fixed | 2c28fe0aafb32d24fa09c4fecc711b1829391085 | 3 |  |  | the requirement 'The owner verbs change only their own keys' is PARTIAL: 'Done survives an update' holds and its test asserts it. The code of 'Acknowledge keeps the content' is right: a partial SetPayload of the two ack keys. But its only tests, TestDueTools and TestModelDue, compare a subset of the payload where the THEN names every payload key (ver-1). |
| R-25 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Primer output format"] | fixed | 8145bc87f3d1577397d2738e1b872cccc190089a | 3 |  |  | the requirement 'Primer output format' is PARTIAL: Scenario 'JSON on request' has the THEN clause 'the document holds the overlay scope and its source, for a clone that has one'. The code renders s.overlay, but the only JSON test runs in a primary checkout and asserts overlay is null; no test runs --output json in a linked worktree. Add a subtest that does and asserts overlay {scope: <spine>:ws:feat, source: linked_worktree}. The other three scenarios are covered. |
| R-26 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The server role runs no job"] | fixed | 5ce1d4d0da70aa8881dbe57e18273cff2b826714 | 3 |  |  | the requirement 'The server role runs no job' is PARTIAL: The behaviour holds at head (only cmd/engram/worker.go imports internal/worker), but the only test is a static scan of cmd/engram that a job wired through internal/server would pass (ver-2). |
| R-27 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A failed run does not stop the worker"] | fixed | fa8f84918a79dbb252f06c9d6da7378fbccda242 | 3 |  |  | the requirement 'A failed run does not stop the worker' is PARTIAL: The code logs, counts and reschedules, but the scenario test has no due record, so 'the next run stamps the due records' is not asserted, and no test asserts the error outcome (ver-3). |
| R-28 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Bad due settings stop the start"] | fixed | c075b16066a3e6a5b6996ea7c4d0a6208787a9d1 | 3 |  |  | the requirement 'Bad due settings stop the start' is PARTIAL: Worker scenarios hold and are tested end to end, but 'Lead above the ceiling' names engram serve exiting 2 and its only test checks Config.Validate, not the serve exit code (ver-4). |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | fb41c8f1f615559588abd079eeaf0cb1656584e6 |
| Taskfile.yaml | a413c241cd926027b1555e19e5888d0dbaa98619 |
| charts/engram/templates/_helpers.tpl | 2d2fb311928cf61e4268dc171dea66fb184acd2e |
| charts/engram/templates/worker.yaml | 0d1746ad6d6f1560313ba3fcd12090cecc7485f2 |
| charts/engram/values.yaml | f8e8064aecf9dcf41ecb87956c539013040e6f68 |
| cmd/engram/catalog_test.go | 615d90d381f2af6f52fa867be649394f27645c3a |
| cmd/engram/client_archive.go | a0f076165ade0c69457a06b880d1964545ff3299 |
| cmd/engram/client_due.go | 4d5f46e60f8e249ce4f8ed72062e529807378b75 |
| cmd/engram/client_due_test.go | 35727274cf1c6fc6d3b026ee4cbc8d3a7b60ce78 |
| cmd/engram/client_tier_test.go | 76b88626b35c686628202668005943575c38c82e |
| cmd/engram/clienttest_test.go | caa1eb20a77bdb416cc79823f7046720ba613bda |
| cmd/engram/cmdwalk.go | 2c8e4678d0eaf1bdaf3f8f20602dc70cfa40a6c6 |
| cmd/engram/cmdwalk_test.go | adb390cbef451123edf4d82e0cf5fa05f93a8920 |
| cmd/engram/operator_output_test.go | 2935ab826f0d126c2a5e78551a2cb8be7c6d09f1 |
| cmd/engram/prime.go | 4935cdc1996f2d3bdaaade46b69519601b8b0556 |
| cmd/engram/prime_test.go | 01e89fe49a5c7c0c3943e3f4a062b4222088b80c |
| cmd/engram/root.go | dbb81cb204d9f8848df7805bee0528c4d8016476 |
| cmd/engram/testdata/catalog.golden | 972f731144b775a2e0194b5f373963d7313166ca |
| cmd/engram/testdata/help.golden | fd394b392ef68b503d1b0037c05d212fc23d502a |
| cmd/engram/worker.go | f7d5371371dd41b42df8363818aa2f48f099ffcd |
| cmd/engram/worker_serve_test.go | f9192d1412360060e7a2ce89bec113c6baad5bcb |
| cmd/engram/worker_test.go | f328a732230dd15c3079765eacabea943733b5b1 |
| docs-site/src/content/docs/guides/cli.md | 89766c8a515f3cc138edcd3b2b2d8e19e8c39a04 |
| docs-site/src/content/docs/guides/configure.md | 46465cc3e755e065e5bfaa1580861e3bb07b537b |
| docs-site/src/content/docs/guides/deploy.md | 73baff2f838c3da9ef5fe435ffa88edeeedc705a |
| docs-site/src/content/docs/reference/flags.md | e00b1baad7ed281bc30228337707d2d12464a9ca |
| docs-site/src/content/docs/reference/memory-record.md | fd1ef0f95e380ed690d2a1de261e780bbfd7ec7f |
| docs-site/src/content/docs/reference/tools.md | 0c230ce08dd4b206d4e4e991892d8ce5752d19aa |
| gen/go/engram/v1/engram.pb.go | 2eb1028ba01dcd9e01680e4b96f8985fb4355ca6 |
| gen/go/engram/v1/engramv1connect/engram.connect.go | 92f09839775456b0f4d3182b18223724bc22519c |
| gen/ts/engram/v1/engram_pb.ts | 1154ca9cd831c0fa5055297717e09e1f3e89ecf3 |
| go.mod | d5ef0198f1d51166af008567a04d31f7bea348f0 |
| go.sum | 0fdbeb8ef9fd23ba80079fff12d849d9a63ec2f4 |
| internal/config/config.go | 48a89e23898bef348ad837b427e1c5b491ac046d |
| internal/config/registry.go | f75c73ec832aa36ad8eeb4bc9339f37a36ab2c7e |
| internal/config/validate.go | a6f2fb7aa1f167fae9a9fb588a1a4c919a5c9ec2 |
| internal/config/worker.go | ef5b4f3f2e96f660447b9c9434e04e40279ff64f |
| internal/config/worker_test.go | 52489ac1dce4bee377178e53e6e2153763fc08a5 |
| internal/e2e/boot_test.go | 3d3389938990f143ad41d6595749e9711302c3cf |
| internal/flags/registry.go | 6df9cabe0de2f814cf37d52e4a930e6a8d68edb2 |
| internal/server/conditionalsweep_test.go | a868f356c2631537fee665dea97d75c74cd72765 |
| internal/server/connectapi.go | 0b6152486597215b9783ef24725135723f2ec492 |
| internal/server/connectapi_parity_test.go | c13a537eb0794b626bc26aafcb3fa92944c445d9 |
| internal/server/connectcsrf.go | 86b2c7b6e0c116e0044e876ebe92d552719a36fe |
| internal/server/connectcsrf_test.go | 1a65937176b1253908358d4cd9c9f56b438495f3 |
| internal/server/connectdescriptor_test.go | 39c71b74b4813f81e6519ec4cbe36726374646c7 |
| internal/server/due.go | d97cb9f94a86011fe560e25fdc6932ed88867b01 |
| internal/server/due_connect_test.go | 2c3909f8fceee32da4e9bf57734666aeb48a1a91 |
| internal/server/due_fuzz_test.go | 146b91590eb58b762bf3c7aa74231737b9194591 |
| internal/server/due_test.go | c485a459662be4d714219d48bfd8e98859cd141b |
| internal/server/fakestore_test.go | 5a1b849cdcefc830d3b07fadfc39e01304b755d3 |
| internal/server/model_derived_test.go | cf093a19f306e617e473d4f344fbfe0fa16ca8d7 |
| internal/server/model_due_test.go | b1a08c43b46fa0d69da17c8c25ff111784e9aa6e |
| internal/server/protoconv.go | b1dd94dddf67a17477f765f8daf1e0fe9d07d0d0 |
| internal/server/registertools_test.go | c87e7e8abb09b9c1214e09c3bb654321d89cd370 |
| internal/server/store_iface.go | 6b8c86310776ad2c51f69c73446c4928835bb236 |
| internal/server/tools.go | 70951f782fe7961e460d826be63696bcfdda1ccc |
| internal/skills/data/curating-memory/SKILL.md | 28d9945a2149dcabe564b672a47bb34a8e198d21 |
| internal/store/collectionprefix_conformance_test.go | 50d0eb0b995e9be49755f6ea3fd59b743d92e7b9 |
| internal/store/due.go | 1e396f4509fd603a240a01756c4d89767cbed7b1 |
| internal/store/due_bench_test.go | 8f0446279cb372edf18b42693ac2132d825169bd |
| internal/store/due_test.go | b2c2647315f34fc611975bbaf617af094070f9e4 |
| internal/store/listtags.go | 4dac08e681a7f2803033831d3b6c72bf9490c843 |
| internal/store/provision_test.go | 7a3146c3d0361a4ea6b99688b16fb12e8044222e |
| internal/store/schemaversion_stamp_gate_test.go | 9373ff995c940034475a62566ea35021405fb933 |
| internal/store/spine.go | 6363e976d91981a5857da381d6a317115a9cc398 |
| internal/store/store.go | b53e87f99946bfda763277d73cbde412a341fc76 |
| internal/store/store_test.go | d689267fe3a39d9e789c23a4a9e49a8b54623682 |
| internal/surfaces/normalize_test.go | 7ba48528eaab87c3d3c3dc53c9e1f5a335ef47f4 |
| internal/surfaces/rules.go | 73258262570305324f17106db921bfc2e9959145 |
| internal/surfaces/toolclass.go | 08fa78a7f2e727675b56f2119ce975e474090062 |
| internal/surfaces/toolclass_test.go | c19d1996301cfc90c6df10e6ddae76b42f0072d6 |
| internal/telemetry/metrics.go | 0d56e9ee45e0752d03b61b87e47dbdbad67430ea |
| internal/worker/due.go | 3d4a6997cd9ab04e648f0e0c8564bb3dc8ca226f |
| internal/worker/due_test.go | bf161ce21d2884a1c3cdaae89eabc0c45cc0c2cf |
| internal/worker/jobstore.go | 65a2650049d1e0c4fa2122069c19e8997fd02549 |
| internal/worker/model_test.go | 5e497df233258f2345dc160f012150bee16c71ed |
| internal/worker/worker.go | a9a4e8afde6684d9d70576136760c655247730b0 |
| internal/worker/worker_test.go | 131231baffcf1228cef696203989a9ef96522412 |
| openspec/changes/server-worker-due-detection/.openspec.yaml | 6135930db3d841558a22fd4a0568baf24e8904a5 |
| openspec/changes/server-worker-due-detection/clarify.md | 731838803c97eb649996d702b6b7aac53b7ea438 |
| openspec/changes/server-worker-due-detection/design.md | a4d8ce0b58cdc0fd5438c4c3bf8e523341e36cc0 |
| openspec/changes/server-worker-due-detection/proposal.md | ae8424142de924921c4ae92bc4f5839165fe5169 |
| openspec/changes/server-worker-due-detection/specs/cli-memory-verbs/spec.md | dd3d06c5a97f82caf62cf140be5538e723c9b357 |
| openspec/changes/server-worker-due-detection/specs/due-records/spec.md | 9c6132df4ab3ce6841f5c93a5ae065d1edf5181f |
| openspec/changes/server-worker-due-detection/specs/session-primer/spec.md | 9fb41b0081331ebbb0b30868c2eca0e632ecc270 |
| openspec/changes/server-worker-due-detection/specs/worker-role/spec.md | 04ffdbe0cb2b6fcde608bfce380f43b516bc49c1 |
| openspec/changes/server-worker-due-detection/tasks.md | sha256:57f1754a824b7b909b3e7142975589a1307507685fe67cd6adf02874626f6aee |
| openspec/review.json | absent |
| proto/engram/v1/engram.proto | a529ea585406abd8236bd72e07f3b182b4a8906c |
| skill/engram/skills/curating-memory/SKILL.md | 28d9945a2149dcabe564b672a47bb34a8e198d21 |
| ui/src/lib/gen/engram/v1/engram_pb.ts | 1154ca9cd831c0fa5055297717e09e1f3e89ecf3 |

## Plan review (2026-12-02)

Verdict approve at head 928fc19a98570a4d128e9ab30c90b1e1a2d68562.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
