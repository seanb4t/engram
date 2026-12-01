# Spec Delta

## Purpose

Defines `engram worker`, the role of the engram binary that runs background jobs. It also
defines the limit that every job keeps and how the worker runs in the Helm chart.

## ADDED Requirements

### Requirement: The worker runs only the jobs that the operator enables

`engram worker` SHALL run each job that `ENGRAM_WORKER_JOBS` names, and no other job. The only
accepted job name is `due`. IF the setting is empty or names an unknown job, THEN the command
SHALL exit 2 before any store call. Its stderr SHALL name `ENGRAM_WORKER_JOBS`.

#### Scenario: The due job is enabled

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due`
- **WHEN** `engram worker` starts and the store is reachable
- **THEN** the worker runs the due detection job on its interval

#### Scenario: No job is enabled

- **WHEN** `engram worker` starts with `ENGRAM_WORKER_JOBS` empty
- **THEN** the command exits 2, its stderr names `ENGRAM_WORKER_JOBS`, and it makes no store call

#### Scenario: An unknown job name

- **WHEN** `engram worker` starts with `ENGRAM_WORKER_JOBS` equal to `due,revalidate`
- **THEN** the command exits 2 and its stderr names `ENGRAM_WORKER_JOBS` and `revalidate`

### Requirement: The server role runs no job

`engram serve` SHALL run no worker job, whatever the value of `ENGRAM_WORKER_JOBS`.

#### Scenario: Serve ignores the job setting

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due` and a record of the caller became due
- **WHEN** `engram serve` runs for longer than one `ENGRAM_DUE_INTERVAL` and no worker runs
- **THEN** the record carries no `due_noticed_kind` key

### Requirement: A job writes only server-owned fields

A job SHALL write only the keys of its own allowlist. The allowlist of the due job is
`due_noticed_kind` and `due_noticed_at`. A job SHALL NOT change any other payload key, such as
`content`, `summary`, `tags`, `not_before` or `not_after`. A job SHALL NOT create, supersede,
archive, restore or delete a record.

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

### Requirement: A job run never overlaps itself

WHILE a run of a job is in progress, the worker SHALL start no second run of the same job. The
worker SHALL skip a tick that falls during a run. The next run SHALL start on the next tick.

#### Scenario: A slow run skips a tick

- **GIVEN** the due job interval is 10 seconds and one run takes 25 seconds
- **WHEN** the worker runs for 40 seconds
- **THEN** no two runs of the due job are in progress at the same time

### Requirement: A failed run does not stop the worker

IF a job run fails, THEN the worker SHALL log the failure with the job name. It SHALL count the
run in the job run metric with the outcome `error`. It SHALL run the job again on the next tick.

#### Scenario: The store is down for one run

- **GIVEN** the store refuses connections during one run of the due job
- **WHEN** the store is back before the next tick
- **THEN** the worker process is still running, and the next run stamps the due records

### Requirement: The worker runs once on request

WHEN `engram worker --once` runs, it SHALL run each enabled job one time and serve no route. It
SHALL exit 0 after every run succeeds. IF a run cannot reach the store, THEN it SHALL exit 5.

#### Scenario: One pass for a cron schedule

- **GIVEN** `ENGRAM_WORKER_JOBS` is `due` and two records are due and not yet noticed
- **WHEN** `engram worker --once` runs
- **THEN** both records carry `due_noticed_kind`, and the command exits 0

#### Scenario: Store unreachable on a single pass

- **WHEN** `engram worker --once` runs and the store cannot be reached
- **THEN** the command exits 5

### Requirement: The worker answers health probes

WHILE `engram worker` runs without `--once`, it SHALL serve `GET /livez` and `GET /readyz` on
`ENGRAM_WORKER_LISTEN_ADDR`, with no authentication. `/livez` SHALL answer HTTP 200. `/readyz`
SHALL answer HTTP 200 only while the last store health check succeeded, else HTTP 503. Every
other route SHALL answer HTTP 404.

#### Scenario: Ready after the store is up

- **WHEN** the worker connected to the store and its last health check succeeded
- **THEN** `GET /readyz` on `ENGRAM_WORKER_LISTEN_ADDR` answers HTTP 200

#### Scenario: Not ready while the store is down

- **WHEN** the most recent health check of the worker failed
- **THEN** `GET /readyz` answers HTTP 503 and `GET /livez` answers HTTP 200

#### Scenario: No other route

- **WHEN** a client sends `POST /mcp` to `ENGRAM_WORKER_LISTEN_ADDR`
- **THEN** the worker answers HTTP 404

### Requirement: The worker stops cleanly

WHEN the worker receives SIGTERM or SIGINT, it SHALL start no new run. It SHALL wait up to 15
seconds for each run in progress. It SHALL then exit 0.

#### Scenario: Signal during a run

- **GIVEN** a due job run is in progress
- **WHEN** the worker receives SIGTERM
- **THEN** the run ends within 15 seconds, no new run starts, and the process exits 0

### Requirement: Bad due settings stop the start

`ENGRAM_DUE_INTERVAL` SHALL be a duration from `10s` to `1h`. `ENGRAM_DUE_EXPIRY_LEAD` SHALL be
a duration from `1m` to `720h`. IF a value is not a duration in its range, THEN `engram worker`
and `engram serve` SHALL exit 2 before any store call. Stderr SHALL name the key.

#### Scenario: Interval below the floor

- **WHEN** `engram worker` starts with `ENGRAM_DUE_INTERVAL` equal to `9s`
- **THEN** the command exits 2 and its stderr names `ENGRAM_DUE_INTERVAL`

#### Scenario: Lead above the ceiling

- **WHEN** `engram serve` starts with `ENGRAM_DUE_EXPIRY_LEAD` equal to `721h`
- **THEN** the command exits 2 and its stderr names `ENGRAM_DUE_EXPIRY_LEAD`

#### Scenario: Bounds are accepted

- **WHEN** `engram worker --once` starts with `ENGRAM_DUE_INTERVAL` equal to `10s` and `ENGRAM_DUE_EXPIRY_LEAD` equal to `720h`
- **THEN** the settings pass validation

### Requirement: The chart runs the worker only on request

WHERE `memory.worker.enabled` is true, the chart SHALL render one worker Deployment. It SHALL
have one replica, the `Recreate` strategy and the command `/engram worker`. It SHALL get the
shared container environment and HTTP probes on `/livez` and `/readyz`. WHERE the value is
false, the chart SHALL render no worker object.

#### Scenario: Default install

- **WHEN** the chart renders with default values
- **THEN** the output holds no worker Deployment

#### Scenario: Worker enabled

- **WHEN** the chart renders with `memory.worker.enabled=true`
- **THEN** the output holds one worker Deployment with `replicas: 1` and strategy `Recreate`
- **AND** its container runs `/engram worker` with `ENGRAM_WORKER_JOBS=due`
- **AND** its liveness and readiness probes call `/livez` and `/readyz`
