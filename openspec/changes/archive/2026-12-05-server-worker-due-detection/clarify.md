# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: Can a worker job prune, archive or delete the expired handoffs that the audit found?

**Answer:** No. A job can set server-owned fields and can file proposals. A job never changes
content, and it never supersedes, archives or deletes a record. The owner gave this direction on
2026-12-01, relayed in the planning brief. The owner handles an expired handoff with `done`, or
with the existing delete and `prune-expired` paths.

### Q2: How does the worker avoid two runs of the same job, and where does it keep its state?

**Answer:** One worker replica runs the jobs, and each job is idempotent. There is no leader
election and no new datastore. The worker keeps its marks on the records in Qdrant. The owner
gave this direction on 2026-12-01, relayed in the planning brief.

### Q3: What does snooze change on the record?

**Answer:** Snooze moves the reveal time. It sets `not_before` to the snooze time. The requester
stated this in the task for this change.

### Q4: Which worker settings are configuration, and which are a feature flag?

**Answer:** `ENGRAM_WORKER_JOBS`, `ENGRAM_WORKER_LISTEN_ADDR`, `ENGRAM_DUE_INTERVAL` and
`ENGRAM_DUE_EXPIRY_LEAD` stay in the configuration registry. `ENGRAM_WORKER_JOBS` is wiring: it
names the jobs that one worker process can run. A new bool flag `worker.due` is the rollout switch
and the kill switch of the due job. Its default is off. The due job runs only if both are on. The
owner chose this split in the session of 2026-12-02.
