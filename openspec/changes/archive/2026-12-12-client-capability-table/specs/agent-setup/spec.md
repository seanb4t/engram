# Spec Delta

## ADDED Requirements

### Requirement: Setup rows report client capability levels

Each runtime row of the `engram setup` report SHALL carry the capability levels that the client
capability registry declares for that runtime. The levels SHALL appear in preview and under
`--apply`, in the text and the JSON report, and on a row whose runtime is absent.

#### Scenario: JSON row carries the levels

- **WHEN** `engram setup --url https://engram.example/mcp --output json` runs
- **THEN** each row carries `capabilities`, one string of `<capability>=<level>` pairs joined by `, `, in the registry's capability order

#### Scenario: Claude Code row

- **WHEN** the report shows the `claude-code` row
- **THEN** its `capabilities` value holds `session-primer=supported` and `rule-judge=planned`

#### Scenario: Absent runtime still reports its levels

- **WHEN** `opencode` is not on `PATH` and `engram setup` runs
- **THEN** the `opencode` row reads `not-present` and still carries its `capabilities` value

#### Scenario: Generic row

- **WHEN** `engram setup --runtime generic` runs
- **THEN** the `generic` row carries the levels declared for `generic`

#### Scenario: Text report names the page

- **WHEN** `engram setup` writes the text report
- **THEN** each row shows its capability levels, and the report ends with one line that names the docs-site page `reference/clients`

### Requirement: Capability levels never change a setup outcome

The capability levels SHALL NOT change a row's outcome, the exit code, or any command that setup
runs. A gap SHALL NOT make a row `failed`.

#### Scenario: A gap is not a failure

- **WHEN** `engram setup --apply` converges every present runtime and the `codex` row shows `session-primer=unknown`
- **THEN** the `codex` row reads `already-correct` or `wrote`, and the command exits 0
