# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/source-revalidation/spec.md`,
`specs/derived-state/spec.md` and the two deltas for `terminal-console` and `cli-memory-verbs`.

Facts in the code today, each read at commit `6004bebf`:

- `store.Citation` in `internal/store/store.go` has five strings: `Kind`, `Ref`, `Locator`, `Pin`
  and `Excerpt`. The comment on `Pin` says "aging anchor captured at store time". The MCP
  argument `citationArg` in `internal/server/tools.go` describes it as "commit SHA, content-hash,
  @rev, or fetched-at". No server code reads `Pin`. It is only copied between shapes
  (`toMemory`, `storeDiscovery`, `internal/server/connectapi.go`) and folded into the idempotency
  fingerprint (`internal/server/idempotency.go`).
- `validateCitations` in `internal/server/tools.go` accepts the kinds `file`, `commit`, `url` and
  `repo`. It checks that `ref` is not empty. It never parses a `url` ref.
- `cmd/engram/spine_review_verify.go` classifies citations as `valid`, `moved`, `broken` or
  `unverifiable`. `verifyFileCitation` returns `unverifiable` with the reason "citation kind %q
  is not independently verifiable" for every kind other than `file`.
- No server code fetches a URL that a client supplied. The outbound clients reach only operator
  endpoints: the embedder (`internal/embed/embed.go`), the summarizer
  (`internal/summarize/summarize.go`) and the decision provider (`internal/decide/jev/jev.go`).
  Each bounds its success read with `io.LimitReader`. `jev.go` reads one byte past the bound to
  detect an oversized body. All three drain the rest with `httpdrain.Drain`
  (`internal/httpdrain/httpdrain.go`), which is bounded by bytes and by time.
- `access_count` and `last_accessed_at` are the precedent for server-set keys. `Store.IncrementAccess`
  writes them with a targeted Qdrant `SetPayload` that leaves the vector and every other key alone.
  The get path enqueues it on `usageQueue` (`internal/server/usagequeue.go`), a bounded,
  non-blocking, nil-safe worker pool. A full queue drops the item and never slows the read.
- The derived-state words come from two derivations that must agree: `memoryStateWords` in
  `cmd/engram/memory_state.go` and `memoryStateWords` with `STATE_WORD_ORDER` in
  `ui/src/lib/memorystate.ts`. `isPastState` dims `archived`, `superseded` and `expired`.
  `TestPropertyDerivedState` (`cmd/engram/memory_state_property_test.go`) and
  `ui/src/lib/memorystate.test.ts` hold each side.
- The compact recall view `recallView` (`internal/server/summary.go`) is a hand-written allow-list.
  `toRecallView` must copy a new field, or the field does not reach the view.
- `recall_gate_hidden` is computed in `internal/server/hiddencount.go` from the four hidden states.
- The CLAUDE.md memory contract says that every surface renders up to four words in the order
  `archived`, `superseded`, `expired`, `scheduled`. `reference/memory-record.md`, `guides/cli.md`
  and the `engram-console-conventions` skill say the same.
- `go.mod` declares `go 1.26.7`.

### Surfaces that render derived state

| Surface | Where | What changes |
|---|---|---|
| Go derivation for the CLI | `cmd/engram/memory_state.go` | Add `stale` in the fourth place |
| CLI rows and state cell | `cmd/engram/client_common.go`, `cmd/engram/client_get.go`, `cmd/engram/client_search_discovery.go` | Render the word, and the reason on `get` and `search-discovery` |
| Terminal console | `cmd/engram/tui_list.go`, `cmd/engram/tui_preview.go` | Render the word, no dim for `stale` |
| Web console derivation | `ui/src/lib/memorystate.ts` | Add `stale` to `RecordStateWord` and `STATE_WORD_ORDER` |
| Web console rows and detail | `ui/src/lib/components/ResultRow.svelte`, `ui/src/lib/components/MemoryRow.svelte`, `ui/src/lib/components/DetailPane.svelte`, `ui/src/lib/components/MemoryDetail.svelte` | Render the chip in `--warning`, and the reason in the State section |
| MCP result shapes | `internal/server/summary.go`, `store.Memory` in `internal/store/store.go` | Carry `stale_at` and `stale_reason` |
| Connect | `proto/engram/v1/engram.proto`, `internal/server/connectapi.go` | `Memory` and `Citation` gain output fields |
| Reference | `docs-site/src/content/docs/reference/memory-record.md` | Five words and the new order |
| Console skill | `.claude/skills/engram-console-conventions/SKILL.md` | Five words, the dim rule and the chip colour |
| Contract | `CLAUDE.md` | "up to five words" and the new order |

## Goals / Non-Goals

**Goals:**

- A server-owned record of each source check that a client cannot forge.
- One outbound path for client-supplied URLs, with the guard in one place.
- No added latency on any read. A lookup only marks.
- An idempotent job. A second run on the same state sends no request and writes no key.

**Non-Goals:**

- A crawler, a sweep, or any check of a note that nobody looks up.
- A fetch of a citation kind other than `url`.
- A new collection, queue service or lock.
- `robots.txt` handling. design.md Not covered says why.

## Decisions

### D1: The typed pin is a server-owned record key, joined onto the citation on read

The server stores one key, `url_pins`, on the record. It is a list of objects, one for each
checked `url` citation, keyed by the canonical ref (D8). Each object holds `ref`, `etag`,
`last_modified`, `content_hash`, `media_class`, `fetched_at` and `checked_at`. On read, the
server joins each entry onto the matching citation as a read-only `url_pin`. The client `pin`
string keeps its meaning and stays unread.

- Alternative: write the typed pin inside the `citations` array. Rejected. A job then
  rewrites the client's citations with a read-modify-write. A race with an owner write can
  revert the owner's citations, which is a change of content.
- Alternative: let the client send the validators and the hash. Rejected. The client cannot
  compute the server's main-content hash (D8), and a forged pin can hide a change. The record's
  `created_at` stands in for the client's fetch time on the first check (D6).

### D2: The stale mark is two record keys that only an owner write clears

`stale_at` is the check time in RFC 3339. `stale_reason` is one of `changed`, `gone` and
`unverified`. A later `304` or an equal hash never clears them. The note text still reflects
the old page, so only the owner can decide that the note is current again. An owner write that
replaces `content` (`update_memory` with `content`, or `store_discovery` with an `id`) removes
`stale_at`, `stale_reason` and `url_pins`. It also writes `source_baseline_at`, the write time,
which the next first check compares against (D6). The owner-write path writes
`source_baseline_at`, so the job never writes it.

- Alternative: a stale flag on each citation only. Rejected. The state words describe a record.
- Alternative: clear the mark on the next `304`. Rejected. The `304` compares against the new
  pin, so it says nothing about the note text.

### D3: `stale` sits fourth and never dims

The order is by finality, as it is today: `archived`, `superseded`, `expired`, `stale`,
`scheduled`. A stale record is live, and its claim can be out of date. So it ranks above `scheduled`,
which only says that the record is early. `isPastState` does not change, so `stale`
never dims a row. The console chip uses `--warning`, the token for "needs attention".

- Alternative: `stale` first, as the loudest signal. Rejected. The order measures finality, and
  a stale note is less final than an archived one.
- Alternative: dim a stale row. Rejected. The owner direction says that `stale` flags and does
  not hide, and a muted row reads as "past".

### D4: The mark on use is a payload key, written off the read path

The serve role and the worker role are two roles of one binary (`server-worker-due-detection`).
They share only Qdrant, and the owner direction allows no new datastore. So the request for a
check is a payload key, `revalidate_requested_at`, in epoch seconds with an integer index.

After a lookup returns its results, the handler finds each result that needs a mark. Such a
result has an allowlisted `url` citation with a due check (D6) and no
`revalidate_requested_at`. The handler enqueues its id on a new `revalidateQueue`. The queue copies `usageQueue`: bounded, non-blocking and nil-safe. A
full queue drops the id, and a later lookup tries again. A queue worker sets the key with a
targeted `SetPayload`, the `IncrementAccess` pattern. The lookups are `search_discovery`, the
URL lookup of `discovery-research-notes`, and `get_memory`. The mark is a server-owned key, so a
shared note found by another caller is marked, as `access_count` is today.

- Alternative: an in-process queue inside the worker. Rejected. The lookup runs on the serve
  role, and an in-process queue does not cross the process boundary.
- Alternative: a sweep over every note with a `url` citation. Rejected by the owner direction.
- Alternative: check inline in the lookup. Rejected. It adds a network round trip to a read.

### D5: The job reads marks oldest first and clears each mark after its check

The job registers with the job runner of `server-worker-due-detection` and runs on its tick. A
run reads up to `ENGRAM_REVALIDATE_BATCH` records that carry `revalidate_requested_at`, ordered
by that key ascending. For each record it checks each allowlisted `url` citation in turn. It then
writes `url_pins`, `revalidated_at` and any stale keys in one `SetPayload`, and removes
`revalidate_requested_at` with `DeletePayload`. A run on a state with no marks sends nothing and
writes nothing. A second run therefore makes no change.

The job writes with a targeted `SetPayload`, never with `Upsert`, so it cannot touch content.
Its writes go through one store method, `Store.WriteRevalidation`, that accepts only the five
job keys. The job files no proposals.

A lookup can mark the record while a check runs. The job then clears that mark too. The next
lookup after the interval marks it again. This is the same accepted loss as a lost
`access_count` bump.

### D6: Check outcomes

The job computes "due" with one function that the lookup and the job share:

- A citation with no pin is due.
- A pin with an `etag` or a `last_modified` is due after `ENGRAM_REVALIDATE_INTERVAL` from
  `checked_at`.
- A pin with neither is due after the limit of its media class from `checked_at`. The limits are
  in `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS`.

| Answer | Pin | Stale |
|---|---|---|
| First check, `200` | Record all fields | `changed` only for a `Last-Modified` after the baseline instant |
| `304` | Keep, move `checked_at` | No change |
| `200`, equal hash | New validators, move `checked_at` and `fetched_at` | No change |
| `200`, new hash | New validators and hash | `changed` |
| `404` or `410` | Keep, move `checked_at` | `gone` |
| Other status, or a failure class | Keep | `unverified` only for a pin whose `checked_at` is older than its limit |

The baseline instant is `source_baseline_at`. A record without that key uses `created_at`. The failure classes
are `blocked_address`, `redirect_blocked`, `too_large`, `timeout`, `http_error` and `network`. The
job counts each class in a metric. It writes no failure class onto the record.

### D7: The outbound guard is `github.com/doyensec/safeurl`

Rule `xvqj44e5mk` asks for the maintained upstream of each library. Each candidate was checked
on 2026-12-01 with the GitHub API: its repository is not a fork, is not archived, and has a recent
release.

| Candidate | Upstream check | Fit |
|---|---|---|
| `github.com/doyensec/safeurl` | Not a fork, not archived, v0.2.6 on 2026-11-30, Apache-2.0, `go 1.24.0` | Wraps `http.Client`. Blocks the special-purpose ranges in a `net.Dialer` `Control` hook after DNS resolution, which defeats DNS rebinding. The list includes the IANA registries and cloud metadata. Has scheme, port and host allowlists and a switch that drops credentials. |
| `code.dny.dev/ssrf` (`daenney/ssrf`) | Not a fork, not archived, v0.3.0 on 2026-07-07, MIT, `go 1.21` | A `Control` hook generated from the IANA registries. No scheme, port or host policy, so engram writes all of that. |
| `github.com/stripe/smokescreen` | Not a fork, not archived, v1.0.1 on 2026-11-25, MIT | An egress proxy. It needs a second process and a deployment of its own. |
| Our own `Control` hook | Not applicable | Rejected by the project rule against a hand-rolled solution. |

The recommendation is `safeurl`. engram configures it with scheme `https`, port 443, IPv6 on,
credentials off and `Timeout` set to `ENGRAM_REVALIDATE_TIMEOUT`. Two gaps need engram code, and
both are small:

- `safeurl` checks its host allowlist only on the first URL in `Do`, not on a redirect. engram
  sets `CheckRedirect` to a function that applies the D8 allowlist to each hop and stops after 3
  hops. The dial guard runs on each hop without help.
- `safeurl` matches hosts exactly. engram compares canonical hosts (D8) itself before `Do`, and
  does not pass the list to `safeurl`, so the two checks cannot disagree.

The body read reuses the `jev.go` pattern: read `ENGRAM_REVALIDATE_MAX_BYTES` plus one byte
through `io.LimitReader`, and fail as `too_large` on the extra byte. Each exit drains
with `httpdrain.Drain`. The request sends a fixed `User-Agent` of `engram-revalidate` with no
contact detail, and no cookie jar.

- Alternative: `code.dny.dev/ssrf`. It is a good fallback for a `safeurl` that stops releases. It needs more
  engram code for the scheme, port and credential rules.

### D8: Canonical URLs and the main-content hash

URL canonicalization uses the `canonicalizer` package of
`github.com/nationallibraryofnorway/whatwg-url`. Its repository moved from `nlnwa/whatwg-url` to
`NationalLibraryOfNorway/whatwg-url`. It is not a fork, it is not archived, and v0.9.1 shipped on
2026-11-19 under Apache-2.0. It parses by the WHATWG URL Standard and passes the web-platform-tests
URL suite. So the canonical host has the IDNA, case and trailing-dot rules of a browser. The
profile removes the fragment, keeps the query as sent, and lowers the host. The server rejects a
ref with user information before canonicalization. It never fetches that ref, and it never logs
the user information.

Its module needs Go 1.27, so the `go` directive in `go.mod` moves from 1.26.7 to 1.27. The build
image already uses `golang:1.27`.

- Alternative: `github.com/PuerkitoBio/purell`. Not a fork, not archived, v1.2.2 on 2026-05-17,
  BSD-3-Clause, `go 1.25.0`. It normalizes by RFC 3986 on top of `net/url`. It is the fallback for an
  owner who does not want the Go bump.
- Alternative: `net/url` alone. Rejected. It does no IDNA mapping and no trailing-dot rule, so
  `PKG.go.dev.` and `pkg.go.dev` are two hosts.

The main-content hash uses `codeberg.org/readeck/go-readability/v2`. The GitHub module
`go-shiori/go-readability` is archived and its README names this Codeberg module as its
successor. v2.1.3 shipped on 2026-09-30. For an `html` answer the hash is SHA-256 of the
extracted text with runs of white space folded to one space. For `pdf`, `text` and `other` it is
SHA-256 of the body bytes. The media class comes from `Content-Type`: `text/html` and
`application/xhtml+xml` are `html`, `application/pdf` is `pdf`, other `text/*` types are `text`,
and the rest are `other`.

- Alternative: hash the raw HTML. Rejected. Ads, dates and session tokens change on each fetch,
  so most pages read as changed on each check.

### D9: Settings

| Key | Default | Validation | Helm value |
|---|---|---|---|
| `ENGRAM_REVALIDATE` | `false` | boolean | `memory.revalidate.enabled` |
| `ENGRAM_REVALIDATE_ALLOWED_HOSTS` | empty | comma list of hostnames. Each entry must be its own canonical form. No wildcard, IP literal, port or scheme. Must not be empty with `ENGRAM_REVALIDATE` true | `memory.revalidate.allowedHosts` (a list) |
| `ENGRAM_REVALIDATE_INTERVAL` | `24h` | duration from `1h` to `720h` | `memory.revalidate.interval` |
| `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` | `html=168h,pdf=2160h,text=720h,other=720h` | the four classes only, each a duration from `1h` to `8760h`. A missing class keeps its default | `memory.revalidate.noValidatorLimits` |
| `ENGRAM_REVALIDATE_TIMEOUT` | `10s` | duration from `1s` to `60s` | `memory.revalidate.timeout` |
| `ENGRAM_REVALIDATE_MAX_BYTES` | `2097152` | integer from `1024` to `16777216` | `memory.revalidate.maxBytes` |
| `ENGRAM_REVALIDATE_BATCH` | `20` | integer from `1` to `200` | `memory.revalidate.batch` |

All keys load through `internal/config` (koanf, env first, `--flag` override), with rows in
`internal/config/registry.go` and checks in `internal/config/validate.go`. The chart renders
them in `engram.containerEnv` in `charts/engram/templates/_helpers.tpl`. The boolean renders
through a nil check, so an explicit `false` still renders. A wildcard is rejected because an
allowlist entry is an egress grant, and a grant must name each host.

### D10: Lanes

- MCP: no input schema changes. The full record and `recallView` gain `stale_at` and
  `stale_reason`. A `url` citation in the full record gains `url_pin`. `search_discovery`,
  `get_memory` and the sibling's URL lookup mark notes (D4).
- Connect: `Memory` gains `stale_at` (Timestamp) and `stale_reason` (string). `Citation` gains
  `UrlPin url_pin`, a new message with the D1 fields. All take the next free field numbers at
  the start of the work, because sibling changes also add `Memory` fields. `GetMemory` and
  `SearchDiscoveries` mark notes, through the same core.
- CLI: no new verb or flag. The client verbs and the terminal console render the word and the
  reason from the Connect fields.
- Console: renders the word, the chip and the reason. No new action. A refresh stays an explicit
  owner write.
- Deliberately unchanged: `engram spine-review verify` keeps `url` as `unverifiable`, because it
  is a client tool that checks a working tree. A follow-up can read `url_pin` there.

### D11: No `internal/migrate` step

Every new key is absent-safe. An absent `url_pins` means "never checked". An absent `stale_at`
means "not stale". An absent `revalidate_requested_at` means "not marked". No record needs a
backfill to behave correctly, so no step is due. This matches the CLAUDE.md rule that the
registry covers version-driven payload evolution only, and the precedent of `access_count`,
which arrived without a step. `schema_version` keeps its current value.

- Alternative: a no-op step that bumps the version. Rejected. It forces an operator sweep that
  changes nothing.

### D12: Test kinds

| Requirement | Test kind |
|---|---|
| Revalidation is off until the operator turns it on | scenario, `internal/server`, with a fetcher that counts calls. Startup scenario in `internal/config` |
| Only allowlisted https sources are fetched | scenario, plus `FuzzRevalidateTarget` |
| The outbound guard blocks special-purpose addresses | scenario, with a resolver stub that returns loopback and metadata addresses |
| The outbound guard bounds each response | scenario, `httptest` server behind the guard's test seam |
| A lookup marks a due note for revalidation | scenario, one subtest per derived state and caller |
| The worker job revalidates each marked note | scenario, plus `TestModelRevalidateJob` |
| A 304 keeps the pin | scenario |
| A changed source marks the note stale | scenario, plus `TestModelRevalidateJob` |
| The first fetch sets the baseline | scenario |
| A source with no validators has a time limit by media class | scenario, plus `TestPropertyRevalidateDue` |
| A source that keeps failing becomes stale after its limit | scenario |
| A worker job never changes what a note says | `TestModelRevalidateJob` |
| An explicit owner write clears the stale state | scenario, plus `TestModelRevalidateJob` |
| Five derived states in one canonical order | `TestPropertyDerivedState` in Go and a fast-check property in `ui/src/lib/memorystate.test.ts` |
| Stale never hides a record from recall | `TestModelStaleRecall`, plus scenarios per derived state and caller |
| Stale never dims a record | scenario in Go for `tui_list.go` and a browser test for `ResultRow.svelte` |
| Record shapes carry the stale fields | scenario on MCP and Connect |
| Rows and detail show derived state in canonical order | scenario, `cmd/engram` TUI tests |
| Client verbs show the stale state | scenario, `cmd/engram` client tests |

The model for `TestModelRevalidateJob` is an in-memory map from record id to its content keys,
its five job keys and `source_baseline_at`. A scripted source returns a drawn answer for each
URL. The operations are store, lookup, owner update with content, owner update with tags,
supersede, a source change and a job run. After each operation the property compares the store
with the model. It also holds that the content keys equal the model's content keys exactly.

The model for `TestModelStaleRecall` is the recall model of `internal/server/model_recallhidden_test.go`
with a stale flag added. The property holds that each recall result and each hidden count is
the same with the stale flag set as with it unset.

## Risks / Trade-offs

- [The readability hash can change on pages whose layout changes and whose text does not.] →
  Measurement to take before shipping: check 50 allowlisted documentation pages twice, 24 hours
  apart, and record the count of hash changes with no text change. Record it on #1094.
- [`safeurl` releases often, and it panics on a custom `Dial` in a supplied transport.] → engram
  supplies no custom dialer. Renovate tracks the module.
- [The whatwg-url `canonicalizer` package is marked experimental.] → engram uses one profile and
  pins its behaviour with `FuzzRevalidateTarget` and scenarios. The fallback is `purell` (D8).
- [An owner write races a job write. The owner `Upsert` can restore old job keys.] → Accepted, as
  for `access_count`. The next due check corrects the keys. The reverse cannot happen, because
  the job writes with `SetPayload` only.
- [An allowlisted host can serve content that changes each request.] → The note goes stale on
  each check. The operator removes the host from the allowlist.
- [Outbound requests leak which pages the notes cite to the source hosts.] → Off by default, and
  an allowlist that names each host. The docs state this.

## Requirement map

| Requirement | Decision |
|---|---|
| Revalidation is off until the operator turns it on | D9 |
| Only allowlisted https sources are fetched | D7, D8, D9 |
| The outbound guard blocks special-purpose addresses | D7 |
| The outbound guard bounds each response | D7, D9 |
| A lookup marks a due note for revalidation | D4, D6 |
| The worker job revalidates each marked note | D5 |
| A 304 keeps the pin | D1, D6 |
| A changed source marks the note stale | D2, D6, D8 |
| The first fetch sets the baseline | D2, D6 |
| A source with no validators has a time limit by media class | D6, D8, D9 |
| A source that keeps failing becomes stale after its limit | D6 |
| A worker job never changes what a note says | D1, D5 |
| An explicit owner write clears the stale state | D2 |
| Five derived states in one canonical order | D3 |
| Stale never hides a record from recall | D3 |
| Stale never dims a record | D3 |
| Record shapes carry the stale fields | D10 |
| Rows and detail show derived state in canonical order | D3, D10 |
| Client verbs show the stale state | D10 |

## Reuse

- The mark queue follows `internal/server/usagequeue.go`. The new queue is
  `internal/server/revalidatequeue.go` (new).
- The targeted job write follows `Store.IncrementAccess` in `internal/store/store.go`. The new
  store methods are in `internal/store/revalidate.go` (new).
- The bounded body read follows `internal/decide/jev/jev.go`, and the drain reuses
  `internal/httpdrain/httpdrain.go`.
- The fetcher, the guard wiring, the canonical URL and the hash are in
  `internal/revalidate/revalidate.go` (new), with the target check in
  `internal/revalidate/target.go` (new).
- The integer index for `revalidate_requested_at` follows the `not_before` index in
  `ensureIndexes` in `internal/store/store.go`.
- The new keys follow `internal/config/registry.go` and `internal/config/validate.go`. The chart
  values go in `charts/engram/values.yaml`, and the env renders in
  `charts/engram/templates/_helpers.tpl`.
- The state words extend `cmd/engram/memory_state.go` and `ui/src/lib/memorystate.ts`.
- The compact view extends `internal/server/summary.go`. The Connect mapping extends
  `internal/server/connectapi.go` and `proto/engram/v1/engram.proto`.
- The hidden counts stay in `internal/server/hiddencount.go`, unchanged.
- The three libraries of D7 and D8 are new module requirements in `go.mod`.

## Invariants

- I1: The revalidation job writes no key outside `url_pins`, `stale_at`, `stale_reason`, `revalidate_requested_at` and `revalidated_at`. Enforced: `internal/store/revalidate.go`. Test: `TestModelRevalidateJob`.
- I2: For any caller and any set of records, recall results and hidden counts are the same whether or not a record carries `stale_at`. Enforced: `internal/store/store.go`. Test: `TestModelStaleRecall`.
- I3: While `ENGRAM_REVALIDATE` is false, the server makes no outbound request for a citation. Enforced: `internal/server/revalidatequeue.go`. Test: `TestRevalidateDisabled`.
- I4: On each hop, a URL that the server dials for a check is `https`, has no user information, and has an allowlisted canonical host. Enforced: `internal/revalidate/target.go`. Test: `FuzzRevalidateTarget`.
- I5: The Go and the TypeScript derivations return the same words in the same order for any record. Enforced: `cmd/engram/memory_state.go`. Test: `TestPropertyDerivedState`.
- I6: Only an owner write with `content` removes `stale_at`. Enforced: `internal/store/revalidate.go`. Test: `TestModelRevalidateJob`.

## Not covered

- A note that nobody looks up is never checked. This is the owner's choice of on-use checks.
- A page whose text changes and whose main content the extractor misses. The hash then shows no
  change. The measurement in Risks sizes this.
- `robots.txt`. The server sends one request for a page that a user cited and a lookup asked
  for. It does not crawl. The allowlist is the operator's consent for each host.
- A source behind a login. The guard sends no credentials, so such a check fails as `http_error`
  and, after its limit, the note reads `unverified`.
- The loss of a mark that a lookup sets during a check (D5). The next lookup marks it again.
- A record with more than one allowlisted `url` citation gets one stale mark for the record. The
  per-citation `url_pin` shows which source changed.

## Migration Plan

No data migration (D11). Deploy with `ENGRAM_REVALIDATE` false. To turn the job on, set the
allowlist and the switch, and run the worker role of `server-worker-due-detection`. To roll
back, set `ENGRAM_REVALIDATE` to false. Marks and pins stay on the records and do nothing. A
stale mark stays visible until an owner write clears it.

## Open Questions

These are open questions from the owner's list. They do not change the specs, the approach or the
task list, because each one changes a name or a value only.

- The names of the new keys and values: `url_pin`, `url_pins`, `stale_at`, `stale_reason`, the
  reasons `changed`, `gone` and `unverified`, and the word `stale` itself.
- The source types of the time limit. This design uses the media class of the answer. A class by
  host, set by the operator, is the other choice.
- The default limits by media class in D9.
