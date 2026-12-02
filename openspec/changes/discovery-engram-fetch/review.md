---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T02:21:01+00:00
head: 029d05d21efc28a5acb48b89eccd76cb1e3a2049
round: 6
next_id: 34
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
| R-27 | verify | blocker | in-change | The only test of the scenario 'A PDF answer' computes its expected hash with hashOf, the same helper that Extract uses. No test at head pins the hash as SHA-256 lower-case hex, the algorithm that the requirement and D5 name so that a receipt hash and a #1094 revalidation hash compare. A hashOf that used another digest, or returned a constant, passes every egress and server test. | internal/egress/content_test.go:50 — "if c.Media != MediaPDF \|\| c.Text != "" \|\| c.Hash != hashOf(body) {" | In the 'A PDF answer' subtest, compare c.Hash with an independent value: a literal lower-case hex SHA-256 of the fixed body, or hex.EncodeToString of sha256.Sum256(body) written in the test. Do the same at content_test.go:66 for the text answer. |  | severity? should-fix 0.68 | false-test |
| R-32 | verify | blocker | in-change | the requirement 'The main text and its hash' is PARTIAL: The code produces both scenarios, and the white space scenario is proved by TestEgressContent and TestPropertyContentHash. The only test of 'A PDF answer' takes its expected hash from the production helper hashOf, so no test pins the SHA-256 that the requirement names (ver-1). | review > requirement — "The main text and its hash" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-33 | verify | blocker | in-change | the requirement 'A fetch returns a reduced answer and the source facts' is PARTIAL: The code produces each THEN: runFetch copies the source facts and Reduce cuts the answer to runes. But the tests of 'A long model answer' and its multi-byte case pass the bound to summarize.New and never set ENGRAM_FETCH_MAX_ANSWER_CHARS, so the key-to-reducer wiring is untested (ver-1). The test of 'A documentation page answers the question' uses a scripted provider where the GIVEN names the built-in one, and no test runs the field mapping of fetch.Builtin (ver-2). | review > requirement — "A fetch returns a reduced answer and the source facts" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-28 | verify | should-fix | in-change | The scenarios 'A long model answer' and 'A long model answer of multi-byte characters' start from ENGRAM_FETCH_MAX_ANSWER_CHARS=100, but their tests pass 100 straight to summarize.New in the rig. No test sets the key and checks the cut, so the path from the key to the reducer is never run. If buildFetcher passed another bound to summarize.New, such as the summary max chars, every test would still pass. The builder subtest checks only inputChars and the allowlist. | specs/source-fetch/spec.md > Scenario: A long model answer — "**GIVEN** `ENGRAM_FETCH_MAX_ANSWER_CHARS` is `100`" | Add a subtest that builds the fetcher with fetcherFromConfig or buildFetcher, with MaxAnswerChars "100" and cfg.OpenAI.ChatBaseURL set to a scripted model that answers 300 runes of €. Call f.reducer.Reduce and assert exactly 100 runes of valid UTF-8. |  |  | false-test |
| R-29 | verify | should-fix | in-change | The scenario 'A documentation page answers the question' names the built-in provider. Its test uses scriptedProvider, which returns the expected status, ETag, media class and hash itself. No test runs the field mapping of fetch.Builtin. TestFetchWiring calls the built-in provider but asserts only the request headers and the second precision. So if builtin.go dropped or swapped ETag, Media, Hash or Status, or dropped the Failure status copy that the 404 and too_large results depend on, every test would still pass. | specs/source-fetch/spec.md > Scenario: A documentation page answers the question — "**GIVEN** the built-in provider is on and the source host is allowlisted" | In TestFetchWiring, make the loopback server answer text/html with an ETag and a Last-Modified, and assert page.Status 200, the ETag, the Last-Modified, Media html and a non-empty Hash. Add a subtest where the server answers 404 and assert an http_error Failure with page.Status 404 and the final URL. |  |  | false-test |
| R-30 | verify | should-fix | in-change | covered row 'Read verb row' has no verification run | review > not-run — "Read verb row" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |
| R-31 | verify | should-fix | in-change | covered row 'Delete row' has no verification run | review > not-run — "Delete row" | run the covering test and record it in verification-runs.txt |  |  | unmet-requirement |

## Repeats

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-1 | blocker | deferred | Owner split of 2026-12-01 (clarify Q1): lookup first waits for the URL lookup of #1093; it moves to the Part B follow-up issue. | https://github.com/seanb4t/engram/issues/1113 |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 31aab3ec65df2cc35c4c74f29b893f2f3873d7b0 | 5bfb075517c0f6d227cc42c2d8e12c1c17cdb88984fa2aee899becf398d0fc84 | d80fe4e39a79 | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | 8444ebb1e4a63a59a5ecccc88ab2f8fc6784b9ba | 23d19791cceb1770a26e6d175fb6579702014e1a897c72feec653b1caeef0439 | 28588a646a17 | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 383ef29f7c4e583748f0e62473df35c0dfed5205 | 86e74dbc5bc9e318851f0feadeb1e0489ea7646577b12ab4a3e80b317c3a786f | 28588a646a17 | changes-requested | 7 | 0 | 0 | 17 |  |
| 4 | implementation | retry | 104a265b474ff70383f5935262049bce158b0df8 | bbb3af545dcfad70bb1817b42e2a6b4a0fa5b42111b0d258a91c9d4e1589291e | 28588a646a17 | changes-requested | 1 | 0 | 1 | 6 |  |
| 5 | implementation | retry | 2b0461a8069a00408f9fa4e5c76de53a58badf47 | bbb3af545dcfad70bb1817b42e2a6b4a0fa5b42111b0d258a91c9d4e1589291e | 28588a646a17 | approve | 0 | 0 | 0 | 2 |  |
| 6 | implementation | pass | 029d05d21efc28a5acb48b89eccd76cb1e3a2049 | 56090ec49d015429936d0423499fe2b5e32e9f6b3887c8c1d1fb987500e485a9 | 28588a646a17 | changes-requested | 7 | 0 | 0 | 0 |  |

## Judge

judge: 6 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A page is fetched with a question | MET | cmd/engram/client_fetch.go:33 — "if strings.TrimSpace(fetchQuestion) == "" {"; cmd/engram/client_fetch.go:47 — "if !resp.Msg.GetEnabled() {"; cmd/engram/client_fetch.go:72 — "line("origin", r.GetOrigin())"; cmd/engram/client_fetch.go:45 — "return wrapRPCError(err)"; cmd/engram/client_fetch_test.go:53 — ""origin: external", "notice: " + fetchNoticeText, "status: 200", "content_hash: 4f2c", "receipt: v1.abc"}"; cmd/engram/client_fetch_test.go:63 — "if err != nil \|\| stdout != "" \|\| strings.Count(stderr, "\\n") != 1 \|\| !strings.Contains(stderr, "fetch is off") {"; cmd/engram/client_fetch_test.go:72 — "if !strings.Contains(err.Error(), "--question") \|\| svc.writeCalls["FetchSource"] != 0 {"; cmd/engram/client_fetch_test.go:81 — "if !strings.Contains(err.Error(), "field=url hint=enum") {"; cmd/engram/client_fetch_test.go:93 — "if string(doc["origin"]) != `"external"` \|\| string(doc["receipt"]) != `"v1.abc"` \|\| doc["source"] == nil {" |  | 6 |
| Every new verb is catalogued with its blast radius | MET | internal/surfaces/toolclass.go:134 — "Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: true},"; cmd/engram/catalog.go:116 — "OpenWorld:   class.OpenWorld,"; cmd/engram/catalog_test.go:855 — "if !b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| !b.OpenWorld {"; internal/surfaces/toolclass_test.go:115 — "if want := op.MCPTool == "fetch_source"; op.Class.OpenWorld != want {"; cmd/engram/catalog_test.go:489 — "c.BlastRadius.OpenWorld != want.OpenWorld {"; cmd/engram/golden_test.go:329 — "if got1 != string(want) {" |  | 6 |
| Only an https URL on the egress allowlist is requested | MET | internal/egress/target.go:72 — "if u.Scheme() != "https" {"; internal/server/fetch.go:212 — "if err := d.fetch.allow.Check(t); err != nil {"; internal/egress/egress.go:147 — "req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)"; internal/egress/target_test.go:63 — "if strings.Contains(err.Error(), "secret") {"; internal/server/fetch_test.go:202 — "if r.prov.calls.Load() != 0 {" |  | 6 |
| The allowlist compares canonical hosts | MET | internal/egress/target.go:56 — "var profile = canonicalizer.WhatWg().Then(canonicalizer.RemoveFragment, canonicalizer.RewriteHostname(trimDot))"; internal/egress/target.go:163 — "if _, ok := a.hosts[t.Host]; !ok {"; internal/egress/target_test.go:69 — "tg, err := check(mustAllow(t, "pkg.go.dev"), "https://PKG.go.dev./net/http#Client")" |  | 6 |
| Bad allowlist entries stop the server start | MET | internal/config/fetch.go:61 — "errs = append(errs, fmt.Errorf("ENGRAM_EGRESS_ALLOWED_HOSTS: %w", err))"; internal/egress/target.go:117 — "return Allowlist{}, fmt.Errorf("entry %q: %w", entry, err)"; internal/server/tools.go:251 — "if err := cfg.Validate(); err != nil {"; internal/config/fetch_test.go:59 — "wantRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS", bad)" |  | 6 |
| Each redirect hop passes the same checks | MET | internal/egress/egress.go:127 — "if len(via) > MaxRedirects {"; internal/egress/egress.go:130 — "t, err := Shape(req.URL.String(), c.ports)"; internal/egress/egress_test.go:135 — "if sent != 4 \|\| r.hits[4].Load() != 0 {"; internal/egress/egress_test.go:102 — "if classOf(err) != ClassRedirectBlocked \|\| !strings.Contains(failureOf(t, err).cause.Error(), "allowlist") {" |  | 6 |
| Special-purpose addresses are refused at dial time | MET | internal/egress/egress.go:216 — "if _, ok := errors.AsType[*safeurl.AllowedIPError](err); ok {"; github.com/doyensec/safeurl@v0.2.6:client.go:85 — "if isIPBlocked(ip, wc.config.BlockedIPs, wc.config.BlockedIPsCIDR) {"; internal/egress/egress_test.go:258 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassBlockedAddress \|\| f.Status != 0 {" |  | 6 |
| Each response is bounded in time and size | MET | internal/egress/egress.go:166 — "body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))"; internal/egress/egress.go:209 — "if ne, ok := errors.AsType[net.Error](err); (ok && ne.Timeout()) \|\| errors.Is(err, context.DeadlineExceeded) {"; internal/egress/egress_test.go:162 — "if classOf(err) != ClassTooLarge \|\| resp.Body != nil {"; internal/egress/egress_test.go:172 — "if err != nil \|\| len(resp.Body) != 1024 {" |  | 6 |
| A request carries no credentials | MET | internal/server/fetch.go:146 — "client := egress.New(allow, timeout, int64(maxBytes), fetchUserAgent, opts)"; internal/egress/egress.go:151 — "req.Header.Set("User-Agent", c.userAgent)"; internal/server/fetch_wiring_test.go:68 — "if h.Get("User-Agent") != "engram-fetch" \|\| h.Get("Cookie") != "" \|\| h.Get("Authorization") != "" {" |  | 6 |
| A failed request names one failure class | MET | internal/egress/egress.go:164 — "return Response{}, &Failure{Class: ClassHTTPError, Status: resp.StatusCode, FinalURL: resp.Request.URL.String()}"; internal/egress/egress.go:212 — "return &Failure{Class: ClassNetwork, cause: err}"; internal/egress/egress_test.go:230 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassHTTPError \|\| f.Status != 404 {"; internal/egress/egress_test.go:238 — "if classOf(err) != ClassNetwork {" |  | 6 |
| The main text and its hash | PARTIAL | internal/egress/content.go:62 — "c.Hash = hashOf([]byte(c.Text))"; internal/egress/content.go:84 — "return strings.Join(strings.Fields(b.String()), " ")"; internal/egress/content_test.go:40 — "if a.Media != MediaHTML \|\| a.Text == "" \|\| a.Hash != b.Hash {"; internal/egress/content_test.go:50 — "if c.Media != MediaPDF \|\| c.Text != "" \|\| c.Hash != hashOf(body) {" | The code produces both scenarios, and the white space scenario is proved by TestEgressContent and TestPropertyContentHash. The only test of 'A PDF answer' takes its expected hash from the production helper hashOf, so no test pins the SHA-256 that the requirement names (ver-1). | 6 |
| The fetch is off until the operator turns it on | MET | internal/config/registry.go:146 — "{Key: "fetch.provider", Env: "ENGRAM_FETCH_PROVIDER"},"; internal/server/fetch.go:112 — "if cfg.Fetch.Provider == "" {"; internal/server/fetch.go:208 — "if !d.fetchEnabled(ctx, c) {"; internal/server/fetch_test.go:154 — "if err != nil \|\| res.Enabled \|\| res.Answer != "" \|\| res.Source != nil \|\| res.Receipt != "" {"; internal/server/fetch_test.go:166 — "if f, h := argHint(t, err); f != "url" \|\| h != HintRequired {"; internal/server/connectfetch_test.go:53 — "if err != nil \|\| resp.GetEnabled() \|\| resp.GetAnswer() != "" \|\| resp.GetSource() != nil {" |  | 6 |
| A bad fetch configuration stops the server start | MET | internal/config/fetch.go:83 — "return []error{fmt.Errorf("ENGRAM_FETCH_PROVIDER %q: must be empty (off) or %q", c.Fetch.Provider, FetchProviderBuiltin)"; internal/config/fetch.go:87 — "errs = append(errs, errors.New("ENGRAM_FETCH_PROVIDER=builtin requires ENGRAM_SUMMARY_MODEL to be set"))"; internal/config/fetch.go:90 — "errs = append(errs, errors.New("ENGRAM_FETCH_PROVIDER=builtin requires ENGRAM_EGRESS_ALLOWED_HOSTS to be set"))"; internal/config/validate.go:455 — "errs = append(errs, c.validateFetch()...)"; internal/config/fetch_test.go:99 — "wantRefused(t, c, "ENGRAM_FETCH_PROVIDER", "firecrawl")"; internal/config/fetch_test.go:114 — "wantRefused(t, c, "ENGRAM_FETCH_MAX_ANSWER_CHARS")" |  | 6 |
| A fetch call takes a URL and a question | MET | internal/egress/target.go:65 — "case len(raw) > MaxURLBytes:"; internal/server/fetch.go:194 — "if len(a.Question) > maxFetchQuestionBytes {"; internal/server/fetch_test.go:193 — "{"A URL over the bound", urlOfBytes(2049), "q", "url", HintTooLong},"; internal/server/fetch_test.go:202 — "if r.prov.calls.Load() != 0 {"; internal/server/fetch_test.go:208 — "if res := r.call(t, urlOfBytes(2048), "q"); !res.Enabled \|\| res.Failure != "" {" |  | 6 |
| A fetch returns a reduced answer and the source facts | PARTIAL | internal/server/fetch.go:245 — "res.Source.ContentHash = page.Hash"; internal/summarize/reduce.go:72 — "if r := []rune(s); len(r) > c.maxChars {"; internal/server/fetch_test.go:246 — "if utf8.RuneCountInString(res.Answer) != 100 \|\| !utf8.ValidString(res.Answer) {"; internal/server/fetch_test.go:238 — "r := newFetchRig(t, htmlPage("text"), strings.Repeat("a", 300), 100, 60000)" | The code produces each THEN: runFetch copies the source facts and Reduce cuts the answer to runes. But the tests of 'A long model answer' and its multi-byte case pass the bound to summarize.New and never set ENGRAM_FETCH_MAX_ANSWER_CHARS, so the key-to-reducer wiring is untested (ver-1). The test of 'A documentation page answers the question' uses a scripted provider where the GIVEN names the built-in one, and no test runs the field mapping of fetch.Builtin (ver-2). | 6 |
| The reduction treats the page as data | MET | internal/summarize/reduce.go:59 — "for i := 0; strings.Contains(text, token); i++ {"; internal/summarize/reduce.go:22 — "Answer the question from the fenced page text only. If the text holds no answer, say so in one sentence."; internal/server/fetch.go:251 — "if utf8.RuneCountInString(text) > d.fetch.inputChars {"; internal/summarize/reduce_test.go:71 — "if open != closing \|\| text != page \|\| strings.Contains(page, open) {"; internal/server/fetch_test.go:271 — "if !res.Truncated \|\| !strings.Contains(r.model.last(), ">\\n"+page[:1000]+"\\n</") {" |  | 6 |
| The answer is marked as external content | MET | internal/server/fetch.go:261 — "res.Answer, res.Origin, res.Notice = answer, fetchOriginExternal, fetchNotice"; internal/server/connectapi.go:504 — "Enabled: r.Enabled, Answer: r.Answer, Origin: r.Origin, Notice: r.Notice,"; internal/server/fetch_test.go:233 — "if out["origin"] != "external" \|\| out["notice"] != fetchNotice \|\| out["answer"] != "the answer" {"; internal/server/connectfetch_test.go:60 — "if err != nil \|\| resp.GetOrigin() != "external" \|\| resp.GetNotice() != fetchNotice \|\| resp.GetAnswer() != "Client.Timeou" |  | 6 |
| A failed fetch names its failure and gives no answer | MET | internal/server/fetch.go:236 — "res.Failure = string(class)"; internal/server/fetch.go:248 — "res.Failure = fetchNoText"; internal/server/fetch.go:258 — "res.Failure = fetchReduceFailed"; internal/server/fetch_test.go:345 — "if res.Failure != "http_error" \|\| res.Source.Status != 404 \|\| res.Answer != "" \|\| r.model.calls() != 0 {"; internal/server/fetch_test.go:370 — "if res.Failure != "reduce_failed" \|\| res.Answer != "" \|\| res.Origin != "" \|\| res.Source.ContentHash != "4f2c" \|\| res.Rec"; internal/egress/egress_test.go:258 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassBlockedAddress \|\| f.Status != 0 {" |  | 6 |
| A fetch returns a receipt that the server signed | MET | internal/server/fetch.go:237 — "if class != egress.ClassHTTPError {"; internal/server/signedtoken.go:59 — "raw, err := base64.RawURLEncoding.Strict().DecodeString(token)"; internal/server/signedtoken.go:64 — "if !hmac.Equal(tag, s.tag(payload)) {"; internal/server/fetch_test.go:295 — "if !ok \|\| got != want {"; internal/server/fetch_test.go:352 — "if !ok \|\| got.Status != 404 \|\| got.ContentHash != "" \|\| got.Owner != "alice" {"; internal/server/fetch_test.go:389 — "if res.Failure != "too_large" \|\| res.Source.Status != 200 \|\| res.Source.ContentHash != "" \|\| res.Receipt != "" {"; internal/server/fetchreceipt_test.go:106 — "if _, ok := s.verifyReceipt(changed); ok {" |  | 6 |
| A fetch writes no record | MET | internal/server/fetch.go:201 — "// It writes nothing to the store (design D12)."; internal/server/fetch_property_test.go:85 — "st: struct{ memStore }{}, summaryQueue: sq, usageQueue: uq, receipts: testReceiptSigner(t),"; internal/server/fetch_property_test.go:112 — "if len(sq.ch) != 0 \|\| len(uq.ch) != 0 {" |  | 6 |
| Each fetch writes one audit line | MET | internal/server/fetch.go:282 — "slog.InfoContext(ctx, "fetch", "owner", c.Subj.Owner(), "host", t.Host, "outcome", outcome,"; internal/server/fetch.go:281 — "telemetry.RecordFetch(ctx, outcome)"; internal/server/fetch_test.go:422 — "if l["owner"] != "alice" \|\| l["host"] != "pkg.go.dev" \|\| l["outcome"] != "ok" \|\| l["status"] != float64(200) \|\|"; internal/server/fetch_test.go:426 — "for _, secret := range []string{"question marker", "answer marker", "page text marker", res.Receipt} {" |  | 6 |
| The Connect fetch is a CSRF-gated call | MET | internal/server/connectcsrf.go:48 — "engramv1connect.EngramServiceFetchSourceProcedure: true,"; internal/server/connectfetch_test.go:78 — "if connect.CodeOf(err) != connect.CodePermissionDenied \|\| r.prov.calls.Load() != 0 \|\| r.model.calls() != 0 {"; internal/server/connectfetch_test.go:85 — "if err != nil \|\| resp.GetAnswer() != "answer" {" |  | 6 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A fetch with an answer | cmd/engram/client_fetch_test.go: TestClientFetch/A fetch with an answer | covered | pass | 6 |
| A server with the fetch off | cmd/engram/client_fetch_test.go: TestClientFetch/A server with the fetch off | covered | pass | 6 |
| No question | cmd/engram/client_fetch_test.go: TestClientFetch/No question | covered | pass | 6 |
| A host that is not on the allowlist | cmd/engram/client_fetch_test.go: TestClientFetch/A host that is not on the allowlist | covered | pass | 6 |
| JSON output | cmd/engram/client_fetch_test.go: TestClientFetch/JSON output | covered | pass | 6 |
| Read verb row | cmd/engram/golden_test.go: TestCatalogGolden (testdata/catalog.golden related entry), with cmd/engram/catalog_test.go: TestCatalogBlastRadiusMatchesToolClasses | covered | not-run | 6 |
| Delete row | cmd/engram/golden_test.go: TestCatalogGolden (testdata/catalog.golden delete entry with the apply flag), with cmd/engram/catalog_test.go: TestCatalogBlastRadiusMatchesToolClasses | covered | not-run | 6 |
| Fetch row | cmd/engram/catalog_test.go: TestCatalogFetchRow/Fetch row | covered | pass | 6 |
| An allowlisted https URL is requested | internal/egress/target_test.go: TestEgressTarget/An allowlisted https URL is requested; internal/egress/egress_test.go: TestEgressBounds/A body at the bound | covered | pass | 6 |
| A host that is not on the allowlist | internal/egress/target_test.go: TestEgressTarget/A host that is not on the allowlist; internal/server/fetch_test.go: TestFetchSourceArgs/a host that is not on the allowlist | covered | pass | 6 |
| A plain http URL | internal/egress/target_test.go: TestEgressTarget/A plain http URL; internal/server/fetch_test.go: TestFetchSourceArgs/plain http | covered | pass | 6 |
| A URL with user information | internal/egress/target_test.go: TestEgressTarget/A URL with user information | covered | pass | 6 |
| A port other than 443 | internal/egress/target_test.go: TestEgressTarget/A port other than 443 | covered | pass | 6 |
| A URL that does not parse | internal/egress/target_test.go: TestEgressTarget/A URL that does not parse | covered | pass | 6 |
| Case and a trailing dot | internal/egress/target_test.go: TestEgressTarget/Case and a trailing dot | covered | pass | 6 |
| A subdomain is a different host | internal/egress/target_test.go: TestEgressTarget/A subdomain is a different host | covered | pass | 6 |
| A wildcard entry | internal/config/fetch_test.go: TestEgressSettings/A wildcard entry | covered | pass | 6 |
| An entry that is not canonical | internal/config/fetch_test.go: TestEgressSettings/An entry that is not canonical | covered | pass | 6 |
| An IP literal entry | internal/config/fetch_test.go: TestEgressSettings/An IP literal entry | covered | pass | 6 |
| A redirect to an allowlisted host | internal/egress/egress_test.go: TestEgressRedirects/A redirect to an allowlisted host | covered | pass | 6 |
| A redirect to a host that is not on the allowlist | internal/egress/egress_test.go: TestEgressRedirects/A redirect to a host that is not on the allowlist | covered | pass | 6 |
| A redirect to plain http | internal/egress/egress_test.go: TestEgressRedirects/A redirect to plain http | covered | pass | 6 |
| Four redirect hops | internal/egress/egress_test.go: TestEgressRedirects/Four redirect hops | covered | pass | 6 |
| An allowlisted host resolves to loopback | internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to loopback | covered | pass | 6 |
| An allowlisted host resolves to the cloud metadata address | internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to the cloud metadata address | covered | pass | 6 |
| A slow answer | internal/egress/egress_test.go: TestEgressBounds/A slow answer | covered | pass | 6 |
| A body over the bound | internal/egress/egress_test.go: TestEgressBounds/A body over the bound | covered | pass | 6 |
| A body at the bound | internal/egress/egress_test.go: TestEgressBounds/A body at the bound | covered | pass | 6 |
| The headers of a request | internal/server/fetch_wiring_test.go: TestFetchWiring/The headers of a request; internal/egress/egress_test.go: TestEgressHeaders/The headers of a request | covered | pass | 6 |
| A 404 answer | internal/egress/egress_test.go: TestEgressFailureClass/A 404 answer | covered | pass | 6 |
| A refused connection | internal/egress/egress_test.go: TestEgressFailureClass/A refused connection | covered | pass | 6 |
| The hash ignores white space layout | internal/egress/content_test.go: TestEgressContent/The hash ignores white space layout; TestPropertyContentHash | covered | pass | 6 |
| A PDF answer | internal/egress/content_test.go: TestEgressContent/A PDF answer | partial | pass | 6 |
| A fetch call on a server with the default configuration | internal/server/fetch_test.go: TestFetchDisabled/A fetch call on a server with the default configuration | covered | pass | 6 |
| The Connect lane on a server with the default configuration | internal/server/connectfetch_test.go: TestFetchSourceConnect/The Connect lane on a server with the default configuration | covered | pass | 6 |
| A host that the empty default allowlist does not hold | internal/server/fetch_test.go: TestFetchDisabled/A host that the empty default allowlist does not hold | covered | pass | 6 |
| A rejected input on a server with the default configuration | internal/server/fetch_test.go: TestFetchDisabled/A rejected input on a server with the default configuration | covered | pass | 6 |
| An unknown provider | internal/config/fetch_test.go: TestFetchSettings/An unknown provider | covered | pass | 6 |
| The built-in provider with no summary model | internal/config/fetch_test.go: TestFetchSettings/The built-in provider with no summary model | covered | pass | 6 |
| The built-in provider with no allowlist | internal/config/fetch_test.go: TestFetchSettings/The built-in provider with no allowlist | covered | pass | 6 |
| A bound out of its range | internal/config/fetch_test.go: TestFetchSettings/A bound out of its range | covered | pass | 6 |
| No question | internal/server/fetch_test.go: TestFetchSourceArgs/No question | covered | pass | 6 |
| A blank question | internal/server/fetch_test.go: TestFetchSourceArgs/A blank question | covered | pass | 6 |
| A question over the bound | internal/server/fetch_test.go: TestFetchSourceArgs/A question over the bound | covered | pass | 6 |
| An empty URL | internal/server/fetch_test.go: TestFetchSourceArgs/An empty URL | covered | pass | 6 |
| A URL over the bound | internal/server/fetch_test.go: TestFetchSourceArgs/A URL over the bound | covered | pass | 6 |
| A documentation page answers the question | internal/server/fetch_test.go: TestFetchSource/A documentation page answers the question | partial | pass | 6 |
| A long model answer | internal/server/fetch_test.go: TestFetchSource/A long model answer | partial | pass | 6 |
| A long model answer of multi-byte characters | internal/server/fetch_test.go: TestFetchSource/A long model answer of multi-byte characters | partial | pass | 6 |
| A page that holds a fence close and an instruction | internal/summarize/reduce_test.go: TestReduceFence/A page that holds a fence close and an instruction | covered | pass | 6 |
| A page over the input bound | internal/server/fetch_test.go: TestFetchSource/A page over the input bound | covered | pass | 6 |
| The external mark on the MCP lane | internal/server/fetch_test.go: TestFetchSource/The external mark on the MCP lane | covered | pass | 6 |
| The external mark on the Connect lane | internal/server/connectfetch_test.go: TestFetchSourceConnect/The external mark on the Connect lane | covered | pass | 6 |
| A page that answers 404 | internal/server/fetch_test.go: TestFetchSourceFailures/A page that answers 404 | covered | pass | 6 |
| A PDF answer | internal/server/fetch_test.go: TestFetchSourceFailures/A PDF answer | covered | pass | 6 |
| The summary model is down | internal/server/fetch_test.go: TestFetchSourceFailures/The summary model is down | covered | pass | 6 |
| A blocked address | internal/server/fetch_test.go: TestFetchSourceFailures/A blocked address | covered | pass | 6 |
| A receipt for a successful fetch | internal/server/fetch_test.go: TestFetchSource/A receipt for a successful fetch | covered | pass | 6 |
| A receipt that a client changed | internal/server/fetchreceipt_test.go: TestFetchReceipt/A receipt that a client changed | covered | pass | 6 |
| A failure with no answer from the source | internal/server/fetch_test.go: TestFetchSourceFailures/A failure with no answer from the source | covered | pass | 6 |
| A body over the bound | internal/server/fetch_test.go: TestFetchSourceFailures/A body over the bound | covered | pass | 6 |
| A receipt for a 404 answer | internal/server/fetch_test.go: TestFetchSourceFailures/A receipt for a 404 answer | covered | pass | 6 |
| A store after a series of fetch calls | internal/server/fetch_property_test.go: TestPropertyFetchWritesNothing | covered | pass | 6 |
| The audit line of a successful fetch | internal/server/fetch_test.go: TestFetchAudit/The audit line of a successful fetch | covered | pass | 6 |
| A cookie caller with no CSRF token | internal/server/connectfetch_test.go: TestFetchSourceConnect/A cookie caller with no CSRF token | covered | pass | 6 |

### Not run

- Read verb row: no verification run names with cmd/engram/catalog_test.go: TestCatalogBlastRadiusMatchesToolClasses
- Delete row: no verification run names with cmd/engram/catalog_test.go: TestCatalogBlastRadiusMatchesToolClasses

## Verification runs

- exit 0: `go mod tidy && go build ./...`
- exit 0: `go test -v ./internal/config -run 'TestEgressSettings|TestFetchSettings'`
- exit 0: `task chart:validate && helm template charts/engram --set memory.fetch.provider=builtin --set 'memory.egress.allowedHosts={pkg.go.dev,go.dev}' | rg 'ENGRAM_FETCH_PROVIDER|ENGRAM_EGRESS_ALLOWED_HOSTS' -A1`
- exit 0: `task lint:markdown`
- exit 0: `go test -v ./internal/egress -run TestEgressTarget`
- exit 0: `go test ./internal/egress -run '^$' -fuzz FuzzEgressTarget -fuzztime 60s`
- exit 0: `go test -v ./internal/egress -run 'TestEgressRedirects|TestEgressBounds|TestEgressHeaders|TestEgressFailureClass'`
- exit 0: `go test -v ./internal/egress -run TestEgressBlockedAddress`
- exit 0: `go test -v ./internal/egress -run 'TestEgressContent|TestPropertyContentHash'`
- exit 0: `go build ./... && go vet ./internal/fetch`
- exit 0: `go test -v ./internal/summarize -run 'TestReduceFence|TestPropertyReduceFence'`
- exit 0: `go test -v ./internal/server -run 'TestFetchReceipt|TestPropertyReceiptTamper|Consent'`
- exit 0: `go build ./... && go test ./internal/surfaces ./internal/server -run 'TestToolAnnotations|OpenWorld'`
- exit 0: `go test -v ./internal/server -run 'TestFetchDisabled|TestFetchSourceArgs|TestFetchSource$|TestFetchSourceFailures|TestFetchAudit'`
- exit 0: `go test ./internal/server -run '^$' -fuzz FuzzFetchSourceArgs -fuzztime 60s`
- exit 0: `go test -v ./internal/server -run TestPropertyFetchWritesNothing`
- exit 0: `task lint:markdown && go test ./internal/server -run TestErrorsDocHintCodesMatchArgErrorConstants`
- exit 0: `task proto:lint && task proto:gen && go build ./... && git diff --exit-code gen ui/src/lib/gen`
- exit 0: `go test -v ./internal/server -run TestFetchSourceConnect`
- exit 0: `task ui:build && test -z "$(git status --porcelain ui/ | rg -v 'ui/src/lib/gen/')"`
- exit 0: `go test -v ./cmd/engram -run TestClientFetch`
- exit 0: `task surfaces:gen && go test -v ./cmd/engram -run TestCatalogFetchRow && git diff --exit-code cmd/engram/testdata`
- exit 0: `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`
- exit 0: `gh issue view 1106 -R seanb4t/engram --comments`
- exit 0: `gh issue list -R seanb4t/engram --search 'fetch in:title' --state open`
- exit 0: `gh issue view 1094 -R seanb4t/engram --comments`
- exit 0: `task && task chart:validate && task ui:build`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^A_fetch_with_an_answer$' # TestClientFetch/A fetch with an answer`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^A_server_with_the_fetch_off$' # TestClientFetch/A server with the fetch off`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^No_question$' # TestClientFetch/No question`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^A_host_that_is_not_on_the_allowlist$' # TestClientFetch/A host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^JSON_output$' # TestClientFetch/JSON output`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogGolden$' # TestCatalogGolden`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogFetchRow$/^Fetch_row$' # TestCatalogFetchRow/Fetch row`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^An_allowlisted_https_URL_is_requested$' # TestEgressTarget/An allowlisted https URL is requested`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_host_that_is_not_on_the_allowlist$' # TestEgressTarget/A host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^a_host_that_is_not_on_the_allowlist$' # TestFetchSourceArgs/a host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_plain_http_URL$' # TestEgressTarget/A plain http URL`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^plain_http$' # TestFetchSourceArgs/plain http`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_URL_with_user_information$' # TestEgressTarget/A URL with user information`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_port_other_than_443$' # TestEgressTarget/A port other than 443`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_URL_that_does_not_parse$' # TestEgressTarget/A URL that does not parse`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^Case_and_a_trailing_dot$' # TestEgressTarget/Case and a trailing dot`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_subdomain_is_a_different_host$' # TestEgressTarget/A subdomain is a different host`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestEgressSettings$/^A_wildcard_entry$' # TestEgressSettings/A wildcard entry`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestEgressSettings$/^An_entry_that_is_not_canonical$' # TestEgressSettings/An entry that is not canonical`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestEgressSettings$/^An_IP_literal_entry$' # TestEgressSettings/An IP literal entry`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^A_redirect_to_an_allowlisted_host$' # TestEgressRedirects/A redirect to an allowlisted host`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^A_redirect_to_a_host_that_is_not_on_the_allowlist$' # TestEgressRedirects/A redirect to a host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^A_redirect_to_plain_http$' # TestEgressRedirects/A redirect to plain http`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^Four_redirect_hops$' # TestEgressRedirects/Four redirect hops`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBlockedAddress$/^An_allowlisted_host_resolves_to_loopback$' # TestEgressBlockedAddress/An allowlisted host resolves to loopback`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBlockedAddress$/^An_allowlisted_host_resolves_to_the_cloud_metadata_address$' # TestEgressBlockedAddress/An allowlisted host resolves to the cloud metadata address`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBounds$/^A_slow_answer$' # TestEgressBounds/A slow answer`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBounds$/^A_body_over_the_bound$' # TestEgressBounds/A body over the bound`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBounds$/^A_body_at_the_bound$' # TestEgressBounds/A body at the bound`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressHeaders$/^The_headers_of_a_request$' # TestEgressHeaders/The headers of a request`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressFailureClass$/^A_404_answer$' # TestEgressFailureClass/A 404 answer`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressFailureClass$/^A_refused_connection$' # TestEgressFailureClass/A refused connection`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressContent$/^The_hash_ignores_white_space_layout$' # TestEgressContent/The hash ignores white space layout`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressContent$/^A_PDF_answer$' # TestEgressContent/A PDF answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchDisabled$/^A_fetch_call_on_a_server_with_the_default_configuration$' # TestFetchDisabled/A fetch call on a server with the default configuration`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceConnect$/^The_Connect_lane_on_a_server_with_the_default_configuration$' # TestFetchSourceConnect/The Connect lane on a server with the default configuration`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchDisabled$/^A_host_that_the_empty_default_allowlist_does_not_hold$' # TestFetchDisabled/A host that the empty default allowlist does not hold`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchDisabled$/^A_rejected_input_on_a_server_with_the_default_configuration$' # TestFetchDisabled/A rejected input on a server with the default configuration`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^An_unknown_provider$' # TestFetchSettings/An unknown provider`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^The_built\-in_provider_with_no_summary_model$' # TestFetchSettings/The built-in provider with no summary model`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^The_built\-in_provider_with_no_allowlist$' # TestFetchSettings/The built-in provider with no allowlist`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^A_bound_out_of_its_range$' # TestFetchSettings/A bound out of its range`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^No_question$' # TestFetchSourceArgs/No question`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^A_blank_question$' # TestFetchSourceArgs/A blank question`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^A_question_over_the_bound$' # TestFetchSourceArgs/A question over the bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^An_empty_URL$' # TestFetchSourceArgs/An empty URL`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^A_URL_over_the_bound$' # TestFetchSourceArgs/A URL over the bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_documentation_page_answers_the_question$' # TestFetchSource/A documentation page answers the question`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_long_model_answer$' # TestFetchSource/A long model answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_long_model_answer_of_multi\-byte_characters$' # TestFetchSource/A long model answer of multi-byte characters`
- exit 0: `go test -count=1 -v ./internal/summarize -run '^TestReduceFence$/^A_page_that_holds_a_fence_close_and_an_instruction$' # TestReduceFence/A page that holds a fence close and an instruction`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_page_over_the_input_bound$' # TestFetchSource/A page over the input bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^The_external_mark_on_the_MCP_lane$' # TestFetchSource/The external mark on the MCP lane`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceConnect$/^The_external_mark_on_the_Connect_lane$' # TestFetchSourceConnect/The external mark on the Connect lane`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_page_that_answers_404$' # TestFetchSourceFailures/A page that answers 404`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_PDF_answer$' # TestFetchSourceFailures/A PDF answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^The_summary_model_is_down$' # TestFetchSourceFailures/The summary model is down`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_blocked_address$' # TestFetchSourceFailures/A blocked address`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_receipt_for_a_successful_fetch$' # TestFetchSource/A receipt for a successful fetch`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchReceipt$/^A_receipt_that_a_client_changed$' # TestFetchReceipt/A receipt that a client changed`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_failure_with_no_answer_from_the_source$' # TestFetchSourceFailures/A failure with no answer from the source`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_body_over_the_bound$' # TestFetchSourceFailures/A body over the bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_receipt_for_a_404_answer$' # TestFetchSourceFailures/A receipt for a 404 answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestPropertyFetchWritesNothing$' # TestPropertyFetchWritesNothing`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchAudit$/^The_audit_line_of_a_successful_fetch$' # TestFetchAudit/The audit line of a successful fetch`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceConnect$/^A_cookie_caller_with_no_CSRF_token$' # TestFetchSourceConnect/A cookie caller with no CSRF token`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchWiring$/^The_headers_of_a_request$' # internal/server/fetch_wiring_test.go: TestFetchWiring/The headers of a request`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^a_URL_of_exactly_2048_bytes$' # TestFetchSourceArgs/a URL of exactly 2048 bytes`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressValidators$' # internal/egress/egress_test.go: TestEgressValidators`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestFetchTimeout$' # cmd/engram/client_fetch_test.go: TestFetchTimeout`

## Dropped

None.

## Lens notes

- verify: The catalog entry of fetch lists the timeout flag with default 30s (cmd/engram/testdata/catalog.golden line 167), while fetchTimeout in cmd/engram/client_fetch.go makes the effective default 90s when neither --timeout nor ENGRAM_TIMEOUT is set. No scenario of this batch names the flag default, so this is a remark only.
- verify: The stderr clauses of 'No question' and 'A host that is not on the allowlist' are asserted on the returned error, which Execute in cmd/engram/root.go prints to stderr as 'Error: <err>'; this is the established pattern of assertEnvelopePassthrough in cmd/engram/client_reads_test.go.
- verify: Task 2.4 asks for a resolver stub that maps an allowlisted host to 127.0.0.1 and 169.254.169.254. TestEgressBlockedAddress uses IP-literal hosts through TestAllowlist instead. The refusal still comes from the safeurl dial Control hook (Shape and the allowlist accept the literal), so the scenarios hold. Only the DNS path is not exercised.
- verify: egress.Client sets a zero http.Transport with no Proxy, so a proxy environment variable cannot route a request around the dial-time address guard.
- verify: D16 says TestFetchDisabled runs with a counting provider and model. It runs with the nil fetcher that the default configuration builds, so any use of a provider or the model would panic and fail the test. No consequence while the switch is the provider key alone, but the test will not catch a #1108 flag that turns the switch off while d.fetch is set.
- verify: The reduce_failed path logs a separate slog.Warn line with the reducer error. That error can hold up to maxErrorBodyBytes of the gateway's error body. No scenario covers a gateway whose error body echoes the request, and I7 binds only the audit line.
- verify: TestPropertyFetchWritesNothing draws one call per rapid run with a fresh deps, not a sequence on one deps. The handler keeps no state between calls, so this is no gap at head.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | beyond-scope | unmet-requirement | ["artifact",[".openspec.yaml","goal"],"A tool looks up a stored research note first. On a miss it fetches the page through a fetch provider"] | deferred | ticket: https://github.com/seanb4t/engram/issues/1113; reason: Owner split of 2026-12-01 (clarify Q1): lookup first waits for the URL lookup of #1093; it moves to the Part B follow-up issue. |  | operator override |  | The goal asks for a lookup of a stored research note before the fetch, and no requirement or decision of this change produces it. |
| R-2 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"One read point for the on-or-off decision, so that a feature flag (#1108) can replace the configuration key with a small change."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.72 | The What Changes item of one read point for the switch has no requirement; only D13 states it. |
| R-3 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A fetch call on a server with the default configuration"],"the result has `enabled=false` and no `answer`"] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | On the default configuration the allowlist is empty, and D8 runs input rejections before the switch, so every URL fails with hint=enum and enabled=false never shows. |
| R-4 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A rejected input on a server with the default configuration"],"the call fails with `field=url hint=required`"] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.79 | An absent url must fail with hint=required, but no decision creates that check: D4 turns an empty URL into a parse failure with hint=format. |
| R-5 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["design.md","D3: The guard is `github.com/doyensec/safeurl`"],"It maps to `AllowedIPsCIDR`, `AllowedPorts` and `TlsConfig`."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.66 | The egress.Options seam of D3 feeds only safeurl, while the D4 target check refuses every port other than 443 before the request. An httptest.NewTLSServer listens on a random loopback port, so the seam tests of task 2.3 (redirects, bounds, headers, failure class) stop at the target check with hint=format and never reach the server. No seam maps go.dev or pkg.go.dev to loopback either: safeurl has no resolver field, and Transport.DialContext is overridden. |
| R-6 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A page over the input bound"],"**THEN** the model request holds the first 1000 characters and the result has `truncated=true`"] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.70 | The scenario 'A page over the input bound' has no proving step. Task 3.2 covers its requirement with TestReduceFence on the fence scenario alone, and D7 puts the cut and truncated=true in internal/server/fetch.go, whose tests in task 4.3 do not cover this requirement. |
| R-7 | 1 | 3 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A failure with no answer from the source"],"**THEN** the result carries no receipt"] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.73 | The receipt scenarios are about the fetch result, but their only covering task, 4.1, runs before task 4.2 adds the handler. TestFetchReceipt can then test only issueReceipt and verifyReceipt, so nothing proves that a timeout result carries no receipt or that a successful result carries one. |
| R-8 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D4: The target check and the canonical URL"],"It then removes the fragment and the trailing dot of the host. It keeps the query as sent."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D4 says the canonicalizer profile removes the trailing dot and keeps the query, but no shipped profile does both: WhatWg keeps the dot, Semantic sorts the query. |
| R-9 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I5: The fence token of a reduction never occurs in the page text that it fences."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | I5 names summarize.go as the enforcement point, but the fence token there is only a random 64-bit value with no check against the text. TestPropertyReduceFence draws random page text, which in practice never contains the token, so the property tests only the non-colliding case. It would pass with any token source, including a constant. |
| R-10 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D4: The target check and the canonical URL"],"A wildcard, an IP literal, a port and a scheme fail that test."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D4 says that an entry equal to its own canonical host is valid. That check does not refuse a wildcard or an IP literal: the WHATWG parser of whatwg-url v0.9.1 gives hostname '*.go.dev' for '*.go.dev', '10.0.0.1' for '10.0.0.1' and '[::1]' for '[::1]', each equal to the entry (probe under the handoff directory). So the named enforcement point lets two scenario inputs through. |
| R-11 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D11: The receipt is a signed token"],"The tag is HMAC-SHA256 over the payload bytes."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? blocker 0.93 | I4 needs verifyReceipt to refuse any token that differs by one byte, but D11 signs the payload bytes and names no strict decode. Go's base64.RawURLEncoding ignores the unused low bits of the last character. A probe changed the last character of a 32-byte tag ('0tk' to '0tl'): it decoded to the same bytes, and only Strict() refused it. The HMAC then matches, verifyReceipt accepts a token that issueReceipt never made, and TestPropertyReceiptTamper fails at random. |
| R-12 | 1 | 3 | should-fix | in-change | false-test | ["artifact",["specs/source-fetch/spec.md","Scenario: A store after a series of fetch calls"],"**THEN** the store holds the same record ids with the same payloads and vectors"] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | TestPropertyFetchWritesNothing records only memStore calls. deps also writes through summaryQueue (FillSummary) and usageQueue (IncrementAccess, which changes a payload key), and those hold a concrete *store.Store outside memStore. The handler is a deps method, so a fetch that enqueued either one would change a payload and still pass the property. The THEN asks for the same payloads. |
| R-13 | 1 | 3 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D8: `fetch_source`, its result and its tool class"],"The input rejections run before the switch, so a client sees the same rejection on every server."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | The default configuration has an empty allowlist. D8 runs the input rejections before the switch, and D4 makes an unlisted host a field=url hint=enum rejection. With an empty allowlist, every URL would then get hint=enum on a default server instead of enabled=false, and the CLI scenario for an off server would exit 2. No task tests the switch with an empty allowlist, and a TestFetchDisabled that sets an allowlist passes either way. |
| R-14 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D7: The reduction uses the summary model and a fence"],"`ENGRAM_FETCH_MAX_ANSWER_CHARS` runes."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D7 cuts the answer to a number of runes, and the planned test uses 300 characters against 100. An ASCII answer cannot tell a byte cut from a rune cut. A byte cut of a multi-byte answer gives invalid UTF-8, which a proto3 string field refuses to marshal, so FetchSource would fail. Neither the exact-bound answer nor a multi-byte answer is tested. |
| R-15 | 1 | 3 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D10: Configuration keys"],"integer from `1024` to `16777216`"] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D10 gives range checks to six keys, but tasks 1.2 test only the scenarios, and the one range scenario is ENGRAM_FETCH_MAX_ANSWER_CHARS=0. No test passes either end of ENGRAM_EGRESS_TIMEOUT, ENGRAM_EGRESS_MAX_BYTES, ENGRAM_FETCH_REDUCE_INPUT_CHARS or ENGRAM_FETCH_REDUCE_TIMEOUT, or the upper end of ENGRAM_FETCH_MAX_ANSWER_CHARS. Neither does any test pass the rule that an egress key is checked with the provider empty. |
| R-16 | 1 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D11: The receipt is a signed token"],"`internal/server/fetchreceipt.go` holds `issueReceipt` and `verifyReceipt`."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | The receipt signer re-implements the signed payload+tag token of consentSigner (HMAC tag, base64url, strict decode, CR/LF guard) in a second file instead of sharing it. |
| R-17 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","D8: `fetch_source`, its result and its tool class"],"A flag (#1108) can turn the fetch on at run time, and the MCP tool list is fixed for a session."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D8 rejects tool registration per provider because the MCP tool list is fixed for a session, but go-sdk v1.9.0 adds and removes tools with a list-changed notice. |
| R-18 | 1 | 3 | suggestion | in-change |  | ["artifact",["design.md","Open Questions"],"The exact names `fetch_source`, `FetchSource` and `engram fetch`."] | resolved | resolved in round 3 from fixed 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | The open question on the names fetch_source, FetchSource and engram fetch is already answered by the tasks, which build those names. |
| R-19 | 3 | 4 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"`internal/summarize/summarize.go`, which draws again while the text holds the token."] | resolved | resolved in round 4 from fixed 6fd12df3457d86e8903ec62effc8fc1cac0c4020 | 3 |  | severity? should-fix 0.72 | I5 says summarize.go enforces it, but that file only holds the pageToken field and its default. The loop that draws again while the page text holds the token is in internal/summarize/reduce.go, a file that the design never names. |
| R-20 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/egress/egress_test.go",64] | resolved | resolved in round 4 from fixed b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | The scenario 'The headers of a request' names the fetch tool's User-Agent engram-fetch. TestEgressHeaders never runs the fetch tool: it passes the literal engram-fetch to egress.New itself and asserts it back, so it proves only that egress forwards whatever User-Agent it is given. fetcherFromConfig passes fetchUserAgent to egress.New, and no test fails if that argument changes. |
| R-21 | 3 | 4 | should-fix | in-change | drift | ["artifact",["design.md","D3: The guard is `github.com/doyensec/safeurl`"],"The test seam is an `egress.Options` struct with `TestAllowedCIDRs`, `TestPorts`, `TestRootCAs` and `TestHosts`."] | resolved | resolved in round 4 from fixed 6fd12df3457d86e8903ec62effc8fc1cac0c4020 | 3 |  |  | D3 makes the test seam an egress.Options struct with four fields, including TestHosts. egress.Options at head has only TestAllowedCIDRs, TestPorts and TestRootCAs. The allowlist part of the seam is a separate exported constructor, TestAllowlist, and design.md records no deviation. Issue #1094 is planned against D3 as written. |
| R-22 | 3 | 4 | should-fix | in-change | false-test | ["path","internal/server/fetch_test.go",193] | resolved | resolved in round 4 from fixed b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | The scenario 'A URL over the bound' names a URL of 2049 bytes, but its only test sends 2067 bytes (19-byte prefix plus 2048). A bound anywhere from 2049 to 2066 bytes would pass it, and no test accepts a URL of exactly 2048 bytes. FuzzFetchSourceArgs checks only that an accepted URL is at most 2048 bytes, and its seeds sit at 2059 bytes, so it does not pin the edge either. |
| R-23 | 3 | 4 | should-fix | in-change | drift | ["artifact",["design.md","D16: Test kinds"],"The generator draws a sequence of fetch calls with valid and rejected inputs."] | resolved | resolved in round 4 from fixed b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | D16 says the property draws rejected inputs as well as valid ones, and that the scripted model draws success or failure. TestPropertyFetchWritesNothing draws only valid URLs and non-blank questions, treats any error as a failure, and never sets the model down. The scenario's 'fail the reduction' and 'are rejected' branches never run. No deviation is recorded. |
| R-24 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A request carries no credentials"] | resolved | resolved in round 4 from fixed b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | the requirement 'A request carries no credentials' is PARTIAL: Cookie and Authorization absence hold and are tested. The fetch tool's User-Agent engram-fetch is set by fetcherFromConfig, but TestEgressHeaders supplies that value itself and never runs the fetch tool's wiring, so the scenario's User-Agent clause is untested (ver-1). |
| R-25 | 3 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A fetch call takes a URL and a question"] | resolved | resolved in round 5 from fixed 9ea6e93e24e9dc04f47f0b1696f93ab48092a6f5 | 4 |  |  | the requirement 'A fetch call takes a URL and a question' is PARTIAL: The code applies each bound. But the only test of 'A URL over the bound' sends 2067 bytes, not the 2049 bytes the scenario names, so it does not pin the 2048-byte limit (ver-1). The other four scenarios are covered. |
| R-26 | 4 | 5 | should-fix | in-change | false-test | ["path","internal/server/fetch_test.go",193] | resolved | resolved in round 5 from fixed 9ea6e93e24e9dc04f47f0b1696f93ab48092a6f5 | 4 |  | repeat? R-22 0.74 | The scenario 'A URL over the bound' names a URL of 2049 bytes. The test builds its input as egress.MaxURLBytes + 1, which is the same constant that Shape compares against. It sends 2049 bytes only while that constant is 2048. The 2048-byte accept subtest and the FuzzFetchSourceArgs oracle use the same constant, and no test holds the literal 2048 or 2049. If MaxURLBytes changes, for example to 4096, every test still passes. The requirement's 'at most 2048 bytes' would then break, and the MCP lane would drift from the Connect bound of max_bytes = 2048 in the proto. |
| R-27 | 6 | 6 | blocker | in-change | false-test | ["path","internal/egress/content_test.go",50] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  | severity? should-fix 0.68 | The only test of the scenario 'A PDF answer' computes its expected hash with hashOf, the same helper that Extract uses. No test at head pins the hash as SHA-256 lower-case hex, the algorithm that the requirement and D5 name so that a receipt hash and a #1094 revalidation hash compare. A hashOf that used another digest, or returned a constant, passes every egress and server test. |
| R-28 | 6 | 6 | should-fix | in-change | false-test | ["artifact",["specs/source-fetch/spec.md","Scenario: A long model answer"],"**GIVEN** `ENGRAM_FETCH_MAX_ANSWER_CHARS` is `100`"] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | The scenarios 'A long model answer' and 'A long model answer of multi-byte characters' start from ENGRAM_FETCH_MAX_ANSWER_CHARS=100, but their tests pass 100 straight to summarize.New in the rig. No test sets the key and checks the cut, so the path from the key to the reducer is never run. If buildFetcher passed another bound to summarize.New, such as the summary max chars, every test would still pass. The builder subtest checks only inputChars and the allowlist. |
| R-29 | 6 | 6 | should-fix | in-change | false-test | ["artifact",["specs/source-fetch/spec.md","Scenario: A documentation page answers the question"],"**GIVEN** the built-in provider is on and the source host is allowlisted"] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | The scenario 'A documentation page answers the question' names the built-in provider. Its test uses scriptedProvider, which returns the expected status, ETag, media class and hash itself. No test runs the field mapping of fetch.Builtin. TestFetchWiring calls the built-in provider but asserts only the request headers and the second precision. So if builtin.go dropped or swapped ETag, Media, Hash or Status, or dropped the Failure status copy that the 404 and too_large results depend on, every test would still pass. |
| R-30 | 6 | 6 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Read verb row"] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | covered row 'Read verb row' has no verification run |
| R-31 | 6 | 6 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Delete row"] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | covered row 'Delete row' has no verification run |
| R-32 | 6 | 6 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The main text and its hash"] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | the requirement 'The main text and its hash' is PARTIAL: The code produces both scenarios, and the white space scenario is proved by TestEgressContent and TestPropertyContentHash. The only test of 'A PDF answer' takes its expected hash from the production helper hashOf, so no test pins the SHA-256 that the requirement names (ver-1). |
| R-33 | 6 | 6 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A fetch returns a reduced answer and the source facts"] | fixed | 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | the requirement 'A fetch returns a reduced answer and the source facts' is PARTIAL: The code produces each THEN: runFetch copies the source facts and Reduce cuts the answer to runes. But the tests of 'A long model answer' and its multi-byte case pass the bound to summarize.New and never set ENGRAM_FETCH_MAX_ANSWER_CHARS, so the key-to-reducer wiring is untested (ver-1). The test of 'A documentation page answers the question' uses a scripted provider where the GIVEN names the built-in one, and no test runs the field mapping of fetch.Builtin (ver-2). |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 325ad043204f3c5407f2819a215dccdd178785b6 |
| Dockerfile | d99c09adb2efb398d395f2ef28f7237807c07046 |
| Taskfile.yaml | dd4d3efb35c8f9c2a2d350cfc8059850eb8cb608 |
| charts/engram/templates/_helpers.tpl | 840f69482456e000627b488509095e6c9ae98eab |
| charts/engram/values.yaml | abae2ab78ef5f3f85c0dca399182e5402aa9102c |
| cmd/engram/catalog_test.go | b994909c30d250032258f67f6627c668713d5bfa |
| cmd/engram/client_fetch.go | 2168aa509149582b860f2ee03fa759c8e8da9a02 |
| cmd/engram/client_fetch_test.go | 87be86b4db95b4572f66883e71c3904df7252875 |
| cmd/engram/clienttest_test.go | edfa05ebe8e94aa10a96a91703792114107ce634 |
| cmd/engram/cmdwalk_test.go | 07cf808919e0b2c5bba6bfd25962579f58284fc5 |
| cmd/engram/operator_output_test.go | 56fa1958d6f74cbbab6eec078e69ea032317284a |
| cmd/engram/testdata/catalog.golden | 1e90cb8437173fad6a59aac05d52ac390b7b5014 |
| cmd/engram/testdata/help.golden | 89a3197f0fa15a8fcbd378b1c3cf29b2bca60c94 |
| docs-site/src/content/docs/guides/cli.md | becd2b448ff1f6b83000233a067255874e264235 |
| docs-site/src/content/docs/guides/configure.md | efbd7504837605c5c05e51ef06249ce9c0ef4af3 |
| docs-site/src/content/docs/guides/deploy.md | af017c75f1ad18f0ed18fa2bd618ad20731b5f09 |
| docs-site/src/content/docs/guides/install.md | 9b08bba93468573341d9fd47d5c143857d3a058d |
| docs-site/src/content/docs/reference/tools.md | 26c574efa2645e5c9506d3e09975456f633437ad |
| gen/go/engram/v1/engram.pb.go | 722e047ed1bd59085bef481998916c7a8bf786cf |
| gen/go/engram/v1/engramv1connect/engram.connect.go | 728935f7a3f62c2b3b28761f6d1601a51478ee23 |
| gen/ts/engram/v1/engram_pb.ts | d0f9f389cf3383ac9eab54789c966c9ffa1d94a3 |
| go.mod | 71a0d572cfca975c5bcc2fcc3291ba38cf400b33 |
| go.sum | e26cd0d70ffd21fa47f39ed1c9ec51b97bbf88db |
| internal/config/config.go | dcfff2ad5fc9fe7e889cbebbbe52259002d45adc |
| internal/config/fetch.go | 18e4fcb68cafe4f6d480bfcd7889995d90656c22 |
| internal/config/fetch_test.go | 649db93cd17ce58d7c2f6bf6d853acd450af6215 |
| internal/config/registry.go | 05b2bab75cbedd82d392bab2ea6afc060c4e51cb |
| internal/config/validate.go | 0591fa5cc7a25fddd24a3f9390f1197417efa9e7 |
| internal/e2e/boot_test.go | 190dfef4f68f054a56b2ceacfa43951d8c63aab4 |
| internal/egress/content.go | cfaf4d76273c49b8a8cdc7808949996072879e7c |
| internal/egress/content_test.go | 639ae41b06a8fe6085ab70b4709ed39a74acdd72 |
| internal/egress/egress.go | 14800b5d3bd48c39b50d99634dd62a85dc2cebac |
| internal/egress/egress_test.go | cd26dccc743d6c9ec7d16aa7d569a156f0dfb029 |
| internal/egress/target.go | a94fee90606840944f1db6e773f68d8f3320413a |
| internal/egress/target_test.go | 32fbb3cf93318c1b1ae284967718fb91ad017a53 |
| internal/fetch/builtin.go | 5ab4e6f6eda18c9eb315784a9fd87f2cd23e4bd9 |
| internal/fetch/fetch.go | f7cf6ffa343cff96315d32329c39484e52dcd2a8 |
| internal/server/connectapi.go | 3434052038af7b223577660f2d9c92f530d82f7e |
| internal/server/connectcsrf.go | 7a0076e16ebd3753b96ac8a2e02ce34378440480 |
| internal/server/connectcsrf_test.go | 68ac314e3ef16a533c19e55bcfd71eb2dbb7b9e5 |
| internal/server/connectfetch_test.go | 86f1250e2aabc8e45830a2b66865b9632424f5d5 |
| internal/server/consent.go | 91b1b7e57fcf5073eacdb030df0ada3c09a0c574 |
| internal/server/consent_test.go | da46ef366e089ac25765d9ff77006e09db0f8c48 |
| internal/server/fetch.go | 3c0a95e42b13f73014e9645f85a83ccd6ea32357 |
| internal/server/fetch_property_test.go | ab3013633538bf057e06b0489482d4e18782374d |
| internal/server/fetch_test.go | 336c62b9e2454d3b6f82ee899e5af5369d902791 |
| internal/server/fetch_wiring_test.go | 990d4c6bcdcd9759db91e29516abb42fc92f0352 |
| internal/server/fetchreceipt.go | e551a8a1082948b056f4849a7b58c53d5112c701 |
| internal/server/fetchreceipt_test.go | 844fa1cf556c70e3bd90fb6ed2dff23d82f4786f |
| internal/server/model_derived_test.go | 4283a53ed945844d868d683cd508c5b61a9eefb6 |
| internal/server/registertools_test.go | 74b48ac579c8c1580ae3575af808e1a48c4544dc |
| internal/server/signedtoken.go | 9308e71252505337f5300bd1dd5d95c359dbe7e7 |
| internal/server/toolannotations_test.go | d560aa37399e790214cc78e9cfb91f75616cb9e3 |
| internal/server/tools.go | 9d5e2b70be3c9a01054f07742a25285a14df35e8 |
| internal/skills/data/discovering/SKILL.md | 4e9275beeb6f682f2ae9f5169a3f644a9bbac9bc |
| internal/summarize/reduce.go | 7cfa32df92791d51fbaf3e372ee2629b53a78d6b |
| internal/summarize/reduce_test.go | c54ee796b4d8250dd549b3909cb50cdb2da36338 |
| internal/summarize/summarize.go | 51ff4416bf0ddc24a30a0d1c42e55e8fa9fd92b3 |
| internal/surfaces/toolclass.go | 02b9677c71cc515835fc6c09c1d8bd180f739bfc |
| internal/surfaces/toolclass_test.go | 236bb85674b69a6519850a8a65bc821657ebd675 |
| internal/telemetry/metrics.go | bff25b13fe3a36a38800314a2a6e1593ed8af200 |
| internal/webauth/static/_app/immutable/chunks/1s7XCXfP.js | absent |
| internal/webauth/static/_app/immutable/chunks/9o6UifQi.js | 654cea4b1e97c81474722cc141db59f72ca6777a |
| internal/webauth/static/_app/immutable/chunks/A6WB0Mkq.js | absent |
| internal/webauth/static/_app/immutable/chunks/B1x476ur.js | 4f1d9779046df9ef516dc79a876eddfd8370fa24 |
| internal/webauth/static/_app/immutable/chunks/B1zMKrDi.js | 87e93fbf29a8c752eb3be2c64720fc6304d2931b |
| internal/webauth/static/_app/immutable/chunks/B2r3UQFk.js | absent |
| internal/webauth/static/_app/immutable/chunks/BDJH0yL9.js | 9732f0fc367f5e370495d975447d0f6b2112906e |
| internal/webauth/static/_app/immutable/chunks/BHDrCWiU.js | absent |
| internal/webauth/static/_app/immutable/chunks/BXa3eCfG.js | e78f1eaa87ed2eb5224e1e3d1555d16e0d61e493 |
| internal/webauth/static/_app/immutable/chunks/BaqMLhrR.js | 62c13e9087622876eeaece11a8db70f923e1e09f |
| internal/webauth/static/_app/immutable/chunks/BcCOs6Oc.js | absent |
| internal/webauth/static/_app/immutable/chunks/BnW9ZI-X.js | e778a8c1c8655737b4f755d3a44fe47d77344c27 |
| internal/webauth/static/_app/immutable/chunks/BvXNFMiw.js | a7ca2ccaa6ab1dffef87ad4a6656141a570e7f0a |
| internal/webauth/static/_app/immutable/chunks/C6Si6gQH.js | absent |
| internal/webauth/static/_app/immutable/chunks/C9FPoR6s.js | absent |
| internal/webauth/static/_app/immutable/chunks/COHPh2Cr.js | f9ef9d89e9bb341364364b026355ff2b59cf0bc3 |
| internal/webauth/static/_app/immutable/chunks/CY-Q3Lpi.js | absent |
| internal/webauth/static/_app/immutable/chunks/CZfrpI7p.js | a4453fd9f1df42e0dedeffc88bf62754de092ad9 |
| internal/webauth/static/_app/immutable/chunks/Cf6-RtwW.js | absent |
| internal/webauth/static/_app/immutable/chunks/Cg_J0-Np.js | e000b6ab9c063628633d433e3b559132efc56fca |
| internal/webauth/static/_app/immutable/chunks/Ch2xhYYg.js | absent |
| internal/webauth/static/_app/immutable/chunks/CjXykuRz.js | absent |
| internal/webauth/static/_app/immutable/chunks/ClvGtbU8.js | absent |
| internal/webauth/static/_app/immutable/chunks/Cq5svqx5.js | bb0d9a81efcc780ffcbfbe43776c1178bc285992 |
| internal/webauth/static/_app/immutable/chunks/CqEMTyPa.js | eee7d89c9d55c78c718c4e8cef4a20124e343a00 |
| internal/webauth/static/_app/immutable/chunks/CtesqkIb.js | 64796872996d8b7e35871612edc15f732e6820c6 |
| internal/webauth/static/_app/immutable/chunks/CttYZNHz.js | 0c69d0b38e2ce2e4f2afc9f51275c9d8b48dc690 |
| internal/webauth/static/_app/immutable/chunks/CwHe55ra.js | 87c7283691a06fb7791749912d76df77d55bffaf |
| internal/webauth/static/_app/immutable/chunks/CwfxzEKp.js | absent |
| internal/webauth/static/_app/immutable/chunks/D6LGq2Wn.js | 7faa29f16ca14d696e3d314ac9bb3c69727c37b8 |
| internal/webauth/static/_app/immutable/chunks/DBUt64I0.js | 60b6dabb12456ab2154d76ec5a623264b702cac2 |
| internal/webauth/static/_app/immutable/chunks/DHkS9uE7.js | absent |
| internal/webauth/static/_app/immutable/chunks/DMSO9rC0.js | absent |
| internal/webauth/static/_app/immutable/chunks/DPLrJ_I9.js | absent |
| internal/webauth/static/_app/immutable/chunks/DQw31BYb.js | 87a8aee02cf45691ac5c6da3e7c6dafab1b7f459 |
| internal/webauth/static/_app/immutable/chunks/DTmCHmhP.js | 94acddc21ca3e36a8206563af97e8682ff8d078c |
| internal/webauth/static/_app/immutable/chunks/DV1cYfvU.js | 771fbc06aec8cf5ed20470bca71f29c361a3541d |
| internal/webauth/static/_app/immutable/chunks/DcdSO5ZY.js | 97bfe7ecf36736e2d6563fccff48d22a30344019 |
| internal/webauth/static/_app/immutable/chunks/Dh9V3KiG.js | absent |
| internal/webauth/static/_app/immutable/chunks/DouYZJz8.js | cdd8548f4e948a79d87fcb425a2ac95721f257cf |
| internal/webauth/static/_app/immutable/chunks/Ds2GQlsP.js | absent |
| internal/webauth/static/_app/immutable/chunks/DuDvLqPD.js | absent |
| internal/webauth/static/_app/immutable/chunks/DwWOfnqZ.js | 186f0801529afbfd8ae41f43b8aae1d78a273b37 |
| internal/webauth/static/_app/immutable/chunks/DwgNlSZv.js | absent |
| internal/webauth/static/_app/immutable/chunks/Dzbm82iy.js | 57e6226532a0ecac879575c560726da25c3ac5e5 |
| internal/webauth/static/_app/immutable/chunks/F4oQkuLF.js | b74ed95eb55584d069a768a281afa408da6aa28f |
| internal/webauth/static/_app/immutable/chunks/KBhPZ7Vh.js | absent |
| internal/webauth/static/_app/immutable/chunks/WWF-wCFc.js | 8a1c6455d647f95009e6141274c2a8d750decd6e |
| internal/webauth/static/_app/immutable/chunks/ai_TJhaz.js | absent |
| internal/webauth/static/_app/immutable/chunks/bifr9Nr6.js | absent |
| internal/webauth/static/_app/immutable/chunks/hs1slTZ0.js | absent |
| internal/webauth/static/_app/immutable/chunks/m1pXZKHa.js | absent |
| internal/webauth/static/_app/immutable/chunks/mUs9YCoe.js | absent |
| internal/webauth/static/_app/immutable/chunks/mm0avZzI.js | absent |
| internal/webauth/static/_app/immutable/chunks/pgrQaItN.js | d60ca7b27065b14d84f47d8188eef6e543400cc1 |
| internal/webauth/static/_app/immutable/chunks/u3UN4ENq.js | absent |
| internal/webauth/static/_app/immutable/entry/app.CqVBh0Ix.js | absent |
| internal/webauth/static/_app/immutable/entry/app.CyXYp36G.js | d7b826e83410e4de47c5a811979eb212a09a4f84 |
| internal/webauth/static/_app/immutable/nodes/0.C2ovomWh.js | 0fa2a73ec8405cd9db016764ee1fdbe1326bb195 |
| internal/webauth/static/_app/immutable/nodes/0.DYTnwau1.js | absent |
| internal/webauth/static/_app/immutable/nodes/2.CD1RZQqn.js | absent |
| internal/webauth/static/_app/immutable/nodes/2.LKOp_B2a.js | 276d4992d1fa8cbe38d76cdbad7296a7ec7bff83 |
| internal/webauth/static/_app/immutable/nodes/3.MWfUBpP0.js | fe5c95c986ca6f056344942bf95f0d4a7fd32c55 |
| internal/webauth/static/_app/immutable/nodes/3.xCZMQU4N.js | absent |
| internal/webauth/static/_app/immutable/nodes/4.-iycihy3.js | absent |
| internal/webauth/static/_app/immutable/nodes/4.BQ2NaWII.js | a40cc5b493c292c0fbf586aedf6ed6996e03dbfd |
| internal/webauth/static/_app/immutable/nodes/5.Bh-lAFgE.js | 90e1d914f8d31d05977040cbc8798b3831d59c8d |
| internal/webauth/static/_app/immutable/nodes/5.bbjgVlgY.js | absent |
| internal/webauth/static/_app/immutable/nodes/6.CFkKsn0P.js | 7035b36f874316fd15cd2624046a4519229d7767 |
| internal/webauth/static/_app/immutable/nodes/6.Rmi2dLcu.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.Cd2E4Q89.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.DRofsPF9.js | 00500e4e08890516b68833847b536ceef82eb8da |
| internal/webauth/static/index.html | 5d141be2f75ee4bf5644c0c4898e48aa3ff6310e |
| openspec/changes/discovery-engram-fetch/.openspec.yaml | da832d6b1b3c2586754eac5dbab6beab3b4a738a |
| openspec/changes/discovery-engram-fetch/clarify.md | 284b86d508d98f2b6e092b4ad176760f7d21e867 |
| openspec/changes/discovery-engram-fetch/design.md | 834cfdeb4e68c17dad64ce193b005c121fa607a0 |
| openspec/changes/discovery-engram-fetch/proposal.md | 38226bf6dcf2767032b0cc64c9075e2dd5a1ff22 |
| openspec/changes/discovery-engram-fetch/specs/cli-memory-verbs/spec.md | 33cbaa295d69024ea8ced2674e55fc9c47286de0 |
| openspec/changes/discovery-engram-fetch/specs/outbound-guard/spec.md | 20622ab042618c844eaf0bcdf1da1a223fd2f933 |
| openspec/changes/discovery-engram-fetch/specs/source-fetch/spec.md | 03087c71274617712171b6a494812fa855ca8106 |
| openspec/changes/discovery-engram-fetch/tasks.md | sha256:637749bff96a6a783989331ca11e3aa058e17782156aa12e81bbc204e4346384 |
| openspec/review.json | absent |
| proto/engram/v1/engram.proto | d7bd456e8da69fe3fa38a583ca02fb3753561104 |
| skill/engram/skills/discovering/SKILL.md | 4e9275beeb6f682f2ae9f5169a3f644a9bbac9bc |
| ui/src/lib/gen/engram/v1/engram_pb.ts | d0f9f389cf3383ac9eab54789c966c9ffa1d94a3 |

## Plan review (2026-12-01)

Verdict approve at head 8444ebb1e4a63a59a5ecccc88ab2f8fc6784b9ba.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
