# mcp-consent-elicitation Specification

## Purpose

Before a consent-gated MCP tool archives, restores or deletes records, the server asks the user
through an elicitation form. This capability also defines which answers count as consent.

## Requirements

### Requirement: Consent-gated tools ask the user before they mutate

This requirement covers `archive_memory`, `restore_memory`, `delete_memory` and `delete_all`.
If the calling client declares form elicitation, each SHALL ask the user through one form. The
server SHALL change nothing before the user accepts the form.

#### Scenario: archive_memory asks first

- **WHEN** a client that declares form elicitation calls `archive_memory` for two records the caller owns
- **THEN** the server sends one form request before it writes, and both records stay unarchived until the user accepts

#### Scenario: delete_all asks first

- **WHEN** a client that declares form elicitation calls `delete_all` for a scope that holds records the caller owns
- **THEN** the server sends one form request before it deletes, and every record in the scope still exists until the user accepts

#### Scenario: delete_memory asks first

- **WHEN** a client that declares form elicitation calls `delete_memory` for a record the caller owns
- **THEN** the server sends one form request, and the record still exists until the user accepts

#### Scenario: restore_memory asks first

- **WHEN** a client that declares form elicitation calls `restore_memory` for an archived record the caller owns
- **THEN** the server sends one form request, and the record stays archived until the user accepts

### Requirement: The form names what the call changes

The form message SHALL name each record that the call will change, by `short_id` and summary, for
`archive_memory`, `restore_memory` and `delete_memory`. For `delete_all` it SHALL name the scope.
The form SHALL never name a record that the caller does not own, including another caller's
`shared` record. The form lists at most 20 records and then says how many
more there are.

#### Scenario: Archive form lists only the caller's records that change

- **WHEN** a caller calls `archive_memory` with one owned unarchived record, one owned archived record and one id that another caller owns
- **THEN** the form names only the owned unarchived record, by its `short_id` and summary

#### Scenario: Archive form leaves out another caller's shared record

- **WHEN** a caller calls `archive_memory` with one owned unarchived record and one `shared` record that another caller owns
- **THEN** the form names only the owned record, and the shared record's `short_id` and summary do not appear

#### Scenario: delete_all form names the scope

- **WHEN** a caller calls `delete_all` for scope `repo:example`
- **THEN** the form message names `repo:example`

### Requirement: An accepted form runs the call unchanged

If the user accepts the form, the call SHALL produce its effect and its result as
it does today without a form.

#### Scenario: Accepted archive

- **WHEN** the user accepts the form for an `archive_memory` call with two owned unarchived ids
- **THEN** both records are archived, and the result carries the outcome `archived` for each id in the caller's order

#### Scenario: Accepted delete_all

- **WHEN** the user accepts the form for a `delete_all` call
- **THEN** the caller's records in the scope are deleted, another caller's records in the scope remain, and the result is `scope cleared`

### Requirement: A declined or cancelled form changes nothing

When the user declines or cancels the form, the server SHALL change no record. The call SHALL fail with `hint=consent_declined`, naming the tool's target field. A retry that carries
a decline or cancel SHALL fail this way even when the request state, the client capabilities or the
records no longer match the form.

#### Scenario: Declined archive

- **WHEN** the user declines the form for an `archive_memory` call
- **THEN** no record changes, and the call fails with `field=ids hint=consent_declined`

#### Scenario: Cancelled delete_all

- **WHEN** the user cancels the form for a `delete_all` call
- **THEN** no record changes, and the call fails with `field=scope hint=consent_declined`

#### Scenario: Declined delete_memory

- **WHEN** the user declines the form for a `delete_memory` call
- **THEN** the record still exists, and the call fails with `field=id hint=consent_declined`

#### Scenario: Declined restore_memory

- **WHEN** the user declines the form for a `restore_memory` call
- **THEN** no record changes, and the call fails with `field=ids hint=consent_declined`

#### Scenario: Cancel after the form expired

- **WHEN** a client retries `delete_all` with a cancel answer after the request expired
- **THEN** no record changes, and the call fails with `field=scope hint=consent_declined`

#### Scenario: Decline from a retry without the capability

- **WHEN** a client retries `delete_memory` with a decline answer and declares no elicitation
- **THEN** the record still exists, and the call fails with `field=id hint=consent_declined`

### Requirement: A call that changes nothing shows no form

When a consent-gated call changes no record, the server SHALL send no form and SHALL return the
result that the call returns today. It SHALL NOT run the write.

#### Scenario: Every id is not found

- **WHEN** a caller calls `archive_memory` with only ids that do not exist or that another caller owns
- **THEN** the server sends no form, and the result carries `not_found` for each id

#### Scenario: Every id is already archived

- **WHEN** a caller calls `archive_memory` with only owned ids that are already archived
- **THEN** the server sends no form, and the result carries `already_archived` for each id

#### Scenario: delete_memory for a record the caller does not own

- **WHEN** a caller calls `delete_memory` for a record that another caller owns
- **THEN** the server sends no form, and the call fails as it does today, with no sign that the record exists

#### Scenario: delete_memory for another caller's shared record

- **WHEN** a caller calls `delete_memory` for a `shared` record that another caller owns
- **THEN** the server sends no form, and the call fails as it does today

#### Scenario: delete_all on a scope with no owned record

- **WHEN** a caller calls `delete_all` for a scope that holds no record the caller owns
- **THEN** the server sends no form, and the result is the result that the call returns today

### Requirement: A client without form elicitation keeps today's behavior

If the calling client does not declare form elicitation, the four tools SHALL run without a form.
Each SHALL produce its effect and its result as it does today.

#### Scenario: Client without elicitation archives

- **WHEN** a client that declares no elicitation capability calls `archive_memory` for an owned unarchived record
- **THEN** the server sends no form, and the record is archived as today

#### Scenario: Client with only URL elicitation deletes

- **WHEN** a client that declares URL elicitation but not form elicitation calls `delete_memory` for an owned record
- **THEN** the server sends no form, and the record is deleted as today

#### Scenario: Client with an empty elicitation object

- **WHEN** a client that declares elicitation as an empty object calls `archive_memory` for an owned unarchived record
- **THEN** the server treats the client as form-capable and sends one form request before it writes

### Requirement: Only an answer to the server's own request counts as consent

An answer counts as consent if it answers a request that the server issued less than ten
minutes before. That request must be for the same tool, the same caller and the same arguments. For any
other answer except a decline or cancel, the server SHALL change nothing and SHALL send a new
form request.

#### Scenario: Answer without a server request

- **WHEN** a client calls `delete_all` on protocol 2026-07-28 and includes an accepting input response but no request state
- **THEN** no record changes, and the server sends a new form request

#### Scenario: Request state from a different call

- **WHEN** a client retries `delete_memory` for record B with the request state and accepted answer that the server issued for record A
- **THEN** record B still exists, and the server sends a new form request for record B

#### Scenario: Request state from another caller

- **WHEN** caller Y retries `archive_memory` with the request state and accepted answer that the server issued to caller X
- **THEN** no record changes, and the server sends a new form request to caller Y

#### Scenario: Request state just inside its lifetime

- **WHEN** a client retries `restore_memory` with an accepted answer one second before ten minutes pass after the server issued the request
- **THEN** the record is restored

#### Scenario: Expired request state

- **WHEN** a client retries `restore_memory` with an accepted answer one second after ten minutes pass after the server issued the request
- **THEN** no record changes, and the server sends a new form request

### Requirement: A changed record set voids the answer

An answer counts only while the call would change the same set of records as when the server built
the form. If the set differs, the server SHALL change nothing. It SHALL send a new form, or on a
legacy session fail the call with `hint=consent_declined`.

#### Scenario: Records changed since the form

- **WHEN** a caller gets a form for `archive_memory`, another record of the call stops being archived, and the caller then retries with an accepting answer
- **THEN** no record changes, and the server sends a new form that covers both records

#### Scenario: delete_all scope changed since the form

- **WHEN** one owned record leaves the scope and another arrives while a `delete_all` form is open, and the caller then accepts
- **THEN** no record is deleted, and the server sends a new form

#### Scenario: Declined after the records stopped changing

- **WHEN** a caller declines a `restore_memory` form after the named record was already restored
- **THEN** the call fails with `field=ids hint=consent_declined`

#### Scenario: Legacy session sees the records change

- **WHEN** the set of records changes while a legacy session client holds the form open, and the client then accepts
- **THEN** no record changes, and the call fails with `hint=consent_declined`

### Requirement: Consent works on both protocol generations

The consent gate SHALL apply to a 2026-07-28 request and to a legacy session request. On 2026-07-28,
the server SHALL return the form as an input-required result. On a legacy session, the server
SHALL send the form as an `elicitation/create` request during the call.

#### Scenario: 2026-07-28 call gets an input-required result

- **WHEN** a client that declares form elicitation in its request `_meta` calls `archive_memory` with `Mcp-Protocol-Version: 2026-07-28`
- **THEN** the result has `resultType` `input_required`, one form request and a request state, and no record changes

#### Scenario: Legacy session gets an elicitation request

- **WHEN** a client whose legacy `initialize` declared form elicitation calls `archive_memory` on its session
- **THEN** the server sends `elicitation/create` before it writes, and the tool call completes after the client answers

#### Scenario: Legacy session answers after expiry

- **WHEN** a legacy session client answers the `elicitation/create` request after the request state expired
- **THEN** no record changes, and the call fails with `hint=consent_declined` rather than an empty success result

#### Scenario: Legacy initialize that asks for the current version

- **WHEN** a client sends `initialize` asking for 2026-07-28 and the records of its call change while the form is open
- **THEN** it gets one form, and the call fails with `hint=consent_declined`

### Requirement: No sequence of calls mutates without consent

Take any sequence of consent-gated calls and answers from clients that declare form elicitation.
The records that changed SHALL be the records named by the calls with accepted forms. This holds for archived, superseded, expired and scheduled records, and
for records that the caller does not own, which never change.

#### Scenario: Mixed answers over many calls

- **WHEN** a caller makes a sequence of `archive_memory`, `restore_memory`, `delete_memory` and `delete_all` calls whose forms are accepted, declined, cancelled, forged or unanswered
- **THEN** after the sequence, the store differs from its start only by the effects of the accepted calls, read by id with `get_memory` so that recall-hidden records count
