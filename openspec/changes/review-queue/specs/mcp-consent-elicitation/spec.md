# Spec Delta

## ADDED Requirements

### Requirement: The review form binds proposal ids and record versions

The `review` tool SHALL use the signed request state of the consent gate. The state SHALL bind
the tool, the caller, the arguments, the proposal ids and the `version` of each record of each
proposal. An answer SHALL count only while the server computes the same proposals with the same
versions.

#### Scenario: An accepted answer to a current state

- **GIVEN** the server sent a `review` form for proposals P1 and P2, and no record changed
- **WHEN** the client sends an accepting answer with the issued state within ten minutes
- **THEN** the server runs the choices of the answer

#### Scenario: A changed record voids the answer

- **GIVEN** the server sent a `review` form for proposal P1, and a record of P1 then changed
- **WHEN** the client sends an accepting answer with the issued state
- **THEN** the server changes nothing and sends a new form for the current proposals

#### Scenario: A changed record on a legacy session

- **GIVEN** a legacy session, and a record of a proposal in the form changed before the answer
- **WHEN** the client answers the form
- **THEN** the server changes nothing, and the call fails with `field=proposal_ids hint=consent_declined`

#### Scenario: An expired state

- **GIVEN** the server sent a `review` form eleven minutes ago
- **WHEN** the client sends an accepting answer with that state
- **THEN** the server changes nothing and sends a new form

### Requirement: The review form names only the caller's records

The `review` form message SHALL name each record of each selected proposal by `short_id` and
summary, with the action of the proposal. It SHALL never name a record that the caller does not
own. Each choice SHALL carry the values `approve`, `dismiss` and `skip`, with default `skip`.

#### Scenario: The form lists the records and the action

- **GIVEN** the caller has an `expired` proposal for record R
- **WHEN** the server sends the `review` form
- **THEN** the message names the short id and the summary of R and the action `delete_memory`

#### Scenario: Caller text cannot add lines to the form

- **GIVEN** the summary of a record in a proposal holds a line break and a control character
- **WHEN** the server sends the `review` form
- **THEN** that summary takes exactly one line of the message, with no control character
