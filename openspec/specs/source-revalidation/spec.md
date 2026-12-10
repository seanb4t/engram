# source-revalidation Specification

## Purpose

Lets the server find out that the external source of a note changed after the note was stored.
The server then flags the note as stale. It never changes what the note says.

## Requirements

### Requirement: Revalidation is off until the operator turns it on

WHILE the flag `worker.revalidate` resolves to off, the server SHALL make no outbound request for a citation and SHALL write no revalidation key, in the serve role and in the worker role. No record SHALL become stale. The flag SHALL default to off. The worker SHALL run the revalidation job only while `ENGRAM_WORKER_JOBS` names `revalidate`.

#### Scenario: Default install fetches nothing

- **GIVEN** `ENGRAM_WORKER_JOBS` is `revalidate`, `ENGRAM_EGRESS_ALLOWED_HOSTS` is `pkg.go.dev`, `ENGRAM_FLAGS` is empty, and a note cites `https://pkg.go.dev/net/http` and was never checked
- **WHEN** a caller finds the note with `search_discovery` ten times and the worker runs for three intervals
- **THEN** the server makes no outbound request, and the note carries no `stale_at`, no `url_pin` and no `revalidate_requested_at`

#### Scenario: The flag turns off while the worker runs

- **GIVEN** `worker.revalidate` is on and a note carries `revalidate_requested_at`
- **WHEN** the flag provider turns `worker.revalidate` off and a caller finds a second due note
- **THEN** the next job run sends no request, and the second note gets no `revalidate_requested_at`

### Requirement: Bad revalidation settings stop the start

`ENGRAM_REVALIDATE_INTERVAL` SHALL be a duration from `10s` to `1h`. `ENGRAM_REVALIDATE_MAX_AGE` SHALL be a duration from `1h` to `720h`. `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` SHALL name only the classes `html`, `pdf`, `text` and `other`, each with a duration from `1h` to `8760h`. `ENGRAM_REVALIDATE_BATCH` SHALL be an integer from `1` to `200`. IF a value is outside its rule, THEN `engram serve` and `engram worker` SHALL exit 2 before any store call, and stderr SHALL name the key.

#### Scenario: An unknown media class

- **WHEN** `engram serve` starts with `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` equal to `html=168h,video=24h`
- **THEN** the command exits 2, and its stderr names `ENGRAM_REVALIDATE_NO_VALIDATOR_LIMITS` and `video`

#### Scenario: A batch above the ceiling

- **WHEN** `engram worker` starts with `ENGRAM_REVALIDATE_BATCH` equal to `201`
- **THEN** the command exits 2, and its stderr names `ENGRAM_REVALIDATE_BATCH`

#### Scenario: Bounds are accepted

- **WHEN** `engram worker --once` starts with `ENGRAM_REVALIDATE_INTERVAL` equal to `10s`, `ENGRAM_REVALIDATE_MAX_AGE` equal to `720h` and `ENGRAM_REVALIDATE_BATCH` equal to `200`
- **THEN** the settings pass validation

### Requirement: The revalidation job needs an allowlist

IF `ENGRAM_WORKER_JOBS` names `revalidate` and `ENGRAM_EGRESS_ALLOWED_HOSTS` is empty, THEN `engram worker` SHALL exit 2 before any store call, and stderr SHALL name `ENGRAM_EGRESS_ALLOWED_HOSTS`.

#### Scenario: The job with an empty allowlist

- **WHEN** `engram worker` starts with `ENGRAM_WORKER_JOBS` equal to `revalidate` and `ENGRAM_EGRESS_ALLOWED_HOSTS` empty
- **THEN** the command exits 2 before any store call, and its stderr names `ENGRAM_EGRESS_ALLOWED_HOSTS`

### Requirement: Only allowlisted https sources are fetched

WHILE revalidation is on, the server SHALL mark and fetch a citation `ref` only when the ref passes the URL checks of the outbound guard: it is an `https` URL on port 443, it has no user information, and its canonical host is an entry of `ENGRAM_EGRESS_ALLOWED_HOSTS`. Each redirect target SHALL pass the same checks. The server SHALL never mark or fetch any other ref, and a ref that fails a check SHALL never fail the lookup that returned its note.

#### Scenario: A host on the allowlist is checked

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `https://PKG.go.dev./net/http`
- **WHEN** a lookup returns the note and the worker runs
- **THEN** the server fetches `https://pkg.go.dev/net/http` once and writes a `url_pin` for that citation

#### Scenario: A host off the allowlist is never fetched

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `https://example.org/page`
- **WHEN** a lookup returns the note and the worker runs
- **THEN** the lookup succeeds, the server makes no request to `example.org`, and the note gets no `revalidate_requested_at` for that citation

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

#### Scenario: A port other than 443 is never fetched

- **GIVEN** the allowlist holds `pkg.go.dev` and a note cites `https://pkg.go.dev:8443/x`
- **WHEN** a lookup returns the note
- **THEN** the server does not mark the note for a check

### Requirement: A failed check is not a change

IF a check ends with a failure class of the outbound guard, THEN the server SHALL keep the pin and SHALL NOT mark the note `changed` or `gone`. The classes are `blocked_address`, `redirect_blocked`, `too_large`, `timeout`, `network`, and `http_error` with a status other than `304`, `404` and `410`. The failure SHALL count toward `unverified` only as the requirement "A source that keeps failing becomes stale after its limit" states.

#### Scenario: A redirect off the allowlist stops the check

- **GIVEN** an allowlisted source answers `302` with a `Location` on a host that is not on the allowlist
- **WHEN** the worker checks the source
- **THEN** the server does not follow the redirect, the check fails with class `redirect_blocked`, and the note does not become `changed` or `gone`

#### Scenario: An allowlisted host that resolves to loopback is refused

- **GIVEN** the allowlist holds `docs.internal.test`, which resolves to `127.0.0.1`
- **WHEN** the worker checks a note that cites `https://docs.internal.test/a`
- **THEN** no connection opens, the check fails with class `blocked_address`, and the note does not become `changed` or `gone`

#### Scenario: A body over the size bound fails the check

- **GIVEN** `ENGRAM_EGRESS_MAX_BYTES` is 1048576 and the source answers `200` with a body of 1048577 bytes
- **WHEN** the worker checks the source
- **THEN** the check fails with class `too_large`, the pin keeps its earlier values, and the note does not become `changed` or `gone`

#### Scenario: A server error is not a change

- **GIVEN** a marked note with a checked pin, and the source answers `503`
- **WHEN** the worker checks it
- **THEN** the check fails with class `http_error`, the pin keeps its values, and the note does not become `changed` or `gone`

### Requirement: A lookup marks a due note for revalidation

WHILE revalidation is on, a lookup SHALL set `revalidate_requested_at` on each discovery that it returns with a due, allowlisted `url` citation. The lookups are `search_discovery` with a `query`, `search_discovery` with a `url`, and `get_memory`, on MCP and on Connect. A record that is not a discovery SHALL never be marked. A mark that exists SHALL stay unchanged. The lookup SHALL return without a wait for the mark or the check.

#### Scenario: A note never checked is marked

- **GIVEN** a note with an allowlisted `url` citation and no `revalidated_at`
- **WHEN** the owner finds it with `search_discovery`
- **THEN** the result returns at once, and the note then carries `revalidate_requested_at`

#### Scenario: A lookup by URL marks the note

- **GIVEN** a note that cites `https://pkg.go.dev/net/http`, with no `revalidated_at`
- **WHEN** the owner calls `search_discovery` with `url` `https://pkg.go.dev/net/http`
- **THEN** the note then carries `revalidate_requested_at`

#### Scenario: A recent check is not marked again

- **GIVEN** `ENGRAM_REVALIDATE_MAX_AGE` is 24h and the note has `revalidated_at` one hour ago
- **WHEN** the owner finds it with `search_discovery`
- **THEN** the note gets no `revalidate_requested_at`

#### Scenario: An open mark is not written twice

- **GIVEN** a note that already carries `revalidate_requested_at`
- **WHEN** three lookups return the note before the worker runs
- **THEN** `revalidate_requested_at` keeps its first value, and the worker checks each citation of the note once

#### Scenario: A record that is not a discovery is never marked

- **GIVEN** a `memory` record of the caller with an allowlisted `url` citation that is due
- **WHEN** the caller fetches it with `get_memory`
- **THEN** the record gets no `revalidate_requested_at`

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

WHEN the revalidation job runs, it SHALL take up to `ENGRAM_REVALIDATE_BATCH` notes that carry `revalidate_requested_at`, oldest mark first. For each allowlisted `url` citation it SHALL send one GET with the `User-Agent` `engram-revalidate`. The GET SHALL be conditional for a pin that holds a validator. It SHALL then set `revalidated_at` and remove `revalidate_requested_at`. IF the owner wrote new content to the note after the job read its mark, THEN the job SHALL write nothing to the note.

#### Scenario: A conditional GET sends the stored validators

- **GIVEN** a marked note whose `url_pin` holds `etag` `"v1"` and `last_modified` `Tue, 01 Dec 2026 10:00:00 GMT`
- **WHEN** the worker checks it
- **THEN** the request carries `If-None-Match: "v1"`, `If-Modified-Since: Tue, 01 Dec 2026 10:00:00 GMT` and `User-Agent: engram-revalidate`, and no `Cookie` or `Authorization` header

#### Scenario: A batch takes the oldest marks first

- **GIVEN** `ENGRAM_REVALIDATE_BATCH` is 2 and three notes were marked at 10:00, 10:01 and 10:02
- **WHEN** the worker job runs once
- **THEN** the notes marked at 10:00 and 10:01 are checked, and the note marked at 10:02 keeps its mark

#### Scenario: A second run of the job finds no work

- **GIVEN** the worker job checked every marked note in its last run
- **WHEN** the job runs again with no new lookup
- **THEN** it sends no request and writes no key

#### Scenario: An owner write during a check drops the result

- **GIVEN** the job read a marked note, and the source of the note changed
- **WHEN** the owner sends `update_memory` with new `content` before the job writes its result
- **THEN** after the job run the note has no `url_pins`, no `stale_at` and no `revalidate_requested_at`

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

IF a check fails and the last good check is older than the media-class limit, THEN the server SHALL set `stale_reason` `unverified`. For a pin, the last good check is its `checked_at` and the limit is the one of its media class, whether or not the pin holds validators. For a citation with no pin, the server SHALL count from the baseline instant with the `other` limit.

#### Scenario: Repeated failures past the limit

- **GIVEN** the `html` limit is 168h, and a pin with media class `html` whose `checked_at` is 200 hours ago
- **WHEN** the next check fails with class `timeout`
- **THEN** the note carries `stale_reason` `unverified`

#### Scenario: One failure inside the limit

- **GIVEN** the `html` limit is 168h, and a pin with media class `html` whose `checked_at` is 2 hours ago
- **WHEN** a check fails with class `timeout`
- **THEN** the note is not stale

#### Scenario: A pin with validators uses its media-class limit

- **GIVEN** `ENGRAM_REVALIDATE_MAX_AGE` is 24h, the `html` limit is 168h, and a pin with `etag` `"v1"`, media class `html` and `checked_at` 30 hours ago
- **WHEN** a check fails with class `timeout`
- **THEN** the note is not stale

#### Scenario: A source that never answered

- **GIVEN** the `other` limit is 720h, and a note created 800 hours ago whose `url` citation has no pin
- **WHEN** a check fails with class `http_error` and status `401`
- **THEN** the note carries `stale_reason` `unverified`

#### Scenario: A source that never answered, inside the limit

- **GIVEN** the `other` limit is 720h, and a note created 2 hours ago whose `url` citation has no pin
- **WHEN** a check fails with class `http_error` and status `401`
- **THEN** the note is not stale

### Requirement: A worker job never changes what a note says

The revalidation job SHALL write only `url_pins`, `stale_at`, `stale_reason`, `revalidate_requested_at` and `revalidated_at`. It SHALL never change another key of a record, such as `content`, `summary`, `citations`, `kind` or `origin`. It SHALL never create, supersede, archive, restore or delete a record.

#### Scenario: A change leaves the note text alone

- **GIVEN** a marked note with content C, summary S, citations L and `origin` `external`, whose source changed
- **WHEN** the worker checks it
- **THEN** the note still holds content C, summary S, citations L and `origin` `external`, and only the revalidation keys changed

### Requirement: An explicit owner write clears the stale state

WHEN the owner sends `content` for a note, even content equal to the stored content, the server SHALL remove `stale_at`, `stale_reason`, `url_pins` and `revalidate_requested_at`. The baseline instant SHALL become the write time. The writes are `update_memory` with `content` and `store_discovery` with the `id` of the note.

#### Scenario: Update with new content

- **GIVEN** a note owned by the caller with `stale_reason` `changed`
- **WHEN** the caller sends `update_memory` with new `content`
- **THEN** the note has no `stale_at`, no `stale_reason` and no `url_pins`

#### Scenario: Update with the same content clears the stale state

- **GIVEN** a note owned by the caller with `stale_reason` `changed`
- **WHEN** the caller sends `update_memory` with `content` equal to the stored content
- **THEN** the note has no `stale_at`, no `stale_reason` and no `url_pins`

#### Scenario: A replace by id clears the stale state

- **GIVEN** a note owned by the caller with `stale_reason` `changed` and a `revalidate_requested_at`
- **WHEN** the caller sends `store_discovery` with the `id` of the note
- **THEN** the note has no `stale_at`, no `stale_reason`, no `url_pins` and no `revalidate_requested_at`, and its baseline instant is the write time

#### Scenario: Update of tags only keeps the stale state

- **GIVEN** a note owned by the caller with `stale_reason` `changed`
- **WHEN** the caller sends `update_memory` with new `tags` and no `content`
- **THEN** the note keeps `stale_at` and `stale_reason`

#### Scenario: A superseding note starts fresh

- **GIVEN** a stale note N1
- **WHEN** the owner stores N2 that supersedes N1
- **THEN** N2 has no `stale_at`, and N1 keeps its `stale_at`
