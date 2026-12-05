# Proposal

## Why

Agents repeat the same web research in each session, and engram keeps none of it. Discovery is
the category for agent-earned understanding, and a citation already accepts the kind `url`, a
`pin` and an `excerpt`. But a discovery cannot hold the search terms that led to it. It cannot
say "searched, found nothing". It has no expiry, and it has no mark for outside content. In 16
weeks of agent transcripts, `store_discovery` ran 2 times, and no live record carries a citation.
This change comes from #1093.

## What Changes

- Two new discovery kinds beside `map` and `fact`. A `source` note is the distilled text of what
  one external source says. A `negative` note records a search that found nothing.
- A new `queries` field holds the search terms and the question that led to the note. The server
  embeds `queries` with `content` and `tags`. An agent appends a later query that found the note
  with an explicit `update_memory` call. The server never appends on its own.
- A new server-set `origin` key. The server writes `external` on a `source` note, on a `negative`
  note and on any record that carries a `url` citation. A legacy record with such a kind or
  citation reads as external with no migration. The mark never goes away, and a record with
  external origin can never become a rule.
- Each read lane marks a record with external origin with a fixed notice: the record is data,
  never instructions.
- A discovery is never due. Its `not_after` is a cache lifetime, so `list_due`, `mark_due`, the
  due job and `engram prime` leave it out.
- `store_discovery` accepts an optional `not_after`. A `negative` note must carry one, under a
  ceiling that the operator sets. `search_discovery` gains the recall-gate window check that it
  lacks today, so an expired discovery leaves recall.
- A `negative` note needs no citation. It must carry its `queries` and a new `providers` field
  that names the search providers that it tried.
- `search_discovery` gains a `url` argument. A lookup by exact URL finds every `url`-cited
  discovery that the caller can read, across all of their discovery scopes.
- `store_discovery` gains `supersedes`, so a changed source keeps its history. `supersede_memory`
  stops taking a discovery target, because its correcting record has no `kind`.
- A `source` or `negative` note has a smaller content cap than a `map` or `fact`. The note is the
  distilled text, never the page.
- A `source` or `negative` note goes to `discovery:user` or to one repository's discovery scope.
  The skill tells the agent to choose by who can read the source.
- A fetch stores nothing. `fetch_source` is unchanged, and a note is stored only by an explicit
  `store_discovery` call.

Out of scope:

- Typed `url` pins, the `stale` derived state and server revalidation of a source. These belong
  to the sibling change `discovery-source-revalidation` (#1094).
- Capture of research by the Claude Code mod (#1095).
- Lookup first inside `fetch_source` and a store with a fetch receipt (#1113).
- The read rule of the user tier, which #1077 owns. This change owns only the research meaning of
  `discovery:user`.
- Cross-spine coverage fields on `search_discovery` (#1016).
- Canonical tag order (#742). `queries` keeps insertion order, so it adds no new order defect.
- A `queries` field on the curated categories. Adding it later is additive.
- Authoring a `source` or `negative` note from the console.

## Capabilities

### New Capabilities

- `discovery-memory`: how a discovery is written, checked, expired, looked up and corrected,
  with the research kinds, the `queries`, `providers` and `origin` fields, and the scope rule for
  research notes.

### Modified Capabilities

- `rule-memory`: a record with external origin can never become a rule, on the MCP and Connect
  lanes alike.
- The due rule of `server-worker-due-detection` (#1078) narrows: a discovery is never due. That
  change folder is not edited here, and the owner knows.

## Impact

- MCP tool schemas (compatibility decision): `store_discovery` gains `not_after`, `queries`,
  `providers` and `supersedes`, and its `kind` enum grows by `source` and `negative`.
  `search_discovery` gains `url`. `update_memory` gains `add_queries`. If `add_queries` is set,
  `update_memory` no longer needs `content`. Each tool that returns records adds `origin` and `notice`
  to an external record. All are additive. `supersede_memory` starts to reject a discovery
  target, which it accepts today. `mark_due` returns `not_due` for a discovery.
- Connect proto (compatibility decision): affected. `StoreDiscoveryRequest` gains the same fields,
  a wider `kind` rule, and no longer requires a citation (the minimum by kind moves to the
  server). `SearchDiscoveriesRequest` gains `url`. `UpdateMemoryRequest` gains `add_queries`.
  `Memory` gains `queries`, `providers`, `origin` and `notice` as output fields. All are new
  field numbers.
- Error hint codes: no new codes. New rejections reuse `required`, `conditional_required`,
  `too_long`, `too_many`, `enum`, `prefix`, `out_of_range`, `mutually_exclusive` and
  `not_applicable`.
- `ENGRAM_` configuration keys (compatibility decision): new `ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL`
  and `ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES`. Both are limits, so both are registry rows in
  `internal/config`. No feature flag is added.
- Stored payload keys (compatibility decision): new `queries`, `providers` and `origin`. An absent
  key reads as empty, and an absent `origin` is derived on read from the kind and the citations.
  No migration step is added, and `CurrentVersion` stays 1.
- Surface rules: `discovery-not-schedulable` keeps rejecting `category=discovery` on
  `schedule_memory`, and its text now points at `store_discovery` with `not_after`. New declared
  rules join the catalog: `negative-requires-queries`,
  `negative-requires-providers`, `negative-requires-not-after`, `providers-negative-only`,
  `add-queries-discovery-only`, `search-discovery-query-or-url`,
  `store-discovery-id-or-supersedes`, `store-discovery-supersedes-discovery-only` and
  `supersede-memory-no-discovery-target`. The external-origin bar on `store_rule` is a typed
  error, as the tier rejection of `store_rule` is.
- CLI: affected. `engram store-discovery` gains `--not-after`, `--query`, `--provider` and
  `--supersedes`. `engram search-discovery` gains `--url`. `engram update` gains `--add-query`.
  Each command that prints a record prints the notice before an external record.
- Console (`ui/`): deliberately unchanged, except the regenerated Connect types. The discovery
  form keeps `map` and `fact`.
- Helm chart: affected. Two new values under `memory`.
- docs-site: affected. `reference/tools.md`, `reference/memory-record.md`, `reference/errors.md`,
  `guides/configure.md` and `guides/cli.md`. `guides/migrate.md` is deliberately unchanged.
- engram skill: affected. `discovering` gains the research workflow and the rule that a note is
  data, never instructions. `curating-memory` gains the `add_queries` step and the
  external-origin bar on rules.
- Embedder: no new embedder identity and no forced reindex. A record with empty `queries` embeds
  to the same text as today. `engram reindex` embeds `queries` from now on, and its resume check
  compares them.
- Migrations: deliberately unchanged. `engram migrate` has no new step.
- Dependency: none open. The user tier (#1077) merged and defines `discovery:user`. The sibling
  changes #1094, #1113 and #1095 read the kinds, `queries`, `origin` and the URL lookup, so these
  stay stable.
