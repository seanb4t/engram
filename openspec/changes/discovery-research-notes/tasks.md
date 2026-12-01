# Tasks

## 1. Blocker and measurements before the build

- [ ] 1.1 Wait for the sibling change `user-scope-tier` (#1077) to merge, and record the name of its user-tier discovery scope in design.md D11. Verify with `gh issue view 1077 -R seanb4t/engram --json state`. Covers: none
- [ ] 1.2 At production shape, measure a keyword index on `citations[].ref` and a nested `citations` filter on `kind` and `ref`. Record whether Qdrant accepts the index, whether the filter uses it, and the latency, in a comment on #1093. Verify with `gh issue view 1093 -R seanb4t/engram --comments`. Covers: none

## 2. Configuration keys

- [ ] 2.1 Add the two keys of design.md D15 to `internal/config`, with registry rows and validation. Add `TestDiscoveryResearchConfig` with subtests for the defaults and both sides of each bound. Verify with `go test -v ./internal/config -run TestDiscoveryResearchConfig` and its `--- PASS: TestDiscoveryResearchConfig` line. Covers: none
- [ ] 2.2 Add `memory.discoveryNegativeMaxTTL` and `memory.discoveryNoteMaxContentBytes` to `charts/engram/values.yaml`, and render both in `engram.containerEnv` in `charts/engram/templates/_helpers.tpl`. Verify with `task chart:validate && helm template charts/engram | rg 'ENGRAM_DISCOVERY_'`. Covers: none

## 3. Store: payload, embedding, recall gate and lookup

- [ ] 3.1 Add `Queries`, `Providers` and `Origin` to `store.Memory`. Write each key in `payload()` only for a value that is not empty. Read the keys in `fromPayload`. Add `TestDiscoveryPayloadKeys` with a round trip and a legacy payload without the keys. Verify with `go test -v ./internal/store -run TestDiscoveryPayloadKeys` and its `--- PASS` line. Covers: none
- [ ] 3.2 Give `EmbedText` a `queries` input as design.md D2 describes, and update every caller. Add `TestPropertyEmbedText`: with empty queries the text equals the old two-input form, and with queries the text ends with the queries part in insertion order. Verify with `go test -v ./internal/store -run TestPropertyEmbedText` and its `--- PASS` line. Covers: Queries are part of the embedded text
- [ ] 3.3 Pass `m.Queries` to `EmbedText` in `Store.Reindex`, and add the queries to its resume comparison. Add a subtest to the reindex resume tests: a queries-only change re-embeds. Verify with `go test -v ./internal/store -run TestReindex` and its `--- PASS` lines. Covers: Queries are part of the embedded text
- [ ] 3.4 Append `activeWindowConditions` in `Store.SearchDiscovery` and `Store.SearchDiscoveryReranked`. Verify with `go test ./internal/store`. Covers: An expired discovery leaves recall
- [ ] 3.5 Add the keyword index on `citations[].ref` to `ensureIndexes`, and add a store read for the URL lookup as design.md D8 describes. Verify with `go test ./internal/store`. Covers: A lookup by exact URL spans the caller's discovery scopes

## 4. Server: store_discovery, search_discovery and update_memory

- [ ] 4.1 Widen `kind` and set the citation minimum by kind in `validateStoreDiscovery`. Add `TestStoreDiscoveryKinds` with one subtest per scenario of its requirement, each titled by the scenario. Verify with `go test -v ./internal/server -run TestStoreDiscoveryKinds` and its `--- PASS` line. Covers: A discovery kind is map, fact, source or negative
- [ ] 4.2 Add `queries` and `providers` to `store_discovery`, with the rules for `negative`. Add `TestStoreDiscoveryNegative` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStoreDiscoveryNegative` and its `--- PASS` line. Covers: A negative note carries its queries and providers
- [ ] 4.3 Add the list caps of design.md D2 and D7. Add `TestDiscoveryListCaps` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestDiscoveryListCaps` and its `--- PASS` line. Covers: Queries and providers are bounded lists
- [ ] 4.4 Add `FuzzDiscoveryLists` over the `queries` and `providers` rules. Its oracle: an accepted list holds no empty entry and stays within the caps. Verify with `go test ./internal/server -run '^$' -fuzz FuzzDiscoveryLists -fuzztime 60s`. Covers: Queries and providers are bounded lists
- [ ] 4.5 Add `TestDiscoveryQueriesEmbedded` with a recording embedder: the text that `store_discovery` sends holds the queries, and a record without queries sends the old text. Add the `search_discovery` scenario on the embedder of the existing discovery tests. Verify with `go test -v ./internal/server -run TestDiscoveryQueriesEmbedded` and its `--- PASS` line. Covers: Queries are part of the embedded text
- [ ] 4.6 Add `not_after` to `store_discovery` as design.md D5 describes. Add `TestStoreDiscoveryExpiry` on a fixed clock, with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStoreDiscoveryExpiry` and its `--- PASS` line. Covers: A discovery can carry an expiry
- [ ] 4.7 Add the ceiling for `negative`. Add `TestStoreDiscoveryNegativeCeiling` on a fixed clock, with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStoreDiscoveryNegativeCeiling` and its `--- PASS` line. Covers: A negative note expires under the operator ceiling
- [ ] 4.8 Change the message of `RuleDiscoveryNotSchedulable` in `internal/surfaces/rules.go` and regenerate the marked text. Verify with `task surfaces:gen && git diff --stat`, which lists the proto, the skill and `reference/tools.md`. Covers: none
- [ ] 4.9 Add the content cap for `source` and `negative`. Add `TestStoreDiscoveryNoteCap` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStoreDiscoveryNoteCap` and its `--- PASS` line. Covers: A research note has a smaller content cap
- [ ] 4.10 Add the scope rule for `source` and `negative`. Add `TestStoreDiscoveryNoteScope` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestStoreDiscoveryNoteScope` and its `--- PASS` line. Covers: A research note goes to the user tier or one repository
- [ ] 4.11 Add `url` to `search_discovery` as design.md D8 describes. Add `TestSearchDiscoveryURL` with one subtest per scenario. Give each derived state and each caller its own subtest. Verify with `go test -v ./internal/server -run TestSearchDiscoveryURL` and its `--- PASS` line. Covers: A lookup by exact URL spans the caller's discovery scopes
- [ ] 4.12 Add `TestDiscoveryRecallGate` on a fixed clock, with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestDiscoveryRecallGate` and its `--- PASS` line. Covers: An expired discovery leaves recall
- [ ] 4.13 Add `add_queries` to `update_memory` as design.md D3 describes. Add `TestUpdateMemoryAddQueries` with one subtest per scenario. Add `TestSearchDiscoveryNeverWrites`, which compares the payload and the vector before and after a search. Verify with `go test -v ./internal/server -run 'TestUpdateMemoryAddQueries|TestSearchDiscoveryNeverWrites'` and both `--- PASS` lines. Covers: An agent appends a later query explicitly

## 5. Server: origin, supersession and the rule bar

- [ ] 5.1 Add `externalOrigin` and call it on every write path, as design.md D4 describes. Add `TestPropertyExternalOrigin` over random kinds and citation sets, and `TestStoreOrigin` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run 'TestPropertyExternalOrigin|TestStoreOrigin'` and both `--- PASS` lines. Covers: The server marks external origin
- [ ] 5.2 Add `supersedes` to `store_discovery` as design.md D9 describes. Add `TestStoreDiscoverySupersedes` with one subtest per scenario. Verify with `go test -v ./internal/server -run TestStoreDiscoverySupersedes` and its `--- PASS` line. Covers: store_discovery supersedes with history
- [ ] 5.3 Add the discovery-target rejection to `supersede_memory` as design.md D9 describes. Add `TestSupersedeMemoryRejectsDiscovery`. Verify with `go test -v ./internal/server -run TestSupersedeMemoryRejectsDiscovery` and its `--- PASS` line. Covers: supersede_memory does not take a discovery target
- [ ] 5.4 Find out whether the MCP `store_memory` and `supersede_memory` handlers accept `category=rule`. For each handler that does, reject `category=rule` on a result with external origin. Record the finding in design.md D12. Verify with `go test -v ./internal/server -run TestExternalOriginRulePaths` and its `--- PASS` line. Covers: A record with external origin never becomes a rule
- [ ] 5.5 Add the external-origin bar to `deps.storeRule` and the declared rule `external-origin-never-rule` to `internal/surfaces/rules.go`. Add `TestStoreRuleRejectsExternalOrigin` with one subtest per scenario on MCP and Connect. Verify with `task surfaces:gen && go test -v ./internal/server -run TestStoreRuleRejectsExternalOrigin` and its `--- PASS` line. Covers: A record with external origin never becomes a rule
- [ ] 5.6 Add `TestModelExternalOrigin`, a rapid state machine against the real store with the model in design.md D17. Verify with `go test -v ./internal/server -run TestModelExternalOrigin` and its `--- PASS` line. Covers: External origin never reverts

## 6. Migration step

- [ ] 6.1 Add the v1 to v2 step in `internal/migrate/v2_step.go`, register it, and raise `CurrentVersion` to 2, as design.md D13 describes. Add `TestV2StampsOrigin` with subtests for a `url`-cited record, a record without one, an apply twice and the reverse. Verify with `go test -v ./internal/migrate -run TestV2StampsOrigin` and its `--- PASS` line. Covers: none

## 7. Connect and CLI lanes

- [ ] 7.1 Add the request and output fields to `proto/engram/v1/engram.proto` with new field numbers, and widen the `kind` rule. Regenerate. Verify with `task proto:lint && task proto:gen && task ui:build`. Covers: none
- [ ] 7.2 Map the new fields in `internal/server/protoconv.go` and `internal/server/connectapi.go`. Add `TestConnectDiscoveryResearch` with one subtest per scenario of the lane requirement, plus the Connect rejections of tasks 4.2, 4.7, 4.11 and 5.2. Verify with `go test -v ./internal/server -run TestConnectDiscoveryResearch` and its `--- PASS` line. Covers: Every lane applies the same discovery rules
- [ ] 7.3 Add `--not-after`, `--query`, `--provider` and `--supersedes` to `engram store-discovery`, `--url` to `engram search-discovery` and `--add-query` to `engram update`. Add `TestCLIDiscoveryResearch` in `cmd/engram` with one subtest per flag and the URL lookup scenario. Verify with `go test -v ./cmd/engram -run TestCLIDiscoveryResearch` and its `--- PASS` line. Covers: Every lane applies the same discovery rules

## 8. Guidance and documentation

- [ ] 8.1 Add the research workflow to the `discovering` skill. First search by URL and by query. Store a `source` note as distilled text with its `queries`. Store a `negative` with its providers and a short expiry. Choose the scope by who can read the source. Append a later query with `add_queries`. If a source changes, supersede the note. Re-vendor. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 8.2 Add the `add_queries` step and the external-origin bar on rules to the `curating-memory` skill. Re-vendor. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 8.3 Update docs-site `reference/tools.md`, `reference/memory-record.md` and `reference/errors.md` for the new kinds, fields, rejections and `origin`. Update `guides/configure.md` for the two keys, `guides/cli.md` for the flags and `guides/migrate.md` for the v2 step. Verify with `task lint:markdown`. Covers: none
- [ ] 8.4 Update the discovery paragraph of the CLAUDE.md memory contract: the four kinds, `queries`, `providers`, `origin`, the expiry of a `negative`, the URL lookup and the external-origin bar. Verify with `task lint:markdown`. Covers: none

## 9. Integration

- [ ] 9.1 Measure recall of a set of research notes with and without the queries part on the production embedder, as design.md Risks names. Record the numbers in a comment on #1093. Verify with `gh issue view 1093 -R seanb4t/engram --comments`. Covers: none
- [ ] 9.2 Run the full gates. Verify with `task && task chart:validate && task ui:build`. Covers: none

## Workflow follow-up

- Run the plan review with `/sb:openspec-review discovery-research-notes plan` before the build.
- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/discovery-memory/spec.md` exists.
