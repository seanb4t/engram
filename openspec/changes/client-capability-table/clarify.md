# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: Must this change close any gap between clients, or only declare and watch it?

**Answer:** Only declare and watch it. Parity between clients can wait, on the condition that each
difference is documented and watched. Given by the owner in the direction of 2026-12-01, relayed
in the planning brief.

### Q2: What does "watched" mean for a declared difference?

**Answer:** It has three parts. The first is the capability report in `engram setup`. The second
is a per-client count of corrections, after the observation lane (#1084) exists. The third is a
parked issue that names the upstream change that can reopen the gap. This change delivers the first and the third, and only prepares
the second with stable client ids. Given by the owner in the direction of 2026-12-01, relayed in
the planning brief.

### Q3: What level does a cell get when the repository does not say what a third-party client does?

**Answer:** `unknown`, with the steps that verify it. The change never guesses a third-party
feature. Given by the orchestrator in the planning brief.

### Q4: What do `client` and `rule_enforcement` hold in the JSON primer when no client is named, when no rule is listed, and outside a repository?

**Answer:** `client` is always present, and is an empty string when no client is named.
`rule_enforcement` is `null` when the primer lists no rule. With no client named, its level is
`unknown`. Decided by the author in the plan review of 2026-12-11, because it follows from the
text primer and changes nothing that the owner asked for.
