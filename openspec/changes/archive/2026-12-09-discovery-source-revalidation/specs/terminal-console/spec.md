# Spec Delta

## MODIFIED Requirements

### Requirement: Rows and detail show derived state in canonical order

Every record the console shows SHALL carry its derived-state words in the canonical order `archived`, `superseded`, `expired`, `stale`, `scheduled`. `expired` SHALL suppress `scheduled`.

#### Scenario: Record that is archived and superseded

- **WHEN** the console shows a record that is both archived and superseded
- **THEN** its state reads `archived superseded`, in that order

#### Scenario: Record that is expired and stale

- **WHEN** the console shows a record whose window closed and that carries `stale_at`
- **THEN** its state reads `expired stale`, in that order, and the row is drawn muted

#### Scenario: Record that is only stale

- **WHEN** the console shows a record whose only derived state is `stale`
- **THEN** its state reads `stale`, and the row is not drawn muted
