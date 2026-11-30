# Proposal

## Why

Issue #1059. Some clients connect to engram without the Claude Code plugin, for example claude.ai,
the ChatGPT connector and Codex. They get the tools but none of the curation skills
(`curating-memory`, `curating-spine`, `discovering`, `promoting-memory`, `migrating-from-beads`).
The Skills over MCP extension (SEP-2640, `io.modelcontextprotocol/skills`) is Final. Claude and
Claude Code started a public beta of it on 2026-11-24. With it, the server can ship its own guidance, and the
guidance always matches the tools of the binary that serves it.

## What Changes

- The MCP server serves the embedded engram skills through the Skills over MCP extension. It
  answers `skills/list` and `skills/get`, and serves each skill file as a `skill://<name>/<path>`
  resource through `resources/read`.
- The server advertises the `resources` capability with `listChanged` false and the
  `io.modelcontextprotocol/skills` extension, on both protocol generations.
- A new configuration key, `ENGRAM_MCP_SKILLS` (default `true`), turns the skills surface on or off.
  When it is `false`, the server advertises and serves exactly what it does today.
- **BREAKING** for plugin users: the plugin tree `skill/engram/` stops shipping `skills/`. It keeps
  the `SessionStart` and `PostToolUse` hooks and the `/engram-setup` command. Claude Code then loads
  the skills from the server. The same tree is the Codex plugin that `engram setup` installs, so
  Codex users also lose the plugin copy of the skills, and get them from the server where Codex
  supports Skills over MCP. SEP-2640 forbids host-side execution from MCP-served content, so the
  hooks cannot move.
- The skill files move to `skills/engram/` at the repository root, the single source. The existing
  vendored embed (`internal/skills/data`) feeds both `engram setup` and the server.
- `internal/skills` parses each skill's frontmatter `name` and `description`. The `curating-spine`
  description is quoted so that it parses as YAML.

Out of scope:

- `resources/directory/read` (`directoryRead`). Each engram skill is one `SKILL.md` file.
- Skills generated per caller, such as a skill built from a caller's `rule:*` records.
- Any change to the native skill installs of `engram setup` for opencode and the other runtimes
  without a plugin. The Codex plugin change above is the only setup-visible change.
- The Events, Elicitation, Tasks and File Uploads extensions (see #1060 and #1061).

## Capabilities

### New Capabilities

- `mcp-skills`: how the MCP server publishes the engram skills through the Skills over MCP
  extension: discovery, retrieval, resource reads, the on and off switch, and the plugin's role.

### Modified Capabilities

- `mcp-transport`: a new requirement covers the `resources` capability that the skills surface
  adds. Like the tools capability, it grants no list-change subscription.

## Impact

- MCP tool schemas: deliberately unchanged. No tool is added or changed.
- MCP capabilities: changed. `resources` and the skills extension are new advertisements. This is a
  wire-contract addition, and clients that ignore extensions see only a `resources` capability.
- Connect proto (`EngramService`): deliberately unchanged.
- CLI: deliberately unchanged. `engram setup` keeps its skill installs for runtimes without a
  plugin. Its Claude Code row keeps reporting delivery through the plugin.
- Console (`ui/`): deliberately unchanged.
- Helm chart: changed. The chart exposes `ENGRAM_MCP_SKILLS` like other `ENGRAM_` keys.
- Configuration: new key `ENGRAM_MCP_SKILLS`. Adding a key is a compatibility decision. The default
  `true` turns the surface on at upgrade.
- docs-site: changed. `guides/configure.md` gains the key, `guides/plugin.md` and
  `guides/agent-setup.md` explain where the skills now come from.
- engram skill and plugin: changed. The plugin drops `skills/`, for Claude Code and for Codex. The
  skill text is unchanged, except the quoting of the `curating-spine` frontmatter `description`.
- Dependencies: go-sdk `extensions/skills`, merged on go-sdk main in PR #1238 and not in v1.9.0.
  The work waits for a tagged go-sdk release that contains it.
- Stored payload keys and error hint codes: unchanged.
