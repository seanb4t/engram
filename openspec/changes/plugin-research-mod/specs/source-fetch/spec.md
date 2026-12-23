# Spec Delta

## ADDED Requirements

### Requirement: A caller can read the list of sites that the server fetches

WHEN a caller calls `ListFetchHosts`, the server SHALL return whether the fetch is on. WHILE the
fetch is on, the result SHALL hold each host of the egress allowlist in alphabetical order. WHILE it
is off, the result SHALL hold no host. The call SHALL need the same login as every other read, and
SHALL need no CSRF token.

#### Scenario: The fetch is on

- **GIVEN** the provider is `builtin` and the allowlist is `pkg.go.dev,docs.rs`
- **WHEN** a caller calls `ListFetchHosts`
- **THEN** the result has `enabled=true` and the hosts `docs.rs` and `pkg.go.dev`

#### Scenario: The fetch is off and the allowlist is set

- **GIVEN** `ENGRAM_FETCH_PROVIDER` is empty and the allowlist is `docs.rs`
- **WHEN** a caller calls `ListFetchHosts`
- **THEN** the result has `enabled=false` and no host

#### Scenario: No login on a server with a login

- **GIVEN** the server checks tokens
- **WHEN** a request with no token calls `ListFetchHosts`
- **THEN** the call fails as unauthenticated and names no host

#### Scenario: The list on the CLI

- **WHEN** a user runs `engram fetch-hosts --output json`
- **THEN** the command prints one JSON document with `enabled` and `hosts` and exits 0

#### Scenario: The CLI with the fetch off

- **GIVEN** the fetch is off
- **WHEN** a user runs `engram fetch-hosts --output json`
- **THEN** the command prints `enabled` as false with an empty list of hosts and exits 0

### Requirement: A fetch reports the length of the page text

WHEN the server extracted the main text of a page, the source facts SHALL hold `text_chars`, the
number of characters of that text before any cut. The MCP, Connect and CLI lanes SHALL carry it. IF
the server extracted no text, THEN `text_chars` SHALL be absent or zero.

#### Scenario: A page within the bound

- **WHEN** a fetch succeeds for a page with 8,000 characters of main text
- **THEN** `text_chars` is 8000

#### Scenario: A page over the bound

- **GIVEN** `ENGRAM_FETCH_REDUCE_INPUT_CHARS` is 60000
- **WHEN** a fetch succeeds for a page with 100,000 characters of main text
- **THEN** `truncated` is true and `text_chars` is 100000

#### Scenario: A page of multi-byte characters

- **WHEN** a fetch succeeds for a page whose main text is 500 characters of `€`
- **THEN** `text_chars` is 500

#### Scenario: A page whose reduction failed

- **WHEN** the main text has 8,000 characters and the fetch ends with `failure=reduce_failed`
- **THEN** `text_chars` is 8000

#### Scenario: A page with no text

- **WHEN** a fetch ends with `failure=no_text`
- **THEN** the source facts hold no length above zero

### Requirement: The server counts the characters that a fetch read and returned

WHEN a fetch ends with an answer, the server SHALL add the length of the page text to one counter and
the length of the answer to another. IF a fetch ends with no answer, THEN both counters SHALL stay.
The counters SHALL carry no URL, no question and no owner.

#### Scenario: A fetch with an answer

- **WHEN** a fetch reads 8,000 characters and answers with 300
- **THEN** the counter of the page text rises by 8000 and the counter of the answers rises by 300

#### Scenario: A failed reduction

- **WHEN** a fetch ends with `failure=reduce_failed`
- **THEN** both counters are unchanged
