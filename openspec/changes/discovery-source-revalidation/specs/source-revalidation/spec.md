# Spec Delta

## Purpose

Lets the server find out that the external source of a note changed after the note was stored.
The server then flags the note as stale. It never changes what the note says.

## ADDED Requirements

### Requirement: Revalidation is off until the operator turns it on

WHILE `ENGRAM_REVALIDATE` is false, the server SHALL make no outbound request for a citation and SHALL write no revalidation key. No record SHALL become stale. `ENGRAM_REVALIDATE` SHALL default to false.

#### Scenario: Default install fetches nothing

- **GIVEN** a server with no `ENGRAM_REVALIDATE` setting and a note with a `url` citation that was never checked
- **WHEN** a caller finds the note with `search_discovery` ten times and the worker runs
- **THEN** the server makes no outbound request, and the note carries no `stale_at`, no `url_pin` and no `revalidate_requested_at`

#### Scenario: Enabled with an empty allowlist does not start

- **WHEN** the server starts with `ENGRAM_REVALIDATE=true` and an empty `ENGRAM_REVALIDATE_ALLOWED_HOSTS`
- **THEN** the server exits with a configuration error that names `ENGRAM_REVALIDATE_ALLOWED_HOSTS`

### Requirement: Only allowlisted https sources are fetched

WHILE revalidation is on, the server SHALL fetch a citation `ref` only under three conditions. The ref is an `https` URL. It has no user information. Its canonical host equals one entry of `ENGRAM_REVALIDATE_ALLOWED_HOSTS`. Each redirect target SHALL meet the same rule. The server SHALL never fetch or mark any other ref.

#### Scenario: A host on the allowlist is checked

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `https://PKG.go.dev./net/http`
- **WHEN** a lookup returns the note and the worker runs
- **THEN** the server fetches the source once and writes a `url_pin` for that citation

#### Scenario: A host off the allowlist is never fetched

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `https://example.org/page`
- **WHEN** a lookup returns the note and the worker runs
- **THEN** the server makes no request to `example.org`, and the note gets no `revalidate_requested_at` for that citation

#### Scenario: A subdomain is not covered by its parent

- **GIVEN** the allowlist holds `go.dev` and a note cites `https://pkg.go.dev/net/http`
- **WHEN** a lookup returns the note
- **THEN** the server does not mark the note for a check

#### Scenario: An http URL is never fetched

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `http://pkg.go.dev/net/http`
- **WHEN** a lookup returns the note
- **THEN** the server does not mark the note for a check

#### Scenario: A URL with user information is never fetched

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `https://user:secret@pkg.go.dev/x`
- **WHEN** a lookup returns the note
- **THEN** the server does not mark the note for a check, and no log line or field carries `secret`

#### Scenario: A redirect off the allowlist stops the check

- **GIVEN** an allowlisted source answers `302` with a `Location` on a host that is not on the allowlist
- **WHEN** the worker checks the source
- **THEN** the server does not follow the redirect, and the check fails with class `redirect_blocked`
- **AND** this check alone does not mark the note `changed` or `gone`

### Requirement: The outbound guard blocks special-purpose addresses

WHEN the server dials for a revalidation request, it SHALL refuse each special-purpose address after DNS resolution. This includes private, loopback, link-local, unspecified and multicast ranges. The rule SHALL apply to each redirect hop. A refused dial SHALL fail the check with class `blocked_address`. It SHALL NOT mark the note `changed` or `gone`. The failure counts toward `unverified` only as the requirement "A source that keeps failing becomes stale after its limit" states.

#### Scenario: An allowlisted host that resolves to loopback is refused

- **GIVEN** the allowlist holds `docs.internal.test`, which resolves to `127.0.0.1`
- **WHEN** the worker checks a note that cites `https://docs.internal.test/a`
- **THEN** no connection opens, the check fails with class `blocked_address`, and the note does not become `changed` or `gone`

#### Scenario: The cloud metadata address is refused

- **GIVEN** an allowlisted host that resolves to `169.254.169.254`
- **WHEN** the worker checks a note that cites it
- **THEN** no connection opens and the check fails with class `blocked_address`

### Requirement: The outbound guard bounds each response

WHEN the server fetches a source, it SHALL stop at `ENGRAM_REVALIDATE_MAX_BYTES` of body, at `ENGRAM_REVALIDATE_TIMEOUT` for the whole exchange, and at 3 redirects. It SHALL send no cookie, no credential and no `Authorization` header. A check that passes a bound SHALL fail with its class and SHALL NOT mark the note `changed` or `gone`. The failure counts toward `unverified` only as the requirement "A source that keeps failing becomes stale after its limit" states.

#### Scenario: A body over the size bound fails the check

- **GIVEN** `ENGRAM_REVALIDATE_MAX_BYTES` is 1048576 and the source answers `200` with a body of 1048577 bytes
- **WHEN** the worker checks the source
- **THEN** the check fails with class `too_large`, the pin keeps its earlier values, and the note does not become `changed` or `gone`

#### Scenario: A body at the size bound is read

- **GIVEN** `ENGRAM_REVALIDATE_MAX_BYTES` is 1048576 and the source answers `200` with a body of exactly 1048576 bytes
- **WHEN** the worker checks the source
- **THEN** the check succeeds and the pin records a content hash

#### Scenario: A slow source fails the check

- **GIVEN** `ENGRAM_REVALIDATE_TIMEOUT` is 10s and the source sends its body over 30 seconds
- **WHEN** the worker checks the source
- **THEN** the check fails with class `timeout` after at most 10 seconds, and the note does not become `changed` or `gone`

#### Scenario: A fourth redirect fails the check

- **GIVEN** an allowlisted source that redirects four times on allowlisted hosts
- **WHEN** the worker checks the source
- **THEN** the check fails with class `redirect_blocked`

### Requirement: A lookup marks a due note for revalidation

WHILE revalidation is on, a lookup SHALL set `revalidate_requested_at` on each note that it returns with a due, allowlisted `url` citation. The lookups are `search_discovery`, the discovery lookup by URL and `get_memory`. A mark that exists SHALL stay unchanged. The lookup SHALL return without a wait for the mark or the check.

#### Scenario: A note never checked is marked

- **GIVEN** a note with an allowlisted `url` citation and no `revalidated_at`
- **WHEN** the owner finds it with `search_discovery`
- **THEN** the result returns at once, and the note then carries `revalidate_requested_at`

#### Scenario: A recent check is not marked again

- **GIVEN** `ENGRAM_REVALIDATE_INTERVAL` is 24h and the note has `revalidated_at` one hour ago
- **WHEN** the owner finds it with `search_discovery`
- **THEN** the note gets no `revalidate_requested_at`

#### Scenario: An open mark is not written twice

- **GIVEN** a note that already carries `revalidate_requested_at`
- **WHEN** three lookups return the note before the worker runs
- **THEN** `revalidate_requested_at` keeps its first value, and the worker checks each citation of the note once

#### Scenario: A shared note found by another caller is marked

- **GIVEN** a `shared` note of owner A with an allowlisted `url` citation that is due
- **WHEN** an authenticated caller B finds it with `search_discovery`
- **THEN** the note carries `revalidate_requested_at`, and the `owner` and `actor` of the note do not change

#### Scenario: A record in a hidden state is not marked by recall

- **GIVEN** notes that are archived, superseded, expired and scheduled, each with an allowlisted `url` citation that is due
- **WHEN** the owner runs `search_discovery` with a query that matches all four
- **THEN** recall returns none of them, and none of them gets `revalidate_requested_at`

#### Scenario: A hidden record fetched by id is marked

- **GIVEN** an archived note with an allowlisted `url` citation that is due
- **WHEN** the owner fetches it with `get_memory`
- **THEN** the note carries `revalidate_requested_at`

#### Scenario: A private note of another owner is never marked

- **GIVEN** a `private` note of owner A with an allowlisted `url` citation that is due
- **WHEN** caller B asks for it with `get_memory`
- **THEN** the call fails as not found, and the note gets no `revalidate_requested_at`

### Requirement: The worker job revalidates each marked note

WHEN the worker job runs, it SHALL take up to `ENGRAM_REVALIDATE_BATCH` notes that carry `revalidate_requested_at`, oldest mark first. For each allowlisted `url` citation it SHALL send one GET. The GET SHALL be conditional for a pin that holds a validator. It SHALL then set `revalidated_at` and remove `revalidate_requested_at`.

#### Scenario: A conditional GET sends the stored validators

- **GIVEN** a marked note whose `url_pin` holds `etag` `"v1"` and `last_modified` `Tue, 01 Dec 2026 10:00:00 GMT`
- **WHEN** the worker checks it
- **THEN** the request carries `If-None-Match: "v1"` and `If-Modified-Since: Tue, 01 Dec 2026 10:00:00 GMT`

#### Scenario: A batch takes the oldest marks first

- **GIVEN** `ENGRAM_REVALIDATE_BATCH` is 2 and three notes were marked at 10:00, 10:01 and 10:02
- **WHEN** the worker job runs once
- **THEN** the notes marked at 10:00 and 10:01 are checked, and the note marked at 10:02 keeps its mark

#### Scenario: A second run of the job finds no work

- **GIVEN** the worker job checked every marked note in its last run
- **WHEN** the job runs again with no new lookup
- **THEN** it sends no request and writes no key

### Requirement: A 304 keeps the pin

WHEN a conditional GET answers `304 Not Modified`, the server SHALL keep the validators, the `content_hash` and the `fetched_at` of the pin. It SHALL set `checked_at` to the check time. It SHALL NOT change the stale state of the note.

#### Scenario: Not modified

- **GIVEN** a marked note whose pin holds `etag` `"v1"`, and the source answers `304`
- **WHEN** the worker checks it
- **THEN** the pin keeps `etag` `"v1"` and its `content_hash`, its `checked_at` moves to the check time, and the note is not stale

### Requirement: A changed source marks the note stale

WHEN a GET answers `200` with a new main-content hash, the server SHALL set `stale_at` to the check time and `stale_reason` to `changed`. A `404` or `410` SHALL set `stale_reason` to `gone`. A `200` with an equal hash SHALL update the validators only.

#### Scenario: Content changed

- **GIVEN** a marked note whose pin holds hash H1, and the source answers `200` with main content whose hash is H2
- **WHEN** the worker checks it
- **THEN** the note carries `stale_at` equal to the check time and `stale_reason` `changed`, and the pin holds H2 and the new validators

#### Scenario: Only the validators changed

- **GIVEN** a marked note whose pin holds `etag` `"v1"` and hash H1
- **AND** the source answers `200` with `etag` `"v2"` and main content whose hash is H1
- **WHEN** the worker checks it
- **THEN** the pin holds `etag` `"v2"` and hash H1, and the note is not stale

#### Scenario: The source is gone

- **GIVEN** a marked note with a checked pin, and the source answers `410`
- **WHEN** the worker checks it
- **THEN** the note carries `stale_reason` `gone`

#### Scenario: A server error is not a change

- **GIVEN** a marked note with a checked pin, and the source answers `503`
- **WHEN** the worker checks it
- **THEN** the check fails with class `http_error`, the pin keeps its values, and the note does not become `changed` or `gone`

#### Scenario: A stale note stays stale until an owner write

- **GIVEN** a note with `stale_reason` `changed`, and a later check answers `304`
- **WHEN** the worker checks it
- **THEN** `stale_at` and `stale_reason` keep their values

### Requirement: The first fetch sets the baseline

WHEN the server checks a `url` citation that has no pin, it SHALL record the pin from the `200` answer. It SHALL mark the note stale with reason `changed` only for a `Last-Modified` later than the baseline instant. The baseline instant is `created_at`, or the time of the last owner write that cleared the stale state.

#### Scenario: Unchanged since the note was stored

- **GIVEN** a note created at 2026-12-01T10:00:00Z, and its source answers `200` with `Last-Modified: Mon, 30 Nov 2026 08:00:00 GMT`
- **WHEN** the worker checks it the first time
- **THEN** the pin is recorded and the note is not stale

#### Scenario: Changed after the note was stored

- **GIVEN** a note created at 2026-12-01T10:00:00Z, and its source answers `200` with `Last-Modified: Tue, 01 Dec 2026 12:00:00 GMT`
- **WHEN** the worker checks it the first time
- **THEN** the pin is recorded, and the note carries `stale_reason` `changed`

#### Scenario: No Last-Modified on the first check

- **GIVEN** a note whose source answers `200` with no `Last-Modified`
- **WHEN** the worker checks it the first time
- **THEN** the pin is recorded and the note is not stale

### Requirement: A source with no validators has a time limit by media class

WHERE a pin holds neither `etag` nor `last_modified`, its check SHALL be due only after a limit by media class. `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` sets the limit for `html`, `pdf`, `text` and `other`, counted from `checked_at`. The check SHALL be a full GET with a hash compare.

#### Scenario: A validator-less page is not checked before its limit

- **GIVEN** the `html` limit is 168h, and a note's pin has media class `html`, no validators and `checked_at` 100 hours ago
- **WHEN** the owner finds the note with `search_discovery`
- **THEN** the note gets no `revalidate_requested_at`

#### Scenario: A validator-less page is checked after its limit

- **GIVEN** the `html` limit is 168h, and a note's pin has media class `html`, no validators and `checked_at` 169 hours ago
- **WHEN** the owner finds the note and the worker runs
- **THEN** the server sends a GET with no `If-None-Match` and no `If-Modified-Since`, and compares the main-content hash

### Requirement: A source that keeps failing becomes stale after its limit

IF a check fails and the last good check is older than the media-class limit, THEN the server SHALL set `stale_reason` `unverified`.

#### Scenario: Repeated failures past the limit

- **GIVEN** the `html` limit is 168h, and a pin with media class `html` whose `checked_at` is 200 hours ago
- **WHEN** the next check fails with class `timeout`
- **THEN** the note carries `stale_reason` `unverified`

#### Scenario: One failure inside the limit

- **GIVEN** the `html` limit is 168h, and a pin with media class `html` whose `checked_at` is 2 hours ago
- **WHEN** a check fails with class `timeout`
- **THEN** the note is not stale

### Requirement: A worker job never changes what a note says

The revalidation job SHALL write only `url_pins`, `stale_at`, `stale_reason`, `revalidate_requested_at` and `revalidated_at`. It SHALL never change another key of a record. It SHALL never supersede, archive or delete a record.

#### Scenario: A change leaves the note text alone

- **GIVEN** a marked note with content C, summary S and citations L, whose source changed
- **WHEN** the worker checks it
- **THEN** the note still holds content C, summary S and citations L, and only the revalidation keys changed

### Requirement: An explicit owner write clears the stale state

WHEN the owner writes new `content` to a stale note, the server SHALL remove `stale_at`, `stale_reason` and `url_pins`. The baseline instant SHALL become the write time. The writes are `update_memory` with `content` and `store_discovery` with the `id` of the note.

#### Scenario: Update with new content

- **GIVEN** a note owned by the caller with `stale_reason` `changed`
- **WHEN** the caller sends `update_memory` with new `content`
- **THEN** the note has no `stale_at`, no `stale_reason` and no `url_pins`

#### Scenario: Update of tags only keeps the stale state

- **GIVEN** a note owned by the caller with `stale_reason` `changed`
- **WHEN** the caller sends `update_memory` with new `tags` and no `content`
- **THEN** the note keeps `stale_at` and `stale_reason`

#### Scenario: A superseding note starts fresh

- **GIVEN** a stale note N1
- **WHEN** the owner stores N2 that supersedes N1
- **THEN** N2 has no `stale_at`, and N1 keeps its `stale_at`
