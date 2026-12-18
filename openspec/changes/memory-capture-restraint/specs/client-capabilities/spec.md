# Spec Delta

## MODIFIED Requirements

### Requirement: Each client declares each capability once

The client capability registry SHALL hold exactly one declaration for each pair of a declared
client and a declared capability. The clients SHALL be `claude-code`, `codex`, `opencode`,
`generic`, `claude-ai` and `chatgpt`. The capabilities SHALL be `mcp-tools`, `session-primer`,
`skills`, `form-elicitation`, `host-hooks`, `rule-judge`, `review-surface`,
`events-consumer` and `observation`.

#### Scenario: Complete table

- **WHEN** a contributor runs the registry validation
- **THEN** it reports 54 declarations, one for each of the 6 clients and each of the 9 capabilities

#### Scenario: Missing pair

- **WHEN** the registry has no declaration for `opencode` and `skills`
- **THEN** the registry validation fails and names `opencode` and `skills`

#### Scenario: Duplicate pair

- **WHEN** the registry has two declarations for `codex` and `session-primer`
- **THEN** the registry validation fails and names `codex` and `session-primer`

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
