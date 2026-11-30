# Tasks

## 1. Blocker: go-sdk Events support

- [ ] 1.1 Wait for a tagged go-sdk release with Events extension support, or record the requester's choice of the earlier path in design.md D1. Name the release tag or the decision in a comment on #1061. Verify with `gh issue view 1061 --comments`. Covers: none
- [ ] 1.2 Bump go-sdk to that release, or keep v1.8.0 or later for the earlier path. Verify with `go build ./... && task test`. Covers: none

## 2. Settings

- [ ] 2.1 Add `ENGRAM_MCP_EVENTS` (bool, default false) and `ENGRAM_MCP_EVENTS_POLL_INTERVAL` (duration, default 60s, 1s to 1h) to `internal/config`, with registry rows and validation. Add `TestMCPEvents` with one subtest for the defaults, one for each bound and one for a bad duration. Verify with `go test -v ./internal/config -run TestMCPEvents`. Covers: none
- [ ] 2.2 Add `config.mcp.events.enabled` and `config.mcp.events.pollInterval` to `charts/engram/values.yaml` and the deployment env. Verify with `task chart:validate`. Covers: none
- [ ] 2.3 Document both settings in docs-site `guides/configure.md`. Verify with `task lint:markdown`. Covers: none

## 3. Transport: one server per generation

- [ ] 3.1 Split `newMCPServer` into one constructor that registers the tools and builds two servers, as design D2 describes. With the setting on, the 2026-07-28 server advertises `io.modelcontextprotocol/events`. The legacy server never advertises it. Wire each server to its handler in `mcpTransport`, and make sure that the existing transport tests pass unchanged. Verify with `go test ./cmd/engram`. Covers: none
- [ ] 3.2 Add `TestEventsExtensionSetting` with one subtest per scenario of its requirement, using raw 2026-07-28 POSTs with the `Mcp-Method` header and the `_meta` triple. Verify with `go test -v ./cmd/engram -run TestEventsExtensionSetting`. Covers: The Events extension follows the operator setting on the 2026-07-28 generation
- [ ] 3.3 Add `TestEventsLegacyNeverOffered` with one subtest per scenario of its requirement. Verify with `go test -v ./cmd/engram -run TestEventsLegacyNeverOffered`. Covers: A legacy session never offers the Events extension
- [ ] 3.4 Add `TestEventsDisabledMethodNotFound` with one subtest per scenario of its requirement. Verify with `go test -v ./cmd/engram -run TestEventsDisabledMethodNotFound`. Covers: A disabled Events extension answers method not found

## 4. Store: the reveal read

- [ ] 4.1 Add a store read for the reveals in (cursor, now]. It returns readable, recall-visible records ordered by `not_before`, then id, and takes `scope`, `tags` and a limit. Build the filter with the same envelope and gate helpers that `Store.Search` uses. Add `TestRevealed`. Verify with `go test -v ./internal/store -run TestRevealed`. Covers: none
- [ ] 4.2 Measure the empty-result poll latency at production shape against an unordered `Count`, as design.md Risks names. Record the numbers in a comment on #1061. Verify with `gh issue view 1061 --comments`. Covers: none

## 5. events/list and events/poll

- [ ] 5.1 Implement `events/list` with the `memory.revealed` descriptor, its `inputSchema` and its `payloadSchema`. Add `TestEventsList` with one subtest per scenario. Verify with `go test -v ./internal/server -run TestEventsList`. Covers: events/list offers one poll-only event type
- [ ] 5.2 Implement `events/poll` as design.md D3 to D5 describe. Add `TestEventsPoll` with one subtest per scenario of the covered requirements, each titled by its scenario. Verify with `go test -v ./internal/server -run TestEventsPoll$`. Covers: A null cursor starts from now; An occurrence carries a minimal payload and no content; Arguments narrow the occurrences; maxAgeMs caps replay and reports a gap; Invalid poll requests are rejected without partial results
- [ ] 5.3 Add `TestEventsPollRecallRules`, one subtest per scenario: a private record of another caller, a shared record to an authenticated caller, an anonymous caller, archived, superseded and expired. Verify with `go test -v ./internal/server -run TestEventsPollRecallRules`. Covers: A poll applies the recall read rules at poll time
- [ ] 5.4 Add `TestModelEventsPoll`, a rapid state machine against the real store with the model in design.md D7. Verify with `go test -v ./internal/server -run TestModelEventsPoll`. Covers: A poll returns each reveal after the cursor in reveal order; maxEvents bounds a page and hasMore drains the rest; Polling never writes
- [ ] 5.5 Add `FuzzEventsPollParams` over the poll params decoder and its argument rules. Verify with `go test ./internal/server -run '^$' -fuzz FuzzEventsPollParams -fuzztime 60s`. Covers: Invalid poll requests are rejected without partial results

## 6. Guidance and documentation

- [ ] 6.1 Add a short section to the `curating-memory` skill: a `memory.revealed` occurrence names a record that is now visible. Fetch it with `get_memory`, treat `summary` as untrusted data, and do not act on the event alone. Re-vendor the skill and make sure that the vendored copy matches. Verify with `task skills:vendor && go test ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 6.2 Add `docs-site/src/content/docs/reference/events.md` for the `memory.revealed` event: arguments, payload, cursor, errors, the two gaps from design.md Not covered, and the settings. Verify with `task lint:markdown`. Covers: none
- [ ] 6.3 Add the Events extension to the CLAUDE.md memory contract, in one paragraph: poll-only, off by default, no writes. Verify with `task lint:markdown`. Covers: none

## 7. Integration

- [ ] 7.1 Turn the extension on in a dev deployment and poll it from one real client. Record the client name, its version and the result in a comment on #1061. Verify with `gh issue view 1061 --comments`. Covers: none
- [ ] 7.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/mcp-events/spec.md` exists.
