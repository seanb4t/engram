# Tasks

## 1. Dependency

- [ ] 1.1 Wait for a tagged go-sdk release that contains `extensions/skills` (go-sdk PR #1238). Upgrade `go.mod` to it and make sure that `task` passes on the upgrade alone.

## 2. Configuration

- [ ] 2.1 Add `ENGRAM_MCP_SKILLS` (`mcp.skills`, default `true`) to `internal/config/registry.go` with boolean validation in `validate.go`. Make sure that a config test rejects `maybe` with an error that names the key.
- [ ] 2.2 Add `mcp.skills: true` to `charts/engram/values.yaml` and render the env var in the Deployment template. Make sure that `helm template` shows `ENGRAM_MCP_SKILLS` with the default and with an override.
- [ ] 2.3 Add the key to `docs-site` `guides/configure.md`, and make sure that `task lint:markdown` passes.

## 3. Serve the skills

- [ ] 3.1 Build the go-sdk skills catalog and the per-file resources from `skills.Inventory()`, with full SHA-256 digests (design D1). Make sure that a `TestProperty` shows that every listed digest equals the SHA-256 of the bytes that `resources/read` returns.
- [ ] 3.2 If the flag is on, `newMCPServer` sets an explicit `Resources` capability with `listChanged` false (design D3, D4). It also adds the skills extension, registers the resources and calls `skills.Add`. Make sure that scenario tests over `initialize` and `server/discover` show the extension and `resources`. Make sure that the flag `false` shows only `tools`.
- [ ] 3.3 Add scenario tests for `skills/list`: the full catalog, the same for two owners. Add tests for `skills/get` with a listed and an unknown URI. Add tests for `resources/read`: byte equality and a missing file. Add a test for a 401 on `skills/list` without a token. Make sure that all pass.
- [ ] 3.4 Add a scenario test: a 2026-07-28 `subscriptions/listen` for resource-list changes completes at once and grants nothing. Make sure that, with skills on, graceful shutdown still finishes inside `shutdownGrace`.
- [ ] 3.5 Update the `newMCPServer` comment and the CLAUDE.md memory contract. Document the skills surface in docs-site `reference/tools.md` or a new reference page. Make sure that `task lint` passes.

## 4. Move the skills out of the plugin

- [ ] 4.1 Move `skill/engram/skills/` to `skills/engram/`, and update `task skills:vendor`, `.licenserc.yaml` and `TestSkillsEmbedMatchesVendored` (design D6). Make sure that `task skills:vendor` produces no diff and `task license:check` passes.
- [ ] 4.2 Add a scenario test: the plugin tree `skill/engram/` has no `skills/` directory. Make sure that `task test:python` still passes.
- [ ] 4.3 Update `docs-site` `guides/plugin.md` and `guides/agent-setup.md`: the plugin ships hooks and `/engram-setup`, and the skills come from the server (Claude Code v2.1.331 or later with Skills over MCP turned on). Make sure that `task lint:markdown` passes.
- [ ] 4.4 Make sure that the existing `engram setup` tests pass. For Claude Code, setup still reports plugin delivery and a leftover native copy.

## 5. Integration

- [ ] 5.1 Run `task` (lint and test) and make sure that it passes.
- [ ] 5.2 Connect Claude Code with the plugin installed to a local `engram serve`. Make sure that each engram skill appears once and loads from the server.

## Workflow follow-up

- Open an issue for an `engram setup` option that installs the skills natively for a Claude Code user whose plan lacks Skills over MCP.
- Open an issue for duplicate skills in runtimes that get native skills from `engram setup` and also support Skills over MCP, once one is confirmed.
