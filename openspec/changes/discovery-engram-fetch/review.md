---
verdict: changes-requested
phase: implementation
reviewed_at: 2026-12-02T01:04:20+00:00
head: 383ef29f7c4e583748f0e62473df35c0dfed5205
round: 3
next_id: 26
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
| R-19 | verify | blocker | in-change | I5 says summarize.go enforces it, but that file only holds the pageToken field and its default. The loop that draws again while the page text holds the token is in internal/summarize/reduce.go, a file that the design never names. | design.md > Invariants — "`internal/summarize/summarize.go`, which draws again while the text holds the token." | Change the Enforced: path of I5 to internal/summarize/reduce.go, and name reduce.go (new) under Reuse and in D7, or move Reduce into summarize.go. |  | severity? should-fix 0.72 | wrong-behaviour |
| R-24 | verify | blocker | in-change | the requirement 'A request carries no credentials' is PARTIAL: Cookie and Authorization absence hold and are tested. The fetch tool's User-Agent engram-fetch is set by fetcherFromConfig, but TestEgressHeaders supplies that value itself and never runs the fetch tool's wiring, so the scenario's User-Agent clause is untested (ver-1). | review > requirement — "A request carries no credentials" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-25 | verify | blocker | in-change | the requirement 'A fetch call takes a URL and a question' is PARTIAL: The code applies each bound. But the only test of 'A URL over the bound' sends 2067 bytes, not the 2049 bytes the scenario names, so it does not pin the 2048-byte limit (ver-1). The other four scenarios are covered. | review > requirement — "A fetch call takes a URL and a question" | change the code or the test so that the requirement is met, or change the delta spec |  |  | unmet-requirement |
| R-20 | verify | should-fix | in-change | The scenario 'The headers of a request' names the fetch tool's User-Agent engram-fetch. TestEgressHeaders never runs the fetch tool: it passes the literal engram-fetch to egress.New itself and asserts it back, so it proves only that egress forwards whatever User-Agent it is given. fetcherFromConfig passes fetchUserAgent to egress.New, and no test fails if that argument changes. | internal/egress/egress_test.go:64 — "return New(TestAllowlist("127.0.0.1"), timeout, maxBytes, "engram-fetch", r.opt)" | Test the User-Agent that the fetch tool's wiring sends. For example, let fetcherFromConfig take the egress.Options seam (or split out a builder that takes it), point the built-in provider at a loopback TLS server, and assert the User-Agent header equals engram-fetch. |  |  | false-test |
| R-21 | verify | should-fix | in-change | D3 makes the test seam an egress.Options struct with four fields, including TestHosts. egress.Options at head has only TestAllowedCIDRs, TestPorts and TestRootCAs. The allowlist part of the seam is a separate exported constructor, TestAllowlist, and design.md records no deviation. Issue #1094 is planned against D3 as written. | design.md > D3: The guard is `github.com/doyensec/safeurl` — "The test seam is an `egress.Options` struct with `TestAllowedCIDRs`, `TestPorts`, `TestRootCAs` and `TestHosts`." | Either add Options.TestHosts as D3 says and have New use it in place of the Allowlist argument, or update D3 to name TestAllowlist as the allowlist seam. |  |  | drift |
| R-22 | verify | should-fix | in-change | The scenario 'A URL over the bound' names a URL of 2049 bytes, but its only test sends 2067 bytes (19-byte prefix plus 2048). A bound anywhere from 2049 to 2066 bytes would pass it, and no test accepts a URL of exactly 2048 bytes. FuzzFetchSourceArgs checks only that an accepted URL is at most 2048 bytes, and its seeds sit at 2059 bytes, so it does not pin the edge either. | internal/server/fetch_test.go:193 — "{"A URL over the bound", "https://pkg.go.dev/" + strings.Repeat("a", 2048), "q", "url", HintTooLong}," | Build the URL to exactly 2049 bytes (prefix plus strings.Repeat("a", 2049-len(prefix))), and add a subtest where a URL of exactly 2048 bytes passes the shape check. |  |  | false-test |
| R-23 | verify | should-fix | in-change | D16 says the property draws rejected inputs as well as valid ones, and that the scripted model draws success or failure. TestPropertyFetchWritesNothing draws only valid URLs and non-blank questions, treats any error as a failure, and never sets the model down. The scenario's 'fail the reduction' and 'are rejected' branches never run. No deviation is recorded. | design.md > D16: Test kinds — "The generator draws a sequence of fetch calls with valid and rejected inputs." | Draw a model-down flag per run (a second scripted model with down=true, or a per-run model). Also draw rejected inputs (empty url, blank question, over-long question, non-https url, unlisted host), and accept an argError for those draws instead of failing on it. |  |  | drift |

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

## Judge

judge: 10 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A page is fetched with a question | MET | cmd/engram/client_fetch.go:31 — "if strings.TrimSpace(fetchQuestion) == "" {"; cmd/engram/client_fetch.go:44 — "if !resp.Msg.GetEnabled() {"; cmd/engram/client_fetch.go:45 — "_, err := fmt.Fprintln(cmd.ErrOrStderr(), "fetch is off on this server: the operator has not set ENGRAM_FETCH_PROVIDER")"; cmd/engram/client_fetch.go:69 — "line("origin", r.GetOrigin())"; cmd/engram/client_fetch.go:42 — "return wrapRPCError(err)"; cmd/engram/client_fetch_test.go:50 — "for _, want := range []string{"DefaultClient has no timeout.", "origin: external", "notice: " + fetchNoticeText, "status"; cmd/engram/client_fetch_test.go:60 — "if err != nil \|\| stdout != "" \|\| strings.Count(stderr, "\\n") != 1 \|\| !strings.Contains(stderr, "fetch is off") {"; cmd/engram/client_fetch_test.go:69 — "if !strings.Contains(err.Error(), "--question") \|\| svc.writeCalls["FetchSource"] != 0 {"; cmd/engram/client_fetch_test.go:77 — "assertExitCode(t, err, exitUsage)"; cmd/engram/client_fetch_test.go:90 — "if string(doc["origin"]) != `"external"` \|\| string(doc["receipt"]) != `"v1.abc"` \|\| doc["source"] == nil {" |  | 3 |
| Every new verb is catalogued with its blast radius | MET | internal/surfaces/toolclass.go:134 — "Class: Class{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: true},"; cmd/engram/catalog.go:116 — "OpenWorld:   class.OpenWorld,"; cmd/engram/testdata/catalog.golden:181 — ""open_world": true"; cmd/engram/catalog_test.go:855 — "if !b.ReadOnly \|\| b.Destructive \|\| !b.Idempotent \|\| !b.OpenWorld {"; internal/surfaces/toolclass_test.go:115 — "if want := op.MCPTool == "fetch_source"; op.Class.OpenWorld != want {"; cmd/engram/golden_test.go:356 — "checkGolden(t, filepath.Join("testdata", "catalog.golden"), buildCatalogGoldenContent)" |  | 3 |
| Only an https URL on the egress allowlist is requested | MET | internal/egress/target.go:72 — "if u.Scheme() != "https" {"; internal/egress/target.go:164 — "return targetErr(HintEnum, "url host must be on the operator allowlist")"; internal/server/fetch.go:197 — "if err := d.fetch.allow.Check(t); err != nil {"; internal/egress/target_test.go:63 — "if strings.Contains(err.Error(), "secret") {"; internal/server/fetch_test.go:202 — "if r.prov.calls.Load() != 0 {" |  | 3 |
| The allowlist compares canonical hosts | MET | internal/egress/target.go:56 — "var profile = canonicalizer.WhatWg().Then(canonicalizer.RemoveFragment, canonicalizer.RewriteHostname(trimDot))"; internal/egress/target_test.go:69 — "tg, err := check(mustAllow(t, "pkg.go.dev"), "https://PKG.go.dev./net/http#Client")" |  | 3 |
| Bad allowlist entries stop the server start | MET | internal/config/fetch.go:61 — "errs = append(errs, fmt.Errorf("ENGRAM_EGRESS_ALLOWED_HOSTS: %w", err))"; internal/egress/target.go:117 — "return Allowlist{}, fmt.Errorf("entry %q: %w", entry, err)"; internal/server/tools.go:251 — "if err := cfg.Validate(); err != nil {"; internal/config/fetch_test.go:59 — "wantRefused(t, c, "ENGRAM_EGRESS_ALLOWED_HOSTS", bad)" |  | 3 |
| Each redirect hop passes the same checks | MET | internal/egress/egress.go:123 — "if len(via) > MaxRedirects {"; internal/egress/egress.go:126 — "t, err := Shape(req.URL.String(), c.ports)"; internal/egress/egress_test.go:135 — "if sent != 4 \|\| r.hits[4].Load() != 0 {"; internal/egress/egress_test.go:102 — "if classOf(err) != ClassRedirectBlocked \|\| !strings.Contains(failureOf(t, err).cause.Error(), "allowlist") {" |  | 3 |
| Special-purpose addresses are refused at dial time | MET | internal/egress/egress.go:194 — "if _, ok := errors.AsType[*safeurl.AllowedIPError](err); ok {"; github.com/doyensec/safeurl@v0.2.6:client.go:85 — "if isIPBlocked(ip, wc.config.BlockedIPs, wc.config.BlockedIPsCIDR) {"; internal/egress/egress_test.go:234 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassBlockedAddress \|\| f.Status != 0 {" |  | 3 |
| Each response is bounded in time and size | MET | internal/egress/egress.go:159 — "body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))"; internal/egress/egress.go:187 — "if ne, ok := errors.AsType[net.Error](err); (ok && ne.Timeout()) \|\| errors.Is(err, context.DeadlineExceeded) {"; internal/egress/egress_test.go:162 — "if classOf(err) != ClassTooLarge \|\| resp.Body != nil {"; internal/egress/egress_test.go:172 — "if err != nil \|\| len(resp.Body) != 1024 {" |  | 3 |
| A request carries no credentials | PARTIAL | internal/egress/egress.go:146 — "req.Header.Set("User-Agent", c.userAgent)"; internal/server/fetch.go:33 — "fetchUserAgent = "engram-fetch""; internal/egress/egress_test.go:64 — "return New(TestAllowlist("127.0.0.1"), timeout, maxBytes, "engram-fetch", r.opt)" | Cookie and Authorization absence hold and are tested. The fetch tool's User-Agent engram-fetch is set by fetcherFromConfig, but TestEgressHeaders supplies that value itself and never runs the fetch tool's wiring, so the scenario's User-Agent clause is untested (ver-1). | 3 |
| A failed request names one failure class | MET | internal/egress/egress.go:157 — "return Response{}, &Failure{Class: ClassHTTPError, Status: resp.StatusCode, FinalURL: resp.Request.URL.String()}"; internal/egress/egress.go:190 — "return &Failure{Class: ClassNetwork, cause: err}"; internal/egress/egress_test.go:206 — "if f, ok := errors.AsType[*Failure](err); !ok \|\| f.Class != ClassHTTPError \|\| f.Status != 404 {"; internal/egress/egress_test.go:214 — "if classOf(err) != ClassNetwork {" |  | 3 |
| The main text and its hash | MET | internal/egress/content.go:84 — "return strings.Join(strings.Fields(b.String()), " ")"; internal/egress/content.go:67 — "c.Hash = hashOf(body)"; internal/egress/content_test.go:40 — "if a.Media != MediaHTML \|\| a.Text == "" \|\| a.Hash != b.Hash {"; internal/egress/content_test.go:50 — "if c.Media != MediaPDF \|\| c.Text != "" \|\| c.Hash != hashOf(body) {" |  | 3 |
| The fetch is off until the operator turns it on | MET | internal/server/fetch.go:193 — "if !d.fetchEnabled(ctx, c) {"; internal/server/fetch.go:100 — "if cfg.Fetch.Provider == "" {"; internal/server/fetch_test.go:154 — "if err != nil \|\| res.Enabled \|\| res.Answer != "" \|\| res.Source != nil \|\| res.Receipt != "" {"; internal/server/connectfetch_test.go:53 — "if err != nil \|\| resp.GetEnabled() \|\| resp.GetAnswer() != "" \|\| resp.GetSource() != nil {" |  | 3 |
| A bad fetch configuration stops the server start | MET | internal/config/fetch.go:83 — "return []error{fmt.Errorf("ENGRAM_FETCH_PROVIDER %q: must be empty (off) or %q", c.Fetch.Provider, FetchProviderBuiltin)"; internal/config/validate.go:455 — "errs = append(errs, c.validateFetch()...)"; internal/server/tools.go:251 — "if err := cfg.Validate(); err != nil {"; internal/config/fetch_test.go:114 — "wantRefused(t, c, "ENGRAM_FETCH_MAX_ANSWER_CHARS")"; internal/config/fetch_test.go:99 — "wantRefused(t, c, "ENGRAM_FETCH_PROVIDER", "firecrawl")" |  | 3 |
| A fetch call takes a URL and a question | PARTIAL | internal/egress/target.go:65 — "case len(raw) > MaxURLBytes:"; internal/server/fetch.go:179 — "if len(a.Question) > maxFetchQuestionBytes {"; internal/server/fetch_test.go:193 — "{"A URL over the bound", "https://pkg.go.dev/" + strings.Repeat("a", 2048), "q", "url", HintTooLong}," | The code applies each bound. But the only test of 'A URL over the bound' sends 2067 bytes, not the 2049 bytes the scenario names, so it does not pin the 2048-byte limit (ver-1). The other four scenarios are covered. | 3 |
| A fetch returns a reduced answer and the source facts | MET | internal/server/fetch.go:245 — "res.Answer, res.Origin, res.Notice = answer, fetchOriginExternal, fetchNotice"; internal/summarize/reduce.go:72 — "if r := []rune(s); len(r) > c.maxChars {"; internal/server/fetch_test.go:220 — "s.MediaClass != "html" \|\| s.ETag != `"v1"` \|\| s.ContentHash != "4f2c" \|\| s.FetchedAt != "2026-12-01T12:00:00Z" \|\|"; internal/server/fetch_test.go:241 — "if utf8.RuneCountInString(res.Answer) != 100 \|\| !utf8.ValidString(res.Answer) {" |  | 3 |
| The reduction treats the page as data | MET | internal/summarize/reduce.go:59 — "for i := 0; strings.Contains(text, token); i++ {"; internal/server/fetch.go:235 — "if utf8.RuneCountInString(text) > d.fetch.inputChars {"; internal/summarize/reduce_test.go:71 — "if open != closing \|\| text != page \|\| strings.Contains(page, open) {"; internal/server/fetch_test.go:266 — "if !res.Truncated \|\| !strings.Contains(r.model.last(), ">\\n"+page[:1000]+"\\n</") {" |  | 3 |
| The answer is marked as external content | MET | internal/server/connectapi.go:504 — "Enabled: r.Enabled, Answer: r.Answer, Origin: r.Origin, Notice: r.Notice,"; internal/server/fetch_test.go:228 — "if out["origin"] != "external" \|\| out["notice"] != fetchNotice \|\| out["answer"] != "the answer" {"; internal/server/connectfetch_test.go:60 — "if err != nil \|\| resp.GetOrigin() != "external" \|\| resp.GetNotice() != fetchNotice \|\| resp.GetAnswer() != "Client.Timeou" |  | 3 |
| A failed fetch names its failure and gives no answer | MET | internal/server/fetch.go:220 — "res.Failure = string(class)"; internal/fetch/builtin.go:36 — "page.Status, page.FinalURL = f.Status, f.FinalURL"; internal/server/fetch_test.go:340 — "if res.Failure != "http_error" \|\| res.Source.Status != 404 \|\| res.Answer != "" \|\| r.model.calls() != 0 {"; internal/server/fetch_test.go:365 — "if res.Failure != "reduce_failed" \|\| res.Answer != "" \|\| res.Origin != "" \|\| res.Source.ContentHash != "4f2c" \|\| res.Rec" |  | 3 |
| A fetch returns a receipt that the server signed | MET | internal/server/fetch.go:221 — "if class != egress.ClassHTTPError {"; internal/server/signedtoken.go:59 — "raw, err := base64.RawURLEncoding.Strict().DecodeString(token)"; internal/server/fetch_test.go:290 — "if !ok \|\| got != want {"; internal/server/fetchreceipt_test.go:106 — "if _, ok := s.verifyReceipt(changed); ok {"; internal/server/fetch_test.go:384 — "if res.Failure != "too_large" \|\| res.Source.Status != 200 \|\| res.Source.ContentHash != "" \|\| res.Receipt != "" {" |  | 3 |
| A fetch writes no record | MET | internal/server/fetch.go:187 — "func (d *deps) fetchSource(ctx context.Context, c caller, a fetchSourceArgs) (fetchSourceResult, error) {"; internal/server/fetch_property_test.go:69 — "st: struct{ memStore }{}, summaryQueue: sq, usageQueue: uq, receipts: testReceiptSigner(t),"; internal/server/fetch_property_test.go:85 — "if len(sq.ch) != 0 \|\| len(uq.ch) != 0 {" |  | 3 |
| Each fetch writes one audit line | MET | internal/server/fetch.go:266 — "slog.InfoContext(ctx, "fetch", "owner", c.Subj.Owner(), "host", t.Host, "outcome", outcome,"; internal/telemetry/metrics.go:121 — "layer.fetches.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", outcome)))"; internal/server/fetch_test.go:417 — "if l["owner"] != "alice" \|\| l["host"] != "pkg.go.dev" \|\| l["outcome"] != "ok" \|\| l["status"] != float64(200) \|\|"; internal/server/fetch_test.go:421 — "for _, secret := range []string{"question marker", "answer marker", "page text marker", res.Receipt} {" |  | 3 |
| The Connect fetch is a CSRF-gated call | MET | internal/server/connectcsrf.go:48 — "engramv1connect.EngramServiceFetchSourceProcedure: true,"; internal/server/connectfetch_test.go:78 — "if connect.CodeOf(err) != connect.CodePermissionDenied \|\| r.prov.calls.Load() != 0 \|\| r.model.calls() != 0 {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A fetch with an answer | cmd/engram/client_fetch_test.go: TestClientFetch/A fetch with an answer | covered | pass | 3 |
| A server with the fetch off | cmd/engram/client_fetch_test.go: TestClientFetch/A server with the fetch off | covered | pass | 3 |
| No question | cmd/engram/client_fetch_test.go: TestClientFetch/No question | covered | pass | 3 |
| A host that is not on the allowlist | cmd/engram/client_fetch_test.go: TestClientFetch/A host that is not on the allowlist | covered | pass | 3 |
| JSON output | cmd/engram/client_fetch_test.go: TestClientFetch/JSON output | covered | pass | 3 |
| Read verb row | cmd/engram/golden_test.go: TestCatalogGolden (related row of testdata/catalog.golden) | covered | pass | 3 |
| Delete row | cmd/engram/golden_test.go: TestCatalogGolden (delete row of testdata/catalog.golden, with the apply flag) | covered | pass | 3 |
| Fetch row | cmd/engram/catalog_test.go: TestCatalogFetchRow/Fetch row | covered | pass | 3 |
| An allowlisted https URL is requested | internal/egress/target_test.go: TestEgressTarget/An allowlisted https URL is requested | covered | pass | 3 |
| A host that is not on the allowlist | internal/egress/target_test.go: TestEgressTarget/A host that is not on the allowlist; internal/server/fetch_test.go: TestFetchSourceArgs/a host that is not on the allowlist | covered | pass | 3 |
| A plain http URL | internal/egress/target_test.go: TestEgressTarget/A plain http URL; internal/server/fetch_test.go: TestFetchSourceArgs/plain http | covered | pass | 3 |
| A URL with user information | internal/egress/target_test.go: TestEgressTarget/A URL with user information | covered | pass | 3 |
| A port other than 443 | internal/egress/target_test.go: TestEgressTarget/A port other than 443 | covered | pass | 3 |
| A URL that does not parse | internal/egress/target_test.go: TestEgressTarget/A URL that does not parse | covered | pass | 3 |
| Case and a trailing dot | internal/egress/target_test.go: TestEgressTarget/Case and a trailing dot | covered | pass | 3 |
| A subdomain is a different host | internal/egress/target_test.go: TestEgressTarget/A subdomain is a different host | covered | pass | 3 |
| A wildcard entry | internal/config/fetch_test.go: TestEgressSettings/A wildcard entry | covered | pass | 3 |
| An entry that is not canonical | internal/config/fetch_test.go: TestEgressSettings/An entry that is not canonical | covered | pass | 3 |
| An IP literal entry | internal/config/fetch_test.go: TestEgressSettings/An IP literal entry | covered | pass | 3 |
| A redirect to an allowlisted host | internal/egress/egress_test.go: TestEgressRedirects/A redirect to an allowlisted host | covered | pass | 3 |
| A redirect to a host that is not on the allowlist | internal/egress/egress_test.go: TestEgressRedirects/A redirect to a host that is not on the allowlist | covered | pass | 3 |
| A redirect to plain http | internal/egress/egress_test.go: TestEgressRedirects/A redirect to plain http | covered | pass | 3 |
| Four redirect hops | internal/egress/egress_test.go: TestEgressRedirects/Four redirect hops | covered | pass | 3 |
| An allowlisted host resolves to loopback | internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to loopback | covered | pass | 3 |
| An allowlisted host resolves to the cloud metadata address | internal/egress/egress_test.go: TestEgressBlockedAddress/An allowlisted host resolves to the cloud metadata address | covered | pass | 3 |
| A slow answer | internal/egress/egress_test.go: TestEgressBounds/A slow answer | covered | pass | 3 |
| A body over the bound | internal/egress/egress_test.go: TestEgressBounds/A body over the bound | covered | pass | 3 |
| A body at the bound | internal/egress/egress_test.go: TestEgressBounds/A body at the bound | covered | pass | 3 |
| The headers of a request | internal/egress/egress_test.go: TestEgressHeaders/The headers of a request | partial | pass | 3 |
| A 404 answer | internal/egress/egress_test.go: TestEgressFailureClass/A 404 answer | covered | pass | 3 |
| A refused connection | internal/egress/egress_test.go: TestEgressFailureClass/A refused connection | covered | pass | 3 |
| The hash ignores white space layout | internal/egress/content_test.go: TestEgressContent/The hash ignores white space layout; TestPropertyContentHash | covered | pass | 3 |
| A PDF answer | internal/egress/content_test.go: TestEgressContent/A PDF answer | covered | pass | 3 |
| A fetch call on a server with the default configuration | internal/server/fetch_test.go: TestFetchDisabled/A fetch call on a server with the default configuration | covered | pass | 3 |
| The Connect lane on a server with the default configuration | internal/server/connectfetch_test.go: TestFetchSourceConnect/The Connect lane on a server with the default configuration | covered | pass | 3 |
| A host that the empty default allowlist does not hold | internal/server/fetch_test.go: TestFetchDisabled/A host that the empty default allowlist does not hold | covered | pass | 3 |
| A rejected input on a server with the default configuration | internal/server/fetch_test.go: TestFetchDisabled/A rejected input on a server with the default configuration | covered | pass | 3 |
| An unknown provider | internal/config/fetch_test.go: TestFetchSettings/An unknown provider | covered | pass | 3 |
| The built-in provider with no summary model | internal/config/fetch_test.go: TestFetchSettings/The built-in provider with no summary model | covered | pass | 3 |
| The built-in provider with no allowlist | internal/config/fetch_test.go: TestFetchSettings/The built-in provider with no allowlist | covered | pass | 3 |
| A bound out of its range | internal/config/fetch_test.go: TestFetchSettings/A bound out of its range | covered | pass | 3 |
| No question | internal/server/fetch_test.go: TestFetchSourceArgs/No question | covered | pass | 3 |
| A blank question | internal/server/fetch_test.go: TestFetchSourceArgs/A blank question | covered | pass | 3 |
| A question over the bound | internal/server/fetch_test.go: TestFetchSourceArgs/A question over the bound | covered | pass | 3 |
| An empty URL | internal/server/fetch_test.go: TestFetchSourceArgs/An empty URL | covered | pass | 3 |
| A URL over the bound | internal/server/fetch_test.go: TestFetchSourceArgs/A URL over the bound | partial | pass | 3 |
| A documentation page answers the question | internal/server/fetch_test.go: TestFetchSource/A documentation page answers the question | covered | pass | 3 |
| A long model answer | internal/server/fetch_test.go: TestFetchSource/A long model answer | covered | pass | 3 |
| A long model answer of multi-byte characters | internal/server/fetch_test.go: TestFetchSource/A long model answer of multi-byte characters | covered | pass | 3 |
| A page that holds a fence close and an instruction | internal/summarize/reduce_test.go: TestReduceFence/A page that holds a fence close and an instruction | covered | pass | 3 |
| A page over the input bound | internal/server/fetch_test.go: TestFetchSource/A page over the input bound | covered | pass | 3 |
| The external mark on the MCP lane | internal/server/fetch_test.go: TestFetchSource/The external mark on the MCP lane | covered | pass | 3 |
| The external mark on the Connect lane | internal/server/connectfetch_test.go: TestFetchSourceConnect/The external mark on the Connect lane | covered | pass | 3 |
| A page that answers 404 | internal/server/fetch_test.go: TestFetchSourceFailures/A page that answers 404 | covered | pass | 3 |
| A PDF answer | internal/server/fetch_test.go: TestFetchSourceFailures/A PDF answer | covered | pass | 3 |
| The summary model is down | internal/server/fetch_test.go: TestFetchSourceFailures/The summary model is down | covered | pass | 3 |
| A blocked address | internal/server/fetch_test.go: TestFetchSourceFailures/A blocked address | covered | pass | 3 |
| A receipt for a successful fetch | internal/server/fetch_test.go: TestFetchSource/A receipt for a successful fetch | covered | pass | 3 |
| A receipt that a client changed | internal/server/fetchreceipt_test.go: TestFetchReceipt/A receipt that a client changed | covered | pass | 3 |
| A failure with no answer from the source | internal/server/fetch_test.go: TestFetchSourceFailures/A failure with no answer from the source | covered | pass | 3 |
| A body over the bound | internal/server/fetch_test.go: TestFetchSourceFailures/A body over the bound | covered | pass | 3 |
| A receipt for a 404 answer | internal/server/fetch_test.go: TestFetchSourceFailures/A receipt for a 404 answer | covered | pass | 3 |
| A store after a series of fetch calls | internal/server/fetch_property_test.go: TestPropertyFetchWritesNothing | covered | pass | 3 |
| The audit line of a successful fetch | internal/server/fetch_test.go: TestFetchAudit/The audit line of a successful fetch | covered | pass | 3 |
| A cookie caller with no CSRF token | internal/server/connectfetch_test.go: TestFetchSourceConnect/A cookie caller with no CSRF token | covered | pass | 3 |

### Not run

None.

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

## Dropped

None.

## Lens notes

- verify: Task 9.1 is open, and its only step is this review, so it is not an open-task finding.
- verify: Only fetch is open-world: internal/surfaces/toolclass_test.go TestEveryOperationIsClosedWorld asserts OpenWorld true for fetch_source alone, and catalog.golden holds one open_world true row.
- verify: internal/egress/egress.go Get never closes resp.Body on the http_error, too_large and success paths: it only calls httpdrain.Drain, whose doc says the caller must still close the body. The http.Client Timeout timer frees the connection at ENGRAM_EGRESS_TIMEOUT, so the leak is bounded. A deferred resp.Body.Close() after Do fixes it.
- verify: After too_large, Get drains up to 64 KiB more of the body. That goes past the spec's 'stop the read one byte past the bound', but D3 sanctions it ('Each exit drains with httpdrain.Drain'), and the drained bytes are discarded.
- verify: TestEgressBlockedAddress uses IP-literal hosts with TestAllowlist rather than the resolver stub that task 2.4 names. The dial-time Control path still runs, so the wiring and the blocked_address mapping are tested (D16).
- verify: Task 9.1 (this implementation review) is open by design. It is the review task, so it gets no open-task finding.
- verify: Invariants I3 (target.go, FuzzEgressTarget) and I6 (content.go, TestPropertyContentHash): both the enforcement and the test exist at head. checkRedirect in egress.go applies the target.go checks on each hop.
- verify: All verification runs passed (0 failed), including TestEgressTarget, FuzzEgressTarget, the four seam tests, TestEgressBlockedAddress, TestEgressContent and TestPropertyContentHash, and TestEgressSettings.
- verify: Task 9.1 (the implementation review) is open; it is the review itself, so no open-task finding.
- verify: TestFetchDisabled runs with a nil fetcher rather than the counting provider and model that D16 names. With a nil fetcher, a call past the switch would panic, so the test still fails if the switch leaks. Once #1108 makes fetchEnabled depend on a flag as well as a non-nil fetcher, it needs a counting provider.
- verify: Receipt, CSRF, audit and fence checks were read in signedtoken.go (strict decode, CR/LF refusal, hmac.Equal), connectcsrf.go (FetchSource in csrfWriteProcedures), and the auditFetch and reduce.go code. Startup runs Config.Validate through loadAndValidate in tools.go.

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
| R-19 | 3 | 3 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"`internal/summarize/summarize.go`, which draws again while the text holds the token."] | fixed | 6fd12df3457d86e8903ec62effc8fc1cac0c4020 | 3 |  | severity? should-fix 0.72 | I5 says summarize.go enforces it, but that file only holds the pageToken field and its default. The loop that draws again while the page text holds the token is in internal/summarize/reduce.go, a file that the design never names. |
| R-20 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/egress/egress_test.go",64] | fixed | b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | The scenario 'The headers of a request' names the fetch tool's User-Agent engram-fetch. TestEgressHeaders never runs the fetch tool: it passes the literal engram-fetch to egress.New itself and asserts it back, so it proves only that egress forwards whatever User-Agent it is given. fetcherFromConfig passes fetchUserAgent to egress.New, and no test fails if that argument changes. |
| R-21 | 3 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D3: The guard is `github.com/doyensec/safeurl`"],"The test seam is an `egress.Options` struct with `TestAllowedCIDRs`, `TestPorts`, `TestRootCAs` and `TestHosts`."] | fixed | 6fd12df3457d86e8903ec62effc8fc1cac0c4020 | 3 |  |  | D3 makes the test seam an egress.Options struct with four fields, including TestHosts. egress.Options at head has only TestAllowedCIDRs, TestPorts and TestRootCAs. The allowlist part of the seam is a separate exported constructor, TestAllowlist, and design.md records no deviation. Issue #1094 is planned against D3 as written. |
| R-22 | 3 | 3 | should-fix | in-change | false-test | ["path","internal/server/fetch_test.go",193] | fixed | b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | The scenario 'A URL over the bound' names a URL of 2049 bytes, but its only test sends 2067 bytes (19-byte prefix plus 2048). A bound anywhere from 2049 to 2066 bytes would pass it, and no test accepts a URL of exactly 2048 bytes. FuzzFetchSourceArgs checks only that an accepted URL is at most 2048 bytes, and its seeds sit at 2059 bytes, so it does not pin the edge either. |
| R-23 | 3 | 3 | should-fix | in-change | drift | ["artifact",["design.md","D16: Test kinds"],"The generator draws a sequence of fetch calls with valid and rejected inputs."] | fixed | b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | D16 says the property draws rejected inputs as well as valid ones, and that the scripted model draws success or failure. TestPropertyFetchWritesNothing draws only valid URLs and non-blank questions, treats any error as a failure, and never sets the model down. The scenario's 'fail the reduction' and 'are rejected' branches never run. No deviation is recorded. |
| R-24 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A request carries no credentials"] | fixed | b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | the requirement 'A request carries no credentials' is PARTIAL: Cookie and Authorization absence hold and are tested. The fetch tool's User-Agent engram-fetch is set by fetcherFromConfig, but TestEgressHeaders supplies that value itself and never runs the fetch tool's wiring, so the scenario's User-Agent clause is untested (ver-1). |
| R-25 | 3 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"A fetch call takes a URL and a question"] | fixed | b6f2f34319537f366ef581657a766981aefaa701 | 3 |  |  | the requirement 'A fetch call takes a URL and a question' is PARTIAL: The code applies each bound. But the only test of 'A URL over the bound' sends 2067 bytes, not the 2049 bytes the scenario names, so it does not pin the 2048-byte limit (ver-1). The other four scenarios are covered. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 325ad043204f3c5407f2819a215dccdd178785b6 |
| Taskfile.yaml | dd4d3efb35c8f9c2a2d350cfc8059850eb8cb608 |
| charts/engram/templates/_helpers.tpl | 840f69482456e000627b488509095e6c9ae98eab |
| charts/engram/values.yaml | 364ed1e9e2a790cbaf80efa487a7b09701ae53cc |
| cmd/engram/catalog_test.go | b994909c30d250032258f67f6627c668713d5bfa |
| cmd/engram/client_fetch.go | 31cb005aede12726772ca403b1109c0c2a2d52a0 |
| cmd/engram/client_fetch_test.go | f26bf02b9f536de49e5e1133d16aada982607a69 |
| cmd/engram/clienttest_test.go | edfa05ebe8e94aa10a96a91703792114107ce634 |
| cmd/engram/cmdwalk_test.go | 07cf808919e0b2c5bba6bfd25962579f58284fc5 |
| cmd/engram/operator_output_test.go | 56fa1958d6f74cbbab6eec078e69ea032317284a |
| cmd/engram/testdata/catalog.golden | 1e90cb8437173fad6a59aac05d52ac390b7b5014 |
| cmd/engram/testdata/help.golden | 89a3197f0fa15a8fcbd378b1c3cf29b2bca60c94 |
| docs-site/src/content/docs/guides/cli.md | b49bf79868fd0633889c523617596a71d8adcf58 |
| docs-site/src/content/docs/guides/configure.md | efbd7504837605c5c05e51ef06249ce9c0ef4af3 |
| docs-site/src/content/docs/reference/tools.md | 26c574efa2645e5c9506d3e09975456f633437ad |
| gen/go/engram/v1/engram.pb.go | 722e047ed1bd59085bef481998916c7a8bf786cf |
| gen/go/engram/v1/engramv1connect/engram.connect.go | 29a413d66ea77960d5d24561a0033938190eb610 |
| gen/ts/engram/v1/engram_pb.ts | 7e3f2b3149959799020686d69efa90add6c84232 |
| go.mod | 71a0d572cfca975c5bcc2fcc3291ba38cf400b33 |
| go.sum | e26cd0d70ffd21fa47f39ed1c9ec51b97bbf88db |
| internal/config/config.go | 7ab82c2a8535ac6bce3a2000a1c87ae6e9cabdf6 |
| internal/config/fetch.go | 18e4fcb68cafe4f6d480bfcd7889995d90656c22 |
| internal/config/fetch_test.go | 649db93cd17ce58d7c2f6bf6d853acd450af6215 |
| internal/config/registry.go | 5475c77c76e5186d8df59e27300657b5fcc57d0c |
| internal/config/validate.go | 0591fa5cc7a25fddd24a3f9390f1197417efa9e7 |
| internal/e2e/boot_test.go | 190dfef4f68f054a56b2ceacfa43951d8c63aab4 |
| internal/egress/content.go | cfaf4d76273c49b8a8cdc7808949996072879e7c |
| internal/egress/content_test.go | 639ae41b06a8fe6085ab70b4709ed39a74acdd72 |
| internal/egress/egress.go | de9f0a04539f4c69d2506c6a62271129030402d5 |
| internal/egress/egress_test.go | 58d5b7bbd6e3281d3a2fbf24120a2434f21cedc0 |
| internal/egress/target.go | a94fee90606840944f1db6e773f68d8f3320413a |
| internal/egress/target_test.go | 32fbb3cf93318c1b1ae284967718fb91ad017a53 |
| internal/fetch/builtin.go | f5e4fc9eccbfebbb191604a93018d79783844188 |
| internal/fetch/fetch.go | 4683d9d879cb91eb76751594d00fe9762c4092b6 |
| internal/server/connectapi.go | 3434052038af7b223577660f2d9c92f530d82f7e |
| internal/server/connectcsrf.go | efa82117d27400f9318e6542325e86f354f89ad2 |
| internal/server/connectcsrf_test.go | 8f8424b9a72e34a57ad109e4229fcdac16fc92ff |
| internal/server/connectfetch_test.go | 86f1250e2aabc8e45830a2b66865b9632424f5d5 |
| internal/server/consent.go | 91b1b7e57fcf5073eacdb030df0ada3c09a0c574 |
| internal/server/consent_test.go | da46ef366e089ac25765d9ff77006e09db0f8c48 |
| internal/server/fetch.go | 4791493b0808c5a71260ff6ffdea8c3b089a268e |
| internal/server/fetch_property_test.go | d848565c61911b5d70fcdc2185f603a4a9d27b50 |
| internal/server/fetch_test.go | 2ade36b759beca94a32303e2c32c34f1b4276d0f |
| internal/server/fetchreceipt.go | e551a8a1082948b056f4849a7b58c53d5112c701 |
| internal/server/fetchreceipt_test.go | 844fa1cf556c70e3bd90fb6ed2dff23d82f4786f |
| internal/server/model_derived_test.go | 4283a53ed945844d868d683cd508c5b61a9eefb6 |
| internal/server/registertools_test.go | 74b48ac579c8c1580ae3575af808e1a48c4544dc |
| internal/server/signedtoken.go | 9308e71252505337f5300bd1dd5d95c359dbe7e7 |
| internal/server/toolannotations_test.go | d560aa37399e790214cc78e9cfb91f75616cb9e3 |
| internal/server/tools.go | a70adf3301a801c00e9a25a24d37cb1448070960 |
| internal/skills/data/discovering/SKILL.md | 4e9275beeb6f682f2ae9f5169a3f644a9bbac9bc |
| internal/summarize/reduce.go | 3e4304a9d62b334f9b5618c844f08a12bbac4f74 |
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
| openspec/changes/discovery-engram-fetch/design.md | c44d67ae6f7d4f6a574e47200aecf682289e3975 |
| openspec/changes/discovery-engram-fetch/proposal.md | 38226bf6dcf2767032b0cc64c9075e2dd5a1ff22 |
| openspec/changes/discovery-engram-fetch/specs/cli-memory-verbs/spec.md | 33cbaa295d69024ea8ced2674e55fc9c47286de0 |
| openspec/changes/discovery-engram-fetch/specs/outbound-guard/spec.md | 20622ab042618c844eaf0bcdf1da1a223fd2f933 |
| openspec/changes/discovery-engram-fetch/specs/source-fetch/spec.md | 03087c71274617712171b6a494812fa855ca8106 |
| openspec/changes/discovery-engram-fetch/tasks.md | sha256:637749bff96a6a783989331ca11e3aa058e17782156aa12e81bbc204e4346384 |
| openspec/review.json | absent |
| proto/engram/v1/engram.proto | 2f94143bdfb7f3c079964deb470d5edb1a81cc58 |
| skill/engram/skills/discovering/SKILL.md | 4e9275beeb6f682f2ae9f5169a3f644a9bbac9bc |
| ui/src/lib/gen/engram/v1/engram_pb.ts | 7e3f2b3149959799020686d69efa90add6c84232 |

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
