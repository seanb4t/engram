# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/discovery-memory/spec.md` and
the `specs/rule-memory/spec.md` delta. These facts were checked in the code on 2026-12-01.

- `storeDiscoveryArgs` in `internal/server/tools.go` has `content`, `kind`, `citations`, `scope`,
  `tags`, `summary` and `id`. It has no validity window. `validateStoreDiscovery` accepts only
  `map` or `fact`, requires a `discovery:` scope prefix, and calls `validateCitations` with a
  minimum of 1. `StoreDiscoveryRequest` in `proto/engram/v1/engram.proto` has the same rules as
  protovalidate constraints (`kind` in `map`, `fact`, and `citations` `min_items: 1`).
- With `id` set, `deps.storeDiscovery` replaces a discovery in place. It writes with
  `Store.Upsert` and keeps the `short_id`. It sets `source` to `agent-inferred`.
- `schedule_memory` rejects `category=discovery` in `parseWindow` through the declared rule
  `RuleDiscoveryNotSchedulable` (`discovery-not-schedulable`) in `internal/surfaces/rules.go`.
  The rule text is also marked in the proto, the `curating-memory` skill and
  `reference/tools.md`.
- `Citation` in `internal/store/store.go` has `kind` (`file`, `commit`, `url`, `repo`), `ref`,
  `locator`, `pin` and `excerpt`. No payload index covers `citations[].ref` (`ensureIndexes`).
- `EmbedText` in `internal/store/store.go` returns `content`. If tags exist, it adds
  `"\n\ntags: "` and the tags joined in slice order. `deps.updateMemory` re-embeds on a tags-only update.
  `Store.Reindex` re-embeds with `EmbedText(m.Content, m.Tags)`, and its resume check compares
  `content`, `tags` (order-independent, `tagsEqual`) and the embedder identity.
- `related_memories` builds citation edges from a nested match on citation `kind` plus `ref`
  (`internal/store/relatedmemories.go`).
- `Store.SearchDiscovery` filters on `category`, `scope`, `kind`, the owner-or-shared read rule,
  `superseded_by` and `archived_at`. It does not apply `activeWindowConditions`, which
  `Store.Search` and `Store.List` apply. A discovery has no window today, so the gap is not
  visible yet.
- `Store.PruneExpired` deletes every record with `not_after` before the cutoff, for every
  category (`expiredFilter` in `internal/store/spine.go`).
- `supersede_memory` accepts a discovery target today. `validateSupersedeTargetState` refuses
  only a `rule` target and an already-superseded target. The correcting record comes from
  `storeArgs.toMemory`, so it has no `kind`, a citation minimum of 0, and no `discovery:` scope
  check. A discovery superseded this way loses its kind.
- `store_rule` with `id` resolves the record with `OwnedOrAbsent` and replaces it in place as a
  rule. It does not check the category of the record that it replaces. So a caller can turn a
  discovery that it owns into a rule today.
- `internal/migrate` holds one registered step, v0 to v1 (`short_id`). `CurrentVersion` is 1.

## Goals / Non-Goals

**Goals:**

- A research note and a negative result are first-class discoveries, with the same three lanes
  as `map` and `fact`.
- Every new key is additive. A legacy record reads the same as before.
- The server sets `origin`. No client can clear it, and no write turns it into a rule.
- A negative result always expires within the operator ceiling.

**Non-Goals:**

- A server write that the user did not ask for. The server never appends a query or fetches a
  source.
- Revalidation, typed `url` pins and the `stale` state. The sibling change
  `discovery-source-revalidation` builds on the fields that this change adds.
- URL normalization. The lookup matches the stored `ref` exactly.

## Decisions

### D1: Two new kinds, `source` and `negative`

`kind` grows to `map`, `fact`, `source` and `negative` in `validateStoreDiscovery`, in the MCP
schema text and in the proto `in` list. A `source` keeps the citation minimum of 1. A `negative`
takes a minimum of 0, so `validateCitations` gets the minimum by kind. The exact names are an
open question.

- Alternative: one `research` kind with a `found` flag. Rejected. A negative result has other
  required fields and a required expiry, and a flag hides that in a second field.

### D2: `queries` is a discovery field, embedded after the tags

`queries` is a list of strings on `storeDiscoveryArgs`, `StoreDiscoveryRequest`, `store.Memory`
and the payload. `EmbedText` gains a third input. If the list is not empty, it appends
`"\n\nqueries: "` and the queries joined by `"; "` after the tag part. So a record with empty
`queries` embeds to the same text as today. Order is insertion order, and duplicates are
removed on write. The caps are constants beside `maxDiscoveryCitations`: 32 entries of 512
bytes.

- Alternative: store the queries as tags. Rejected by the owner (clarify Q3). Tags are a curated
  vocabulary, `list_tags` counts them, and a filter on them is a hard AND.
- Alternative: a second vector for the queries. Rejected. It needs a named-vector collection
  change and a reindex of every record, for a gain that is not measured.

### D3: An explicit append through `update_memory`

`update_memory` gains `add_queries`. It is valid only on a discovery, so the curated categories
get `field=add_queries hint=not_applicable`. The handler merges the list, keeps the order, drops
duplicates and re-embeds, because the embedded text changes. A merge past 32 entries fails with
`hint=too_many` and writes nothing. The ownership gate of `update_memory` applies unchanged. The
`discovering` skill tells the agent to append the query after a note answered it.

- Alternative: the server appends each `search_discovery` query that returns the note. Rejected.
  A read then becomes a write and a re-embed, which breaks the explicit-memory rule. Noisy
  queries also move the vector.
- Alternative: a new `append_queries` tool. Rejected. `update_memory` already carries the
  ownership gate, the re-embed path and the three lanes.

### D4: `origin` is derived by the server and sticky

A pure function `externalOrigin(kind, citations)` returns true for `source`, for `negative`, and
for any citation of kind `url`. Every write path calls it: `store_discovery`, `store_memory`,
`schedule_memory`, `supersede_memory` and `update_memory`. The payload key `origin` holds
`external` or is absent. A write never removes it. If any target has `external`, the
superseding record takes it. No MCP argument or proto request field carries `origin`, and `Memory` carries
it as an output field.

- Alternative: a client-set flag. Rejected. A client can forget it, and the mark exists to stop a
  write path from trusting outside text.
- Alternative: mark only the two new kinds. Rejected. A `fact` with a `url` citation and an
  excerpt holds outside text too.

### D5: `not_after` on a discovery, with a ceiling for `negative`

`store_discovery` gains an optional RFC 3339 `not_after`, parsed as `parseWindow` parses it. A
malformed value gets `hint=format`. A value that is not in the future gets `hint=ordering`.
A `negative` must carry it
(`hint=conditional_required`) and must stay within `ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL` of the
store instant (`hint=out_of_range`). `store_discovery` takes no `not_before`, because a deferred
reveal of research has no use.

`RuleDiscoveryNotSchedulable` stays. `schedule_memory` still rejects `category=discovery`, and
the rule's message changes to "discovery is not schedulable, use store_discovery with
not_after". The marked text in the proto, the skill and `reference/tools.md` changes with it
through `task surfaces:gen`.

- Alternative: let `schedule_memory` take a discovery. Rejected. That path skips the kind and
  citation checks of `store_discovery`.

### D6: The recall gate covers discoveries

`Store.SearchDiscovery` and `Store.SearchDiscoveryReranked` append `activeWindowConditions`, the
same gate that `Store.Search` uses. `list_memory`, `search_memory`, `list_scheduled`,
`get_memory` and `prune-expired` need no change: they already treat `not_after` the same way for
every category. If the sibling change `mcp-events-memory-revealed` lands first with its extracted
`recallGateConditions`, the discovery read uses that helper instead.

### D7: A negative needs queries and providers

`providers` is a list of strings, valid only on `negative` (`hint=not_applicable` elsewhere),
with 16 entries of 128 bytes. A `negative` without `queries` or `providers` fails with
`hint=conditional_required`. `providers` is not embedded, because it names tools and not
meaning.

### D8: Lookup by URL extends `search_discovery`

`search_discovery` gains `url`. Exactly one of `query` and `url` is set. Both set fails with
`field=url hint=mutually_exclusive`, and neither fails with `field=query hint=conditional_required`.
A URL lookup ignores `scope` and `cross_spine` and reads every discovery scope that the caller
can read. It uses a Qdrant scroll. The filter holds a nested match on `citations` for `kind`
`url` and the exact `ref`. It also holds the owner-or-shared condition and the full recall gate.
The limit is `k`, with
the existing default and maximum. `ensureIndexes` adds a keyword index on `citations[].ref`.

- Alternative: a new `lookup_discovery` tool. Rejected. It copies the read gate, the lanes and
  the ranking hook of `search_discovery` for one argument.
- Measurement to take before shipping: that Qdrant accepts a keyword payload index on
  `citations[].ref` and that the nested filter uses it, at production shape.

### D9: `store_discovery` supersedes with history

`store_discovery` gains `supersedes`. It reuses `resolveAndAuthorizeSupersedeTargets`,
`validateSupersedeTargetState` and `Store.Supersede`, so the single-live-head rule, the
not-found discipline and the race handling are the same as `supersede_memory`. A new check
rejects a non-discovery target with `field=supersedes hint=not_applicable`. `id` and
`supersedes` together fail with `hint=mutually_exclusive`. `id` still replaces in place. The
skill gives the choice: for a changed source, use `supersedes`. For a typo, use `id`.

`supersede_memory` gains the opposite check: a discovery target fails with
`field=supersedes hint=not_applicable`, and the message names `store_discovery`. This is a
compatibility decision. Today `supersede_memory` on a discovery makes a record without `kind`.
So the change closes a defect, and it removes no working use.

### D10: A smaller content cap for research notes

`ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES` (default 8192) caps the `content` of a `source` or
`negative`. `map` and `fact` keep `maxDiscoveryContentBytes` (64 KiB). The server cannot tell a
page from a note. The cap stops a whole page, and the skill holds the rest of the rule.

### D11: Scope of a research note

A `source` or `negative` must be in the user-tier discovery scope that `user-scope-tier` defines,
or in a `discovery:repo:` scope. Any other scope fails with `hint=prefix`. The server cannot know
who can read a source, so the agent chooses, and the skill states the rule: a public source goes
to the user tier, and a source private to one repository stays in that repository.

### D12: The external-origin bar on rules

`deps.storeRule` reads the record that `id` names after `OwnedOrAbsent`. If the record has
external origin, the call fails with `field=id hint=not_applicable`. The check uses the stored
key or `externalOrigin` on the stored kind and citations, so a legacy record is safe before the
migration runs. The bar is a new declared rule, `external-origin-never-rule`, in
`internal/surfaces/rules.go`, so the catalog and the docs state it.

- Not proven: whether the MCP `store_memory` and `supersede_memory` handlers accept
  `category=rule`. `validateStoreArgs` checks only that `category` is not empty, and the Connect
  lane has an allowlist. Task 5.4 finds out and closes any such path for an external target.

### D13: Payload keys and the migration step

The new keys are `queries`, `providers` and `origin`. An absent key reads as empty, so no read
needs a migration. One registered step, v1 to v2, stamps `origin` `external` on each legacy
record that `externalOrigin` marks. It declares itself reversible, because removing the key
restores the old payload. It runs only under `engram migrate --apply`, and the startup status
probe reports it as pending. `CurrentVersion` becomes 2. The issue reports that no live record
carries a citation, so the step is expected to touch few records.

### D14: Embedding, reindex and the embedder identity

The embedder identity stamp names the embedder configuration, not the text form. A record with
empty `queries` embeds to the same text, so the stamp stays valid and no reindex is needed.
`Store.Reindex` passes `m.Queries` to `EmbedText`. Its resume check compares the queries in
order, so a queries-only change re-embeds, as the #345 fix does for tags.

### D15: Configuration keys

| Key | Default | Validation | Helm value |
| --- | --- | --- | --- |
| `ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL` | `72h` | duration from `1h` to `168h` | `memory.discoveryNegativeMaxTTL` |
| `ENGRAM_DISCOVERY_NOTE_MAX_CONTENT_BYTES` | `8192` | integer from `1024` to `65536` | `memory.discoveryNoteMaxContentBytes` |

Both load through `internal/config` (koanf, env first, `--flag` override). The chart renders
both in `engram.containerEnv`.

### D16: Lanes

- MCP: `store_discovery`, `search_discovery` and `update_memory` gain fields. `supersede_memory`
  and `store_rule` gain a rejection.
- Connect: the matching request fields on `StoreDiscoveryRequest`, `SearchDiscoveriesRequest`
  and `UpdateMemoryRequest`, and output fields on `Memory`. `StoreRule` and `SupersedeMemory`
  gain the same rejections, through the same core.
- CLI: `engram store-discovery --not-after --query --provider --supersedes`,
  `engram search-discovery --url` and `engram update --add-query`.
- Console: deliberately unchanged, except the regenerated types.

### D17: Test kinds

| Requirement | Test kind |
| --- | --- |
| A discovery kind is map, fact, source or negative | scenario, `internal/server` |
| A negative note carries its queries and providers | scenario |
| Queries and providers are bounded lists | scenario, plus `FuzzDiscoveryLists` |
| Queries are part of the embedded text | `TestPropertyEmbedText`, plus a scenario with a recording embedder |
| An agent appends a later query explicitly | scenario |
| The server marks external origin | `TestPropertyExternalOrigin`, plus a scenario per lane |
| External origin never reverts | `TestModelExternalOrigin` state machine against the real store |
| A discovery can carry an expiry | scenario on a fixed clock |
| A negative note expires under the operator ceiling | scenario on both sides of the ceiling |
| An expired discovery leaves recall | scenario, one subtest per derived state and caller |
| A lookup by exact URL spans the caller's discovery scopes | scenario, one subtest per derived state and caller |
| store_discovery supersedes with history | scenario |
| supersede_memory does not take a discovery target | scenario |
| A research note has a smaller content cap | scenario |
| A research note goes to the user tier or one repository | scenario |
| Every lane applies the same discovery rules | scenario, Connect and `cmd/engram` |
| A record with external origin never becomes a rule | scenario, MCP and Connect |

The model of `TestModelExternalOrigin` is a map. Its key is the record id. Its value holds the
external flag and the superseding id. The generator draws each kind of discovery and each
curated record with and without a `url` citation. The other operations are update content and
tags, add queries, supersede, archive, restore and set visibility. After each step, every record that the model marks
external has `origin` `external` in the store, and so has every record that supersedes it.

## Risks / Trade-offs

- [Outside text in a note can carry prompt injection.] → `origin` marks it, the rule bar blocks
  its promotion, and the skill tells the agent to treat a note as data.
- [An agent stores a page as a note.] → The content cap stops a whole page. A long excerpt can
  still pass, so the skill keeps the excerpt short.
- [A lookup by exact URL misses a variant of the same address.] → Exact match is predictable.
  The skill tells the agent to store the canonical URL. Normalization can come later.
- [Queries add text to the embedding and can shift ranking.] → Only records with queries change.
  Measurement to take before shipping: recall of a set of research notes with and without the
  queries part, on the production embedder.

## Requirement map

| Requirement | Decision |
|---|---|
| A discovery kind is map, fact, source or negative | D1 |
| A negative note carries its queries and providers | D7 |
| Queries and providers are bounded lists | D2, D7 |
| Queries are part of the embedded text | D2, D14 |
| An agent appends a later query explicitly | D3 |
| The server marks external origin | D4 |
| External origin never reverts | D4, D9 |
| A discovery can carry an expiry | D5 |
| A negative note expires under the operator ceiling | D5, D15 |
| An expired discovery leaves recall | D6 |
| A lookup by exact URL spans the caller's discovery scopes | D8 |
| store_discovery supersedes with history | D9 |
| supersede_memory does not take a discovery target | D9 |
| A research note has a smaller content cap | D10, D15 |
| A research note goes to the user tier or one repository | D11 |
| Every lane applies the same discovery rules | D16 |
| A record with external origin never becomes a rule | D4, D12, D13 |

## Reuse

- The discovery fields and checks extend `internal/server/tools.go` (`storeDiscoveryArgs`,
  `validateStoreDiscovery`, `validateCitations`, `deps.storeDiscovery`, `deps.updateMemory`).
- The expiry parse follows `parseWindow` in `internal/server/tools.go`.
- Supersession reuses `resolveAndAuthorizeSupersedeTargets` and `validateSupersedeTargetState` in
  `internal/server/tools.go`, `internal/server/supersedepreview.go` and `Store.Supersede` in
  `internal/store/store.go`.
- The recall gate reuses `activeWindowConditions` in `internal/store/store.go`.
- The URL lookup follows the nested citation filter in `internal/store/relatedmemories.go`, and
  its index joins `ensureIndexes` in `internal/store/store.go`.
- The embedded text extends `EmbedText`, and the reindex resume check extends `Store.Reindex`,
  both in `internal/store/store.go`.
- The rule bar extends `deps.storeRule` in `internal/server/rules.go`, and the declared rule
  joins `internal/surfaces/rules.go`.
- The Connect lane extends `proto/engram/v1/engram.proto`, `internal/server/connectapi.go` and
  `internal/server/protoconv.go`.
- The CLI lane extends `cmd/engram/client_store_discovery.go`,
  `cmd/engram/client_search_discovery.go` and `cmd/engram/client_update.go`.
- The migration step follows `internal/migrate/v1_step.go` and registers in
  `internal/migrate/registry.go`. The new step lives in `internal/migrate/v2_step.go` (new).
- The configuration keys follow `internal/config/registry.go` and `internal/config/validate.go`. The chart
  values go in `charts/engram/values.yaml`, and the env renders in
  `charts/engram/templates/_helpers.tpl`.
- The guidance changes `skill/engram/skills/discovering/SKILL.md`,
  `skill/engram/skills/curating-memory/SKILL.md` and `CLAUDE.md`.

## Invariants

- I1: A record with external origin keeps `origin` `external` after any write, and each record
  that supersedes it has it too. Enforced: `internal/server/tools.go`. Test:
  `TestModelExternalOrigin`.
- I2: No write produces a rule from a record with external origin. Enforced:
  `internal/server/rules.go`. Test: `TestStoreRuleRejectsExternalOrigin`.
- I3: A `negative` discovery always carries a `not_after` within the ceiling of its store
  instant. Enforced: `internal/server/tools.go`. Test: `TestStoreDiscoveryNegative`.
- I4: A read never writes `queries` or a vector. Enforced: `internal/server/tools.go`. Test:
  `TestSearchDiscoveryNeverWrites`.
- I5: A record with empty `queries` embeds to the same text as before this change. Enforced:
  `internal/store/store.go`. Test: `TestPropertyEmbedText`.
- I6: Recall of a discovery hides the same derived states as recall of any other record.
  Enforced: `internal/store/store.go`. Test: `TestDiscoveryRecallGate`.

## Not covered

- A lookup by URL does not match a variant of the same address, such as a trailing slash or a
  fragment. The match is exact by D8.
- The server cannot tell whether a source is public. The agent chooses the scope, and a wrong
  choice puts a private source in the user tier. Only the skill guards this.
- The server cannot tell a page from a note below the content cap.
- `providers` is free text. The server does not check it against a list of known providers.
- A legacy record with a `url` citation shows no `origin` on reads until the operator runs the
  migration. The rule bar still holds by D12.

## Migration Plan

Deploy the server, then run `engram migrate` to preview the v1 to v2 step, then
`engram migrate --apply`. Roll back by deploying the earlier release: it ignores the new keys.
The step's reverse removes the `origin` key.

## Open Questions

- Does `queries` exist on every record, or only on discoveries? This change puts it on
  discoveries only. Adding it to the curated categories later is additive.
- The exact names of the new kinds (`source`, `negative`) and fields (`queries`, `providers`,
  `origin`). The owner has not decided them.
- The default and range of `ENGRAM_DISCOVERY_NEGATIVE_MAX_TTL` (72 hours, 1 hour to 7 days) and
  the default note cap of 8192 bytes.
- Whether the append of a later query (D3) is the explicit agent step that the owner meant, or
  whether a later change gives that step to the Claude Code mod (#1095).
