# Spec Delta

## ADDED Requirements

### Requirement: Prime takes a client name

`engram prime` SHALL accept `--client <id>` and `ENGRAM_CLIENT`, where `<id>` is a client id of
the client capability registry. `--client` SHALL take precedence over `ENGRAM_CLIENT`. An empty
`ENGRAM_CLIENT` SHALL mean that no client is named. Before any server call, prime SHALL reject a
value that is not a declared client id.

#### Scenario: Flag wins over the environment

- **WHEN** `ENGRAM_CLIENT` is `codex` and `engram prime --client claude-code` runs
- **THEN** the primer is written for `claude-code`

#### Scenario: Unknown client in the flag

- **WHEN** `engram prime --client cursor` runs
- **THEN** the command exits 2 with `field=client hint=enum` and makes no server call
- **AND** stderr names `--client` and lists the declared client ids, and stdout is empty

#### Scenario: Unknown client in the environment

- **WHEN** `ENGRAM_CLIENT` is `Claude` and `engram prime` runs without `--client`
- **THEN** the command exits 2 with `field=client hint=enum` and its stderr names `ENGRAM_CLIENT`

#### Scenario: Explicitly empty flag

- **WHEN** `ENGRAM_CLIENT` is `codex` and `engram prime --client ""` runs
- **THEN** the command exits 2 with `field=client hint=enum`, makes no server call, and its stderr names `--client`

#### Scenario: Blank variable

- **WHEN** `ENGRAM_CLIENT` is a single space and `engram prime` runs without `--client`
- **THEN** the command exits 2 with `field=client hint=enum` and its stderr names `ENGRAM_CLIENT`

#### Scenario: Empty variable

- **WHEN** `ENGRAM_CLIENT` is set to an empty string and `engram prime` runs without `--client`
- **THEN** prime treats the run as a run with no client name

### Requirement: The primer states rule enforcement

WHEN the primer writes a Rules section, it SHALL write one enforcement line under the heading.
The exception is a named client with `rule-judge` at `supported`. The line SHALL say
that this client does not enforce the rules at tool time and that the agent must follow them
itself. With no client named, the line SHALL say that the client is not known to enforce rules.

#### Scenario: Claude Code today

- **WHEN** `engram prime --client claude-code` runs in a repository that has two rules
- **THEN** the line under the Rules heading says that `claude-code` does not enforce these rules at tool time

#### Scenario: No client named

- **WHEN** `engram prime` runs without a client name in a repository that has rules
- **THEN** the line under the Rules heading says that this client is not known to enforce rules

#### Scenario: No rules

- **WHEN** no rule scope that prime reads holds a rule, `rule:user` included
- **THEN** the primer has no Rules section and no enforcement line

#### Scenario: Client that enforces rules

- **WHEN** a later release declares `rule-judge` as `supported` for the named client
- **THEN** the primer writes the Rules section with no enforcement line

#### Scenario: JSON primer

- **WHEN** `engram prime --client claude-code --output json` runs in a repository that has rules
- **THEN** the document holds `client` with the value `claude-code`, and `rule_enforcement` with the declared `rule-judge` level and the same line as the text primer

#### Scenario: JSON primer with no client named

- **WHEN** `engram prime --output json` runs without a client name in a repository that has rules
- **THEN** `client` is an empty string, and `rule_enforcement` holds the level `unknown` and the line of the text primer

#### Scenario: JSON primer with no rules

- **WHEN** `engram prime --output json` runs and the primer lists no rule, or runs outside a repository
- **THEN** `rule_enforcement` is `null`, and `client` holds the named client or an empty string

### Requirement: The session-start hook names its client

The session-start hook SHALL run `engram prime` with `ENGRAM_CLIENT` set to `claude-code` in the
environment of that one process. Its fallback text SHALL carry the same enforcement line that
prime writes for `claude-code`, directly before its rules instruction.

#### Scenario: Primer path

- **WHEN** the hook runs `engram prime` in a git repository
- **THEN** the prime process sees `ENGRAM_CLIENT=claude-code`, and the injected primer carries the enforcement line

#### Scenario: Older binary

- **WHEN** the `engram` binary on `PATH` predates `ENGRAM_CLIENT`
- **THEN** prime ignores the variable, exits 0, and the hook injects its primer as before

#### Scenario: Fallback path

- **WHEN** the `engram` binary is missing and the repository has a rule scope
- **THEN** the fallback text carries the enforcement line for `claude-code` before its `list_rules` instruction
