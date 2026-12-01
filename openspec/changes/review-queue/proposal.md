# Proposal

## Why

Grooming in engram waits for a call that does not come. The store audit of 2026-12-01 found 125
expired handoff records that nobody pruned. It found 81 records that name a predecessor in prose
with no supersede link. It found 18 records older than 30 days that state an open pull request. A
sample of 6 of those pull requests found all 6 merged. In the same period, 4 of 376 supersedes
came from a spine sweep, and the `curating-spine` skill ran 2 times in 16 weeks. The tools to fix
each record exist. Two things are missing. One is a list of the records that need a fix, with the
evidence. The other is a short path from that list to the consent of the user.

This change comes from #1083.

## What Changes

- A new read, `list_review_proposals`, returns grooming proposals for the caller's own records.
  Each proposal names its detector, its records, its evidence and the action that approval runs.
  It also carries the version of each record at compute time, and an expiry.
- Detectors use no model. Each one is a rule over stored payload, stored vectors or a fact that
  the client supplies:
  - The server runs five detectors alone. They find an expired record, and a record that names
    its predecessor by id in prose or in a link tag. They also find a short-name scope with a
    full-id twin, and a rule with a near-identical memory twin. The fifth finds the same rule text
    in several rule scopes.
  - This one needs a fact from the client: a record that states an open pull request. The server
    finds the record and the pull request reference. Only a client-supplied pull request state
    turns it into a proposal.
  - This one is deferred: records tied to a retired workflow. The server has no trustworthy source
    for which workflows are retired.
- A new MCP tool, `review`, shows up to five proposals in one form elicitation. For each proposal
  the user picks approve, dismiss or skip. Approval runs the core of an existing write verb:
  `supersede_memory`, `archive_memory`, `delete_memory` or `store_rule`. The queue adds no new
  write path for record content.
- The form reuses the signed consent state of `mcp-consent-elicitation`. The state binds the
  proposal ids and the record versions. A changed record voids the answer.
- A dismissed proposal stays dismissed until one of its records changes. Dismissal is the one new
  write. It sets a server-owned field and never changes content.
- The queue has a cap. A read returns at most the cap and reports how many more proposals exist.
- A new read, `list_near_duplicates`, makes near-duplicate pairs and their advisory verdicts
  readable on MCP, Connect and the CLI, under the caller's own read rules. Until now only the
  operator-tier `engram spine-review consolidate` showed them.
- Every detector and the near-duplicate read run under the caller's own records only. An
  operator-shaped read never reads another owner's records.

Out of scope:

- Correction candidates. They wait on decision #1081.
- The Claude Code pane for the queue. It has its own issue, #1090.
- The retired-workflow detector, as above.
- A worker job that computes proposals in the background. The sibling change
  `server-worker-due-detection` (#1078) owns the worker. This change computes on read.
- Any automatic write. No proposal applies itself, and a model verdict never filters, orders or
  gates a proposal.

## Capabilities

### New Capabilities

- `review-queue`: grooming proposals for the caller's own records: the detectors, the proposal
  shape, the cap, dismissal, and the `review` form that turns an approval into a call of an
  existing write verb.
- `near-duplicate-pairs`: a caller-scoped read of near-duplicate record pairs with the optional
  advisory verdict of the decision provider.

### Modified Capabilities

- `mcp-consent-elicitation`: the `review` tool joins the consent gate with a form that holds one
  choice per proposal. The signed state binds proposal ids and record versions.
- `cli-memory-verbs`: new client verbs `engram review`, `engram review dismiss` and
  `engram duplicates`.

## Impact

- MCP tool schemas (compatibility decision): three new tools, `list_review_proposals`, `review`
  and `list_near_duplicates`. Existing tool schemas are deliberately unchanged.
- Connect proto (compatibility decision): three new RPCs, `ListReviewProposals` (read),
  `DismissReviewProposals` (CSRF-gated write) and `ListNearDuplicates` (read). Approval on Connect
  calls the existing RPCs. No existing message changes.
- CLI: affected. New client verbs as above. The operator-tier `engram spine-review` stays
  unchanged and keeps its Subject-less reads.
- Console (`ui/`): deliberately unchanged. The owner decided that the web console is not a
  required step for review. The Claude Code pane is #1090.
- Helm chart: affected. New values under `memory.*` for the new settings.
- Error hint codes: no new code. Rejections reuse `enum`, `out_of_range`, `format`, `required`
  and `consent_declined`.
- `ENGRAM_` setting keys (compatibility decision): new keys for the queue cap, the proposal
  expiry, the stale pull request age and the rule-twin score floor. See design.md D9.
- Stored payload keys (compatibility decision): one new server-owned key, `review_dismissals`.
  It is additive. Absence reads as no dismissal, so no backfill and no migration step is needed.
  The `internal/migrate` registry is deliberately unchanged.
- docs-site: affected. A new reference page for the queue and its detectors, the tools page, the
  CLI guide, the configure guide and the errors page.
- engram skill: affected. `curating-memory` and `curating-spine` learn the queue, the `review`
  tool, the pull request fact and the near-duplicate read.
- CLAUDE.md memory contract: affected. One paragraph on the queue and the near-duplicate read.
- Sibling changes: none is needed first. The same-rule-text detector emits proposals only where
  the user scope tier of `user-scope-tier` (#1077) exists. Without that tier the detector stays
  off. A later worker job of #1078 can file proposals into this queue. That is not part of this
  change.
