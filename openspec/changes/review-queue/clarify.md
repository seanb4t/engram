# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

This change was written by an agent from a brief. The agent had no channel to the requester. Each answer below names its source.

## Questions

### Q1: Are proposals computed at read time, or kept in a separate collection with an expiry?

**Answer:** Not decided. The orchestrator brief of 2026-12-01 lists this as proposed and not
confirmed. design.md records it under Open Questions with a recommendation: compute at read time
and keep only dismissals on the record. The specs hold under both options.

### Q2: Which records can a detector read: the records that the caller can read, or only the records that the caller owns?

**Answer:** Only the records that the caller owns. The brief says that every detector runs under
the caller's own read rules and that an operator-shaped read must not leak another owner's
records (#737). Each action that a proposal offers is an owner-only write, so a proposal about a
`shared` record of another owner can never be approved. The agent chose the owned set as the
narrower reading of the brief.

### Q3: Which detectors does this change ship, and which wait?

**Answer:** The brief asks for an honest split. Five detectors run on the server alone. The stale
pull request detector needs a pull request state from the client. The retired-workflow detector is
deferred, because the server has no source for which workflows are retired. Source: the
orchestrator brief of 2026-12-01.

### Q4: Are correction candidates part of the queue?

**Answer:** No. They wait on decision #1081. Source: issue #1083, Out of scope.
