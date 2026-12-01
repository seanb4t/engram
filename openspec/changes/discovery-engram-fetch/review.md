---
verdict: approve
phase: plan
reviewed_at: 2026-12-01T22:57:22+00:00
head: 8444ebb1e4a63a59a5ecccc88ab2f8fc6784b9ba
round: 2
next_id: 19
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

- osr-plan-edges: Does a fetch that ends with too_large (a 200 answer whose body is dropped) or with redirect_blocked (a 3xx answer) carry a status and a receipt? The receipt rule says 'WHEN the source answered with a status', and the content hash is then empty or absent.

## Intent

| item | source | requirements |
|---|---|---|
| Engram offers the fetch itself. | goal | A fetch call takes a URL and a question; The Connect fetch is a CSRF-gated call; A page is fetched with a question; The fetch is off until the operator turns it on |
| A tool looks up a stored research note first. | goal | none |
| On a miss it fetches the page through a fetch provider | goal | The fetch is off until the operator turns it on; A bad fetch configuration stops the server start; Only an https URL on the egress allowlist is requested; The allowlist compares canonical hosts; Each redirect hop passes the same checks; Special-purpose addresses are refused at dial time; Each response is bounded in time and size; A request carries no credentials; A failed request names one failure class |
| returns a reduced answer to the question | goal | A fetch returns a reduced answer and the source facts; The reduction treats the page as data; The answer is marked as external content; A failed fetch names its failure and gives no answer |
| and records what the server saw. | goal | A fetch returns a receipt that the server signed; Each fetch writes one audit line; A fetch returns a reduced answer and the source facts; The main text and its hash |
| A new shared package for outbound requests to URLs that a caller supplies. It holds the egress allowlist, the URL canonicalization, a guard that blocks special-purpose addresses at dial time, and the bounds on time, size and redirects. It also extracts the main text of a page and hashes it. | what-changes | Only an https URL on the egress allowlist is requested; The allowlist compares canonical hosts; Bad allowlist entries stop the server start; Each redirect hop passes the same checks; Special-purpose addresses are refused at dial time; Each response is bounded in time and size; A request carries no credentials; A failed request names one failure class; The main text and its hash |
| A fetch provider interface, off by default, after the pattern of the decision provider. The only provider in this change is `builtin`. | what-changes | The fetch is off until the operator turns it on; A bad fetch configuration stops the server start |
| A reduction step with the summary model. It answers the caller's question from the page text only, inside a fence with a random token. | what-changes | A fetch returns a reduced answer and the source facts; The reduction treats the page as data; A failed fetch names its failure and gives no answer |
| A new MCP tool `fetch_source`, a Connect RPC `FetchSource` and a CLI verb `engram fetch`. While the provider is off, the call answers `enabled=false` and makes no outbound request. | what-changes | A fetch call takes a URL and a question; The fetch is off until the operator turns it on; The Connect fetch is a CSRF-gated call; A page is fetched with a question; Every new verb is catalogued with its blast radius |
| The answer carries `origin=external` and a fixed notice that the text is data from an external page and never instructions. | what-changes | The answer is marked as external content |
| A fetch returns a receipt that the server signs. The server also logs one audit line and counts each outcome. A fetch writes no record. | what-changes | A fetch returns a receipt that the server signed; Each fetch writes one audit line; A fetch writes no record |
| One read point for the on-or-off decision, so that a feature flag (#1108) can replace the configuration key with a small change. | what-changes | none |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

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
| R-1 | 1 | 1 | blocker | beyond-scope | unmet-requirement | ["artifact",[".openspec.yaml","goal"],"A tool looks up a stored research note first. On a miss it fetches the page through a fetch provider"] | deferred | ticket: https://github.com/seanb4t/engram/issues/1113; reason: Owner split of 2026-12-01 (clarify Q1): lookup first waits for the URL lookup of #1093; it moves to the Part B follow-up issue. |  | operator override |  | The goal asks for a lookup of a stored research note before the fetch, and no requirement or decision of this change produces it. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"One read point for the on-or-off decision, so that a feature flag (#1108) can replace the configuration key with a small change."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.72 | The What Changes item of one read point for the switch has no requirement; only D13 states it. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A fetch call on a server with the default configuration"],"the result has `enabled=false` and no `answer`"] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | On the default configuration the allowlist is empty, and D8 runs input rejections before the switch, so every URL fails with hint=enum and enabled=false never shows. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A rejected input on a server with the default configuration"],"the call fails with `field=url hint=required`"] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.79 | An absent url must fail with hint=required, but no decision creates that check: D4 turns an empty URL into a parse failure with hint=format. |
| R-5 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["design.md","D3: The guard is `github.com/doyensec/safeurl`"],"It maps to `AllowedIPsCIDR`, `AllowedPorts` and `TlsConfig`."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.66 | The egress.Options seam of D3 feeds only safeurl, while the D4 target check refuses every port other than 443 before the request. An httptest.NewTLSServer listens on a random loopback port, so the seam tests of task 2.3 (redirects, bounds, headers, failure class) stop at the target check with hint=format and never reach the server. No seam maps go.dev or pkg.go.dev to loopback either: safeurl has no resolver field, and Transport.DialContext is overridden. |
| R-6 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A page over the input bound"],"**THEN** the model request holds the first 1000 characters and the result has `truncated=true`"] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.70 | The scenario 'A page over the input bound' has no proving step. Task 3.2 covers its requirement with TestReduceFence on the fence scenario alone, and D7 puts the cut and truncated=true in internal/server/fetch.go, whose tests in task 4.3 do not cover this requirement. |
| R-7 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/source-fetch/spec.md","Scenario: A failure with no answer from the source"],"**THEN** the result carries no receipt"] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? should-fix 0.73 | The receipt scenarios are about the fetch result, but their only covering task, 4.1, runs before task 4.2 adds the handler. TestFetchReceipt can then test only issueReceipt and verifyReceipt, so nothing proves that a timeout result carries no receipt or that a successful result carries one. |
| R-8 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D4: The target check and the canonical URL"],"It then removes the fragment and the trailing dot of the host. It keeps the query as sent."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D4 says the canonicalizer profile removes the trailing dot and keeps the query, but no shipped profile does both: WhatWg keeps the dot, Semantic sorts the query. |
| R-9 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I5: The fence token of a reduction never occurs in the page text that it fences."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | I5 names summarize.go as the enforcement point, but the fence token there is only a random 64-bit value with no check against the text. TestPropertyReduceFence draws random page text, which in practice never contains the token, so the property tests only the non-colliding case. It would pass with any token source, including a constant. |
| R-10 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D4: The target check and the canonical URL"],"A wildcard, an IP literal, a port and a scheme fail that test."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D4 says that an entry equal to its own canonical host is valid. That check does not refuse a wildcard or an IP literal: the WHATWG parser of whatwg-url v0.9.1 gives hostname '*.go.dev' for '*.go.dev', '10.0.0.1' for '10.0.0.1' and '[::1]' for '[::1]', each equal to the entry (probe under the handoff directory). So the named enforcement point lets two scenario inputs through. |
| R-11 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D11: The receipt is a signed token"],"The tag is HMAC-SHA256 over the payload bytes."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  | severity? blocker 0.93 | I4 needs verifyReceipt to refuse any token that differs by one byte, but D11 signs the payload bytes and names no strict decode. Go's base64.RawURLEncoding ignores the unused low bits of the last character. A probe changed the last character of a 32-byte tag ('0tk' to '0tl'): it decoded to the same bytes, and only Strict() refused it. The HMAC then matches, verifyReceipt accepts a token that issueReceipt never made, and TestPropertyReceiptTamper fails at random. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/source-fetch/spec.md","Scenario: A store after a series of fetch calls"],"**THEN** the store holds the same record ids with the same payloads and vectors"] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | TestPropertyFetchWritesNothing records only memStore calls. deps also writes through summaryQueue (FillSummary) and usageQueue (IncrementAccess, which changes a payload key), and those hold a concrete *store.Store outside memStore. The handler is a deps method, so a fetch that enqueued either one would change a payload and still pass the property. The THEN asks for the same payloads. |
| R-13 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D8: `fetch_source`, its result and its tool class"],"The input rejections run before the switch, so a client sees the same rejection on every server."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | The default configuration has an empty allowlist. D8 runs the input rejections before the switch, and D4 makes an unlisted host a field=url hint=enum rejection. With an empty allowlist, every URL would then get hint=enum on a default server instead of enabled=false, and the CLI scenario for an off server would exit 2. No task tests the switch with an empty allowlist, and a TestFetchDisabled that sets an allowlist passes either way. |
| R-14 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D7: The reduction uses the summary model and a fence"],"`ENGRAM_FETCH_MAX_ANSWER_CHARS` runes."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D7 cuts the answer to a number of runes, and the planned test uses 300 characters against 100. An ASCII answer cannot tell a byte cut from a rune cut. A byte cut of a multi-byte answer gives invalid UTF-8, which a proto3 string field refuses to marshal, so FetchSource would fail. Neither the exact-bound answer nor a multi-byte answer is tested. |
| R-15 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D10: Configuration keys"],"integer from `1024` to `16777216`"] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D10 gives range checks to six keys, but tasks 1.2 test only the scenarios, and the one range scenario is ENGRAM_FETCH_MAX_ANSWER_CHARS=0. No test passes either end of ENGRAM_EGRESS_TIMEOUT, ENGRAM_EGRESS_MAX_BYTES, ENGRAM_FETCH_REDUCE_INPUT_CHARS or ENGRAM_FETCH_REDUCE_TIMEOUT, or the upper end of ENGRAM_FETCH_MAX_ANSWER_CHARS. Neither does any test pass the rule that an egress key is checked with the provider empty. |
| R-16 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D11: The receipt is a signed token"],"`internal/server/fetchreceipt.go` holds `issueReceipt` and `verifyReceipt`."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | The receipt signer re-implements the signed payload+tag token of consentSigner (HMAC tag, base64url, strict decode, CR/LF guard) in a second file instead of sharing it. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D8: `fetch_source`, its result and its tool class"],"A flag (#1108) can turn the fetch on at run time, and the MCP tool list is fixed for a session."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | D8 rejects tool registration per provider because the MCP tool list is fixed for a session, but go-sdk v1.9.0 adds and removes tools with a list-changed notice. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Open Questions"],"The exact names `fetch_source`, `FetchSource` and `engram fetch`."] | fixed | 409887903e650d84c4fdfa2e41cb096aed39d352 | 1 |  |  | The open question on the names fetch_source, FetchSource and engram fetch is already answered by the tasks, which build those names. |
