---
title: Upgrade Guide
description: Behavioral and breaking changes by version — including the v0.7.10 recall-by-default change and how to restore full content.
---

engram follows [semantic versioning](https://semver.org/). Most releases are
additive, but some minor versions change **default behavior** without changing
the wire schema. This page lists those changes and the opt-in to restore prior
behavior.

## Unreleased — One CLI exit-code taxonomy, enforced flag groups, and a client request timeout

<!--
  Release-time step: rename "Unreleased" above to the version release-please
  actually cuts (e.g. "## vX.Y.Z — ..."). Do not hand-author a version number
  before that point — release-please computes the next version from
  Conventional Commits at merge time and syncs charts/engram/Chart.yaml and
  the skill plugin manifest, but not this file. See RELEASING.md.
-->

This release closes GitHub issues #453 (flag exclusivity) and #467
(exit-code unification) in one pass, and ships #452 (a client request
timeout). Every `engram` invocation — client verb or operator command alike
— now resolves flag conflicts, configuration, timeouts, and errors through
one predictable, migration-safe contract.

**Do you need to act?**

| If you… | Read |
|---|---|
| branch on `engram`'s exit status in any script or CI job | §1, §2, §4 |
| pass `--offset` with `--page-token`, or `--scope` with `--cross-spine` | §3 |
| script `migrate-remap-owner` / `migrate-set-owner` with `--timeout 0` | §6 |
| rely on a CLI call blocking until the server answers | §5 |
| set client configuration through environment variables | §7 |
| pattern-match the exact `field=` value of an argument rejection (not just check a field name's presence) | §8 |
| run `archive_memory`, `restore_memory`, `delete_memory` or `delete_all` from a client that declares form elicitation, or set `ENGRAM_UI_COOKIE_KEY` | §10 |
| branch on exit status, a Connect error code, or MCP error text for `list`/`search` (or an operator command reading Qdrant directly) | §14 |
| call `ListMemories`/`engram list` with `limit: 0` (or `--limit` omitted) expecting every matching record back in one response, or rely on an over-1000 `limit`/`k` being clamped rather than rejected | §16 |
| treat a cross-spine `search`/`list` failure as "no results", or branch on its error to detect a coverage-enumeration problem | §17 |
| rely on `ENGRAM_EMBED_TIMEOUT=0` / `ENGRAM_SUMMARY_TIMEOUT=0` meaning no request deadline at all | §18 |
| script `spine-review consolidate` without `--scope` or `--all-scopes` | §19 |
| script `list_rules`/`ListRules` with no `scopes` expecting a rejection, or pattern-match `list_scheduled`/`ListScheduled`'s missing-scope hint as `required` rather than `conditional_required` | §21 |
| set `ENGRAM_DECISIONS_PROVIDER=jev` (or Helm `memory.decisions.provider: jev`) and do not want console `/search` query text sent to the provider | §22 |
| hand-tune the Qdrant collection's quantization, run Qdrant with little memory headroom, or have a collection whose index builds take minutes | §23 |
| run a bare `engram` from a script or an agent to read the self-describe catalog | §24 |
| rely on a `401` from the MCP path carrying no `WWW-Authenticate` header, set `ENGRAM_MCP_RESOURCE_URL` to a value with userinfo or an unusual host, or compare the derived `resource` value byte for byte | §25 |
| treat exit `7` as meaning only `spine-review verify --fail-on` findings | §26 |
| branch on a Connect error code or the text of a Connect validation failure | §27 |
| check engram's readiness with a TCP connect, or start engram before Qdrant is up | §28 |
| call `store_rule` or `store_discovery` with an `id` to turn a record of another category into a rule or a discovery | §29 |
| plan to run `engram scope move`, or treat exit `8` as meaning only a partial `engram setup` | §31 |
| use the Claude Code plugin and read web pages or search the web with it | §32 |
| only run `engram` interactively | nothing — no action |

### 1. Framework flag errors now exit 2, not 1

Previously published guidance told callers that a flag-parsing error raised
by the command framework itself — an unknown flag or an unparseable flag
value — exits `1`, "not `2`," and warned against assuming every usage-shaped
failure exits `2`. **That guidance is retracted.** An unknown flag, an
unparseable flag value (`engram search --k notanumber`), and a violated
mutually-exclusive flag group all exit `2` now, alongside engram's own
semantic validation.

A retired `MEM_*` legacy environment variable being set (superseded by its
`ENGRAM_*` equivalent) also now exits `2` instead of `1` — reachable from
any command, for example `engram version` with a stale `MEM_QDRANT_ADDR`
still set. See [Configuration](/guides/configure/) for the full
`ENGRAM_*`/`MEM_*` legacy mapping.

Two paths still exit `1`, and only two:

- A **mistyped verb** (`engram serach`), rejected during cobra's own command
  resolution before any engram hook runs.
- A **genuinely unclassified internal error** — an untyped Go error that
  reached the top of `Execute()` without being wrapped by any of this
  release's new classifiers.

**Who should act:** any script branching on exit `1` to detect a flag
mistake. It now reports `2`, the same code as every other usage error.

### 2. Operator commands now return classified exit statuses

`reindex`, `prune-expired`, `summarize-missing`, `backfill-short-ids`,
`migrate-remap-owner`, `migrate-set-owner` (the deprecated alias for
`migrate-remap-owner --from-missing`), and `serve` previously returned exit
`1` for every failure — a bad flag value, an unreachable Qdrant, and a
config error were indistinguishable to a caller's exit-status check. All
seven now use the same vocabulary the client verbs already used:

| Code | Meaning |
|---|---|
| `2` | Bad flag or configuration value |
| `4` | Missing target |
| `5` | Backend (Qdrant) unreachable |

**The one documented exception:** an HTTP listener of `serve` failing to
bind (for example, "address already in use") still exits `1`. Every other `serve` startup failure (bad
config, missing auth credentials, OIDC discovery failure) exits `2` or `5`
like everything else in this list. This is deliberate, not an oversight:
exit `5` has meant "the remote server or Qdrant is unreachable" at every
other site in this taxonomy, and a local OS bind failure is a different
condition — force-mapping it onto `5` would make `5` ambiguous for any
caller scripting both `serve` and a client verb. See the caution box in the
[CLI guide](/guides/cli/#exit-codes) for the same statement in context.

**Who should act:** any operator script that branches on a specific exit
code from any of these seven commands. A script that only checks
zero-vs-nonzero needs no change.

### 3. `--page-token` together with `--offset` is now an error

Previously, `engram list --offset N --page-token X` silently ignored
`--offset` and paged by token. The help text made two different claims for
the same trio of flags — `--offset` was "mutually exclusive with
`--cursor-mode`" but `--page-token` merely "ignored `--offset`." Silently
ignoring a flag the caller explicitly passed is the same class of defect as
an unenforced exclusivity claim, so `list`'s
`--offset`/`--cursor-mode`/`--page-token` trio is now a declared, enforced
mutually-exclusive group: supplying any two exits `2` before any network
call.

The same enforcement now covers `search --scope` / `search --cross-spine`
and `list --scope` / `list --cross-spine`, which previously had a
hand-rolled guard covering only the symmetric case.

**The blast radius is wider than "don't pass both."** cobra's flag groups
count a flag being *supplied*, not its value. `engram list --offset 0
--page-token ''` — both at their zero values — is rejected too, because
both flags were explicitly set on the command line, even though `0` and
`""` look like "nothing." The same applies to `engram search --scope s
--cross-spine=false`: `--cross-spine=false` is still a supplied flag and
still conflicts with `--scope`. If your script always passes every flag it
knows about, even at a default-looking value, this is the change most
likely to affect it.

**Who should act:** any script or shell alias that passes
`--offset`/`--page-token` together, or `--scope`/`--cross-spine` together
(at any value), on `search` or `list`.

### 4. New exit code 6 for a request timeout

A client-side request deadline being exceeded now reports **exit code
`6`**, distinct from exit `5` (transport or server unavailable). Code `5`
means "I could not reach the server or it refused the connection"; code `6`
means "the server accepted the request but did not answer before the
deadline." A caller currently treating `5` as "retry later" should decide
whether a timeout warrants raising `--timeout` instead of a bare retry.

### 5. New client `--timeout`, default 30s, and `0` is rejected

Every client verb (`search`, `list`, `store`) now accepts `--timeout` (also
settable via `ENGRAM_TIMEOUT`), bounding the RPC call with a real deadline.
Default: `30s`. A value of `0` is rejected as a usage error (exit `2`) — it
does **not** mean "unbounded."

**This is the opposite convention from most of the operator tier's own
`--timeout`.** The rule: `0` still disables the deadline on every operator
command EXCEPT `migrate-remap-owner`/`migrate-set-owner`, which reject it
as of this release (see #6 below) — the same rule the new client
`--timeout` above also follows. Same flag name, different zero-semantics
across groups of commands — a reader must not have to infer it, and the
group membership grows as new operator commands ship, so it is not
re-enumerated here. See [Request timeout](/guides/cli/#request-timeout)
for the live, three-group comparison table.

**Who should act:** any client-side script invoking `search`/`list`/`store`
with no explicit `--timeout` gets a new 30-second ceiling it did not have
before — there was previously no client-side deadline at all, so a hung
server blocked the invocation forever. If your workload legitimately needs
longer than 30 seconds, pass `--timeout` explicitly.

### 6. `migrate-remap-owner --timeout 0` / `migrate-set-owner --timeout 0` no longer means unbounded

Before this release, these two commands' pre-existing `--timeout` flag
treated `0` as "disable the deadline." That is now a rejected usage error
(exit `2`), reconciled onto the same rule the new client `--timeout` uses
(#5 above) — the binary no longer ships a `--timeout` whose zero-semantics
depend on which command you happen to be scripting, for these two commands.

**Who should act:** any operator who scripts `migrate-remap-owner --timeout
0` or `migrate-set-owner --timeout 0` expecting an unbounded run. Remove
the flag (both commands' own default, `5m`, still applies) or supply a
large explicit duration (`--timeout 24h`) instead.

### 7. Client configuration now resolves through the `ENGRAM_` registry

`--server`, `--token-file`, `--output`, `--insecure`, and `--timeout` all
now resolve flag-then-environment-then-default through the same
`internal/config` registry the server side already used, instead of four
separate hand-rolled resolvers. `ENGRAM_TIMEOUT` is new. `ENGRAM_SERVER_URL`
is unchanged. `--insecure` deliberately has **no** environment fallback —
it cannot be set any way other than the flag itself, so it can never be
silently enabled by an inherited environment variable. There is still no
`--token`/env-value flag: a credential reaches the client only via
`--token-file` or `ENGRAM_TOKEN`, never argv.

**Who should act:** nobody, for ordinary use — this is an internal refactor
of how the same five settings resolve, not a change to which settings exist
or their precedence order. Flagged here only because the internal resolver
functions this replaced (`resolveServerURL`, `resolveOutputFormat`) are
gone; relevant only if external tooling somehow referenced them directly,
which nothing in this repository did.

### 8. Interface discoverability: no published hint code changed, two field lists widened

Phase 2 (interface discoverability) reclassified six existing argument
rejections onto a declared rule registry (see the
[error envelope reference](/reference/errors/)), so every conditional
requirement is now stated on the CLI Usage text, the MCP tool schema and
Description, and the proto field comment — not just discoverable by
triggering the rejection. **No rejection's `hint=` code changed** as part of
this: every converted site kept the hint code it already carried
(`conditional_required`, `required`, `not_applicable`, `ordering`,
`mutually_exclusive`).

**Two `field=` lists widened** — both intentional, neither a narrowing:

- `search_discovery`'s empty-scope rejection now names `field=scope,cross_spine`
  (previously `field=scope` alone), matching `search_memory`/`list_memory`'s
  existing attribution for the same scope-required-unless-cross_spine rule.
- `list_memory`'s Connect-lane `cursor_mode`/`offset` mutual-exclusion
  rejection now names `field=cursor_mode,offset,page_token` (previously
  `field=cursor_mode,offset`) — the declared rule states all three mutually
  exclusive paging controls, matching the CLI's existing three-way
  `MarkFlagsMutuallyExclusive` group from the prior release.

**Who should act:** a caller that pattern-matches the exact `field=` value
(rather than checking whether a specific field name is present in the
comma-joined list) for either of these two rejections. Checking for a
specific field's presence in the list — the documented, correct way to read
`field=` — is unaffected by either widening.

**The `mutually_exclusive` hint's documented shape widened from "always two
fields" to "two or more fields"** to match the paging-trio case above — see
the [error envelope reference](/reference/errors/#the-thirteen-hint-codes) for the
updated wording. No code that already reads `field=` as a list is affected.

### 9. `prune-expired` now previews by default; `--apply` performs the deletion

Before this release, `engram prune-expired` deleted matching records
immediately, with no confirmation step. It now previews: a bare invocation
reports the number of eligible records and exits `0` without deleting
anything. Pass `--apply` to perform the deletion — the only flag that does.

No deprecation window was offered for this one: it is a safety default, and
shipping a release that still deletes without `--apply` would leave the
dangerous behavior live for one more cycle, which is exactly what this
change exists to close.

**Audited:** no `.github/` workflow, chart template, or CI caller invokes
`prune-expired` — the only Helm CronJob runs `summarize-missing
--all-scopes` (`charts/engram/templates/summarize-cronjob.yaml:23`), which
this change does not touch. This flip has no in-repo consumer; it is
documentation-only outside the binary itself.

**Who should act:** any operator who scripts `engram prune-expired` and
relies on it deleting. Add `--apply` to restore the previous behavior.

### 10. `migrate-remap-owner --dry-run` is removed; `--apply` performs the mutation

`migrate-remap-owner` is classified `destructive` in the blast-radius table
(a `--from`/`--from-anon` call can overwrite an existing, non-empty owner
value with no history retained), so it now follows the SAME preview-by-default
contract as `prune-expired` (#9 above) rather than keeping its own
`--dry-run` flag. A bare invocation previews the count of records it would
remap and exits `0` without writing; `--apply` performs the remap.
`--dry-run` no longer exists on this command — passing it now fails with an
unknown-flag usage error (exit `2`), a loud failure rather than a silent
behavior change.

No deprecation shim (a `--dry-run` no-op alias) was offered either: shipping
two ways to request a preview — `--dry-run` on one destructive command and
`--apply`'s absence on the other — is exactly the "two ways to say one
thing" ambiguity a single `--apply` contract across the destructive tier
exists to remove.

**Who should act:** any operator who scripts `migrate-remap-owner
--dry-run`. Remove the flag — a bare invocation now previews by default.
Add `--apply` to perform the remap.

### 11. New `engram spine-review verify` and exit code 7 for opt-in findings

`engram spine-review verify` is new: it classifies every stored citation
into `valid`, `moved`, `broken`, or `unverifiable`, bounded to the file a
citation names and to the repo the command runs in. It exits `0` by
default even when it reports broken citations — the command itself
succeeded; the data just didn't pass a check nobody asked it to run yet.

Pass `--fail-on <broken|moved|unverifiable|any>` to ask that question from
a CI step: it exits **code `7`**, a new addition to the taxonomy, when the
named tier has at least one entry. Code `7` is additive — no previously
published exit code changes meaning — but the taxonomy is a published
contract, and this release's exit-code migration (#1–#4 above) set the
precedent that changes to it are announced rather than left to a diff.

**Who should act:** nobody, unless you adopt `spine-review verify
--fail-on` in a CI pipeline — in which case treat exit `7` as "findings
reported," distinct from every other nonzero code in the taxonomy, which
all mean "the command itself failed."

### In-repo consumer audit

REQ-exit-code-migration-safe requires this migration to be checked against
every consumer this repository can actually observe. engram is self-hosted
with no telemetry — the maintainer cannot enumerate, and this guide cannot
notify, any consumer outside this repository. What follows is what *was*
checked, re-run at the commit shipping this guide, not carried forward from
earlier research: it names what was checked rather than implying a survey
of users who cannot be enumerated. This guide itself is the notification
channel for everyone else.

| Location | Finding |
|---|---|
| `Taskfile.yaml` | Only builds the binary (`go build ... -o bin/engram`). No invocation of the CLI, no exit-status branch. |
| `.github/workflows/` (`ci.yaml`, `docs-site.yaml`, `release.yaml`) | No workflow invokes the built `engram` binary or branches on its exit status. |
| `charts/engram/templates/summarize-cronjob.yaml` | Runs `summarize-missing --all-scopes` as a CronJob container. Kubernetes CronJob semantics distinguish only zero from nonzero exit — confirmed no numeric status branch in the template. |
| `skill/engram/hooks/` | `session-start-memory-recall` runs `engram prime` (added after this audit) and distinguishes only a zero exit from a nonzero one: any nonzero exit falls back to its instruction text. It does not branch on a specific exit code. |
| `docs-site/` | `reference/errors.md` links to this guide's sibling [exit-code table](/guides/cli/#exit-codes) rather than duplicating it; no example in the docs site branches on a specific exit code. |
| `internal/e2e/cli_exitcode_test.go` | **One consumer found.** `TestCLIExitCodes` asserts specific numeric exit codes end to end. Its `unknown flag` case expected `1` and now expects `2`; its `unknown verb` case still expects `1` and is unchanged. Updated in this release. |

One in-repo consumer branches on a specific numeric exit code — the end-to-end
CLI test above — and it was updated alongside the change. It is worth naming how
it was nearly missed: the first pass of this audit swept build, CI, chart, skill,
and docs surfaces but not Go test files under `internal/`, which is exactly where
a numeric exit-code assertion is most likely to live. If you maintain a fork,
grep your own test suites, not just your scripts.

### 12. Records now carry a `schema_version` stamp

Every record written from this release carries a `schema_version` payload
key, an integer stamped by the server on every write. A record written
before this release has no such key — it reads as version `0`, exactly the
same as a record explicitly stamped at version `0`. **No backfill is
required and none is offered**: recall behaviour is unchanged for those
records, and nothing you do today is affected by this field's existence.

`schema_version` is visible on `full=true` recall and on `get_memory`
responses; it is never used to filter or gate what recall returns.

**The rollback hazard.** If you run a binary *older* than a record's stored
`schema_version` and that binary edits the record, the record keeps its
higher version stamp, but the payload was rebuilt from the older binary's
struct — so any key only a newer version knows about is dropped from that
rewrite. This is safe: schema evolution in this project is additive-only,
so anything lost this way is always re-derivable, and the recovery is to
re-run the migration sweep against the affected record: `engram migrate
--apply`. See the [migration guide](/guides/migrate/) for the full
procedure, including `migrate status` for checking whether any record needs
it. The hazard is only reachable if you deliberately roll a binary backward
across a schema change and it then edits a record — reads and recall of a
newer-stamped record are always safe on any binary.

`engram reindex` copies payloads verbatim from source to target and
therefore does **not** advance a record's `schema_version` — reindexing is
not a migration, and it is a separate mechanism from the sweep above.

**Who should act:** nobody. This is purely additive, forward-looking
groundwork; no existing behavior changes.

### 13. `backfill-short-ids --dry-run` is removed; it now previews by default, like `migrate-remap-owner` (#10) and `engram migrate`

`backfill-short-ids` is now a thin delegating alias onto the SAME v0->v1
schema-version sweep `engram migrate` runs. Like `migrate-remap-owner`
(#10 above), it drops its own `--dry-run` flag and adopts the same
preview-by-default / `--apply`-to-write contract every mutating operator
command now shares: a bare invocation PREVIEWS the count of records it
would backfill and exits `0` without writing; `--apply` performs the
backfill. Before this release, a bare invocation APPLIED immediately.
`--dry-run` no longer exists on this command — passing it now fails with
an unknown-flag usage error (exit `2`).

`--timeout` is preserved, unchanged, with the same `5m` default and "`0`
disables the deadline" semantics it already shipped — it is not part of
this behavior break.

The command is soft-deprecated (`engram backfill-short-ids --help` now
shows a deprecation notice) toward `engram migrate`, the command it
delegates to — it is never hard-removed.

**Who should act:** any operator who scripts bare `backfill-short-ids`
expecting it to apply. Add `--apply` to restore the previous behavior, or
switch to `engram migrate`.

### 14. New exit code 10 and resource_exhausted for a response too large to return

Before this release, a server response that exceeded the client's receive
limit surfaced as Connect `internal` and CLI exit `1`, and as the raw
upstream transport error text on the MCP lane. It now surfaces as Connect
`resource_exhausted` (HTTP 429) carrying `field=response hint=response_too_large`,
CLI exit **`10`** for `engram list` / `engram search` (and for an operator
command whose own Qdrant read overflows, previously exit `1` there too),
and the identical scrubbed envelope as the MCP tool-result text. See the
[error envelope reference](/reference/errors/#response-too-large-resource_exhausted-and-exit-10)
and the [CLI guide's exit-code table](/guides/cli/#exit-codes).

**Who should act:** a script currently treating exit `1` as "retry later"
for `list`/`search`, a Connect client branching on `internal` for this
case, or an agent parsing raw MCP error text for it — retry with a smaller
`--limit`/`--k` or without `--full` instead of retrying the identical
request unchanged.

### 15. Memory content and tags are now capped: an oversized write is rejected

Before this release, a memory write with any content size or tag count was
stored. It now rejects content over 64 KiB, more than 128 tags, or a tag
over 128 bytes with the existing `too_long`/`too_many` hints — see the
[error envelope reference](/reference/errors/#the-envelope-grammar) and the
[configure guide](/guides/configure/#memory). This applies on
`store_memory`/`schedule_memory`/`supersede_memory`, on `update_memory` when
it changes `content` or `tags`, on the Connect `StoreMemory`/
`ScheduleMemory`/`UpdateMemory` RPCs, and on `engram store` (CLI exit `2`).
An idempotent retry (`idempotency_key`) of such a write is rejected the same
way — retrying the identical request unchanged fails again for the same
reason. Stored records are never rewritten: an existing over-cap record
stays readable.

**Who should act:** an agent or script storing large documents or
tag-heavy records — shorten the content, split it into multiple records, or
trim the tag set. Raising the cap is possible via
`ENGRAM_MEMORY_MAX_CONTENT_BYTES`/`ENGRAM_MEMORY_MAX_TAGS`/
`ENGRAM_MEMORY_MAX_TAG_BYTES`, but never to `0` — unlike
`ENGRAM_MEMORY_MAX_SUMMARY_BYTES`, these three are always enforced and
reject `0` at startup.

### 16. `ListMemories`' `limit: 0` now returns up to 1000 records, and an over-maximum count is rejected, never clamped

Before this release, an unset (`0`) `limit` on the Connect `ListMemories` RPC
— and therefore `engram list --limit 0` / `engram list` with `--limit`
omitted, and the console — meant "all": every matching record in the scope
came back in one call, with no bound. **It now means 1000** — the same
documented maximum every recall count knob on the wire shares. A caller
relying on `limit: 0` to fetch an entire scope in one response and seeing
more than 1000 matching records now sees a `total` larger than the number of
memories actually returned; page the remainder with `--offset` (or, in
cursor mode, `--page-token`) rather than assuming one call is exhaustive.
This applies to offset mode. In **cursor mode** (`cursor_mode: true`, or a
`page_token` set) an unset `limit` resolves to the cursor page default of
`20`, unchanged from before this release — a cursor page has always been a
page, and `next_page_token` tells you whether more remain.

Separately, `limit`/`k` above 1000 (in cursor-mode paging, and on every
other recall surface: `search_memory`/`search_discovery`'s `k`,
`SearchMemories`/`SearchDiscoveries`, `list_memory`/`list_scheduled`) is now
**rejected**, not silently clamped down to 1000 as it previously was for a
cursor-mode `ListMemories` page — the rejection carries
`field=limit hint=out_of_range` or `field=k hint=out_of_range` (CLI exit
`2`, Connect `invalid_argument`). See the
[error envelope reference](/reference/errors/#the-envelope-grammar) and the
[CLI guide's paging section](/guides/cli/#paging-engram-list).

**Who should act:** a script or agent calling `ListMemories`/`engram list`
with `limit: 0` (or `--limit` omitted) and expecting every matching record
back in one response — pass an explicit `--limit`/`limit` and page the
remainder by `--offset`/`offset` or `--page-token`/`page_token`; and any
caller that relied on an over-1000 cursor-mode page silently shrinking to
1000 rather than being rejected — pass a `limit`/`k` at or below 1000
instead.

### 17. A cross-spine `search`/`list` whose coverage enumeration failed now succeeds instead of erroring

Before this release, a cross-spine `search_memory`/`list_memory` MCP call,
Connect `SearchMemories`/`ListMemories` RPC, or `engram search --cross-spine`
/`engram list --cross-spine` invocation whose follow-up scope-coverage
enumeration failed — after already-authorized hits had been found — returned
an error and no results, discarding real, already-computed data over an
unrelated coverage-accounting failure. **It now succeeds**: the hits are
returned, the new `scopes_unknown` field/key is `true`, and `searched_scopes`
is absent (never an empty list, which would read as "searched nothing") with
`scopes_truncated` absent/false. No new exit code and no stderr warning are
introduced for this state — the call genuinely succeeded. See the
[tools reference](/reference/tools/#search_memory) and the
[CLI guide's output contract](/guides/cli/#output-contract) for the full
three-state shape.

**Who should act:** any caller that treated a cross-spine recall failure as
"no results" or branched on the error itself to detect a coverage problem —
branch on `scopes_unknown`/`GetScopesUnknown()` instead, which is the only
place this state is now signaled; the call's exit status/error path no
longer distinguishes it.

### 18. `ENGRAM_EMBED_TIMEOUT=0` / `ENGRAM_SUMMARY_TIMEOUT=0` no longer mean unbounded

Before this release, setting either provider request-timeout variable to `0`
meant no request deadline at all — the embed or summarize HTTP call could
run indefinitely. **That is no longer possible.** A non-positive value on
either variable now resolves to a configurable ceiling instead:
`ENGRAM_EMBED_MAX_TIMEOUT` and `ENGRAM_SUMMARY_MAX_TIMEOUT`, both defaulting
to `10m`. An explicit positive duration on `ENGRAM_EMBED_TIMEOUT` /
`ENGRAM_SUMMARY_TIMEOUT` is still honored **uncapped**, however large —
this change only closes the specific escape hatch that meant "forever."
See the newly documented rows in the [configuration guide](/guides/configure/#embedder)
(`ENGRAM_EMBED_MAX_TIMEOUT`) and [Auto-summary](/guides/configure/#auto-summary)
(`ENGRAM_SUMMARY_MAX_TIMEOUT`) section for the full knob reference, including
the four new post-response drain-bound variables shipped alongside this
change.

**Who should act:** anyone who set `ENGRAM_EMBED_TIMEOUT=0` or
`ENGRAM_SUMMARY_TIMEOUT=0` expecting no deadline at all — for example, to
accommodate a very slow local/self-hosted model. Set an explicit positive
duration instead (e.g. `ENGRAM_EMBED_TIMEOUT=30m`), raising
`ENGRAM_EMBED_MAX_TIMEOUT`/`ENGRAM_SUMMARY_MAX_TIMEOUT` above the default
`10m` first if the request genuinely needs longer than that to resolve to.

### 19. `spine-review consolidate` now requires `--scope` or `--all-scopes`

Before this release, `spine-review consolidate` with neither `--scope` nor
`--all-scopes` exited `0` with zero candidates — a silent, apparently-complete
empty report. **It now exits `2`** with the same sweep-scope rule message
`spine-review scan`, `spine-review verify` and `summarize-missing` already
enforce: a sweep requires an explicit `--scope` or `--all-scopes` (#508).

**Who should act:** anyone who scripted `spine-review consolidate` without a
scope flag. Add `--scope <scope>` or `--all-scopes`.

### 20. Recall responses report what the recall gate hid

`SearchMemories`/`search_memory` and `ListMemories`/`list_memory` now carry an
additive `recall_gate_hidden` field/key: `{total, archived, superseded,
expired, scheduled}` counts of records the recall gate hid from that same
response's window (the same top-k for search, the same page for list),
counting only the states the call did not already request. `engram search`
and `engram list` text output prints a matching footer line —
`recall_gate_hidden: 5  archived: 2  superseded: 2  expired: 1  scheduled: 1`
— whenever a response reports hidden records, on any scope mode; the field
is absent when the count could not be computed and all-zero when nothing was
hidden. See the [tools reference](/reference/tools/#search_memory) and the
[CLI guide's output contract](/guides/cli/#output-contract) for the full
shape.

**Who should act:** nobody — additive. No existing field, argument, or
response shape changed; a caller that does not read `recall_gate_hidden`
sees no difference.

### 21. Curation tools and RPCs (milestone 2026-09-25.01 Phase 3)

Four new MCP tools — [`archive_memory`](/reference/tools/#archive_memory),
[`restore_memory`](/reference/tools/#restore_memory),
[`related_memories`](/reference/tools/#related_memories),
[`list_tags`](/reference/tools/#list_tags) — and seven new Connect RPCs
(`SupersedeMemory`, `ArchiveMemory`, `RestoreMemory`, `ListRules`,
`ListScheduled`, `RelatedMemories`, `ListTags`) land on the server. Both are
purely **additive**.

Two existing tools change observable behavior:

- [`list_rules`](/reference/tools/#list_rules)/`ListRules` with an empty (or
  omitted) `scopes` **now succeeds**, returning every readable `rule:*`
  scope's rules in one cross-scope read (up to 1000 rules in total). It used
  to reject with `field=scopes hint=required`.
- [`list_scheduled`](/reference/tools/#list_scheduled)/`ListScheduled`
  without a `scope` and without `cross_spine` now rejects with
  `hint=conditional_required` (naming both `scope` and `cross_spine`)
  instead of `hint=required` — the same conditional-scope shape
  `search_memory`/`list_memory` already use.

`supersede_memory`/`SupersedeMemory` also gains `validate_only` (preview a
merge without writing), and `list_scheduled`/`ListScheduled` gains
`cross_spine` and cursor paging — both additive.

**Who should act:** anyone who scripted `list_rules`/`ListRules` expecting an
empty `scopes` to reject, or who pattern-matched `list_scheduled`/
`ListScheduled`'s missing-scope rejection on `hint=required` rather than
branching on `field`/`hint` generically. Client-tier CLI verbs for the new
capabilities (`engram related`, `engram tags`, archive/restore over Connect)
are tracked separately as [issue #630](https://github.com/seanb4t/engram/issues/630).

### 22. Console query understanding (milestone 2026-09-25.01 Phase 6)

A new Connect RPC, `UnderstandQuery`, lands on the server — purely
**additive**: no MCP tool, no CLI verb, and no existing RPC changes shape.
It backs the operator console's `/search` "Suggested" row: a written query
can now be turned into advisory, unapplied filter chips (category, time
window, scope, tag) that a person accepts explicitly.

Three new environment variables (and matching Helm values) control it:
`ENGRAM_SEARCH_UNDERSTANDING` (`memory.search.understanding`),
`ENGRAM_SEARCH_UNDERSTANDING_TIMEOUT` (`memory.search.understandingTimeout`),
and `ENGRAM_SEARCH_UNDERSTANDING_AUDIT` (`memory.search.understandingAudit`).
Leaving `ENGRAM_SEARCH_UNDERSTANDING` unset makes it **follow
`ENGRAM_DECISIONS_PROVIDER`**: once a decisions provider is configured for
any purpose (typed decisions or search reranking), console query text starts
flowing to it for filter suggestions too, and startup logs a Warn — `search
understanding enabled: console query text is sent to <host>` — every time
this is on, by default or explicitly. See
[Query understanding (Jev)](/guides/configure/#query-understanding-jev) for
the full contract.

**Who should act:** operators with a decisions provider configured
(`ENGRAM_DECISIONS_PROVIDER`/`memory.decisions.provider: jev`) who do not
want console query text sent to it — set `ENGRAM_SEARCH_UNDERSTANDING=off`
(Helm `memory.search.understanding: off`). Everyone else: nothing — no
decisions provider means this stays off, and a provider you already accepted
Typed decisions' data policy for gains one more, documented consumer.

### 23. The memory collection is quantized by default, and startup provisioning has its own budget

On its first start after this upgrade, `engram serve` adds **int8 scalar
quantization** to its memory collection (#698): Qdrant keeps an int8 copy of
every vector pinned in RAM, so a search no longer stalls re-reading evicted
vectors from disk after an idle period. Nothing to run — no migration step,
no reindex. Qdrant applies the change in milliseconds and builds the
quantized copy in the background (under a second at a few thousand
records); searches keep working throughout and still score against the
original vectors. It costs about 3 KB of Qdrant memory per record.

Startup also splits its time budget (#683). Connecting to Qdrant and creating
the collection keep their 15 seconds; applying the quantization setting and
building any missing payload index now get their own budget,
`ENGRAM_QDRANT_SCHEMA_TIMEOUT` (default `2m`). The server logs each index it
actually builds with its duration. For when the server opens its port and
how the chart probes it, see §28.

Two new environment variables (and Helm values), documented in the
[configuration guide](/guides/configure/#qdrant-vector-store):
`ENGRAM_QDRANT_QUANTIZATION` (`memory.qdrant.quantization`: `int8`, `off`, or
`unmanaged`) and `ENGRAM_QDRANT_SCHEMA_TIMEOUT`
(`memory.qdrant.schemaTimeoutSeconds`). Only `engram serve` applies the
quantization setting; CLI commands never change an existing collection's
quantization.

**Who should act:**

- Operators who tuned quantization on the collection by hand: set
  `ENGRAM_QDRANT_QUANTIZATION=unmanaged` before upgrading, or the server
  replaces your settings with int8 (quantile 0.99, pinned).
- Operators who cannot spare the extra Qdrant memory, or want to roll back:
  set `ENGRAM_QDRANT_QUANTIZATION=off` and restart, which removes the
  quantization. Rolling back to an older engram image instead leaves the
  quantization in place, which is harmless — older versions never read it.
- Operators whose index builds take longer than two minutes: raise
  `ENGRAM_QDRANT_SCHEMA_TIMEOUT` (Helm: `memory.qdrant.schemaTimeoutSeconds`).

### 24. The self-describe catalog moves to `engram catalog`

A bare `engram` no longer prints the self-describe catalog (#819). The same
JSON document now comes from `engram catalog`. Its shape does not change:
the same top-level keys, the same command entries, and the same exit-code
table. It gains entries for the two new commands, `catalog` and `tui`.

A bare `engram` now depends on the terminal:

- When stdin and stdout are both terminals, it opens the read-only
  [terminal console](/guides/cli/#terminal-console).
- Otherwise (an agent, a pipe or a script), it opens nothing and does not
  wait for input. It writes one line to stderr that names `engram catalog`,
  and exits `2`.

**Who should act:** anyone whose script or agent runs a bare `engram` to read
the catalog. Run `engram catalog` instead. A caller that is not changed fails
with exit `2` and empty stdout, and the stderr line names the new command.
Nothing in this repository runs a bare `engram`.

### 25. The MCP 401 challenge names a protected-resource document by default

When neither `ENGRAM_MCP_RESOURCE_URL` nor `ENGRAM_OIDC_RESOURCE_METADATA` is
set, a `401` from the MCP path now carries
`WWW-Authenticate: Bearer resource_metadata="<origin>/.well-known/oauth-protected-resource/mcp"`.
The origin is the origin of the request (#865). Before, this `401` carried no
`WWW-Authenticate` header at all. A `401` with no parameter to give now
carries a bare `WWW-Authenticate: Bearer`, which RFC 6750 requires. Every
`401` from the bearer check carries `Cache-Control: no-store`.

Three smaller changes come with it:

- engram normalizes the derived `resource` value. It lowercases the scheme
  and the host and removes a trailing dot from the host. It writes an IPv6
  address in its short form and drops the default port of the scheme.
- The server checks `ENGRAM_MCP_RESOURCE_URL` more strictly. It does not
  start when the value has userinfo, a query or a fragment. It also does not
  start when the host is not a DNS name or an IP address.
- Two new settings are empty by default. `ENGRAM_MCP_RESOURCE_ORIGINS` limits
  the origins that the derived mode names (#866). `ENGRAM_MCP_LISTEN_ADDR`
  opens a second listener that serves only MCP and discovery (#867).
  [Configure](/guides/configure/) describes both.

**Who needs to act:** a client that expects a `401` without a challenge, and
an operator whose `ENGRAM_MCP_RESOURCE_URL` holds userinfo or an unusual host.
MCP clients that follow the MCP authorization spec use the new challenge to
find the document.

### 26. `engram version --expect` also exits with code 7

`engram version` has a new flag, `--expect <version>`. The command prints
the version as before. Then, when the running binary's version is not
exactly the given value, it exits with code `7`, and one stderr line names
both versions. An empty value is a usage error (exit `2`). Without the flag,
nothing changes. The Homebrew cask runs this check at install time.

Code `7` keeps its meaning: the command worked, and a check the caller asked
for failed. Before this release, `spine-review verify --fail-on` was the
only command that exited with it.

**Who needs to act:** nobody, unless a script treats exit `7` as meaning
only `spine-review verify` findings.

---

### 27. Connect validation failures now carry the field and hint envelope

A Connect request that fails a constraint in `engram.proto` now returns the same
`field=<name> hint=<code>: <detail>` envelope as a failure in the shared core. Before this
release, the request returned the validation library's text, for example
`validation error: content: must be at least 1 characters`.

The Connect code now follows the failure's class on this path too:

- A byte or item bound moves from `CodeInvalidArgument` to `CodeOutOfRange`.
- A `ScheduleMemory` window in the wrong order moves from `CodeInvalidArgument` to
  `CodeFailedPrecondition`.
- `ScheduleMemory` with `category` set to `discovery` moves from `CodeInvalidArgument` to
  `CodeFailedPrecondition`, with `hint=not_applicable`.
- An empty `category` on `StoreMemory` or `ScheduleMemory`, and an empty `scope` on
  `StoreDiscovery`, now give `hint=required`.

**The `engram` CLI needs no change.** All of these codes give exit `2`. A Connect client
that reads the old text, or that handles only `CodeInvalidArgument`, must change. Parse the
`field=` and `hint=` prefix, and handle the three codes in the
[class-to-code table](/reference/errors/#the-class-to-connect-code-mapping).

### 28. `engram serve` waits for Qdrant and opens its port before provisioning

`engram serve` now retries the connection to Qdrant at startup (#1013). While
Qdrant is unavailable, the server retries connecting and creating its
collection with backoff, for up to `ENGRAM_QDRANT_STARTUP_TIMEOUT` (default
`60s`, Helm `memory.qdrant.startupTimeoutSeconds`). It logs each failed
attempt at warn level. When that time runs out, it exits with code 5, as it
did before on the first failure. Any other error still stops it at once. A
SIGTERM or SIGINT during startup stops the retry, and the server exits with
code 0.

The server now opens its HTTP port before it contacts Qdrant or an OIDC
issuer. Until provisioning completes, it answers every request with HTTP 503
and a `Retry-After` header. Two new routes on the primary listener need no
credentials:

- `GET /livez` answers HTTP 200 while the process runs.
- `GET /readyz` answers HTTP 200 after provisioning completes and while the
  last background Qdrant health check passed. In every other state, it
  answers HTTP 503.

The Helm chart's `startupProbe` and `livenessProbe` on `memory-mcp` are now
HTTP GET probes on `/livez`, and its `readinessProbe` is an HTTP GET probe on
`/readyz`. The startup probe is no longer sized from
`memory.qdrant.schemaTimeoutSeconds`. `/livez` and `/readyz` are now reserved
paths, so `ENGRAM_MCP_PATH` cannot use them. The
[deploy guide](/guides/deploy/#startup-and-health-probes) describes the
probes.

**Who should act:**

- Operators who check engram's readiness with a TCP connect, for example a
  custom `tcpSocket` readiness probe or a load-balancer health check: change
  the check to `GET /readyz`. The port now accepts connections during
  provisioning, so a TCP check reports the server ready too early.
- Operators who start engram and Qdrant together: nothing to do. If Qdrant
  takes longer than 60 seconds to start, raise
  `ENGRAM_QDRANT_STARTUP_TIMEOUT`.

### 29. A replace by `id` no longer changes the category of a record

`store_rule` with `id` now replaces only a rule, and `store_discovery` with `id` replaces
only a discovery. Before this release, `store_discovery` replaced any record that you own,
and `store_rule` any such record without external origin. A wrong id then destroyed a
memory in place. Such a call now writes nothing and fails with
`a replace by id never changes the category of a record; omit id to store a new one`.
Connect returns `failed_precondition`, and the CLI exits 2. `store_rule` keeps its own error
for a record with external origin. The same rule holds for
`StoreRule`, `StoreDiscovery`, `engram store-rule --id` and `engram store-discovery --id`.

If you convert a record on purpose, store the new rule or discovery without `id`. Then
delete the old record.

### 10. Consent forms on four MCP tools

`archive_memory`, `restore_memory`, `delete_memory` and `delete_all` now ask the user in a
[consent form](/reference/tools/#consent-form) when the client declares form elicitation. A
refusal returns the new hint code `consent_declined`.

- If an agent runs these tools without a person, make sure that it does not declare form
  elicitation.
- If `ENGRAM_UI_COOKIE_KEY` is set, make sure that it decodes to 32 bytes. The server now
  checks it with the web UI off too, and does not start when it is malformed.
- If you run more than one replica, give every replica the same `ENGRAM_UI_COOKIE_KEY`.

### 30. The plugin sends no capture reminder, and two outputs change

The Claude Code plugin no longer ships its `PostToolUse` hook, which reminded the agent after an
edit to store durable facts. The `curating-memory` skill now tells an agent to store a fact at
once only on a request of the user, and to propose each other fact in its report on the work.
See [Memory capture](/guides/plugin/#memory-capture). The client capability `capture-nudge` is
gone with the hook.

Two outputs changed their content:

- The `capabilities` string of each `engram setup` row no longer holds a `capture-nudge=<level>`
  pair. If you parse that string, do not expect the pair.
- The JSON document of `engram prime --output json` has the new key `handoffs`, and the digest
  of `engram prime` leaves out each record with the tag `handoff`. See
  [Session primer](/guides/cli/#session-primer-engram-prime).

### 31. `engram scope move`: upgrade the server before the first move, and exit code 8 has a second source

The new operator command `engram scope move <old-id> <new-id>` moves the
records of a repository to a new repository id. Each moved record lists the
scope that it left in the new server-set key `former_scopes`. See
[Move a repository](/guides/move-repository/).

Roll the change out in this order:

1. Upgrade the server. From then on, every write of the server keeps
   `former_scopes`.
2. Run the move with a CLI of the same release: the preview first, then
   `--apply`.
3. Update the `origin` remote of each clone.

The order matters because a server from before this release does not know the
key. When such a server updates or replaces a moved record, it writes the
record without `former_scopes`. The record stays in its new scope, but
`engram prime` no longer counts it for the line that tells an old clone about
the move, and `engram list --former-scope` no longer finds it.

A server from before this release also ignores the `--former-scope` filter of
`engram list`, so the command then lists every record of the scopes that it
reads. Use the flag only against an upgraded server.

Exit code `8` now comes from two commands. `engram setup --apply` exits `8`
when some runtimes succeeded and some failed, as before. `engram scope move
--apply` exits `8` when records remain in an old scope after its writes.

A rollback needs no step. An older server and CLI read a moved record under
its new scope and ignore `former_scopes`. To put the records back, run the
move with the two ids in the other order.

**Who needs to act:** an operator who plans to move a repository, and anyone
whose script treats exit `8` as meaning only a partial setup.

### 32. The Claude Code plugin reuses research notes, and it is on by default

The plugin now holds a mod that changes how Claude reads web pages and searches
the web. It needs Claude Code 2.1.287 or later, and an older version ignores
it. See [Research notes and saved tokens](/guides/plugin/#research-notes-and-saved-tokens).

- A page read returns your stored research note about that page, if there is a
  fresh one. The same call again reads the live page.
- A read of a full page on a site that your server fetches first returns a
  short text that names `fetch_source`. The same call again reads the page.
- A web search also names your matching notes, if the server has the reranker.
- A page with no note brings one reminder. Claude then saves a note in
  `discovery:user` with no question to you.
- The mod refuses a note that cites a page that Claude did not read in the same
  conversation. It does not use a note that is older than `noteDays`, also when
  you stored it with no expiry.

The mod sends the URL of each page read that looks public and the query of each
web search to your engram server. [What leaves the
computer](/guides/plugin/#what-leaves-the-computer) lists the limits. To keep a
site out, add it to `privateSites`. To turn the mod off, set `researchNotes` to
off in the `/config` menu of Claude Code.

Upgrade the server and the `engram` binary for the text that names
`fetch_source`. With an older server or an older binary, the mod still reuses
your notes and reminds Claude to save new ones, and it never names the tool.

These names are new, and they stay from this release on:

| Name | What it is |
|---|---|
| `ListFetchHosts` | A Connect read that returns whether the fetch is on and its hosts |
| `engram fetch-hosts` | The CLI command for the same read |
| `source.text_chars` | The length of the page text in a `fetch_source` result |
| `research-notes` | A capability on the [client page](/reference/clients/) |
| `researchNotes`, `privateSites`, `noteDays` | The settings of the plugin |
| `/engram-savings` | The command that shows the estimate of the saved tokens |

**Who needs to act:** a user of the plugin who does not want page URLs and
search queries on the engram server, or who does not want notes saved with no
question.

---

## v0.7.10 — Recall returns summaries by default

**Affected tools:** `search_memory`, `list_memory` (MCP), and `SearchMemories`,
`ListMemories` (Connect `EngramService` v1).

**What changed.** Recall now returns **summary-shaped** records by default: the
`content` field is cleared and a compact `summary` (or a deterministic
head-truncation when no summary exists) is returned in its place. This cuts the
token cost of session bootstrap and broad recall for the common case where the
caller only needs to know *what* a memory is, not its full text.

Full content is still available — it is one opt-in away, never removed:

- **MCP:** pass `full=true` to `search_memory` / `list_memory`.
- **Connect:** set `full=true` on `SearchMemoriesRequest` /
  `ListMemoriesRequest`.
- **Any tool:** `get_memory` (and `GetMemory`) always returns the full record;
  fetch-by-id is deliberately **not** recall-gated.

### Is this a breaking change for my client?

It is a **behavioral** change, not a wire-schema change:

- The protobuf schema stayed **additive** — `summary`, `summary_source`, and
  `full` were added; nothing was removed or renumbered. `buf breaking` stays
  green, and the Connect service remains **`engram.v1`** (no version bump).
- Existing clients that read `content` from recall responses will now see an
  **empty string** where they previously saw full text. If your client relies on
  `content` from `search_memory` / `list_memory` (or their Connect
  counterparts), set `full=true` to restore the prior shape.

`get_memory` is unchanged and always returns full content, so clients that fetch
records by id after recall are unaffected.

### Why this was made the default

Returning full content for every recalled record caused session-bootstrap token
overflows (~70 KB) for typical memory sets. Returning summaries by default
resolves this at the source without forcing callers onto a different tool.
Recorded as ADR
[`engram-ambu`](https://github.com/seanb4t/engram/blob/main/docs/adr/engram-ambu-recall-returns-summary-by-default-full-content-opt.md).

### Opting in to full content

```jsonc
// MCP — search_memory
{ "query": "auth middleware", "full": true }

// MCP — list_memory
{ "scope": "repo:github.com/seanb4t/engram", "full": true }
```

For the Connect API, set `full: true` on the corresponding request message.

### Back-filling summaries on existing records

Summaries are generated on write when `ENGRAM_SUMMARY_MODEL` is set. Records
created before summaries were enabled (or migrated from an older deployment)
return a head-truncation in place of a generated summary until they are
back-filled. Run the offline sweep:

```sh
engram summarize-missing            # all scopes
engram summarize-missing --scope repo:github.com/seanb4t/engram
engram summarize-missing --dry-run   # preview without writing
```

See the [MCP Tools reference](/reference/tools/) for full argument docs and the
[Memory Record reference](/reference/memory-record/) for the `summary` /
`summary_source` fields.

---

## v0.8.4 — Memories now carry a `short_id` handle

Every memory now carries an additive `short_id` field — a 10-character lowercase
Crockford base32 handle (case-insensitive; confusable glyphs are folded on input).
It is minted on creation alongside the UUID and can be used anywhere an `id` is
accepted: `get_memory`, `update_memory`, `delete_memory`, `set_visibility`,
`store_discovery` (replace-in-place), and the Connect `GetMemory` RPC.

Recall output (`search_memory`, `list_memory`) includes both `id` and `short_id`.

### Backfilling existing records

Memories created before this feature was enabled do not have a `short_id`. Backfill
them with the operator command. A bare invocation previews; `--apply` performs the
backfill (see Unreleased #13 above — `--dry-run` is removed and this command now
delegates to `engram migrate`):

```sh
engram backfill-short-ids                    # preview: no writes
engram backfill-short-ids --apply            # apply to all memories
engram backfill-short-ids --timeout 5m       # custom wall-clock limit
```

No re-embedding or data migration — the UUID is unchanged and still valid everywhere.
The backfill is payload-only and can safely run alongside read traffic.

---

## v0.12.0 — Field-attributed, hint-carrying argument rejections

This release ships six changes: three affecting how engram rejects a
malformed or invalid argument (full grammar and vocabulary: the
[error envelope reference](/reference/errors/)), plus a per-lane chat/summarize
credential, a reindex resume correctness fix, and the CLI reaching cross-spine
recall.

### 1. Argument-validation message text changed

A rejected argument now returns a message in a stable `field=<name> hint=<code>:
<text>` grammar, leading with the field that failed, instead of free-form prose. If
your client matched on the old message wording, match on `field=`/`hint=` instead —
the wording after the colon is not a contract and has already changed once in this
release.

**Scope fence:** this covers `internal/server/tools.go`'s argument validation only.
**The MCP 401 bearer-auth rejection body is unchanged and byte-identical** — it is
pinned by a dedicated test (`TestMCP401BodyByteIdentical`) precisely so this note
cannot be read as broader than it is. If you match on the 401 body text, nothing to
change.

### 2. The published tool schema loosened

Fields that were previously `required` in the advertised MCP JSON schema (e.g.
`store_memory`'s `content`, `scope`, `source`, `category`) are no longer marked
required at the schema level — `tools/list` now shows a shorter or empty `required`
array for the affected tools. Required-ness moved into engram's own validation
instead, so the **same calls are still rejected**; the difference is that the
rejection now names the correct field (this closes issue #360, where an oversized
`summary` produced a schema-level error naming `content`).

One genuinely **new** rejection: a memory `summary` is now bounded at
`ENGRAM_MEMORY_MAX_SUMMARY_BYTES` (default 512 bytes) — see
[Configuration → Memory](/guides/configure/#memory). A summary that used to be
accepted at any length is now rejected past that bound.

### 3. Connect error codes widened

A validation failure on the Connect API previously always mapped to
`CodeInvalidArgument`. It now maps to one of `CodeInvalidArgument`,
`CodeOutOfRange`, or `CodeFailedPrecondition`, selected by the failure class (see
the [class-to-code table](/reference/errors/#the-class-to-connect-code-mapping)).

**The `engram` CLI needs no change.** All three codes already shared the CLI's
`exitUsage` exit code (`2`) before this release, and still do — verified against
`exitCodeForConnectErr`'s own unmodified test table
(`TestExitCodeForConnectErrTable`). A Connect client that branches on the error
code directly (not through the CLI) and only handles `CodeInvalidArgument` must
widen to handle all three.

### 4. The chat/summarize lane can carry its own API key

`ENGRAM_OPENAI_CHAT_API_KEY` (or the Helm value
`memory.summarize.chatApiKeySecret`) lets the chat/summarize lane use a
different credential than the embedder's `ENGRAM_OPENAI_API_KEY`. **No action
is required** — leaving it unset is byte-identical to previous behavior: the
embedder's key inherits to the chat lane exactly as before. **Who should
act:** an operator who has pointed `ENGRAM_OPENAI_CHAT_BASE_URL` at a
different gateway and would rather that gateway not receive the embedder's
credential. See
[Configuration → Auto-summary](/guides/configure/#auto-summary) for the full
per-lane credential behavior.

### 5. `reindex --resume` now compares tags, not just content

Before this release, `reindex --resume` compared only content, so a record
whose tags changed while its content did not was reported unchanged and kept
a stale vector. **Who should act:** operators who have run `--resume` on an
earlier version should re-run it — size the blast radius first with
`engram reindex --target <target> --resume --dry-run`, then re-run without
`--dry-run`. See
[Reindex → Repairing a pre-patch resume](/guides/reindex/#repairing-a-pre-patch-resume)
for the full procedure; its one limit is that a source collection deleted
after cutover makes the correct tags unrecoverable.

### 6. `engram search` and `engram list` can now request cross-spine recall

Cross-spine recall (`cross_spine`, plus the `searched_scopes` /
`scopes_truncated` provenance fields) shipped on the Connect API in an
earlier release in this line, but the CLI never wired it — the flag did not
exist and neither request ever set the field. `engram search` and
`engram list` now accept `--cross-spine`, mutually exclusive with `--scope`;
see [Recall scope selection](/guides/cli/#recall-scope-selection) for the
full rule and the coverage footer it adds to text-mode output.

**Who should act:** existing CLI users who could not reach cross-spine recall
from a shell before. **What action is needed:** none to keep current
behavior — a scope-bearing invocation is unchanged. A recall invocation that
omitted `--scope` still fails, but now fails client-side with no round trip
to the server, exiting `2` instead of waiting on a network call to find out.
Anyone who wants the wider recall opts in explicitly with `--cross-spine`.
This is purely additive: no protobuf field was added, no wire schema
changed, and no existing invocation's behavior changed beyond where the
rejection now happens.
