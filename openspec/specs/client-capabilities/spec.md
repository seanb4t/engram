# client-capabilities Specification

## Purpose

Declares the level of each engram capability in each client that reaches engram. Each difference
between clients is then documented, tested against our own adapters, and tracked to the upstream
change that can close it.

## Requirements

### Requirement: Each client declares each capability once

The client capability registry SHALL hold exactly one declaration for each pair of a declared
client and a declared capability. The clients SHALL be `claude-code`, `codex`, `opencode`,
`generic`, `claude-ai` and `chatgpt`. The capabilities SHALL be `mcp-tools`, `session-primer`,
`skills`, `form-elicitation`, `host-hooks`, `rule-judge`, `review-surface`,
`events-consumer`, `observation` and `research-notes`.

#### Scenario: Complete table

- **WHEN** a contributor runs the registry validation
- **THEN** it reports 60 declarations, one for each of the 6 clients and each of the 10 capabilities

#### Scenario: Missing pair

- **WHEN** the registry has no declaration for `opencode` and `skills`
- **THEN** the registry validation fails and names `opencode` and `skills`

#### Scenario: Duplicate pair

- **WHEN** the registry has two declarations for `codex` and `session-primer`
- **THEN** the registry validation fails and names `codex` and `session-primer`

### Requirement: A declaration has exactly one level

Each declaration SHALL have exactly one level from `supported`, `partial`, `none`, `unknown` and
`planned`. `supported`, `partial` and `unknown` SHALL name the adapter that engram ships.
`supported` and `partial` SHALL also name its evidence.
`none` SHALL state that engram ships no adapter. `planned` SHALL name the issue of the planned
work.

#### Scenario: Level outside the set

- **WHEN** a declaration has the level `beta`
- **THEN** the registry validation fails and names the client, the capability and the level `beta`

#### Scenario: Supported without evidence

- **WHEN** a declaration is `supported` and names no evidence path
- **THEN** the registry validation fails and names the client and the capability

#### Scenario: Supported without an adapter

- **WHEN** a declaration is `supported` or `partial` and names no adapter
- **THEN** the registry validation fails and names the client and the capability

#### Scenario: Unknown without an adapter

- **WHEN** a declaration is `unknown` and names no adapter
- **THEN** the registry validation fails and names the client and the capability

#### Scenario: None with an adapter

- **WHEN** a declaration is `none` and names an adapter
- **THEN** the registry validation fails and names the client and the capability

#### Scenario: Planned without an issue

- **WHEN** the `claude-code` and `rule-judge` declaration is `planned` and names no issue
- **THEN** the registry validation fails and names `claude-code` and `rule-judge`

### Requirement: An unknown cell names its verification

IF the repository holds no evidence for a third-party client feature, THEN the declaration SHALL
be `unknown` and SHALL name the steps that verify it. The registry SHALL NOT
declare a third-party feature as `supported` on the strength of a guess.

#### Scenario: Unknown without steps

- **WHEN** the `codex` and `session-primer` declaration is `unknown` and names no verification steps
- **THEN** the registry validation fails and names `codex` and `session-primer`

#### Scenario: Unknown cell on the page

- **WHEN** a reader opens the client capability page
- **THEN** each `unknown` cell shows its verification steps beside it

### Requirement: Each gap names its tracking issue

Each declaration at `partial`, `none`, `unknown` or `planned` SHALL name a GitHub issue in this
repository. For `partial`, `none` and `unknown` the issue SHALL name the upstream change, or the
verification, that can change the level. Several declarations can share one issue.

#### Scenario: Gap without an issue

- **WHEN** the `chatgpt` and `skills` declaration is `none` and names no issue
- **THEN** the registry validation fails and names `chatgpt` and `skills`

#### Scenario: Supported cell carries no issue

- **WHEN** the `claude-code` and `mcp-tools` declaration is `supported`
- **THEN** the registry validation accepts it without an issue

### Requirement: Client ids are stable

Each client id SHALL be lowercase kebab-case and unique. The id of each `engram setup` target
SHALL equal that target's `--runtime` name. A client id SHALL NOT change once a release ships it,
because the observation lane will count corrections by this id.

#### Scenario: Setup runtime without a client

- **WHEN** `engram setup` registers a runtime whose name no client declaration uses
- **THEN** the conformance test fails and names that runtime

#### Scenario: Shipped client id renamed

- **WHEN** a contributor renames the client id `chatgpt`
- **THEN** the registry tests fail and name `chatgpt`

#### Scenario: Duplicate client id

- **WHEN** two clients have the id `codex`
- **THEN** the registry validation fails and names `codex`

#### Scenario: Client id with a capital letter

- **WHEN** a client declaration has the id `ChatGPT`
- **THEN** the registry validation fails and names `ChatGPT`

### Requirement: The reference page renders the registry

`task surfaces:gen` SHALL write the registry into the anchored region of the docs-site page
`reference/clients.md`. The region SHALL hold a table with one row for each capability and one column
for each client. It SHALL also hold a gap list. Each gap shows its level, its verification
steps and its issue. A page that differs from
the registry SHALL fail the CI surfaces gate.

#### Scenario: Regenerated page

- **WHEN** a contributor changes a declaration and runs `task surfaces:gen`
- **THEN** the region in `reference/clients.md` shows the new level and nothing outside the region changes

#### Scenario: Stale page

- **WHEN** a pull request changes a declaration without running `task surfaces:gen`
- **THEN** the CI surfaces job fails and says to run `task surfaces:gen`

### Requirement: Declarations agree with our own adapters

For each `engram setup` target, the conformance test SHALL compare the declarations of `mcp-tools`,
`session-primer`, `skills` and `host-hooks` with the adapter that engram ships. A
`supported` or `partial` cell SHALL have that adapter. A `none` cell SHALL have none. For every
declaration that names an evidence path, the test SHALL make sure that the path exists in the
repository. The test SHALL NOT start, call or assert the behavior of a third-party client.

#### Scenario: Declared hook without the hook

- **WHEN** `claude-code` and `session-primer` are `supported` and the plugin `hooks.json` declares no SessionStart hook
- **THEN** the conformance test fails and names `claude-code` and `session-primer`

#### Scenario: Supported hook cell without a plugin

- **WHEN** `opencode` and `session-primer` are `supported`, and setup installs no plugin into opencode
- **THEN** the conformance test fails and names `opencode` and `session-primer`

#### Scenario: Evidence path does not exist

- **WHEN** the `claude-ai` and `mcp-tools` declaration names an evidence path that is missing or outside the repository
- **THEN** the conformance test fails and names `claude-ai`, `mcp-tools` and the path

#### Scenario: Shipped adapter declared as none

- **WHEN** `engram setup` installs the plugin tree with its hooks into Codex and `codex` and `session-primer` are `none`
- **THEN** the conformance test fails, because engram ships an adapter there, and the level must be `unknown` or better

#### Scenario: Skills delivery agrees with setup

- **WHEN** `opencode` and `skills` are `supported` and the opencode setup plan carries no native skills target
- **THEN** the conformance test fails and names `opencode` and `skills`

### Requirement: No client is declared to enforce rules until a judge ships

WHILE no rule judge is released for a client, the `rule-judge` declaration of that client SHALL
NOT be `supported` or `partial`.

#### Scenario: Rule judge today

- **WHEN** a reader opens the client capability page before #1085 ships
- **THEN** no client shows `supported` or `partial` in the `rule-judge` row

#### Scenario: Rule judge declared too early

- **WHEN** the `claude-code` and `rule-judge` declaration is `supported` or `partial`
- **THEN** the registry validation fails and names `claude-code` and `rule-judge`

### Requirement: The research-notes declaration agrees with the mod

The conformance test SHALL compare the `research-notes` cell of `claude-code` with the mod that the
plugin `hooks.json` names. A `supported` or `partial` cell SHALL have the mod, and a `none` cell SHALL
have none. IF they differ, THEN the test SHALL fail and SHALL name the client and the capability.

#### Scenario: The mod and the declaration agree

- **WHEN** the plugin `hooks.json` names the mod and the cell is `supported`
- **THEN** the conformance test passes

#### Scenario: Declared research notes without the mod

- **WHEN** the cell is `supported` and the plugin `hooks.json` names no mod
- **THEN** the conformance test fails and names `claude-code` and `research-notes`

#### Scenario: The mod declared as none

- **WHEN** the plugin `hooks.json` names the mod and the cell is `none`
- **THEN** the conformance test fails and names `claude-code` and `research-notes`
