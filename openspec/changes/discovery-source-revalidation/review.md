---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-08T20:06:48+00:00
head: 6a7160b258024c1b798058999381219ad659b17a
round: 3
next_id: 108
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
| R-24 | verify | blocker | in-change | Task 9.1 is not done. The comments of #1094 that its verification run printed hold no hash-stability counts, so the measurement that design.md Risks asks for before shipping is not recorded. | tasks.md > 9. Measurement and gates — "- [ ] 9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart. Record the c" | Take the measurement on 50 allowlisted documentation pages 24 hours apart, post the counts as a comment on #1094, and tick 9.1. |  |  | unmet-requirement |
| R-25 | verify | blocker | in-change | ver-1.2: Task 9.2 is not done, and its verification run exited 201: task lint:actions failed on a shellcheck SC2337 warning in .github/workflows/release.yaml line 103, a file this change does not touch.; ver-4.2: Task 9.2 is not done, and its gate run `task && task chart:validate` exited 201 in the controller's verification runs.; ver-6.3: Task 9.2 is not done, and its verification run `task && task chart:validate` exited 201. | tasks.md > 9. Measurement and gates — "- [ ] 9.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none" | ver-1.2: Fix or file the pre-existing actionlint failure in .github/workflows/release.yaml:103 (SC2337, grep -q in a pipefail pipe), rerun task && task chart:validate until it exits 0, and tick 9.2.; ver-4.2: Run `task && task chart:validate`, fix what fails (lint or a test outside the per-task runs), and tick 9.2 when it exits 0.; ver-6.3: Find the failing lint or test step of `task`, fix it, rerun both gates to exit 0 and tick 9.2. |  |  | unmet-requirement |
| R-26 | verify | blocker | in-change | In TestTUIStaleDim, the subtest 'A stale row is not muted' checks the stale chip by searching the row for the word stale, but the test itself set the row's summary to 'only stale one'. The check passes even when the state column renders no stale word, so the terminal half of the scenario's 'with a stale chip' THEN is unproven. The web half is proven by ResultRow.browser.test.ts. | cmd/engram/tui_stale_test.go:81 — "onlyStale := staleMemory("bbbbbbbbb2", "only stale one")" | Give the record a summary without the word stale, such as 'only flagged one', and assert the row's state cell (the text after the summary, or the st.warning SGR followed by 'stale') rather than the whole line. |  | severity? should-fix 0.86 | false-test |
| R-27 | verify | blocker | in-change | Task 9.1 is not done. Its run (gh issue view 1094 --comments) exited 0 only because the issue exists. The output (runlogs/9.1.log) has no comment that records the hash-stability counts. | tasks.md > 9. Measurement and gates — "9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart." | Take the measurement on 50 allowlisted documentation pages 24 hours apart, post the counts on #1094, and tick 9.1. |  | severity? should-fix 0.67 | unmet-requirement |
| R-28 | verify | blocker | in-change | Task 9.2 is not done. Its run of `task && task chart:validate` failed. lint:actions stopped the default task on a shellcheck SC2337 warning in .github/workflows/release.yaml, a file this change does not touch, so the full test suite never ran. | tasks.md > 9. Measurement and gates — "9.2 Run the full gates. Verify with `task && task chart:validate`." | Fix the SC2337 pipe in the release.yaml script (or land that fix first on main). Then rerun `task && task chart:validate` until it exits 0, and tick 9.2. |  | scope? beyond-scope 0.65 | unmet-requirement |
| R-29 | verify | blocker | in-change | ver-4.1: Task 9.1 is not done: the hash-stability measurement of design.md Risks is not recorded on #1094.; ver-6.2: Task 9.1 is not done: the hash-stability measurement is not recorded. | tasks.md > 9. Measurement and gates — "- [ ] 9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart." | ver-4.1: Take the measurement on 50 allowlisted documentation pages 24 hours apart, comment the counts on #1094, and tick 9.1.; ver-6.2: Take the measurement, record the counts on #1094 and tick 9.1. |  | severity? should-fix 0.84 | unmet-requirement |
| R-30 | verify | blocker | in-change | ver-5.1: The subtest 'Record that is archived and superseded' looks for 'archived superseded' in the row whose summary the test set to 'archived superseded one'. The summary text alone satisfies the check, so it passes with no state cell or with the words in the wrong order.; ver-5.2: The subtest 'Record that is expired and stale' looks for 'expired stale' in the row whose summary the test set to 'expired stale one'. The summary satisfies the check, so the order assertion of the THEN cannot fail; only the muted check is real. | cmd/engram/tui_stale_test.go:38 — "both := testMemory("aaaaaaaaa1", "archived superseded one")" | ver-5.1: Give the record a summary with no state word (for example 'first record'), and assert on the state cell: the row contains 'archived superseded' and not 'superseded archived', or the preview line 'state: archived superseded'.; ver-5.2: Use a summary with no state word, and assert that the row's state cell reads 'expired stale' and not 'stale expired'. |  | severity? should-fix 0.83 | false-test |
| R-104 | verify | blocker | in-change | a verification run failed and matches no matrix row: exit 201 | review > unmatched-failure — "task && task chart:validate" | map the run to a scenario or fix it |  |  | unmet-requirement |
| R-105 | verify | blocker | in-change | the requirement 'A source that keeps failing becomes stale after its limit' is PARTIAL: The code produces each THEN: Check counts from a pin's checked_at with its media-class limit, or from the baseline with the other limit, and the job writes the merged reason. But every scenario's THEN is about the note, and TestRevalidateUnverified asserts only the Result of Check. The job's Merge and its write of stale_reason unverified are asserted by no test, so a broken rank or merge would pass. Fix: add a TestRevalidateJob subtest (or assert in TestRevalidateJobLimit) that a timed-out pin checked 200h ago leaves the stored note with stale_reason unverified, and one inside the limit leaves it not stale. | review > requirement — "A source that keeps failing becomes stale after its limit" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-106 | verify | blocker | in-change | the requirement 'Rows and detail show derived state in canonical order' is PARTIAL: The code produces all three THENs, but the only tests of the order in 'Record that is archived and superseded' and 'Record that is expired and stale' match the summary text the test set, so they cannot fail on a wrong or missing state cell (ver-1, ver-2). | review > requirement — "Rows and detail show derived state in canonical order" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-107 | verify | blocker | in-change | the requirement 'A named job runs only while its flag is on' is PARTIAL: The code holds every scenario, but the only test of 'Each job reads its own flag' sets the revalidate Job's Flag itself. The binding of flags.WorkerRevalidate to the revalidation job in workerJobs (cmd/engram/worker.go:262) is reached by no test that has worker.revalidate off, so a wrong flag there passes the suite (ver-1). | review > requirement — "A named job runs only while its flag is on" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-31 | verify | should-fix | in-change | The only test of 'Each job reads its own flag' builds its own revalidate Job with Flag set to flags.WorkerRevalidate. No test reaches the binding in workerJobs: with Flag: flags.WorkerDue at cmd/engram/worker.go:262, every test still passes while a worker with worker.due on and worker.revalidate off runs the revalidation job. | internal/worker/revalidate_test.go:434 — "{Name: "revalidate", Interval: time.Minute, Flag: flags.WorkerRevalidate, Run: func(ctx context.Context) error {" | Add a TestWorkerCommand subtest 'Each job reads its own flag': ENGRAM_WORKER_JOBS=due,revalidate, ENGRAM_EGRESS_ALLOWED_HOSTS=pkg.go.dev, ENGRAM_FLAGS with worker.due on only. Advance the fake clock past three intervals and assert that fake.scanned receives runs while fake.marked receives none. |  |  | false-test |

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-9 | should-fix | deferred | Accepted as log in the round 2 plan review; fix during apply or after the change ships. | https://github.com/seanb4t/engram/issues/1194 |
| R-15 | should-fix | deferred | Accepted as log in the round 2 plan review; fix during apply or after the change ships. | https://github.com/seanb4t/engram/issues/1194 |
| R-20 | suggestion | deferred | Accepted as log in the round 2 plan review; fix during apply or after the change ships. | https://github.com/seanb4t/engram/issues/1194 |
| R-21 | suggestion | deferred | Accepted as log in the round 2 plan review; fix during apply or after the change ships. | https://github.com/seanb4t/engram/issues/1194 |
| R-22 | suggestion | deferred | Accepted as log in the round 2 plan review; fix during apply or after the change ships. | https://github.com/seanb4t/engram/issues/1194 |
| R-23 | suggestion | deferred | Accepted as log in the round 2 plan review; fix during apply or after the change ships. | https://github.com/seanb4t/engram/issues/1194 |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 6edea935e0ba5941bb8997dda88b21ea68ef4607 | 891724c9947728077dd14355e2f0d25e8b4f60c8ce2394e7654abfc42e313a39 | 63d60fccd20c | changes-requested | 6 | 0 | 0 | 0 |  |
| 2 | plan | pass | 06e46e25766b7e3d0edb9aef031515f20e5af850 | e78cd0dd282c5d06716760f25903dc00b2a1a68b4238ed440170333c59c3590e | 63d60fccd20c | approve-with-notes | 17 | 0 | 0 | 6 | the round 1 spec check blocked the plan agents, so no agent has read the plan |
| 3 | implementation | pass | 6a7160b258024c1b798058999381219ad659b17a | 603ade022c3afe9c4263479016e52745f7e9a8ab84316a026cc516215aa25ce9 | 2c08ae9c5b7e | changes-requested | 12 | 0 | 0 | 0 |  |

## Judge

judge: 16 questions, 0.001 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| Client verbs show the stale state | MET | cmd/engram/memory_state.go:61 — "if m.GetStaleAt() != nil {"; cmd/engram/client_search_discovery.go:95 — "if state := memoryStateCell(m, now); state != "" && i < len(items) {"; cmd/engram/client_common.go:814 — "state := memoryStateCell(m, now)"; cmd/engram/client_get.go:85 — "return renderJSON(cmd.OutOrStdout(), mem)"; cmd/engram/client_stale_test.go:43 — "for _, want := range []string{"state=stale", "stale_reason=changed"} {"; cmd/engram/client_stale_test.go:70 — "if doc.StaleAt != staleAt.Format(time.RFC3339) \|\| doc.StaleReason != "changed" {"; cmd/engram/client_stale_test.go:93 — "if !regexp.MustCompile(`AAAA111111\\s+repo:x\\s+\\S*\\s*expired,stale\\s`).MatchString(stdout) {" |  | 3 |
| Five derived states in one canonical order | MET | cmd/engram/memory_state.go:61 — "if m.GetStaleAt() != nil {"; ui/src/lib/memorystate.ts:53 — "if (m.staleAt) applicable.add('stale');"; cmd/engram/memory_state_property_test.go:80 — "{"All five conditions", &engramv1.Memory{ArchivedAt: past, SupersededBy: &succ, StaleAt: past, NotAfter: past, NotBefore"; ui/src/lib/memorystate.test.ts:120 — "expect(memoryStateWords(m, now)).toEqual(want);" |  | 3 |
| Stale never hides a record from recall | MET | internal/store/revalidate.go:107 — "if v := p[StaleAtKey].GetStringValue(); v != "" {"; internal/server/stalerecall_test.go:90 — "want := recallHidden{Total: 4, Archived: 1, Superseded: 1, Expired: 1, Scheduled: 1}"; internal/server/model_stalerecall_test.go:162 — "if got := recall(); !reflect.DeepEqual(got, fresh) {" |  | 3 |
| Stale never dims a record | MET | ui/src/lib/memorystate.ts:65 — "return words.includes('archived') \|\| words.includes('superseded') \|\| words.includes('expired');"; cmd/engram/tui_list.go:313 — "return w == "archived" \|\| w == "superseded" \|\| w == "expired""; ui/src/lib/components/ResultRow.browser.test.ts:126 — "await expect.element(screen.container.querySelector('.sum') as HTMLElement).not.toHaveClass('dim');"; ui/src/lib/components/ResultRow.browser.test.ts:129 — "await expect.element(chip).toHaveClass('stale');"; cmd/engram/tui_stale_test.go:96 — "if !strings.Contains(rawLine(h, "expired stale one"), mutedDecision) {" |  | 3 |
| Record shapes carry the stale fields | MET | internal/server/summary.go:131 — "StaleAt:        m.StaleAt,"; internal/server/connectapi.go:134 — "StaleAt:         optionalTimestamp(m.StaleAt),"; internal/store/store.go:281 — "StaleAt               *time.Time `json:"stale_at,omitempty"`"; internal/server/staleshapes_test.go:49 — "if got["stale_at"] != staleAt \|\| got["stale_reason"] != store.StaleChanged {"; internal/server/staleshapes_test.go:62 — "if m.GetStaleAt().AsTime().Format(time.RFC3339) != staleAt \|\| m.GetStaleReason() != store.StaleChanged {" |  | 3 |
| Revalidation is off until the operator turns it on | MET | internal/server/revalidate.go:85 — "if !d.flags.Bool(ctx, flags.WorkerRevalidate, flags.ServerContext()) {"; cmd/engram/worker.go:262 — "Flag:     flags.WorkerRevalidate,"; internal/server/revalidate_test.go:338 — "wantUnmarked(t, d, st, id)"; internal/worker/revalidate_test.go:323 — "if got := src.fetched(); len(got) != 0 {" |  | 3 |
| Bad revalidation settings stop the start | MET | internal/config/revalidate.go:90 — "case !knownMediaClass(class):"; internal/config/validate.go:460 — "errs = append(errs, c.validateRevalidate()...)"; internal/config/revalidate_test.go:91 — "wantRefused(t, c, "ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS", "video")"; cmd/engram/worker_test.go:466 — "wantUsage(t, err, "ENGRAM_REVALIDATE_BATCH")" |  | 3 |
| The revalidation job needs an allowlist | MET | internal/config/worker.go:119 — "if strings.TrimSpace(c.Egress.AllowedHosts) == "" {"; cmd/engram/worker.go:100 — "if err := cfg.ValidateWorker(); err != nil {"; internal/config/revalidate_test.go:110 — "wantWorkerRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS")" |  | 3 |
| Only allowlisted https sources are fetched | MET | internal/egress/target.go:171 — "func (a Allowlist) Admit(raw string, ports []int) (Target, error) {"; internal/server/revalidate.go:37 — "t, err := r.allow.Admit(c.Ref, r.ports)"; internal/worker/revalidate.go:83 — "t, err := s.Allow.Admit(c.Ref, s.Ports)"; internal/server/revalidate_test.go:269 — "if strings.Contains(logs.String(), "secret") {"; internal/worker/revalidate_test.go:276 — "if got := src.fetched(); len(got) != 1 \|\| got[0] != ref {" |  | 3 |
| A failed check is not a change | MET | internal/revalidate/revalidate.go:149 — "r := Result{Outcome: OutcomeFailed, Pin: in.Pin, Failure: class}"; internal/revalidate/outcomes_test.go:116 — "if r.Stale == store.StaleChanged \|\| r.Stale == store.StaleGone {"; internal/revalidate/outcomes_test.go:129 — "notChangedOrGone(t, r, egress.ClassRedirectBlocked, *old)" |  | 3 |
| A lookup marks a due note for revalidation | MET | internal/server/tools.go:2391 — "d.markForRevalidation(ctx, ms...)"; internal/server/tools.go:2624 — "d.markForRevalidation(ctx, m)"; internal/server/revalidate.go:30 — "if m.Category != "discovery" \|\| m.RevalidateRequestedAt != nil {"; internal/store/revalidate.go:183 — "return s.SetServerFields(ctx, id, RevalidateUnmarkedMatch(),"; internal/server/revalidate_test.go:178 — "if got := markOf(t, d, st, id); got == nil \|\| !got.Equal(first) {"; internal/server/revalidate_test.go:199 — "if m := mustGet(t, st, id); m.Owner != a.name \|\| m.Actor != a.name {" |  | 3 |
| The worker job revalidates each marked note | MET | internal/worker/revalidate.go:42 — "notes, err := st.ListMarked(ctx, s.Batch)"; internal/worker/revalidate.go:54 — "if err := w.SetServerFields(ctx, note.ID, store.RevalidateMarkMatch(*note.RevalidateRequestedAt), fields); err != nil {"; internal/revalidate/revalidate.go:101 — "if in.Pin != nil && (in.Pin.ETag != "" \|\| in.Pin.LastModified != "") {"; internal/worker/revalidate_test.go:179 — "for h, want := range map[string]string{"If-None-Match": `"v1"`, "If-Modified-Since": lm, "User-Agent": "engram-revalidat"; internal/worker/revalidate_test.go:240 — "if m := e.get(id); len(m.URLPins) != 0 \|\| m.StaleAt != nil \|\| m.RevalidateRequestedAt != nil {" |  | 3 |
| A 304 keeps the pin | MET | internal/revalidate/revalidate.go:143 — "case status == http.StatusNotModified && in.Pin != nil:"; internal/revalidate/outcomes_test.go:71 — "if r.Pin.ETag != `"v1"` \|\| r.Pin.ContentHash != want.ContentHash \|\| !r.Pin.FetchedAt.Equal(want.FetchedAt) \|\| !r.Pin.Che" |  | 3 |
| A changed source marks the note stale | MET | internal/revalidate/revalidate.go:122 — "return Result{Outcome: OutcomeChanged, Pin: next, Stale: store.StaleChanged}"; internal/worker/revalidate.go:113 — "if reason := revalidate.Merge(results); reason != "" && m.StaleAt == nil {"; internal/revalidate/outcomes_test.go:80 — "if r.Outcome != OutcomeChanged \|\| r.Stale != store.StaleChanged {"; internal/worker/revalidate_test.go:258 — "if m.StaleAt == nil \|\| !m.StaleAt.Equal(t0) \|\| m.StaleReason != store.StaleChanged {" |  | 3 |
| The first fetch sets the baseline | MET | internal/revalidate/revalidate.go:115 — "if lm, perr := http.ParseTime(page.LastModified); perr == nil && lm.After(in.Baseline) {"; internal/worker/revalidate.go:66 — "if m.SourceBaselineAt != nil {"; internal/revalidate/outcomes_test.go:184 — "if r.Stale != tc.stale {" |  | 3 |
| A source with no validators has a time limit by media class | MET | internal/revalidate/revalidate.go:48 — "limit := l.ClassLimit(pin.MediaClass)"; internal/server/revalidate_test.go:314 — "wantUnmarked(t, d, st, id)"; internal/revalidate/check_test.go:93 — "if r.Outcome != OutcomeChanged \|\| r.Pin == nil \|\| r.Pin.ContentHash == "" \|\| r.Pin.ContentHash == old.ContentHash {" |  | 3 |
| A source that keeps failing becomes stale after its limit | PARTIAL | internal/revalidate/revalidate.go:150 — "last, limit := in.Baseline, in.Limits.ClassLimit(string(egress.MediaOther))"; internal/revalidate/revalidate.go:152 — "last, limit = in.Pin.CheckedAt, in.Limits.ClassLimit(in.Pin.MediaClass)"; internal/worker/revalidate.go:113 — "if reason := revalidate.Merge(results); reason != "" && m.StaleAt == nil {"; internal/revalidate/outcomes_test.go:230 — "if r.Outcome != OutcomeFailed \|\| r.Failure != tc.class \|\| r.Stale != tc.stale {" | The code produces each THEN: Check counts from a pin's checked_at with its media-class limit, or from the baseline with the other limit, and the job writes the merged reason. But every scenario's THEN is about the note, and TestRevalidateUnverified asserts only the Result of Check. The job's Merge and its write of stale_reason unverified are asserted by no test, so a broken rank or merge would pass. Fix: add a TestRevalidateJob subtest (or assert in TestRevalidateJobLimit) that a timed-out pin checked 200h ago leaves the stored note with stale_reason unverified, and one inside the limit leaves it not stale. | 3 |
| A worker job never changes what a note says | MET | internal/worker/jobstore.go:68 — "case store.URLPinsKey, store.StaleAtKey, store.StaleReasonKey, store.RevalidateRequestedAtKey, store.RevalidatedAtKey:"; internal/worker/revalidate.go:54 — "if err := w.SetServerFields(ctx, note.ID, store.RevalidateMarkMatch(*note.RevalidateRequestedAt), fields); err != nil {"; internal/worker/revalidate_test.go:593 — "if got := outside(m); !reflect.DeepEqual(got, before[id]) {"; internal/worker/revalidate_test.go:601 — "if n != uint64(len(ids)) {"; internal/server/model_revalidatejob_test.go:343 — "if len(got.Citations) != 1 \|\| got.Citations[0].Ref != want.ref {" |  | 3 |
| An explicit owner write clears the stale state | MET | internal/store/revalidate.go:49 — "m.StaleAt, m.StaleReason, m.URLPins, m.RevalidateRequestedAt = nil, "", nil, nil"; internal/store/store.go:2771 — "if clearStale {"; internal/store/store.go:1121 — "clearSourceState(&m, s.now())"; internal/server/tools.go:2598 — "if err := d.st.Update(ctx, cur, contentToStore, a.Shared, a.Tags, sumArg, a.Content != nil, vec); err != nil {"; internal/store/store.go:2749 — "copyJobKeys(&cur, fresh)"; internal/server/revalidate_owner_test.go:51 — "if m.StaleAt != nil \|\| m.StaleReason != "" \|\| len(m.URLPins) != 0 \|\| m.RevalidateRequestedAt != nil {"; internal/server/revalidate_owner_test.go:125 — "wantStale(t, mustGet(t, st, n1))" |  | 3 |
| Rows and detail show derived state in canonical order | PARTIAL | cmd/engram/memory_state.go:61 — "if m.GetStaleAt() != nil {"; cmd/engram/tui_list.go:313 — "return w == "archived" \|\| w == "superseded" \|\| w == "expired""; cmd/engram/tui_preview.go:449 — "state += " · stale: " + consoleText(reason, false)"; cmd/engram/tui_stale_test.go:71 — ""state: stale · stale: changed"" | The code produces all three THENs, but the only tests of the order in 'Record that is archived and superseded' and 'Record that is expired and stale' match the summary text the test set, so they cannot fail on a wrong or missing state cell (ver-1, ver-2). | 3 |
| The worker runs only the jobs that the operator enables | MET | internal/config/worker.go:26 — "var workerJobs = []string{WorkerJobDue, WorkerJobRevalidate}"; internal/config/worker.go:93 — "case !slices.Contains(workerJobs, name):"; cmd/engram/worker.go:261 — "Interval: js.revalidateInterval,"; cmd/engram/worker_test.go:301 — "if markGap < revalidate \|\| markGap >= 8*revalidate {"; cmd/engram/worker_test.go:318 — "wantUsage(t, err, "ENGRAM_WORKER_JOBS", "sweep")"; cmd/engram/worker_test.go:309 — "wantUsage(t, err, "ENGRAM_WORKER_JOBS")" |  | 3 |
| A named job runs only while its flag is on | PARTIAL | internal/worker/worker.go:166 — "if !opts.Flags.Bool(ctx, j.Flag, flags.ServerContext()) {"; internal/worker/worker.go:167 — "opts.Metrics.Run(ctx, j.Name, OutcomeDisabled, 0)"; cmd/engram/worker.go:262 — "Flag:     flags.WorkerRevalidate,"; internal/worker/revalidate_test.go:509 — "if r := got["revalidate"]; r[OutcomeDisabled] < 3 \|\| len(r) != 1 {"; internal/worker/revalidate_test.go:495 — "t.Fatalf("mark reads after the flag turned off = %d, want 1", got)" | The code holds every scenario, but the only test of 'Each job reads its own flag' sets the revalidate Job's Flag itself. The binding of flags.WorkerRevalidate to the revalidation job in workerJobs (cmd/engram/worker.go:262) is reached by no test that has worker.revalidate off, so a wrong flag there passes the suite (ver-1). | 3 |
| A job writes only server-owned fields | MET | internal/worker/jobstore.go:68 — "case store.URLPinsKey, store.StaleAtKey, store.StaleReasonKey, store.RevalidateRequestedAtKey, store.RevalidatedAtKey:"; internal/worker/jobstore.go:98 — "if !l.allowed(k) {"; internal/worker/revalidate.go:40 — "w := revalidateJobStore(st)"; internal/worker/revalidate_test.go:593 — "if got := outside(m); !reflect.DeepEqual(got, before[id]) {"; internal/worker/revalidate_test.go:601 — "if n != uint64(len(ids)) {"; internal/worker/worker_test.go:321 — "if !errors.Is(err, ErrKeyNotAllowed) {"; internal/worker/due_test.go:225 — "if m.ArchivedAt != nil \|\| m.SupersededBy != nil {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| Stale discovery in text output | cmd/engram/client_stale_test.go: TestClientStale/Stale discovery in text output | covered | pass | 3 |
| Stale discovery in JSON output | cmd/engram/client_stale_test.go: TestClientStale/Stale discovery in JSON output | covered | pass | 3 |
| Expired and stale in the state column | cmd/engram/client_stale_test.go: TestClientStale/Expired and stale in the state column | covered | pass | 3 |
| A stale record alone | cmd/engram/memory_state_property_test.go: TestDerivedStateOrder/A stale record alone; ui/src/lib/memorystate.test.ts: renders the five words in canonical order | covered | pass | 3 |
| Archived and stale | cmd/engram/memory_state_property_test.go: TestDerivedStateOrder/Archived and stale | covered | pass | 3 |
| Expired and stale | cmd/engram/memory_state_property_test.go: TestDerivedStateOrder/Expired and stale | covered | pass | 3 |
| Stale and scheduled | cmd/engram/memory_state_property_test.go: TestDerivedStateOrder/Stale and scheduled | covered | pass | 3 |
| All five conditions | cmd/engram/memory_state_property_test.go: TestDerivedStateOrder/All five conditions | covered | pass | 3 |
| A stale record of the owner is recalled | internal/server/stalerecall_test.go: TestStaleRecall/A stale record of the owner is recalled | covered | pass | 3 |
| A stale record in each hidden state stays hidden | internal/server/stalerecall_test.go: TestStaleRecall/A stale record in each hidden state stays hidden | covered | pass | 3 |
| Stale adds no hidden count | internal/server/stalerecall_test.go: TestStaleRecall/Stale adds no hidden count | covered | pass | 3 |
| A shared stale record of another owner is recalled | internal/server/stalerecall_test.go: TestStaleRecall/A shared stale record of another owner is recalled | covered | pass | 3 |
| A private stale record of another owner stays invisible | internal/server/stalerecall_test.go: TestStaleRecall/A private stale record of another owner stays invisible | covered | pass | 3 |
| A stale row is not muted | ui/src/lib/components/ResultRow.browser.test.ts: A stale row is not muted | covered | pass | 3 |
| An expired and stale row is muted | ui/src/lib/components/ResultRow.browser.test.ts: A stale row is not muted; cmd/engram/tui_stale_test.go: TestTUIStaleDim/An expired and stale row is muted | covered | pass | 3 |
| Compact recall view of a stale record | internal/server/staleshapes_test.go: TestStaleShapes/Compact recall view of a stale record | covered | pass | 3 |
| Connect get of a stale record | internal/server/staleshapes_test.go: TestStaleShapes/Connect get of a stale record | covered | pass | 3 |
| A record that was never stale | internal/server/staleshapes_test.go: TestStaleShapes/A record that was never stale | covered | pass | 3 |
| Default install fetches nothing | internal/server/revalidate_test.go: TestRevalidateDisabled/Default install fetches nothing; internal/worker/revalidate_test.go: TestRevalidateDisabled/Default install fetches nothing | covered | pass | 3 |
| The flag turns off while the worker runs | internal/server/revalidate_test.go: TestRevalidateDisabled/The flag turns off while the worker runs; internal/worker/revalidate_test.go: TestRevalidateDisabled/The flag turns off while the worker runs | covered | pass | 3 |
| An unknown media class | internal/config/revalidate_test.go: TestRevalidateConfig/An unknown media class | covered | pass | 3 |
| A batch above the ceiling | cmd/engram/worker_test.go: TestWorkerCommand/A batch above the ceiling | covered | pass | 3 |
| Bounds are accepted | internal/config/revalidate_test.go: TestRevalidateConfig/Bounds are accepted | covered | pass | 3 |
| The job with an empty allowlist | internal/config/revalidate_test.go: TestRevalidateConfig/The job with an empty allowlist | covered | pass | 3 |
| A host on the allowlist is checked | internal/worker/revalidate_test.go: TestRevalidateJob/A host on the allowlist is checked; internal/egress/target_test.go: TestEgressAdmit | covered | pass | 3 |
| A host off the allowlist is never fetched | internal/server/revalidate_test.go: TestRevalidateMark/A host off the allowlist is never fetched | covered | pass | 3 |
| A subdomain is not covered by its parent | internal/server/revalidate_test.go: TestRevalidateMark/A subdomain is not covered by its parent | covered | pass | 3 |
| An http URL is never fetched | internal/server/revalidate_test.go: TestRevalidateMark/An http URL is never fetched | covered | pass | 3 |
| A URL with user information is never fetched | internal/server/revalidate_test.go: TestRevalidateMark/A URL with user information is never fetched; internal/egress/target_test.go: TestEgressAdmit | covered | pass | 3 |
| A port other than 443 is never fetched | internal/server/revalidate_test.go: TestRevalidateMark/A port other than 443 is never fetched | covered | pass | 3 |
| A redirect off the allowlist stops the check | internal/revalidate/outcomes_test.go: TestRevalidateFailedCheck/A redirect off the allowlist stops the check | covered | pass | 3 |
| An allowlisted host that resolves to loopback is refused | internal/revalidate/outcomes_test.go: TestRevalidateFailedCheck/An allowlisted host that resolves to loopback is refused | covered | pass | 3 |
| A body over the size bound fails the check | internal/revalidate/outcomes_test.go: TestRevalidateFailedCheck/A body over the size bound fails the check | covered | pass | 3 |
| A server error is not a change | internal/revalidate/outcomes_test.go: TestRevalidateFailedCheck/A server error is not a change | covered | pass | 3 |
| A note never checked is marked | internal/server/revalidate_test.go: TestRevalidateMark/A note never checked is marked | covered | pass | 3 |
| A lookup by URL marks the note | internal/server/revalidate_test.go: TestRevalidateMark/A lookup by URL marks the note | covered | pass | 3 |
| A recent check is not marked again | internal/server/revalidate_test.go: TestRevalidateMark/A recent check is not marked again | covered | pass | 3 |
| An open mark is not written twice | internal/server/revalidate_test.go: TestRevalidateMark/An open mark is not written twice | covered | pass | 3 |
| A record that is not a discovery is never marked | internal/server/revalidate_test.go: TestRevalidateMark/A record that is not a discovery is never marked | covered | pass | 3 |
| A shared note found by another caller is marked | internal/server/revalidate_test.go: TestRevalidateMark/A shared note found by another caller is marked | covered | pass | 3 |
| A record in a hidden state is not marked by recall | internal/server/revalidate_test.go: TestRevalidateMark/A record in a hidden state is not marked by recall | covered | pass | 3 |
| A hidden record fetched by id is marked | internal/server/revalidate_test.go: TestRevalidateMark/A hidden record fetched by id is marked | covered | pass | 3 |
| A private note of another owner is never marked | internal/server/revalidate_test.go: TestRevalidateMark/A private note of another owner is never marked | covered | pass | 3 |
| A conditional GET sends the stored validators | internal/worker/revalidate_test.go: TestRevalidateJob/A conditional GET sends the stored validators | covered | pass | 3 |
| A batch takes the oldest marks first | internal/worker/revalidate_test.go: TestRevalidateJob/A batch takes the oldest marks first | covered | pass | 3 |
| A second run of the job finds no work | internal/worker/revalidate_test.go: TestRevalidateJob/A second run of the job finds no work | covered | pass | 3 |
| An owner write during a check drops the result | internal/worker/revalidate_test.go: TestRevalidateJob/An owner write during a check drops the result | covered | pass | 3 |
| Not modified | internal/revalidate/outcomes_test.go: TestRevalidateNotModified/Not modified | covered | pass | 3 |
| Content changed | internal/revalidate/outcomes_test.go: TestRevalidateChanged/Content changed; internal/server/model_revalidatejob_test.go: TestModelRevalidateJob | covered | pass | 3 |
| Only the validators changed | internal/revalidate/outcomes_test.go: TestRevalidateChanged/Only the validators changed | covered | pass | 3 |
| The source is gone | internal/revalidate/outcomes_test.go: TestRevalidateChanged/The source is gone | covered | pass | 3 |
| A stale note stays stale until an owner write | internal/worker/revalidate_test.go: TestRevalidateJob/A stale note stays stale until an owner write | covered | pass | 3 |
| Unchanged since the note was stored | internal/revalidate/outcomes_test.go: TestRevalidateBaseline/Unchanged since the note was stored | covered | pass | 3 |
| Changed after the note was stored | internal/revalidate/outcomes_test.go: TestRevalidateBaseline/Changed after the note was stored | covered | pass | 3 |
| No Last-Modified on the first check | internal/revalidate/outcomes_test.go: TestRevalidateBaseline/No Last-Modified on the first check | covered | pass | 3 |
| A validator-less page is not checked before its limit | internal/server/revalidate_test.go: TestRevalidateNoValidators/A validator-less page is not checked before its limit | covered | pass | 3 |
| A validator-less page is checked after its limit | internal/revalidate/check_test.go: TestRevalidateNoValidatorsCheck/A validator-less page is checked after its limit | covered | pass | 3 |
| Repeated failures past the limit | internal/revalidate/outcomes_test.go: TestRevalidateUnverified/Repeated failures past the limit | partial | pass | 3 |
| One failure inside the limit | internal/revalidate/outcomes_test.go: TestRevalidateUnverified/One failure inside the limit | partial | pass | 3 |
| A pin with validators uses its media-class limit | internal/revalidate/outcomes_test.go: TestRevalidateUnverified/A pin with validators uses its media-class limit | partial | pass | 3 |
| A source that never answered | internal/revalidate/outcomes_test.go: TestRevalidateUnverified/A source that never answered | partial | pass | 3 |
| A source that never answered, inside the limit | internal/revalidate/outcomes_test.go: TestRevalidateUnverified/A source that never answered, inside the limit | partial | pass | 3 |
| A change leaves the note text alone | internal/worker/revalidate_test.go: TestRevalidateJobLimit/A revalidation job run leaves every other key as it was | covered | pass | 3 |
| Update with new content | internal/server/revalidate_owner_test.go: TestRevalidateOwnerWrite/Update with new content | covered | pass | 3 |
| Update with the same content clears the stale state | internal/server/revalidate_owner_test.go: TestRevalidateOwnerWrite/Update with the same content clears the stale state | covered | pass | 3 |
| A replace by id clears the stale state | internal/server/revalidate_owner_test.go: TestRevalidateOwnerWrite/A replace by id clears the stale state | covered | pass | 3 |
| Update of tags only keeps the stale state | internal/server/revalidate_owner_test.go: TestRevalidateOwnerWrite/Update of tags only keeps the stale state | covered | pass | 3 |
| A superseding note starts fresh | internal/server/revalidate_owner_test.go: TestRevalidateOwnerWrite/A superseding note starts fresh | covered | pass | 3 |
| Record that is archived and superseded | cmd/engram/tui_stale_test.go: TestTUIStaleState/Record that is archived and superseded | partial | pass | 3 |
| Record that is expired and stale | cmd/engram/tui_stale_test.go: TestTUIStaleState/Record that is expired and stale | partial | pass | 3 |
| Record that is only stale | cmd/engram/tui_stale_test.go: TestTUIStaleState/Record that is only stale | covered | pass | 3 |
| The due job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/The due job is enabled | covered | pass | 3 |
| The revalidation job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/The revalidation job is enabled | covered | pass | 3 |
| No job is enabled | cmd/engram/worker_test.go: TestWorkerCommand/No job is enabled | covered | pass | 3 |
| An unknown job name | cmd/engram/worker_test.go: TestWorkerCommand/An unknown job name | covered | pass | 3 |
| The flag is off by default | internal/worker/revalidate_test.go: TestWorkerJobFlags/The flag is off by default; internal/worker/due_test.go: TestWorkerDueFlag/The flag is off by default; cmd/engram/worker_test.go: TestWorkerCommand/The flag is off by default | covered | pass | 3 |
| The flag turns off while the worker runs | internal/worker/due_test.go: TestWorkerDueFlag/The flag turns off while the worker runs; internal/worker/revalidate_test.go: TestWorkerJobFlags/The flag turns off while the worker runs | covered | pass | 3 |
| Each job reads its own flag | internal/worker/revalidate_test.go: TestWorkerJobFlags/Each job reads its own flag | partial | pass | 3 |
| A due job run leaves every other key as it was | internal/worker/model_test.go: TestModelDueJob (runJob) | covered | pass | 3 |
| An expired handoff is neither pruned nor archived | internal/worker/due_test.go: TestDueJob/An expired handoff is neither pruned nor archived | covered | pass | 3 |
| A revalidation job run leaves every other key as it was | internal/worker/revalidate_test.go: TestRevalidateJobLimit/A revalidation job run leaves every other key as it was | covered | pass | 3 |
| A job cannot write a key of another job | internal/worker/worker_test.go: TestJobStoreAllowlist/revalidate due_noticed_kind | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `go test ./internal/egress -run '^$' -fuzz FuzzEgressTarget -fuzztime 60s`
- exit 0: `go test -v ./internal/egress -run TestEgressConditional`
- exit 0: `go test ./internal/egress ./internal/config ./internal/server -run 'Fetch|Egress'`
- exit 0: `go test -v ./internal/config -run TestRevalidateConfig`
- exit 0: `go test -v ./cmd/engram -run 'TestWorkerCommand$'`
- exit 0: `go test ./internal/flags`
- exit 0: `task chart:validate && helm template charts/engram --set memory.worker.enabled=true --set memory.revalidate.maxAge=48h --set memory.worker.revalidateBatch=10 | rg 'ENGRAM_REVALIDATE_(MAX_AGE|BATCH)'`
- exit 0: `task lint:markdown`
- exit 0: `go test ./internal/store`
- exit 0: `go test -v ./internal/store -run TestRevalidateStore`
- exit 0: `go test -v ./internal/server -run TestRevalidateOwnerWrite`
- exit 0: `go test -v ./internal/server -run TestModelStaleRecall`
- exit 0: `go test -v ./internal/server -run TestStaleRecall`
- exit 0: `go test -v ./internal/revalidate -run TestPropertyRevalidateDue`
- exit 0: `go test -v ./internal/server -run 'TestRevalidateMark$|TestRevalidateQueueDrain$'`
- exit 0: `go test -v ./internal/server -run TestRevalidateNoValidators`
- exit 0: `go test -v ./internal/server ./internal/worker -run TestRevalidateDisabled`
- exit 0: `go test -v ./internal/worker -run 'TestRevalidateJob$'`
- exit 0: `go test -v ./internal/worker -run 'TestJobStoreAllowlist|TestWorkerJobFlags|TestRevalidateJobLimit'`
- exit 0: `go test -v ./internal/revalidate -run TestRevalidateNotModified`
- exit 0: `go test -v ./internal/revalidate -run TestRevalidateChanged`
- exit 0: `go test -v ./internal/revalidate -run TestRevalidateFailedCheck`
- exit 0: `go test -v ./internal/revalidate -run TestRevalidateBaseline`
- exit 0: `go test -v ./internal/revalidate -run TestRevalidateUnverified`
- exit 0: `go test -v ./internal/server -run TestModelRevalidateJob`
- exit 0: `go test ./internal/telemetry ./internal/worker`
- exit 0: `go test -v ./cmd/engram -run TestRevalidateProvider`
- exit 0: `task proto:lint && task proto:gen`
- exit 0: `go test -v ./internal/server -run TestStaleShapes`
- exit 0: `go test -v ./cmd/engram -run TestPropertyDerivedState`
- exit 0: `go test -v ./cmd/engram -run TestDerivedStateOrder`
- exit 0: `go test -v ./cmd/engram -run TestClientStale`
- exit 0: `go test -v ./cmd/engram -run TestTUIStaleState`
- exit 0: `go test -v ./cmd/engram -run TestTUIStaleDim`
- exit 0: `cd ui && pnpm test -- memorystate`
- exit 0: `cd ui && pnpm test:browser -- ResultRow`
- exit 0: `task ui:build`
- exit 0: `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`
- exit 0: `task lint:markdown`
- exit 0: `task lint:markdown`
- exit 0: `task lint:markdown`
- exit 0: `gh issue view 1094 -R seanb4t/engram --comments`
- exit 201: `task && task chart:validate`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestClientStale/Expired and stale in the state column'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestClientStale/Stale discovery in JSON output'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestClientStale/Stale discovery in text output'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestDerivedStateOrder/A stale record alone'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestDerivedStateOrder/All five conditions'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestDerivedStateOrder/Archived and stale'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestDerivedStateOrder/Expired and stale'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestDerivedStateOrder/Stale and scheduled'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestTUIStaleState/Record that is archived and superseded'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestTUIStaleState/Record that is expired and stale'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestTUIStaleState/Record that is only stale'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestWorkerCommand/A batch above the ceiling'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestWorkerCommand/An unknown job name'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestWorkerCommand/No job is enabled'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestWorkerCommand/The due job is enabled'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestWorkerCommand/The revalidation job is enabled'`
- exit 0: `go test -count=1 -v ./internal/config -run 'TestRevalidateConfig/An unknown media class'`
- exit 0: `go test -count=1 -v ./internal/config -run 'TestRevalidateConfig/Bounds are accepted'`
- exit 0: `go test -count=1 -v ./internal/config -run 'TestRevalidateConfig/The job with an empty allowlist'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateNoValidatorsCheck/A validator-less page is checked after its limit'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateBaseline/Changed after the note was stored'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateBaseline/No Last-Modified on the first check'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateBaseline/Unchanged since the note was stored'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateChanged/Content changed'`
- exit 0: `go test -count=1 -v ./internal/server -run TestModelRevalidateJob`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateChanged/Only the validators changed'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateChanged/The source is gone'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateFailedCheck/A body over the size bound fails the check'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateFailedCheck/A redirect off the allowlist stops the check'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateFailedCheck/A server error is not a change'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateFailedCheck/An allowlisted host that resolves to loopback is refused'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateNotModified/Not modified'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateUnverified/A pin with validators uses its media-class limit'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateUnverified/A source that never answered'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateUnverified/A source that never answered, inside the limit'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateUnverified/One failure inside the limit'`
- exit 0: `go test -count=1 -v ./internal/revalidate -run 'TestRevalidateUnverified/Repeated failures past the limit'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateOwnerWrite/A replace by id clears the stale state'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateOwnerWrite/A superseding note starts fresh'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateOwnerWrite/Update of tags only keeps the stale state'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateOwnerWrite/Update with new content'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateOwnerWrite/Update with the same content clears the stale state'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateDisabled/Default install fetches nothing'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateDisabled/Default install fetches nothing'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateDisabled/The flag turns off while the worker runs'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateDisabled/The flag turns off while the worker runs'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A hidden record fetched by id is marked'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A host off the allowlist is never fetched'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A lookup by URL marks the note'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A note never checked is marked'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A port other than 443 is never fetched'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A private note of another owner is never marked'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A recent check is not marked again'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A record in a hidden state is not marked by recall'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A record that is not a discovery is never marked'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A shared note found by another caller is marked'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A subdomain is not covered by its parent'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/A URL with user information is never fetched'`
- exit 0: `go test -count=1 -v ./internal/egress -run TestEgressAdmit`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/An http URL is never fetched'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateMark/An open mark is not written twice'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestRevalidateNoValidators/A validator-less page is not checked before its limit'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleRecall/A private stale record of another owner stays invisible'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleRecall/A shared stale record of another owner is recalled'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleRecall/A stale record in each hidden state stays hidden'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleRecall/A stale record of the owner is recalled'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleRecall/Stale adds no hidden count'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleShapes/A record that was never stale'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleShapes/Compact recall view of a stale record'`
- exit 0: `go test -count=1 -v ./internal/server -run 'TestStaleShapes/Connect get of a stale record'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestDueJob/An expired handoff is neither pruned nor archived'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestWorkerDueFlag/The flag turns off while the worker runs'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestWorkerJobFlags/The flag turns off while the worker runs'`
- exit 0: `go test -count=1 -v ./internal/worker -run TestModelDueJob`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJob/A batch takes the oldest marks first'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJob/A conditional GET sends the stored validators'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJob/A host on the allowlist is checked'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJob/A second run of the job finds no work'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJob/A stale note stays stale until an owner write'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJob/An owner write during a check drops the result'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestRevalidateJobLimit/A revalidation job run leaves every other key as it was'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestWorkerJobFlags/Each job reads its own flag'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestWorkerJobFlags/The flag is off by default'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestWorkerDueFlag/The flag is off by default'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestWorkerCommand/The flag is off by default'`
- exit 0: `go test -count=1 -v ./internal/worker -run 'TestJobStoreAllowlist/revalidate due_noticed_kind'`
- exit 0: `go test -count=1 -v ./cmd/engram -run 'TestTUIStaleDim/An expired and stale row is muted'`
- exit 0: `cd ui && pnpm test -- memorystate -t 'renders the five words in canonical order'`
- exit 0: `cd ui && pnpm test:browser -- ResultRow -t 'A stale row is not muted'`

## Dropped

None.

## Lens notes

- verify: The failure of verification run 43 (task && task chart:validate, exit 201) comes from lint:actions on .github/workflows/release.yaml:103, which diff-files.txt does not list, so it looks pre-existing and not caused by this change. It still keeps task 9.2 open (ver-2).
- verify: engram get in text output renders the stale word in its headline through getHeadline (memoryStateWords) and stale_reason through the protojson body. engram search renders the state cell through renderMemoryTable, like engram list. No scenario covers these two paths, and they share the code that the list and search-discovery scenarios test.
- verify: Batch 2 grades four requirements only. Tasks 9.1 and 9.2 are open in apply.json, and run 43 (task && task chart:validate) exited 201. Completeness is left to the batch that owns it; no failing test of this batch's requirements is named by a run, since runs 12, 13, 29, 30, 31, 34, 35 and 36 exited 0.
- verify: Outside this batch: TestTUIStaleState has the same vacuous pattern. Its subtest 'Record that is expired and stale' searches the row for 'expired stale' while the summary is 'expired stale one' (cmd/engram/tui_stale_test.go:53), and 'Record that is only stale' searches for 'stale' in a row whose summary holds it (line 63). The preview check on line 71 is real. The batch that grades 'Rows and detail show derived state in canonical order' should weigh this.
- verify: I5 says the Go and TypeScript derivations agree, with TestPropertyDerivedState as its test. That test and the fast-check property in ui/src/lib/memorystate.test.ts each check one side against its own copy of the same rule, so agreement rests on two matching oracles, not one cross-check. This matches the existing design comment in memorystate.ts and is not raised as a finding.
- verify: R-9 (deferred) still applies: search_discovery returns the full store.Memory, so its half of the compact-view subtest does not exercise toRecallView. TestStaleShapes now also calls list_memory, whose default compact shape goes through toRecallView, so the compact view is proven.
- verify: The full gate (task 9.2) stopped at lint:actions before any test ran. The grades below rest only on the per-task verification runs, each of which exited 0.
- verify: unlisted-edge: RevalidateMarkMatch compares the mark at second precision (internal/store/revalidate.go:175). Suppose a lookup marks a note, the job reads it, an owner content write clears the mark, and a second lookup marks it again in the same second. The job's write still matches and puts the old pins on the new content. No scenario covers this, Not covered does not list it, and no stated scenario gives a wrong result on it.
- verify: R-23 (deferred) still holds at head. clearSourceState writes source_baseline_at on every owner content write, whatever worker.revalidate says (internal/store/revalidate.go:50). The severity is unchanged, so the row is not raised again.
- verify: Due uses >= at the limit (internal/revalidate/revalidate.go:52), and the unverified rule uses > (line 154). TestPropertyRevalidateDue pins Due at the boundary. The unverified boundary stays untested, as R-15 (deferred) says.
- verify: Verification run 43 (`task && task chart:validate`, task 9.2) exited 201; the run line does not say which gate failed. Every other run exited 0.
- verify: ver-1 and ver-2 are change-wide open tasks; another verify batch may raise the same two rows.
- verify: revalidate.Merge (internal/revalidate/revalidate.go:163) has no direct test, and no test asserts that a note ends with stale_reason unverified or gone after a job run. TestRevalidateJobLimit already runs failing and gone sources and could assert both reasons on the stored note.
- verify: unlisted-edge: a marked note whose url host left ENGRAM_EGRESS_ALLOWED_HOSTS after the mark gets no check from the job (Admit fails), its mark is cleared, and it never reaches unverified; no scenario and no Not covered entry names this input.
- verify: In 'Record that is only stale', the row check for 'stale' (tui_stale_test.go:63) is also met by the summary 'only stale one', but the preview assertion 'state: stale · stale: changed' (line 71), the absence of 'expired' and the not-muted check prove the scenario.
- verify: TestTUIStaleDim line 90 has the same pattern (summary 'only stale one' holds 'stale'); it belongs to 'Stale never dims a record', graded in another batch.
- verify: Open tasks 9.1 and 9.2 and the failed run 'task && task chart:validate' (exit 201) are change-wide and not specific to this batch's requirement; left to the batch that owns change-wide findings.
- verify: The code at head produces every THEN: memoryStateWords (cmd/engram/memory_state.go:41-71) appends archived, superseded, expired, stale, scheduled in order with expired suppressing scheduled; rowLine (tui_list.go:322-326) dims only via dimsRow (archived, superseded, expired); the preview (tui_preview.go:443-451) renders the words and the stale reason.
- verify: verification-runs.txt records exit codes only. The store-backed tests of this batch (TestJobStoreAllowlist, TestRevalidateJobLimit, TestModelDueJob, TestDueJob) skip with no Qdrant unless ENGRAM_REQUIRE_QDRANT is set, so a 0 exit does not show that they ran.
- verify: TestWorkerJobFlags, like the existing TestWorkerDueFlag, signals a run on its channel before worker.run records the run metric (internal/worker/worker.go:167 and :179). The count of the last run can race the Collect, so the at-least-3 checks can flake.
- verify: The run of `task && task chart:validate` (exit 201) names no test, so this batch cannot tell whether a failure falls in its requirements. ver-3 carries it.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"covers tasks.md 2.1 Covers: names \\"Bad revalidation settings stop the start, The revalidation job needs an allowlist\\", which is no requirement of the change"] | resolved | resolved in round 2 from fixed 06e46e25766b7e3d0edb9aef031515f20e5af850 | 1 |  |  | spec_check.py: covers tasks.md 2.1 Covers: names "Bad revalidation settings stop the start, The revalidation job needs an allowlist", which is no requirement of the change |
| R-2 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"covers tasks.md 5.2 Covers: names \\"A named job runs only while its flag is on, A job writes only server-owned fields\\", which is no requirement of the change"] | resolved | resolved in round 2 from fixed 06e46e25766b7e3d0edb9aef031515f20e5af850 | 1 |  |  | spec_check.py: covers tasks.md 5.2 Covers: names "A named job runs only while its flag is on, A job writes only server-owned fields", which is no requirement of the change |
| R-3 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"untasked tasks.md \\"Bad revalidation settings stop the start\\" no task covers the requirement"] | resolved | resolved in round 2 from fixed 06e46e25766b7e3d0edb9aef031515f20e5af850 | 1 |  |  | spec_check.py: untasked tasks.md "Bad revalidation settings stop the start" no task covers the requirement |
| R-4 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"untasked tasks.md \\"The revalidation job needs an allowlist\\" no task covers the requirement"] | resolved | resolved in round 2 from fixed 06e46e25766b7e3d0edb9aef031515f20e5af850 | 1 |  |  | spec_check.py: untasked tasks.md "The revalidation job needs an allowlist" no task covers the requirement |
| R-5 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"untasked tasks.md \\"A named job runs only while its flag is on\\" no task covers the requirement"] | resolved | resolved in round 2 from fixed 06e46e25766b7e3d0edb9aef031515f20e5af850 | 1 |  |  | spec_check.py: untasked tasks.md "A named job runs only while its flag is on" no task covers the requirement |
| R-6 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"untasked tasks.md \\"A job writes only server-owned fields\\" no task covers the requirement"] | resolved | resolved in round 2 from fixed 06e46e25766b7e3d0edb9aef031515f20e5af850 | 1 |  |  | spec_check.py: untasked tasks.md "A job writes only server-owned fields" no task covers the requirement |
| R-7 | 2 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D7: One outbound path, shared with the fetch tool"],"`fetchArgs` and `fetchSource` call it in place of their two steps"] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | D7 moves fetchArgs to Admit (Shape then Check). At head, the allowlist Check runs only after the fetch-enabled gate, so with fetch off an off-list host would fail with hint=enum instead of returning enabled=false. |
| R-8 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","3. Store keys"],"Add the clear of design.md D2 to the owner content write in `Store.Update`"] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  | severity? blocker 0.64 | Task 3.3 puts the D2 clear in Store.Update as if it were the content write. At head, Store.Update also serves tags-only and queries-only updates, always gets a content string, and upserts the whole payload from a snapshot. The plan gives it no content-changed signal, and its in-lock re-read does not carry the job keys. |
| R-9 | 2 | 2 | should-fix | in-change | false-test | ["artifact",["specs/derived-state/spec.md","Scenario: Compact recall view of a stale record"],"- **WHEN** `search_discovery` returns a stale record without `full`"] | deferred | ticket: https://github.com/seanb4t/engram/issues/1194; reason: Accepted as log in the round 2 plan review; fix during apply or after the change ships. |  |  |  | The compact-view scenario uses search_discovery 'without full'. At head, search_discovery has no full argument and returns the full store.Memory, so TestStaleShapes passes even when toRecallView never copies stale_at. |
| R-10 | 2 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I6: Only an owner write with `content` removes `stale_at`. Enforced: `internal/store/store.go`. Test: `TestModelRevalidateJob`."] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | A tags-only or queries-only update_memory upserts the whole payload from the caller's snapshot. No task refreshes the five job keys inside the lock, so a stale mark the job writes meanwhile is erased (I6). |
| R-11 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-revalidation/spec.md","Requirement: An explicit owner write clears the stale state"],"The writes are `update_memory` with `content` and `store_discovery` with the `id` of the note."] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | The requirement names store_discovery with an id as a clearing write and says the baseline becomes the write time. Its scenarios and task 3.3 test only update_memory and supersede, so the Replace path and source_baseline_at go untested. |
| R-12 | 2 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: The job is a worker `Job` that writes through the job store"],"and every reader treats a null mark as absent"] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | After a job run writes revalidate_requested_at as null, the next due lookup must mark again. No planned test passes a null mark to RevalidateUnmarkedMatch or to the lookup's no-mark check, nor round-trips an absent key through payload(). |
| R-13 | 2 | 3 | should-fix | deviates-design | wrong-behaviour | ["artifact",["proposal.md","What Changes"],"has had no successful check for longer than the limit becomes stale with reason `unverified`."] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  | scope? in-change 0.87 | A citation whose checks have always failed has no pin, so no checked_at and no media class. The D6 row never gives it unverified, so a source behind a login never becomes stale, against the proposal and Not covered. |
| R-14 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-revalidation/spec.md","Requirement: A source that keeps failing becomes stale after its limit"],"IF a check fails and the last good check is older than the media-class limit, THEN the server SHALL set `stale_reason` `unverified`."] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | The spec counts unverified from the media-class limit, while D6 says 'its limit', and a validator pin's limit is MAX_AGE. The scenarios fix no validators, so no test tells the two apart for a pin with an etag. |
| R-15 | 2 | 2 | should-fix | in-change | false-test | ["artifact",["tasks.md","4. The mark on use"],"Add `TestPropertyRevalidateDue`, a rapid property over pins, clocks and limits."] | deferred | ticket: https://github.com/seanb4t/engram/issues/1194; reason: Accepted as log in the round 2 plan review; fix during apply or after the change ships. |  |  |  | No planned test passes now equal to checked_at plus the limit, so the choice of > or >= in the due function and in the unverified rule is untested. The scenarios use 100h, 169h, 200h and 2h against 168h, and 4.1 names no oracle. |
| R-16 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","1. The shared outbound path"],"Add `TestEgressAdmit` with one subtest per scenario of \\"Only allowlisted https sources are fetched\\", titled by the scenario."] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | Task 1.1 proves the scenarios of 'Only allowlisted https sources are fetched' with Admit in internal/egress. Their THEN steps say the lookup succeeds, no mark is written, the canonical URL is fetched once and a url_pin is written. |
| R-17 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-revalidation/spec.md","Scenario: A conditional GET sends the stored validators"],"and `User-Agent: engram-revalidate`, and no `Cookie` or `Authorization` header"] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | The conditional-GET scenario asserts request headers, including User-Agent engram-revalidate. TestRevalidateJob uses a scripted source that sees only the target, and TestEgressConditional never builds the worker's client. |
| R-18 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-revalidation/spec.md","Scenario: A validator-less page is checked after its limit"],"the server sends a GET with no `If-None-Match` and no `If-Modified-Since`, and compares the main-content hash"] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | The THEN says the GET carries no If-None-Match and no If-Modified-Since, but task 4.3 runs in internal/server and sees no request. Check always passes WithValidators from the pin, and no test sends empty values. |
| R-19 | 2 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["specs/source-revalidation/spec.md","Scenario: A stale note stays stale until an owner write"],"`stale_at` and `stale_reason` keep their values"] | fixed | d19f780071c8c885e28ae20d75fd9c2f98b33b6e | 2 |  |  | 'A stale note stays stale until an owner write' is proven against Check in internal/revalidate. Check returns a pin and an outcome, while the record's stale_at is kept or cleared by the job's merge and write, which task 5.4 does not run. |
| R-20 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","D10: Lanes"],"A `url` citation in the full record gains `url_pin`."] | deferred | ticket: https://github.com/seanb4t/engram/issues/1194; reason: Accepted as log in the round 2 plan review; fix during apply or after the change ships. |  |  | severity? should-fix 0.68 | D1 and D10 put a read-only url_pin on each url citation of the full record and a UrlPin on Connect Citation, but no requirement or scenario states that read shape. Task 6.2's TestStaleShapes covers only stale_at and stale_reason. |
| R-21 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","Open Questions"],"The source types of the time limit. This design uses the media class of the answer."] | deferred | ticket: https://github.com/seanb4t/engram/issues/1194; reason: Accepted as log in the round 2 plan review; fix during apply or after the change ships. |  |  | severity? should-fix 0.71 | The open question on media class versus a host class is already answered. A requirement and task 2.1 fix the limit by media class, and switching to a host class would change the spec and a configuration key, so the question cannot stay deferred. |
| R-22 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"The operator removes the host from the allowlist."] | deferred | ticket: https://github.com/seanb4t/engram/issues/1194; reason: Accepted as log in the round 2 plan review; fix during apply or after the change ships. |  |  | severity? should-fix 0.76 | For an allowlisted host whose content changes on each request, the mitigation is that the operator removes the host. No task documents that step: task 2.5 names only the egress note. |
| R-23 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","D2: The stale mark is two record keys that only an owner write clears"],"owner-write path writes `source_baseline_at`, so no job writes it."] | deferred | ticket: https://github.com/seanb4t/engram/issues/1194; reason: Accepted as log in the round 2 plan review; fix during apply or after the change ships. |  |  | severity? should-fix 0.65 | D2 writes source_baseline_at on every owner content write, whatever the flag says. The off requirement says no revalidation key is written while the flag is off, and the proposal lists source_baseline_at among the new keys. No scenario and no Not covered entry settles this case. |
| R-24 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","9. Measurement and gates"],"- [ ] 9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart. Record the counts in a comment on #1094."] | fixed | 7536cd9b1edf47e2472e214228b55804989f679f | 3 |  |  | Task 9.1 is not done. The comments of #1094 that its verification run printed hold no hash-stability counts, so the measurement that design.md Risks asks for before shipping is not recorded. |
| R-25 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","9. Measurement and gates"],"- [ ] 9.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none"] | fixed | 622cf01fd650fe36024456f8ba1449181b8e6cea | 3 |  |  | ver-1.2: Task 9.2 is not done, and its verification run exited 201: task lint:actions failed on a shellcheck SC2337 warning in .github/workflows/release.yaml line 103, a file this change does not touch.; ver-4.2: Task 9.2 is not done, and its gate run `task && task chart:validate` exited 201 in the controller's verification runs.; ver-6.3: Task 9.2 is not done, and its verification run `task && task chart:validate` exited 201. |
| R-26 | 3 | 3 | blocker | in-change | false-test | ["path","cmd/engram/tui_stale_test.go",81] | fixed | 6b549dda834e9a2aa8a60763a5b7dfa4cd421b03 | 3 |  | severity? should-fix 0.86 | In TestTUIStaleDim, the subtest 'A stale row is not muted' checks the stale chip by searching the row for the word stale, but the test itself set the row's summary to 'only stale one'. The check passes even when the state column renders no stale word, so the terminal half of the scenario's 'with a stale chip' THEN is unproven. The web half is proven by ResultRow.browser.test.ts. |
| R-27 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","9. Measurement and gates"],"9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart."] | duplicate | R-24 |  | operator override | severity? should-fix 0.67 | Task 9.1 is not done. Its run (gh issue view 1094 --comments) exited 0 only because the issue exists. The output (runlogs/9.1.log) has no comment that records the hash-stability counts. |
| R-28 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","9. Measurement and gates"],"9.2 Run the full gates. Verify with `task && task chart:validate`."] | duplicate | R-25 |  | operator override | scope? beyond-scope 0.65 | Task 9.2 is not done. Its run of `task && task chart:validate` failed. lint:actions stopped the default task on a shellcheck SC2337 warning in .github/workflows/release.yaml, a file this change does not touch, so the full test suite never ran. |
| R-29 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","9. Measurement and gates"],"- [ ] 9.1 Take the hash-stability measurement of design.md Risks on 50 documentation pages, 24 hours apart."] | duplicate | R-24 |  | operator override | severity? should-fix 0.84 | ver-4.1: Task 9.1 is not done: the hash-stability measurement of design.md Risks is not recorded on #1094.; ver-6.2: Task 9.1 is not done: the hash-stability measurement is not recorded. |
| R-30 | 3 | 3 | blocker | in-change | false-test | ["path","cmd/engram/tui_stale_test.go",38] | fixed | 6b549dda834e9a2aa8a60763a5b7dfa4cd421b03 | 3 |  | severity? should-fix 0.83 | ver-5.1: The subtest 'Record that is archived and superseded' looks for 'archived superseded' in the row whose summary the test set to 'archived superseded one'. The summary text alone satisfies the check, so it passes with no state cell or with the words in the wrong order.; ver-5.2: The subtest 'Record that is expired and stale' looks for 'expired stale' in the row whose summary the test set to 'expired stale one'. The summary satisfies the check, so the order assertion of the THEN cannot fail; only the muted check is real. |
| R-31 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/worker/revalidate_test.go",434] | duplicate | R-107 |  |  | severity? blocker 0.65 | The only test of 'Each job reads its own flag' builds its own revalidate Job with Flag set to flags.WorkerRevalidate. No test reaches the binding in workerJobs: with Flag: flags.WorkerDue at cmd/engram/worker.go:262, every test still passes while a worker with worker.due on and worker.revalidate off runs the revalidation job. |
| R-104 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","unmatched-failure"],"task && task chart:validate"] | duplicate | R-25 |  | operator override |  | a verification run failed and matches no matrix row: exit 201 |
| R-105 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A source that keeps failing becomes stale after its limit"] | fixed | 6b549dda834e9a2aa8a60763a5b7dfa4cd421b03 | 3 |  |  | the requirement 'A source that keeps failing becomes stale after its limit' is PARTIAL: The code produces each THEN: Check counts from a pin's checked_at with its media-class limit, or from the baseline with the other limit, and the job writes the merged reason. But every scenario's THEN is about the note, and TestRevalidateUnverified asserts only the Result of Check. The job's Merge and its write of stale_reason unverified are asserted by no test, so a broken rank or merge would pass. Fix: add a TestRevalidateJob subtest (or assert in TestRevalidateJobLimit) that a timed-out pin checked 200h ago leaves the stored note with stale_reason unverified, and one inside the limit leaves it not stale. |
| R-106 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Rows and detail show derived state in canonical order"] | fixed | 6b549dda834e9a2aa8a60763a5b7dfa4cd421b03 | 3 |  |  | the requirement 'Rows and detail show derived state in canonical order' is PARTIAL: The code produces all three THENs, but the only tests of the order in 'Record that is archived and superseded' and 'Record that is expired and stale' match the summary text the test set, so they cannot fail on a wrong or missing state cell (ver-1, ver-2). |
| R-107 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A named job runs only while its flag is on"] | fixed | 6b549dda834e9a2aa8a60763a5b7dfa4cd421b03 | 3 |  |  | the requirement 'A named job runs only while its flag is on' is PARTIAL: The code holds every scenario, but the only test of 'Each job reads its own flag' sets the revalidate Job's Flag itself. The binding of flags.WorkerRevalidate to the revalidation job in workerJobs (cmd/engram/worker.go:262) is reached by no test that has worker.revalidate off, so a wrong flag there passes the suite (ver-1). |

## Reviewed files

| path | content |
|---|---|
| .claude/skills/engram-console-conventions/SKILL.md | 2f7dbcfb2e35f52916504d85f45295a01c177a2f |
| CLAUDE.md | afc8e1366ed606d7615a7c8978482b755c47f351 |
| Taskfile.yaml | cf71d1821bb56f8d8c68c62971c2641a67395964 |
| charts/engram/templates/_helpers.tpl | a0a891ef3bd84421a82ad8ac38139e17431ab481 |
| charts/engram/templates/worker.yaml | ed7d311136a6326e4ef8b9dfe27fa5b22f405807 |
| charts/engram/values.yaml | fe5904fa7094e8c68ff009421146b929ca65c8aa |
| cmd/engram/client_search_discovery.go | 197a3a9cf81a59f2c1dbb82420a360ef4596d9fa |
| cmd/engram/client_stale_test.go | 639796cc9dab986611f1a8ef1c64145acfdfffa9 |
| cmd/engram/memory_state.go | cd99621c9fe1677b187a998f1c90561c42a8e4ee |
| cmd/engram/memory_state_property_test.go | c39e72b56d9b8efb4642d12eaec043f1417d1df8 |
| cmd/engram/revalidate_provider_test.go | 510ecfa2c956492f6f5497faf5a3bb4568a42ae0 |
| cmd/engram/serve.go | bcd92c9ee7afa167dc4faf5ef65e3d353cf62d29 |
| cmd/engram/tui_list.go | e96dd630c40fd077b31c55c29cc9ef7c278df37e |
| cmd/engram/tui_preview.go | 856d8468ad6ec7d687da3a4572e25e665e2c4e13 |
| cmd/engram/tui_stale_test.go | 60a66dc97d683af9d6293aa5723a1d870f8a6d5b |
| cmd/engram/worker.go | e0b34506fb875470125cc16ad2a6205a3a7803eb |
| cmd/engram/worker_test.go | 7724bf7f5482e6fe231d9e08eeb89abec13b1612 |
| docs-site/src/content/docs/guides/cli.md | 0d636eafda8d5fe530dd2ea099b6ebfca54b6866 |
| docs-site/src/content/docs/guides/configure.md | 62fec5b01ad07732a469a2e0db9880acf3b77449 |
| docs-site/src/content/docs/reference/flags.md | b3a938dd55a2d56c5232ca07bfa5385edc0bfcd1 |
| docs-site/src/content/docs/reference/memory-record.md | c5ca017a27b12c7e5ae4eb19821b4e861d397b9f |
| docs-site/src/content/docs/reference/tools.md | 7df987641ee474b9845e3b9169d2d0582ddbb52b |
| gen/go/engram/v1/engram.pb.go | 6203b06f31734d607f7a655ea0456d719ad83299 |
| gen/ts/engram/v1/engram_pb.ts | ea19aa1bb079f9fd45fec110f5b3caca16aee039 |
| internal/config/config.go | b0313e8908a13d818ce26618a10c175033a7b790 |
| internal/config/fetch.go | e5e6e06945bb664891e35b11d65dfcc461806eae |
| internal/config/registry.go | c5f5cff66c6cad600a95cef14bb6fb8ca6108021 |
| internal/config/revalidate.go | 413e28c41ed1fb53232d0c4e63ea3b2888552bea |
| internal/config/revalidate_test.go | ca5a0057bbeff38547ee7b0a1f891bd2d06548d5 |
| internal/config/validate.go | 42213f874f276e4b6312caa35c71dab898cae3a1 |
| internal/config/worker.go | 3f5e4ea18e502c026b9004f2fccc823f0ce17b24 |
| internal/config/worker_test.go | f7efb6947cc5ebcbafbe9245112d5011df43387d |
| internal/egress/egress.go | 60efd7c56e9aba54bc0d2aaa9779337fde8307ad |
| internal/egress/egress_test.go | f4ca72e5cee8765b6414da5e6840f70e39b24669 |
| internal/egress/target.go | f5446ec982368255f51c015ace616a52dd911a02 |
| internal/egress/target_test.go | 6e5d13d5817384d5f03c3ca6d464bf90d28f6900 |
| internal/fetch/builtin.go | f89a4cf4eb823286f93ada825fb720926a33469e |
| internal/fetch/fetch.go | 1cfbb3c6287bf4c021cb5f241f066412f94c9172 |
| internal/flags/registry.go | a8f99594eab237494aa2e4e366de90a20fcc611d |
| internal/revalidate/check_test.go | 222c746a1ffc4ab12582d06bb4489eeb3e17bcd3 |
| internal/revalidate/outcomes_test.go | dc779a1618efd3c73f124beba477678ed1680897 |
| internal/revalidate/revalidate.go | 57af0bad00d9b725bab8b307c2bcf0a67f4d9660 |
| internal/revalidate/revalidate_test.go | f75559a4fe4237ea7560a41163c64f3dc7536185 |
| internal/server/connectapi.go | 74985df2f4c4745fea09b6272e997ebaf9506742 |
| internal/server/connectapi_parity_test.go | e67160b9160f9db12ab40497fe38d762123771d4 |
| internal/server/connectdescriptor_test.go | 4c6bbc5aeda1dd9ecd26faa9f6084d0684658be1 |
| internal/server/discoverynotes_origin_test.go | 4d7744e4b1b3ae079eda32dacf777037cb78ed1a |
| internal/server/fakestore_test.go | 64a36b3e107fe41644d97620a8710dafef9af7b2 |
| internal/server/fetch.go | 169ab9dcc8ccb5710cbe2fddaf081db2573653f0 |
| internal/server/fetch_property_test.go | 16badbfc00dba058eed8200a73a06dff762e8899 |
| internal/server/fetch_test.go | dbcf3fe40f3c1d7f949857ac6d527d239e9ee1ff |
| internal/server/idqueue.go | 5431ce19edb249d78067716774d6f758ad363159 |
| internal/server/model_revalidatejob_test.go | 37b6f2749f21e3cfab752254c67a487230bad44a |
| internal/server/model_stalerecall_test.go | 4e2ff091206a732ac100dafb1947e9dc9fc61823 |
| internal/server/queue_export_test.go | d210454721a40c21e8c1e2e42072cb6ef672e6e8 |
| internal/server/revalidate.go | ee661a7bf34d8045fff94f01cf8feefe5372158d |
| internal/server/revalidate_owner_test.go | 1f37ca4be15d0f6967598f4c33562f92395eddbf |
| internal/server/revalidate_test.go | e4f4afd3367e2e2f7fe0c1a66f06f6d9ad480f42 |
| internal/server/stalerecall_test.go | 2cf202c6ec9c12d54de3215bf83b47d43284a8ca |
| internal/server/staleshapes_test.go | 0861f6691f9020dfcc313414187b7056c4d329c5 |
| internal/server/store_iface.go | 07a351fb45a3d36d6813644def80edca8a09f90d |
| internal/server/summary.go | f143c128ee7c5b959f07657b887bc04099df28f6 |
| internal/server/tools.go | ee469289d2d7850d2823b5a3eea277f1f171f9a0 |
| internal/server/tools_test.go | 318f0cd8065e91e10bc145ee967cd6f7f695c43a |
| internal/server/usagequeue.go | absent |
| internal/server/usagequeue_test.go | 13d6b1dfd65239f3388aa9a1cb41acc1de1241df |
| internal/skills/data/curating-memory/SKILL.md | a0e1c27e1b71f7d688fca4acb089f20853ccda4a |
| internal/skills/data/discovering/SKILL.md | 5a5e0506046003827875b658d72cde63313bece5 |
| internal/store/due.go | ee9b6e3e2cbc1c868f09d8fbb6e150df02fee01d |
| internal/store/due_test.go | af22832d8ff225aa75b844687469c4a872f7cc62 |
| internal/store/provision_test.go | b20b35a6daa4e35e03bb154e892c49f576c226b3 |
| internal/store/revalidate.go | 55b43e3b3af46ac6a283a0007f7789e5b100b3ff |
| internal/store/revalidate_test.go | b87350d551f6351b46313cbcfb649f0a2c369cbc |
| internal/store/schemaversion_compat_test.go | 1663e5026608553245a103ac87d39bcc50cb7c60 |
| internal/store/schemaversion_recallgate_test.go | dad153d75989fe20fda3c6f8356cde74f52e02bc |
| internal/store/schemaversion_stamp_gate_test.go | c26cf365a795268178c78a8bf2be0459920f38c7 |
| internal/store/schemaversion_stamp_test.go | 0f136af2043b631400752ff1995fdbc7199f0794 |
| internal/store/schemaversion_test.go | e3ad7f3f889407c9baebe025173b566172a46a51 |
| internal/store/store.go | 508f4e92d5b624b9012fcb05daa3084ad7345c1b |
| internal/store/store_test.go | bb3924a62cda68979c13d3148be48f11f13add46 |
| internal/store/summarize_test.go | a45638677cff3cd8be97c776e7b42bd4e924625a |
| internal/store/usage_test.go | 24fea4928601a6304a9357ad2e53e35585b56d00 |
| internal/telemetry/metrics.go | 5a303da371674f922d45a4e2196f1506861347a0 |
| internal/webauth/static/_app/immutable/assets/ResultsList.D8LdTh9p.css | absent |
| internal/webauth/static/_app/immutable/assets/ResultsList.lQ-CpXTs.css | e752addac753d97ca8277a3f4c40dbfdfe9ec5a3 |
| internal/webauth/static/_app/immutable/chunks/0bBEdYLs.js | 44c1144d0c2adf376cf34fc16227d60a7ac42f01 |
| internal/webauth/static/_app/immutable/chunks/B5dWWVKU.js | 0c037e1f050690bab736c9b78d79427e9c0c4ca5 |
| internal/webauth/static/_app/immutable/chunks/B5td8J0z.js | absent |
| internal/webauth/static/_app/immutable/chunks/B6cpwdj7.js | absent |
| internal/webauth/static/_app/immutable/chunks/BE4TdwXs.js | absent |
| internal/webauth/static/_app/immutable/chunks/BTLQcgKN.js | absent |
| internal/webauth/static/_app/immutable/chunks/BTiKfb0p.js | 5626a39485fabfb05698c4134c1bf5417552af16 |
| internal/webauth/static/_app/immutable/chunks/BX7i1Rsl.js | c76924c7eb2df025d8d973b32c1d7efc3ce04a2b |
| internal/webauth/static/_app/immutable/chunks/BZtYrwpR.js | 10a21e81eb32bbf5f1faec0b6db77bfd6bb7a02c |
| internal/webauth/static/_app/immutable/chunks/Bcr9YpNm.js | absent |
| internal/webauth/static/_app/immutable/chunks/Beo65N0O.js | 2346bc4055add83ffa632878d1329dfdac0a5b83 |
| internal/webauth/static/_app/immutable/chunks/BhB37kkQ.js | absent |
| internal/webauth/static/_app/immutable/chunks/BizLYu-a.js | b6ba4a0009266e0027e6aa441332e8e8cd1cd8bc |
| internal/webauth/static/_app/immutable/chunks/BkiLmzVm.js | cab731398046ba3ffac9b28d076905890ceeece0 |
| internal/webauth/static/_app/immutable/chunks/BmXlbhRn.js | absent |
| internal/webauth/static/_app/immutable/chunks/BoLvGcgN.js | 75dbd219444a7b9a817b4f519a1f5254e94716cd |
| internal/webauth/static/_app/immutable/chunks/BuTnoD9T.js | absent |
| internal/webauth/static/_app/immutable/chunks/C18TGD4a.js | 931700a620f5da70b9166941d4bb9d6498155f07 |
| internal/webauth/static/_app/immutable/chunks/C56JXrs1.js | absent |
| internal/webauth/static/_app/immutable/chunks/C5_cTVMB.js | 24459dd17a56476245c9b7ef49c1c7e8f983b0c2 |
| internal/webauth/static/_app/immutable/chunks/C6_KuKSf.js | absent |
| internal/webauth/static/_app/immutable/chunks/CJj8avuu.js | absent |
| internal/webauth/static/_app/immutable/chunks/CMLrIYOE.js | absent |
| internal/webauth/static/_app/immutable/chunks/CVD3tLUo.js | absent |
| internal/webauth/static/_app/immutable/chunks/CZ2QELpE.js | 1fcfddb8391c65f6ce5e5c7727dbf1599c653a52 |
| internal/webauth/static/_app/immutable/chunks/CdYoJSI_.js | absent |
| internal/webauth/static/_app/immutable/chunks/Ci3WP1ds.js | f959f981fe83d9f3ecea2eb41ac46297cdc37a68 |
| internal/webauth/static/_app/immutable/chunks/CkI_usvm.js | absent |
| internal/webauth/static/_app/immutable/chunks/Cn1b84AL.js | 40701730144a2903900d9dc222656a0b676a9032 |
| internal/webauth/static/_app/immutable/chunks/CqjpGr_F.js | cf6dd85a1d4cba4ce2e34754b75a1814947187aa |
| internal/webauth/static/_app/immutable/chunks/D-RkmPW0.js | 5fb01fc2fdaf915c05ceef7da2cd19568d409aed |
| internal/webauth/static/_app/immutable/chunks/D0blhG6A.js | a7e870d4f48d28fbaeee9993cd4feaa4edf6e207 |
| internal/webauth/static/_app/immutable/chunks/D1GgMto4.js | 23d00a68eecb485db6c5efe9403183a29fef27c7 |
| internal/webauth/static/_app/immutable/chunks/D32Rhr3f.js | absent |
| internal/webauth/static/_app/immutable/chunks/DE1FWLY2.js | absent |
| internal/webauth/static/_app/immutable/chunks/DEnUECPj.js | absent |
| internal/webauth/static/_app/immutable/chunks/DTN33xoO.js | absent |
| internal/webauth/static/_app/immutable/chunks/DbBf-_El.js | 19fe8dbbaf48d06d8f5375d5a4b6ea445c977605 |
| internal/webauth/static/_app/immutable/chunks/Dizi5YoD.js | bcffab874bb468e98887d3e762739ead1862875b |
| internal/webauth/static/_app/immutable/chunks/DpRPOhox.js | 5ceb0c9bdebb3e00d6f2ba499f7417f528d65045 |
| internal/webauth/static/_app/immutable/chunks/DrDZcfi2.js | absent |
| internal/webauth/static/_app/immutable/chunks/DsA5tW-B.js | 8c33a7fe38e6c4f25620890f5146c1be05f04a27 |
| internal/webauth/static/_app/immutable/chunks/DtuNjoQd.js | absent |
| internal/webauth/static/_app/immutable/chunks/DxBrmtxE.js | absent |
| internal/webauth/static/_app/immutable/chunks/DyQqNixy.js | 774339df4fc6e9009e085a8cd66c6ebd52bfecba |
| internal/webauth/static/_app/immutable/chunks/JFBQg3vk.js | absent |
| internal/webauth/static/_app/immutable/chunks/PFfNvrds.js | absent |
| internal/webauth/static/_app/immutable/chunks/XzhpJRCv.js | absent |
| internal/webauth/static/_app/immutable/chunks/fpOtEzMa.js | 80ec69b7c8c8beb9ab238f7aa3fcc8548b15eadd |
| internal/webauth/static/_app/immutable/chunks/frhWKLPu.js | absent |
| internal/webauth/static/_app/immutable/chunks/h6XT4T4r.js | d395ff7d1f213128a45eaabc9acb0e982b56ed7a |
| internal/webauth/static/_app/immutable/chunks/hBLsgx8f.js | 9b789a7e7b299ec9fa6daa4fd6d6a9bee51b93a7 |
| internal/webauth/static/_app/immutable/chunks/ksjqGJ5F.js | absent |
| internal/webauth/static/_app/immutable/chunks/mLW4SXx1.js | 8dbf34bbe32e60f38092627c2243540a253e75e7 |
| internal/webauth/static/_app/immutable/chunks/vwnLVR-V.js | a4878eb17ceb18369b84adb9129f6aae720085b2 |
| internal/webauth/static/_app/immutable/chunks/zK1daGfZ.js | absent |
| internal/webauth/static/_app/immutable/entry/app.BkY-vywi.js | absent |
| internal/webauth/static/_app/immutable/entry/app.DUud24hO.js | 55074f6f53aa3c45f23f7f8d91dfe846e3c55624 |
| internal/webauth/static/_app/immutable/nodes/0.BnT4h6v_.js | cb6003c0137a16a892d058e2bfafd2b5a516e18f |
| internal/webauth/static/_app/immutable/nodes/0.DDBxyfPz.js | absent |
| internal/webauth/static/_app/immutable/nodes/2.B_klQMMw.js | 46ce3a7e760a3c2b2dbabdb97e467f6cbb0410b5 |
| internal/webauth/static/_app/immutable/nodes/2.Dv6MaGn5.js | absent |
| internal/webauth/static/_app/immutable/nodes/3.B6tDGq4A.js | absent |
| internal/webauth/static/_app/immutable/nodes/3.DlV0a5Sm.js | 9c1766fa7884ecc57a1f757145c8aa11ff10085a |
| internal/webauth/static/_app/immutable/nodes/4.DsVbiaYb.js | absent |
| internal/webauth/static/_app/immutable/nodes/4.wK2ENz_2.js | be63d09cb1c1d017300c9ba9d25146bffb0a8488 |
| internal/webauth/static/_app/immutable/nodes/5.Cim3UHXH.js | fd6bbb5012b92e8211cc3b6e8f76c0b6d3192a9b |
| internal/webauth/static/_app/immutable/nodes/5.DZsIUnUW.js | absent |
| internal/webauth/static/_app/immutable/nodes/6.BEFtBoU-.js | 2c14e91b784d309da30b41a58e4c9ba59c33077f |
| internal/webauth/static/_app/immutable/nodes/6.hyHsBL-o.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.BFQ_RBjS.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.C0UaFCdt.js | 0d444215c02dac4db05dea29e5eeb12818e7bd0a |
| internal/webauth/static/index.html | d37615d3fab4d4b98e1c04ae58b4859aa73e2f10 |
| internal/worker/jobstore.go | cbe917639bd9f5e6df4fe14cfa2dacdc0a11f4e9 |
| internal/worker/revalidate.go | 6f61432e7b1f4a402817380348176590ef9c030a |
| internal/worker/revalidate_test.go | ec21679d1a38fa234e826c85a04dfee6d5b1bd49 |
| internal/worker/worker_test.go | 2b164fb6932bfeb9a44c951d38c77d026906b996 |
| openspec/changes/discovery-source-revalidation/.openspec.yaml | 5c3a174b73c5ce6eec3778d5a617ecde9302ca4f |
| openspec/changes/discovery-source-revalidation/clarify.md | 9c7a168512b4ab39a46b39bb120e93deff524d5a |
| openspec/changes/discovery-source-revalidation/design.md | 1887a3c0832b507655054cad9558c05956bf7251 |
| openspec/changes/discovery-source-revalidation/proposal.md | bfd92d6b81352c721cf4a55edd15b58036a79f26 |
| openspec/changes/discovery-source-revalidation/specs/cli-memory-verbs/spec.md | dc6a7a62893ecca206198e7e52dd46954a635e1f |
| openspec/changes/discovery-source-revalidation/specs/derived-state/spec.md | e655ebec0c9d509937864f752afc0ee06342df33 |
| openspec/changes/discovery-source-revalidation/specs/source-revalidation/spec.md | 9babd94f534def7d6f72d19e135f7575610e9e28 |
| openspec/changes/discovery-source-revalidation/specs/terminal-console/spec.md | a01f1becba5ec4ba725faf355a39b96fd17fb927 |
| openspec/changes/discovery-source-revalidation/specs/worker-role/spec.md | b4bb59124650da04b3f117696fcbd87f8f7dd260 |
| openspec/changes/discovery-source-revalidation/tasks.md | sha256:6b3fce473f3414fcba5a4096d976648892f95a96e6bb5781bea523f51de495be |
| openspec/review.json | absent |
| proto/engram/v1/engram.proto | 7ca954269d15c684363a6afef2f443b9d83e6ae1 |
| skill/engram/skills/curating-memory/SKILL.md | a0e1c27e1b71f7d688fca4acb089f20853ccda4a |
| skill/engram/skills/discovering/SKILL.md | 5a5e0506046003827875b658d72cde63313bece5 |
| ui/src/lib/components/DetailPane.svelte | 7fa07a7515bdc30984269bd6a8739790f4d7457b |
| ui/src/lib/components/MemoryDetail.svelte | 2e7d83dbdffde5a7edd1247ebfe59b586d70ce2c |
| ui/src/lib/components/ResultRow.browser.test.ts | df458aab079ae4068f13a89f9e52c170b69bf1b5 |
| ui/src/lib/components/ResultRow.svelte | f857322f5f409eef0172fa8b3e0dd22899edd6cc |
| ui/src/lib/gen/engram/v1/engram_pb.ts | ea19aa1bb079f9fd45fec110f5b3caca16aee039 |
| ui/src/lib/memorystate.test.ts | a189f5934a35651f449e1bdb11a318c6c5ac066b |
| ui/src/lib/memorystate.ts | d291b669b5f646fe6a68bed995672a79a4010d9b |

## Plan review (2026-12-08)

Verdict approve-with-notes at head 06e46e25766b7e3d0edb9aef031515f20e5af850.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|
| R-7 | plan-approach | should-fix | in-change | D7 moves fetchArgs to Admit (Shape then Check). At head, the allowlist Check runs only after the fetch-enabled gate, so with fetch off an off-list host would fail with hint=enum instead of returning enabled=false. | design.md > D7: One outbound path, shared with the fetch tool — "`fetchArgs` and `fetchSource` call it in place of their two steps" | In D7 and task 1.3, keep Shape alone in fetchArgs and call Admit (or Check) only in fetchSource after the fetchEnabled gate, so TestFetchDisabled passes unchanged. |  |  | wrong-behaviour |
| R-8 | plan-approach | should-fix | in-change | Task 3.3 puts the D2 clear in Store.Update as if it were the content write. At head, Store.Update also serves tags-only and queries-only updates, always gets a content string, and upserts the whole payload from a snapshot. The plan gives it no content-changed signal, and its in-lock re-read does not carry the job keys. | tasks.md > 3. Store keys — "Add the clear of design.md D2 to the owner content write in `Store.Update`" | In D2 and task 3.3, clear only when updateMemory's contentChanged is true, for example with a flag argument to Store.Update. Refresh url_pins, stale_at, stale_reason, revalidate_requested_at and revalidated_at in the in-lock re-read, as the due marks are, so a tags-only update keeps a concurrent job write. Add a tags-only race subtest to TestRevalidateOwnerWrite. |  | severity? blocker 0.64 | unmet-requirement |
| R-9 | plan-approach | should-fix | in-change | The compact-view scenario uses search_discovery 'without full'. At head, search_discovery has no full argument and returns the full store.Memory, so TestStaleShapes passes even when toRecallView never copies stale_at. | specs/derived-state/spec.md > Scenario: Compact recall view of a stale record — "- **WHEN** `search_discovery` returns a stale record without `full`" | Write the scenario with `search_memory` or `list_memory` without `full`, which return recallView, and keep the search_discovery check under the full-record shape. |  |  | false-test |
| R-10 | plan-edges | should-fix | in-change | A tags-only or queries-only update_memory upserts the whole payload from the caller's snapshot. No task refreshes the five job keys inside the lock, so a stale mark the job writes meanwhile is erased (I6). | design.md > Invariants — "I6: Only an owner write with `content` removes `stale_at`. Enforced: `internal/store/store.go`. Test: `TestModelRevalida" | In task 3.3, copy url_pins, stale_at, stale_reason, revalidate_requested_at and revalidated_at from fresh inside the lock of Store.Update when content is unchanged, beside the due marks at store.go:2703. Add a TestRevalidateOwnerWrite subtest: FetchForUpdate, then SetServerFields writes stale_at, then a tags-only update; assert stale_at survives. Split the owner tag update of TestModelRevalidateJob into a snapshot and a write operation. Verify with go test -v ./internal/server -run 'TestRevalidateOwnerWrite\|TestModelRevalidateJob'. |  |  | wrong-behaviour |
| R-11 | plan-edges | should-fix | in-change | The requirement names store_discovery with an id as a clearing write and says the baseline becomes the write time. Its scenarios and task 3.3 test only update_memory and supersede, so the Replace path and source_baseline_at go untested. | specs/source-revalidation/spec.md > Requirement: An explicit owner write clears the stale state — "The writes are `update_memory` with `content` and `store_discovery` with the `id` of the note." | Add TestRevalidateOwnerWrite subtests 'A replace by id clears the stale state' (store_discovery with the id of a stale, marked note: no stale_at, stale_reason, url_pins or revalidate_requested_at, and source_baseline_at equals the write time) and 'An update with content sets the baseline'. Verify with go test -v ./internal/server -run TestRevalidateOwnerWrite. |  |  | unmet-requirement |
| R-12 | plan-edges | should-fix | in-change | After a job run writes revalidate_requested_at as null, the next due lookup must mark again. No planned test passes a null mark to RevalidateUnmarkedMatch or to the lookup's no-mark check, nor round-trips an absent key through payload(). | design.md > D5: The job is a worker `Job` that writes through the job store — "and every reader treats a null mark as absent" | Add TestRevalidateStore subtests 'A null mark is marked again' (SetServerFields writes nil, then MarkRevalidation sets a value) and 'An absent mark is marked'. Add a store subtest that runs Store.Update on a record with no revalidation keys and asserts the payload then holds no revalidate_requested_at, stale_at or url_pins key. Verify with go test -v ./internal/store -run TestRevalidateStore. |  |  | wrong-behaviour |
| R-13 | plan-edges | should-fix | deviates-design | A citation whose checks have always failed has no pin, so no checked_at and no media class. The D6 row never gives it unverified, so a source behind a login never becomes stale, against the proposal and Not covered. | proposal.md > What Changes — "has had no successful check for longer than the limit becomes stale with reason `unverified`."; scope basis: design.md > D6: Check outcomes — "`unverified` only for a pin whose `checked_at` is older than its limit" | Give D6 a clock for a citation with no pin: the baseline instant (source_baseline_at, else created_at) with the other-class limit. Apply it in revalidate.Check. Add TestRevalidateUnverified subtests 'A source that never answered' (no pin, created 800h ago, timeout gives unverified) and the same at 2h (not stale). Verify with go test -v ./internal/revalidate -run TestRevalidateUnverified. |  | scope? in-change 0.87 | wrong-behaviour |
| R-14 | plan-edges | should-fix | in-change | The spec counts unverified from the media-class limit, while D6 says 'its limit', and a validator pin's limit is MAX_AGE. The scenarios fix no validators, so no test tells the two apart for a pin with an etag. | specs/source-revalidation/spec.md > Requirement: A source that keeps failing becomes stale after its limit — "IF a check fails and the last good check is older than the media-class limit, THEN the server SHALL set `stale_reason` `" | Change 'its limit' in the D6 row to 'its media-class limit'. Add a TestRevalidateUnverified subtest: pin with etag "v1", media class html, checked_at 30h ago, a timeout; assert the note is not stale. Verify with go test -v ./internal/revalidate -run TestRevalidateUnverified. |  |  | unmet-requirement |
| R-15 | plan-edges | should-fix | in-change | No planned test passes now equal to checked_at plus the limit, so the choice of > or >= in the due function and in the unverified rule is untested. The scenarios use 100h, 169h, 200h and 2h against 168h, and 4.1 names no oracle. | tasks.md > 4. The mark on use — "Add `TestPropertyRevalidateDue`, a rapid property over pins, clocks and limits." | In TestPropertyRevalidateDue, draw now as checked_at + limit + {-1s, 0, +1s} plus a wide range, as windowOffset does in cmd/engram/memory_state_property_test.go. Assert a stated oracle, for example due == now.Sub(checked_at) > limit, for MAX_AGE and each class. Add the same three offsets as subtests of TestRevalidateUnverified. Verify with go test -v ./internal/revalidate -run 'TestPropertyRevalidateDue\|TestRevalidateUnverified'. |  |  | false-test |
| R-16 | plan-edges | should-fix | in-change | Task 1.1 proves the scenarios of 'Only allowlisted https sources are fetched' with Admit in internal/egress. Their THEN steps say the lookup succeeds, no mark is written, the canonical URL is fetched once and a url_pin is written. | tasks.md > 1. The shared outbound path — "Add `TestEgressAdmit` with one subtest per scenario of "Only allowlisted https sources are fetched", titled by the scena" | Add TestRevalidateMark subtests in internal/server for each refused ref (http, user information, port 8443, a subdomain, a host off the list, the unparseable https://[::1). Assert the lookup succeeds, no mark is written and the captured log holds no 'secret'. Add a TestRevalidateJob subtest for https://PKG.go.dev./net/http: one fetch of the canonical URL and a url_pin keyed by it. Verify with go test -v ./internal/server -run TestRevalidateMark and go test -v ./internal/worker -run 'TestRevalidateJob$'. |  |  | unmet-requirement |
| R-17 | plan-edges | should-fix | in-change | The conditional-GET scenario asserts request headers, including User-Agent engram-revalidate. TestRevalidateJob uses a scripted source that sees only the target, and TestEgressConditional never builds the worker's client. | specs/source-revalidation/spec.md > Scenario: A conditional GET sends the stored validators — "and `User-Agent: engram-revalidate`, and no `Cookie` or `Authorization` header" | Add a subtest that builds the provider through the same constructor that workerJobs uses (fetch.NewBuiltin over egress.New with EgressSettings), with the egressSeam test seam pointing at an httptest TLS server that records each request. Assert If-None-Match "v1", If-Modified-Since, User-Agent engram-revalidate, and no Cookie or Authorization header. Verify with go test -v ./cmd/engram -run TestWorkerCommand or ./internal/worker -run 'TestRevalidateJob$'. |  |  | unmet-requirement |
| R-18 | plan-edges | should-fix | in-change | The THEN says the GET carries no If-None-Match and no If-Modified-Since, but task 4.3 runs in internal/server and sees no request. Check always passes WithValidators from the pin, and no test sends empty values. | specs/source-revalidation/spec.md > Scenario: A validator-less page is checked after its limit — "the server sends a GET with no `If-None-Match` and no `If-Modified-Since`, and compares the main-content hash" | Add TestEgressConditional subtests 'empty validators send no header' (WithValidators("", "")) and 'an etag alone' (only If-None-Match). Prove the second scenario of 4.3 in internal/revalidate with an httptest server behind the test seam: assert neither header and a hash compare. Verify with go test -v ./internal/egress -run TestEgressConditional. |  |  | unmet-requirement |
| R-19 | plan-edges | should-fix | in-change | 'A stale note stays stale until an owner write' is proven against Check in internal/revalidate. Check returns a pin and an outcome, while the record's stale_at is kept or cleared by the job's merge and write, which task 5.4 does not run. | specs/source-revalidation/spec.md > Scenario: A stale note stays stale until an owner write — "`stale_at` and `stale_reason` keep their values" | Add a TestRevalidateJob subtest: a record with stale_at T0, stale_reason changed and a pin with etag "v1", and a scripted 304. Assert the stored stale_at is T0 and stale_reason is changed, and that the job's write holds no stale key. Verify with go test -v ./internal/worker -run 'TestRevalidateJob$'. |  |  | unmet-requirement |
| R-20 | plan-approach | suggestion | in-change | D1 and D10 put a read-only url_pin on each url citation of the full record and a UrlPin on Connect Citation, but no requirement or scenario states that read shape. Task 6.2's TestStaleShapes covers only stale_at and stale_reason. | design.md > D10: Lanes — "A `url` citation in the full record gains `url_pin`." | Add a scenario, for example under source-revalidation, saying that get_memory and Connect GetMemory return url_pin with the D1 fields on a checked url citation. Cover it in TestStaleShapes. |  | severity? should-fix 0.68 |  |
| R-21 | plan-approach | suggestion | in-change | The open question on media class versus a host class is already answered. A requirement and task 2.1 fix the limit by media class, and switching to a host class would change the spec and a configuration key, so the question cannot stay deferred. | design.md > Open Questions — "The source types of the time limit. This design uses the media class of the answer." | Remove the question from Open Questions, or record it as a rejected alternative under D6 or D9. |  | severity? should-fix 0.71 |  |
| R-22 | plan-approach | suggestion | in-change | For an allowlisted host whose content changes on each request, the mitigation is that the operator removes the host. No task documents that step: task 2.5 names only the egress note. | design.md > Risks / Trade-offs — "The operator removes the host from the allowlist." | Name this operator step in task 2.5 for guides/configure.md. |  | severity? should-fix 0.76 |  |
| R-23 | plan-approach | suggestion | in-change | D2 writes source_baseline_at on every owner content write, whatever the flag says. The off requirement says no revalidation key is written while the flag is off, and the proposal lists source_baseline_at among the new keys. No scenario and no Not covered entry settles this case. | design.md > D2: The stale mark is two record keys that only an owner write clears — "owner-write path writes `source_baseline_at`, so no job writes it." | In D2, either write source_baseline_at only while the flag is on or name it as outside 'revalidation key'. Also say whether it is written on non-discovery records. |  | severity? should-fix 0.65 |  |

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
