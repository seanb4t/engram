---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-05T20:37:23+00:00
head: 0a9be54cd81c49c824e7d85a5c6427ac12634bd6
round: 6
next_id: 141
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
| R-140 | verify | blocker | in-change | a verification run failed and matches no matrix row: exit 1 | review > unmatched-failure — "task lint:markdown && go test ./internal/server -run TestHintCodeDocs" | map the run to a scenario or fix it |  |  | unmet-requirement |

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
| 4 | implementation | pass | f02a1a7c4d9a362aa03f82b162025beac8296b70 | 95192b49bc8ca9e2ed0d49a65729d5f046fce83796b48efbcfd39b9ceeb3a346 | 26664fdfc255 | changes-requested | 4 | 0 | 0 | 15 |  |
| 5 | implementation | retry | dca3da2d751e8643e71022bf2f2e60d8f48e5fa7 | 2685ed5b608241442ca229da4116f159dbac01a19427be52e2b3434b4dcd43b8 | 26664fdfc255 | approve | 0 | 0 | 0 | 4 |  |
| 6 | implementation | pass | 0a9be54cd81c49c824e7d85a5c6427ac12634bd6 | 2ee8fb065058e62b621523a030212f39ccd7fda780137b2a99f52f7e0208b8d8 | bff6c4ce69f3 | changes-requested | 1 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Due records are listed across the caller's scopes | MET | cmd/engram/client_due.go:46 — "resp, err := client.ListDue(ctx, connect.NewRequest(&engramv1.ListDueRequest{"; cmd/engram/client_due.go:68 — "_, err := fmt.Fprintln(w, "no record is due")"; cmd/engram/client_due.go:79 — "if _, err := fmt.Fprint(tw, "SHORT_ID\\tSCOPE\\tDUE_KIND\\tDUE_AT\\tSUMMARY\\n"); err != nil {"; cmd/engram/client_due_test.go:53 — "if got.GetScope() != "" {"; cmd/engram/client_due_test.go:91 — "assertEnvelopePassthrough(t, err, envelope)"; cmd/engram/client_due_test.go:103 — "if strings.TrimSpace(stdout) != "no record is due" {" |  | 6 |
| Due records are acknowledged, snoozed and marked done by id | MET | cmd/engram/client_due.go:109 — "resp, err := client.MarkDue(ctx, connect.NewRequest(&engramv1.MarkDueRequest{Ids: ids, Action: action, Until: until}))"; cmd/engram/client_due.go:144 — "return "", usageErrorf("--until and --for are mutually exclusive: give exactly one")"; cmd/engram/client_due.go:150 — "return cliNow().Add(dueSnoozeFor).UTC().Format(time.RFC3339), nil"; cmd/engram/client_due_test.go:120 — "if i1 < 0 \|\| i2 < i1 \|\| strings.Count(stdout, "acknowledged") != 2 {"; cmd/engram/client_due_test.go:140 — "if got.GetAction() != "snooze" \|\| got.GetUntil() != "2026-12-02T14:00:00Z" {"; cmd/engram/client_due_test.go:177 — "if svc.writeCalls["MarkDue"] != 0 {" |  | 6 |
| Every new verb is catalogued with its blast radius | MET | internal/surfaces/toolclass.go:133 — "MCPTool: "list_due", CLICommand: "due","; internal/surfaces/toolclass.go:227 — "MCPTool: "", CLICommand: "due snooze","; internal/surfaces/toolclass.go:232 — "Class: Class{ReadOnly: false, Destructive: false, Idempotent: true, OpenWorld: false},"; cmd/engram/catalog_test.go:871 — "if b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| b.OpenWorld {"; cmd/engram/catalog_test.go:855 — "if !b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| !b.OpenWorld {"; cmd/engram/testdata/catalog.golden:93 — ""name": "apply"," |  | 6 |
| Recall payload indexes ensured on every provisioning | MET | internal/store/store.go:766 — "{dueNoticedKindKey, qdrant.FieldType_FieldTypeKeyword, nil},"; internal/store/store.go:768 — "{dueDoneAtKey, qdrant.FieldType_FieldTypeInteger, nil},"; internal/store/store.go:791 — "if _, err := s.client.CreateFieldIndex(ctx, req); err != nil && status.Code(err) != grpccodes.AlreadyExists {"; internal/store/provision.go:125 — "return s.ensureIndexes(ctx, s.collection)"; internal/store/due_test.go:30 — "dueDoneAtKey:      qdrant.PayloadSchemaType_Integer,"; internal/store/provision_test.go:296 — ""visibility", "superseded_by", "archived_at", dueNoticedKindKey, dueAckKindKey, dueDoneAtKey,"; internal/store/provision_test.go:310 — "check("second provisioning (already present)", logged(), "DEBUG")"; internal/store/provision_test.go:249 — "if !proto.Equal(before[i], after[i]) {" |  | 6 |
| A windowed record becomes due in one of three kinds | MET | internal/store/due.go:64 — "func DueKindOf(notBefore, notAfter *time.Time, now time.Time, lead time.Duration) (kind DueKind, ok bool) {"; internal/store/due.go:114 — "return notAfterLapsed(time.Unix(now.Unix()+1, 0))"; internal/store/due_test.go:112 — "if want := wantDue && k == wantKind; (cnt == 1) != want {"; internal/store/due_test.go:272 — "if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {" |  | 6 |
| Only the owner sees a due record | MET | internal/store/due.go:231 — "must = append(must, s.ownerOnlyCondition(ctx, subj))"; internal/store/store.go:1184 — "return qdrant.NewMatch("owner", owner)"; internal/store/due_test.go:313 — "if !slices.Contains(got, mine) \|\| slices.Contains(got, other) \|\| slices.Contains(got, private) {"; internal/store/due_test.go:298 — "wantDueIDs(t, f.list(Authenticated(f.owner+"-b"), "", DueListOptions{}))" |  | 6 |
| The due read follows each derived state | MET | internal/store/due.go:155 — "return append(softHideConditions(), qdrant.NewIsEmpty(dueDoneAtKey), notDiscoveryCondition())"; internal/store/due_test.go:337 — "wantDueIDs(t, f.list(me(f), "", DueListOptions{}))"; internal/store/due_test.go:342 — "if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.Kind != DueExpired {" |  | 6 |
| The due read spans the caller's scopes | MET | internal/store/due.go:228 — "if scope != "" {"; internal/store/due.go:250 — "mems, next, exhausted, err := s.collectOrderedPages(ctx, f, s.summaryView(), qdrant.Direction_Desc, from, limit)"; internal/store/due_test.go:392 — "wantDueIDs(t, append(first, second...), want...)"; internal/store/due_test.go:405 — "if it := onlyItem(t, f.list(me(f), "", DueListOptions{}), id); it.NoticedAt == nil \|\| !it.NoticedAt.Equal(f.now) {" |  | 6 |
| Invalid due reads are rejected | MET | internal/server/due.go:61 — "return coreDueResult{}, argErrf(classMalformed, HintEnum, "kind", "kind must be one of revealed\|expiring\|expired")"; internal/server/due.go:67 — "return coreDueResult{}, argErrf(classMalformed, HintFormat, "cursor", "cursor must be a next_cursor from a prior call")"; internal/server/due_test.go:172 — "assertEnvelope(t, err, []string{"limit"}, HintOutOfRange)"; internal/server/due_test.go:182 — "assertEnvelope(t, err, []string{"cursor"}, HintFormat)" |  | 6 |
| Acknowledge hides a due record until its kind changes | MET | internal/store/due.go:136 — "f.MustNot = []*qdrant.Condition{qdrant.NewMatch(markKey, string(k))}"; internal/store/due.go:365 — "if err := s.setPayloadByID(ctx, id, map[string]any{dueAckKindKey: string(k), dueAckAtKey: now.Unix()}); err != nil {"; internal/server/due_test.go:209 — "if !ok \|\| r.DueKind != "expiring" \|\| r.Acknowledged {"; internal/server/due_test.go:199 — "if !ok \|\| !r.Acknowledged {" |  | 6 |
| Snooze moves the reveal time | MET | internal/store/due.go:384 — "if cur.NotAfter != nil && until.Unix() >= cur.NotAfter.Unix() {"; internal/store/due.go:396 — "if err := s.setPayloadByID(ctx, id, map[string]any{"not_before": until.Unix()}); err != nil {"; internal/server/due_test.go:229 — "if slices.ContainsFunc(res.Memories, func(r store.Memory) bool { return r.ID == m.ID }) {"; internal/server/due_test.go:252 — "wantOutcomes(t, e.mark("snooze", dueRFC(*m.NotAfter), m.ID), "after_expiry")" |  | 6 |
| Snooze acts only on a due, live record | MET | internal/store/due.go:356 — "live := due && cur.DueDoneAt == nil && cur.ArchivedAt == nil && cur.SupersededBy == nil && cur.Category != "discovery""; internal/server/due_test.go:284 — "wantOutcomes(t, e.mark("snooze", dueRFC(e.now().Add(time.Hour)), m.ID), "not_due")"; internal/server/due_test.go:274 — "if got := e.get(m.ID); !got.NotBefore.Equal(*m.NotBefore) {" |  | 6 |
| A failed snooze keeps no old mark | MET | internal/store/due.go:393 — "if err := del(ctx, id, []string{dueAckKindKey, dueAckAtKey, dueNoticedKindKey, dueNoticedAtKey}); err != nil {"; internal/store/due_test.go:433 — "if !errors.Is(err, injected) \|\| out != "" {"; internal/store/due_test.go:440 — "if got.DueAckKind != "" \|\| got.DueAckAt != nil \|\| got.DueNoticedKind != "" \|\| got.DueNoticedAt != nil {" |  | 6 |
| Done ends the due state | MET | internal/store/due.go:376 — "if err := s.setPayloadByID(ctx, id, map[string]any{dueDoneAtKey: now.Unix()}); err != nil {"; internal/store/due.go:155 — "return append(softHideConditions(), qdrant.NewIsEmpty(dueDoneAtKey), notDiscoveryCondition())"; internal/server/due_test.go:341 — "if _, ok := dueByID(e.list(listDueArgs{IncludeAcknowledged: true}), m.ID); ok {"; internal/server/due_test.go:361 — "if !slices.ContainsFunc(res.Memories, func(r store.Memory) bool { return r.ID == m.ID }) {" |  | 6 |
| mark_due reports one outcome per id | MET | internal/server/due.go:141 — "out = append(out, archiveResult{Requested: token, Outcome: string(store.DueOutcomeNotFound)})"; internal/store/due.go:362 — "if cur.DueAckKind == string(k) {"; internal/server/due_test.go:373 — "wantOutcomes(t, rs, "acknowledged", "not_due", "not_found")"; internal/server/due_test.go:395 — "if rs[0].ID != "" \|\| rs[0].Requested != m.ShortID {" |  | 6 |
| The owner verbs change only their own keys | MET | internal/store/due.go:365 — "if err := s.setPayloadByID(ctx, id, map[string]any{dueAckKindKey: string(k), dueAckAtKey: now.Unix()}); err != nil {"; internal/store/due.go:376 — "if err := s.setPayloadByID(ctx, id, map[string]any{dueDoneAtKey: now.Unix()}); err != nil {"; internal/server/due_test.go:413 — "if after := e.get(m.ID).DueDoneAt; after == nil \|\| !after.Equal(*before) {"; internal/server/due_test.go:428 — "if !maps.EqualFunc(before, after, func(a, b *qdrant.Value) bool { return proto.Equal(a, b) }) {"; internal/server/model_due_test.go:166 — "if !maps.EqualFunc(before, after, func(a, b *qdrant.Value) bool { return proto.Equal(a, b) }) {" |  | 6 |
| Invalid mark_due calls are rejected | MET | internal/server/due.go:89 — "if err := validateArchiveIDs(a.IDs); err != nil {"; internal/server/due.go:114 — "if err := rejectNotFuture("until", until, now); err != nil {"; internal/server/due.go:125 — "action, until, err := parseMarkDueArgs(a, d.clock())"; internal/server/due_test.go:469 — "assertEnvelope(t, err, []string{tc.field}, tc.hint)"; internal/server/due_test.go:470 — "if after := e.get(m.ID); !equalMemories(before, after) {" |  | 6 |
| The due job notices each due record once per kind | MET | internal/store/due.go:453 — "f := &qdrant.Filter{Must: append(dueBaseConditions(), dueAnyCondition(DueKinds, now, lead, dueNoticedKindKey))}"; internal/worker/due.go:31 — "if err := w.SetServerFields(rctx, c.ID, store.DueUnnoticedMatch(c.Kind, at, lead), fields); err != nil {"; internal/worker/due_test.go:145 — "if got := second.stamps.Load(); got != 0 {"; internal/worker/due_test.go:159 — "if got := e.get(id).DueNoticedKind; got != string(store.DueExpiring) {"; internal/worker/due_test.go:173 — "if m.DueNoticedKind != string(store.DueExpiring) \|\| m.DueAckKind != string(store.DueExpiring) {"; internal/worker/due_test.go:126 — "if m.DueNoticedAt == nil \|\| m.DueNoticedAt.Before(notBefore) {" |  | 6 |
| The Connect lane matches the MCP lane | MET | internal/server/connectapi.go:705 — "res, err := a.d.listDue(ctx, c, listDueRequestToArgs(req.Msg))"; internal/server/connectapi.go:717 — "rs, err := a.d.markDue(ctx, c, markDueArgs{IDs: req.Msg.GetIds(), Action: req.Msg.GetAction(), Until: req.Msg.GetUntil()"; internal/server/connectcsrf.go:47 — "engramv1connect.EngramServiceMarkDueProcedure: true,"; internal/server/due_connect_test.go:43 — "if len(mcpRows) != 3 \|\| !slices.Equal(mcpRows, connRows) {"; internal/server/due_connect_test.go:60 — "if connect.CodeOf(err) != connect.CodePermissionDenied {" |  | 6 |
| The primer counts due records in other scopes | MET | cmd/engram/prime.go:348 — "resp, err := client.ListDue(ctx, connect.NewRequest(&engramv1.ListDueRequest{Limit: primeDueLimit}))"; cmd/engram/prime.go:359 — "if sc == s.spine.Scope \|\| (s.overlay != nil && sc == s.overlay.Scope) {"; cmd/engram/prime.go:382 — "if d.Count == 0 && d.AtLeast {"; cmd/engram/prime.go:396 — "where += fmt.Sprintf(", and %d more scopes", rest)"; cmd/engram/prime_test.go:700 — "wantInOrder(t, out, dueLine+" 3 due records in repo:b, repo:c. List them with: engram due\\n")"; cmd/engram/prime_test.go:701 — "if r := f.dueReqs[0]; r.GetScope() != "" \|\| r.GetIncludeAcknowledged() \|\| r.GetLimit() != 1000 {"; cmd/engram/prime_test.go:734 — "wantInOrder(t, out, dueLine+" 5 due records in repo:a, repo:b, repo:c, and 2 more scopes. List them with: engram due\\n")"; cmd/engram/prime_test.go:760 — "dueLine+" unknown, because the newest 1000 due records are all in this repository's scopes. List them with: engram due\\n" |  | 6 |
| A failed due read keeps the primer | MET | cmd/engram/prime.go:352 — "return primeDue{Error: connect.CodeOf(err).String()}"; cmd/engram/prime.go:379 — "fmt.Fprintf(b, "\\nDue in other scopes: unknown, because the due read failed (%s). List them with: %s\\n", d.Error, dueCmd"; cmd/engram/prime.go:317 — "if err := cmp.Or(rulesErr, userRulesErr, spineErr, overlayErr, userErr); err != nil {"; cmd/engram/prime_test.go:805 — "wantInOrder(t, out, "## Rules", "## Repo-wide memories","; cmd/engram/prime_test.go:806 — "dueLine+" unknown, because the due read failed (unavailable). List them with: engram due\\n")" |  | 6 |
| Prime emits a session primer | MET | cmd/engram/prime.go:453 — "writePrimeDue(&b, r.due)"; cmd/engram/prime.go:455 — "fmt.Fprintf(&b, "\\nMachine-readable command catalog: %s\\n", primeCatalogCommand())"; cmd/engram/prime_test.go:768 — "wantInOrder(t, out, "## Repo-wide memories", dueLine, "Machine-readable command catalog:")"; cmd/engram/prime_test.go:193 — ""Machine-readable command catalog: ","; cmd/engram/prime_test.go:642 — "out, err := primeRun(t, repo, nil, "--server", f.start(t))" |  | 6 |
| Primer output format | MET | cmd/engram/prime.go:510 — "Due:            r.due,"; cmd/engram/prime.go:508 — "Overlay:        s.overlay,"; cmd/engram/prime.go:135 — "return usageErrorf(`--output %q: must be "text" or "json"`, output)"; cmd/engram/prime_test.go:785 — "if doc.Due.Count != 2 \|\| !slices.Equal(doc.Due.Scopes, []string{"repo:b"}) {"; cmd/engram/prime_test.go:280 — "if doc.Overlay == nil \|\| doc.Overlay.Scope != overlay \|\| doc.Overlay.Source != primeSourceWorktree {"; cmd/engram/prime_test.go:816 — "if doc.Due.Error != "unavailable" {" |  | 6 |
| Prime failures | MET | cmd/engram/prime.go:349 — "if connect.CodeOf(err) == connect.CodeUnimplemented {"; cmd/engram/prime.go:168 — "return wrapRPCError(err)"; cmd/engram/prime_test.go:795 — "if strings.Contains(out, dueLine) \|\| !strings.Contains(out, "## Repo-wide memories") {"; cmd/engram/prime_test.go:599 — "{name: "no server configured", want: exitUsage, names: []string{"--server", "ENGRAM_SERVER_URL"}},"; cmd/engram/prime_test.go:598 — "{name: "deadline", server: startHungServer, args: []string{"--timeout", "300ms"}, want: exitTimeout}," |  | 6 |
| The worker runs only the jobs that the operator enables | MET | internal/config/worker.go:84 — "return nil, fmt.Errorf("ENGRAM_WORKER_JOBS: no job is enabled; set it to a comma list of %s", strings.Join(workerJobs, ""; internal/config/worker.go:94 — "errs = append(errs, fmt.Errorf("ENGRAM_WORKER_JOBS: unknown job %q (want one of %s)", name, strings.Join(workerJobs, ", "; cmd/engram/worker.go:81 — "if err := cfg.ValidateWorker(); err != nil {"; cmd/engram/worker_test.go:235 — "if gap := next.Sub(first); gap < interval \|\| gap >= 8*interval {"; cmd/engram/worker_test.go:264 — "wantUsage(t, err, "ENGRAM_WORKER_JOBS", "revalidate")" |  | 6 |
| A named job runs only while its flag is on | MET | internal/worker/worker.go:166 — "if !opts.Flags.Bool(ctx, j.Flag, flags.ServerContext()) {"; internal/worker/worker.go:167 — "opts.Metrics.Run(ctx, j.Name, OutcomeDisabled, 0)"; internal/worker/due_test.go:271 — "client, err := flags.New(context.Background(), flags.Declared, flags.Options{})"; internal/worker/due_test.go:298 — "if got := runOutcomes(t, reader); got[OutcomeDisabled] < 3 \|\| len(got) != 1 {"; internal/worker/due_test.go:327 — "if got := fake.scans.Load(); got != 1 {"; cmd/engram/worker_test.go:325 — "if got := httpStatus(t, http.MethodGet, base+"/livez"); got != http.StatusOK {" |  | 6 |
| The server role runs no job | MET | cmd/engram/worker.go:26 — ""github.com/seanb4t/engram/internal/worker""; cmd/engram/worker_serve_test.go:78 — "if files == 0 \|\| !slices.Equal(importers, []string{filepath.Join("cmd", "engram", "worker.go")}) {"; cmd/engram/worker_serve_test.go:89 — "if len(jobCalls) != 0 {" |  | 6 |
| A job writes only server-owned fields | MET | internal/worker/jobstore.go:24 — "type JobStore interface {"; internal/worker/jobstore.go:68 — "if !l.allowed(k) {"; internal/store/due.go:501 — "if !serverFieldKey(k) {"; internal/worker/model_test.go:164 — "if !reflect.DeepEqual(a, b) {"; internal/worker/model_test.go:168 — "if got := m.count(t); got != n {"; internal/worker/worker_test.go:281 — "if !errors.Is(err, ErrKeyNotAllowed) {"; internal/worker/due_test.go:225 — "if m.ArchivedAt != nil \|\| m.SupersededBy != nil {" |  | 6 |
| A job run never overlaps itself | MET | internal/worker/worker.go:104 — "gocron.WithSingletonMode(gocron.LimitModeReschedule),"; internal/worker/worker_test.go:183 — "if got := runs.Load(); got != 1 {"; internal/worker/worker_test.go:189 — "if got := most.Load(); got != 1 {" |  | 6 |
| A failed run does not stop the worker | MET | internal/worker/worker.go:175 — "opts.Metrics.Run(ctx, j.Name, OutcomeError, seconds)"; internal/worker/worker.go:176 — "opts.Logger.Error("worker job run failed", "job", j.Name, "err", err)"; internal/worker/worker_test.go:225 — "if got := e.get(id).DueNoticedKind; got != "revealed" {"; internal/worker/worker_test.go:233 — "if got := runOutcomes(t, reader); got[OutcomeError] != 1 \|\| got[OutcomeOK] < 1 {" |  | 6 |
| The worker runs once on request | MET | cmd/engram/worker.go:137 — "if workerOnce {"; cmd/engram/worker.go:138 — "if err := worker.RunOnce(cmd.Context(), jobs, opts); err != nil {"; cmd/engram/worker_test.go:277 — "if got := h.fake.stamps[c.ID][store.DueNoticedKindKey]; got != string(c.Kind) {"; cmd/engram/worker_test.go:287 — "if got := exitCodeFromError(err); got != exitUnavailable {" |  | 6 |
| The worker answers health probes | MET | cmd/engram/worker.go:217 — "if h.ok.Load() {"; cmd/engram/worker.go:225 — "http.NotFound(w, r)"; cmd/engram/worker_test.go:306 — "if got := httpStatus(t, http.MethodGet, base+"/readyz"); got != http.StatusServiceUnavailable {"; cmd/engram/worker_test.go:317 — "if got := httpStatus(t, http.MethodPost, base+"/mcp"); got != http.StatusNotFound {" |  | 6 |
| The worker stops cleanly | MET | internal/worker/worker.go:136 — "w.opts.Logger.Warn("worker job did not stop within the wait", "job", name, "timeout", w.opts.StopTimeout)"; internal/worker/worker.go:89 — "s, err := gocron.NewScheduler(gocron.WithClock(opts.Clock), gocron.WithStopTimeout(opts.StopTimeout))"; cmd/engram/worker_test.go:348 — "if out := h.logs.String(); strings.Contains(out, "did not stop within the wait") {"; cmd/engram/worker_test.go:363 — "if out := h.logs.String(); !strings.Contains(out, "job=due") \|\| !strings.Contains(out, "timeout=10ms") {" |  | 6 |
| Bad due settings stop the start | MET | internal/config/worker.go:45 — "d, err := ParseDurationRange(c.Due.Interval, DueIntervalFloor, DueIntervalCeiling)"; internal/config/validate.go:458 — "errs = append(errs, c.validateDue()...)"; cmd/engram/worker.go:87 — "if err := cfg.Flags.Validate(); err != nil {"; cmd/engram/worker_test.go:380 — "wantUsage(t, err, "ENGRAM_DUE_INTERVAL")"; cmd/engram/serve_flags_test.go:30 — "{"Lead above the ceiling", map[string]string{"ENGRAM_DUE_EXPIRY_LEAD": "721h"}, []string{"ENGRAM_DUE_EXPIRY_LEAD"}},"; cmd/engram/worker_test.go:371 — "wantUsage(t, err, "ENGRAM_FLAGS")" |  | 6 |
| The chart runs the worker only on request | MET | charts/engram/templates/worker.yaml:1 — "{{- if .Values.memory.worker.enabled }}"; charts/engram/templates/worker.yaml:15 — "replicas: 1"; charts/engram/templates/worker.yaml:50 — "{{- include "engram.containerEnv" . \| nindent 12 }}"; Taskfile.yaml:570 — "if helm template charts/engram \| grep -q 'name: memory-mcp-worker'; then"; Taskfile.yaml:579 — "for WANT in 'kind: Deployment' 'name: memory-mcp-worker' 'replicas: 1' 'type: Recreate' 'command: ["/engram"]' 'args: ["" |  | 6 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Every scope by default | cmd/engram/client_due_test.go: TestClientDue/Every scope by default | covered | pass | 6 |
| Unknown kind | cmd/engram/client_due_test.go: TestClientDue/Unknown kind | covered | pass | 6 |
| Nothing is due | cmd/engram/client_due_test.go: TestClientDue/Nothing is due | covered | pass | 6 |
| Acknowledge two records | cmd/engram/client_due_test.go: TestClientDue/Acknowledge two records | covered | pass | 6 |
| Snooze for a duration | cmd/engram/client_due_test.go: TestClientDue/Snooze for a duration | covered | pass | 6 |
| Snooze with both time flags | cmd/engram/client_due_test.go: TestClientDue/Snooze with both time flags | covered | pass | 6 |
| Snooze with no time flag | cmd/engram/client_due_test.go: TestClientDue/Snooze with no time flag | covered | pass | 6 |
| Done for a record of another caller | cmd/engram/client_due_test.go: TestClientDue/Done for a record of another caller | covered | pass | 6 |
| Read verb row | cmd/engram/golden_test.go: checkGolden of testdata/catalog.golden (related entry) | covered | pass | 6 |
| Delete row | cmd/engram/golden_test.go: checkGolden of testdata/catalog.golden (delete entry) | covered | pass | 6 |
| Fetch row | cmd/engram/catalog_test.go: TestCatalogFetchRow/Fetch row | covered | pass | 6 |
| Due done row | cmd/engram/catalog_test.go: TestCatalogDueRows/Due done row | covered | pass | 6 |
| Existing collection missing an index | internal/store/provision_test.go: TestEnsureSchemaLogsEachIndex; internal/store/due_test.go: TestEnsureIndexesDueKeys; internal/store/provision_test.go: TestQuantizationChangesLeaveRecordsUntouched | covered | pass | 6 |
| All indexes already present | internal/store/provision_test.go: TestEnsureSchemaLogsEachIndex (second provisioning); internal/store/store_test.go: TestEnsureIndexesCreatesShortIDIndex | covered | pass | 6 |
| A reminder comes due | internal/store/due_test.go: TestListDue/A reminder comes due | covered | pass | 6 |
| A handoff nears its expiry | internal/store/due_test.go: TestListDue/A handoff nears its expiry | covered | pass | 6 |
| A handoff passed its expiry | internal/store/due_test.go: TestListDue/A handoff passed its expiry | covered | pass | 6 |
| The lead boundary is inclusive | internal/store/due_test.go: TestListDue/The lead boundary is inclusive; TestPropertyDueKind | covered | pass | 6 |
| The expiry instant is expired | internal/store/due_test.go: TestListDue/The expiry instant is expired; TestPropertyDueKind | covered | pass | 6 |
| The reveal instant is revealed | internal/store/due_test.go: TestListDue/The reveal instant is revealed; TestPropertyDueKind | covered | pass | 6 |
| A pending record is not due | internal/store/due_test.go: TestListDue/A pending record is not due | covered | pass | 6 |
| A record with no window is never due | internal/store/due_test.go: TestListDue/A record with no window is never due | covered | pass | 6 |
| Another caller's shared record | internal/store/due_test.go: TestListDue/Another caller's shared record | covered | pass | 6 |
| An anonymous caller | internal/store/due_test.go: TestListDue/An anonymous caller; internal/server/model_due_test.go: TestModelDue | covered | pass | 6 |
| Another caller's private record | internal/store/due_test.go: TestListDue/Another caller's private record | covered | pass | 6 |
| Archived record | internal/store/due_test.go: TestListDue/Archived record | covered | pass | 6 |
| Superseded record | internal/store/due_test.go: TestListDue/Superseded record | covered | pass | 6 |
| Expired record | internal/store/due_test.go: TestListDue/Expired record | covered | pass | 6 |
| Due records in two scopes | internal/store/due_test.go: TestListDue/Due records in two scopes | covered | pass | 6 |
| One scope | internal/store/due_test.go: TestListDue/One scope | covered | pass | 6 |
| Handoffs only | internal/store/due_test.go: TestListDue/Handoffs only | covered | pass | 6 |
| Paging | internal/store/due_test.go: TestListDue/Paging | covered | pass | 6 |
| Noticed time | internal/store/due_test.go: TestListDue/Noticed time | covered | pass | 6 |
| Limit above the maximum | internal/server/due_test.go: TestDueTools/Limit above the maximum | covered | pass | 6 |
| Unknown kind | internal/server/due_test.go: TestDueTools/Unknown kind | covered | pass | 6 |
| Malformed cursor | internal/server/due_test.go: TestDueTools/Malformed cursor | covered | pass | 6 |
| Acknowledged reminder | internal/server/due_test.go: TestDueTools/Acknowledged reminder | covered | pass | 6 |
| Acknowledged record on request | internal/server/due_test.go: TestDueTools/Acknowledged record on request | covered | pass | 6 |
| A new kind shows the record again | internal/server/due_test.go: TestDueTools/A new kind shows the record again | covered | pass | 6 |
| Snooze a reminder for one day | internal/server/due_test.go: TestDueTools/Snooze a reminder for one day | covered | pass | 6 |
| Snooze an expiring handoff | internal/server/due_test.go: TestDueTools/Snooze an expiring handoff | covered | pass | 6 |
| Snooze up to the expiry | internal/server/due_test.go: TestDueTools/Snooze up to the expiry | covered | pass | 6 |
| Snooze past the expiry | internal/server/due_test.go: TestDueTools/Snooze past the expiry | covered | pass | 6 |
| Snooze an expired record | internal/server/due_test.go: TestDueTools/Snooze an expired record | covered | pass | 6 |
| Snooze a record that is not due yet | internal/server/due_test.go: TestDueTools/Snooze a record that is not due yet | covered | pass | 6 |
| Snooze an archived record | internal/server/due_test.go: TestDueTools/Snooze an archived record | covered | pass | 6 |
| The move of the reveal time fails | internal/store/due_test.go: TestMarkDueSnoozeFailure/The move of the reveal time fails | covered | pass | 6 |
| Done handoff | internal/server/due_test.go: TestDueTools/Done handoff | covered | pass | 6 |
| Done before the reveal | internal/server/due_test.go: TestDueTools/Done before the reveal | covered | pass | 6 |
| Mixed batch | internal/server/due_test.go: TestDueTools/Mixed batch | covered | pass | 6 |
| Acknowledge twice | internal/server/due_test.go: TestDueTools/Acknowledge twice | covered | pass | 6 |
| Done twice | internal/server/due_test.go: TestDueTools/Done twice | covered | pass | 6 |
| A record of another caller does not leak its id | internal/server/due_test.go: TestDueTools/A record of another caller does not leak its id | covered | pass | 6 |
| Done survives an update | internal/server/due_test.go: TestDueTools/Done survives an update | covered | pass | 6 |
| Acknowledge keeps the content | internal/server/due_test.go: TestDueTools/Acknowledge keeps the content | covered | pass | 6 |
| No ids | internal/server/due_test.go: TestDueTools/No ids | covered | pass | 6 |
| Too many ids | internal/server/due_test.go: TestDueTools/Too many ids | covered | pass | 6 |
| Unknown action | internal/server/due_test.go: TestDueTools/Unknown action | covered | pass | 6 |
| Snooze without a time | internal/server/due_test.go: TestDueTools/Snooze without a time | covered | pass | 6 |
| A time on another action | internal/server/due_test.go: TestDueTools/A time on another action | covered | pass | 6 |
| A malformed time | internal/server/due_test.go: TestDueTools/A malformed time | covered | pass | 6 |
| A time equal to now | internal/server/due_test.go: TestDueTools/A time equal to now | covered | pass | 6 |
| A time in the past | internal/server/due_test.go: TestDueTools/A time in the past | covered | pass | 6 |
| Noticed within one interval | internal/worker/due_test.go: TestDueJob/Noticed within one interval | covered | pass | 6 |
| A second run writes nothing | internal/worker/due_test.go: TestDueJob/A second run writes nothing | covered | pass | 6 |
| A new kind is noticed | internal/worker/due_test.go: TestDueJob/A new kind is noticed | covered | pass | 6 |
| An acknowledged record is still noticed | internal/worker/due_test.go: TestDueJob/An acknowledged record is still noticed | covered | pass | 6 |
| Same due records on both lanes | internal/server/due_connect_test.go: TestDueConnectParity/Same due records on both lanes | covered | pass | 6 |
| Cookie write without the CSRF token | internal/server/due_connect_test.go: TestDueConnectParity/Cookie write without the CSRF token | covered | pass | 6 |
| Due records elsewhere | cmd/engram/prime_test.go: TestPrimeDue/Due records elsewhere | covered | pass | 6 |
| Due records only in the spine scope | cmd/engram/prime_test.go: TestPrimeDue/Due records only in the spine scope | covered | pass | 6 |
| Acknowledged records do not count | cmd/engram/prime_test.go: TestPrimeDue/Acknowledged records do not count | covered | pass | 6 |
| A full page from the spine scope | cmd/engram/prime_test.go: TestPrimeDue/A full page from the spine scope | covered | pass | 6 |
| Many scopes | cmd/engram/prime_test.go: TestPrimeDue/Many scopes | covered | pass | 6 |
| The due read fails | cmd/engram/prime_test.go: TestPrimeDue/The due read fails | covered | pass | 6 |
| Primer in a repository with rules and memories | cmd/engram/prime_test.go: TestPrimeOrderAndOriginSource | covered | pass | 6 |
| Prime never waits for input | cmd/engram/prime_test.go: TestPrimeStdinNeverRead | covered | pass | 6 |
| The due line comes before the catalog line | cmd/engram/prime_test.go: TestPrimeDue/The due line comes before the catalog line | covered | pass | 6 |
| Piped output stays text | cmd/engram/prime_test.go: TestPrimeOutputFormats/piped output stays text | covered | pass | 6 |
| JSON on request | cmd/engram/prime_test.go: TestPrimeOutputFormats/json on request; TestPrimeLinkedWorktreeJSON | covered | pass | 6 |
| Unknown format | cmd/engram/prime_test.go: TestPrimeRejections/unknown output format | covered | pass | 6 |
| JSON carries the due count | cmd/engram/prime_test.go: TestPrimeDue/JSON carries the due count | covered | pass | 6 |
| No credential for a server that requires one | cmd/engram/prime_test.go: TestPrimeFailures/authentication | covered | pass | 6 |
| Server unreachable | cmd/engram/prime_test.go: TestPrimeFailures/unavailable | covered | pass | 6 |
| Deadline exceeded | cmd/engram/prime_test.go: TestPrimeFailures/deadline | covered | pass | 6 |
| No server configured | cmd/engram/prime_test.go: TestPrimeFailures/no server configured | covered | pass | 6 |
| An older server without the due read | cmd/engram/prime_test.go: TestPrimeDue/An older server without the due read | covered | pass | 6 |
| The due job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/The due job is enabled | covered | pass | 6 |
| No job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/No job is enabled | covered | pass | 6 |
| An unknown job name | cmd/engram/worker_test.go: TestWorkerCommand/An unknown job name | covered | pass | 6 |
| The flag is off by default | internal/worker/due_test.go: TestWorkerDueFlag/The flag is off by default; cmd/engram/worker_test.go: TestWorkerCommand/The flag is off by default | covered | pass | 6 |
| The flag turns off while the worker runs | internal/worker/due_test.go: TestWorkerDueFlag/The flag turns off while the worker runs | covered | pass | 6 |
| Serve ignores the job setting | cmd/engram/worker_serve_test.go: TestServeRunsNoJob/Serve ignores the job setting | covered | pass | 6 |
| A due job run leaves every other key as it was | internal/worker/model_test.go: TestModelWorkerJobLimit, TestModelDueJob (runJob); internal/worker/worker_test.go: TestJobStoreAllowlist; internal/store/due_test.go: TestStoreServerFieldKeys | covered | pass | 6 |
| An expired handoff is neither pruned nor archived | internal/worker/due_test.go: TestDueJob/An expired handoff is neither pruned nor archived | covered | pass | 6 |
| A slow run skips a tick | internal/worker/worker_test.go: TestWorkerScheduler/A slow run skips a tick | covered | pass | 6 |
| The store is down for one run | internal/worker/worker_test.go: TestWorkerScheduler/The store is down for one run | covered | pass | 6 |
| One pass for a cron schedule | cmd/engram/worker_test.go: TestWorkerCommand/One pass for a cron schedule | covered | pass | 6 |
| Store unreachable on a single pass | cmd/engram/worker_test.go: TestWorkerCommand/Store unreachable on a single pass | covered | pass | 6 |
| Ready after the store is up | cmd/engram/worker_test.go: TestWorkerCommand/Ready after the store is up | covered | pass | 6 |
| Not ready while the store is down | cmd/engram/worker_test.go: TestWorkerCommand/Not ready while the store is down | covered | pass | 6 |
| No other route | cmd/engram/worker_test.go: TestWorkerCommand/No other route | covered | pass | 6 |
| Signal during a run | cmd/engram/worker_test.go: TestWorkerCommand/Signal during a run | covered | pass | 6 |
| A run outlives the wait | cmd/engram/worker_test.go: TestWorkerCommand/A run outlives the wait | covered | pass | 6 |
| Interval below the floor | cmd/engram/worker_test.go: TestWorkerCommand/Interval below the floor; internal/config/worker_test.go: TestWorkerSettings/Interval below the floor | covered | pass | 6 |
| Lead above the ceiling | cmd/engram/serve_flags_test.go: TestServeFlagsExit/Lead above the ceiling; internal/config/worker_test.go: TestWorkerSettings/Lead above the ceiling | covered | pass | 6 |
| A bad flag configuration stops the worker | cmd/engram/worker_test.go: TestWorkerCommand/A bad flag configuration stops the worker | covered | pass | 6 |
| Bounds are accepted | cmd/engram/worker_test.go: TestWorkerCommand/Bounds are accepted; internal/config/worker_test.go: TestWorkerSettings/Bounds are accepted | covered | pass | 6 |
| Default install | Taskfile.yaml: chart:validate (default render holds no memory-mcp-worker) | covered | pass | 6 |
| Worker enabled | Taskfile.yaml: chart:validate (enabled worker Deployment checks) | covered | pass | 6 |
| The flag value reaches the worker | Taskfile.yaml: chart:validate (ENGRAM_FLAGS value in the worker document) | covered | pass | 6 |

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
- exit 1: `task lint:markdown && go test ./internal/server -run TestHintCodeDocs`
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
- exit 0: `go test -v ./internal/server -run TestDueTools && go test -v ./internal/store -run TestMarkDueSnoozeFailure`
- exit 0: `go test -v ./internal/store -run TestStoreServerFieldKeys && go test -v ./internal/worker -run TestJobStoreMethodSet`
- exit 0: `go test -v ./internal/store -run TestDueMarksSurviveStaleUpdate`
- exit 0: `go test -v ./cmd/engram -run TestPrimeDue`
- exit 0: `go test -v ./internal/worker -run TestDueJobBudget && go test -v ./cmd/engram -run TestWorkerCommand`
- exit 0: `task ui:build && git diff --exit-code internal/webauth/static/`
- exit 0: `task proto:gen && task skills:vendor && task lint`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Every[ _]scope[ _]by[ _]default$' # TestClientDue/Every scope by default`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Unknown[ _]kind$' # TestClientDue/Unknown kind`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Nothing[ _]is[ _]due$' # TestClientDue/Nothing is due`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Acknowledge[ _]two[ _]records$' # TestClientDue/Acknowledge two records`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Snooze[ _]for[ _]a[ _]duration$' # TestClientDue/Snooze for a duration`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Snooze[ _]with[ _]both[ _]time[ _]flags$' # TestClientDue/Snooze with both time flags`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Snooze[ _]with[ _]no[ _]time[ _]flag$' # TestClientDue/Snooze with no time flag`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientDue$/^Done[ _]for[ _]a[ _]record[ _]of[ _]another[ _]caller$' # TestClientDue/Done for a record of another caller`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogFetchRow$/^Fetch[ _]row$' # TestCatalogFetchRow/Fetch row`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogDueRows$/^Due[ _]done[ _]row$' # TestCatalogDueRows/Due done row`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestEnsureSchemaLogsEachIndex$' # TestEnsureSchemaLogsEachIndex`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestQuantizationChangesLeaveRecordsUntouched$' # TestQuantizationChangesLeaveRecordsUntouched`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestEnsureIndexesCreatesShortIDIndex$' # TestEnsureIndexesCreatesShortIDIndex`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]reminder[ _]comes[ _]due$' # TestListDue/A reminder comes due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]handoff[ _]nears[ _]its[ _]expiry$' # TestListDue/A handoff nears its expiry`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]handoff[ _]passed[ _]its[ _]expiry$' # TestListDue/A handoff passed its expiry`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^The[ _]lead[ _]boundary[ _]is[ _]inclusive$' # TestListDue/The lead boundary is inclusive`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^The[ _]expiry[ _]instant[ _]is[ _]expired$' # TestListDue/The expiry instant is expired`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^The[ _]reveal[ _]instant[ _]is[ _]revealed$' # TestListDue/The reveal instant is revealed`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]pending[ _]record[ _]is[ _]not[ _]due$' # TestListDue/A pending record is not due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^A[ _]record[ _]with[ _]no[ _]window[ _]is[ _]never[ _]due$' # TestListDue/A record with no window is never due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Another[ _]caller'"'"'s[ _]shared[ _]record$' # TestListDue/Another caller's shared record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^An[ _]anonymous[ _]caller$' # TestListDue/An anonymous caller`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Another[ _]caller'"'"'s[ _]private[ _]record$' # TestListDue/Another caller's private record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Archived[ _]record$' # TestListDue/Archived record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Superseded[ _]record$' # TestListDue/Superseded record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Expired[ _]record$' # TestListDue/Expired record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Due[ _]records[ _]in[ _]two[ _]scopes$' # TestListDue/Due records in two scopes`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^One[ _]scope$' # TestListDue/One scope`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Handoffs[ _]only$' # TestListDue/Handoffs only`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Paging$' # TestListDue/Paging`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestListDue$/^Noticed[ _]time$' # TestListDue/Noticed time`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Limit[ _]above[ _]the[ _]maximum$' # TestDueTools/Limit above the maximum`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Unknown[ _]kind$' # TestDueTools/Unknown kind`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Malformed[ _]cursor$' # TestDueTools/Malformed cursor`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledged[ _]reminder$' # TestDueTools/Acknowledged reminder`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledged[ _]record[ _]on[ _]request$' # TestDueTools/Acknowledged record on request`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]new[ _]kind[ _]shows[ _]the[ _]record[ _]again$' # TestDueTools/A new kind shows the record again`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]a[ _]reminder[ _]for[ _]one[ _]day$' # TestDueTools/Snooze a reminder for one day`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]an[ _]expiring[ _]handoff$' # TestDueTools/Snooze an expiring handoff`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]up[ _]to[ _]the[ _]expiry$' # TestDueTools/Snooze up to the expiry`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]past[ _]the[ _]expiry$' # TestDueTools/Snooze past the expiry`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]an[ _]expired[ _]record$' # TestDueTools/Snooze an expired record`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]a[ _]record[ _]that[ _]is[ _]not[ _]due[ _]yet$' # TestDueTools/Snooze a record that is not due yet`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]an[ _]archived[ _]record$' # TestDueTools/Snooze an archived record`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestMarkDueSnoozeFailure$/^The[ _]move[ _]of[ _]the[ _]reveal[ _]time[ _]fails$' # TestMarkDueSnoozeFailure/The move of the reveal time fails`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]handoff$' # TestDueTools/Done handoff`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]before[ _]the[ _]reveal$' # TestDueTools/Done before the reveal`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Mixed[ _]batch$' # TestDueTools/Mixed batch`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledge[ _]twice$' # TestDueTools/Acknowledge twice`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]twice$' # TestDueTools/Done twice`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]record[ _]of[ _]another[ _]caller[ _]does[ _]not[ _]leak[ _]its[ _]id$' # TestDueTools/A record of another caller does not leak its id`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Done[ _]survives[ _]an[ _]update$' # TestDueTools/Done survives an update`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Acknowledge[ _]keeps[ _]the[ _]content$' # TestDueTools/Acknowledge keeps the content`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^No[ _]ids$' # TestDueTools/No ids`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Too[ _]many[ _]ids$' # TestDueTools/Too many ids`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Unknown[ _]action$' # TestDueTools/Unknown action`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^Snooze[ _]without[ _]a[ _]time$' # TestDueTools/Snooze without a time`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]time[ _]on[ _]another[ _]action$' # TestDueTools/A time on another action`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]malformed[ _]time$' # TestDueTools/A malformed time`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]time[ _]equal[ _]to[ _]now$' # TestDueTools/A time equal to now`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueTools$/^A[ _]time[ _]in[ _]the[ _]past$' # TestDueTools/A time in the past`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^Noticed[ _]within[ _]one[ _]interval$' # TestDueJob/Noticed within one interval`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^A[ _]second[ _]run[ _]writes[ _]nothing$' # TestDueJob/A second run writes nothing`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^A[ _]new[ _]kind[ _]is[ _]noticed$' # TestDueJob/A new kind is noticed`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^An[ _]acknowledged[ _]record[ _]is[ _]still[ _]noticed$' # TestDueJob/An acknowledged record is still noticed`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueConnectParity$/^Same[ _]due[ _]records[ _]on[ _]both[ _]lanes$' # TestDueConnectParity/Same due records on both lanes`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDueConnectParity$/^Cookie[ _]write[ _]without[ _]the[ _]CSRF[ _]token$' # TestDueConnectParity/Cookie write without the CSRF token`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Due[ _]records[ _]elsewhere$' # TestPrimeDue/Due records elsewhere`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Due[ _]records[ _]only[ _]in[ _]the[ _]spine[ _]scope$' # TestPrimeDue/Due records only in the spine scope`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Acknowledged[ _]records[ _]do[ _]not[ _]count$' # TestPrimeDue/Acknowledged records do not count`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^A[ _]full[ _]page[ _]from[ _]the[ _]spine[ _]scope$' # TestPrimeDue/A full page from the spine scope`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^Many[ _]scopes$' # TestPrimeDue/Many scopes`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^The[ _]due[ _]read[ _]fails$' # TestPrimeDue/The due read fails`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeOrderAndOriginSource$' # TestPrimeOrderAndOriginSource`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeStdinNeverRead$' # TestPrimeStdinNeverRead`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^The[ _]due[ _]line[ _]comes[ _]before[ _]the[ _]catalog[ _]line$' # TestPrimeDue/The due line comes before the catalog line`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeOutputFormats$/^piped[ _]output[ _]stays[ _]text$' # TestPrimeOutputFormats/piped output stays text`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeOutputFormats$/^json[ _]on[ _]request$' # TestPrimeOutputFormats/json on request`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeLinkedWorktreeJSON$' # TestPrimeLinkedWorktreeJSON`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeRejections$/^unknown[ _]output[ _]format$' # TestPrimeRejections/unknown output format`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^JSON[ _]carries[ _]the[ _]due[ _]count$' # TestPrimeDue/JSON carries the due count`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^authentication$' # TestPrimeFailures/authentication`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^unavailable$' # TestPrimeFailures/unavailable`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^deadline$' # TestPrimeFailures/deadline`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeFailures$/^no[ _]server[ _]configured$' # TestPrimeFailures/no server configured`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestPrimeDue$/^An[ _]older[ _]server[ _]without[ _]the[ _]due[ _]read$' # TestPrimeDue/An older server without the due read`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^The[ _]due[ _]job[ _]is[ _]enabled$' # TestWorkerCommand/The due job is enabled`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^No[ _]job[ _]is[ _]enabled$' # TestWorkerCommand/No job is enabled`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^An[ _]unknown[ _]job[ _]name$' # TestWorkerCommand/An unknown job name`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerDueFlag$/^The[ _]flag[ _]is[ _]off[ _]by[ _]default$' # TestWorkerDueFlag/The flag is off by default`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^The[ _]flag[ _]is[ _]off[ _]by[ _]default$' # TestWorkerCommand/The flag is off by default`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerDueFlag$/^The[ _]flag[ _]turns[ _]off[ _]while[ _]the[ _]worker[ _]runs$' # TestWorkerDueFlag/The flag turns off while the worker runs`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeRunsNoJob$/^Serve[ _]ignores[ _]the[ _]job[ _]setting$' # TestServeRunsNoJob/Serve ignores the job setting`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDueJob$/^An[ _]expired[ _]handoff[ _]is[ _]neither[ _]pruned[ _]nor[ _]archived$' # TestDueJob/An expired handoff is neither pruned nor archived`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerScheduler$/^A[ _]slow[ _]run[ _]skips[ _]a[ _]tick$' # TestWorkerScheduler/A slow run skips a tick`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestWorkerScheduler$/^The[ _]store[ _]is[ _]down[ _]for[ _]one[ _]run$' # TestWorkerScheduler/The store is down for one run`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^One[ _]pass[ _]for[ _]a[ _]cron[ _]schedule$' # TestWorkerCommand/One pass for a cron schedule`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Store[ _]unreachable[ _]on[ _]a[ _]single[ _]pass$' # TestWorkerCommand/Store unreachable on a single pass`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Ready[ _]after[ _]the[ _]store[ _]is[ _]up$' # TestWorkerCommand/Ready after the store is up`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Not[ _]ready[ _]while[ _]the[ _]store[ _]is[ _]down$' # TestWorkerCommand/Not ready while the store is down`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^No[ _]other[ _]route$' # TestWorkerCommand/No other route`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Signal[ _]during[ _]a[ _]run$' # TestWorkerCommand/Signal during a run`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^A[ _]run[ _]outlives[ _]the[ _]wait$' # TestWorkerCommand/A run outlives the wait`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Interval[ _]below[ _]the[ _]floor$' # TestWorkerCommand/Interval below the floor`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestWorkerSettings$/^Interval[ _]below[ _]the[ _]floor$' # TestWorkerSettings/Interval below the floor`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestServeFlagsExit$/^Lead[ _]above[ _]the[ _]ceiling$' # TestServeFlagsExit/Lead above the ceiling`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestWorkerSettings$/^Lead[ _]above[ _]the[ _]ceiling$' # TestWorkerSettings/Lead above the ceiling`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^A[ _]bad[ _]flag[ _]configuration[ _]stops[ _]the[ _]worker$' # TestWorkerCommand/A bad flag configuration stops the worker`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestWorkerCommand$/^Bounds[ _]are[ _]accepted$' # TestWorkerCommand/Bounds are accepted`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestWorkerSettings$/^Bounds[ _]are[ _]accepted$' # TestWorkerSettings/Bounds are accepted`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogGolden$' # checkGolden of testdata/catalog.golden`

## Dropped

None.

## Lens notes

- verify: Verification run 15 (task lint:markdown && go test ./internal/server -run TestHintCodeDocs) exited 1. No test named TestHintCodeDocs exists in the repository (the hint-code doc tests are TestParseHintCodeTable and TestErrorsDocHintCodesMatchArgErrorConstants in internal/server/hintcodedocs_test.go), so the go test half of task 3.6's verify step matches no test and cannot fail; the exit 1 came from the markdown half. Runs 3, 26 and 33 pass task lint:markdown and the full suite, which includes the real hint-code doc tests. Task 3.6 covers no requirement of this batch.
- verify: The due ack row (read_only false, destructive false, idempotent true, open_world false) is pinned only by the catalog golden; no named subtest reads it.
- verify: verification-runs.txt records exit codes only. The internal/store tests skip without Qdrant unless ENGRAM_REQUIRE_QDRANT is set, so exit 0 of runs 5 and 6 does not by itself show that TestEnsureIndexesDueKeys and TestEnsureSchemaLogsEachIndex ran instead of skipping. Store the -v output (PASS vs SKIP lines) with each run.
- verify: The one failed run (task lint:markdown && go test ./internal/server -run TestHintCodeDocs, task 3.6, Covers: none) belongs to no requirement of this batch and is left to batch 1.
- verify: Every named test of this batch ran and passed in the recorded runs: TestPropertyDueKind (run 7), TestListDue with all 21 subtests (run 8), TestDueTools with all 31 subtests (run 11), TestModelDue (run 13) and TestMarkDueSnoozeFailure (run 27), each against a Qdrant test container, none skipped.
- verify: The noticed-kind half of the THEN of 'The move of the reveal time fails' is vacuous in TestMarkDueSnoozeFailure: the fixture acknowledges but never stamps a noticed kind. The scenario's GIVEN names only an acknowledgement, so the row stays covered. That snooze clears the noticed keys is asserted by the snooze step of TestModelDueJob (internal/worker/model_test.go:221).
- verify: The scenarios of the due read are asserted at Store.ListDue (TestListDue), and the list_due core (deps.listDue) is asserted by TestModelDue and TestDueTools. The MCP handler at internal/server/tools.go:3367 only passes its arguments to d.listDue.
- verify: Outside this batch: run 15 (task lint:markdown && go test ./internal/server -run TestHintCodeDocs) exited 1. Its log shows 'no tests to run', and no func TestHintCodeDocs exists in internal/server, so the docs check of task 3.6 matches no test.
- verify: Verification run 15 (task lint:markdown && go test ./internal/server -run TestHintCodeDocs) is recorded with exit 1, but its log shows lint success and 'ok ... [no tests to run]': no func TestHintCodeDocs exists at head, so the verify command of task 3.6 runs no test. It belongs to no requirement of batch 4; batch 1 owns rows outside the requirements.
- verify: TestDueJob/Noticed within one interval asserts the THEN (due_noticed_kind revealed, due_noticed_at at or after not_before) but drives the WHEN with tickUntil, which accepts a run after up to 1000 one-minute ticks; it bounds no upper limit on due_noticed_at. The interval itself is pinned by the cmd/engram test 'The due job is enabled'.
- verify: Grades rest on runs 11, 13, 14, 17, 18 and 27 (exit 0), whose logs show the named subtests as PASS with no SKIP.
- verify: The one failed verification run (task lint:markdown && go test ./internal/server -run TestHintCodeDocs, task 3.6) belongs to the list_due and mark_due docs, which no requirement of this batch covers; another batch must weigh it.
- verify: TestPrimeFailures/authentication, unchanged by the diff, asserts exit 3 and empty stdout but not the stderr text; exit 3 is the authentication class, so the row is graded covered.
- verify: The acknowledged-record scenario rests on the server default of ListDue: the primer passes include_acknowledged false (asserted at prime_test.go:701) and the stub filters as the server does.
- verify: Verification run 15 (task lint:markdown && go test ./internal/server -run TestHintCodeDocs) failed. It covers task 3.6, the tools reference docs, which belongs to no requirement of this batch; the batch that grades its requirements or the unmatched rows should read it.
- verify: cmd/engram/worker_test.go TestWorkerCommand/The flag is off by default asserts zero scans after a shutdown on the real clock, so it can pass if the shutdown lands before the first run. The scenario rests on TestWorkerDueFlag, which builds the real flag client with flags.New and asserts zero store scans and only disabled outcomes over three runs.
- verify: unlisted-edge: a non-empty ENGRAM_WORKER_LISTEN_ADDR that cannot be bound is rejected (exit 2) only at net.Listen in cmd/engram/worker.go, after workerNewStore has opened the store; ValidateWorker checks only that it is not empty.
- verify: Every row of prior.json is closed (resolved); none is raised again. The earlier static-scan, interval, store-down and serve-exit test gaps (R-21, R-22, R-23, R-26, R-27, R-28, R-31, R-32) are fixed at head.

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
| R-14 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","7. Integration"],"- [ ] 7.1 Enable the worker and turn `worker.due` on in a dev deployment."] | resolved | resolved in round 4 from fixed 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  | severity? should-fix 0.73 | ver-1.2: Task 7.1 is not done: the dev deployment check of the worker, the due stamp and the primer line is not recorded on #1078.; ver-5.1: Task 7.1 is not done: the dev deployment check of the worker and the due line is still open in tasks.md. |
| R-15 | 3 | 4 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I6: `mark_due` writes only the keys of its action. Enforced: `internal/server/due.go`. Test: `TestModelDue`."] | resolved | resolved in round 4 from fixed 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  | severity? should-fix 0.61 | I6 gives internal/server/due.go as its Enforced path, but that file only passes the action through to d.st.MarkDue. The key set of each action is chosen and written in Store.MarkDue in internal/store/due.go. |
| R-16 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","7. Integration"],"7.1 Enable the worker and turn `worker.due` on in a dev deployment."] | resolved | resolved in round 4 from fixed 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  |  | Task 7.1, the dev-deployment check of the due job and the primer line, is not done. |
| R-17 | 3 | 4 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I5: A due job run after a run with no record change writes nothing. Enforced: `internal/worker/due.go`. Test: `TestModelDueJob`."] | resolved | resolved in round 4 from fixed 5ea8d0be16150a1b5bd0d1fe297bef83a63a667e | 3 |  | severity? should-fix 0.81 | I5 names internal/worker/due.go as its enforcement, but the check that keeps a repeat run from writing (must_not due_noticed_kind equal to the kind, in the scan filter and the write guard) lives in internal/store/due.go. worker/due.go only calls ScanDueUnnoticed and DueUnnoticedMatch, so a change to the store filter breaks I5 with no edit to the named path. |
| R-18 | 3 | 4 | blocker | in-change | wrong-behaviour | ["path","cmd/engram/prime.go",315] | resolved | resolved in round 4 from fixed 8145bc87f3d1577397d2738e1b872cccc190089a | 3 |  | severity? should-fix 0.76 | fetchPrimeDue reads one page of 1000 due records across every scope, newest first, and only then drops the spine and overlay records. When the caller has 1000 or more unacknowledged due records in the spine and overlay scopes that are newer than those elsewhere, the page holds none of the other-scope records, Count stays 0 and the primer omits the due line although records are due in other scopes. The design's Not covered lists only more than 1000 due records in other scopes, not this case. |
| R-19 | 3 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/cli-memory-verbs/spec.md","Requirement: Every new verb is catalogued with its blast radius"],"`engram catalog` SHALL list each verb in this capability with a blast radius that holds for"] | resolved | resolved in round 4 from fixed 2e054f8d188e64f5b629086011c77d06338e7441 | 3 |  |  | The catalog row of `due snooze` says idempotent: true, but `engram due snooze <id> --for 2h` computes until from the clock, so a repeat of the same invocation moves not_before again. The requirement asks for a blast radius that holds for every invocation, and lists only `due ack` and `due done` of the due verbs as idempotent. |
| R-20 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/server/due_test.go",350] | resolved | resolved in round 4 from fixed 2c28fe0aafb32d24fa09c4fecc711b1829391085 | 3 |  |  | The scenario 'Acknowledge keeps the content' says every payload key except due_ack_kind and due_ack_at stays the same. The test compares only the subset of keys in equalMemories: no category, source, created_at, short_id, actor, schema_version, access_count or last_accessed_at. If acknowledge went through Store.Update, the whole-payload write would bump access_count and last_accessed_at, and this test would still pass. TestModelDue checks an even smaller subset. |
| R-21 | 3 | 4 | should-fix | in-change | false-test | ["path","cmd/engram/worker_serve_test.go",23] | resolved | resolved in round 4 from fixed 5ce1d4d0da70aa8881dbe57e18273cff2b826714 | 3 |  |  | TestServeRunsNoJob only parses the files of cmd/engram. A job wired into serve through internal/server (where the serve background pools live, reached by server.Register) passes it, so the test cannot fail for the scenario's reason in that case. Behaviour at head holds: only cmd/engram/worker.go imports internal/worker. |
| R-22 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/worker/worker_test.go",194] | resolved | resolved in round 4 from fixed fa8f84918a79dbb252f06c9d6da7378fbccda242 | 3 |  |  | The test of 'The store is down for one run' uses a countingStore with no backend and no records, so it never checks that the next run stamps the due records. It passes nil metrics, so no test asserts the run is counted with the outcome error, which the requirement names. |
| R-23 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/config/worker_test.go",40] | resolved | resolved in round 4 from fixed c075b16066a3e6a5b6996ea7c4d0a6208787a9d1 | 3 |  |  | The scenario 'Lead above the ceiling' is about engram serve exiting 2, but its only test calls Config.Validate in internal/config and checks the message. No test runs engram serve with ENGRAM_DUE_EXPIRY_LEAD=721h or asserts exit 2. The code path holds at head (Validate in buildDepsFromEnv, classifyOperatorErrConstruction maps it to usage). |
| R-24 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The owner verbs change only their own keys"] | resolved | resolved in round 4 from fixed 2c28fe0aafb32d24fa09c4fecc711b1829391085 | 3 |  |  | the requirement 'The owner verbs change only their own keys' is PARTIAL: 'Done survives an update' holds and its test asserts it. The code of 'Acknowledge keeps the content' is right: a partial SetPayload of the two ack keys. But its only tests, TestDueTools and TestModelDue, compare a subset of the payload where the THEN names every payload key (ver-1). |
| R-25 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Primer output format"] | resolved | resolved in round 4 from fixed 8145bc87f3d1577397d2738e1b872cccc190089a | 3 |  |  | the requirement 'Primer output format' is PARTIAL: Scenario 'JSON on request' has the THEN clause 'the document holds the overlay scope and its source, for a clone that has one'. The code renders s.overlay, but the only JSON test runs in a primary checkout and asserts overlay is null; no test runs --output json in a linked worktree. Add a subtest that does and asserts overlay {scope: <spine>:ws:feat, source: linked_worktree}. The other three scenarios are covered. |
| R-26 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The server role runs no job"] | resolved | resolved in round 4 from fixed 5ce1d4d0da70aa8881dbe57e18273cff2b826714 | 3 |  |  | the requirement 'The server role runs no job' is PARTIAL: The behaviour holds at head (only cmd/engram/worker.go imports internal/worker), but the only test is a static scan of cmd/engram that a job wired through internal/server would pass (ver-2). |
| R-27 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A failed run does not stop the worker"] | resolved | resolved in round 4 from fixed fa8f84918a79dbb252f06c9d6da7378fbccda242 | 3 |  |  | the requirement 'A failed run does not stop the worker' is PARTIAL: The code logs, counts and reschedules, but the scenario test has no due record, so 'the next run stamps the due records' is not asserted, and no test asserts the error outcome (ver-3). |
| R-28 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Bad due settings stop the start"] | resolved | resolved in round 4 from fixed c075b16066a3e6a5b6996ea7c4d0a6208787a9d1 | 3 |  |  | the requirement 'Bad due settings stop the start' is PARTIAL: Worker scenarios hold and are tested end to end, but 'Lead above the ceiling' names engram serve exiting 2 and its only test checks Config.Validate, not the serve exit code (ver-4). |
| R-29 | 4 | 5 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I8: While `worker.due` resolves to off, a due job run makes no store call. Enforced: `internal/worker/due.go`. Test: `TestWorkerDueFlag`."] | resolved | resolved in round 5 from fixed 7c11cf5dc51efc8d3d112b520b2878a1cb8688a6 | 4 |  | severity? should-fix 0.76 | I8 names internal/worker/due.go as its enforcement, but due.go reads no flag. The check that makes a run with worker.due off do no store call is in run() of internal/worker/worker.go, so a change there breaks I8 with no edit to the named path. |
| R-30 | 4 | 5 | should-fix | in-change | false-test | ["path","internal/server/model_due_test.go",267] | resolved | resolved in round 5 from fixed bb856d118af6f82312820e9a285c3460af9553a4 | 4 |  |  | TestModelDue is the named test of I6 (mark_due writes only the keys of its action), but its per-record check compares a subset of keys: no summary, due_ack_at, due_noticed_kind, due_noticed_at, source, category, created_at or short_id. If done or snooze also wrote one of those keys, TestModelDue passes, and no other test compares the whole payload for done or snooze (only acknowledge has a raw payload comparison in TestDueTools). |
| R-31 | 4 | 5 | should-fix | in-change | false-test | ["path","cmd/engram/worker_test.go",228] | resolved | resolved in round 5 from fixed c1268adf2884b10da64ccf7906b032b9beac73bd | 4 |  |  | The test of 'The due job is enabled' accepts a second run after up to 1000 one-minute ticks, so it passes when ENGRAM_DUE_INTERVAL is ignored and the job runs every hour or any interval under 1000 minutes. The THEN names the job's interval. |
| R-32 | 4 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The worker runs only the jobs that the operator enables"] | resolved | resolved in round 5 from fixed c1268adf2884b10da64ccf7906b032b9beac73bd | 4 |  |  | the requirement 'The worker runs only the jobs that the operator enables' is PARTIAL: 'No job is enabled' and 'An unknown job name' hold and are tested end to end with no store call. 'The due job is enabled' holds in code, but its only test accepts a second run after up to 1000 ticks, so it does not check the interval (ver-2). |
| R-140 | 6 | 6 | blocker | in-change | unmet-requirement | ["artifact",["review","unmatched-failure"],"task lint:markdown && go test ./internal/server -run TestHintCodeDocs"] | fixed | fd78b04cd8d17f3a38da51c88a1f211ae73cc28a | 6 |  |  | a verification run failed and matches no matrix row: exit 1 |

## Reviewed files

| path | content |
|---|---|
| .github/workflows/ci.yaml | 25d76e092f64d2d821f401050fff115c90742d72 |
| .github/workflows/deep-test.yaml | 5e8e6442765e618d76f0dcf65a7030f0cf99d014 |
| .github/workflows/docs-site.yaml | 58292b1523b7e5c6b63d6aa0f17df54b6e01f575 |
| .github/workflows/release.yaml | 4c6b09ee3f1570e26b5984cb58320fff020d36d7 |
| CLAUDE.md | 49d0d81c91ea2624eb0d3c6070e5e9eafa7a7581 |
| Taskfile.yaml | 1794d0cd9f0cd60a93463853f58ebee3d3933102 |
| charts/engram/templates/_helpers.tpl | cd7f060ce913336ead95fe7f542ca2eaf56f8ed0 |
| charts/engram/templates/worker.yaml | 0d1746ad6d6f1560313ba3fcd12090cecc7485f2 |
| charts/engram/values.yaml | 6bf4ccfa4a97c73ad4d93e870c08be11091cf966 |
| cmd/engram/catalog_test.go | a7b17c4ecc56b96034549cfed94ef6a6af7c1a29 |
| cmd/engram/client_archive.go | a0f076165ade0c69457a06b880d1964545ff3299 |
| cmd/engram/client_common.go | d14ae4eca944c568a2c9f664120e4aac978ac26c |
| cmd/engram/client_delete.go | 1ef5433b9bcfe7307b852629417ae11ffe2b3229 |
| cmd/engram/client_discovery_research_test.go | f903c1c3d6212b4a302b11b8d1add1a8e3b0460f |
| cmd/engram/client_due.go | c9f3905f5de0e70e96195a4483c0ead7212c57a2 |
| cmd/engram/client_due_test.go | 35727274cf1c6fc6d3b026ee4cbc8d3a7b60ce78 |
| cmd/engram/client_get.go | f04e1a04cc384c2db90876bde7814e2bf8a3ce2c |
| cmd/engram/client_related.go | f1fe1ff97bbc03e5c0014aafc4638fc314bdf117 |
| cmd/engram/client_search_discovery.go | 02c0be8dd7e83e692cebda2675a5f46caa1d22b0 |
| cmd/engram/client_store_discovery.go | d84bb70a8b4fc72eb013c73c56ae51a8ed4ba530 |
| cmd/engram/client_supersede.go | 2ec08eb1b3b61f04b4d01d62caa1378029f47883 |
| cmd/engram/client_tier_test.go | 76b88626b35c686628202668005943575c38c82e |
| cmd/engram/client_update.go | 766a0667768a49304a7e548c244313396584ff6b |
| cmd/engram/client_writes_test.go | 27f77d8bc55da85b7d08969a7bdfb16ff5e1e918 |
| cmd/engram/clienttest_test.go | d64e26d276a3616208f9515627191a1719c4311d |
| cmd/engram/cmdwalk.go | 74386e5f76288aae904ed350dc352e478282632b |
| cmd/engram/cmdwalk_test.go | adb390cbef451123edf4d82e0cf5fa05f93a8920 |
| cmd/engram/destructive_test.go | b0328d2ed1d863af65139f49c5e9363e9fda8fa9 |
| cmd/engram/operator_output_test.go | 2935ab826f0d126c2a5e78551a2cb8be7c6d09f1 |
| cmd/engram/prime.go | 62bd5a87e4c1d1b8d2d02cbd6249b12c04071786 |
| cmd/engram/prime_test.go | 9d7273552ee2f81a88c21430a51c9606f9aa058e |
| cmd/engram/root.go | dbb81cb204d9f8848df7805bee0528c4d8016476 |
| cmd/engram/serve_flags_test.go | ad8ee4c931d17a220aeb3eb681b855bb56c33997 |
| cmd/engram/surfaces_test.go | 29dd0d23bec34c43eec3ac4e0e168b65c49f7b4a |
| cmd/engram/testdata/catalog.golden | f27f00f932404e21bb5111f37fd8c04a09bb38f6 |
| cmd/engram/testdata/help.golden | da3e89a648995a1e1ef3b041300b62c7326fc7d6 |
| cmd/engram/worker.go | 28f338ba9db45f80eeb94771f6b950e31ccabe34 |
| cmd/engram/worker_serve_test.go | 08f0cebd14e7150e2cf4624b24163c8ef4c51c2f |
| cmd/engram/worker_test.go | 9a0a5b0ca014e98ca4c4bb74ba8cb77c7565b4da |
| docs-site/package.json | ad8e2510ae7160563097f670d363cb798ce2a618 |
| docs-site/pnpm-lock.yaml | 0e56fca10f79b63a5b17ef6d7bb0520b74418b62 |
| docs-site/src/content/docs/guides/cli.md | 343d89fe1fc0e3ae20971cb32493f72f1fae46ff |
| docs-site/src/content/docs/guides/configure.md | ab55fe14fb9a3aa2c5b4f05ce4f0098820a9ac7d |
| docs-site/src/content/docs/guides/deploy.md | 1f49ace296385b4856eced7973dcc992318d147a |
| docs-site/src/content/docs/reference/errors.md | d94fc11610269d1e477c1dadd6c6e1caedc62d73 |
| docs-site/src/content/docs/reference/flags.md | e00b1baad7ed281bc30228337707d2d12464a9ca |
| docs-site/src/content/docs/reference/memory-record.md | 9e05ed6449f52b9f2370ae6919d8e69e9fe9e490 |
| docs-site/src/content/docs/reference/tools.md | 9353757e77925becf2116f925f063909c15dd3f9 |
| gen/go/engram/v1/engram.pb.go | 9ea8825c02e8e71e5e57770d434a4f225d1ec4a1 |
| gen/go/engram/v1/engramv1connect/engram.connect.go | 92f09839775456b0f4d3182b18223724bc22519c |
| gen/ts/engram/v1/engram_pb.ts | 68f44355ec4b5cce1cb4632dfcde69392eef7bae |
| go.mod | adb5a64c62900672510c069a1b9d2bb2d74e1de2 |
| go.sum | 01c6bc4ef177b911115e3bb2c8454376a0d1a6cd |
| internal/config/config.go | 85f26809bad2e44f59346af7193c43cbf2b73a89 |
| internal/config/discovery.go | 723879b61d159115f60bec265acd5f9c13d9addc |
| internal/config/discovery_test.go | 58ef847cb01deb35cbcbf94b1d2001189e12b56b |
| internal/config/registry.go | d7ee954c42562dc410287741a9a9828f5c3f7fd9 |
| internal/config/validate.go | 228f66d43adadd3a569cfec84efeba5df28a04a8 |
| internal/config/worker.go | ef5b4f3f2e96f660447b9c9434e04e40279ff64f |
| internal/config/worker_test.go | 52489ac1dce4bee377178e53e6e2153763fc08a5 |
| internal/e2e/boot_test.go | 3d3389938990f143ad41d6595749e9711302c3cf |
| internal/flags/registry.go | 6df9cabe0de2f814cf37d52e4a930e6a8d68edb2 |
| internal/retrievaleval/retrieval_eval_test.go | afe008a7adb359e5841b7b5e32ef1384d74be128 |
| internal/server/conditionalsweep_test.go | a868f356c2631537fee665dea97d75c74cd72765 |
| internal/server/connect_discovery_research_test.go | 8b58625be48cd68028c7de86e36740e05c070503 |
| internal/server/connectapi.go | 17f04d50faf2544cec19090d4ac5977c5f657c07 |
| internal/server/connectapi_parity_test.go | 0fea8dac0500d852b7d82dae8f5014c9418b541a |
| internal/server/connectcsrf.go | 86b2c7b6e0c116e0044e876ebe92d552719a36fe |
| internal/server/connectcsrf_test.go | 1a65937176b1253908358d4cd9c9f56b438495f3 |
| internal/server/connectdescriptor_test.go | 59ee3efbf0e159953416e3779218c21c15b57208 |
| internal/server/connecterror.go | 6a36e78f8f5a0ee3954678ba368f4578d3e3e2ef |
| internal/server/discoverynotes.go | c7e5dc0e45244b97028793d6521e2284f4b999cd |
| internal/server/discoverynotes_embed_test.go | e0d39c0a41446561df0066a0c276cc3d4e4bc9da |
| internal/server/discoverynotes_origin_test.go | 816a6c82e3d8c4617a3e10a51cab63712f085ea9 |
| internal/server/discoverynotes_recall_test.go | 755b4c6dfc2426c28b24637545a8c6c66367306e |
| internal/server/discoverynotes_test.go | afb8b5a4f5bfe0b674678976e93c30c3b4cffe3f |
| internal/server/due.go | f526f558be9c207f6236120e91e57b8b1ac13a84 |
| internal/server/due_connect_test.go | 2c3909f8fceee32da4e9bf57734666aeb48a1a91 |
| internal/server/due_fuzz_test.go | 146b91590eb58b762bf3c7aa74231737b9194591 |
| internal/server/due_test.go | 8e6d2541c80f60b0fd7e19e497cdb3fbf1b1224e |
| internal/server/fakestore_test.go | 2e67a97bca5691b38d919cfbf579deab5e5da8d6 |
| internal/server/fetch.go | 24d10af7b9c3b9c10a0062a2140ca5acdbfc57ca |
| internal/server/identity.go | c6d7d39004cd9f8efc29b2f8d3294a052fabdfa9 |
| internal/server/model_derived_test.go | 953d01bb623c4e60b13820196729e92c271f65ec |
| internal/server/model_due_test.go | bf55637b60ca21711046e76f8c554fecf6462ad1 |
| internal/server/protoconv.go | 12c583fd7752d4761c81b7ef7746cbbe5431027a |
| internal/server/registertools_test.go | c87e7e8abb09b9c1214e09c3bb654321d89cd370 |
| internal/server/rules.go | d3a6d1e4f8364ca2b288f2e570dc3a369d950378 |
| internal/server/schemarequired_test.go | 81536c9fb31f56c97184490424ad814990a54232 |
| internal/server/store_iface.go | e47c53bf49218e5c136255f709532e07d91381e7 |
| internal/server/summary.go | ad9d581574221c87ab5bdfc2ad7357edfd6cfb34 |
| internal/server/supersedepreview.go | f8c373d2737b6d69e4e24a5fac32c376b9e050ec |
| internal/server/tools.go | 116c6aba9099b21722b0991538c54e12500d2fad |
| internal/server/tools_test.go | 59b55809e9f86070405da7fb18fc430fb22afefa |
| internal/skills/data/curating-memory/SKILL.md | 917d7394da9788611fc252c255590a515886c336 |
| internal/skills/data/discovering/SKILL.md | 6d1b70cdda5765ccd2c1955dce6c55181932bc45 |
| internal/store/boundedread.go | d495e42616f59999bbac2fbaea7882a5acdb8071 |
| internal/store/boundedread_oversized_test.go | ffac96ae3c0783271299b234ad5f7ca77017f31b |
| internal/store/boundedread_test.go | 4ac87a463b55a462f60b3dc78991ead407df306c |
| internal/store/collectionprefix_conformance_test.go | 50d0eb0b995e9be49755f6ea3fd59b743d92e7b9 |
| internal/store/discoverypayload_test.go | a1565af816a4ab5ef2590abce310ecbfef6de942 |
| internal/store/due.go | 30aff419e000ff59700e3df996d48c33a1e8be80 |
| internal/store/due_bench_test.go | 8f0446279cb372edf18b42693ac2132d825169bd |
| internal/store/due_test.go | d878c3d64307d9b812147dec12e829ee6e0f46b5 |
| internal/store/embedtext_test.go | b82d5f5d1f2296af6ca7708be3cdf1cb6b242dbe |
| internal/store/listtags.go | 4dac08e681a7f2803033831d3b6c72bf9490c843 |
| internal/store/origin_test.go | 066078e836a03ff615131d1b7ab60a2d533bcf06 |
| internal/store/provision_test.go | 1b644b41eb5804accd3e3c292c688de9001d0dff |
| internal/store/reindex_test.go | 03f200bffdfa8ee01a71e69cd230e2f2a8f504a8 |
| internal/store/relatedmemories.go | 2ab40833f9929ba1957eba929117ab58e7f0b71a |
| internal/store/schemaversion_compat_test.go | 30d71e70824f7da5624f957694a3b889f6bb5d24 |
| internal/store/schemaversion_recallgate_test.go | 56e3ff58a3c327b8fcacfe9246027e488341a5f8 |
| internal/store/schemaversion_stamp_gate_test.go | b975696609763564e8f14da8700b038527d48aff |
| internal/store/spine.go | 6363e976d91981a5857da381d6a317115a9cc398 |
| internal/store/store.go | 5b8f606620b6358760801c20003c675520e06f12 |
| internal/store/store_test.go | d689267fe3a39d9e789c23a4a9e49a8b54623682 |
| internal/surfaces/conformance_test.go | 592203a5aa296e3f1f2af8e973e44383506e95d6 |
| internal/surfaces/normalize_test.go | 5d765a407fa22f1ec0afa17961934efcfdf36ebe |
| internal/surfaces/rules.go | e045d298b46b449c40dfbcefbb9a50f501af1587 |
| internal/surfaces/surfaces.go | 251dd23d120357d4f7201badf2d0aa06305b7f59 |
| internal/surfaces/toolclass.go | 8a8e4f6a63ec368332bfca473000c2e6abd13d19 |
| internal/surfaces/toolclass_test.go | c19d1996301cfc90c6df10e6ddae76b42f0072d6 |
| internal/telemetry/metrics.go | 733a5324a8fbf3cbc6dc55d53d9bc6b5462e60e3 |
| internal/webauth/static/_app/immutable/assets/ResultsList.DMPzEmWz.css | d12a1bcf29fa8b2d373939d757d1c8f840549c37 |
| internal/webauth/static/_app/immutable/assets/ResultsList.DnbcuNDu.css | absent |
| internal/webauth/static/_app/immutable/chunks/9o6UifQi.js | absent |
| internal/webauth/static/_app/immutable/chunks/B1x476ur.js | absent |
| internal/webauth/static/_app/immutable/chunks/B1zMKrDi.js | absent |
| internal/webauth/static/_app/immutable/chunks/B57HkGc5.js | 4dcafbb1a1a759ade751afad3ea78533d5aefee6 |
| internal/webauth/static/_app/immutable/chunks/B5b-NCY3.js | cca453cc141b20a5fe201a2127128055cb847ef9 |
| internal/webauth/static/_app/immutable/chunks/B6kK6vGK.js | 93eab7a86ee87474ac36354879395326cbac85b4 |
| internal/webauth/static/_app/immutable/chunks/B7K_CZAd.js | 47c7d39fcb8cb058db4789bc32647cd81ab3af93 |
| internal/webauth/static/_app/immutable/chunks/BDJH0yL9.js | absent |
| internal/webauth/static/_app/immutable/chunks/BGu6xFSc.js | cc8a4849ea6adb25458a39d6cb91fad63667cefd |
| internal/webauth/static/_app/immutable/chunks/BHZqx7aN.js | 3e0f521f119078d482a095b9589ec11235637da1 |
| internal/webauth/static/_app/immutable/chunks/BTEFphKQ.js | ca5a3ffe6a957a90c9e2d12babd8c854db788a76 |
| internal/webauth/static/_app/immutable/chunks/BXa3eCfG.js | absent |
| internal/webauth/static/_app/immutable/chunks/BZ_narA2.js | 71b5c0ec2bd548d706610c18f3352efaab8b2e42 |
| internal/webauth/static/_app/immutable/chunks/BaqMLhrR.js | absent |
| internal/webauth/static/_app/immutable/chunks/BnW9ZI-X.js | absent |
| internal/webauth/static/_app/immutable/chunks/Bss-PKFp.js | 99f2321b7d2a8f61150c5f9ffd48f768f332d717 |
| internal/webauth/static/_app/immutable/chunks/BvXNFMiw.js | absent |
| internal/webauth/static/_app/immutable/chunks/ByczPfmS.js | 3e537dfdbc96fafda32515e2e1f1654477f4bd8c |
| internal/webauth/static/_app/immutable/chunks/C14Yqi1N.js | 4a682afc5839051b1de73a3f974a1224cd613049 |
| internal/webauth/static/_app/immutable/chunks/CJNBwsFK.js | a72874077754349e03463267187b604c3ebfa6cf |
| internal/webauth/static/_app/immutable/chunks/CK8wF59I.js | absent |
| internal/webauth/static/_app/immutable/chunks/COHPh2Cr.js | absent |
| internal/webauth/static/_app/immutable/chunks/CZfrpI7p.js | absent |
| internal/webauth/static/_app/immutable/chunks/Ceu70h9O.js | 9e94148648914a2f42d75dfe371b74e6a5b54315 |
| internal/webauth/static/_app/immutable/chunks/Cg_J0-Np.js | absent |
| internal/webauth/static/_app/immutable/chunks/CkJya3it.js | f0350b98dc925f4d1eee1c791f8ec2a717cdee70 |
| internal/webauth/static/_app/immutable/chunks/CnSfaF7l.js | 40bd888cea6c6fcf58a15f691a5bdb8ffa2d8703 |
| internal/webauth/static/_app/immutable/chunks/Cq5svqx5.js | absent |
| internal/webauth/static/_app/immutable/chunks/CqEMTyPa.js | absent |
| internal/webauth/static/_app/immutable/chunks/CtesqkIb.js | absent |
| internal/webauth/static/_app/immutable/chunks/CttYZNHz.js | absent |
| internal/webauth/static/_app/immutable/chunks/CwHe55ra.js | absent |
| internal/webauth/static/_app/immutable/chunks/Cwne2XYN.js | 85ed5cf9e689d39a1ff589fab3a83670b3227448 |
| internal/webauth/static/_app/immutable/chunks/D6LGq2Wn.js | absent |
| internal/webauth/static/_app/immutable/chunks/D8qXu5sQ.js | absent |
| internal/webauth/static/_app/immutable/chunks/D8yOdand.js | 8847223aa2d076d009bd2f0abe60133e1df1071c |
| internal/webauth/static/_app/immutable/chunks/DBUt64I0.js | absent |
| internal/webauth/static/_app/immutable/chunks/DGzSUY_H.js | 05491fe0b37de72a749b11c4d4f7bf31de8e1419 |
| internal/webauth/static/_app/immutable/chunks/DK1MYlg3.js | absent |
| internal/webauth/static/_app/immutable/chunks/DPV0f1IA.js | 5deb98b33ac337b85de8576dd9525ca231a49759 |
| internal/webauth/static/_app/immutable/chunks/DQuuxcTE.js | absent |
| internal/webauth/static/_app/immutable/chunks/DQw31BYb.js | absent |
| internal/webauth/static/_app/immutable/chunks/DUdSbn7V.js | 096d31e79870e6b54b9dbe916ed5a854bc419d38 |
| internal/webauth/static/_app/immutable/chunks/DV1cYfvU.js | absent |
| internal/webauth/static/_app/immutable/chunks/DbJqR_qE.js | f1c13c491805516687436ebb6531a6cf64a4a328 |
| internal/webauth/static/_app/immutable/chunks/Dc4t-qFS.js | 768b30ae9bed502c9b8c7801bbcaa298ba39a423 |
| internal/webauth/static/_app/immutable/chunks/DcdSO5ZY.js | absent |
| internal/webauth/static/_app/immutable/chunks/DeY1QO-M.js | 79d7d578afed1a0fded0028746a585adad2be3fc |
| internal/webauth/static/_app/immutable/chunks/DfT4nuUz.js | 19324ff2d7305673f84d9924982988118fe3e507 |
| internal/webauth/static/_app/immutable/chunks/DjSFr68Q.js | 7751531e6f7533d7d5f1185259bea64746b7939c |
| internal/webauth/static/_app/immutable/chunks/DncTruDP.js | a74e7a665af9c52777afe51597ebb71ce0ccf07b |
| internal/webauth/static/_app/immutable/chunks/DouYZJz8.js | absent |
| internal/webauth/static/_app/immutable/chunks/DpI8IfrY.js | 3ae74bc2f7c88492710bdcb33b81d8bab73214ea |
| internal/webauth/static/_app/immutable/chunks/DwWOfnqZ.js | absent |
| internal/webauth/static/_app/immutable/chunks/Dzbm82iy.js | absent |
| internal/webauth/static/_app/immutable/chunks/F4oQkuLF.js | absent |
| internal/webauth/static/_app/immutable/chunks/Ibcq8Ksh.js | 8b393b4cc0eb029e0171623c033825bbd1cb7138 |
| internal/webauth/static/_app/immutable/chunks/MtjNcGjh.js | c316b4a1f8c3519184e1277a4eed2ea7c9f07aa1 |
| internal/webauth/static/_app/immutable/chunks/WWF-wCFc.js | absent |
| internal/webauth/static/_app/immutable/chunks/i7IA5iNK.js | 22198a9abcef1d59198da15f5021a03755981934 |
| internal/webauth/static/_app/immutable/chunks/n8rCVDJ5.js | 5aea9bd7d0fdf16fe6b4ae79abf4c78d4f3c32d9 |
| internal/webauth/static/_app/immutable/chunks/oslBuTYk.js | absent |
| internal/webauth/static/_app/immutable/chunks/pgrQaItN.js | absent |
| internal/webauth/static/_app/immutable/chunks/sT2FQiTp.js | absent |
| internal/webauth/static/_app/immutable/chunks/sedZtNJ2.js | baa58d96f64861fde1d91d365c9e9d6683d641f4 |
| internal/webauth/static/_app/immutable/chunks/tiRnB1-s.js | f8d0ae85d956c128a40d92f7d6496a12deb99da7 |
| internal/webauth/static/_app/immutable/entry/app.C5YiAk1Z.js | 1e2906ed7120169662cbaa359315f9e514e2133d |
| internal/webauth/static/_app/immutable/entry/app.CVGM-4I4.js | absent |
| internal/webauth/static/_app/immutable/entry/start.B7q6jUwI.js | absent |
| internal/webauth/static/_app/immutable/entry/start.BDp3zg1-.js | 637559bc6e26fc274d7ccf4891bbdb4c09be483d |
| internal/webauth/static/_app/immutable/nodes/0.BvaiCtg9.js | 5339e92f1a4fbf46f6b364f39326162349b0a29f |
| internal/webauth/static/_app/immutable/nodes/0.C2ovomWh.js | absent |
| internal/webauth/static/_app/immutable/nodes/1.80UsICjo.js | absent |
| internal/webauth/static/_app/immutable/nodes/1.CTQWEoIX.js | 7082d3e8521e41c0b2de070cb9b702580d359745 |
| internal/webauth/static/_app/immutable/nodes/2.BIvlg8Yd.js | daee935581e91dc76060eb8150e4643ec9648509 |
| internal/webauth/static/_app/immutable/nodes/2.LKOp_B2a.js | absent |
| internal/webauth/static/_app/immutable/nodes/3.BNzTh_uj.js | 4ecc67b6f8b58b9c846af9cf24ba29cc7a82ff47 |
| internal/webauth/static/_app/immutable/nodes/3.MWfUBpP0.js | absent |
| internal/webauth/static/_app/immutable/nodes/4.BQ2NaWII.js | absent |
| internal/webauth/static/_app/immutable/nodes/4.DpLlFsIB.js | ee728d06690c122569e0e2de6159270fb525e9c3 |
| internal/webauth/static/_app/immutable/nodes/5.CYcaCrCI.js | fdab89db1487a68cbb92a09b5ad55da23401029b |
| internal/webauth/static/_app/immutable/nodes/5.DWsxV1-U.js | absent |
| internal/webauth/static/_app/immutable/nodes/6.CUSL9R4e.js | absent |
| internal/webauth/static/_app/immutable/nodes/6.IRnn2ZOd.js | 9b7cfa76beb4021f74a6bd5751958508f9814aef |
| internal/webauth/static/_app/immutable/nodes/7.Dy_Fxhl9.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.GYe2gPqH.js | c4fbd1481e34d48a4e890a590bdb112a1db444c0 |
| internal/webauth/static/index.html | 3a5e9169c17addcf59c88f69fccc575eb765ccd0 |
| internal/worker/due.go | 17662f968df2826ded81d513925f06c0f8040121 |
| internal/worker/due_test.go | c03c40e9a1e0fd6552b240c0e015974f9f979871 |
| internal/worker/jobstore.go | cb6fe9073118ddaa0425d4f01f86620f7f1f2b32 |
| internal/worker/model_test.go | 46df048643af6298b3f48fc85d3889eb852d5965 |
| internal/worker/worker.go | 4b5ed826480c3aed8e4692cb25a8f7aadee96f18 |
| internal/worker/worker_test.go | 70e7869c39ed9b6410960b9f7fb8f54f9e83f9c4 |
| openspec/changes/archive/2026-12-05-discovery-research-notes/.openspec.yaml | dbafb7240a14b470fc9bd94158326c3c51531973 |
| openspec/changes/archive/2026-12-05-discovery-research-notes/clarify.md | e5fc6c3b16662b6844feb2eb32ae351014f1e735 |
| openspec/changes/archive/2026-12-05-discovery-research-notes/design.md | bb05ed5125bac0e34faf9491b6b568e278acd68a |
| openspec/changes/archive/2026-12-05-discovery-research-notes/proposal.md | 424523a635c1589d8f5e83654d05726629aca480 |
| openspec/changes/archive/2026-12-05-discovery-research-notes/review.md | 0b197e6c6fd5c0b235812e440cd164e847f94960 |
| openspec/changes/archive/2026-12-05-discovery-research-notes/specs/discovery-memory/spec.md | 6ae3d9c5e079c74ce70dca31aab5243b732903a4 |
| openspec/changes/archive/2026-12-05-discovery-research-notes/specs/rule-memory/spec.md | 3ce9d20495e5a7f637cfbca9ff514f1c64c6ad8e |
| openspec/changes/archive/2026-12-05-discovery-research-notes/tasks.md | 9fcf75083bc6b8209e85ae4835c6cdfad4dee69c |
| openspec/changes/discovery-research-notes/.openspec.yaml | absent |
| openspec/changes/discovery-research-notes/clarify.md | absent |
| openspec/changes/discovery-research-notes/design.md | absent |
| openspec/changes/discovery-research-notes/proposal.md | absent |
| openspec/changes/discovery-research-notes/specs/discovery-memory/spec.md | absent |
| openspec/changes/discovery-research-notes/specs/rule-memory/spec.md | absent |
| openspec/changes/discovery-research-notes/tasks.md | absent |
| openspec/changes/server-worker-due-detection/.openspec.yaml | 6135930db3d841558a22fd4a0568baf24e8904a5 |
| openspec/changes/server-worker-due-detection/clarify.md | 731838803c97eb649996d702b6b7aac53b7ea438 |
| openspec/changes/server-worker-due-detection/design.md | c0f3547e7b90d244cd3d21097bcc4c2074cd05bf |
| openspec/changes/server-worker-due-detection/proposal.md | ae8424142de924921c4ae92bc4f5839165fe5169 |
| openspec/changes/server-worker-due-detection/specs/cli-memory-verbs/spec.md | dd3d06c5a97f82caf62cf140be5538e723c9b357 |
| openspec/changes/server-worker-due-detection/specs/collection-provisioning/spec.md | ac49987d80873495e2f14da909b497061b3c91d6 |
| openspec/changes/server-worker-due-detection/specs/due-records/spec.md | 02d2eee452dcc00a0c7c1c9c63b8efcd386c554c |
| openspec/changes/server-worker-due-detection/specs/session-primer/spec.md | 99e4b432e42acf9a91ce7676db118c0efe696661 |
| openspec/changes/server-worker-due-detection/specs/worker-role/spec.md | 04ffdbe0cb2b6fcde608bfce380f43b516bc49c1 |
| openspec/changes/server-worker-due-detection/tasks.md | sha256:450001cece9afb401f39321d50614dc0b4624192b6d9a2977ef591affc6d2b11 |
| openspec/review.json | absent |
| openspec/specs/discovery-memory/spec.md | 60a7977fd2f6091e1bb4a8edaccc17e790ae1152 |
| openspec/specs/rule-memory/spec.md | d12d303cf6cb6dd7ac16ecb2483c1774b15648f1 |
| proto/engram/v1/engram.proto | 2027a8402b3dce3f4216962e76453c20d2e6e6c2 |
| skill/engram/skills/curating-memory/SKILL.md | 917d7394da9788611fc252c255590a515886c336 |
| skill/engram/skills/discovering/SKILL.md | 6d1b70cdda5765ccd2c1955dce6c55181932bc45 |
| ui/package.json | 2a7752f9c530cdf0b00f138d22d951249d38b6a4 |
| ui/pnpm-lock.yaml | 48f966144bd4ac70759732edc571a99aeb825085 |
| ui/src/lib/gen/engram/v1/engram_pb.ts | 68f44355ec4b5cce1cb4632dfcde69392eef7bae |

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
