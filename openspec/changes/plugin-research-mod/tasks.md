# Tasks

Run each new Go test with `-v`. A test that covers a scenario has the scenario
title as the name of its subtest.

## 1. The list of sites

- [ ] 1.1 Add the method `Hosts` to `egress.Allowlist` in `internal/egress/target.go`, with `TestPropertyAllowlistHosts` for design.md I4. Verify with `go test -v ./internal/egress -run TestPropertyAllowlistHosts`. Covers: none
- [ ] 1.2 Add `ListFetchHosts` to `proto/engram/v1/engram.proto` as design.md D9 describes, run `task proto:gen`, and add `deps.fetchHosts` in `internal/server/fetch.go` and the handler in `internal/server/connectapi.go`. Keep the RPC out of the CSRF list of `internal/server/connectcsrf.go`, and add it to the reads in its test. Add `TestListFetchHosts` in `internal/server/connectfetch_test.go` with the three Connect scenarios. Verify with `task proto:lint && go test -v ./internal/server -run 'TestListFetchHosts|CSRF'`. Covers: A caller can read the list of sites that the server fetches
- [ ] 1.3 Add `engram fetch-hosts` in `cmd/engram/client_fetch_hosts.go` with `TestFetchHosts`, its catalog entry (read only, idempotent, not open world) and its place in `parityClientVerbs`. With the fetch off, text output says so on stderr, and JSON output prints `enabled` and an empty `hosts`. Verify with `go test -v ./cmd/engram -run 'TestFetchHosts|TestCatalog'`. Covers: A caller can read the list of sites that the server fetches
- [ ] 1.4 Describe the command in the CLI guide, and state in the configuration guide who can read the list. Verify by a read of `docs-site/src/content/docs/guides/cli.md`: a reader learns what `engram fetch-hosts` prints with the fetch on and off. Verify by a read of `docs-site/src/content/docs/guides/configure.md`: an operator learns that each caller with a login can read the allowlist. Covers: none

## 2. The length of the page text

- [ ] 2.1 Add `text_chars` to `FetchedSource` in the proto, to `fetchedSource` in `internal/server/fetch.go`, to the Connect mapping and to `renderFetch` in `cmd/engram/client_fetch.go`, as design.md D10 describes. Add `TestFetchSourceTextChars` with the four scenarios, and assert the field on the MCP, Connect and CLI lanes. Verify with `task proto:gen && go test -v ./internal/server ./cmd/engram -run 'TestFetch'`. Covers: A fetch reports the length of the page text
- [ ] 2.2 Add `RecordFetchChars` and its two counters in `internal/telemetry/metrics.go`, and call it for a fetch with an answer. Add `TestRecordFetchChars` in `internal/telemetry/metrics_test.go` and `TestFetchCharsCounted` in `internal/server/fetch_test.go` for both scenarios. Verify with `go test -v ./internal/telemetry ./internal/server -run 'FetchChars'`. Covers: The server counts the characters that a fetch read and returned
- [ ] 2.3 Add the field to the tool reference and the two counters to the configuration guide. Verify by a read of `docs-site/src/content/docs/reference/tools.md`: a reader learns what `text_chars` counts, and which fetch leaves it out. Verify by a read of `docs-site/src/content/docs/guides/configure.md`: an operator learns the names of the two counters and what their ratio means. Covers: none

## 3. The mod: notes and reminders

- [ ] 3.1 Create `tools/plugin-mod/` with its pinned packages and lockfile, the task `test:mod`, its entry in `task test`, the CI job `plugin-mod` and the weekly Renovate rule of design.md D15. Move the prototype and its tests into `skill/engram/hooks/research/` with SPDX headers, and name the module in `hooks.json`. Add `skill/engram/.claude-plugin/types/` to `.gitignore`. Change `skill/engram/hooks/tests/test_plugin_config.py` to expect the module and the one session hook. Verify with `task test:mod && task test:python && task license:check`. Covers: none
- [ ] 3.2 Rework `publicUrl` as design.md D5 describes, and add the property test of design.md I1. Record that the property fails on a version that keeps the login. Add a test for each scenario of the requirement. Verify with `task test:mod`. Covers: A private address stays in the session
- [ ] 3.3 Apply design.md D3, D4, D6 and D7 to page reads: the order, the scope, the exact citation, the newest note, the mark in the same step as the check, the conditions on the call, and `engram get` after a pick. Add a test for each scenario of the four requirements. Verify with `task test:mod`. Covers: A fresh note answers a page read; A repeated call reads the live page; Only a read of one page as text is changed; A note that answers a read counts as used
- [ ] 3.4 Apply design.md D6 to searches: the scope in the lookup and the limit of three notes. Add a test for each scenario. Verify with `task test:mod`. Covers: A search also names matching notes
- [ ] 3.5 Apply design.md D8 to the reminder: the expiry instant, no reminder after an error page, and one reminder at the end of a subagent. The test sets the clock for the instant. Add a test for each scenario, with the stand-in of design.md I3 that fails on any other command. Verify with `task test:mod`. Covers: A page with no note brings one reminder; The plugin itself stores no record
- [ ] 3.6 Test the failure paths with a command that is missing, one that exits with an error, and one that never answers. The test moves its own clock past the limit and does not wait in real time. Verify with `task test:mod`. Covers: A failure of engram never stops research

## 4. The mod: hint, settings and savings

- [ ] 4.1 Add the hint of design.md D3 with the list of sites of design.md D9. Add a test for each scenario of both requirements, and one for a list that fails first and then answers. Verify with `task test:mod`. Covers: A full-page read of a listed site names the fetch of the server; The hint stops after an agent asked for a full page
- [ ] 4.2 Add the three settings of design.md D12 to `skill/engram/.claude-plugin/plugin.json`, with a test for each scenario. Run `claude plugin validate` of Claude Code 2.1.286 on the plugin, and write the result into the pull request body. Verify with `task test:mod`. Covers: The user controls the feature
- [ ] 4.3 Add `savings.ts` as design.md D11 describes, with the property test of design.md I2. Record that the property fails on a version that keeps the credit after a live read. Connect it to the hooks, and add a test for each scenario of the two requirements on the estimate. Verify with `task test:mod`. Covers: The estimate counts only a page that nobody loaded; The estimate subtracts what the plugin added
- [ ] 4.4 Add the command `/engram-savings` with a test for each scenario, one for a write that loses the version race one time, and one that removes a day older than 31 days. Verify with `task test:mod`. Covers: A command shows the estimate of the saved tokens
- [ ] 4.5 Describe the mod in the plugin guide: what it does to a page read and to a search, the three settings, the command, what leaves the computer and where it goes, the needed version of Claude Code, and that the numbers are an estimate. Correct the two statements that the session hook is the only hook and that the plugin sends no reminder. Verify by a read of `docs-site/src/content/docs/guides/plugin.md`: a reader learns each of these, and how to turn the mod off. Covers: none

## 5. The capability and the guidance

- [ ] 5.1 Add the capability `research-notes` and its six declarations as design.md D13 describes, change `TestValidateClients` to 60 declarations, and run `task surfaces:gen`. Correct each expected `capabilities` string in the tests of the commands. Verify with `task surfaces:gen && go test -v ./internal/surfaces -run TestValidateClients && go test ./cmd/engram`. Covers: Each client declares each capability once
- [ ] 5.2 Read `modules` in `internal/setupgen/clients_conformance_test.go` and compare it with the cell. Cover the three scenarios with drawn declarations, as the existing cases do. Verify with `go test -v ./internal/setupgen -run TestClientCapabilityConformance`. Covers: The research-notes declaration agrees with the mod
- [ ] 5.3 Change the two skills as design.md D14 describes. `discovering` also triggers on web research, and it says when to save a note, with which expiry and with no question. Then vendor the skills. Verify with `task skills:vendor && go test ./internal/skills`. Verify by a read of `skill/engram/skills/discovering/SKILL.md`: an agent learns when to save a research note and what the exception does not cover. Verify by a read of `skill/engram/skills/curating-memory/SKILL.md`: an agent learns that the exception exists and that it proposes every other fact first. Covers: none
- [ ] 5.4 State the exception in the text of `skill/engram/hooks/session-start-memory-recall`, in `CLAUDE.md` and in `openspec/config.yaml`. Verify with `task test:python && openspec validate --all`. Verify by a read of `CLAUDE.md`: a reader learns which notes an agent saves with no question, and what the mod does. Verify by a read of `openspec/config.yaml`: the design intent names the one exception. Covers: none
- [ ] 5.5 Add the release to the upgrade guide. Verify by a read of `docs-site/src/content/docs/guides/upgrade.md`: a user learns that the mod is on by default, what it changes, how to turn it off, which names are new, and that the hint needs the new server and the new `engram` binary. Covers: none

## 6. Integration

- [ ] 6.1 Run the combined plugin in a real session with `--plugin-dir` against a server of this branch with the fetch on. Read a listed page, repeat the call, read a page with no note, store the note, read that page in a second session, and run `/engram-savings`. Compare the report with the lengths in the transcripts, and write both into the pull request body. Verify with `task test:mod`. Covers: none
- [ ] 6.2 Open a GitHub issue with the label `kind:followup` for a second count of the research tokens two weeks after the release. It holds the baseline of proposal.md, and it asks for the number of notes, their access counts, and a choice between a sweep of unused notes and a paired trial. Name it in the pull request body. Verify with `gh issue list --search "research tokens in:title" --state open`. Covers: none
- [ ] 6.3 Run the full gates, and add a release note for the names that proposal.md lists under Compatibility. Verify with `task`. Covers: none

## Post-merge

- [ ] 7.1 After the release reaches the server, read the list of sites from it. Verify with `engram fetch-hosts --output json | jq -e '.enabled and (.hosts | length > 0)'`. Covers: A caller can read the list of sites that the server fetches
- [ ] 7.2 After the release reaches the server, make one fetch and read the length. Verify with `engram fetch https://pkg.go.dev/net/http --question "What is the default client timeout?" --output json | jq -e '.source.text_chars > 0'`. Covers: A fetch reports the length of the page text

## Workflow follow-up

- Run the implementation review before the pull request.
- Archive the change in its own pull request after the merge.
- Remove the prototype mod from the session folder of the owner after the plugin update, so that no page gets two reminders.
