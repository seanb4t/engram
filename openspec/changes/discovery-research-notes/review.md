---
verdict: approve-with-notes
phase: implementation
reviewed_at: 2026-12-04T04:53:56+00:00
head: e7dfed98067a7a2c27b8981a942dad8590e9ee69
round: 11
next_id: 202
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
| R-201 | verify | should-fix | in-change | add_queries merges into the FetchForUpdate snapshot, and Store.Update re-reads links, archive, due keys and origin under the lock but not queries, then upserts the snapshot. Two concurrent add_queries calls on one note (or an add_queries racing a content or tags update_memory) both succeed, and the later write drops the entries the earlier one appended, from the payload and the vector. The requirement says the server SHALL append each entry not already present. This is the check-then-write pattern that R-198 closed for origin, on the queries key. | internal/server/tools.go:2497 — "merged := dedupeStrings(append(slices.Clone(cur.Queries), a.AddQueries...))" | Under the per-record lock in Store.Update, compare fresh.Queries with the snapshot's queries; when they differ, fail with a retryable conflict (or pass the add list to the store and merge and re-embed under the lock), and add a subtest that lands an append through updateAfterReadHook and asserts both entries survive. |  | severity? blocker 0.81 | wrong-behaviour |

## Repeats

| id | lens | severity | claim | evidence |
|---|---|---|---|---|
| R-195 | verify | should-fix | covered row 'The CLI looks up by URL' has no verification run | review > not-run — "The CLI looks up by URL" |

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-201 | should-fix | accepted | Known last-writer-wins gap of update_memory under concurrent writes by one owner. It is the first item of follow-up #1138, filed before this round. |  |

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | eef426f14360e95801b63cae4bf6910576cd6862 | 4f3838f882c5ba76c7364a56be7ba4d6d886ef18012fc14b113c978b05f1abb1 | 310eef2e4f1f | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | 5151826d86127706f2f12356d42bfbe97a0642d9 | 9b838da2b3173999f8b6cc51ad52e3435601483818fde930380f8f90a622a493 | 0ef440f70136 | changes-requested | 3 | 0 | 0 | 0 |  |
| 3 | plan | check | 61521d677a7998c82738f758bad6e9f0631617ba | 8becd66552d015ec7e1ce2dc98ed3abef1cea7ef1a56267ddecb66cee5d7f9cf | 0ef440f70136 | approve | 0 | 0 | 0 | 3 |  |
| 4 | implementation | pass | aad5cc4bfc9313dcbf77c3e9fa1dcf964fb48598 | dde6c5445941de6fd1fd8c0c2a600b45933a03e28e776c05a56da9e5f2e47ed1 | 752bf8304bd6 | changes-requested | 4 | 0 | 0 | 0 |  |
| 5 | implementation | retry | e834c5081d9faae38d17066072bb18df4172cc71 | ce7ef86bc637ad8b7f61227e949f44e11ef597118cd7b6d0acda60ccaba33b18 | 752bf8304bd6 | approve | 0 | 0 | 0 | 22 |  |
| 6 | implementation | pass | 04857d57bfe5306e8c9a51237d1b985f8a8ca8d3 | c62f8f7981944093fd7fa2e573e327e0124afa540480df2ef50038969ec6a42d | b96761366738 | changes-requested | 2 | 0 | 0 | 0 |  |
| 7 | implementation | pass | 0429bc432ce0f6bad27747bb05828a41d8a78e0a | 0d786868532740a1a7f2d9d849b8bda52671cec19ec486911d1a8656599d3023 | 76a304657e38 | changes-requested | 3 | 0 | 0 | 2 |  |
| 8 | implementation | retry | 3021249262eb9330cbad973321fada5d63a999b1 | 509ff32ec80635866a76f614d16b7705d5ccb91d346d72e29174568f4a3a770a | 76a304657e38 | approve | 0 | 0 | 0 | 2 |  |
| 9 | implementation | pass | 8f53a612d80f7b5781650ebf664e6ec71babdf26 | 509ff32ec80635866a76f614d16b7705d5ccb91d346d72e29174568f4a3a770a | 76a304657e38 | approve-with-notes | 2 | 0 | 0 | 0 |  |
| 10 | implementation | pass | b34c84788212624a198707533c9147518c43e503 | 509ff32ec80635866a76f614d16b7705d5ccb91d346d72e29174568f4a3a770a | 76a304657e38 | approve-with-notes | 3 | 1 | 0 | 2 |  |
| 11 | implementation | pass | e7dfed98067a7a2c27b8981a942dad8590e9ee69 | d426cd5c195a03030c8e950b7cf95cf6ec3ebfb4d1779aeb0831b9a72d915f9f | 76a304657e38 | approve-with-notes | 1 | 1 | 0 | 3 |  |

## Judge

judge: 2 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A discovery kind is map, fact, source or negative | MET | internal/server/discoverynotes.go:171 — "return nil, argErrf(classMalformed, HintEnum, "kind", "kind must be \\"map\\", \\"fact\\", \\"source\\" or \\"negative\\"")"; internal/server/discoverynotes.go:191 — "if a.Kind == discoveryKindNegative {"; internal/server/discoverynotes_test.go:143 — "wantEnvelope(t, err, "kind", "enum")"; internal/server/discoverynotes_test.go:136 — "if got := f.get(t, id).Kind; got != "source" {" |  | 11 |
| A negative note carries its queries and providers | MET | internal/server/discoverynotes.go:209 — "return nil, declaredRuleErr(classMalformed, surfaces.RuleNegativeRequiresQueries)"; internal/server/discoverynotes.go:202 — "return nil, declaredRuleErr(classMalformed, surfaces.RuleProvidersNegativeOnly)"; internal/server/discoverynotes_test.go:175 — "wantEnvelope(t, err, "providers", "conditional_required")"; internal/server/discoverynotes_test.go:180 — "wantEnvelope(t, err, "providers", "not_applicable")" |  | 11 |
| Queries and providers are bounded lists | MET | internal/server/discoverynotes.go:197 — "queries := dedupeStrings(a.Queries)"; internal/server/discoverynotes.go:119 — "return argErrf(classOutOfRange, HintTooMany, field, "too many %s: %d (max %d)", field, len(entries), maxN)"; internal/server/discoverynotes_test.go:216 — "if got := f.get(t, id).Queries; !slices.Equal(got, []string{"a", "b"}) {"; internal/server/discoverynotes_test.go:230 — "a.Providers = distinct(16, 128)" |  | 11 |
| Queries are part of the embedded text | MET | internal/store/store.go:434 — "text += "\\n\\nqueries: " + strings.Join(queries, "; ")"; internal/server/tools.go:2568 — "vec, err := d.em.Embed(ctx, store.EmbedText(contentToStore, tags, cur.Queries))"; internal/store/store.go:4076 — "vec, eerr := embed(ctx, EmbedText(m.Content, m.Tags, m.Queries))"; internal/server/discoverynotes_embed_test.go:100 — "const want = "the map of the store\\n\\ntags: store, qdrant""; internal/server/discoverynotes_embed_test.go:125 — "if got := rec.last(t); !strings.HasSuffix(got, queriesPart) {" |  | 11 |
| An agent appends a later query explicitly | MET | internal/server/tools.go:2495 — "return mutationResult{}, declaredRuleErr(classPrecondition, surfaces.RuleAddQueriesDiscoveryOnly)"; internal/server/tools.go:2451 — "if err := validateDiscoveryEntries("add_queries", a.AddQueries, maxDiscoveryQueryBytes); err != nil {"; internal/server/discoverynotes_recall_test.go:556 — "wantQueries(t, e, id, []string{"a", "b"})"; internal/server/discoverynotes_recall_test.go:716 — "if !proto.Equal(before, after) {" |  | 11 |
| The server marks external origin | MET | internal/store/store.go:455 — "if kind == "source" \|\| kind == "negative" {"; internal/store/store.go:1056 — "if m.Origin == "" && ExternalOrigin(m.Kind, m.Citations) {"; internal/server/tools.go:1909 — "if store.ExternalOrigin(m.Kind, m.Citations) \|\| carriedExternal \|\| anyExternalTarget(targets) {"; internal/server/discoverynotes_origin_test.go:196 — "getOrigin(t, d, o.c, send("map", []*engramv1.Citation{{Kind: "file", Ref: "a.go"}}), false)"; internal/store/discoverypayload_test.go:50 — "if got.Origin != OriginExternal \|\| got.Notice != ExternalNotice {" |  | 11 |
| A read marks external content as data | MET | internal/store/store.go:1060 — "m.Notice = ExternalNotice"; internal/server/connectapi.go:123 — "Notice:          m.Notice,"; cmd/engram/client_common.go:762 — "if _, err := fmt.Fprintf(w, "notice %s: %s\\n", sanitizeViewValue(m.GetShortId()), sanitizeViewValue(n)); err != nil {"; internal/server/discoverynotes_origin_test.go:303 — "wantWireOrigin(t, "search_discovery", findRecord(t, got["discoveries"], id), true)"; internal/server/connect_discovery_research_test.go:131 — "if m.GetOrigin() != store.OriginExternal \|\| m.GetNotice() != store.ExternalNotice {"; cmd/engram/client_discovery_research_test.go:265 — "if firstNote >= 0 && firstNote < noticeLine {" |  | 11 |
| External origin never reverts | MET | internal/store/store.go:1078 — "if fresh.Origin == OriginExternal {"; internal/store/store.go:2707 — "if fresh.Origin == OriginExternal {"; internal/store/store.go:3167 — "newMem.Origin = OriginExternal"; internal/server/discoverynotes_origin_test.go:226 — "if got := getOrigin(t, d, o.c, id, true); got.Kind != "map" \|\| got.Content != "a map now" {"; internal/server/discoverynotes_origin_test.go:898 — "getOrigin(t, d, o.c, id, true)"; internal/server/discoverynotes_origin_test.go:870 — "wantOrigin(t, "record "+id, got, m.recs[id].external)" |  | 11 |
| A discovery can carry an expiry | MET | internal/server/discoverynotes.go:147 — "t, err := time.Parse(time.RFC3339, raw)"; internal/server/tools.go:1092 — "if !t.After(now) {"; internal/server/discoverynotes_recall_test.go:231 — "_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.fact(e.repo, e.url("a"), cut.Format(time.RFC3339)))" |  | 11 |
| A negative note expires under the operator ceiling | MET | internal/server/discoverynotes.go:155 — "if ceiling := d.negativeMaxTTL(); t.After(now.Add(ceiling)) {"; internal/server/discoverynotes.go:143 — "return nil, declaredRuleErr(classMalformed, surfaces.RuleNegativeRequiresNotAfter)"; internal/server/discoverynotes_recall_test.go:259 — "_, _, err := e.d.storeDiscovery(e.ctx, e.me(), e.negative(e.at(72*time.Hour+time.Second)))" |  | 11 |
| An expired discovery leaves recall | MET | internal/store/store.go:1676 — "must = append(must, recallGateConditions(s.now())...)"; internal/server/discoverynotes_recall_test.go:409 — "wantIDs(e.t, e.byQuery(e.me(), e.repo), id)"; internal/server/discoverynotes_recall_test.go:417 — "wantIDs(t, e.byQuery(e.me(), e.repo))" |  | 11 |
| A discovery is never due | MET | internal/store/due.go:155 — "return append(softHideConditions(), qdrant.NewIsEmpty(dueDoneAtKey), notDiscoveryCondition())"; internal/store/due.go:370 — "if cur.Category == "discovery" \|\| (cur.NotBefore == nil && cur.NotAfter == nil) {"; internal/worker/due_test.go:391 — "if got := e.get(note.ID).DueNoticedKind; got != "" {"; internal/server/due_test.go:545 — "wantOutcomes(t, e.mark("done", "", note.ID), "not_due")" |  | 11 |
| A lookup by exact URL spans the caller's discovery scopes | MET | internal/store/store.go:1748 — "Must: []*qdrant.Condition{qdrant.NewMatch("kind", "url"), qdrant.NewMatch("ref", url)},"; internal/server/tools.go:2383 — "if a.URL != "" && a.Kind != "" {"; internal/server/discoverynotes_recall_test.go:282 — "wantIDs(t, e.byURL(e.me(), u), note, fact)" |  | 11 |
| store_discovery supersedes with history | MET | internal/server/tools.go:1861 — "if err := rejectNonDiscoveryTargets(targets); err != nil {"; internal/store/store.go:1077 — "m.Supersedes, m.SupersededBy = fresh.Supersedes, fresh.SupersededBy"; internal/server/discoverynotes_origin_test.go:348 — "if got.SupersededBy == nil \|\| *got.SupersededBy != n2 {"; internal/server/discoverynotes_origin_test.go:376 — "if got := getOrigin(t, d, o.c, n2, true); !slices.Equal(got.Supersedes, []string{n1}) {" |  | 11 |
| supersede_memory does not take a discovery target | MET | internal/server/tools.go:2884 — "if err := rejectDiscoveryTargets(targets); err != nil {"; internal/surfaces/rules.go:485 — "Sentence:      "supersede_memory takes no discovery target, use store_discovery with supersedes","; internal/server/discoverynotes_origin_test.go:592 — "for _, want := range []string{sid1, sid2, "store_discovery"} {" |  | 11 |
| A research note has a smaller content cap | MET | internal/server/discoverynotes.go:173 — "if limit := d.discoveryContentCap(a.Kind); len(a.Content) > limit {"; internal/server/tools.go:2508 — "if contentChanged && cur.Category == "discovery" && isResearchNote(cur.Kind) {"; internal/server/discoverynotes_test.go:402 — "err = lanes[lane](f, id, strings.Repeat("y", noteCap+1))" |  | 11 |
| A research note goes to the user tier or one repository | MET | internal/server/discoverynotes.go:130 — "if tail, ok := strings.CutPrefix(s, "discovery:repo:"); ok && tail != "" {"; internal/server/discoverynotes.go:179 — "if err := rejectUserTierTail(a.Scope); err != nil {"; internal/server/discoverynotes_test.go:422 — "wantEnvelope(t, err, "scope", "prefix")"; internal/server/discoverynotes_test.go:460 — "wantEnvelope(t, err, strings.Join(rule.Fields, ","), rule.Hint)" |  | 11 |
| Every lane applies the same discovery rules | MET | internal/server/protoconv.go:115 — "func storeDiscoveryRequestToArgs(req *engramv1.StoreDiscoveryRequest) storeDiscoveryArgs {"; internal/server/connectapi.go:507 — "id, shortID, err := a.d.storeDiscovery(ctx, c, storeDiscoveryRequestToArgs(req.Msg))"; internal/server/discoverynotes.go:143 — "return nil, declaredRuleErr(classMalformed, surfaces.RuleNegativeRequiresNotAfter)"; internal/server/discoverynotes.go:192 — "minCites = 0"; proto/engram/v1/engram.proto:326 — "repeated Citation citations = 3 [(buf.validate.field).repeated.max_items = 50];"; internal/server/connectapi.go:468 — "ms, err := a.d.searchDiscovery(ctx, c, searchDiscoveryArgs{"; cmd/engram/client_store_discovery.go:74 — "return renderIDLine(cmd.OutOrStdout(), "stored discovery", resp.Msg.GetShortId(), resp.Msg.GetId())"; cmd/engram/client_search_discovery.go:36 — "return usageErrorf("field=query hint=required: --query or --url is required")"; internal/server/connect_discovery_research_test.go:108 — "wantConnectRejection(t, err, connect.CodeInvalidArgument, "not_after", HintConditionalRequired)"; internal/server/connect_discovery_research_test.go:116 — "if resp.Msg.GetId() == "" {"; cmd/engram/client_discovery_research_test.go:210 — "if len(got.GetCitations()) != 0 \|\| got.GetKind() != "negative" {"; cmd/engram/client_discovery_research_test.go:166 — "if got.GetUrl() != "https://example.com/a" \|\| got.GetQuery() != "" \|\| got.GetScope() != "" {"; cmd/engram/client_discovery_research_test.go:237 — "if !strings.Contains(stdout, r.GetShortId()) {" |  | 11 |
| A record with external origin never becomes a rule | MET | internal/server/rules.go:141 — "if existing.Origin == store.OriginExternal {"; internal/store/store.go:1098 — "if fresh.Origin == OriginExternal {"; internal/store/store.go:1056 — "if m.Origin == "" && ExternalOrigin(m.Kind, m.Citations) {"; internal/server/connecterror.go:81 — "case errors.Is(err, errRuleImmutable), errors.Is(err, errRuleNotSupersedable), errors.Is(err, errExternalOriginRule):"; internal/server/discoverynotes_origin_test.go:721 — "if !errors.Is(err, errExternalOriginRule) \|\| !strings.Contains(err.Error(), externalRuleText) {"; internal/server/discoverynotes_origin_test.go:736 — "if connect.CodeOf(err) != connect.CodeFailedPrecondition \|\| !strings.Contains(err.Error(), externalRuleText) {"; internal/server/discoverynotes_origin_test.go:749 — "if after.Category != before.Category \|\| after.Kind != before.Kind \|\| after.Content != before.Content \|\| after.Scope != b"; internal/server/discoverynotes_origin_test.go:821 — "if got.Content != a.Content \|\| got.Category != "rule" {" |  | 11 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A source note is stored | internal/server/discoverynotes_test.go: TestStoreDiscoveryKinds/A source note is stored | covered | pass | 11 |
| An unknown kind is rejected | internal/server/discoverynotes_test.go: TestStoreDiscoveryKinds/An unknown kind is rejected | covered | pass | 11 |
| A source note without a citation is rejected | internal/server/discoverynotes_test.go: TestStoreDiscoveryKinds/A source note without a citation is rejected | covered | pass | 11 |
| A negative note without a citation is stored | internal/server/discoverynotes_test.go: TestStoreDiscoveryKinds/A negative note without a citation is stored | covered | pass | 11 |
| A negative note without queries is rejected | internal/server/discoverynotes_test.go: TestStoreDiscoveryNegative/A negative note without queries is rejected | covered | pass | 11 |
| A negative note without providers is rejected | internal/server/discoverynotes_test.go: TestStoreDiscoveryNegative/A negative note without providers is rejected | covered | pass | 11 |
| Providers on another kind are rejected | internal/server/discoverynotes_test.go: TestStoreDiscoveryNegative/Providers on another kind are rejected | covered | pass | 11 |
| Too many queries | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/Too many queries | covered | pass | 11 |
| Queries at the cap | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/Queries at the cap | covered | pass | 11 |
| A long query | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/A long query | covered | pass | 11 |
| An empty query | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/An empty query | covered | pass | 11 |
| Duplicate queries are dropped | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/Duplicate queries are dropped | covered | pass | 11 |
| Too many providers | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/Too many providers | covered | pass | 11 |
| Providers at the cap | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/Providers at the cap | covered | pass | 11 |
| A long provider | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/A long provider | covered | pass | 11 |
| An empty provider | internal/server/discoverynotes_test.go: TestDiscoveryListCaps/An empty provider | covered | pass | 11 |
| A query term finds the note | internal/server/discoverynotes_embed_test.go: TestDiscoveryQueriesEmbedded/A query term finds the note | covered | pass | 11 |
| A record without queries embeds as before | internal/server/discoverynotes_embed_test.go: TestDiscoveryQueriesEmbedded/A record without queries embeds as before | covered | pass | 11 |
| A content update keeps the queries in the vector | internal/server/discoverynotes_embed_test.go: TestDiscoveryQueriesEmbedded/A content update keeps the queries in the vector | covered | pass | 11 |
| A query is appended | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/A query is appended | covered | pass | 11 |
| A search leaves queries unchanged | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryNeverWrites/A search leaves queries unchanged | covered | pass | 11 |
| add_queries on a curated record is rejected | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/add_queries on a curated record is rejected | covered | pass | 11 |
| add_queries up to the cap is accepted | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/add_queries up to the cap is accepted | covered | pass | 11 |
| add_queries past the cap is rejected | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/add_queries past the cap is rejected | covered | pass | 11 |
| add_queries of a present entry at the cap | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/add_queries of a present entry at the cap | covered | pass | 11 |
| An empty or long entry in add_queries is rejected | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/An empty or long entry in add_queries is rejected | covered | pass | 11 |
| add_queries on a record of another owner | internal/server/discoverynotes_recall_test.go: TestUpdateMemoryAddQueries/add_queries on a record of another owner | covered | pass | 11 |
| A source note is external | internal/server/discoverynotes_origin_test.go: TestStoreOrigin/A source note is external | covered | pass | 11 |
| A url citation makes a fact external | internal/server/discoverynotes_origin_test.go: TestStoreOrigin/A url citation makes a fact external | covered | pass | 11 |
| A map with file citations has no origin | internal/server/discoverynotes_origin_test.go: TestStoreOrigin/A map with file citations has no origin | covered | pass | 11 |
| A client-sent origin is ignored | internal/server/discoverynotes_origin_test.go: TestStoreOrigin/A client-sent origin is ignored | covered | pass | 11 |
| A legacy url-cited record reads as external | internal/store/discoverypayload_test.go: TestDiscoveryPayloadKeys/Legacy url-cited payload reads as external | covered | pass | 11 |
| search_discovery marks a source note | internal/server/discoverynotes_origin_test.go: TestExternalNotice/search_discovery marks a source note | covered | pass | 11 |
| An internal record carries no notice | internal/server/discoverynotes_origin_test.go: TestExternalNotice/An internal record carries no notice | covered | pass | 11 |
| Connect marks a source note | internal/server/connect_discovery_research_test.go: TestConnectDiscoveryResearch/Connect marks a source note | covered | pass | 11 |
| The CLI prints the notice | cmd/engram/client_discovery_research_test.go: TestCLIDiscoveryResearch/The CLI prints the notice | covered | pass | 11 |
| Update keeps the mark | internal/server/discoverynotes_origin_test.go: TestModelExternalOrigin/Update keeps the mark | covered | pass | 11 |
| Supersession carries the mark | internal/server/discoverynotes_origin_test.go: TestModelExternalOrigin/Supersession carries the mark | covered | pass | 11 |
| Replace by id keeps the mark | internal/server/discoverynotes_origin_test.go: TestStoreOrigin/store_discovery with id keeps the mark | covered | pass | 11 |
| A fact with an expiry is stored | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryExpiry/A fact with an expiry is stored | covered | pass | 11 |
| A past expiry is rejected | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryExpiry/A past expiry is rejected | covered | pass | 11 |
| An expiry at the store instant is rejected | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryExpiry/An expiry at the store instant is rejected | covered | pass | 11 |
| A malformed expiry is rejected | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryExpiry/A malformed expiry is rejected | covered | pass | 11 |
| A negative note without an expiry is rejected | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryNegativeCeiling/A negative note without an expiry is rejected | covered | pass | 11 |
| An expiry past the ceiling is rejected | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryNegativeCeiling/An expiry past the ceiling is rejected | covered | pass | 11 |
| An expiry at the ceiling is stored | internal/server/discoverynotes_recall_test.go: TestStoreDiscoveryNegativeCeiling/An expiry at the ceiling is stored | covered | pass | 11 |
| Search hides an expired negative note | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/Search hides an expired negative note | covered | pass | 11 |
| list_scheduled shows the expired note | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/list_scheduled shows the expired note | covered | pass | 11 |
| get_memory still returns the expired note | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/get_memory still returns the expired note | covered | pass | 11 |
| An archived note stays hidden | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/An archived note stays hidden | covered | pass | 11 |
| A superseded note stays hidden | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/A superseded note stays hidden | covered | pass | 11 |
| A private note of another owner stays hidden | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/A private note of another owner stays hidden | covered | pass | 11 |
| prune-expired removes an expired note | internal/server/discoverynotes_recall_test.go: TestDiscoveryRecallGate/prune-expired removes an expired note | covered | pass | 11 |
| An expiring negative note is not due | internal/server/due_test.go: TestDiscoveryNeverDue/An expiring negative note is not due; internal/store/due_test.go: TestDiscoveryNeverDue/An expiring negative note is not due | covered | pass | 11 |
| An expired negative note is not due | internal/worker/due_test.go: TestDiscoveryNeverDue/An expired negative note is not due; internal/store/due_test.go: TestDiscoveryNeverDue/An expired negative note is not due | covered | pass | 11 |
| mark_due on a discovery | internal/server/due_test.go: TestDiscoveryNeverDue/mark_due on a discovery; internal/store/due_test.go: TestDiscoveryNeverDue/mark_due on a discovery | covered | pass | 11 |
| A note is found by its URL | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/A note is found by its URL | covered | pass | 11 |
| A different URL is not a match | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/A different URL is not a match | covered | pass | 11 |
| Both query and url are rejected | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/Both query and url are rejected | covered | pass | 11 |
| A URL lookup with kind is rejected | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/A URL lookup with kind is rejected | covered | pass | 11 |
| Neither query nor url is rejected | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/Neither query nor url is rejected | covered | pass | 11 |
| A URL lookup applies the recall rules | internal/server/discoverynotes_recall_test.go: TestSearchDiscoveryURL/A URL lookup applies the recall rules | covered | pass | 11 |
| A changed source keeps its history | internal/server/discoverynotes_origin_test.go: TestStoreDiscoverySupersedes/A changed source keeps its history | covered | pass | 11 |
| A replace by id keeps the chain | internal/server/discoverynotes_origin_test.go: TestStoreDiscoverySupersedes/A replace by id keeps the chain | covered | pass | 11 |
| Both id and supersedes are rejected | internal/server/discoverynotes_origin_test.go: TestStoreDiscoverySupersedes/Both id and supersedes are rejected | covered | pass | 11 |
| A curated target is rejected | internal/server/discoverynotes_origin_test.go: TestStoreDiscoverySupersedes/A curated target is rejected | covered | pass | 11 |
| A target of another owner is not found | internal/server/discoverynotes_origin_test.go: TestStoreDiscoverySupersedes/A target of another owner is not found | covered | pass | 11 |
| A discovery target is rejected | internal/server/discoverynotes_origin_test.go: TestSupersedeMemoryRejectsDiscovery/A discovery target is rejected | covered | pass | 11 |
| Each discovery target is named | internal/server/discoverynotes_origin_test.go: TestSupersedeMemoryRejectsDiscovery/Each discovery target is named | covered | pass | 11 |
| A page-sized note is rejected | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteCap/A page-sized note is rejected | covered | pass | 11 |
| A note at the cap is stored | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteCap/A note at the cap is stored | covered | pass | 11 |
| A map keeps the larger cap | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteCap/A map keeps the larger cap | covered | pass | 11 |
| An update cannot grow a note past the cap | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteCap/An update cannot grow a note past the cap | covered | pass | 11 |
| A project scope is rejected for a source note | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteScope/A project scope is rejected for a source note | covered | pass | 11 |
| A tailed user-tier scope is rejected for a source note | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteScope/A tailed user-tier scope is rejected for a source note | covered | pass | 11 |
| A repository scope is accepted | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteScope/A repository scope is accepted | covered | pass | 11 |
| The user tier is accepted and stays private | internal/server/discoverynotes_test.go: TestStoreDiscoveryNoteScope/The user tier is accepted and stays private | covered | pass | 11 |
| Connect rejects a negative note without an expiry | internal/server/connect_discovery_research_test.go: TestConnectDiscoveryResearch/Connect rejects a negative note without an expiry | covered | pass | 11 |
| Connect stores a negative note without a citation | internal/server/connect_discovery_research_test.go: TestConnectDiscoveryResearch/Connect stores a negative note without a citation | covered | pass | 11 |
| The CLI stores a negative note without a citation | cmd/engram/client_discovery_research_test.go: TestCLIDiscoveryResearch/The CLI stores a negative note without a citation | covered | pass | 11 |
| The CLI looks up by URL | cmd/engram/client_discovery_research_test.go: TestCLIDiscoveryResearch/The CLI looks up by URL and TestCLIDiscoveryResearch/--url; internal/server/connect_discovery_research_test.go: TestConnectDiscoveryResearch/A URL lookup takes the same default k on each lane | covered | not-run | 11 |
| store_rule cannot replace a source note | internal/server/discoverynotes_origin_test.go: TestStoreRuleRejectsExternalOrigin/store_rule cannot replace a source note | covered | pass | 11 |
| StoreRule cannot replace an external fact | internal/server/discoverynotes_origin_test.go: TestStoreRuleRejectsExternalOrigin/StoreRule cannot replace an external fact | covered | pass | 11 |
| A legacy external record is protected | internal/server/discoverynotes_origin_test.go: TestStoreRuleRejectsExternalOrigin/A legacy external record is protected | covered | pass | 11 |
| An internal record can still be replaced | internal/server/discoverynotes_origin_test.go: TestStoreRuleRejectsExternalOrigin/An internal record can still be replaced | covered | pass | 11 |

### Not run

- The CLI looks up by URL: The CLI tests assert the request carries the url alone and that every returned record is printed. The Connect handler passes the url to the same deps.searchDiscovery core as the MCP tool, with k 0 so the core default of 8 applies, and the Connect test checks that both return 8.

## Verification runs

- exit 0: `gh issue view 1077 -R seanb4t/engram --json state`
- exit 0: `rg -n 'DiscoveryUser = "discovery:user"' internal/scope/tier.go`
- exit 0: `gh issue view 1093 -R seanb4t/engram --comments`
- exit 0: `go test -v ./internal/config -run TestDiscoveryResearchConfig`
- exit 0: `task chart:validate && helm template charts/engram --set memory.discoveryNegativeMaxTTL=48h --set memory.discoveryNoteMaxContentBytes=4096 | rg 'ENGRAM_DISCOVERY_'`
- exit 0: `go test -v ./internal/store -run TestDiscoveryPayloadKeys`
- exit 0: `go test -v ./internal/store -run TestPropertyEmbedText`
- exit 0: `go test -v ./internal/store -run TestReindex`
- exit 0: `go test ./internal/store`
- exit 0: `go test -v ./internal/store ./internal/server ./internal/worker -run TestDiscoveryNeverDue`
- exit 0: `task surfaces:gen && go test ./internal/surfaces ./internal/server -run 'TestNoUnregisteredConditionalRejection|TestRule'`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoveryKinds`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoveryNegative`
- exit 0: `go test -v ./internal/server -run TestDiscoveryListCaps`
- exit 0: `go test ./internal/server -run '^$' -fuzz FuzzDiscoveryLists -fuzztime 60s`
- exit 0: `go test -v ./internal/server -run TestDiscoveryQueriesEmbedded`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoveryExpiry`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoveryNegativeCeiling`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoveryNoteCap`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoveryNoteScope`
- exit 0: `go test -v ./internal/server -run 'TestSearchDiscoveryURL|TestSchemaRequired'`
- exit 0: `go test -v ./internal/server -run TestDiscoveryRecallGate`
- exit 0: `go test -v ./internal/server -run 'TestUpdateMemoryAddQueries|TestSearchDiscoveryNeverWrites'`
- exit 0: `go test -v ./internal/server ./internal/store -run 'TestPropertyExternalOrigin|TestStoreOrigin'`
- exit 0: `go test -v ./internal/server -run TestExternalNotice`
- exit 0: `go test -v ./internal/server -run TestStoreDiscoverySupersedes`
- exit 0: `go test -v ./internal/server -run TestSupersedeMemoryRejectsDiscovery`
- exit 0: `go test -v ./internal/server -run TestExternalOriginRulePaths`
- exit 0: `go test -v ./internal/server -run TestStoreRuleRejectsExternalOrigin`
- exit 0: `go test -v ./internal/server -run TestModelExternalOrigin`
- exit 0: `task proto:lint && task proto:gen && task ui:build`
- exit 0: `go test -v ./internal/server -run TestConnectDiscoveryResearch`
- exit 0: `go test -v ./cmd/engram -run TestCLIDiscoveryResearch`
- exit 0: `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`
- exit 0: `task lint:markdown`
- exit 0: `task && task chart:validate && task ui:build`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryKinds$/^A_source_note_is_stored$' # TestStoreDiscoveryKinds/A source note is stored`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryKinds$/^An_unknown_kind_is_rejected$' # TestStoreDiscoveryKinds/An unknown kind is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryKinds$/^A_source_note_without_a_citation_is_rejected$' # TestStoreDiscoveryKinds/A source note without a citation is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryKinds$/^A_negative_note_without_a_citation_is_stored$' # TestStoreDiscoveryKinds/A negative note without a citation is stored`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNegative$/^A_negative_note_without_queries_is_rejected$' # TestStoreDiscoveryNegative/A negative note without queries is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNegative$/^A_negative_note_without_providers_is_rejected$' # TestStoreDiscoveryNegative/A negative note without providers is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNegative$/^Providers_on_another_kind_are_rejected$' # TestStoreDiscoveryNegative/Providers on another kind are rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^Too_many_queries$' # TestDiscoveryListCaps/Too many queries`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^Queries_at_the_cap$' # TestDiscoveryListCaps/Queries at the cap`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^A_long_query$' # TestDiscoveryListCaps/A long query`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^An_empty_query$' # TestDiscoveryListCaps/An empty query`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^Duplicate_queries_are_dropped$' # TestDiscoveryListCaps/Duplicate queries are dropped`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^Too_many_providers$' # TestDiscoveryListCaps/Too many providers`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^Providers_at_the_cap$' # TestDiscoveryListCaps/Providers at the cap`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^A_long_provider$' # TestDiscoveryListCaps/A long provider`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryListCaps$/^An_empty_provider$' # TestDiscoveryListCaps/An empty provider`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryQueriesEmbedded$/^A_query_term_finds_the_note$' # TestDiscoveryQueriesEmbedded/A query term finds the note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryQueriesEmbedded$/^A_record_without_queries_embeds_as_before$' # TestDiscoveryQueriesEmbedded/A record without queries embeds as before`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryQueriesEmbedded$/^A_content_update_keeps_the_queries_in_the_vector$' # TestDiscoveryQueriesEmbedded/A content update keeps the queries in the vector`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^A_query_is_appended$' # TestUpdateMemoryAddQueries/A query is appended`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryNeverWrites$/^A_search_leaves_queries_unchanged$' # TestSearchDiscoveryNeverWrites/A search leaves queries unchanged`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^add_queries_on_a_curated_record_is_rejected$' # TestUpdateMemoryAddQueries/add_queries on a curated record is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^add_queries_up_to_the_cap_is_accepted$' # TestUpdateMemoryAddQueries/add_queries up to the cap is accepted`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^add_queries_past_the_cap_is_rejected$' # TestUpdateMemoryAddQueries/add_queries past the cap is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^add_queries_of_a_present_entry_at_the_cap$' # TestUpdateMemoryAddQueries/add_queries of a present entry at the cap`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^An_empty_or_long_entry_in_add_queries_is_rejected$' # TestUpdateMemoryAddQueries/An empty or long entry in add_queries is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestUpdateMemoryAddQueries$/^add_queries_on_a_record_of_another_owner$' # TestUpdateMemoryAddQueries/add_queries on a record of another owner`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreOrigin$/^A_source_note_is_external$' # TestStoreOrigin/A source note is external`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreOrigin$/^A_url_citation_makes_a_fact_external$' # TestStoreOrigin/A url citation makes a fact external`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreOrigin$/^A_map_with_file_citations_has_no_origin$' # TestStoreOrigin/A map with file citations has no origin`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreOrigin$/^A_client\-sent_origin_is_ignored$' # TestStoreOrigin/A client-sent origin is ignored`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestDiscoveryPayloadKeys$/^Legacy_url\-cited_payload_reads_as_external$' # TestDiscoveryPayloadKeys/Legacy url-cited payload reads as external`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreRuleRejectsExternalOrigin$/^A_legacy_external_record_is_protected$' # TestStoreRuleRejectsExternalOrigin/A legacy external record is protected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestExternalNotice$/^search_discovery_marks_a_source_note$' # TestExternalNotice/search_discovery marks a source note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestExternalNotice$/^An_internal_record_carries_no_notice$' # TestExternalNotice/An internal record carries no notice`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestConnectDiscoveryResearch$/^Connect_marks_a_source_note$' # TestConnectDiscoveryResearch/Connect marks a source note`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCLIDiscoveryResearch$/^The_CLI_prints_the_notice$' # TestCLIDiscoveryResearch/The CLI prints the notice`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestModelExternalOrigin$/^Update_keeps_the_mark$' # TestModelExternalOrigin/Update keeps the mark`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestModelExternalOrigin$/^Supersession_carries_the_mark$' # TestModelExternalOrigin/Supersession carries the mark`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreOrigin$/^store_discovery_with_id_keeps_the_mark$' # TestStoreOrigin/store_discovery with id keeps the mark`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestModelExternalOrigin$/^state_machine$' # TestModelExternalOrigin/state_machine`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryExpiry$/^A_fact_with_an_expiry_is_stored$' # TestStoreDiscoveryExpiry/A fact with an expiry is stored`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryExpiry$/^A_past_expiry_is_rejected$' # TestStoreDiscoveryExpiry/A past expiry is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryExpiry$/^An_expiry_at_the_store_instant_is_rejected$' # TestStoreDiscoveryExpiry/An expiry at the store instant is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryExpiry$/^A_malformed_expiry_is_rejected$' # TestStoreDiscoveryExpiry/A malformed expiry is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNegativeCeiling$/^A_negative_note_without_an_expiry_is_rejected$' # TestStoreDiscoveryNegativeCeiling/A negative note without an expiry is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNegativeCeiling$/^An_expiry_past_the_ceiling_is_rejected$' # TestStoreDiscoveryNegativeCeiling/An expiry past the ceiling is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNegativeCeiling$/^An_expiry_at_the_ceiling_is_stored$' # TestStoreDiscoveryNegativeCeiling/An expiry at the ceiling is stored`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^Search_hides_an_expired_negative_note$' # TestDiscoveryRecallGate/Search hides an expired negative note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^list_scheduled_shows_the_expired_note$' # TestDiscoveryRecallGate/list_scheduled shows the expired note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^get_memory_still_returns_the_expired_note$' # TestDiscoveryRecallGate/get_memory still returns the expired note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^An_archived_note_stays_hidden$' # TestDiscoveryRecallGate/An archived note stays hidden`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^A_superseded_note_stays_hidden$' # TestDiscoveryRecallGate/A superseded note stays hidden`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^A_private_note_of_another_owner_stays_hidden$' # TestDiscoveryRecallGate/A private note of another owner stays hidden`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryRecallGate$/^prune\-expired_removes_an_expired_note$' # TestDiscoveryRecallGate/prune-expired removes an expired note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryNeverDue$/^An_expiring_negative_note_is_not_due$' # TestDiscoveryNeverDue/An expiring negative note is not due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestDiscoveryNeverDue$/^An_expiring_negative_note_is_not_due$'`
- exit 0: `go test -count=1 -v ./internal/worker -run '^TestDiscoveryNeverDue$/^An_expired_negative_note_is_not_due$' # TestDiscoveryNeverDue/An expired negative note is not due`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestDiscoveryNeverDue$/^An_expired_negative_note_is_not_due$'`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestDiscoveryNeverDue$/^mark_due_on_a_discovery$' # TestDiscoveryNeverDue/mark_due on a discovery`
- exit 0: `go test -count=1 -v ./internal/store -run '^TestDiscoveryNeverDue$/^mark_due_on_a_discovery$'`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryURL$/^A_note_is_found_by_its_URL$' # TestSearchDiscoveryURL/A note is found by its URL`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryURL$/^A_different_URL_is_not_a_match$' # TestSearchDiscoveryURL/A different URL is not a match`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryURL$/^Both_query_and_url_are_rejected$' # TestSearchDiscoveryURL/Both query and url are rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryURL$/^Neither_query_nor_url_is_rejected$' # TestSearchDiscoveryURL/Neither query nor url is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryURL$/^A_URL_lookup_applies_the_recall_rules$' # TestSearchDiscoveryURL/A URL lookup applies the recall rules`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^A_changed_source_keeps_its_history$' # TestStoreDiscoverySupersedes/A changed source keeps its history`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^Both_id_and_supersedes_are_rejected$' # TestStoreDiscoverySupersedes/Both id and supersedes are rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^A_curated_target_is_rejected$' # TestStoreDiscoverySupersedes/A curated target is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^A_target_of_another_owner_is_not_found$' # TestStoreDiscoverySupersedes/A target of another owner is not found`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSupersedeMemoryRejectsDiscovery$/^A_discovery_target_is_rejected$' # TestSupersedeMemoryRejectsDiscovery/A discovery target is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSupersedeMemoryRejectsDiscovery$/^Each_discovery_target_is_named$' # TestSupersedeMemoryRejectsDiscovery/Each discovery target is named`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteCap$/^A_page\-sized_note_is_rejected$' # TestStoreDiscoveryNoteCap/A page-sized note is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteCap$/^A_note_at_the_cap_is_stored$' # TestStoreDiscoveryNoteCap/A note at the cap is stored`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteCap$/^A_map_keeps_the_larger_cap$' # TestStoreDiscoveryNoteCap/A map keeps the larger cap`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteCap$/^An_update_cannot_grow_a_note_past_the_cap$' # TestStoreDiscoveryNoteCap/An update cannot grow a note past the cap`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteScope$/^A_project_scope_is_rejected_for_a_source_note$' # TestStoreDiscoveryNoteScope/A project scope is rejected for a source note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteScope$/^A_repository_scope_is_accepted$' # TestStoreDiscoveryNoteScope/A repository scope is accepted`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteScope$/^The_user_tier_is_accepted_and_stays_private$' # TestStoreDiscoveryNoteScope/The user tier is accepted and stays private`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestConnectDiscoveryResearch$/^Connect_rejects_a_negative_note_without_an_expiry$' # TestConnectDiscoveryResearch/Connect rejects a negative note without an expiry`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestConnectDiscoveryResearch$/^Connect_stores_a_negative_note_without_a_citation$' # TestConnectDiscoveryResearch/Connect stores a negative note without a citation`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCLIDiscoveryResearch$/^The_CLI_stores_a_negative_note_without_a_citation$' # TestCLIDiscoveryResearch/The CLI stores a negative note without a citation`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestConnectDiscoveryResearch$/^A_URL_lookup_takes_the_same_default_k_on_each_lane$' # TestConnectDiscoveryResearch/A URL lookup takes the same default k on each lane`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreRuleRejectsExternalOrigin$/^store_rule_cannot_replace_a_source_note$' # TestStoreRuleRejectsExternalOrigin/store_rule cannot replace a source note`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreRuleRejectsExternalOrigin$/^StoreRule_cannot_replace_an_external_fact$' # TestStoreRuleRejectsExternalOrigin/StoreRule cannot replace an external fact`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreRuleRejectsExternalOrigin$/^An_internal_record_can_still_be_replaced$' # TestStoreRuleRejectsExternalOrigin/An internal record can still be replaced`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestSearchDiscoveryURL$/^A_URL_lookup_with_kind_is_rejected$' # TestSearchDiscoveryURL/A URL lookup with kind is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^A_replace_by_id_keeps_the_chain$' # TestStoreDiscoverySupersedes/A replace by id keeps the chain`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoveryNoteScope$/^A_tailed_user\-tier_scope_is_rejected_for_a_source_note$' # TestStoreDiscoveryNoteScope/A tailed user-tier scope is rejected for a source note`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCLIDiscoveryResearch$/^The_CLI_looks_up_by_URL$' # TestCLIDiscoveryResearch/The CLI looks up by URL`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCLIDiscoveryResearch$/^\-\-url$' # TestCLIDiscoveryResearch/--url`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCLIDiscoveryResearch$/^An_empty_\-\-content_is_rejected$' # TestCLIDiscoveryResearch/An empty --content is rejected`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^Replace_keeps_the_stored_external_mark$' # TestStoreDiscoverySupersedes/Replace keeps the stored external mark`
- exit 0: `go test -count=1 -v ./cmd/engram -run '^TestCLIDiscoveryResearch$/^A_url_citation_with_a_comma_stays_one_citation$' # TestCLIDiscoveryResearch/A url citation with a comma stays one citation`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^Update_keeps_the_stored_external_mark$' # TestStoreDiscoverySupersedes/Update keeps the stored external mark`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^Supersede_passes_a_stored_external_mark_to_the_new_record$' # TestStoreDiscoverySupersedes/Supersede passes a stored external mark to the new record`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^Supersede_refuses_a_rule_over_a_stored_external_record$' # TestStoreDiscoverySupersedes/Supersede refuses a rule over a stored external record`
- exit 0: `go test -count=1 -v ./internal/server -run '^TestStoreDiscoverySupersedes$/^UpsertRule_refuses_a_stored_external_record$' # TestStoreDiscoverySupersedes/UpsertRule refuses a stored external record`

## Dropped

None.

## Lens notes

- verify: R-198 and R-199 are fixed at head: Store.Update carries fresh.Origin under its lock (internal/store/store.go:2707) and Store.Supersede passes a locked target's origin to the new record (internal/store/store.go:3160), each with a subtest in TestStoreDiscoverySupersedes that writes a stale snapshot. R-200 belongs to a requirement of another batch.
- verify: The CLI prints every notice line, prefixed with the record's short id, in one block before the record table or view, not directly above each record. That meets 'before that note' and the CLI test asserts the order.
- verify: The CLI notice test runs against a stub server that supplies the notice. The server side of the notice is proven separately by TestExternalNotice and TestConnectDiscoveryResearch.
- verify: I3 names internal/server/tools.go as its Enforced path. The ceiling check itself is parseDiscoveryNotAfter in internal/server/discoverynotes.go:154, which storeDiscovery in tools.go:1816 calls on every store and replace. The write path is enforced, so this is no finding, but the design could name discoverynotes.go.
- verify: TestStoreDiscoverySupersedes/A replace by id keeps the chain asserts that N1 is absent from the search hits but not that the search returned N2, so a search that returned nothing would also pass that line. The links that keep N1 hidden are asserted directly, so the scenario still holds.
- verify: The fixed rows R-198, R-199 and R-200 belong to requirements of other batches. In passing: Store.Update carries the fresh external mark at internal/store/store.go:2707, and Store.UpsertRule refuses a stored external record at internal/store/store.go:1098.
- verify: unlisted-edge: engram store-discovery parses --not-after locally before the request, so an input with a malformed --not-after and a second fault, such as an unknown --kind, fails with field=not_after hint=format, while store_discovery checks kind first (validateStoreDiscovery runs before parseDiscoveryNotAfter at internal/server/tools.go:1811-1816) and fails with field=kind hint=enum. Only the precedence between two faults differs, and the typed Timestamp of StoreDiscoveryRequest forces the local parse, as engram schedule already does.
- verify: engram store-discovery and engram supersede take a citation as <kind>:<ref> only (parseCitationFlags, cmd/engram/client_supersede.go:32, unchanged by this change), so the CLI cannot set a citation's locator, pin or excerpt. A literal reading of 'Each SHALL accept the fields of its MCP tool' covers those subfields, but D16 lists the CLI additions as --not-after, --query, --provider and --supersedes, and no scenario uses them.
- verify: search_discovery's kind and cross_spine have no field on SearchDiscoveriesRequest or engram search-discovery; D8 records that only the MCP tool takes kind, and the Connect handler derives cross_spine from an empty scope.
- verify: Prior row R-200 (check-then-write race in deps.storeRule) is gone at head: deps.storeRule writes through Store.UpsertRule, which re-reads the record under the per-record lock that Store.Replace takes and returns ErrExternalOriginRule for an external record (internal/store/store.go:1091). TestStoreDiscoverySupersedes/UpsertRule refuses a stored external record asserts it, so no finding raises R-200 again.
- verify: I2 holds at each Enforced path: deps.storeRule (internal/server/rules.go:141), validateStoreArgs (internal/server/tools.go:1386), supersedeMemory via rejectExternalRuleCorrection (internal/server/tools.go:2977, internal/server/supersedepreview.go:81), Store.UpsertRule and Store.Supersede under the lock (internal/store/store.go:1098, 3164). Its tests exist and their verification runs passed.
- verify: No other lane writes a rule from an existing record: store_memory has no id argument, update_memory cannot change category, and Connect StoreMemory and ScheduleMemory have a category allowlist without rule (design D12).

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 5 | blocker | in-change | unmet-requirement | ["artifact",["specs/discovery-memory/spec.md","Scenario: A query is appended"],"**WHEN** the caller calls `update_memory` with `add_queries` `[\\"b\\", \\"a\\"]`"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.61 | The MCP update_memory closure requires content, so an update_memory call with add_queries alone fails before D3's merge runs; D3 does not relax that check. |
| R-2 | 1 | 5 | blocker | in-change | unmet-requirement | ["artifact",["specs/discovery-memory/spec.md","Requirement: External origin never reverts"],"The operations are `store_discovery`, `update_memory`, `supersede_memory`, `archive_memory`,"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.78 | store_discovery with id rebuilds the record from its arguments, so D4's externalOrigin(kind, citations) drops origin when a source note is replaced in place by a map or fact without a url citation; no decision keeps the stored mark, and the D17 model omits this operation. |
| R-3 | 1 | 5 | blocker | in-change | unmet-requirement | ["path","proto/engram/v1/engram.proto",315] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | StoreDiscoveryRequest keeps protovalidate citations min_items 1, so the Connect lane and the CLI refuse a negative note with no citation; task 7.1 widens only the kind rule. |
| R-4 | 1 | 5 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D13: Payload keys and the migration step"],"One registered step, v1 to v2, stamps `origin` `external` on each legacy"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? blocker 0.85 | D13's v1 to v2 step adds origin only to url-cited records, but Store.Migrate runs CheckAdditive on every backlog record and requires each declared key to be added or present, so a record without a url citation fails the check and the whole engram migrate call is refused. |
| R-5 | 1 | 5 | should-fix | in-change | next-change | ["artifact",["proposal.md","Impact"],"rule, `external-origin-never-rule`, joins the catalog."] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? blocker 0.85 | The proposal names one new declared rule, but every new conditional_required, mutually_exclusive and not_applicable rejection of D3, D5, D7, D8 and D9 must go through conditionalErrf with a declared surfaces rule, or TestNoUnregisteredConditionalRejection fails the full gate of task 9.2. |
| R-6 | 1 | 5 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: supersede_memory does not take a discovery target"],"and SHALL name each discovery target. The rejection SHALL"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | supersede_memory SHALL name each discovery target, but task 5.3 plans one test with one target, so a rejection naming only the first discovery passes. |
| R-7 | 1 | 5 | should-fix | in-change | unmet-requirement | ["path","internal/server/tools.go",2410] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | update_memory checks replacement content against the general content cap, so a source or negative note can be grown to 64 KiB after store; no task applies the note cap there. |
| R-8 | 1 | 5 | should-fix | in-change | unmet-requirement | ["path","internal/server/tools.go",1824] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | store_discovery with id replaces a record with a fresh payload and carries only the short_id, so replacing a source note by id with a map of file citations drops origin; task 5.6's model omits replace-by-id. |
| R-9 | 1 | 5 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","D13: Payload keys and the migration step"],"It declares itself reversible, because removing the key"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | scope? in-change 0.76; severity? blocker 0.91 | engram migrate revert to v1 applies the v2 inverse to every v2 record, and every new write is stamped v2, so it strips an inherited origin that kind and citations cannot re-derive, breaking I1 and I2. |
| R-10 | 1 | 5 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: Queries and providers are bounded lists"],"`providers` SHALL hold at most"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | The list-cap tests check only 33 queries, a 513-byte query and an empty provider; the at-cap sides, the provider caps and an empty query are untested, and the fuzz oracle passes a validator that rejects everything. |
| R-11 | 1 | 5 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: A research note has a smaller content cap"],"- **WHEN** the caller stores a `map` discovery with 20000 bytes of content"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | The note cap is tested only one past the limit (8193) and the map side at a mid-range 20000; no test stores a note at exactly the cap, so an off-by-one >= check passes. |
| R-12 | 1 | 5 | should-fix | in-change | false-test | ["artifact",["specs/discovery-memory/spec.md","Requirement: A discovery can carry an expiry"],"and a value not in the future SHALL fail with"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | The ordering rule for not_after is tested only one minute in the past; not_after equal to the store instant, the equality edge of 'not in the future', is untested. |
| R-13 | 1 | 5 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D3: An explicit append through `update_memory`"],"A merge past 32 entries fails with"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | D3 checks add_queries only for the merged count; no task rejects an empty or over-512-byte entry on the update path, so the per-entry bounds hold only at store time. |
| R-14 | 1 | 5 | should-fix | in-change | false-test | ["path","internal/server/tools.go",2455] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  |  | update_memory re-embeds a content or tags change with EmbedText(content, tags); no task tests that this re-embed keeps the record's queries, so a caller passing nil silently drops them from the vector. |
| R-15 | 1 | 5 | suggestion | in-change |  | ["artifact",["tasks.md","1. Blocker and measurements before the build"],"Wait for the sibling change `user-scope-tier` (#1077) to merge"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.69 | The sibling change user-scope-tier has already merged at head and defines discovery:user, yet task 1.1 waits for it and D11 leaves the scope name to be recorded later. |
| R-16 | 1 | 5 | suggestion | in-change |  | ["artifact",["design.md","D6: The recall gate covers discoveries"],"If the sibling change `mcp-events-memory-revealed` lands first with its extracted"] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.69 | D6 makes recallGateConditions conditional on a sibling change, but the helper already exists at head, and SearchDiscoveryReranked already reads through SearchDiscovery, so the gate belongs in SearchDiscovery alone. |
| R-17 | 1 | 5 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"its promotion, and the skill tells the agent to treat a note as data."] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.64 | The prompt-injection risk relies on the skill telling the agent to treat a note as data, but task 8.1 does not add that step to the discovering skill. |
| R-18 | 1 | 5 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"The skill tells the agent to store the canonical URL. Normalization can come later."] | resolved | resolved in round 5 from fixed 5151826d86127706f2f12356d42bfbe97a0642d9 | 1 |  | severity? should-fix 0.87 | The exact-URL risk relies on the skill telling the agent to store the canonical URL, but no task adds that guidance. |
| R-19 | 2 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"covers tasks.md 6.2 Covers: names \\"Every lane applies the same discovery rules, A read marks external content as data\\", which is no requirement of the change"] | resolved | resolved in round 3 from fixed 270a5cfe6c66718f716289cba4f9e993d9be47a3 | 2 |  |  | spec_check.py: covers tasks.md 6.2 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", which is no requirement of the change |
| R-20 | 2 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"covers tasks.md 6.3 Covers: names \\"Every lane applies the same discovery rules, A read marks external content as data\\", which is no requirement of the change"] | resolved | resolved in round 3 from fixed 270a5cfe6c66718f716289cba4f9e993d9be47a3 | 2 |  |  | spec_check.py: covers tasks.md 6.3 Covers: names "Every lane applies the same discovery rules, A read marks external content as data", which is no requirement of the change |
| R-21 | 2 | 3 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"untasked tasks.md \\"Every lane applies the same discovery rules\\" no task covers the requirement"] | resolved | resolved in round 3 from fixed 270a5cfe6c66718f716289cba4f9e993d9be47a3 | 2 |  |  | spec_check.py: untasked tasks.md "Every lane applies the same discovery rules" no task covers the requirement |
| R-22 | 4 | 5 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I2: No write produces a rule from a record with external origin. Enforced:"] | resolved | resolved in round 5 from fixed 756dab2817766f2ea53dcc8e4331a756605e6c78 | 4 |  | severity? should-fix 0.74 | I2 names internal/server/rules.go and task 5.4 as its enforcement, but rules.go bars only store_rule; the store_memory, schedule_memory and supersede_memory bars live in internal/server/tools.go (validateStoreArgs and supersedeMemory), added by task 5.5, and task 5.4 is the discovery-target rejection. |
| R-23 | 4 | 5 | should-fix | in-change | false-test | ["path","internal/server/discoverynotes_origin_test.go",221] | resolved | resolved in round 5 from fixed 7203d4b0265efaa517fa4b4001613876a67ce5ee | 4 |  |  | The scenario 'Replace by id keeps the mark' says get_memory returns kind map and origin external, but its tests assert origin alone. A store_discovery with id that left the old source note in place (no replace) would still read external, so the test passes with replace-by-id broken. TestModelExternalOrigin's replace step checks only origin too. |
| R-24 | 4 | 5 | should-fix | in-change | wrong-behaviour | ["path","internal/server/protoconv.go",126] | resolved | resolved in round 5 from fixed 27d9693c93c4a2426b4944775138111610b22d46 | 4 |  |  | The Connect StoreDiscovery lane rounds not_after up to the next whole second (windowBoundCeil) before the core checks it, while the MCP lane parses the sub-second value as sent. A sub-second not_after within the last second before the negative ceiling is accepted on MCP and rejected out_of_range on Connect, and a value up to one second before the store instant is rejected ordering on MCP and accepted on Connect. The ceil exists for schedule_memory; design D5 says only that store_discovery parses not_after as parseWindow does, and D16 records no rounding. |
| R-106 | 4 | 5 | blocker | in-change | unmet-requirement | ["artifact",["review","requirement"],"External origin never reverts"] | resolved | resolved in round 5 from fixed 7203d4b0265efaa517fa4b4001613876a67ce5ee | 4 |  |  | the requirement 'External origin never reverts' is PARTIAL: The code carries the mark on update, supersession and replace by id, and the update and supersession scenarios are proven. The only tests of 'Replace by id keeps the mark' assert origin but not kind map, so they pass even if the replace wrote nothing (ver-1). |
| R-107 | 6 | 7 | blocker | in-change | unmet-requirement | ["artifact",["specs/discovery-memory/spec.md","Requirement: A research note goes to the user tier or one repository"],"Any other scope SHALL fail with `field=scope hint=prefix`."] | resolved | resolved in round 7 from fixed 7c9d037fe95254cfa6a4a6a46899097155338a74 | 6 |  | severity? should-fix 0.71 | A source or negative note in a tailed user-tier scope such as discovery:user:x fails with field=scope hint=format, because rejectUserTierTail runs before validateResearchNoteScope. The requirement says any scope other than discovery:user or discovery:repo:<tail> fails with hint=prefix. No scenario and no Not covered line covers this input. |
| R-108 | 6 | 7 | should-fix | in-change | unmet-requirement | ["path","cmd/engram/client_search_discovery.go",36] | resolved | resolved in round 7 from fixed 7c9d037fe95254cfa6a4a6a46899097155338a74 | 6 |  |  | engram search-discovery with neither --query nor --url fails locally with a plain usage message that carries no field= or hint=, while search_discovery and SearchDiscoveries reject the same input with field=query hint=required. The requirement asks every lane to reject the same inputs with the same field and hint, and the CLI test asserts only the exit code. |
| R-193 | 7 | 8 | blocker | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I7: Each read lane marks a record with external origin with the notice. Enforced:"] | resolved | resolved in round 8 from fixed 630f145ae7686ff922704ae0caeaeeef3c39a183 | 7 |  | severity? should-fix 0.73 | I7 names internal/server/protoconv.go as an Enforced path of the Connect notice, but protoconv.go maps no origin or notice. The Connect lane sets both in memoryToProto in internal/server/connectapi.go. |
| R-194 | 7 | 8 | should-fix | in-change | wrong-behaviour | ["path","cmd/engram/client_store_discovery.go",41] | resolved | resolved in round 8 from fixed 630f145ae7686ff922704ae0caeaeeef3c39a183 | 7 |  |  | engram store-discovery with an empty --content fails locally with a plain usage message that has no field= or hint=. store_discovery and StoreDiscovery reject the same input with field=content hint=required. The requirement asks the CLI lane to reject the same inputs with the same field and hint. This is the same kind of gap as R-108, which the search-discovery fix closed. |
| R-195 | 7 | 11 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"The CLI looks up by URL"] | refuted | Run line 123 ran both subtests in one -run regex and passed. The merge matches the --url name only alone, so round 8 runs each subtest on its own line. |  |  |  | covered row 'The CLI looks up by URL' has no verification run |
| R-196 | 9 | 10 | should-fix | in-change | wrong-behaviour | ["path","internal/server/tools.go",1847] | resolved | resolved in round 10 from fixed b98a52c87404ab62984412e3977959a75aa4eabb | 9 |  | severity? blocker 0.74 | store_discovery with id reads the old record's origin outside the per-record lock, and Store.Replace re-reads only the supersession links under that lock. If a concurrent replace by id turns the record into a source note between the Get and the Replace, the second replace writes a map with no origin, so the external mark reverts. The requirement says a record that replaces an external record by id SHALL have the mark after any sequence of operations. |
| R-197 | 9 | 10 | should-fix | in-change | wrong-behaviour | ["path","cmd/engram/client_store_discovery.go",84] | resolved | resolved in round 10 from fixed db3ee6d42387ecfe7f558165827e69cfea655494 | 9 |  |  | engram store-discovery reads --citation with a pflag StringSlice, which splits a value on commas as CSV. A url citation with a comma, such as https://en.wikipedia.org/wiki/Washington,_D.C., becomes two values, and parseCitationFlags fails the second with a plain usage message that has no field= or hint=. The store_discovery MCP tool and StoreDiscovery accept the same citation. The requirement asks the CLI lane to accept the fields of its MCP tool, and this change makes url citations the core of a source note. The same file already uses StringArrayVar for --query so that a comma stays inside one value, and the test asserts that for --query only. |
| R-198 | 10 | 11 | should-fix | in-change | wrong-behaviour | ["path","internal/store/store.go",2673] | resolved | resolved in round 11 from fixed 107d490ddf5f912febbb0321a7a6c97d2d7f5e18 | 10 |  |  | Store.Update re-reads the record under its lock but carries only the links, the archive stamp, the schema version and the due keys from it, not origin. If a store_discovery with id turns the record into a source note between update_memory's FetchForUpdate and Store.Update, the update upserts its stale snapshot with no origin, and the external mark reverts. This is the race R-196 closed in Store.Replace, on the update path. The requirement says a record with origin external SHALL keep it after any sequence of the operations, update_memory included. |
| R-199 | 10 | 11 | should-fix | in-change | wrong-behaviour | ["path","internal/server/tools.go",1909] | resolved | resolved in round 11 from fixed 107d490ddf5f912febbb0321a7a6c97d2d7f5e18 | 10 |  | severity? blocker 0.72 | store_discovery with supersedes decides the successor's origin from targets read before Store.Supersede takes the target locks. Store.Supersede re-reads each target under the lock but never carries its origin to the new record. If a concurrent store_discovery with id turns a target into a source note in between, the successor is written without the mark, although the requirement says each record that supersedes an external record SHALL have it. |
| R-200 | 10 | 11 | should-fix | in-change | unmet-requirement | ["path","internal/server/rules.go",137] | resolved | resolved in round 11 from fixed 107d490ddf5f912febbb0321a7a6c97d2d7f5e18 | 10 |  | severity? blocker 0.98 | deps.storeRule reads the record that id names and checks its origin with no per-record lock, then embeds and writes with the unlocked Store.Upsert. A store_discovery by id that turns the same owned record into a source note lands under Store.Replace's lock between that check and the write, and the rule then overwrites the external record. This is the same check-then-write race that R-196 closed for store_discovery, and it breaks 'No write on any lane SHALL produce a record of category rule from a record with external origin'. |
| R-201 | 11 | 11 | should-fix | in-change | wrong-behaviour | ["path","internal/server/tools.go",2497] | accepted | ticket: none; reason: Known last-writer-wins gap of update_memory under concurrent writes by one owner. It is the first item of follow-up #1138, filed before this round. |  |  | severity? blocker 0.81 | add_queries merges into the FetchForUpdate snapshot, and Store.Update re-reads links, archive, due keys and origin under the lock but not queries, then upserts the snapshot. Two concurrent add_queries calls on one note (or an add_queries racing a content or tags update_memory) both succeed, and the later write drops the entries the earlier one appended, from the payload and the vector. The requirement says the server SHALL append each entry not already present. This is the check-then-write pattern that R-198 closed for origin, on the queries key. |

## Reviewed files

| path | content |
|---|---|
| CLAUDE.md | 49d0d81c91ea2624eb0d3c6070e5e9eafa7a7581 |
| Taskfile.yaml | 1794d0cd9f0cd60a93463853f58ebee3d3933102 |
| charts/engram/templates/_helpers.tpl | cd7f060ce913336ead95fe7f542ca2eaf56f8ed0 |
| charts/engram/values.yaml | 6bf4ccfa4a97c73ad4d93e870c08be11091cf966 |
| cmd/engram/client_common.go | d14ae4eca944c568a2c9f664120e4aac978ac26c |
| cmd/engram/client_delete.go | 1ef5433b9bcfe7307b852629417ae11ffe2b3229 |
| cmd/engram/client_discovery_research_test.go | f903c1c3d6212b4a302b11b8d1add1a8e3b0460f |
| cmd/engram/client_due.go | c9f3905f5de0e70e96195a4483c0ead7212c57a2 |
| cmd/engram/client_get.go | f04e1a04cc384c2db90876bde7814e2bf8a3ce2c |
| cmd/engram/client_related.go | f1fe1ff97bbc03e5c0014aafc4638fc314bdf117 |
| cmd/engram/client_search_discovery.go | 02c0be8dd7e83e692cebda2675a5f46caa1d22b0 |
| cmd/engram/client_store_discovery.go | d84bb70a8b4fc72eb013c73c56ae51a8ed4ba530 |
| cmd/engram/client_supersede.go | 2ec08eb1b3b61f04b4d01d62caa1378029f47883 |
| cmd/engram/client_update.go | 766a0667768a49304a7e548c244313396584ff6b |
| cmd/engram/client_writes_test.go | 27f77d8bc55da85b7d08969a7bdfb16ff5e1e918 |
| cmd/engram/clienttest_test.go | d64e26d276a3616208f9515627191a1719c4311d |
| cmd/engram/destructive_test.go | b0328d2ed1d863af65139f49c5e9363e9fda8fa9 |
| cmd/engram/prime.go | 62bd5a87e4c1d1b8d2d02cbd6249b12c04071786 |
| cmd/engram/prime_test.go | 9d7273552ee2f81a88c21430a51c9606f9aa058e |
| cmd/engram/surfaces_test.go | 29dd0d23bec34c43eec3ac4e0e168b65c49f7b4a |
| cmd/engram/testdata/catalog.golden | f27f00f932404e21bb5111f37fd8c04a09bb38f6 |
| cmd/engram/testdata/help.golden | da3e89a648995a1e1ef3b041300b62c7326fc7d6 |
| docs-site/src/content/docs/guides/cli.md | 343d89fe1fc0e3ae20971cb32493f72f1fae46ff |
| docs-site/src/content/docs/guides/configure.md | ab55fe14fb9a3aa2c5b4f05ce4f0098820a9ac7d |
| docs-site/src/content/docs/reference/errors.md | d94fc11610269d1e477c1dadd6c6e1caedc62d73 |
| docs-site/src/content/docs/reference/memory-record.md | 9e05ed6449f52b9f2370ae6919d8e69e9fe9e490 |
| docs-site/src/content/docs/reference/tools.md | 9353757e77925becf2116f925f063909c15dd3f9 |
| gen/go/engram/v1/engram.pb.go | 9ea8825c02e8e71e5e57770d434a4f225d1ec4a1 |
| gen/ts/engram/v1/engram_pb.ts | 68f44355ec4b5cce1cb4632dfcde69392eef7bae |
| internal/config/config.go | 85f26809bad2e44f59346af7193c43cbf2b73a89 |
| internal/config/discovery.go | 723879b61d159115f60bec265acd5f9c13d9addc |
| internal/config/discovery_test.go | 58ef847cb01deb35cbcbf94b1d2001189e12b56b |
| internal/config/registry.go | d7ee954c42562dc410287741a9a9828f5c3f7fd9 |
| internal/config/validate.go | 228f66d43adadd3a569cfec84efeba5df28a04a8 |
| internal/retrievaleval/retrieval_eval_test.go | afe008a7adb359e5841b7b5e32ef1384d74be128 |
| internal/server/connect_discovery_research_test.go | 8b58625be48cd68028c7de86e36740e05c070503 |
| internal/server/connectapi.go | 17f04d50faf2544cec19090d4ac5977c5f657c07 |
| internal/server/connectapi_parity_test.go | 0fea8dac0500d852b7d82dae8f5014c9418b541a |
| internal/server/connectdescriptor_test.go | 59ee3efbf0e159953416e3779218c21c15b57208 |
| internal/server/connecterror.go | 6a36e78f8f5a0ee3954678ba368f4578d3e3e2ef |
| internal/server/discoverynotes.go | c7e5dc0e45244b97028793d6521e2284f4b999cd |
| internal/server/discoverynotes_embed_test.go | e0d39c0a41446561df0066a0c276cc3d4e4bc9da |
| internal/server/discoverynotes_origin_test.go | 816a6c82e3d8c4617a3e10a51cab63712f085ea9 |
| internal/server/discoverynotes_recall_test.go | 755b4c6dfc2426c28b24637545a8c6c66367306e |
| internal/server/discoverynotes_test.go | afb8b5a4f5bfe0b674678976e93c30c3b4cffe3f |
| internal/server/due_test.go | 8e6d2541c80f60b0fd7e19e497cdb3fbf1b1224e |
| internal/server/fakestore_test.go | 2e67a97bca5691b38d919cfbf579deab5e5da8d6 |
| internal/server/fetch.go | 24d10af7b9c3b9c10a0062a2140ca5acdbfc57ca |
| internal/server/identity.go | c6d7d39004cd9f8efc29b2f8d3294a052fabdfa9 |
| internal/server/model_derived_test.go | 953d01bb623c4e60b13820196729e92c271f65ec |
| internal/server/protoconv.go | 12c583fd7752d4761c81b7ef7746cbbe5431027a |
| internal/server/rules.go | d3a6d1e4f8364ca2b288f2e570dc3a369d950378 |
| internal/server/schemarequired_test.go | 81536c9fb31f56c97184490424ad814990a54232 |
| internal/server/store_iface.go | e47c53bf49218e5c136255f709532e07d91381e7 |
| internal/server/summary.go | ad9d581574221c87ab5bdfc2ad7357edfd6cfb34 |
| internal/server/supersedepreview.go | f8c373d2737b6d69e4e24a5fac32c376b9e050ec |
| internal/server/tools.go | 116c6aba9099b21722b0991538c54e12500d2fad |
| internal/server/tools_test.go | 59b55809e9f86070405da7fb18fc430fb22afefa |
| internal/skills/data/curating-memory/SKILL.md | 917d7394da9788611fc252c255590a515886c336 |
| internal/skills/data/discovering/SKILL.md | 6d1b70cdda5765ccd2c1955dce6c55181932bc45 |
| internal/store/boundedread.go | d495e42616f59999bbac2fbaea7882a5acdb8071 |
| internal/store/boundedread_oversized_test.go | ffac96ae3c0783271299b234ad5f7ca77017f31b |
| internal/store/boundedread_test.go | 4ac87a463b55a462f60b3dc78991ead407df306c |
| internal/store/discoverypayload_test.go | a1565af816a4ab5ef2590abce310ecbfef6de942 |
| internal/store/due.go | 30aff419e000ff59700e3df996d48c33a1e8be80 |
| internal/store/due_test.go | d878c3d64307d9b812147dec12e829ee6e0f46b5 |
| internal/store/embedtext_test.go | b82d5f5d1f2296af6ca7708be3cdf1cb6b242dbe |
| internal/store/origin_test.go | 066078e836a03ff615131d1b7ab60a2d533bcf06 |
| internal/store/provision_test.go | 1b644b41eb5804accd3e3c292c688de9001d0dff |
| internal/store/reindex_test.go | 03f200bffdfa8ee01a71e69cd230e2f2a8f504a8 |
| internal/store/schemaversion_compat_test.go | 30d71e70824f7da5624f957694a3b889f6bb5d24 |
| internal/store/schemaversion_recallgate_test.go | 56e3ff58a3c327b8fcacfe9246027e488341a5f8 |
| internal/store/schemaversion_stamp_gate_test.go | b975696609763564e8f14da8700b038527d48aff |
| internal/store/store.go | 5b8f606620b6358760801c20003c675520e06f12 |
| internal/surfaces/conformance_test.go | 592203a5aa296e3f1f2af8e973e44383506e95d6 |
| internal/surfaces/normalize_test.go | 5d765a407fa22f1ec0afa17961934efcfdf36ebe |
| internal/surfaces/rules.go | e045d298b46b449c40dfbcefbb9a50f501af1587 |
| internal/surfaces/surfaces.go | 251dd23d120357d4f7201badf2d0aa06305b7f59 |
| internal/webauth/static/_app/immutable/chunks/16edUKf7.js | ee5aa365dafa13695005d74bd53c7c9262b83730 |
| internal/webauth/static/_app/immutable/chunks/1LlNAaFa.js | 578b0e1789d5c1845f271ad892b18d63e42561aa |
| internal/webauth/static/_app/immutable/chunks/3MrC79J4.js | ee8a539b17e07634e1e141c04056175c963ff489 |
| internal/webauth/static/_app/immutable/chunks/6uK4fL6P.js | absent |
| internal/webauth/static/_app/immutable/chunks/9Y86nuqF.js | absent |
| internal/webauth/static/_app/immutable/chunks/B2OBJRWU.js | 0bda44443b19d6ff4da209641ed15cc0126b9ed1 |
| internal/webauth/static/_app/immutable/chunks/B7COf_ss.js | absent |
| internal/webauth/static/_app/immutable/chunks/B8K2xwaH.js | 0b7b3c3d62ab6681b51a4901fb722179ed9aebdd |
| internal/webauth/static/_app/immutable/chunks/B8karAIM.js | 84017af60345f256498bc34c0569b711f3b720b5 |
| internal/webauth/static/_app/immutable/chunks/B9cCspLW.js | absent |
| internal/webauth/static/_app/immutable/chunks/BHJuaF2o.js | d8a13706c00f60a9b33357dbf1e9c09a25767af9 |
| internal/webauth/static/_app/immutable/chunks/BHYPdp5N.js | 6f43849627dececd4493c5a6ef22030321831a9a |
| internal/webauth/static/_app/immutable/chunks/BJ0R65XF.js | c4d68989a7644df99854f52e6bcbffe1de7aa7fc |
| internal/webauth/static/_app/immutable/chunks/BLkf4vj6.js | 08495539cb8fe3b37fc06aba3ec73b351dac19bb |
| internal/webauth/static/_app/immutable/chunks/BRpK4CCO.js | 7ecaf0c0979fd9c782501165706f5bdc362e4c88 |
| internal/webauth/static/_app/immutable/chunks/Bfyw24iR.js | b556d946f6c79b55f532ad3cd452248e2d783d39 |
| internal/webauth/static/_app/immutable/chunks/BiSs1dSd.js | 09b452aace4220c1c9b6c9238d3e74eafb9c009a |
| internal/webauth/static/_app/immutable/chunks/Bq1eN5sl.js | absent |
| internal/webauth/static/_app/immutable/chunks/Bt5TxKTc.js | absent |
| internal/webauth/static/_app/immutable/chunks/CDjXUc6l.js | 6948f0cf10a5eeeb85f42f07893b3471aacc7d39 |
| internal/webauth/static/_app/immutable/chunks/CKGoUVJn.js | absent |
| internal/webauth/static/_app/immutable/chunks/CLx0asCW.js | absent |
| internal/webauth/static/_app/immutable/chunks/COzn1Kci.js | b7923ea5693764cf66ac238002af30f4bbe2249b |
| internal/webauth/static/_app/immutable/chunks/CTBjEQuN.js | absent |
| internal/webauth/static/_app/immutable/chunks/CYMlNt-2.js | absent |
| internal/webauth/static/_app/immutable/chunks/CbnHob9A.js | b8e2e178f3cefae9a24cbc8ac05831826a22a3e7 |
| internal/webauth/static/_app/immutable/chunks/CcipKVG7.js | absent |
| internal/webauth/static/_app/immutable/chunks/CfLMdAGh.js | absent |
| internal/webauth/static/_app/immutable/chunks/CrJJWZF2.js | 85b5935f3bf1da8f8dde2a1bd1412606f97a5240 |
| internal/webauth/static/_app/immutable/chunks/CtVXhLgS.js | absent |
| internal/webauth/static/_app/immutable/chunks/Cz_Gd9c4.js | 82fe5e845bf62b00342bf90162cceef2c2c3edd7 |
| internal/webauth/static/_app/immutable/chunks/D0aV9Nwd.js | 7648cea8c9ab5c3ddd22e1e17d69d6393569424c |
| internal/webauth/static/_app/immutable/chunks/DCkjZZGn.js | absent |
| internal/webauth/static/_app/immutable/chunks/DDAQUIAv.js | absent |
| internal/webauth/static/_app/immutable/chunks/DF05CHo4.js | absent |
| internal/webauth/static/_app/immutable/chunks/DH5gy7YC.js | absent |
| internal/webauth/static/_app/immutable/chunks/DIS6l0nL.js | absent |
| internal/webauth/static/_app/immutable/chunks/DYR5lAir.js | 358a5b2c30025c8ebbf14c3f386047e209ea5fd0 |
| internal/webauth/static/_app/immutable/chunks/DZCTY2jc.js | absent |
| internal/webauth/static/_app/immutable/chunks/Dejjezep.js | absent |
| internal/webauth/static/_app/immutable/chunks/DidE2Csx.js | 53a3493d54dde4e205ec2e592e5f1a34fb78f72e |
| internal/webauth/static/_app/immutable/chunks/DlV0nL6_.js | 0a4d385c9fa28ced2e0f6879c2821a899412002c |
| internal/webauth/static/_app/immutable/chunks/DligqLx6.js | ae2f0d55fecc46e75cc4b1de94fd58697ef47114 |
| internal/webauth/static/_app/immutable/chunks/Mi0jrbf2.js | absent |
| internal/webauth/static/_app/immutable/chunks/Mit_JAoU.js | absent |
| internal/webauth/static/_app/immutable/chunks/TJKly2qT.js | absent |
| internal/webauth/static/_app/immutable/chunks/UDrBcH4t.js | 127d3ab5ff9344a7e3bf355cce6088807b7962a5 |
| internal/webauth/static/_app/immutable/chunks/a1m5pJJi.js | absent |
| internal/webauth/static/_app/immutable/chunks/gzSi06Iv.js | a07a22742031bc6e3776b5acfd7f90ccc9b707ba |
| internal/webauth/static/_app/immutable/chunks/iNTGA6I0.js | absent |
| internal/webauth/static/_app/immutable/chunks/nWZmTFpK.js | 9fb9b9b70dbcb2c4c85a8d2d372655a042abb19a |
| internal/webauth/static/_app/immutable/chunks/odlXW9xG.js | 238bdbbae736a8622bb2df2c1e2fe4fe0e66ed14 |
| internal/webauth/static/_app/immutable/chunks/pZ1ABvth.js | absent |
| internal/webauth/static/_app/immutable/chunks/qvLbvoF8.js | dc3fb289967a68a2a23505b4a4248a070358881e |
| internal/webauth/static/_app/immutable/chunks/xrtvpUDq.js | absent |
| internal/webauth/static/_app/immutable/chunks/yVMH3I8e.js | absent |
| internal/webauth/static/_app/immutable/entry/app.BAoH1m6Z.js | 522d4d519ea8265fabb4f9b12f689255947bb72f |
| internal/webauth/static/_app/immutable/entry/app.C7rIoIDa.js | absent |
| internal/webauth/static/_app/immutable/nodes/0.BBWrYfJk.js | absent |
| internal/webauth/static/_app/immutable/nodes/0.C0olw6WY.js | c4afec7bde8a1a53579487766b268d828d2ec6fb |
| internal/webauth/static/_app/immutable/nodes/2.B_DMXrOq.js | absent |
| internal/webauth/static/_app/immutable/nodes/2.cOzp2sDR.js | 03ebfdb5d9a35c4417a3a18aa5e83713e3778f51 |
| internal/webauth/static/_app/immutable/nodes/3.CZlYnGb_.js | absent |
| internal/webauth/static/_app/immutable/nodes/3.DGCWOLSK.js | 302e501dfa08b52efb8147b4e53d176e8b8f247f |
| internal/webauth/static/_app/immutable/nodes/4.BH3l-LyY.js | absent |
| internal/webauth/static/_app/immutable/nodes/4.BTVyoMv6.js | 7c981e6317567b39620909a94c2f19ec922e4f94 |
| internal/webauth/static/_app/immutable/nodes/5.CSsLwBrI.js | absent |
| internal/webauth/static/_app/immutable/nodes/5.CaQmCkRy.js | 0bb7ac8f7924d8abdb385e4b88de25ec41fad7c2 |
| internal/webauth/static/_app/immutable/nodes/6.CW7_wWBW.js | absent |
| internal/webauth/static/_app/immutable/nodes/6.bnjAzlcE.js | 62dd118648f7eede5a56fd8fcafe9fff872ea0bd |
| internal/webauth/static/_app/immutable/nodes/7.B30bgwdM.js | absent |
| internal/webauth/static/_app/immutable/nodes/7.BqTMaOgd.js | 4a8d117cf80e93d16c6d26b1ff087637df3a7e73 |
| internal/webauth/static/index.html | 3754b7d2b3fb0750bb0487dceb132482ccba3684 |
| internal/worker/due_test.go | c03c40e9a1e0fd6552b240c0e015974f9f979871 |
| openspec/changes/discovery-research-notes/.openspec.yaml | dbafb7240a14b470fc9bd94158326c3c51531973 |
| openspec/changes/discovery-research-notes/clarify.md | e5fc6c3b16662b6844feb2eb32ae351014f1e735 |
| openspec/changes/discovery-research-notes/design.md | bb05ed5125bac0e34faf9491b6b568e278acd68a |
| openspec/changes/discovery-research-notes/proposal.md | 424523a635c1589d8f5e83654d05726629aca480 |
| openspec/changes/discovery-research-notes/specs/discovery-memory/spec.md | 6ae3d9c5e079c74ce70dca31aab5243b732903a4 |
| openspec/changes/discovery-research-notes/specs/rule-memory/spec.md | 3ce9d20495e5a7f637cfbca9ff514f1c64c6ad8e |
| openspec/changes/discovery-research-notes/tasks.md | sha256:1074e7cb1cd82d121636990054e4bbdd19f7d862dd248f36f92527caecc63cab |
| openspec/review.json | absent |
| proto/engram/v1/engram.proto | 2027a8402b3dce3f4216962e76453c20d2e6e6c2 |
| skill/engram/skills/curating-memory/SKILL.md | 917d7394da9788611fc252c255590a515886c336 |
| skill/engram/skills/discovering/SKILL.md | 6d1b70cdda5765ccd2c1955dce6c55181932bc45 |
| ui/package.json | ff51544da0b893c8d8ebbe9c97f113c11c6866b9 |
| ui/pnpm-lock.yaml | b545d6c1481371c6453404f177b911eb2fb2123c |
| ui/src/lib/gen/engram/v1/engram_pb.ts | 68f44355ec4b5cce1cb4632dfcde69392eef7bae |

## Plan review (2026-12-03)

Verdict approve at head 61521d677a7998c82738f758bad6e9f0631617ba.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
