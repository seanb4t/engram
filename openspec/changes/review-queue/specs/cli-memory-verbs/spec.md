# Spec Delta

## ADDED Requirements

### Requirement: engram review lists the proposals and the commands that approve them

`engram review` SHALL call `ListReviewProposals` with optional `--scope`, `--limit` and repeated
`--pr-state <ref>=<state>`. It SHALL render each proposal with its records, its evidence and the
exact `engram` command that runs its action. It SHALL write nothing.

#### Scenario: A proposal with its approve command

- **GIVEN** the caller has an `expired` proposal for record R
- **WHEN** the caller runs `engram review`
- **THEN** the output names R, the evidence and the command `engram delete <short id of R> --apply`

#### Scenario: A pull request fact from a flag

- **GIVEN** the caller owns a 40-day-old record that says "PR #12 is open"
- **WHEN** the caller runs `engram review --pr-state '#12=merged'`
- **THEN** the output holds a `stale_pull_request` proposal for that record

#### Scenario: A bad fact flag

- **WHEN** the caller runs `engram review --pr-state '#12'`
- **THEN** the command fails with exit code 2, and the server receives no request

### Requirement: engram review dismiss dismisses proposals by id

`engram review dismiss <proposal-id>...` SHALL call `DismissReviewProposals` with the ids in the
given order. It SHALL render one outcome per id: `dismissed`, `already_dismissed` or `not_found`.

#### Scenario: Dismiss two proposals

- **GIVEN** the caller has proposals P1 and P2
- **WHEN** the caller runs `engram review dismiss P1 P2`
- **THEN** the output holds `dismissed` for P1 and for P2, in that order

### Requirement: engram duplicates lists near-duplicate pairs

`engram duplicates` SHALL call `ListNearDuplicates` with `--scope` (required unless
`--cross-spine`), optional `--min-score` and `--limit`. It SHALL render each pair with its score.
WHEN the server returns a verdict, it SHALL render the verdict too. It SHALL apply the read rules of
`list_near_duplicates`.

#### Scenario: Pairs with verdicts

- **GIVEN** a decision provider is set and the caller owns two records in scope S that score 0.96
- **WHEN** the caller runs `engram duplicates --scope S`
- **THEN** the output holds the pair with score 0.96 and its verdict

#### Scenario: The operator verb stays unchanged

- **WHEN** an operator runs `engram spine-review consolidate`
- **THEN** it reads the collection with no caller filter, as it does before this change
