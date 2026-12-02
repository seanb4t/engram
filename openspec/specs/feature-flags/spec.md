# feature-flags Specification

## Purpose

Defines the feature flags of the engram server roles. It covers the declaration of a flag and
the targeting through configuration or a flag service. It also covers the result of a failed
evaluation and the telemetry of each evaluation.

## Requirements

### Requirement: Each flag declares its owner and its end

Each declared flag SHALL name its key, its type, its variants and its default variant. It SHALL
also name the GitHub issue that owns it and the condition that removes it. The default variant SHALL be one of its
variants. IF a declaration lacks one of these, THEN the repository quality gate (`task`) SHALL
fail and name the flag key.

#### Scenario: A flag without a removal condition

- **GIVEN** a flag declaration with no removal condition
- **WHEN** `task` runs
- **THEN** it fails, and its output names the flag key and the missing removal condition

#### Scenario: A default variant that is not a variant

- **GIVEN** a flag declaration whose default variant is not in its variants
- **WHEN** `task` runs
- **THEN** it fails, and its output names the flag key and the default variant

### Requirement: The flags reference lists every declared flag

The docs-site page `reference/flags.md` SHALL list every declared flag with its key, type,
variants, default variant, owning issue and removal condition. IF the page and the declarations
differ, THEN `task` SHALL fail.

#### Scenario: A new flag without a docs row

- **GIVEN** a flag declaration that `reference/flags.md` does not list
- **WHEN** `task` runs
- **THEN** it fails and names the flag key

#### Scenario: A row with no declaration

- **GIVEN** a row of `reference/flags.md` whose key no declaration holds
- **WHEN** `task` runs
- **THEN** it fails and names the key of the row

#### Scenario: A row with another default

- **GIVEN** a row whose default variant differs from the default of its declaration
- **WHEN** `task` runs
- **THEN** it fails and names the flag key and the column

### Requirement: An unconfigured flag resolves to its default variant

WHEN no provider configuration names a flag, an evaluation of that flag SHALL return its
declared default variant, for every caller.

#### Scenario: Empty configuration

- **GIVEN** `ENGRAM_FLAGS` is empty and `ENGRAM_FLAGS_PROVIDER` is unset
- **WHEN** a flagged behavior runs for any caller
- **THEN** it behaves as the default variant of its flag

### Requirement: The configuration provider is the default

WHEN `ENGRAM_FLAGS_PROVIDER` is unset or `config`, the server SHALL evaluate each flag from
`ENGRAM_FLAGS` and call no flag service. A change of `ENGRAM_FLAGS` SHALL take effect at the next
start of the process.

#### Scenario: A kill switch through configuration

- **GIVEN** a declared flag `example.behavior` with variants `on` and `off` and default `on`
- **AND** `ENGRAM_FLAGS` sets the default variant of `example.behavior` to `off`
- **WHEN** the server starts and a flagged behavior runs
- **THEN** it behaves as `off` for every caller, and the server made no network call for the flag

### Requirement: A configuration rule targets owner, client and scope

A rule in `ENGRAM_FLAGS` SHALL hold one or more of an owner list, a client list and a scope list.
IF each list of a rule contains the caller's value, THEN the rule SHALL match the caller. The first
matching rule of a flag SHALL decide its variant. IF no rule matches, THEN the flag's configured
default variant SHALL apply.

#### Scenario: An owner rule

- **GIVEN** `example.behavior` has default `off` and one rule with the owner list `a@example.com` and the variant `on`
- **WHEN** the flagged behavior runs for owner `a@example.com` and for owner `b@example.com`
- **THEN** it behaves as `on` for the first owner and as `off` for the second

#### Scenario: Two lists in one rule

- **GIVEN** a rule with the client list `codex` and the scope list `repo:github.com/x/y`, and the variant `on`
- **WHEN** a `codex` caller runs the flagged behavior in scope `repo:github.com/x/y`, and again in another scope
- **THEN** it behaves as `on` in the first scope and as the default variant in the other scope

#### Scenario: No rule matches

- **GIVEN** `example.behavior` is declared with default `on`
- **AND** `ENGRAM_FLAGS` sets its default to `off` and holds one rule with the owner list `a@example.com` and the variant `on`
- **WHEN** owner `b@example.com` runs the flagged behavior
- **THEN** it behaves as `off`, the configured default

#### Scenario: The first matching rule wins

- **GIVEN** a first rule with the client list `codex` and variant `off`, and a second rule with the owner list `a@example.com` and variant `on`
- **WHEN** owner `a@example.com` runs the flagged behavior through `codex`
- **THEN** it behaves as `off`

### Requirement: A percentage split is stable per owner

A rule SHALL be able to split matching callers into variants by percentage weights that sum to 100. The
variant of a caller SHALL depend only on the flag key, the owner and the weights. The same owner
SHALL get the same variant on every evaluation and after every restart.

#### Scenario: Same owner, same variant

- **GIVEN** `example.behavior` has one rule with no list restriction other than a client list `claude-code`, split `on` 50 and `off` 50
- **WHEN** owner `a@example.com` runs the flagged behavior 100 times across two server starts
- **THEN** every run behaves as the same variant

#### Scenario: The split follows the weights

- **GIVEN** a split of `on` 10 and `off` 90
- **WHEN** 10,000 distinct owners run the flagged behavior
- **THEN** between 8 and 12 percent of them get `on`

### Requirement: The evaluation context names the owner, the client and the scope

Each evaluation SHALL carry the caller's owner value as the targeting key, a client value and a
scope value. On the MCP lane, the client value SHALL be the lowercased MCP client name. On the
Connect cookie lane, it SHALL be `console`. On the Connect bearer lane, it SHALL be `cli`. For
work that no request started, it SHALL be `server`. The scope value SHALL be the scope that the request names, else empty.

#### Scenario: Client value per lane

- **GIVEN** a rule with the client list `console` and variant `on`, and default `off`
- **WHEN** the flagged behavior runs from the console, from the `engram` CLI and from an MCP client that names itself `Claude-Code`
- **THEN** it behaves as `on` from the console and as `off` from the CLI and the MCP client

#### Scenario: An MCP client without a name

- **WHEN** an MCP request carries no client name
- **THEN** the client value is `unknown`

#### Scenario: An anonymous caller

- **GIVEN** authentication is disabled, so the owner value is empty
- **AND** a rule with the owner list `a@example.com` and variant `on`
- **WHEN** the anonymous caller runs the flagged behavior
- **THEN** the rule does not match, and every anonymous evaluation gets the same variant from a split

#### Scenario: A request that names no scope

- **GIVEN** a rule with only a scope list
- **WHEN** a request that names no scope runs the flagged behavior
- **THEN** the rule does not match

### Requirement: Invalid flag configuration stops the start

IF `ENGRAM_FLAGS` is not valid, THEN `engram serve` SHALL exit 2 before it listens. Its stderr
SHALL name `ENGRAM_FLAGS` and the flag key at fault. The scenarios below name
each invalid form. An empty string, only white space and `{}` each count as an
empty `ENGRAM_FLAGS`.

#### Scenario: Not JSON

- **WHEN** `engram serve` starts with `ENGRAM_FLAGS` equal to `on`
- **THEN** it exits 2 and its stderr names `ENGRAM_FLAGS`

#### Scenario: Trailing data after the object

- **WHEN** `ENGRAM_FLAGS` is `{"example.behavior":{"default":"off"}} on`
- **THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS`

#### Scenario: An unknown rule field

- **WHEN** a rule of `example.behavior` holds the field `owner` in place of `owners`
- **THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS` and `example.behavior`

#### Scenario: An undeclared flag

- **WHEN** `engram serve` starts with `ENGRAM_FLAGS` naming the key `consent.skip`, which no declaration holds
- **THEN** it exits 2 and its stderr names `ENGRAM_FLAGS` and `consent.skip`

#### Scenario: An undeclared variant

- **WHEN** `ENGRAM_FLAGS` sets `example.behavior` to the variant `maybe`
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior` and `maybe`

#### Scenario: An undeclared variant in a rule

- **WHEN** a rule of `example.behavior` holds the owner list `a@example.com` and the variant `maybe`
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior` and `maybe`

#### Scenario: An undeclared variant in a split

- **WHEN** a rule of `example.behavior` splits `maybe` 100
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior` and `maybe`

#### Scenario: A rule with no list

- **WHEN** a rule of `example.behavior` holds a variant and no owner, client or scope list
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

#### Scenario: An empty list entry

- **WHEN** a rule of `example.behavior` holds the owner list `[""]`
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

#### Scenario: An empty list

- **WHEN** a rule of `example.behavior` holds the owner list `[]` and the client list `codex`
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

#### Scenario: Both a variant and a split

- **WHEN** a rule of `example.behavior` holds the variant `on` and a split
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

#### Scenario: Weights that do not sum to 100

- **WHEN** a rule of `example.behavior` splits `on` 30 and `off` 60
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

#### Scenario: Weights that sum to more than 100

- **WHEN** a rule of `example.behavior` splits `on` 51 and `off` 50
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

#### Scenario: A zero weight

- **WHEN** a rule of `example.behavior` holds a client list and splits `on` 0 and `off` 100
- **THEN** `engram serve` starts, and every matching caller gets `off`

#### Scenario: A negative weight

- **WHEN** a rule of `example.behavior` splits `on` 110 and `off` -10
- **THEN** `engram serve` exits 2 and its stderr names `example.behavior`

### Requirement: The OFREP provider is opt-in

WHEN `ENGRAM_FLAGS_PROVIDER` is `ofrep`, the server SHALL evaluate each flag through the OFREP
service at `ENGRAM_FLAGS_OFREP_URL`. If `ENGRAM_FLAGS_OFREP_TOKEN` is set, the server SHALL send it as
a bearer token. The evaluation request SHALL carry the targeting key and the client and
scope values. A flag change on the service SHALL take effect with no restart.

#### Scenario: A run-time change through the service

- **GIVEN** `ENGRAM_FLAGS_PROVIDER` is `ofrep` and the service answers `on` for `example.behavior`
- **WHEN** the service starts to answer `off`, and a caller then runs the flagged behavior
- **THEN** it behaves as `off`, and the server did not restart

#### Scenario: The context reaches the service

- **WHEN** owner `a@example.com` runs the flagged behavior from the console in scope `repo:github.com/x/y`
- **THEN** the OFREP request carries the targeting key `a@example.com`, the client `console` and the scope `repo:github.com/x/y`

### Requirement: Invalid provider configuration stops the start

IF the provider configuration is not valid, THEN `engram serve` SHALL exit 2 before it listens,
and its stderr SHALL name the key at fault. The scenarios name each invalid form: an unknown
provider, OFREP with no URL or a URL that is not `http` or `https`, and OFREP together with
`ENGRAM_FLAGS`.

#### Scenario: An unknown provider

- **WHEN** `engram serve` starts with `ENGRAM_FLAGS_PROVIDER` equal to `flagd`
- **THEN** it exits 2 and its stderr names `ENGRAM_FLAGS_PROVIDER`

#### Scenario: OFREP without a URL

- **WHEN** `engram serve` starts with `ENGRAM_FLAGS_PROVIDER` equal to `ofrep` and no `ENGRAM_FLAGS_OFREP_URL`
- **THEN** it exits 2 and its stderr names `ENGRAM_FLAGS_OFREP_URL`

#### Scenario: A URL that is not http

- **WHEN** `ENGRAM_FLAGS_OFREP_URL` is `ftp://flags.example.com`
- **THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS_OFREP_URL`

#### Scenario: OFREP with an empty object

- **WHEN** `ENGRAM_FLAGS_PROVIDER` is `ofrep`, `ENGRAM_FLAGS_OFREP_URL` is set and `ENGRAM_FLAGS` is `{}`
- **THEN** `engram serve` starts with the OFREP provider

#### Scenario: OFREP and configuration rules together

- **WHEN** `ENGRAM_FLAGS_PROVIDER` is `ofrep` and `ENGRAM_FLAGS` is not empty
- **THEN** `engram serve` exits 2 and its stderr names `ENGRAM_FLAGS` and `ENGRAM_FLAGS_PROVIDER`

### Requirement: A flag evaluation never fails a request

IF a provider fails or answers with an undeclared value, THEN the evaluation SHALL return the
declared default variant of the flag. The request SHALL
continue with that variant. The start and the readiness of the server SHALL NOT
depend on the flag service.

#### Scenario: The flag service is down

- **GIVEN** `ENGRAM_FLAGS_PROVIDER` is `ofrep` and the service refuses connections
- **WHEN** a caller runs the flagged behavior
- **THEN** it behaves as the default variant and the request succeeds

#### Scenario: A wrong type from the service

- **GIVEN** the service answers the boolean flag `example.enabled` with the string `yes`
- **WHEN** a caller runs the flagged behavior
- **THEN** it behaves as the declared default of `example.enabled`

#### Scenario: An undeclared value from the service

- **GIVEN** the string flag `example.mode` declares the values `a` and `b`
- **AND** the service answers `example.mode` with `banana`
- **WHEN** a caller runs the flagged behavior
- **THEN** it behaves as the declared default of `example.mode`

#### Scenario: Ready without the service

- **GIVEN** `ENGRAM_FLAGS_PROVIDER` is `ofrep` and the service refuses connections
- **WHEN** `engram serve` starts and Qdrant is healthy
- **THEN** `GET /readyz` answers HTTP 200

### Requirement: Flag evaluations appear in telemetry

WHEN OTLP export is on, each evaluation SHALL increment the OpenTelemetry flag evaluation
counters. The attributes SHALL be the flag key and the provider name, plus the variant and the
reason on success. An
evaluation inside a traced request SHALL add a `feature_flag.evaluation` event to the active span.
No metric attribute or span event SHALL carry the owner, the client or the scope value.

#### Scenario: A counted evaluation

- **WHEN** a caller runs the flagged behavior of `example.behavior` once
- **THEN** `feature_flag.evaluation_requests_total` and `feature_flag.evaluation_success_total` each grow by 1 with `feature_flag.key` equal to `example.behavior`

#### Scenario: A failed evaluation is counted

- **GIVEN** the OFREP service refuses connections
- **WHEN** a caller runs the flagged behavior
- **THEN** `feature_flag.evaluation_error_total` grows by 1

#### Scenario: No owner in telemetry

- **WHEN** owner `a@example.com` runs the flagged behavior in a traced request
- **THEN** the span event and every recorded metric attribute hold no value equal to `a@example.com`, the client value or the scope value

### Requirement: A design invariant is never a flag

No declared flag SHALL gate auto-extraction, the consent of a destructive tool, or the limit that
a worker job never changes content. Configuration SHALL NOT add a flag that the code does not
declare. The contributing docs SHALL state which concerns belong in a flag and which never do.

#### Scenario: Configuration cannot turn off consent

- **WHEN** an operator sets `ENGRAM_FLAGS` to `{"consent.elicit":{"default":"off"}}`
- **THEN** `engram serve` exits 2 as for any undeclared flag, and consent behaves as before

#### Scenario: The rule is written down

- **WHEN** a reader opens docs-site `contributing/feature-flags.md`
- **THEN** it holds the table that places each concern of #1108 in one home
- **AND** it names the three invariants that are never a flag
