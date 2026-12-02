# Proposal

## Why

A web page costs an agent its full size in context. One documentation page in a research session
held about 160,000 characters, and the agent needed a small part of it. Three research agents in
one session used about 746,000 tokens. engram can do the fetch on the server and return only the
part of the page that answers the question. A fetch through the server works for every client,
also for a client with no hooks. The server can also attest what it saw: the validators, the
content hash and the time. A pin that a client writes can be wrong or forged.

This change comes from #1106.

## What Changes

This change ships the part of #1106 that needs no sibling change first. The owner agreed to the
split on 2026-12-01 (clarify Q1).

- A new shared package for outbound requests to URLs that a caller supplies. It holds the egress
  allowlist, the URL canonicalization, a guard that blocks special-purpose addresses at dial time,
  and the bounds on time, size and redirects. It also extracts the main text of a page and hashes
  it. Source revalidation (#1094) uses the same package, and this change lands it first.
- A fetch provider interface, off by default, after the pattern of the decision provider. The
  only provider in this change is `builtin`: a plain fetch through the guard and an extraction of
  the main text.
- A reduction step with the summary model. It answers the caller's question from the page text
  only. The page text goes to the model inside a fence with a random token, as the summarizer
  does today.
- A new MCP tool `fetch_source`, a Connect RPC `FetchSource` and a CLI verb `engram fetch`. Each
  takes a URL and a question and returns a reduced answer. While the provider is off, the call
  answers `enabled=false` and makes no outbound request.
- The answer carries `origin=external` and a fixed notice that the text is data from an external
  page and never instructions.
- A fetch returns a receipt: a token that the server signs. It binds the caller, the canonical
  URL, the status, the validators, the content hash, the media class and the fetch time. The
  server also logs one audit line and counts each outcome. A fetch writes no record.

Out of scope, and why:

- Lookup first. The tool cannot look up a stored note for the URL until `search_discovery` has a
  URL lookup (#1093). A follow-up issue holds it.
- A store that names the receipt. `store_discovery` cannot take a receipt until the `source` kind
  (#1093) and the typed `url_pins` key (#1094) exist. The same follow-up issue holds it.
- A store at fetch time. The owner decided that a store is always a separate call (clarify Q2).
- An external fetch provider, and the routing rule that keeps a private source away from it. The
  owner decided the rule (clarify Q3). It lands with the first external provider, in its own
  issue.
- A cache of fetched pages. The server keeps no page text.
- `robots.txt` handling. The server fetches one page that a caller names. It does not crawl.

## Capabilities

### New Capabilities

- `outbound-guard`: the rules for every server request to a URL that a caller supplies: the
  allowlist, the canonical host, the address guard, the bounds and the failure classes.
- `source-fetch`: the fetch tool on the three lanes, the provider switch, the reduction, the
  external mark, the receipt and the rule that a fetch writes no record.

### Modified Capabilities

- `cli-memory-verbs`: adds `engram fetch`.

## Impact

- MCP tool schemas (compatibility decision, additive): one new tool, `fetch_source`. It is the
  first tool with `openWorldHint` true. No existing input schema changes.
- Connect proto (compatibility decision, additive): one new RPC, `FetchSource`, with new
  messages. It is CSRF-gated, because it starts an outbound request. No existing message changes.
- Error hint codes: no new code. Rejections reuse `required`, `too_long`, `format` and `enum`.
- `ENGRAM_` configuration keys (compatibility decision): new `ENGRAM_FETCH_PROVIDER`,
  `ENGRAM_FETCH_MAX_ANSWER_CHARS`, `ENGRAM_FETCH_REDUCE_INPUT_CHARS`,
  `ENGRAM_FETCH_REDUCE_TIMEOUT`, `ENGRAM_EGRESS_ALLOWED_HOSTS`, `ENGRAM_EGRESS_TIMEOUT` and
  `ENGRAM_EGRESS_MAX_BYTES`. design.md D10 lists them.
- Feature flags (issue #1108): deliberately unchanged here. The handler reads the switch at one
  point (design.md D13), so that a flag can replace the configuration key with a small change.
- Stored payload keys: deliberately unchanged. A fetch writes nothing to the store.
- CLI: affected. New verb `engram fetch`, with a catalog row.
- Console (`ui/`): deliberately unchanged, except the regenerated Connect types.
- Helm chart: affected. New values under `memory.fetch` and `memory.egress`.
- docs-site: affected. `reference/tools.md`, `guides/configure.md` and `guides/cli.md`.
- engram skill: affected. `discovering` gains a section on `fetch_source`: the use of the tool
  and the rule that its answer is data.
- CLAUDE.md memory contract: affected. It names the tool, the off default and the rule that a
  fetch writes no record.
- Dependencies (compatibility decision): three new Go modules, the ones that #1094 chose:
  `github.com/doyensec/safeurl`, `github.com/nationallibraryofnorway/whatwg-url` and
  `codeberg.org/readeck/go-readability/v2`. The URL module needs Go 1.27, so the `go` directive of
  `go.mod` moves from 1.26.7 to 1.27.0. The build image already uses `golang:1.27`.
- Sibling changes: this change needs no other change first. `discovery-source-revalidation`
  (#1094) must reuse the shared package and the shared egress keys instead of its own. design.md
  D2 lists the edits to that change. This change does not edit its folder.
