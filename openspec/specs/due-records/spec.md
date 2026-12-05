# due-records Specification

## Purpose

Defines the due state of a record for its owner and the job that notices it. It also defines
the `due` read and the owner verbs acknowledge, snooze and done on the MCP and Connect lanes.

## Requirements

### Requirement: A windowed record becomes due in one of three kinds

A record with a window SHALL be due for its owner in at most one kind at a time. The kinds, in
order of precedence:

- `expired`: `not_after` is at or before now.
- `expiring`: `not_after` is after now and at or before now plus `ENGRAM_DUE_EXPIRY_LEAD`. Also,
  `not_before` is absent or at or before now.
- `revealed`: `not_before` is at or before now, and no other kind applies.

#### Scenario: A reminder comes due

- **GIVEN** the caller owns a record with `not_before` one minute ago and no `not_after`
- **WHEN** the caller reads `list_due`
- **THEN** the result holds the record with `due_kind` `revealed` and `due_at` equal to its `not_before`

#### Scenario: A handoff nears its expiry

- **GIVEN** the lead is 24 hours and the caller owns a record tagged `handoff` with no `not_before` and `not_after` in 10 hours
- **WHEN** the caller reads `list_due`
- **THEN** the result holds the record with `due_kind` `expiring` and `due_at` equal to its `not_after`

#### Scenario: A handoff passed its expiry

- **GIVEN** the caller owns a record with `not_after` one hour ago
- **WHEN** the caller reads `list_due`
- **THEN** the result holds the record with `due_kind` `expired`

#### Scenario: The lead boundary is inclusive

- **GIVEN** the lead is 24 hours and the caller owns a record whose `not_after` is exactly 24 hours after now
- **WHEN** the caller reads `list_due`
- **THEN** the record has `due_kind` `expiring`

#### Scenario: The expiry instant is expired

- **GIVEN** the caller owns a record whose `not_after` equals now
- **WHEN** the caller reads `list_due`
- **THEN** the record has `due_kind` `expired`

#### Scenario: The reveal instant is revealed

- **GIVEN** the caller owns a record whose `not_before` equals now and that has no `not_after`
- **WHEN** the caller reads `list_due`
- **THEN** the record has `due_kind` `revealed`

#### Scenario: A pending record is not due

- **GIVEN** the caller owns a record with `not_before` in one hour and `not_after` in two hours
- **WHEN** the caller reads `list_due`
- **THEN** the result does not hold the record

#### Scenario: A record with no window is never due

- **GIVEN** the caller owns a record that `store_memory` wrote
- **WHEN** the caller reads `list_due`
- **THEN** the result does not hold the record

### Requirement: Only the owner sees a due record

The due read SHALL return only records that the caller owns. A `shared` record of another caller
SHALL never be due for the caller. An anonymous caller SHALL see only due records of the
anonymous bucket.

#### Scenario: Another caller's shared record

- **GIVEN** caller A owns a `shared` record that is due
- **WHEN** authenticated caller B reads `list_due`
- **THEN** the result does not hold the record

#### Scenario: An anonymous caller

- **GIVEN** auth is off, the anonymous bucket holds a due record, and an authenticated owner holds a due `shared` record and a due `private` record
- **WHEN** an anonymous caller reads `list_due` with no `scope`
- **THEN** the result holds only the record of the anonymous bucket

#### Scenario: Another caller's private record

- **GIVEN** caller A owns a `private` record that is due
- **WHEN** caller B reads `list_due`
- **THEN** the result does not hold the record

### Requirement: The due read follows each derived state

The due read SHALL omit an archived record, a superseded record and a done record. It SHALL hold
an expired record as kind `expired`. It SHALL omit a scheduled record whose `not_before` is in
the future, unless its `not_after` passed.

#### Scenario: Archived record

- **GIVEN** the caller owns a due record and archives it
- **WHEN** the caller reads `list_due`
- **THEN** the result does not hold the record

#### Scenario: Superseded record

- **GIVEN** the caller owns a due record and supersedes it with a record that has no window
- **WHEN** the caller reads `list_due`
- **THEN** the result holds neither record

#### Scenario: Expired record

- **GIVEN** the caller owns a record whose `not_after` passed and that recall hides
- **WHEN** the caller reads `list_due`
- **THEN** the result holds the record with `due_kind` `expired`

### Requirement: The due read spans the caller's scopes

With no `scope`, `list_due` SHALL read every scope of the caller. With a `scope`, it SHALL read
that scope only. It SHALL narrow by `kind` and by `tags`, where a record must carry all tags. It SHALL page
by `limit` and an opaque `cursor`, newest `created_at` first. Each result SHALL carry `due_kind`,
`due_at` and `acknowledged`, and `noticed_at` once the job noticed the current kind.

#### Scenario: Due records in two scopes

- **GIVEN** the caller owns one due record in `repo:a` and one in `repo:b`
- **WHEN** the caller reads `list_due` with no `scope`
- **THEN** the result holds both records, each with its scope

#### Scenario: One scope

- **GIVEN** the same two records
- **WHEN** the caller reads `list_due` with `scope` `repo:a`
- **THEN** the result holds only the record in `repo:a`

#### Scenario: Handoffs only

- **GIVEN** the caller owns a due record tagged `handoff` and a due record without the tag
- **WHEN** the caller reads `list_due` with `tags` `["handoff"]`
- **THEN** the result holds only the tagged record

#### Scenario: Paging

- **GIVEN** the caller owns 25 due records
- **WHEN** the caller reads `list_due` with `limit` 20 and then with the returned `next_cursor`
- **THEN** the two pages hold all 25 records once each, and the second `next_cursor` is empty

#### Scenario: Noticed time

- **GIVEN** the due job noticed a revealed record of the caller
- **WHEN** the caller reads `list_due`
- **THEN** the record carries `noticed_at`

### Requirement: Invalid due reads are rejected

`list_due` SHALL reject a bad argument with the standard envelope and no results. A `limit` above
1000 SHALL fail with `field=limit hint=out_of_range`. An unknown `kind` SHALL fail with
`field=kind hint=enum`. A malformed `cursor` SHALL fail with `field=cursor hint=format`.

#### Scenario: Limit above the maximum

- **WHEN** the caller reads `list_due` with `limit` 1001
- **THEN** the call fails with `field=limit hint=out_of_range`

#### Scenario: Unknown kind

- **WHEN** the caller reads `list_due` with `kind` `overdue`
- **THEN** the call fails with `field=kind hint=enum`

#### Scenario: Malformed cursor

- **WHEN** the caller reads `list_due` with `cursor` `not-a-cursor`
- **THEN** the call fails with `field=cursor hint=format`

### Requirement: Acknowledge hides a due record until its kind changes

WHEN the owner acknowledges a due record, the server SHALL store the current kind as acknowledged.
The due read SHALL then omit the record while its kind stays the same. With
`include_acknowledged` true, the due read SHALL hold it with `acknowledged` true.

#### Scenario: Acknowledged reminder

- **GIVEN** the caller owns a revealed record and acknowledges it
- **WHEN** the caller reads `list_due`
- **THEN** the result does not hold the record

#### Scenario: Acknowledged record on request

- **GIVEN** the caller acknowledged a revealed record
- **WHEN** the caller reads `list_due` with `include_acknowledged` true
- **THEN** the result holds the record with `acknowledged` true

#### Scenario: A new kind shows the record again

- **GIVEN** the caller acknowledged a record as `revealed`, and its `not_after` is now inside the lead
- **WHEN** the caller reads `list_due`
- **THEN** the result holds the record with `due_kind` `expiring` and `acknowledged` false

### Requirement: Snooze moves the reveal time

WHEN the owner snoozes a record until a time, the server SHALL set `not_before` to that time. It
SHALL clear the acknowledged kind and the noticed kind. Recall SHALL hide the record until that
time. At that time, the record SHALL be due again in the kind that its window then gives.

#### Scenario: Snooze a reminder for one day

- **GIVEN** the caller owns a revealed record with no `not_after`
- **WHEN** the caller snoozes it until one day from now
- **THEN** `get_memory` shows `not_before` equal to that time, and `search_memory` does not return the record
- **AND** after that time, `list_due` holds the record as `revealed` with `acknowledged` false

#### Scenario: Snooze an expiring handoff

- **GIVEN** the lead is 24 hours and the caller owns a record with `not_after` in 10 hours
- **WHEN** the caller snoozes it until two hours from now, and two hours pass
- **THEN** `list_due` holds the record as `expiring` with `acknowledged` false

#### Scenario: Snooze up to the expiry

- **GIVEN** the caller owns a record with `not_after` in two hours
- **WHEN** the caller snoozes it until exactly its `not_after`
- **THEN** the outcome for the record is `after_expiry`, and its `not_before` does not change

#### Scenario: Snooze past the expiry

- **GIVEN** the caller owns a record with `not_after` in two hours
- **WHEN** the caller snoozes it until three hours from now
- **THEN** the outcome for the record is `after_expiry`, and its `not_before` does not change

#### Scenario: Snooze an expired record

- **GIVEN** the caller owns a record whose `not_after` passed
- **WHEN** the caller snoozes it until one hour from now
- **THEN** the outcome for the record is `after_expiry`

### Requirement: Snooze acts only on a due, live record

IF the owner snoozes a record that is not due now, or that is archived or superseded, THEN the
outcome SHALL be `not_due` and the record SHALL NOT change.

#### Scenario: Snooze a record that is not due yet

- **GIVEN** the caller owns a record with `not_before` in seven days and no `not_after`
- **WHEN** the caller snoozes it until one hour from now
- **THEN** the outcome for the record is `not_due`, and its `not_before` does not change

#### Scenario: Snooze an archived record

- **GIVEN** the caller owns an archived record that its window makes `revealed`
- **WHEN** the caller snoozes it until one hour from now
- **THEN** the outcome for the record is `not_due`, and its `not_before` does not change

### Requirement: A failed snooze keeps no old mark

IF a snooze fails part way, THEN the record SHALL NOT keep an acknowledged kind or a noticed kind
from before the snooze.

#### Scenario: The move of the reveal time fails

- **GIVEN** the caller acknowledged a revealed record
- **WHEN** the caller snoozes it, and the write of `not_before` fails
- **THEN** the call fails, and the record holds no acknowledged kind and no noticed kind

### Requirement: Done ends the due state

WHEN the owner marks a windowed record done, the server SHALL stamp `due_done_at`. The due read
SHALL never hold the record again. Recall, `get_memory` and `prune-expired` SHALL treat the
record as before.

#### Scenario: Done handoff

- **GIVEN** the caller owns an expired handoff record
- **WHEN** the caller marks it done
- **THEN** `list_due` with `include_acknowledged` true never holds it again
- **AND** `get_memory` returns it with `due_done_at` set

#### Scenario: Done before the reveal

- **GIVEN** the caller owns a record with `not_before` in one day
- **WHEN** the caller marks it done and the day passes
- **THEN** `list_due` does not hold the record, and `search_memory` can return it

### Requirement: mark_due reports one outcome per id

`mark_due` SHALL take `ids` (1 to 1000, each a full UUID or `short_id`), an `action` and, for
snooze, `until`. It SHALL return one outcome per id in the given order. The outcomes SHALL be
`acknowledged`, `already_acknowledged`, `snoozed`, `done`, `already_done`, `not_due`,
`after_expiry` and `not_found`.

#### Scenario: Mixed batch

- **GIVEN** the caller owns a revealed record R1 and a record R2 with no window, and caller B owns a due record R3
- **WHEN** the caller sends `mark_due` with `action` `acknowledge` and `ids` R1, R2, R3
- **THEN** the outcomes are `acknowledged`, `not_due` and `not_found`, in that order

#### Scenario: Acknowledge twice

- **GIVEN** the caller acknowledged a revealed record
- **WHEN** the caller acknowledges it again
- **THEN** the outcome is `already_acknowledged`

#### Scenario: Done twice

- **GIVEN** the caller marked a record done
- **WHEN** the caller marks it done again
- **THEN** the outcome is `already_done`

#### Scenario: A record of another caller does not leak its id

- **GIVEN** caller B owns a record with short id S
- **WHEN** the caller sends `mark_due` with `ids` S
- **THEN** the outcome is `not_found` and the result does not carry the UUID of the record

### Requirement: The owner verbs change only their own keys

`mark_due` SHALL NOT change `content`, `summary`, `tags`, `scope`, `visibility`, `not_after`,
`archived_at` or `superseded_by`. Acknowledge SHALL write only `due_ack_kind` and `due_ack_at`.
Done SHALL write only `due_done_at`. Snooze SHALL write `not_before` and clear the four
acknowledged and noticed keys.

#### Scenario: Done survives an update

- **GIVEN** the caller marked a record done
- **WHEN** the caller changes its content and tags with `update_memory`
- **THEN** `list_due` with `include_acknowledged` true does not hold the record, and `get_memory` shows `due_done_at` unchanged

#### Scenario: Acknowledge keeps the content

- **GIVEN** the caller owns a revealed record
- **WHEN** the caller acknowledges it
- **THEN** every payload key except `due_ack_kind` and `due_ack_at` is the same as before

### Requirement: Invalid mark_due calls are rejected

`mark_due` SHALL reject a bad argument with the standard envelope and change nothing. Each
rejection SHALL name its field and hint code, as the scenarios state.

#### Scenario: No ids

- **WHEN** the caller sends `mark_due` with empty `ids`
- **THEN** the call fails with `field=ids hint=required`

#### Scenario: Too many ids

- **WHEN** the caller sends `mark_due` with 1001 ids
- **THEN** the call fails with `field=ids hint=out_of_range`

#### Scenario: Unknown action

- **WHEN** the caller sends `mark_due` with `action` `dismiss`
- **THEN** the call fails with `field=action hint=enum`

#### Scenario: Snooze without a time

- **WHEN** the caller sends `mark_due` with `action` `snooze` and no `until`
- **THEN** the call fails with `field=until hint=conditional_required`

#### Scenario: A time on another action

- **WHEN** the caller sends `mark_due` with `action` `done` and an `until`
- **THEN** the call fails with `field=until hint=not_applicable`

#### Scenario: A malformed time

- **WHEN** the caller sends `mark_due` with `action` `snooze` and `until` `tomorrow`
- **THEN** the call fails with `field=until hint=format`

#### Scenario: A time equal to now

- **WHEN** the caller sends `mark_due` with `action` `snooze` and `until` equal to now
- **THEN** the call fails with `field=until hint=ordering`

#### Scenario: A time in the past

- **WHEN** the caller sends `mark_due` with `action` `snooze` and `until` one minute ago
- **THEN** the call fails with `field=until hint=ordering`, and no record changes

### Requirement: The due job notices each due record once per kind

WHILE the worker runs the due job, each record that becomes due SHALL carry `due_noticed_kind`
equal to its kind within one `ENGRAM_DUE_INTERVAL`. A run SHALL write nothing to a record that
already carries its current kind. A done, archived or superseded record SHALL get no stamp.

#### Scenario: Noticed within one interval

- **GIVEN** the due interval is one minute and a record's `not_before` passes
- **WHEN** one minute and the time of one run go by
- **THEN** the record carries `due_noticed_kind` `revealed` and a `due_noticed_at` at or after its `not_before`

#### Scenario: A second run writes nothing

- **GIVEN** a run noticed every due record and no record changed after it
- **WHEN** the due job runs again
- **THEN** the run writes no record

#### Scenario: A new kind is noticed

- **GIVEN** a record carries `due_noticed_kind` `revealed`, and its `not_after` enters the lead
- **WHEN** the due job runs
- **THEN** the record carries `due_noticed_kind` `expiring`

#### Scenario: An acknowledged record is still noticed

- **GIVEN** the owner acknowledged a record as `expiring` before the job ran
- **WHEN** the due job runs
- **THEN** the record carries `due_noticed_kind` `expiring`, and its `due_ack_kind` does not change

### Requirement: The Connect lane matches the MCP lane

`ListDue` SHALL return the same records and fields as `list_due` for the same caller and
arguments. `MarkDue` SHALL return the same outcomes as `mark_due`. `MarkDue` SHALL require the
CSRF token on the cookie lane, as other Connect writes do.

#### Scenario: Same due records on both lanes

- **GIVEN** the caller owns three due records
- **WHEN** the caller calls `list_due` and `ListDue` with the same arguments
- **THEN** both return the same ids, kinds and `due_at` values in the same order

#### Scenario: Cookie write without the CSRF token

- **WHEN** a cookie-authenticated browser calls `MarkDue` without the CSRF token
- **THEN** the call is refused and no record changes
