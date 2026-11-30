# Design

## Context

See proposal.md for the motivation. The facts that shape the approach:

- `newMCPServer` in `cmd/engram/serve.go` passes an explicit `ServerCapabilities` with only
  `tools`. Its comment explains why engram registers no resources: If resources exist, go-sdk adds
  `resources.listChanged: true`, and a `subscriptions/listen` call for them stays open until
  shutdown. In go-sdk v1.8.0, if `caps.Resources` is nil, `Server.capabilities()` adds a default
  resources capability. An explicit value therefore wins.
- `internal/skills` already embeds the skills. `task skills:vendor` copies `skill/engram/skills/`
  into `internal/skills/data`, `//go:embed all:data` embeds it, and `TestSkillsEmbedMatchesVendored`
  fails on drift. `skills.Inventory()` returns each skill with its files and frontmatter summary.
  `engram setup` uses it to install skills for runtimes without a plugin.
- go-sdk added `extensions/skills` in PR #1238, merged on main on 2026-11-27. It is not in v1.9.0.
  It offers `skills.Add(server, entries, options)` for a static catalog. It registers
  `skills/list` and `skills/get` as custom request handlers. File content is registered separately
  with `Server.AddResource`.
- The server answers each request on one of two generations (`protocolRouter`). Both use the same
  `*mcp.Server`, so anything registered on it is served on both.

## Goals / Non-Goals

**Goals:**

- One source for skill content: `skills/engram/`, through the existing embed.
- Use the go-sdk extension package, not hand-written `skills/list` and `skills/get` handlers.
- If `ENGRAM_MCP_SKILLS` is `false`, keep today's capability set exactly.

**Non-Goals:**

- Watching or reloading skill content at run time. Content changes only with a new binary.
- Per-caller catalogs. The catalog is the same for every authenticated caller.

## Decisions

### D1: Build the catalog from `skills.Inventory()`

The server converts each `internal/skills.Skill` into one go-sdk `skills.Skill` entry and one
`mcp.Resource` per file, at startup. The entry digest is the full SHA-256 of each file's bytes, as
SEP-2640 requires. The existing 12-character `skills.Digest` stays a display aid for `engram setup`
and is not reused.

Each entry's `name` and `description` come from the skill's `SKILL.md` frontmatter.
`internal/skills/frontmatter.go` today extracts and parses only the `name` and `metadata` blocks,
because the `curating-spine` description holds an unquoted colon followed by a space and does not parse as YAML. This
change quotes that description, and the parser gains the `description` block through the same
isolated-block extraction. A test makes sure that each skill's frontmatter `name` equals its
directory name and that each `description` is non-empty. The catalog then builds each URI from
`Skill.Name` with that equality proven.

Alternative: a second `//go:embed` of `skill/engram/skills/` from a package next to it. Rejected,
because it creates a second embed of the same files, and the vendored copy already has a drift test.

Alternative: point go-sdk's filesystem helper (go-sdk PR #1240) at the embed. Rejected for now,
because #1240 is a draft. After it ships, revisit it.

### D2: Gate the work on a tagged go-sdk release

Rule `xvqj44e5mk` prefers the maintained upstream solution. The first task waits for a go-sdk tag
that contains `extensions/skills`, and upgrades to it. A tag can be late. If the rest of the work is ready
first, the fallback is a pinned main pseudo-version. Record that as a decision in this design
before you use it. Hand-written handlers on `AddReceivingCustomRequestHandler` are not a fallback.

### D3: Advertise `resources` explicitly with `listChanged` false

If the flag is on, `newMCPServer` sets `Capabilities.Resources` to `&mcp.ResourceCapabilities{}`.
It also adds the extension with
`Capabilities.AddExtension("io.modelcontextprotocol/skills", map[string]any{})`. This keeps the `mcp-transport` guarantee that a listen call grants nothing and
holds no connection, so `endGETWith` and graceful shutdown need no change.

Alternative: let go-sdk derive the capability from the registered resources. Rejected, because it
advertises `listChanged: true` and opens long-lived listen streams.

### D4: Static resources, not a resource template

Each file is registered with `Server.AddResource` under its exact `skill://<name>/<path>` URI with
`MIMEType` `text/markdown` for a `.md` file. A read of an unregistered URI then gets go-sdk's
resource-not-found error (`-32002`) with no engram code. The set is small (5 files today).

If the flag is off, nothing is registered. go-sdk v1.8.0 still routes `resources/read`, so that
call gets `-32002`. It does not route `skills/list` or `skills/get`, so those calls get
method-not-found (`-32601`). The spec states these two codes, and a test covers each method.

Alternative: one `skill://{name}/{+path}` template with a handler that looks up the embed.
Rejected, because it adds a lookup and an error path that static registration gives for free.

### D5: `ENGRAM_MCP_SKILLS`, default `true`

Add `{Key: "server.mcp_skills", Env: "ENGRAM_MCP_SKILLS", Default: "true"}` to
`internal/config/registry.go`, beside the other `server.mcp_*` keys, with boolean validation in
`validate.go` like `ENGRAM_SUMMARY_ON_WRITE`. Add `memory.mcpSkills: ""` to
`charts/engram/values.yaml`, beside `memory.mcpPath`. Render it in `engram.containerEnv` in
`charts/engram/templates/_helpers.tpl` with the `ne (... | toString) ""` gate that
`memory.ui.enabled` uses, because a `with` block drops a boolean `false`. An empty value omits the
variable, and both `true` and `false` reach the binary. Add a row in `guides/configure.md`. The
default is `true` because the user chose server ownership of skills.

### D6: The plugin drops `skills/`

Remove `skill/engram/skills/` from the plugin package. Move the canonical files to `skills/engram/`
at the repository root, a path that the plugin does not load. `task skills:vendor`,
`.licenserc.yaml` and the drift test follow the move. `skill/engram/` is also the Codex plugin that
`engram setup` installs, so Codex loses the plugin copy too. The user accepted that: Codex gets the
skills from the server where it supports Skills over MCP. `engram setup` keeps its Claude Code
behavior (report plugin delivery, install nothing natively). Its leftover-copy report keeps
working, because it reads `skills.Inventory()`.

Alternative: keep the files under `skill/engram/skills/` and exclude them from the plugin. Rejected,
because Claude Code loads any `skills/` directory in a plugin, and the plugin has no exclude list.

## Test plan

| Requirement | Test kind |
| --- | --- |
| The server declares the skills extension | Scenario test over both generations (`initialize`, `server/discover`) in `cmd/engram` |
| skills/list returns every embedded skill | Scenario test, plus `TestProperty` that every listed digest equals the SHA-256 of the bytes read, plus a frontmatter test of name and description |
| skills/get returns one skill by URI | Scenario test, listed and unknown URI |
| Skill files are readable as resources | Scenario test with `mimeType` `text/markdown`, plus `TestProperty` that every inventory file reads back byte for byte |
| The skills surface follows the bearer gate | Scenario test with OIDC on, no token |
| ENGRAM_MCP_SKILLS turns the skills surface off | Scenario test for `false` over the three methods, config validation of an invalid value, and `helm template` for `true` and `false` |
| The plugin ships no skills | Scenario test over the repository tree (`hooks/` and `commands/` present, no `skills/`) |
| mcp-transport: resources grant no notifications | Scenario test of `subscriptions/listen` for resource-list changes completing at once |

The tests assert engram's own catalog and capabilities. They do not assert go-sdk pagination,
caching hints or validation.

## Risks / Trade-offs

- [If the plugin drops the skills, a Claude Code user whose plan lacks Skills over MCP loses them.
  Team plans need an admin to turn it on. Enterprise support is "coming soon".] →
  The plugin guide names the requirement (Claude Code v2.1.331 or later with Skills over MCP on).
  For such a user, `engram setup` can install the skills natively. That needs a setup flag, which
  this change leaves as a follow-up issue rather than scope.
- [Codex or another runtime that installs native skills through `engram setup` and also supports
  Skills over MCP sees each skill twice.] → Out of scope here. Record it in a follow-up issue once
  that runtime's support is confirmed.
- [go-sdk `extensions/skills` changes its API before the tag.] → D2 gates on the tag, so the code
  is written against a released API.
- [MCP-served skill text is untrusted input to the host.] → engram serves only its own embedded,
  reviewed files. No caller data enters a skill.

## Migration Plan

1. Release the server with `ENGRAM_MCP_SKILLS` defaulting to `true`. Clients that ignore the
   extension see a `resources` capability and nothing else.
2. The plugin release that drops `skills/` ships in the same release, because release-please
   versions the plugin with the binary.
3. Rollback: set `ENGRAM_MCP_SKILLS=false` to restore today's capability set. The plugin rollback is
   a pin to the previous plugin version.

## Open Questions

- A server can be registered through the plugin's `/engram-setup` while the plugin is also
  installed. Does Claude Code then show the engram skills? Test it by hand after the server ships.
  The answer changes only the docs wording.

## Requirement map

| Requirement | Decision |
|---|---|
| The server declares the skills extension | D2, D3 |
| skills/list returns every embedded skill | D1, D2 |
| skills/get returns one skill by URI | D1, D2 |
| Skill files are readable as resources | D1, D4 |
| The skills surface follows the bearer gate | D3 |
| ENGRAM_MCP_SKILLS turns the skills surface off | D5 |
| The plugin ships no skills | D6 |
| The resources capability grants no notifications | D3 |

## Reuse

- The catalog builder follows the embed walk of `internal/skills/inventory.go` and its embed in
  `internal/skills/embed.go`.
- The capability set follows `newMCPServer` in `cmd/engram/serve.go`. The bearer gate is `withAuth`
  in the same file, and the generation routing is `cmd/engram/mcpprotocol.go`.
- The setting follows the `server.mcp_*` keys in `internal/config/registry.go` and the boolean
  check of `ENGRAM_SUMMARY_ON_WRITE` in `internal/config/validate.go`. Its chart value follows
  `memory.mcpPath` in `charts/engram/values.yaml`, and its env rendering follows the
  `memory.ui.enabled` gate in `charts/engram/templates/_helpers.tpl`.
- The frontmatter parse extends `internal/skills/frontmatter.go` and its test
  `internal/skills/frontmatter_test.go`. The quoted description is in
  `skills/engram/curating-spine/SKILL.md` (new).
- The skill move updates `Taskfile.yaml` (`skills:vendor`), `.licenserc.yaml` and
  `internal/skills/drift_test.go`. The canonical files move from `skill/engram/skills` (removed)
  to `skills/engram` (new).
- The docs follow `docs-site/src/content/docs/guides/configure.md`,
  `docs-site/src/content/docs/guides/plugin.md` and
  `docs-site/src/content/docs/reference/tools.md`.

## Invariants

- I1: Every digest in a `skills/list` entry equals the SHA-256 of the bytes that `resources/read`
  returns for the same URI. Enforced: `cmd/engram/serve.go`. Test: `TestPropertySkillDigestsMatchReads`.
- I2: The served skill bytes equal the embedded bytes of `skills.Inventory()` byte for byte.
  Enforced: `internal/skills/inventory.go`. Test: `TestPropertySkillResourcesMatchInventory`.
- I3: No `subscriptions/listen` call holds a connection open, with skills on or off. Enforced:
  `cmd/engram/serve.go`. Test: `TestMCPResourceListenCompletesAtOnce`.
- I4: The catalog is the same for every authenticated caller. Enforced: `cmd/engram/serve.go`.
  Test: `TestMCPSkillsListSameForTwoOwners`.

## Not covered

- A runtime that installs native skills through `engram setup` and also supports Skills over MCP
  can show each skill twice. No such runtime is confirmed yet, so the follow-up issue waits.
- A Claude Code user whose plan lacks Skills over MCP gets no engram skills after the plugin drops
  them. See Risks. The native-install option is a follow-up issue.
- A Codex user whose Codex has no Skills over MCP support gets no engram skills from the Codex
  plugin after this change. The user accepted this. The same follow-up issue covers a native
  install for Codex.
- `resources/directory/read` is not served, because each engram skill is one file today.
