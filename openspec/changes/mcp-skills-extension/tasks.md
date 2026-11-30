# Tasks

## 1. Dependency

- [ ] 1.1 Wait for a tagged go-sdk release that contains `extensions/skills` (go-sdk PR #1238). Upgrade `go.mod` to it. Verify with `task`. Covers: none

## 2. Configuration

- [ ] 2.1 Add `ENGRAM_MCP_SKILLS` (`mcp.skills`, default `true`) to `internal/config/registry.go` with boolean validation in `validate.go`. Add a config test that rejects `maybe` with an error that names the key. Verify with `go test ./internal/config/...`. Covers: ENGRAM_MCP_SKILLS turns the skills surface off
- [ ] 2.2 Add `mcp.skills: true` to `charts/engram/values.yaml` and render the env var in `charts/engram/templates/memory-mcp.yaml`. Verify with `task chart:validate`. Covers: none
- [ ] 2.3 Add the key to `docs-site` `guides/configure.md`. Verify with `task lint:markdown`. Covers: none

## 3. Serve the skills

- [ ] 3.1 Build the go-sdk skills catalog and the per-file resources from `skills.Inventory()`, with full SHA-256 digests (design D1). Add `TestPropertySkillDigestsMatchReads` and `TestPropertySkillResourcesMatchInventory`. Verify with `go test ./cmd/engram/ -run 'TestPropertySkill'`. Covers: skills/list returns every embedded skill; Skill files are readable as resources
- [ ] 3.2 If the flag is on, `newMCPServer` sets an explicit `Resources` capability with `listChanged` false (design D3, D4). It also adds the skills extension, registers the resources and calls `skills.Add`. Add scenario tests over `initialize` and `server/discover` for the flag on and off. Verify with `go test ./cmd/engram/ -run 'TestMCPSkillsCapabilities'`. Covers: The server declares the skills extension; ENGRAM_MCP_SKILLS turns the skills surface off
- [ ] 3.3 Add scenario tests for `skills/list`: the full catalog, the same for two owners. Add tests for `skills/get` with a listed and an unknown URI. Add tests for `resources/read`: byte equality and a missing file. Add a test for a 401 on `skills/list` without a token. Verify with `go test ./cmd/engram/ -run 'TestMCPSkills'`. Covers: skills/list returns every embedded skill; skills/get returns one skill by URI; Skill files are readable as resources; The skills surface follows the bearer gate
- [ ] 3.4 Add `TestMCPResourceListenCompletesAtOnce`: a 2026-07-28 `subscriptions/listen` for resource-list changes completes at once and grants nothing. With skills on, graceful shutdown still finishes inside `shutdownGrace`. Verify with `go test ./cmd/engram/ -run 'TestMCPResourceListenCompletesAtOnce|TestServeAllShutdownDeadline'`. Covers: The resources capability grants no notifications
- [ ] 3.5 Update the `newMCPServer` comment and the CLAUDE.md memory contract. Document the skills surface in docs-site `reference/tools.md` or a new reference page. Verify with `task lint`. Covers: none

## 4. Move the skills out of the plugin

- [ ] 4.1 Move `skill/engram/skills/` to `skills/engram/`, and update `task skills:vendor`, `.licenserc.yaml` and `TestSkillsEmbedMatchesVendored` (design D6). Verify with `task skills:vendor && git diff --exit-code internal/skills/data && task license:check`. Covers: none
- [ ] 4.2 Add `TestPluginShipsNoSkills`: the plugin tree `skill/engram/` has no `skills/` directory. Verify with `go test ./internal/skills/ -run TestPluginShipsNoSkills && task test:python`. Covers: The plugin ships no skills
- [ ] 4.3 Update `docs-site` `guides/plugin.md` and `guides/agent-setup.md`: the plugin ships hooks and `/engram-setup`, and the skills come from the server (Claude Code v2.1.331 or later with Skills over MCP turned on). Verify with `task lint:markdown`. Covers: none
- [ ] 4.4 Make sure that the existing `engram setup` tests pass. For Claude Code, setup still reports plugin delivery and a leftover native copy. Verify with `go test ./cmd/engram/ -run TestSetup`. Covers: none

## 5. Integration

- [ ] 5.1 Run lint and the full test suite. Verify with `task`. Covers: none
- [ ] 5.2 Connect Claude Code with the plugin installed to a local `engram serve`. Each engram skill appears once and loads from the server. Verify with `claude mcp get engram`. Covers: none

## Workflow follow-up

- Open an issue for an `engram setup` option that installs the skills natively for a Claude Code user whose plan lacks Skills over MCP.
- Open an issue for duplicate skills in runtimes that get native skills from `engram setup` and also support Skills over MCP, once one is confirmed.
