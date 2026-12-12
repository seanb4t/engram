# Design

## Context

See proposal.md for the motivation. The requirements are in the four delta specs under `specs/`.

The facts below were read on `main` at `cc018428` (2026-12-11).

- `internal/surfaces/rules.go` declares each conditional interface rule once, in a package-level
  literal, and `ValidateRules` verifies it. `internal/surfaces/toolclass.go` does the same for the
  blast-radius table (`Operations`, `ValidateOperations`).
- `internal/surfaces/anchor.go` reads and writes anchored regions (`ReadRegion`, `WriteRegion`).
  It knows two comment flavors: HTML comments and `//` line comments.
- `internal/surfacesgen/main.go` is the one generator that `task surfaces:gen` runs. Its `run`
  writes each rule region, the `tool-blast-radius` table into
  `docs-site/src/content/docs/reference/tools.md`, and the setup command table through
  `internal/setupgen/setupgen.go`.
- `.github/workflows/ci.yaml` runs `go run ./internal/surfacesgen` and fails on any diff under
  `proto/`, `docs-site/`, `skill/`, `gen/`, `ui/src/lib/gen/` and `cmd/engram/testdata/`.
- `internal/surfaces/conformance_test.go` compares each rule with the prose and proto surfaces.
- `internal/setup/runtime.go` lists the setup runtimes in `Runtimes`: `ClaudeCode`, `Codex`,
  `OpenCode` and `Generic`. `Generic` is opt-in only. `internal/setup` is a stdlib-only leaf
  (`internal/setup/leafpurity_test.go`, `TestSetupPackageIsStdlibOnlyLeaf`).
- `internal/setup/plugin.go` defines `PluginRuntime`. Only `claude-code` and `codex` implement it.
  Both install `engram@engram` from the marketplace in `.claude-plugin/marketplace.json`, whose
  source is `./skill/engram`. That tree holds `hooks/hooks.json`.
- `skill/engram/.codex-plugin/plugin.json` carries no `hooks` key, and
  `internal/setupgen/manifest_test.go` asserts this. No file in the repository shows whether Codex
  runs the hooks of the installed tree. The archived change `2026-10-18-cli-prime` put session
  hooks for Codex and opencode out of scope.
- `internal/setup/opencode.go` copies the skills natively (`SkillFormatNative`).
  `internal/setup/codex.go` uses `SkillFormatAgentsMD` beside the plugin.
  `internal/setup/generic.go` prints a config and has `SkillFormatNone`.
- `skill/engram/hooks/hooks.json` declares a `SessionStart` hook,
  `session-start-memory-recall`, and a `PostToolUse` hook, `posttooluse-memory-capture-nudge`.
  The SessionStart hook runs `engram prime --timeout` (`_run_prime`). Its `PRIMER_GUIDANCE` and
  its fallback text tell the agent to treat rules as MUST-follow.
- `cmd/engram/prime.go` renders the primer (`renderPrimeText`). The Rules section starts with
  `## Rules`. It holds the repository, project and `rule:user` rules, so it can appear in a
  repository that has no rule of its own. `internal/config/registry.go` has the rows `prime.scope` (`ENGRAM_SCOPE`,
  `--scope`) and `prime.project` (`ENGRAM_PROJECT`).
- `cmd/engram/setup.go` builds one `setupRuntimeRow` per runtime in `setupRuntimeRowFromResult`.
  Every row field is a flat string, by an explicit rule in the type comment.
- `internal/server/consent.go` gates four tools on form elicitation (`supportsFormElicitation`).
  The archived change `2026-11-30-mcp-elicitation-consent` lists a live verification from Claude Code
  after release. Issue #1060 has no comment that records its result.
- `cmd/engram/serve.go` (`newMCPServer`) sets no server `instructions`.
- `docs-site/src/content/docs/guides/deploy.md` names claude.ai and the ChatGPT connector as
  hosted connectors that sign in with OAuth and can list and call the tools.
- `.claude-plugin/marketplace.json` publishes the plugin tree. claude.ai accepted `seanb4t/engram`
  as a plugin marketplace on 2026-10-20, and the engram skills then loaded in chat. Plugin hooks
  do not load in chat. The user adds the marketplace by hand. Only the engram record `mv7snqfd30`
  states this today, so task 3.5 writes it into the deploy guide.
- `internal/setup/opencode.go` authors `opencode mcp add` without `--global`. Issue #884 reports
  that opencode 2.x then writes the configuration of the current project.
- `internal/server/flagctx.go` reads the name that an MCP client sends and uses it, in lower case,
  as the `client` value of a feature flag rule. The client chooses that name. It is not a client
  id of this registry, and Codex for example sends another name.
- `internal/server/tools.go` registers `list_rules` with a fixed description.

## Goals / Non-Goals

**Goals:**

- One literal table that every surface reads: the docs page, the setup report, the primer, the
  hook fallback, the skill and the `list_rules` description.
- A level that is never better than the evidence in the repository.
- A gate that fails on any difference between our own adapters and our declarations.

**Non-Goals:**

- A runtime probe of a client. The server reads the MCP client name for feature flags only. It
  does not map that name to a client id of this registry, and this change adds no such map.
- A per-client count of corrections. The observation lane, #1084, owns the counting.
- New hooks, plugins or adapters for any client.
- A capability row for a feature that does not depend on the client. The user scope tier, the
  research notes, `fetch_source`, the worker jobs and the source revalidation merged after the
  first plan. Each one runs in the server and reaches a client through `mcp-tools`, `skills` or
  `session-primer`, so the list of ten capabilities stays.

## Decisions

### D1: The registry is a literal in internal/surfaces

`internal/surfaces/clients.go` (new) declares `Clients()`, `Capabilities()` and the declarations
as one package-level literal, with `ValidateClients()`. It follows `internal/surfaces/rules.go`
and `internal/surfaces/toolclass.go`. `cmd/engram`, `internal/server` and
`internal/surfacesgen` already import `internal/surfaces`, so each surface reads the same values.

Alternatives considered:

- A YAML or JSON data file. Rejected: it adds a parser and a load error path, and the compiler no
  longer verifies the field names.
- A table in `internal/setup`. Rejected: setup is a stdlib-only leaf that knows only its four
  runtimes. The hosted clients do not belong there, and `internal/server` must not import setup.
- An `engram catalog` section. Rejected: the catalog describes the command tree of the binary,
  not the clients (`openspec/specs/cli-catalog`).

### D2: The declaration shape

Each declaration has these fields:

| Field | Meaning |
|---|---|
| `Client` | A client id from `Clients()` |
| `Capability` | A capability id from `Capabilities()` |
| `Level` | `supported`, `partial`, `none`, `unknown` or `planned` |
| `Adapter` | What engram ships for this cell, or empty for `none` and `planned` |
| `Evidence` | A repository path that shows the adapter or the statement |
| `Verify` | The steps that verify an `unknown` cell |
| `Issue` | The GitHub issue number of a gap or of planned work |

`ValidateClients()` verifies the rules of the `client-capabilities` spec:

- one declaration per pair, a level from the set, ASCII text and kebab-case ids
- an adapter and an evidence path for `supported` and `partial`, and no adapter for `none` and
  `planned`
- an adapter and verification steps for `unknown`
- unique client ids, and a name for each client that fits in a table cell
- an issue for every level except `supported`

It also verifies the rule-judge requirement: no `rule-judge` cell at `supported` or `partial`.
When #1085 ships, that change removes that rule together with the requirement.

`ValidateClients()` wraps an unexported form that takes a table, as `ValidateRules` wraps
`validateRuleSet`. The tests of the package give that form a changed copy.

`none` means that engram ships nothing that the client can load.
`partial` means that engram ships an adapter, but the client gets only part of the capability or
needs a manual step. Adding the hosted connector is not such a step, because that is how these
clients reach any MCP server. `planned` means that engram has an open issue for the adapter and ships
none yet.

### D3: The first table

The levels below are what the evidence proves today. "P-codex", "P-elicit" and "P-hosted" are
the three parked issues that task 1.1 filed (D8): #1228, #1229 and #1230.

| Capability | claude-code | codex | opencode | generic | claude-ai | chatgpt |
|---|---|---|---|---|---|---|
| `mcp-tools` | supported | supported | partial #884 | partial #656 | supported | supported |
| `session-primer` | supported | unknown P-codex | none #732 | none #656 | none P-hosted | none P-hosted |
| `capture-nudge` | supported | unknown P-codex | none #732 | none #656 | none P-hosted | none P-hosted |
| `skills` | supported | supported | supported | partial #656 | partial #1059 | none #1059 |
| `form-elicitation` | unknown P-elicit | unknown P-elicit | unknown P-elicit | unknown P-elicit | unknown P-elicit | unknown P-elicit |
| `host-hooks` | supported | unknown P-codex | none #732 | none #656 | none P-hosted | none P-hosted |
| `rule-judge` | planned #1085 | none P-codex | none #732 | none #656 | none P-hosted | none P-hosted |
| `review-surface` | planned #1090 | planned #1083 | planned #1083 | planned #1083 | planned #1083 | planned #1083 |
| `events-consumer` | planned #1061 | planned #1061 | planned #1061 | planned #1061 | planned #1061 | planned #1061 |
| `observation` | planned #1084 | none P-codex | none #732 | none #656 | none P-hosted | none P-hosted |

The evidence of each cell:

- `mcp-tools`: the registration of each runtime in `internal/setup/claudecode.go`,
  `internal/setup/codex.go` and `internal/setup/opencode.go`. `opencode` is `partial` until #884
  proves that the registration is not limited to one project. `generic` only prints a config
  (`internal/setup/generic.go`). For the hosted clients, the statement in
  `docs-site/src/content/docs/guides/deploy.md`.
- `session-primer`, `capture-nudge` and `host-hooks`: `skill/engram/hooks/hooks.json`. Codex
  installs the same tree, so engram ships an adapter there, but nothing proves that Codex runs
  it. The Codex steps: run `engram setup --apply` with Codex present, start a Codex session in a
  git repository, and look for the `# engram session primer` heading in the session context.
- `skills`: the plugin lane in `internal/setup/plugin.go` for `claude-code` and `codex`, the
  native copy in `internal/setup/opencode.go`, and for `generic` the `skills_content` field that
  `cmd/engram/setup.go` writes into the JSON report. `claude-ai` is `partial`: the user adds the
  plugin marketplace by hand, as `docs-site/src/content/docs/guides/deploy.md` states after task 3.5. #1059 removes
  that step. `chatgpt` gets no skills until #1059 ships.
- `form-elicitation`: engram ships the server gate in `internal/server/consent.go` for every MCP
  client. The level of each client is the client's own declaration, which the repository does not
  record. The steps for each client: store a test record, call `archive_memory` on it from the
  client, and verify that a form appears and that a decline leaves the record unarchived.
- `rule-judge`, `review-surface`, `events-consumer` and `observation`: the issues that plan them.
  A client without a hook lane gets `none` for the hook-time features, with the issue of its
  lane.

### D4: The generator renders three regions

`internal/surfacesgen/main.go` gains two writers, after the `tool-blast-radius` writer:

- Region `client-capabilities` in `docs-site/src/content/docs/reference/clients.md` (new): the
  table of D3 with one column per client, then the gap list. Each gap row shows the client,
  the capability, the level, the verification steps and a link to the issue. The page text above
  the region states the five levels and says that a per-client correction count arrives with
  #1084. It also says that a client id is not the name that a feature flag rule matches.
- Region `rule-enforcement` in `docs-site/src/content/docs/reference/tools.md` (under
  `list_rules`) and in `skill/engram/skills/curating-memory/SKILL.md` (in its Rules section): the
  sentence from `surfaces.RuleEnforcementSentence()`.

The existing CI step compares the regenerated tree, so a stale page fails CI with "run 'task
surfaces:gen'". The vendored skill copy follows through `task skills:vendor`.

Alternative considered: a separate generator for the page. Rejected: `internal/surfacesgen` says
that one generator follows every interface change, and the CI gate already runs it.

### D5: The setup report gets one flat field

`setupRuntimeRow` in `cmd/engram/setup.go` gains `Capabilities string`
(`json:"capabilities,omitempty"`). `setupRuntimeRowFromResult` fills it from the registry by the
row's runtime name, as `<capability>=<level>` pairs joined by `, `. The text report adds one
closing line that names the reference page. The value never enters the outcome, the exit code or
the actions.

The field is a flat string, after the type rule that no row field is a struct, a map or a slice.
Alternative considered: a nested object per capability. Rejected: it breaks that rule, and the
reference page already carries the detail.

The composition lives in `cmd/engram`, not in `internal/setup`, so the setup leaf stays
stdlib-only.

### D6: Prime takes the client from a client-side key

`internal/config/registry.go` gains the row `prime.client` with `ENGRAM_CLIENT` and `--client`.
`PrimeConfig` gains `Client`. Before any server call, `cmd/engram/prime.go` looks up the value
with `surfaces.ClientByID`. It rejects an unknown id with exit 2 and `field=client hint=enum`. The
message names the flag or the variable, as `ValidatePrimeScope` does. A blank value that is not
empty is an unknown id. An explicit `--client ""` is rejected too, as `--scope ""` is. Default:
empty, which means no client. Helm: none. The key is client-side, as `ENGRAM_SCOPE` and
`ENGRAM_PROJECT` are, and the chart sets neither.

If `surfaces.RuleEnforcementLine(client)` is not empty, `renderPrimeText` writes it under
`## Rules`. The JSON primer gains `client` and `rule_enforcement` (`level`, `line`). `client` is
always present, and is an empty string when no client is named. `rule_enforcement` is `null` when
the primer lists no rule, which includes a run outside a repository. With no client named, its
level is `unknown`.

The hook sets `ENGRAM_CLIENT=claude-code` in the environment of the prime process. It does not
pass `--client`. An older binary rejects an unknown flag and the hook then falls back, but it
ignores an unknown variable and still writes its primer.

Alternatives considered:

- Detect the client from the parent process or the environment. Rejected: it guesses, and a guess
  is what this change removes.
- Put the line in the MCP server `instructions`. Rejected for this change: the server sends no
  instructions today. It knows only the name that the client chose, not a client id of this
  registry. The `list_rules` description already reaches every MCP client.

### D7: The enforcement text comes from two functions

`surfaces.RuleEnforcementLine(clientID string) string` returns the per-client line, or an empty
string for a client whose `rule-judge` is `supported`. An empty id gives the "not known to
enforce" line. `surfaces.RuleEnforcementSentence() string` names each client whose `rule-judge` is
`supported`, or says that no client enforces rules at tool time. `internal/server/tools.go`
appends the sentence to the `list_rules` description.

Both functions wrap an unexported form that takes a table, so the property test can draw one. The
two prime renderers take the client id, the level and the line as values. A test in `cmd/engram`
can then render the case of a client that enforces rules, which the real table does not hold.

### D8: Each gap names a parked issue

Task 1.1 files three parked issues and records their numbers in the registry:

- P-codex: verify whether Codex runs the hooks of the installed engram plugin. It names the
  verification of D3 and the Codex plugin manifest that carries no `hooks` key.
- P-elicit: verify form elicitation in each client, with the steps of D3, one task line per client.
- P-hosted: the hosted connectors have no session-start step and no hook lane that engram can
  feed. It names the upstream change that can reopen the gap: a session-start step or a hook API
  in the hosted client.

The existing issues #656, #732, #884 and #1059 cover the other gaps. Each new issue gets the label
`kind:followup`, the status Parked and a priority, as `contributing/tracking.md` requires.

Task 1.1 shows the three issues to the owner and files them only after the owner agrees.

Alternative considered: one issue per cell. Rejected: 36 gap cells without planned work share
seven causes.

### D9: The conformance test reads our adapters only

`internal/setupgen/clients_conformance_test.go` (new) holds `TestClientCapabilityConformance`.
`internal/setupgen` already imports `internal/setup` and `internal/surfaces` and has `repoRoot`.
It verifies:

- The setup client ids equal `setup.Names()`.
- For each setup client, engram ships a hook adapter when the runtime implements `PluginRuntime`
  and `skill/engram/hooks/hooks.json` declares the event. The events are `SessionStart` for
  `session-primer`, `PostToolUse` for `capture-nudge` and any event for `host-hooks`. `supported`
  and `partial` need the adapter, and `none` needs its absence. So the Codex cells must be
  `unknown` or better, and no `opencode` or `generic` hook cell can be `supported`.
- For each setup client, `skills` at `supported` needs `PluginRuntime` or a `Plan.Skills.Format`
  other than `SkillFormatNone`. A runtime with neither is `partial`, because setup still reports
  the skill content. `none` is not allowed.
- The `mcp-tools` level is `supported` or `partial` for each runtime whose plan authors a
  registration action. It is `partial` for `generic`, whose plan authors none.
- Each `Evidence` path exists and stays inside the repository. This is the only check of the
  hosted clients, of `form-elicitation` and of the planned capabilities.
- The hook file contains `surfaces.RuleEnforcementLine("claude-code")` verbatim.

The comparison is a helper that takes the declaration table and the observed adapters: the hook
events, the plugin runtimes, and the skills format and registration action of each runtime. A
subtest changes either one.

The test starts no client and calls no network. It never asserts what a third-party client does.

Alternative considered: anchor the hook fallback line as a generated region. Rejected: the anchor
scanner knows HTML and `//` comments only. A `#` flavor for one Python file is not worth a change
to the shared scanner. A containment test is enough.

### D10: Test kinds

- `TestValidateClients` (scenario test) in `internal/surfaces/clients_test.go` (new): one subtest
  per scenario of the registry rules, on a copy of the table that each subtest changes.
- `TestPropertyRuleEnforcementLine` (rapid property) in the same file. It draws any table and
  any client id. The line is empty only for a client whose `rule-judge` is `supported`. The
  sentence names exactly the `supported` clients.
- `TestRenderClientCapabilities` (scenario test) in `internal/surfacesgen/main_test.go`.
- `TestClientCapabilityConformance` (scenario test), D9.
- `TestSetupCapabilities` (scenario test) in `cmd/engram/setup_capabilities_test.go` (new).
- `TestPrimeClient` and `TestPrimeRuleEnforcement` (scenario tests) in `cmd/engram/prime_test.go`.
- The hook tests in `skill/engram/hooks/tests/test_session_start_memory_recall.py` (pytest).
- `TestListRulesDescription` (scenario test) in `internal/server/tools_test.go`.

No stateful invariant needs a model. The registry is static data.

## Risks / Trade-offs

- [A client ships a feature, and the table goes stale.] → Each gap has a parked issue, and the
  owner reads the parked issues at the end of each phase. The table never claims more than the
  evidence, so a stale cell understates and never overstates.
- [The hosted-client rows rest on a docs statement, not a test.] → The evidence names the page.
  The tools level of a hosted client changes only with new evidence.
- [The hook and an older binary.] → The hook passes the client in an environment variable, so an
  older binary still writes its primer. It writes no enforcement line, which matches the text
  before this change.
- [The sibling `mcp-skills-extension` can move the skill files to `skills/engram/` first.] → In
  that case the `rule-enforcement` target in `internal/surfacesgen/main.go` uses the new path. The
  generator fails on a missing anchor, so the miss cannot pass silently.

## Requirement map

| Requirement | Decision |
|---|---|
| Each client declares each capability once | D1, D2 |
| A declaration has exactly one level | D2 |
| An unknown cell names its verification | D2, D3 |
| Each gap names its tracking issue | D2, D8 |
| Client ids are stable | D1, D9 |
| The reference page renders the registry | D4 |
| Declarations agree with our own adapters | D9 |
| No client is declared to enforce rules until a judge ships | D2, D3 |
| Setup rows report client capability levels | D5 |
| Capability levels never change a setup outcome | D5 |
| list_rules states where rules are enforced | D4, D7 |
| Prime takes a client name | D6 |
| The primer states rule enforcement | D6, D7 |
| The session-start hook names its client | D6, D9 |

## Reuse

- The registry `internal/surfaces/clients.go` (new) follows `internal/surfaces/rules.go` and
  `internal/surfaces/toolclass.go`. Its test `internal/surfaces/clients_test.go` (new) follows
  `internal/surfaces/rules_test.go`.
- The page region follows the `tool-blast-radius` writer in `internal/surfacesgen/main.go` and
  uses `internal/surfaces/anchor.go`. The page is `docs-site/src/content/docs/reference/clients.md`
  (new), beside `docs-site/src/content/docs/reference/tools.md`.
- The conformance test `internal/setupgen/clients_conformance_test.go` (new) follows
  `internal/setupgen/manifest_test.go` and `internal/surfaces/conformance_test.go`.
- The setup field follows the flat-string rows of `cmd/engram/setup.go`. Its test
  `cmd/engram/setup_capabilities_test.go` (new) follows `cmd/engram/setup_callbackport_test.go`.
- The prime key follows `internal/config/registry.go` (`prime.scope`) and
  `internal/config/client_validate.go` (`ValidatePrimeScope`). The rendering stays in
  `cmd/engram/prime.go`.
- The hook change stays in `skill/engram/hooks/session-start-memory-recall`, with tests in
  `skill/engram/hooks/tests/test_session_start_memory_recall.py`.
- The description change stays in `internal/server/tools.go`.
- The parked issues follow `docs-site/src/content/docs/contributing/tracking.md`.

## Invariants

- I1: Each pair of a declared client and a declared capability has exactly one declaration. Enforced: `internal/surfaces/clients.go`. Test: `TestValidateClients`.
- I2: For each setup client, and for `mcp-tools`, `skills` and the three hook capabilities, a `none` cell has no adapter that engram ships, and a `supported` or `partial` cell has one. Enforced: `internal/setupgen/clients_conformance_test.go`. Test: `TestClientCapabilityConformance`.
- I3: The enforcement line is empty only for a client whose `rule-judge` is `supported`. Enforced: `internal/surfaces/clients.go`. Test: `TestPropertyRuleEnforcementLine`.
- I4: The capability levels never change a setup row's outcome or the exit code. Enforced: `cmd/engram/setup.go`. Test: `TestSetupCapabilities`.
- I5: Every generated region equals what the registry renders. Enforced: `.github/workflows/ci.yaml`. Test: none: the CI surfaces job is the gate, and a test of that gate is a test of a test.
- I6: No `rule-judge` cell is `supported` or `partial`. Enforced: `internal/surfaces/clients.go`. Test: `TestValidateClients`.
- I7: A client id is unique, and no shipped id is renamed or removed. Enforced: `internal/surfaces/clients.go` for a
  unique id, `internal/surfaces/clients_test.go` for a shipped id. Test: `TestValidateClients`.

## Not covered

- A hosted client is never detected. Setup has no row for `claude-ai` or `chatgpt`, so only the
  reference page shows their levels.
- Cursor and every other manual client share the `generic` row. #656 adds a Cursor runtime, and
  that change adds its own client id.
- A client that changes behavior between releases. The table records one level per client, not
  per client version. The parked issue is where a version difference gets recorded.
- A third-party client whose real behavior differs from a `supported` cell that rests on a docs
  statement. Only the hosted `mcp-tools` cells rest on such a statement. The `partial` cell of
  `claude-ai` and `skills` rests on one too.
- A Claude Code whose plugin CLI does not work. Setup gives it the native skills and no hooks, but
  its row still shows the declared levels of the client. The `plugin_state` field shows what this
  machine received.
- A map from the MCP client name to a client id. The `openfeature-flags` design (D8) expected one
  in `internal/server/flagctx.go` when this change lands. It changes which feature flag rules
  match, so it is a separate change.
- A Codex session that runs the hook. The hook names `claude-code`, because nothing proves that
  Codex runs it. The line stays true while no client enforces rules. P-codex carries the question
  of how the hook names Codex, and #1085 must answer it before a `rule-judge` cell changes.
- A session whose `engram` binary predates `ENGRAM_CLIENT` shows no enforcement line in the
  primer path.
- A server or a binary that is newer than the plugin. The enforcement statement comes from the
  registry, not from a running judge. #1085 must make sure that no surface claims enforcement where
  no judge runs.

## Migration Plan

No data migration and no stored payload change. Deploy as usual. Roll back by reverting: the setup
JSON loses its additive key, and prime stops reading `ENGRAM_CLIENT`.

## Open Questions

- The four open questions of the 2026-12-01 direction (pushiness levels, discovery names, delivery
  state, the storage of proposals) do not touch this change.
