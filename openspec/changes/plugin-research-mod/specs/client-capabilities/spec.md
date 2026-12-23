# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
