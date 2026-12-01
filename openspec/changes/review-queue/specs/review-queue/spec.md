# Spec Delta

## Purpose

The review queue lists grooming proposals for the records of one caller. Each proposal carries
its evidence. The `review` form turns an approval into a call of an existing write verb. The queue
adds no new path that writes record content.

## ADDED Requirements

### Requirement: The proposal read lists proposals for the caller's own records

The server SHALL offer `list_review_proposals` on MCP and `ListReviewProposals` on Connect. Both
SHALL return the same proposals for the same caller, arguments and store state. Each proposal
SHALL name only records that the caller owns. A `shared` record of another owner SHALL never
appear in a proposal, as a target or as evidence.

#### Scenario: The owner sees a proposal for an own record

- **GIVEN** the caller owns a record whose `not_after` passed one day ago
- **WHEN** the caller calls `list_review_proposals`
- **THEN** the result holds a proposal with detector `expired` that names that record

#### Scenario: A shared record of another owner never appears

- **GIVEN** caller A owns a `shared` record whose `not_after` passed, and authenticated caller B owns no record
- **WHEN** caller B calls `list_review_proposals`
- **THEN** the result holds no proposal

#### Scenario: An anonymous caller sees only the anonymous bucket

- **GIVEN** authentication is disabled, and a record with a non-empty `owner` is expired and `shared`
- **WHEN** an anonymous caller calls `list_review_proposals`
- **THEN** no proposal names that record

#### Scenario: MCP and Connect agree

- **GIVEN** a store state with proposals from three detectors
- **WHEN** the same caller calls `list_review_proposals` and `ListReviewProposals` with the same arguments
- **THEN** both return the same proposal ids in the same order

### Requirement: A proposal carries its evidence, its record versions and an expiry

Each proposal SHALL carry `id`, `detector`, `action`, `records` and `evidence`. Each entry of
`records` SHALL carry `id`, `short_id`, `summary` and `version`. WHEN the content, summary, tags,
scope, category, visibility, window, supersession or archive state of a record changes, its
`version` SHALL change. `expires_at` SHALL be no later than the read time plus the proposal expiry.

#### Scenario: Fields of a proposal

- **WHEN** a read returns a proposal
- **THEN** the proposal has `id`, `detector`, `action`, `records`, `evidence` and `expires_at`
- **AND** each record entry has `id`, `short_id`, `summary` and `version`

#### Scenario: An update changes the version and the proposal id

- **GIVEN** a read returned a proposal P for a record R
- **WHEN** the owner changes the tags of R with `update_memory` and reads again
- **THEN** the entry for R carries a new `version`
- **AND** each proposal for R carries an id other than the id of P

#### Scenario: A recall does not change the version

- **GIVEN** a read returned a proposal for a record R
- **WHEN** the owner fetches R with `get_memory` and reads again
- **THEN** the proposal carries the same id and the same `version` for R

### Requirement: Detectors use no model

The proposals of a read SHALL depend only on stored records, stored vectors, the settings and the
facts in the request. A decision provider, a summarizer or an embedder call SHALL never add,
remove or reorder a proposal.

#### Scenario: A configured decision provider changes nothing

- **GIVEN** a store state and a read with the decision provider unset
- **WHEN** the operator sets `ENGRAM_DECISIONS_PROVIDER` and the caller reads again with the same arguments
- **THEN** the result holds the same proposal ids in the same order

### Requirement: Detectors read only recall-visible records, except the expired detector

Every detector except `expired` SHALL read only records that `search_memory` shows the owner. An archived, superseded, expired or scheduled record SHALL never be a target or evidence
of those detectors. The `expired` detector SHALL read only expired records that are not archived
and not superseded.

#### Scenario: An archived record is not a target

- **GIVEN** an archived record of the caller names an older own record after the word "supersedes"
- **WHEN** the caller reads proposals
- **THEN** no proposal names the newer record

#### Scenario: A superseded predecessor is not proposed again

- **GIVEN** record B names record A after the word "supersedes", and A already carries `superseded_by`
- **WHEN** the caller reads proposals
- **THEN** no `named_predecessor` proposal names A

#### Scenario: A scheduled record is not a target

- **GIVEN** a scheduled record of the caller names an older own record after the word "replaces"
- **WHEN** the caller reads proposals
- **THEN** no proposal names the scheduled record

#### Scenario: An archived expired record is not proposed

- **GIVEN** the caller owns a record whose `not_after` passed and which is archived
- **WHEN** the caller reads proposals
- **THEN** no `expired` proposal names it

### Requirement: The expired detector proposes a delete

WHEN an owned record has a `not_after` before the read time, the server SHALL propose
`delete_memory` for it with detector `expired`. The evidence SHALL carry `not_after`. WHEN the
record carries the tag `handoff`, the evidence SHALL also carry `handoff` equal to true.

#### Scenario: An expired handoff

- **GIVEN** the caller owns a record tagged `handoff` whose `not_after` passed two days ago
- **WHEN** the caller reads proposals
- **THEN** a proposal with detector `expired` and action `delete_memory` names it, with `handoff` true in its evidence

#### Scenario: A record inside its window is not proposed

- **GIVEN** the caller owns a record whose `not_after` is one hour after the read
- **WHEN** the caller reads proposals
- **THEN** no `expired` proposal names it

### Requirement: The named predecessor detector proposes a supersede

A newer owned record B can name an older owned record A by short id or UUID. WHEN B names A next
to a predecessor cue word, or B carries a tag `<cue>-<short id of A>`, the server SHALL propose
`supersede_memory`. The new record SHALL take the fields of B and supersede both A and B.

#### Scenario: A predecessor named in prose

- **GIVEN** record A is older than record B, both owned, and B says "This supersedes" followed by the short id of A
- **WHEN** the caller reads proposals
- **THEN** a `named_predecessor` proposal names A and B, with action `supersede_memory` and the matched sentence in its evidence

#### Scenario: A predecessor named in a link tag

- **GIVEN** record B carries the tag `replaces-` followed by the short id of an older owned record A
- **WHEN** the caller reads proposals
- **THEN** a `named_predecessor` proposal names A and B, with the tag in its evidence

#### Scenario: A plain mention is not a predecessor

- **GIVEN** record B names the short id of an older owned record A after the words "see also", with no cue word in that sentence
- **WHEN** the caller reads proposals
- **THEN** no `named_predecessor` proposal names A and B

#### Scenario: A newer record is not a predecessor

- **GIVEN** record A names the short id of record B after the word "supersedes", and B was created after A
- **WHEN** the caller reads proposals
- **THEN** no `named_predecessor` proposal names A and B

#### Scenario: A link tag with another relation is not a proposal

- **GIVEN** record B carries the tag `relates-` followed by the short id of an older owned record A
- **WHEN** the caller reads proposals
- **THEN** no proposal names A and B

### Requirement: The scope twin detector proposes a move to the full-id scope

A short-name scope is `repo:<name>` with no `/` in `<name>`. Its twin is a scope of the caller
of the form `repo:<host>/<path>` whose last path segment is `<name>`. WHEN a short-name scope has
exactly one twin, the server SHALL propose a `scope_twin` move for each owned record in it. The
move is a `supersede_memory` into the twin. The new record SHALL keep every other field.

#### Scenario: A short-name record with one twin

- **GIVEN** the caller owns records in `repo:widget` and in `repo:github.com/acme/widget`
- **WHEN** the caller reads proposals
- **THEN** each record in `repo:widget` has a `scope_twin` proposal whose evidence names `repo:github.com/acme/widget`

#### Scenario: Two candidate twins give no proposal

- **GIVEN** the caller owns records in `repo:widget`, `repo:github.com/acme/widget` and `repo:gitlab.com/acme/widget`
- **WHEN** the caller reads proposals
- **THEN** no `scope_twin` proposal names a record in `repo:widget`

#### Scenario: A workspace overlay is not a short-name scope

- **GIVEN** the caller owns records in `repo:github.com/acme/widget:ws:feature`
- **WHEN** the caller reads proposals
- **THEN** no `scope_twin` proposal names them

### Requirement: The rule twin detector proposes an archive of the memory twin

A memory twin is an owned record of a curated category other than rule. WHEN an owned rule and a
twin score at the rule twin floor or above, the server SHALL propose a `rule_twin` archive. The
score is the cosine similarity of the stored vectors. The action is `archive_memory` on the twin. The evidence SHALL carry the
score and the rule.

#### Scenario: A memory that restates a rule

- **GIVEN** the caller owns a rule and a memory whose stored vectors score 0.97, and the floor is 0.95
- **WHEN** the caller reads proposals
- **THEN** a `rule_twin` proposal names both, with action `archive_memory` on the memory and score 0.97 in its evidence

#### Scenario: A score below the floor gives no proposal

- **GIVEN** the caller owns a rule and a memory whose stored vectors score 0.90, and the floor is 0.95
- **WHEN** the caller reads proposals
- **THEN** no `rule_twin` proposal names them

### Requirement: The rule copy detector runs only where the user rule tier exists

Rule copies are owned rules in two or more rule scopes with equal content after whitespace and
case folding. WHERE the user rule scope of the `user-scope-tier` change exists, the server SHALL
propose a `rule_copies` merge. The merge is a `store_rule` into that scope, then `delete_memory`
of each copy. WHERE
that tier does not exist, the detector SHALL emit nothing.

#### Scenario: The same rule in two repositories

- **GIVEN** the user rule tier exists and the caller owns rules with equal folded content in two `rule:repo:` scopes
- **WHEN** the caller reads proposals
- **THEN** one `rule_copies` proposal names both rules and both scopes

#### Scenario: No user tier, no proposal

- **GIVEN** the user rule tier does not exist and the caller owns rules with equal folded content in two `rule:repo:` scopes
- **WHEN** the caller reads proposals
- **THEN** no `rule_copies` proposal is in the result

### Requirement: A stale pull request becomes a proposal only with a client fact

An owned record older than the pull request age can state an open pull request. WHEN no fact
names that reference, the read SHALL list the record and the reference under `needs_facts`. WHEN the request
carries a fact that marks that reference `merged` or `closed`, the server SHALL propose
`archive_memory` with detector `stale_pull_request`.

#### Scenario: No fact, no proposal

- **GIVEN** the caller owns a 40-day-old record that says "PR #12 is open"
- **WHEN** the caller reads proposals with no facts
- **THEN** no proposal names it, and `needs_facts` holds the record id and the reference `#12`

#### Scenario: A merged fact makes a proposal

- **GIVEN** the same record
- **WHEN** the caller reads proposals with a fact that marks `#12` as `merged`
- **THEN** a `stale_pull_request` proposal names it with action `archive_memory`, and its evidence marks the state as client-supplied

#### Scenario: An open fact makes no proposal

- **WHEN** the caller reads proposals with a fact that marks `#12` as `open`
- **THEN** no proposal names the record, and `needs_facts` does not list it

#### Scenario: A young record is not listed

- **GIVEN** the caller owns a 5-day-old record that says "PR #12 is open"
- **WHEN** the caller reads proposals
- **THEN** neither the proposals nor `needs_facts` name it

#### Scenario: An unknown state is rejected

- **WHEN** the caller sends a fact whose state is `pending`
- **THEN** the call fails with `field=facts.pull_requests.state hint=enum`, and nothing is returned

### Requirement: The queue is capped and ordered

A read SHALL return at most `limit` proposals, in a fixed order by detector, then oldest record,
then proposal id. `limit` SHALL default to the queue cap. The result SHALL carry `more`, the count
of proposals past the returned ones. A `limit` above the cap SHALL be rejected.

#### Scenario: More proposals than the limit

- **GIVEN** the caller owns 60 expired records and the cap is 50
- **WHEN** the caller reads proposals with no `limit`
- **THEN** the result holds 50 proposals and `more` is 10

#### Scenario: A limit above the cap

- **GIVEN** the cap is 50
- **WHEN** the caller reads proposals with `limit` 51
- **THEN** the call fails with `field=limit hint=out_of_range`

#### Scenario: A zero limit

- **WHEN** the caller reads proposals with `limit` 0
- **THEN** the call fails with `field=limit hint=out_of_range`

### Requirement: A dismissed proposal stays dismissed until a record changes

After a dismissal of proposal P, a read SHALL NOT return P. WHEN the `version` of any record of P
changes, the read SHALL compute the proposal again. A dismissal SHALL change no content, no
`version` and no recall result.

#### Scenario: A dismissal hides the proposal

- **GIVEN** a read returned proposal P
- **WHEN** the owner dismisses P and reads again
- **THEN** the result does not hold P, and `more` does not count it

#### Scenario: A record change brings the proposal back

- **GIVEN** the owner dismissed a `rule_twin` proposal P
- **WHEN** the owner changes the content of the memory twin with `update_memory`, the twin still scores above the floor, and the owner reads again
- **THEN** the result holds a `rule_twin` proposal for the same records with an id other than the id of P

#### Scenario: A dismissal does not change recall

- **GIVEN** the owner dismissed a proposal for record R
- **WHEN** the owner calls `search_memory` and `get_memory` for R
- **THEN** both return R as they did before the dismissal, with the same `version`

### Requirement: Dismissal reports one outcome per proposal id

`DismissReviewProposals` and `engram review dismiss` SHALL take 1 to 50 proposal ids. They SHALL
return one outcome per id in the given order: `dismissed`, `already_dismissed` or `not_found`. An
id that the current state does not produce for the caller SHALL read `not_found`.

#### Scenario: A stale id reads not found

- **GIVEN** a read returned proposal P for record R, and the owner then changed R
- **WHEN** the owner dismisses P
- **THEN** the outcome for P is `not_found`, and nothing is written

#### Scenario: An id of another caller reads not found

- **GIVEN** caller A holds the id of a proposal for a record of A
- **WHEN** caller B dismisses that id
- **THEN** the outcome is `not_found`, and the record of A is unchanged

#### Scenario: Too many ids

- **WHEN** the caller dismisses 51 ids
- **THEN** the call fails with `field=ids hint=out_of_range`, and nothing is written

### Requirement: The review tool shows up to five proposals in one form

The `review` MCP tool SHALL take optional `proposal_ids` (1 to 5), `limit` (1 to 5, default 5),
`scope` and `facts`. WHEN the client declares form elicitation, the tool SHALL send one form that
names each selected proposal, with one choice per proposal: `approve`, `dismiss` or `skip`.

#### Scenario: A form with three proposals

- **GIVEN** the caller has three proposals and the client declares form elicitation
- **WHEN** the caller calls `review`
- **THEN** the server sends one form with three choices, each with the values `approve`, `dismiss` and `skip`, and default `skip`

#### Scenario: Six proposal ids are rejected

- **WHEN** the caller calls `review` with six `proposal_ids`
- **THEN** the call fails with `field=proposal_ids hint=out_of_range`, and no form is sent

#### Scenario: No proposals, no form

- **GIVEN** the caller has no proposal
- **WHEN** the caller calls `review`
- **THEN** no form is sent, and the result says that the queue is empty

### Requirement: An approval runs the core of the named write verb

WHEN the user accepts the form, the server SHALL run, for each approved proposal, the core of the
verb in its `action` as the caller. It SHALL record a dismissal for each dismissed proposal and do
nothing for a skipped one. The result SHALL hold one outcome per proposal, with the result of the
verb.

#### Scenario: Approve an expired record

- **GIVEN** the form names an `expired` proposal for record R and the user picks `approve`
- **WHEN** the client sends the accepted answer
- **THEN** R is deleted, and the outcome for the proposal holds the result that `delete_memory` returns

#### Scenario: Approve a named predecessor

- **GIVEN** the form names a `named_predecessor` proposal for A and B and the user picks `approve`
- **WHEN** the client sends the accepted answer
- **THEN** a new record with the fields of B exists, and A and B both carry `superseded_by` with its id

#### Scenario: One failed verb does not undo the others

- **GIVEN** the form names two proposals, both approved, and the verb of the second fails
- **WHEN** the client sends the accepted answer
- **THEN** the first outcome is `applied`, and the first write stays
- **AND** the second outcome is `failed`, with the field and hint of the verb error

#### Scenario: Skip changes nothing

- **GIVEN** the form names one proposal and the user picks `skip`
- **WHEN** the client sends the accepted answer
- **THEN** no record changes and no dismissal is recorded

### Requirement: The review tool without form elicitation changes nothing

IF the client does not declare form elicitation, THEN the `review` tool SHALL return the selected
proposals with no form. It SHALL change no record and record no dismissal.

#### Scenario: A client with no forms

- **GIVEN** the caller has two proposals and the client declares no elicitation
- **WHEN** the caller calls `review`
- **THEN** the result lists both proposals, and no record changes

### Requirement: The queue never writes without an accepted answer

Take any sequence of proposal reads, `review` calls with answers, and dismissals. The records that
changed SHALL be exactly the records of approved proposals in accepted forms. This
SHALL hold for archived, superseded, expired and scheduled records, and for records of another
owner, which never change.

#### Scenario: Reads write nothing

- **GIVEN** a store state with proposals from every detector
- **WHEN** the caller reads proposals ten times with varied arguments
- **THEN** every record payload and point count is the same as before the reads

#### Scenario: A declined form writes nothing

- **GIVEN** the form names three proposals, all set to `approve`
- **WHEN** the client sends a decline
- **THEN** no record changes, no dismissal is recorded, and the call fails with `field=proposal_ids hint=consent_declined`
