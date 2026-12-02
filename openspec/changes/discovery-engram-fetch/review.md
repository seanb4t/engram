---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T12:24:28+00:00
head: 7b04da75adfcddbc882f2a9159cca7e1d52fa65d
round: 8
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
| R-40 | verify | blocker | in-change | the requirement 'Only an https URL on the egress allowlist is requested' is PARTIAL: The code produces each THEN: Shape refuses scheme, user information, port and parse failures with hint=format, the allowlist gives hint=enum, and both run before the provider, and the rejection path logs nothing. But the only test of 'A URL with user information' asserts the error text and not the log lines that the THEN also names (ver-1). The other five scenarios are covered. | review > requirement — "Only an https URL on the egress allowlist is requested" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-41 | verify | blocker | in-change | the requirement 'Each response is bounded in time and size' is PARTIAL: The guarded client ends a slow answer with timeout and stops the read one byte past the bound, and TestEgressBounds proves both with values it passes to egress.New. The scenarios start from ENGRAM_EGRESS_TIMEOUT and ENGRAM_EGRESS_MAX_BYTES, and no test runs either key through buildFetcher to the client (ver-2, ver-3). | review > requirement — "Each response is bounded in time and size" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-37 | verify | should-fix | in-change | The scenario 'A URL with user information' requires that neither the error text nor any log line holds `secret`. Its only test, the TestEgressTarget subtest, calls the target check alone and asserts only the hint and the error text. No test captures the log during a rejected fetch_source call, so a log line that echoed the raw URL on the rejection path would pass every test. | specs/outbound-guard/spec.md > Scenario: A URL with user information — "the call fails with `field=url hint=format`, the server sends no request, and neither" | Add a subtest to TestFetchSourceArgs that swaps slog.Default for a buffer handler, calls fetchSource with https://user:secret@pkg.go.dev/, and asserts field=url hint=format, zero provider calls, and that neither the error text nor the buffer holds `secret`. |  |  | false-test |
| R-38 | verify | should-fix | in-change | The scenarios 'A body over the bound' and 'A body at the bound' start from ENGRAM_EGRESS_MAX_BYTES=1024, but TestEgressBounds passes 1024 straight to egress.New. buildFetcher passes the parsed key to egress.New, and every test that runs buildFetcher keeps the 2097152 default with a small body. If buildFetcher passed another bound, every test would still pass. This is the same gap R-28 named for ENGRAM_FETCH_MAX_ANSWER_CHARS. | specs/outbound-guard/spec.md > Scenario: A body over the bound — "**GIVEN** `ENGRAM_EGRESS_MAX_BYTES` is `1024`" | Give wiringFetcher a MaxBytes parameter and add a TestFetchWiring subtest with MaxBytes "1024": a 1025-byte page gives too_large with no text, and a 1024-byte page is fetched whole. |  |  | false-test |
| R-39 | verify | should-fix | in-change | The scenario 'A slow answer' starts from ENGRAM_EGRESS_TIMEOUT=1s, but TestEgressBounds passes 100ms straight to egress.New. No test sets the key and runs buildFetcher against a slow page, so the path from ENGRAM_EGRESS_TIMEOUT to the guarded client is never run. If buildFetcher passed another timeout, every test would still pass. | specs/outbound-guard/spec.md > Scenario: A slow answer — "**GIVEN** `ENGRAM_EGRESS_TIMEOUT` is `1s`" | Add a TestFetchWiring subtest with Timeout "1s" against a page handler that blocks for 2 seconds or until the request context ends, and assert the provider fails with timeout. |  |  | false-test |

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
| 7 | implementation | retry | 78692893b648c9be0aaa24f62c28cda0c3298e64 | 56090ec49d015429936d0423499fe2b5e32e9f6b3887c8c1d1fb987500e485a9 | 28588a646a17 | approve | 0 | 0 | 0 | 0 |  |
| 8 | implementation | pass | 7b04da75adfcddbc882f2a9159cca7e1d52fa65d | 4bc5fa6fc9ea0aa2ad449cb2115682c1608809fa29a392d078b36bf25313a2f6 | 28588a646a17 | changes-requested | 5 | 0 | 0 | 7 | the lint rename and the design note changed the code after the round 7 approval |

## Judge

judge: 6 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A page is fetched with a question | MET | cmd/engram/client_fetch.go:33 — "if strings.TrimSpace(fetchQuestion) == "" {"; cmd/engram/client_fetch.go:48 — "_, err := fmt.Fprintln(cmd.ErrOrStderr(), "fetch is off on this server: the operator has not set ENGRAM_FETCH_PROVIDER")"; cmd/engram/client_fetch.go:89 — "line("receipt", r.GetReceipt())"; cmd/engram/client_fetch_test.go:53 — "for _, want := range []string{"DefaultClient has no timeout.", "origin: external", "notice: " + fetchNoticeText, "status"; cmd/engram/client_fetch_test.go:63 — "if err != nil \|\| stdout != "" \|\| strings.Count(stderr, "\\n") != 1 \|\| !strings.Contains(stderr, "fetch is off") {"; cmd/engram/client_fetch_test.go:72 — "if !strings.Contains(err.Error(), "--question") \|\| svc.writeCalls["FetchSource"] != 0 {"; cmd/engram/clienttest_test.go:219 — "return stubWrite(ctx, s, "FetchSource", req, s.fetchFn)" |  | 8 |
| Every new verb is catalogued with its blast radius | MET | cmd/engram/catalog.go:116 — "OpenWorld:   class.OpenWorld,"; internal/surfaces/toolclass.go:131 — "MCPTool: "fetch_source", CLICommand: "fetch","; cmd/engram/catalog_test.go:855 — "if !b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| !b.OpenWorld {"; cmd/engram/golden_test.go:356 — "checkGolden(t, filepath.Join("testdata", "catalog.golden"), buildCatalogGoldenContent)"; cmd/engram/testdata/catalog.golden:131 — ""destructive": true,"; internal/surfaces/toolclass_test.go:115 — "if want := op.MCPTool == "fetch_source"; op.Class.OpenWorld != want {" |  | 8 |
| Only an https URL on the egress allowlist is requested | PARTIAL | internal/egress/target.go:75 — "if u.Username() != "" \|\| u.Password() != "" {"; internal/server/fetch.go:212 — "if err := d.fetch.allow.Check(t); err != nil {"; internal/egress/target_test.go:63 — "if strings.Contains(err.Error(), "secret") {"; internal/server/fetch_test.go:202 — "if r.prov.calls.Load() != 0 {" | The code produces each THEN: Shape refuses scheme, user information, port and parse failures with hint=format, the allowlist gives hint=enum, and both run before the provider, and the rejection path logs nothing. But the only test of 'A URL with user information' asserts the error text and not the log lines that the THEN also names (ver-1). The other five scenarios are covered. | 8 |
| The allowlist compares canonical hosts | MET | internal/egress/target.go:56 — "var profile = canonicalizer.WhatWg().Then(canonicalizer.RemoveFragment, canonicalizer.RewriteHostname(trimDot))"; internal/egress/target.go:163 — "if _, ok := a.hosts[t.Host]; !ok {"; internal/egress/target_test.go:69 — "tg, err := check(mustAllow(t, "pkg.go.dev"), "https://PKG.go.dev./net/http#Client")"; internal/egress/target_test.go:53 — "{"A subdomain is a different host", "go.dev", "https://pkg.go.dev/", HintEnum}," |  | 8 |
| Bad allowlist entries stop the server start | MET | internal/egress/target.go:140 — "case strings.Contains(entry, "*"):"; internal/egress/target.go:145 — "if _, err := netip.ParseAddr(entry); err == nil {"; internal/config/fetch.go:61 — "errs = append(errs, fmt.Errorf("ENGRAM_EGRESS_ALLOWED_HOSTS: %w", err))"; internal/server/tools.go:251 — "if err := cfg.Validate(); err != nil {"; internal/config/fetch_test.go:59 — "wantRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS", bad)" |  | 8 |
| Each redirect hop passes the same checks | MET | internal/egress/egress.go:127 — "if len(via) > MaxRedirects {"; internal/egress/egress.go:130 — "t, err := Shape(req.URL.String(), c.ports)"; internal/egress/egress_test.go:135 — "if sent != 4 \|\| r.hits[4].Load() != 0 {"; internal/egress/egress_test.go:102 — "if classOf(err) != ClassRedirectBlocked \|\| !strings.Contains(failureOf(t, err).cause.Error(), "allowlist") {" |  | 8 |
| Special-purpose addresses are refused at dial time | MET | internal/egress/egress.go:113 — "AllowedIPsCIDR:          opt.TestAllowedCIDRs,"; internal/egress/egress.go:216 — "if _, ok := errors.AsType[*safeurl.AllowedIPError](err); ok {"; github.com/doyensec/safeurl@v0.2.6:client.go:35 — "Control:  buildRunFunc(wc),"; internal/egress/egress_test.go:258 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassBlockedAddress \|\| f.Status != 0 {" |  | 8 |
| Each response is bounded in time and size | PARTIAL | internal/egress/egress.go:166 — "body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))"; internal/server/fetch.go:146 — "client := egress.New(allow, timeout, int64(maxBytes), fetchUserAgent, opts)"; internal/egress/egress_test.go:162 — "if classOf(err) != ClassTooLarge \|\| resp.Body != nil {" | The guarded client ends a slow answer with timeout and stops the read one byte past the bound, and TestEgressBounds proves both with values it passes to egress.New. The scenarios start from ENGRAM_EGRESS_TIMEOUT and ENGRAM_EGRESS_MAX_BYTES, and no test runs either key through buildFetcher to the client (ver-2, ver-3). | 8 |
| A request carries no credentials | MET | internal/egress/egress.go:151 — "req.Header.Set("User-Agent", c.userAgent)"; internal/server/fetch.go:33 — "fetchUserAgent = "engram-fetch""; internal/server/fetch_wiring_test.go:89 — "if h.Get("User-Agent") != "engram-fetch" \|\| h.Get("Cookie") != "" \|\| h.Get("Authorization") != "" {" |  | 8 |
| A failed request names one failure class | MET | internal/egress/egress.go:164 — "return Response{}, &Failure{Class: ClassHTTPError, Status: resp.StatusCode, FinalURL: resp.Request.URL.String()}"; internal/egress/egress.go:212 — "return &Failure{Class: ClassNetwork, cause: err}"; internal/egress/egress_test.go:230 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassHTTPError \|\| f.Status != 404 {"; internal/egress/egress_test.go:238 — "if classOf(err) != ClassNetwork {" |  | 8 |
| The main text and its hash | MET | internal/egress/content.go:84 — "return strings.Join(strings.Fields(b.String()), " ")"; internal/egress/content.go:67 — "c.Hash = hashOf(body)"; internal/egress/content_test.go:58 — "if c.Media != MediaPDF \|\| c.Text != "" \|\| c.Hash != sha256Hex(body) {"; internal/egress/content_test.go:48 — "if a.Media != MediaHTML \|\| a.Text == "" \|\| a.Hash != b.Hash {" |  | 8 |
| The fetch is off until the operator turns it on | MET | internal/server/fetch.go:112 — "if cfg.Fetch.Provider == "" {"; internal/server/fetch.go:208 — "if !d.fetchEnabled(ctx, c) {"; internal/config/registry.go:146 — "{Key: "fetch.provider", Env: "ENGRAM_FETCH_PROVIDER"},"; internal/server/fetch_test.go:154 — "if err != nil \|\| res.Enabled \|\| res.Answer != "" \|\| res.Source != nil \|\| res.Receipt != "" {"; internal/server/connectfetch_test.go:53 — "if err != nil \|\| resp.GetEnabled() \|\| resp.GetAnswer() != "" \|\| resp.GetSource() != nil {" |  | 8 |
| A bad fetch configuration stops the server start | MET | internal/config/fetch.go:83 — "return []error{fmt.Errorf("ENGRAM_FETCH_PROVIDER %q: must be empty (off) or %q", c.Fetch.Provider, FetchProviderBuiltin)"; internal/config/validate.go:455 — "errs = append(errs, c.validateFetch()...)"; internal/config/fetch_test.go:99 — "wantRefused(t, c, "ENGRAM_FETCH_PROVIDER", "firecrawl")"; internal/config/fetch_test.go:114 — "wantRefused(t, c, "ENGRAM_FETCH_MAX_ANSWER_CHARS")" |  | 8 |
| A fetch call takes a URL and a question | MET | internal/egress/target.go:65 — "case len(raw) > MaxURLBytes:"; internal/server/fetch.go:194 — "if len(a.Question) > maxFetchQuestionBytes {"; internal/server/fetch_test.go:193 — "{"A URL over the bound", urlOfBytes(2049), "q", "url", HintTooLong},"; internal/server/fetch_test.go:202 — "if r.prov.calls.Load() != 0 {" |  | 8 |
| A fetch returns a reduced answer and the source facts | MET | internal/server/fetch.go:242 — "res.Source.MediaClass = string(page.Media)"; internal/summarize/reduce.go:72 — "if r := []rune(s); len(r) > c.maxChars {"; internal/fetch/builtin.go:46 — "ETag:         resp.ETag,"; internal/server/fetch_test.go:239 — "if res := r.call(t, docURL, "q"); res.Answer != strings.Repeat("a", 100) {"; internal/server/fetch_wiring_test.go:142 — "if n := utf8.RuneCountInString(answer); n != 100 \|\| !utf8.ValidString(answer) {"; internal/server/fetch_wiring_test.go:111 — "page.Text != "The default client has no timeout." \|\| page.Hash != hex.EncodeToString(sum[:]) {" |  | 8 |
| The reduction treats the page as data | MET | internal/summarize/reduce.go:59 — "for i := 0; strings.Contains(text, token); i++ {"; internal/server/fetch.go:251 — "if utf8.RuneCountInString(text) > d.fetch.inputChars {"; internal/summarize/reduce_test.go:71 — "if open != closing \|\| text != page \|\| strings.Contains(page, open) {"; internal/server/fetch_test.go:271 — "if !res.Truncated \|\| !strings.Contains(r.model.last(), ">\\n"+page[:1000]+"\\n</") {" |  | 8 |
| The answer is marked as external content | MET | internal/server/fetch.go:261 — "res.Answer, res.Origin, res.Notice = answer, fetchOriginExternal, fetchNotice"; internal/server/connectapi.go:504 — "Enabled: r.Enabled, Answer: r.Answer, Origin: r.Origin, Notice: r.Notice,"; internal/server/fetch_test.go:233 — "if out["origin"] != "external" \|\| out["notice"] != fetchNotice \|\| out["answer"] != "the answer" {"; internal/server/connectfetch_test.go:60 — "if err != nil \|\| resp.GetOrigin() != "external" \|\| resp.GetNotice() != fetchNotice" |  | 8 |
| A failed fetch names its failure and gives no answer | MET | internal/server/fetch.go:236 — "res.Failure = string(class)"; internal/server/fetch.go:258 — "res.Failure = fetchReduceFailed"; internal/server/fetch_test.go:345 — "if res.Failure != "http_error" \|\| res.Source.Status != 404 \|\| res.Answer != "" \|\| r.model.calls() != 0 {"; internal/server/fetch_test.go:370 — "if res.Failure != "reduce_failed" \|\| res.Answer != "" \|\| res.Origin != "" \|\| res.Source.ContentHash != "4f2c"" |  | 8 |
| A fetch returns a receipt that the server signed | MET | internal/server/signedtoken.go:59 — "raw, err := base64.RawURLEncoding.Strict().DecodeString(token)"; internal/server/fetch.go:237 — "if class != egress.ClassHTTPError {"; internal/server/fetch_test.go:295 — "if !ok \|\| got != want {"; internal/server/fetchreceipt_test.go:106 — "if _, ok := s.verifyReceipt(changed); ok {"; internal/server/fetch_test.go:389 — "if res.Failure != "too_large" \|\| res.Source.Status != 200 \|\| res.Source.ContentHash != "" \|\| res.Receipt != "" {" |  | 8 |
| A fetch writes no record | MET | internal/server/fetch.go:202 — "func (d *deps) fetchSource(ctx context.Context, c caller, a fetchSourceArgs) (fetchSourceResult, error) {"; internal/server/fetch_property_test.go:85 — "st: struct{ memStore }{}, summaryQueue: sq, usageQueue: uq, receipts: testReceiptSigner(t),"; internal/server/fetch_property_test.go:112 — "if len(sq.ch) != 0 \|\| len(uq.ch) != 0 {" |  | 8 |
| Each fetch writes one audit line | MET | internal/server/fetch.go:282 — "slog.InfoContext(ctx, "fetch", "owner", c.Subj.Owner(), "host", t.Host, "outcome", outcome,"; internal/server/fetch.go:281 — "telemetry.RecordFetch(ctx, outcome)"; internal/server/fetch_test.go:422 — "if l["owner"] != "alice" \|\| l["host"] != "pkg.go.dev" \|\| l["outcome"] != "ok" \|\| l["status"] != float64(200) \|\|"; internal/server/fetch_test.go:426 — "for _, secret := range []string{"question marker", "answer marker", "page text marker", res.Receipt} {" |  | 8 |
| The Connect fetch is a CSRF-gated call | MET | internal/server/connectcsrf.go:48 — "engramv1connect.EngramServiceFetchSourceProcedure: true,"; internal/server/connectfetch_test.go:78 — "if connect.CodeOf(err) != connect.CodePermissionDenied \|\| r.prov.calls.Load() != 0 \|\| r.model.calls() != 0 {" |  | 8 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A fetch with an answer | cmd/engram/client_fetch_test.go: TestClientFetch/A fetch with an answer | covered | pass | 8 |
| A server with the fetch off | cmd/engram/client_fetch_test.go: TestClientFetch/A server with the fetch off | covered | pass | 8 |
| No question | cmd/engram/client_fetch_test.go: TestClientFetch/No question | covered | pass | 8 |
| A host that is not on the allowlist | cmd/engram/client_fetch_test.go: TestClientFetch/A host that is not on the allowlist | covered | pass | 8 |
| JSON output | cmd/engram/client_fetch_test.go: TestClientFetch/JSON output | covered | pass | 8 |
| Read verb row | cmd/engram/golden_test.go: TestCatalogGolden | covered | pass | 8 |
| Delete row | cmd/engram/golden_test.go: TestCatalogGolden | covered | pass | 8 |
| Fetch row | cmd/engram/catalog_test.go: TestCatalogFetchRow/Fetch row | covered | pass | 8 |
| An allowlisted https URL is requested | internal/egress/target_test.go: TestEgressTarget/An allowlisted https URL is requested; internal/server/fetch_wiring_test.go: TestFetchWiring/The facts of a documentation page | covered | pass | 8 |
| A host that is not on the allowlist | internal/egress/target_test.go: TestEgressTarget/A host that is not on the allowlist; internal/server/fetch_test.go: TestFetchSourceArgs/a host that is not on the allowlist | covered | pass | 8 |
| A plain http URL | internal/egress/target_test.go: TestEgressTarget/A plain http URL; internal/server/fetch_test.go: TestFetchSourceArgs/plain http | covered | pass | 8 |
| A URL with user information | internal/egress/target_test.go: TestEgressTarget/A URL with user information | partial | pass | 8 |
| A port other than 443 | internal/egress/target_test.go: TestEgressTarget/A port other than 443 | covered | pass | 8 |
| A URL that does not parse | internal/egress/target_test.go: TestEgressTarget/A URL that does not parse | covered | pass | 8 |
| Case and a trailing dot | internal/egress/target_test.go: TestEgressTarget/Case and a trailing dot | covered | pass | 8 |
| A subdomain is a different host | internal/egress/target_test.go: TestEgressTarget/A subdomain is a different host | covered | pass | 8 |
| A wildcard entry | internal/config/fetch_test.go: TestEgressSettings/A wildcard entry | covered | pass | 8 |
| An entry that is not canonical | internal/config/fetch_test.go: TestEgressSettings/An entry that is not canonical | covered | pass | 8 |
| An IP literal entry | internal/config/fetch_test.go: TestEgressSettings/An IP literal entry | covered | pass | 8 |
| A redirect to an allowlisted host | internal/egress/egress_test.go: TestEgressRedirects/A redirect to an allowlisted host | covered | pass | 8 |
| A redirect to a host that is not on the allowlist | internal/egress/egress_test.go: TestEgressRedirects/A redirect to a host that is not on the allowlist | covered | pass | 8 |
| A redirect to plain http | internal/egress/egress_test.go: TestEgressRedirects/A redirect to plain http | covered | pass | 8 |
| Four redirect hops | internal/egress/egress_test.go: TestEgressRedirects/Four redirect hops | covered | pass | 8 |
| An allowlisted host resolves to loopback | internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to loopback | covered | pass | 8 |
| An allowlisted host resolves to the cloud metadata address | internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to the cloud metadata address | covered | pass | 8 |
| A slow answer | internal/egress/egress_test.go: TestEgressBounds/A slow answer | partial | pass | 8 |
| A body over the bound | internal/egress/egress_test.go: TestEgressBounds/A body over the bound | partial | pass | 8 |
| A body at the bound | internal/egress/egress_test.go: TestEgressBounds/A body at the bound | partial | pass | 8 |
| The headers of a request | internal/server/fetch_wiring_test.go: TestFetchWiring/The headers of a request; internal/egress/egress_test.go: TestEgressHeaders/The headers of a request | covered | pass | 8 |
| A 404 answer | internal/egress/egress_test.go: TestEgressFailureClass/A 404 answer | covered | pass | 8 |
| A refused connection | internal/egress/egress_test.go: TestEgressFailureClass/A refused connection | covered | pass | 8 |
| The hash ignores white space layout | internal/egress/content_test.go: TestEgressContent/The hash ignores white space layout; internal/egress/content_test.go: TestPropertyContentHash | covered | pass | 8 |
| A PDF answer | internal/egress/content_test.go: TestEgressContent/A PDF answer | covered | pass | 8 |
| A fetch call on a server with the default configuration | internal/server/fetch_test.go: TestFetchDisabled/A fetch call on a server with the default configuration | covered | pass | 8 |
| The Connect lane on a server with the default configuration | internal/server/connectfetch_test.go: TestFetchSourceConnect/The Connect lane on a server with the default configuration | covered | pass | 8 |
| A host that the empty default allowlist does not hold | internal/server/fetch_test.go: TestFetchDisabled/A host that the empty default allowlist does not hold | covered | pass | 8 |
| A rejected input on a server with the default configuration | internal/server/fetch_test.go: TestFetchDisabled/A rejected input on a server with the default configuration | covered | pass | 8 |
| An unknown provider | internal/config/fetch_test.go: TestFetchSettings/An unknown provider | covered | pass | 8 |
| The built-in provider with no summary model | internal/config/fetch_test.go: TestFetchSettings/The built-in provider with no summary model | covered | pass | 8 |
| The built-in provider with no allowlist | internal/config/fetch_test.go: TestFetchSettings/The built-in provider with no allowlist | covered | pass | 8 |
| A bound out of its range | internal/config/fetch_test.go: TestFetchSettings/A bound out of its range | covered | pass | 8 |
| No question | internal/server/fetch_test.go: TestFetchSourceArgs/No question | covered | pass | 8 |
| A blank question | internal/server/fetch_test.go: TestFetchSourceArgs/A blank question | covered | pass | 8 |
| A question over the bound | internal/server/fetch_test.go: TestFetchSourceArgs/A question over the bound | covered | pass | 8 |
| An empty URL | internal/server/fetch_test.go: TestFetchSourceArgs/An empty URL | covered | pass | 8 |
| A URL over the bound | internal/server/fetch_test.go: TestFetchSourceArgs/A URL over the bound | covered | pass | 8 |
| A documentation page answers the question | internal/server/fetch_test.go: TestFetchSource/A documentation page answers the question; internal/server/fetch_wiring_test.go: TestFetchWiring/The facts of a documentation page | covered | pass | 8 |
| A long model answer | internal/server/fetch_test.go: TestFetchSource/A long model answer; internal/server/fetch_wiring_test.go: TestFetchWiring/ENGRAM_FETCH_MAX_ANSWER_CHARS bounds the answer | covered | pass | 8 |
| A long model answer of multi-byte characters | internal/server/fetch_test.go: TestFetchSource/A long model answer of multi-byte characters; internal/server/fetch_wiring_test.go: TestFetchWiring/ENGRAM_FETCH_MAX_ANSWER_CHARS bounds the answer | covered | pass | 8 |
| A page that holds a fence close and an instruction | internal/summarize/reduce_test.go: TestReduceFence/A page that holds a fence close and an instruction; TestPropertyReduceFence | covered | pass | 8 |
| A page over the input bound | internal/server/fetch_test.go: TestFetchSource/A page over the input bound | covered | pass | 8 |
| The external mark on the MCP lane | internal/server/fetch_test.go: TestFetchSource/The external mark on the MCP lane | covered | pass | 8 |
| The external mark on the Connect lane | internal/server/connectfetch_test.go: TestFetchSourceConnect/The external mark on the Connect lane | covered | pass | 8 |
| A page that answers 404 | internal/server/fetch_test.go: TestFetchSourceFailures/A page that answers 404 | covered | pass | 8 |
| A PDF answer | internal/server/fetch_test.go: TestFetchSourceFailures/A PDF answer | covered | pass | 8 |
| The summary model is down | internal/server/fetch_test.go: TestFetchSourceFailures/The summary model is down | covered | pass | 8 |
| A blocked address | internal/server/fetch_test.go: TestFetchSourceFailures/A blocked address; internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to loopback | covered | pass | 8 |
| A receipt for a successful fetch | internal/server/fetch_test.go: TestFetchSource/A receipt for a successful fetch | covered | pass | 8 |
| A receipt that a client changed | internal/server/fetchreceipt_test.go: TestFetchReceipt/A receipt that a client changed; TestPropertyReceiptTamper | covered | pass | 8 |
| A failure with no answer from the source | internal/server/fetch_test.go: TestFetchSourceFailures/A failure with no answer from the source | covered | pass | 8 |
| A body over the bound | internal/server/fetch_test.go: TestFetchSourceFailures/A body over the bound | covered | pass | 8 |
| A receipt for a 404 answer | internal/server/fetch_test.go: TestFetchSourceFailures/A receipt for a 404 answer | covered | pass | 8 |
| A store after a series of fetch calls | internal/server/fetch_property_test.go: TestPropertyFetchWritesNothing | covered | pass | 8 |
| The audit line of a successful fetch | internal/server/fetch_test.go: TestFetchAudit/The audit line of a successful fetch | covered | pass | 8 |
| A cookie caller with no CSRF token | internal/server/connectfetch_test.go: TestFetchSourceConnect/A cookie caller with no CSRF token | covered | pass | 8 |

### Not run

None.

## Verification runs

- exit 0: `gh issue list -R seanb4t/engram --search 'fetch in:title' --state open`
- exit 0: `gh issue view 1094 -R seanb4t/engram --comments`
- exit 0: `gh issue view 1106 -R seanb4t/engram --comments`
- exit 0: `go build ./... && go vet ./internal/fetch`
- exit 0: `go mod tidy && go build ./...`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogBlastRadiusMatchesToolClasses$' # cmd/engram: TestCatalogBlastRadiusMatchesToolClasses`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogFetchRow$/^Fetch_row$' # TestCatalogFetchRow/Fetch row`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogGolden$' # cmd/engram: TestCatalogGolden`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogGolden$' # TestCatalogGolden`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^A_fetch_with_an_answer$' # TestClientFetch/A fetch with an answer`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^A_host_that_is_not_on_the_allowlist$' # TestClientFetch/A host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^A_server_with_the_fetch_off$' # TestClientFetch/A server with the fetch off`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^JSON_output$' # TestClientFetch/JSON output`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestClientFetch$/^No_question$' # TestClientFetch/No question`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestFetchTimeout$' # cmd/engram/client_fetch_test.go: TestFetchTimeout`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestEgressSettings$/^A_wildcard_entry$' # TestEgressSettings/A wildcard entry`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestEgressSettings$/^An_entry_that_is_not_canonical$' # TestEgressSettings/An entry that is not canonical`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestEgressSettings$/^An_IP_literal_entry$' # TestEgressSettings/An IP literal entry`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^A_bound_out_of_its_range$' # TestFetchSettings/A bound out of its range`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^An_unknown_provider$' # TestFetchSettings/An unknown provider`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^The_built\-in_provider_with_no_allowlist$' # TestFetchSettings/The built-in provider with no allowlist`
- exit 0: `go test -count=1 -v ./internal/config -run '^TestFetchSettings$/^The_built\-in_provider_with_no_summary_model$' # TestFetchSettings/The built-in provider with no summary model`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBlockedAddress$/^An_allowlisted_host_resolves_to_loopback$' # TestEgressBlockedAddress/An allowlisted host resolves to loopback`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBlockedAddress$/^An_allowlisted_host_resolves_to_the_cloud_metadata_address$' # TestEgressBlockedAddress/An allowlisted host resolves to the cloud metadata address`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBounds$/^A_body_at_the_bound$' # TestEgressBounds/A body at the bound`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBounds$/^A_body_over_the_bound$' # TestEgressBounds/A body over the bound`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressBounds$/^A_slow_answer$' # TestEgressBounds/A slow answer`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressContent$/^A_PDF_answer$' # TestEgressContent/A PDF answer`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressContent$/^The_hash_ignores_white_space_layout$' # TestEgressContent/The hash ignores white space layout`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressFailureClass$/^A_404_answer$' # TestEgressFailureClass/A 404 answer`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressFailureClass$/^A_refused_connection$' # TestEgressFailureClass/A refused connection`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressHeaders$/^The_headers_of_a_request$' # TestEgressHeaders/The headers of a request`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^A_redirect_to_a_host_that_is_not_on_the_allowlist$' # TestEgressRedirects/A redirect to a host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^A_redirect_to_an_allowlisted_host$' # TestEgressRedirects/A redirect to an allowlisted host`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^A_redirect_to_plain_http$' # TestEgressRedirects/A redirect to plain http`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressRedirects$/^Four_redirect_hops$' # TestEgressRedirects/Four redirect hops`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_host_that_is_not_on_the_allowlist$' # TestEgressTarget/A host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_plain_http_URL$' # TestEgressTarget/A plain http URL`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_port_other_than_443$' # TestEgressTarget/A port other than 443`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_subdomain_is_a_different_host$' # TestEgressTarget/A subdomain is a different host`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_URL_that_does_not_parse$' # TestEgressTarget/A URL that does not parse`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^A_URL_with_user_information$' # TestEgressTarget/A URL with user information`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^An_allowlisted_https_URL_is_requested$' # TestEgressTarget/An allowlisted https URL is requested`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressTarget$/^Case_and_a_trailing_dot$' # TestEgressTarget/Case and a trailing dot`
- exit 0: `go test -count=1 -v ./internal/egress -run '^TestEgressValidators$' # internal/egress/egress_test.go: TestEgressValidators`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchAudit$/^The_audit_line_of_a_successful_fetch$' # TestFetchAudit/The audit line of a successful fetch`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchDisabled$/^A_fetch_call_on_a_server_with_the_default_configuration$' # TestFetchDisabled/A fetch call on a server with the default configuration`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchDisabled$/^A_host_that_the_empty_default_allowlist_does_not_hold$' # TestFetchDisabled/A host that the empty default allowlist does not hold`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchDisabled$/^A_rejected_input_on_a_server_with_the_default_configuration$' # TestFetchDisabled/A rejected input on a server with the default configuration`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchReceipt$/^A_receipt_that_a_client_changed$' # TestFetchReceipt/A receipt that a client changed`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_documentation_page_answers_the_question$' # TestFetchSource/A documentation page answers the question`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_long_model_answer_of_multi\-byte_characters$' # TestFetchSource/A long model answer of multi-byte characters`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_long_model_answer$' # TestFetchSource/A long model answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_page_over_the_input_bound$' # TestFetchSource/A page over the input bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^A_receipt_for_a_successful_fetch$' # TestFetchSource/A receipt for a successful fetch`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSource$/^The_external_mark_on_the_MCP_lane$' # TestFetchSource/The external mark on the MCP lane`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^A_blank_question$' # TestFetchSourceArgs/A blank question`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^a_host_that_is_not_on_the_allowlist$' # TestFetchSourceArgs/a host that is not on the allowlist`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^A_question_over_the_bound$' # TestFetchSourceArgs/A question over the bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^a_URL_of_exactly_2048_bytes$' # TestFetchSourceArgs/a URL of exactly 2048 bytes`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^A_URL_over_the_bound$' # TestFetchSourceArgs/A URL over the bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^An_empty_URL$' # TestFetchSourceArgs/An empty URL`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^No_question$' # TestFetchSourceArgs/No question`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceArgs$/^plain_http$' # TestFetchSourceArgs/plain http`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceConnect$/^A_cookie_caller_with_no_CSRF_token$' # TestFetchSourceConnect/A cookie caller with no CSRF token`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceConnect$/^The_Connect_lane_on_a_server_with_the_default_configuration$' # TestFetchSourceConnect/The Connect lane on a server with the default configuration`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceConnect$/^The_external_mark_on_the_Connect_lane$' # TestFetchSourceConnect/The external mark on the Connect lane`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_blocked_address$' # TestFetchSourceFailures/A blocked address`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_body_over_the_bound$' # TestFetchSourceFailures/A body over the bound`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_failure_with_no_answer_from_the_source$' # TestFetchSourceFailures/A failure with no answer from the source`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_page_that_answers_404$' # TestFetchSourceFailures/A page that answers 404`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_PDF_answer$' # TestFetchSourceFailures/A PDF answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^A_receipt_for_a_404_answer$' # TestFetchSourceFailures/A receipt for a 404 answer`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchSourceFailures$/^The_summary_model_is_down$' # TestFetchSourceFailures/The summary model is down`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchWiring$' # internal/server/fetch_wiring_test.go: TestFetchWiring`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchWiring$/^The_headers_of_a_request$' # internal/server/fetch_wiring_test.go: TestFetchWiring/The headers of a request`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestPropertyFetchWritesNothing$' # TestPropertyFetchWritesNothing`
- exit 0: `go test -count=1 -v ./internal/summarize -run '^TestReduceFence$/^A_page_that_holds_a_fence_close_and_an_instruction$' # TestReduceFence/A page that holds a fence close and an instruction`
- exit 0: `go test -v ./cmd/engram -run TestClientFetch`
- exit 0: `go test -v ./internal/config -run 'TestEgressSettings|TestFetchSettings'`
- exit 0: `go test -v ./internal/egress -run 'TestEgressContent|TestPropertyContentHash'`
- exit 0: `go test -v ./internal/egress -run 'TestEgressRedirects|TestEgressBounds|TestEgressHeaders|TestEgressFailureClass'`
- exit 0: `go test -v ./internal/egress -run TestEgressBlockedAddress`
- exit 0: `go test -v ./internal/egress -run TestEgressTarget`
- exit 0: `go test -v ./internal/server -run 'TestFetchDisabled|TestFetchSourceArgs|TestFetchSource$|TestFetchSourceFailures|TestFetchAudit'`
- exit 0: `go test -v ./internal/server -run 'TestFetchReceipt|TestPropertyReceiptTamper|Consent'`
- exit 0: `go test -v ./internal/server -run TestFetchSourceConnect`
- exit 0: `go test -v ./internal/server -run TestPropertyFetchWritesNothing`
- exit 0: `go test -v ./internal/summarize -run 'TestReduceFence|TestPropertyReduceFence'`
- exit 0: `task && task chart:validate && task ui:build`
- exit 0: `task chart:validate && helm template charts/engram --set memory.fetch.provider=builtin --set 'memory.egress.allowedHosts={pkg.go.dev,go.dev}' | rg 'ENGRAM_FETCH_PROVIDER|ENGRAM_EGRESS_ALLOWED_HOSTS' -A1`
- exit 0: `task lint:markdown`
- exit 0: `task lint:markdown && go test ./internal/server -run TestErrorsDocHintCodesMatchArgErrorConstants`
- exit 0: `task proto:lint && task proto:gen && go build ./... && git diff --exit-code gen ui/src/lib/gen`
- exit 0: `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`
- exit 0: `task surfaces:gen && go test -v ./cmd/engram -run TestCatalogFetchRow && git diff --exit-code cmd/engram/testdata`
- exit 0: `task ui:build && test -z "$(git status --porcelain ui/ | rg -v 'ui/src/lib/gen/')"`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchWiring$/^The_facts_of_a_documentation_page$' # TestFetchWiring/The facts of a documentation page`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestFetchWiring$/^ENGRAM_FETCH_MAX_ANSWER_CHARS_bounds_the_answer$' # TestFetchWiring/ENGRAM_FETCH_MAX_ANSWER_CHARS bounds the answer`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogGolden$' # cmd/engram/golden_test.go: TestCatalogGolden`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogBlastRadiusMatchesToolClasses$' # cmd/engram/catalog_test.go: TestCatalogBlastRadiusMatchesToolClasses`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCatalogBlastRadiusMatchesToolClasses$' # covered_by item: with cmd/engram/catalog_test.go: TestCatalogBlastRadiusMatchesToolClasses`
- exit 0: `go build ./... && go test ./internal/surfaces ./internal/server -run 'TestToolAnnotations|OpenWorld'`
- exit 0: `go test ./internal/egress -run '^$' -fuzz FuzzEgressTarget -fuzztime 60s`
- exit 0: `go test ./internal/server -run '^$' -fuzz FuzzFetchSourceArgs -fuzztime 60s`

## Dropped

None.

## Lens notes

- verify: All 30 tasks of apply.json are done; no open-task finding.
- verify: Prior rows R-30 and R-31 (no verification run for 'Read verb row' and 'Delete row') are gone: verification-runs.txt holds passing runs of TestCatalogGolden and TestCatalogBlastRadiusMatchesToolClasses.
- verify: The catalog and help list the fetch --timeout default as 30s, while fetchTimeout makes the effective default 90s when neither --timeout nor ENGRAM_TIMEOUT is set (cmd/engram/client_fetch.go:103). guides/cli.md states 90 seconds. No scenario of this batch names the timeout.
- verify: R-27 is gone at head: the PDF subtest compares with sha256Hex, a test-local crypto/sha256 helper, and the text subtest pins a literal SHA-256 hex, so neither depends on hashOf.
- verify: Task 2.4 asks for a resolver stub that maps an allowlisted host name to 127.0.0.1 and 169.254.169.254. TestEgressBlockedAddress allowlists the IP literals instead. The dial-time Control hook of safeurl refuses both the same way, so the scenario holds, but no test runs a name through DNS to the hook.
- verify: Prior rows R-28, R-29 and R-33 (fixed): the defects are gone at head. TestFetchWiring sets ENGRAM_FETCH_MAX_ANSWER_CHARS=100 through buildFetcher and checks the 100-rune cut, and its 'The facts of a documentation page' and 'A 404 answer' subtests run the field mapping of fetch.Builtin with a pinned SHA-256.
- verify: D16 names TestFetchDisabled 'with a counting provider and model'; the test instead asserts that fetcherFromConfig(default) returns nil, so no provider or model exists to call. Equivalent today because fetchEnabled is d.fetch != nil; when #1108 makes fetchEnabled a flag evaluation with a non-nil fetcher, a counting provider is needed to keep I2 tested.
- verify: The 'A blocked address' row rests on two halves: TestFetchSourceFailures proves the handler result for a blocked_address failure (no status, no receipt, no model call) with a scripted provider, and TestEgressBlockedAddress (batch of outbound-guard) proves the resolution to 127.0.0.1 gives that class.
- verify: The html media class of 'A documentation page answers the question' through fetch.Builtin rests on egress.Extract, graded in another batch; TestFetchWiring proves the Builtin copy of Media with a text/plain page.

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
| R-27 | 6 | 8 | blocker | in-change | false-test | ["path","internal/egress/content_test.go",50] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  | severity? should-fix 0.68 | The only test of the scenario 'A PDF answer' computes its expected hash with hashOf, the same helper that Extract uses. No test at head pins the hash as SHA-256 lower-case hex, the algorithm that the requirement and D5 name so that a receipt hash and a #1094 revalidation hash compare. A hashOf that used another digest, or returned a constant, passes every egress and server test. |
| R-28 | 6 | 8 | should-fix | in-change | false-test | ["artifact",["specs/source-fetch/spec.md","Scenario: A long model answer"],"**GIVEN** `ENGRAM_FETCH_MAX_ANSWER_CHARS` is `100`"] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | The scenarios 'A long model answer' and 'A long model answer of multi-byte characters' start from ENGRAM_FETCH_MAX_ANSWER_CHARS=100, but their tests pass 100 straight to summarize.New in the rig. No test sets the key and checks the cut, so the path from the key to the reducer is never run. If buildFetcher passed another bound to summarize.New, such as the summary max chars, every test would still pass. The builder subtest checks only inputChars and the allowlist. |
| R-29 | 6 | 8 | should-fix | in-change | false-test | ["artifact",["specs/source-fetch/spec.md","Scenario: A documentation page answers the question"],"**GIVEN** the built-in provider is on and the source host is allowlisted"] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | The scenario 'A documentation page answers the question' names the built-in provider. Its test uses scriptedProvider, which returns the expected status, ETag, media class and hash itself. No test runs the field mapping of fetch.Builtin. TestFetchWiring calls the built-in provider but asserts only the request headers and the second precision. So if builtin.go dropped or swapped ETag, Media, Hash or Status, or dropped the Failure status copy that the 404 and too_large results depend on, every test would still pass. |
| R-30 | 6 | 8 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Read verb row"] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | covered row 'Read verb row' has no verification run |
| R-31 | 6 | 8 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"Delete row"] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | covered row 'Delete row' has no verification run |
| R-32 | 6 | 8 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"The main text and its hash"] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | the requirement 'The main text and its hash' is PARTIAL: The code produces both scenarios, and the white space scenario is proved by TestEgressContent and TestPropertyContentHash. The only test of 'A PDF answer' takes its expected hash from the production helper hashOf, so no test pins the SHA-256 that the requirement names (ver-1). |
| R-33 | 6 | 8 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A fetch returns a reduced answer and the source facts"] | resolved | resolved in round 8 from fixed 5474389720dea44e04509ad65a2f3fd9df792fc4 | 6 |  |  | the requirement 'A fetch returns a reduced answer and the source facts' is PARTIAL: The code produces each THEN: runFetch copies the source facts and Reduce cuts the answer to runes. But the tests of 'A long model answer' and its multi-byte case pass the bound to summarize.New and never set ENGRAM_FETCH_MAX_ANSWER_CHARS, so the key-to-reducer wiring is untested (ver-1). The test of 'A documentation page answers the question' uses a scripted provider where the GIVEN names the built-in one, and no test runs the field mapping of fetch.Builtin (ver-2). |
| R-37 | 8 | 8 | should-fix | in-change | false-test | ["artifact",["specs/outbound-guard/spec.md","Scenario: A URL with user information"],"the call fails with `field=url hint=format`, the server sends no request, and neither"] | fixed | 1bc803f4bf8c7b51340092ff261c8390d68fa807 | 8 |  |  | The scenario 'A URL with user information' requires that neither the error text nor any log line holds `secret`. Its only test, the TestEgressTarget subtest, calls the target check alone and asserts only the hint and the error text. No test captures the log during a rejected fetch_source call, so a log line that echoed the raw URL on the rejection path would pass every test. |
| R-38 | 8 | 8 | should-fix | in-change | false-test | ["artifact",["specs/outbound-guard/spec.md","Scenario: A body over the bound"],"**GIVEN** `ENGRAM_EGRESS_MAX_BYTES` is `1024`"] | fixed | 1bc803f4bf8c7b51340092ff261c8390d68fa807 | 8 |  |  | The scenarios 'A body over the bound' and 'A body at the bound' start from ENGRAM_EGRESS_MAX_BYTES=1024, but TestEgressBounds passes 1024 straight to egress.New. buildFetcher passes the parsed key to egress.New, and every test that runs buildFetcher keeps the 2097152 default with a small body. If buildFetcher passed another bound, every test would still pass. This is the same gap R-28 named for ENGRAM_FETCH_MAX_ANSWER_CHARS. |
| R-39 | 8 | 8 | should-fix | in-change | false-test | ["artifact",["specs/outbound-guard/spec.md","Scenario: A slow answer"],"**GIVEN** `ENGRAM_EGRESS_TIMEOUT` is `1s`"] | fixed | 1bc803f4bf8c7b51340092ff261c8390d68fa807 | 8 |  |  | The scenario 'A slow answer' starts from ENGRAM_EGRESS_TIMEOUT=1s, but TestEgressBounds passes 100ms straight to egress.New. No test sets the key and runs buildFetcher against a slow page, so the path from ENGRAM_EGRESS_TIMEOUT to the guarded client is never run. If buildFetcher passed another timeout, every test would still pass. |
| R-40 | 8 | 8 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Only an https URL on the egress allowlist is requested"] | fixed | 1bc803f4bf8c7b51340092ff261c8390d68fa807 | 8 |  |  | the requirement 'Only an https URL on the egress allowlist is requested' is PARTIAL: The code produces each THEN: Shape refuses scheme, user information, port and parse failures with hint=format, the allowlist gives hint=enum, and both run before the provider, and the rejection path logs nothing. But the only test of 'A URL with user information' asserts the error text and not the log lines that the THEN also names (ver-1). The other five scenarios are covered. |
| R-41 | 8 | 8 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"Each response is bounded in time and size"] | fixed | 1bc803f4bf8c7b51340092ff261c8390d68fa807 | 8 |  |  | the requirement 'Each response is bounded in time and size' is PARTIAL: The guarded client ends a slow answer with timeout and stops the read one byte past the bound, and TestEgressBounds proves both with values it passes to egress.New. The scenarios start from ENGRAM_EGRESS_TIMEOUT and ENGRAM_EGRESS_MAX_BYTES, and no test runs either key through buildFetcher to the client (ver-2, ver-3). |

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
| internal/config/fetch.go | 59c5782c695878c1a0991ba8c6b90b5f7b751f43 |
| internal/config/fetch_test.go | 649db93cd17ce58d7c2f6bf6d853acd450af6215 |
| internal/config/registry.go | 05b2bab75cbedd82d392bab2ea6afc060c4e51cb |
| internal/config/validate.go | 0591fa5cc7a25fddd24a3f9390f1197417efa9e7 |
| internal/e2e/boot_test.go | 190dfef4f68f054a56b2ceacfa43951d8c63aab4 |
| internal/egress/content.go | cfaf4d76273c49b8a8cdc7808949996072879e7c |
| internal/egress/content_test.go | 9953e0a280fd4eb4cf9246a9cbd277009213a1cc |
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
| internal/server/fetch.go | 0617d823361f683b556844eee8765cb1e8667f86 |
| internal/server/fetch_property_test.go | ab3013633538bf057e06b0489482d4e18782374d |
| internal/server/fetch_test.go | 336c62b9e2454d3b6f82ee899e5af5369d902791 |
| internal/server/fetch_wiring_test.go | 5d12c2cdfb2241a2f0d3ba51721d9165a9d54656 |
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
| openspec/changes/discovery-engram-fetch/design.md | 50ac13271f330049d591c44533952cc573057eef |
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
