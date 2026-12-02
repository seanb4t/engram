# Spec Delta

## ADDED Requirements

### Requirement: A page is fetched with a question

`engram fetch <url>` SHALL call `FetchSource` with the URL and the required `--question`. It
SHALL render the answer, the `origin` and `notice` lines, the source facts and the receipt. WHILE
the server answers `enabled=false`, the verb SHALL write one line to stderr that the fetch is off
and SHALL exit 0. A failure class SHALL render on stdout and SHALL exit 0, because the call itself
succeeded.

#### Scenario: A fetch with an answer

- **WHEN** `engram fetch https://pkg.go.dev/net/http --question "default client timeout"` runs
  against a server with the fetch on
- **THEN** stdout carries the answer, `origin: external`, the notice, the status, the content
  hash and the receipt, and the command exits 0

#### Scenario: A server with the fetch off

- **WHEN** `engram fetch https://pkg.go.dev/ --question q` runs against a server with the fetch off
- **THEN** stderr carries one line that the fetch is off, stdout is empty, and the command exits 0

#### Scenario: No question

- **WHEN** `engram fetch https://pkg.go.dev/` runs with no `--question`
- **THEN** the command writes a usage error naming `--question` to stderr and exits with code 2
  without sending a request

#### Scenario: A host that is not on the allowlist

- **WHEN** the server rejects the URL with `field=url hint=enum`
- **THEN** stderr carries `field=url hint=enum` and the command exits with code 2

#### Scenario: JSON output

- **WHEN** `engram fetch <url> --question q --output json` runs
- **THEN** stdout carries one JSON document with the fields of the `FetchSource` response

## MODIFIED Requirements

### Requirement: Every new verb is catalogued with its blast radius

`engram catalog` SHALL list each verb in this capability with a blast radius that holds for
every invocation. The five read verbs and `fetch` SHALL be read-only. No write verb SHALL be
read-only, and that includes `supersede` under `--validate-only`. `archive`, `restore`,
`set-visibility`, `update` and `fetch` SHALL be idempotent. `delete` and `update` SHALL be
destructive, each with the row of its MCP tool, so each previews by default. Only `fetch` SHALL
be open-world.

#### Scenario: Read verb row

- **WHEN** an agent reads the `related` entry
- **THEN** it has `read_only: true`, `destructive: false`, `idempotent: true`, `open_world: false`

#### Scenario: Delete row

- **WHEN** an agent reads the `delete` entry
- **THEN** it has `read_only: false`, `destructive: true`, `open_world: false`, and lists the `apply` flag

#### Scenario: Fetch row

- **WHEN** an agent reads the `fetch` entry
- **THEN** it has `read_only: true`, `destructive: false`, `idempotent: true`, `open_world: true`
