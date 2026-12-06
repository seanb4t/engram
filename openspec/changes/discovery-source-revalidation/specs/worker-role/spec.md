# Spec Delta

## MODIFIED Requirements

### Requirement: The worker runs only the jobs that the operator enables

`engram worker` SHALL run each job that `ENGRAM_WORKER_JOBS` names, and no other job. The
accepted job names are `due` and `revalidate`. IF the setting is empty or names an unknown job,
THEN the command SHALL exit 2 before any store call. Its stderr SHALL name `ENGRAM_WORKER_JOBS`.

#### Scenario: The due job is enabled

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due` and `worker.due` is on
- **WHEN** `engram worker` starts and the store is reachable
- **THEN** the worker runs the due detection job on its interval

#### Scenario: The revalidation job is enabled

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due,revalidate`, `ENGRAM_EGRESS_ALLOWED_HOSTS` is `pkg.go.dev`, and `worker.due` and `worker.revalidate` are on
- **WHEN** `engram worker` starts and the store is reachable
- **THEN** the worker runs the due detection job on `ENGRAM_DUE_INTERVAL` and the revalidation job on `ENGRAM_REVALIDATE_INTERVAL`

#### Scenario: No job is enabled

- **WHEN** `engram worker` starts with `ENGRAM_WORKER_JOBS` empty
- **THEN** the command exits 2, its stderr names `ENGRAM_WORKER_JOBS`, and it makes no store call

#### Scenario: An unknown job name

- **WHEN** `engram worker` starts with `ENGRAM_WORKER_JOBS` equal to `due,sweep`
- **THEN** the command exits 2 and its stderr names `ENGRAM_WORKER_JOBS` and `sweep`

### Requirement: A named job runs only while its flag is on

A job that `ENGRAM_WORKER_JOBS` names SHALL run only while its feature flag resolves to on. The
flag of the due job is `worker.due`, and the flag of the revalidation job is `worker.revalidate`.
Each flag has the default off. The worker SHALL read the flag of a job at the start of each run
of that job. WHILE the flag resolves to off, a run SHALL make no store call. The worker SHALL
count that run with the outcome `disabled` and SHALL keep running.

#### Scenario: The flag is off by default

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due`, `ENGRAM_FLAGS` is empty, and a record of a caller is due and not noticed
- **WHEN** the worker runs for three intervals
- **THEN** the record carries no `due_noticed_kind` key, the worker still answers `GET /livez` with HTTP 200, and each run counts with the outcome `disabled`

#### Scenario: The flag turns off while the worker runs

- **GIVEN** the due job runs with `worker.due` on
- **WHEN** the flag provider turns `worker.due` off
- **THEN** the next run makes no store call, and the process keeps running

#### Scenario: Each job reads its own flag

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due,revalidate`, `worker.due` is on and `worker.revalidate` is off
- **WHEN** the worker runs for three intervals of each job
- **THEN** each due run counts with the outcome `ok`, and each revalidation run counts with the outcome `disabled` and makes no store call

### Requirement: A job writes only server-owned fields

A job SHALL write only the keys of its own allowlist. The allowlist of the due job is
`due_noticed_kind` and `due_noticed_at`. The allowlist of the revalidation job is `url_pins`,
`stale_at`, `stale_reason`, `revalidate_requested_at` and `revalidated_at`. A job SHALL NOT
change any other payload key. A job SHALL NOT create, supersede, archive, restore or delete a record. This
limit SHALL hold for every value of every setting and every feature flag.

#### Scenario: A due job run leaves every other key as it was

- **GIVEN** the store holds records of two owners: due, pending, archived, superseded, and with no window
- **WHEN** the due job runs
- **THEN** each record keeps every key outside the allowlist byte for byte
- **AND** the store holds the same set of record ids

#### Scenario: An expired handoff is neither pruned nor archived

- **GIVEN** a record tagged `handoff` whose `not_after` passed
- **WHEN** the due job runs
- **THEN** the record still exists with no `archived_at` and no `superseded_by`
- **AND** it carries `due_noticed_kind` equal to `expired`

#### Scenario: A revalidation job run leaves every other key as it was

- **GIVEN** the store holds marked notes of two owners whose sources changed, went away or did not answer, and records with no mark
- **WHEN** the revalidation job runs
- **THEN** each record keeps every key outside the revalidation allowlist byte for byte
- **AND** the store holds the same set of record ids

#### Scenario: A job cannot write a key of another job

- **WHEN** the revalidation job asks its job store to write `due_noticed_kind`
- **THEN** the write fails before it reaches the store, and the record does not change
