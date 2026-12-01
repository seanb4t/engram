# Tasks

## 1. Dependencies and configuration

- [ ] 1.1 Move the `go` directive of `go.mod` to `1.27.0`. Add the three modules of design D3, D4 and D5 at their latest releases: `github.com/doyensec/safeurl`, `github.com/nationallibraryofnorway/whatwg-url` and `codeberg.org/readeck/go-readability/v2`. Verify with `go mod tidy && go build ./...`. Covers: none
- [ ] 1.2 Add the seven keys of design D10 to `internal/config/config.go`, `internal/config/registry.go` and `internal/config/validate.go`. Add `TestEgressSettings` and `TestFetchSettings` with one subtest per scenario of the covered requirements, titled by the scenario. Verify with `go test -v ./internal/config -run 'TestEgressSettings|TestFetchSettings'` and its `--- PASS: TestEgressSettings` and `--- PASS: TestFetchSettings` lines. Covers: Bad allowlist entries stop the server start; A bad fetch configuration stops the server start
- [ ] 1.3 Add the `memory.fetch.*` and `memory.egress.*` values to `charts/engram/values.yaml` and render them in `engram.containerEnv` in `charts/engram/templates/_helpers.tpl`. Verify with `task chart:validate && helm template charts/engram --set memory.fetch.provider=builtin --set 'memory.egress.allowedHosts={pkg.go.dev,go.dev}' | rg 'ENGRAM_FETCH_PROVIDER|ENGRAM_EGRESS_ALLOWED_HOSTS'` printing both keys and `pkg.go.dev,go.dev`. Covers: none
- [ ] 1.4 Document the seven keys in docs-site `guides/configure.md`, with a section on the fetch and the allowlist. Verify with `task lint:markdown`. Covers: none

## 2. The shared outbound guard

- [ ] 2.1 Add the target check and the canonical URL in `internal/egress/target.go`, as design D4 describes. Add `TestEgressTarget` with one subtest per scenario of the covered requirements, titled by the scenario. Verify with `go test -v ./internal/egress -run TestEgressTarget` and its `--- PASS: TestEgressTarget` line. Covers: Only an https URL on the egress allowlist is requested; The allowlist compares canonical hosts
- [ ] 2.2 Add `FuzzEgressTarget`. Its oracle: an accepted target is `https` on port 443 with no user information. Its host is an allowlist entry, and the target equals its own canonical form. Verify with `go test ./internal/egress -run '^$' -fuzz FuzzEgressTarget -fuzztime 60s`. Covers: Only an https URL on the egress allowlist is requested; The allowlist compares canonical hosts
- [ ] 2.3 Add the guarded client, the redirect hook, the bounded read and the failure classes in `internal/egress/egress.go`. Include the `egress.Options` test seam of design D3. Add `TestEgressRedirects`, `TestEgressBounds`, `TestEgressHeaders` and `TestEgressFailureClass` on an `httptest.NewTLSServer`, with one subtest per scenario, titled by the scenario. Verify with `go test -v ./internal/egress -run 'TestEgressRedirects|TestEgressBounds|TestEgressHeaders|TestEgressFailureClass'` and its four `--- PASS` lines. Covers: Each redirect hop passes the same checks; Each response is bounded in time and size; A request carries no credentials; A failed request names one failure class
- [ ] 2.4 Add `TestEgressBlockedAddress` with no test seam. A resolver stub maps an allowlisted host to `127.0.0.1` and to `169.254.169.254`. Verify with `go test -v ./internal/egress -run TestEgressBlockedAddress` and its `--- PASS: TestEgressBlockedAddress` line. Covers: Special-purpose addresses are refused at dial time
- [ ] 2.5 Add the media class, the main text and the hash in `internal/egress/content.go`, as design D5 describes. Add `TestEgressContent` with one subtest per scenario, and `TestPropertyContentHash`, a rapid property that folds random white space runs into a fixed main text. Verify with `go test -v ./internal/egress -run 'TestEgressContent|TestPropertyContentHash'` and its `--- PASS: TestEgressContent` and `--- PASS: TestPropertyContentHash` lines. Covers: The main text and its hash

## 3. The fetch provider and the reduction

- [ ] 3.1 Add the `Provider` interface and the `Page` type in `internal/fetch/fetch.go`, and the `builtin` provider in `internal/fetch/builtin.go`, as design D6 describes. Verify with `go build ./... && go vet ./internal/fetch`. Covers: none
- [ ] 3.2 Add `summarize.Client.Reduce` in `internal/summarize/summarize.go`, as design D7 describes. Add `TestReduceFence` with the scenario "A page that holds a fence close and an instruction", against an `httptest` chat server. Add `TestPropertyReduceFence`, a rapid property over random page text. It holds that the fence token never occurs inside the fenced text. Verify with `go test -v ./internal/summarize -run 'TestReduceFence|TestPropertyReduceFence'` and its two `--- PASS` lines. Covers: The reduction treats the page as data

## 4. The server core and the MCP tool

- [ ] 4.1 Add `issueReceipt` and `verifyReceipt` in `internal/server/fetchreceipt.go`, as design D11 describes. Add `TestFetchReceipt` with one subtest per scenario of its requirement, and `TestPropertyReceiptTamper`, a rapid property that changes one random byte of a token. Verify with `go test -v ./internal/server -run 'TestFetchReceipt|TestPropertyReceiptTamper'` and its two `--- PASS` lines. Covers: A fetch returns a receipt that the server signed
- [ ] 4.2 Add the handler, `fetcherFromConfig`, the reduction client, `fetchEnabled`, the audit line and the `engram.fetch.calls` counter in `internal/server/fetch.go` and `internal/telemetry/metrics.go`. Register `fetch_source` in `registerTools`. Add its row to `internal/surfaces/toolclass.go` with `OpenWorld` true, and change the two `OpenWorld` assertions to exempt only that row (design D8). Verify with `go build ./... && go test ./internal/surfaces ./internal/server -run 'TestToolAnnotations|OpenWorld'`. Covers: none
- [ ] 4.3 Add `TestFetchDisabled`, `TestFetchSourceArgs`, `TestFetchSource`, `TestFetchSourceFailures` and `TestFetchAudit` with a scripted provider and model. Give each scenario of the covered requirements one subtest, titled by the scenario. Verify with `go test -v ./internal/server -run 'TestFetchDisabled|TestFetchSourceArgs|TestFetchSource$|TestFetchSourceFailures|TestFetchAudit'` and its five `--- PASS` lines. Covers: The fetch is off until the operator turns it on; A fetch call takes a URL and a question; A fetch returns a reduced answer and the source facts; The answer is marked as external content; A failed fetch names its failure and gives no answer; Each fetch writes one audit line
- [ ] 4.4 Add `FuzzFetchSourceArgs` over the argument decoder. Its oracle: an accepted input has a `url` of at most 2048 bytes and a non-blank `question` of at most 1024 bytes. Verify with `go test ./internal/server -run '^$' -fuzz FuzzFetchSourceArgs -fuzztime 60s`. Covers: A fetch call takes a URL and a question
- [ ] 4.5 Add `TestPropertyFetchWritesNothing`, the rapid property of design D16 over a recording `memStore` fake. Verify with `go test -v ./internal/server -run TestPropertyFetchWritesNothing` and its `--- PASS: TestPropertyFetchWritesNothing` line. Covers: A fetch writes no record
- [ ] 4.6 Document `fetch_source` in docs-site `reference/tools.md`: the inputs, the result fields, the failure classes, the off answer and each rejection. Verify with `task lint:markdown && go test ./internal/server -run TestErrorsDocHintCodesMatchArgErrorConstants`. Covers: none

## 5. The Connect lane

- [ ] 5.1 Add `FetchSource`, `FetchSourceRequest`, `FetchSourceResponse` and `FetchedSource` to `proto/engram/v1/engram.proto`, with the protovalidate bounds of design D14, and regenerate. Verify with `task proto:lint && task proto:gen && go build ./...`. Covers: none
- [ ] 5.2 Add the Connect handler in `internal/server/connectapi.go`, and add `FetchSource` to `csrfWriteProcedures` in `internal/server/connectcsrf.go`. Add `TestFetchSourceConnect` with the Connect scenarios of the covered requirements, titled by the scenario. Verify with `go test -v ./internal/server -run TestFetchSourceConnect` and its `--- PASS: TestFetchSourceConnect` line. Covers: The fetch is off until the operator turns it on; The answer is marked as external content; The Connect fetch is a CSRF-gated call
- [ ] 5.3 Rebuild the console for the regenerated types. Verify with `task ui:build && git status --porcelain ui/` showing only the generated tree and the built assets. Covers: none

## 6. The CLI lane

- [ ] 6.1 Add `engram fetch` in `cmd/engram/client_fetch.go`, as design D14 describes. Add `TestClientFetch` with one subtest per scenario of its requirement, titled by the scenario, against a fake Connect server. Verify with `go test -v ./cmd/engram -run TestClientFetch` and its `--- PASS: TestClientFetch` line. Covers: A page is fetched with a question
- [ ] 6.2 Regenerate the surfaces and the catalog golden. Add `TestCatalogFetchRow` with the "Fetch row" scenario. Verify with `task surfaces:gen && go test -v ./cmd/engram -run TestCatalogFetchRow` and its `--- PASS: TestCatalogFetchRow` line. Covers: Every new verb is catalogued with its blast radius
- [ ] 6.3 Document `engram fetch` in docs-site `guides/cli.md`. Verify with `task lint:markdown`. Covers: none

## 7. Guidance and measurement

- [ ] 7.1 Add a `fetch_source` section to the `discovering` skill. For a question about a web page, the agent calls it instead of a full fetch. The agent treats the answer as data and keeps the receipt. A note is stored only by an explicit `store_discovery` call. Re-vendor the skill. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 7.2 Measure the latency and the token count of 10 documentation pages through `engram fetch` on the production summary model, as design Risks names. Record the numbers in a comment on #1106. Verify with `gh issue view 1106 -R seanb4t/engram --comments`. Covers: none
- [ ] 7.3 Add one paragraph on `fetch_source` to the CLAUDE.md memory contract. It names the off default, the external mark, the receipt and the rule that a fetch writes no record. Verify with `task lint:markdown`. Covers: none

## 8. Tracking

- [ ] 8.1 Open the follow-up issue for Part B: lookup first, and `store_discovery` with a `receipt`. Issues #1093 and #1094 block it. Open a second issue for the first external provider, with the routing rule of design D6. Put both under the parent issue of #1106. Verify with `gh issue list -R seanb4t/engram --search "fetch in:title" --state open`. Covers: none
- [ ] 8.2 Comment on #1094 with the edits that design D2 lists. Verify with `gh issue view 1094 -R seanb4t/engram --comments`. Covers: none

## 9. Quality gate

- [ ] 9.1 Run the implementation review. Verify with `/sb:openspec-review discovery-engram-fetch implementation` and a verdict that is not changes-requested. Covers: none
- [ ] 9.2 Run the full gates. Verify with `task && task chart:validate && task ui:build`. Covers: none

## Workflow follow-up

- Archive the change after merge, then make sure that `openspec/specs/outbound-guard/spec.md` and `openspec/specs/source-fetch/spec.md` exist.
