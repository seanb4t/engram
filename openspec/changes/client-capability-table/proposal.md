# Proposal

## Why

engram reaches agents through several clients, and the clients do not get the same features.
Claude Code gets a session primer and a capture nudge from the plugin hooks. Codex and opencode
get the tools and the skills, but engram has not proved that any hook runs there. claude.ai and
the ChatGPT connector get the tools only. No file states these differences. If a difference
changes, no test finds the change. The primer and the skill tell the agent to treat each rule as MUST-follow,
but no client enforces a rule at tool time. So a user can believe that a rule is enforced where
nothing enforces it.

The owner decided on 2026-12-01 that parity between clients can wait, on the condition that each
difference is documented and watched. This change makes the differences a declared, tested and
reported fact. This change comes from #1087.

## What Changes

- A client capability registry in `internal/surfaces`. It holds one declaration for each pair of
  a client and a capability. A declaration has a level: `supported`, `partial`, `none`, `unknown`
  or `planned`. It also names the adapter that engram ships, the evidence and the issue that
  tracks a gap. An `unknown` cell also names how to verify it.
- The clients are the four `engram setup` targets (`claude-code`, `codex`, `opencode`, `generic`)
  and the two hosted connectors that the deploy guide names (`claude-ai`, `chatgpt`).
- Six capabilities exist today: MCP tools, the session primer, the capture nudge, skills
  delivery, form elicitation for consent, and host hooks.
- Four capabilities are planned: the rule judge, the in-session review surface, the events
  consumer, and observation recording.
- `task surfaces:gen` renders the registry into a new reference page,
  `docs-site/src/content/docs/reference/clients.md`. The existing CI diff gate keeps the page in
  sync.
- `engram setup` reports the capability levels of each runtime row, in text and in JSON.
- Each entry point that shows the rules says whether the client enforces them. `engram prime`
  prints one line for a client that does not enforce rules. The session-start hook names its
  client to prime, and its fallback text carries the same line. The `curating-memory` skill and
  the `list_rules` tool description name the clients that enforce rules. Today that is no client.
- A conformance test compares our declarations with our own adapters: the setup runtimes, the
  plugin hooks, the skill delivery and the rendered lines. It asserts nothing about the behavior
  of a third-party client.
- Each gap that an upstream change can close has a GitHub issue that names that change. The
  registry links the issue. Three issues are new, and the owner sees them before they are filed.
- Each client id is stable, so that the observation lane (#1084) can count corrections per client
  later.

Out of scope:

- Parity work: a new hook, a new plugin, or a new adapter for any client. #656 (Cursor) and #732
  (opencode plugin) keep that work.
- The per-client count of corrections. It needs the observation lane, #1084. This change only
  gives the stable client ids that the count will use.
- The rule judge (#1085), the Claude Code mod (#1090), the poll events (#1061) and the review queue
  (#1083). This change declares them as `planned` cells and changes none of them.
- A live probe of a third-party client. An `unknown` cell stays `unknown` until a person runs its
  verification and records the result.
- Detection of a hosted client by the server. The server does not report the client to setup.
- A map from the MCP client name, which feature flag rules match, to a client id.

## Capabilities

### New Capabilities

- `client-capabilities`: the declared capability level of each client, the rules that the
  declarations obey, the reference page that the declarations render, and the parked issue that
  each gap carries.

### Modified Capabilities

- `agent-setup`: each runtime row of the setup report carries the capability levels of its
  client.
- `session-primer`: the primer and the session-start hook state, for the named client, that rules
  are not enforced at tool time.
- `rule-memory`: the `list_rules` tool description names the clients that enforce rules.

## Impact

- MCP tool schemas: affected in text only. The `list_rules` description gains one generated
  sentence. No input schema changes.
- Connect proto: deliberately unchanged. `ListRules` keeps its shape and its comments.
- CLI: affected. `engram setup` rows gain a `capabilities` field. `engram prime` reads a new
  client name and prints the enforcement line. `engram rules` and `engram catalog` are
  deliberately unchanged.
- Console (`ui/`): deliberately unchanged.
- Helm chart: deliberately unchanged. The new setting is client-side only.
- docs-site: affected. A new reference page `reference/clients.md`, a link from the agent-setup
  guide and the plugin guide, and the new setting in the CLI guide. The deploy guide states how
  claude.ai gets the skills.
- engram skill: affected. `curating-memory` gains one generated line in its Rules section. The
  session-start hook names its client and adds the line to its fallback text.
- CLAUDE.md memory contract: affected. One sentence states that rules are guidance that no client
  enforces at tool time, and links the reference page.
- Wire contract (compatibility decision): the setup JSON report gains the `capabilities` key on
  each row, and the prime JSON document gains `client` and `rule_enforcement`. Both are additive.
  A new client-side key, `ENGRAM_CLIENT`, with the `--client` flag on `engram prime`. No error
  hint code is new. No stored payload key changes, so no migration.
- Dependencies: none new.
- Siblings: no sibling change must land first. If `mcp-skills-extension` lands first and moves
  the skill files, the skill anchor moves with them.
