# Design

## Context

See proposal.md for the motivation. The requirements are in `specs/review-queue/spec.md`,
`specs/near-duplicate-pairs/spec.md` and the two deltas.

Facts from the code, checked on `main` at 6004bebf:

- `engram spine-review` is the operator tier. `cmd/engram/spine_review.go` defines the parent
  command. Its subcommands are `scan`, `verify`, `consolidate`, `archive`, `restore` and `purge`,
  each registered by `spineReviewCmd.AddCommand` in its own `cmd/engram/spine_review_*.go` file.
  They read Qdrant directly with no Subject.
- `Store.NearDuplicates` in `internal/store/spine.go` builds the candidate pairs. It is
  Subject-less by signature. Its enumeration filter holds only the scope match, so it also pairs
  archived, superseded, expired and scheduled records, and the records of every owner. It pages
  ids with `scrollAllPoints` and queries neighbours with `client.QueryBatch` on stored vectors.
- `runVerdictPass` in `cmd/engram/spine_review_consolidate.go` adds the advisory verdict. It
  fetches both sides with `Store.RecordStates` (`internal/store/verdictstate.go`), builds each
  request with `verdict.PairRequest` and converts each answer with `verdict.FromResult`
  (`internal/verdict/verdict.go`). It sends the requests through `decide.Decider.DecideMany`
  (`internal/decide/many.go`). `server.VerdictSettings` comes from `internal/server/decider.go`.
- No MCP tool and no Connect RPC reaches `NearDuplicates` or `runVerdictPass`. The search found
  no call outside `cmd/engram/spine_review_consolidate.go`.
- The consent gate lives in `internal/server/consent.go`. `consentSigner` signs a
  `consentBinding` of tool, owner, argument hash and target hash, with a ten-minute expiry
  (`consentStateTTL`). The form it sends has no properties: accepting the form is the consent.
  On protocol 2026-07-28 (`multiRoundTripVersion`) the form travels as `InputRequests` in the tool
  result. The server can ask only while it answers a client request. On a legacy session go-sdk
  sends `elicitation/create` during the call.
- `Store.ownerOnlyCondition` in `internal/store/store.go` restricts a read to the caller's own
  records with no shared grant. `Store.recallVisibleFilter` in `internal/store/listtags.go` adds
  the recall gate to the owner-or-shared envelope.
- The `Memory` struct in `internal/store/store.go` has no version and no `updated_at` field.
  `AccessCount` sets the precedent for a server-set key whose absence reads as zero with no
  backfill.
- The core write methods exist: `deps.supersede` (`internal/server/supersedepreview.go`),
  `deps.archiveMemory` (`internal/server/archive.go`), `deps.deleteMemory`
  (`internal/server/tools.go`) and `deps.storeRule` (`internal/server/rules.go`).
- `internal/shortid/shortid.go` defines the short id: `Length` 10 over a 32-letter Crockford
  `alphabet`.

## Goals / Non-Goals

**Goals:**

- Every proposal is a pure function of the caller's own records, the settings and the request.
- Every approval goes through one existing core write method, as the caller.
- One read rule for every detector: owner-only, plus the recall gate where it applies.
- The consent gate stays the one place that turns an answer into a write.

**Non-Goals:**

- A background job. Proposals are computed on read in this change.
- A model call in any detector.
- A new write path for record content.
- A change to the operator-tier `spine-review` verbs.

## Decisions

### D1: Compute proposals at read time (recommended, open)

Each `list_review_proposals` and `review` call runs the detectors against the current store. The
server keeps no proposal. Only dismissals persist (D4). This is the recommendation for the open
question in Open Questions. The specs hold under both options.

Reasons:

- A proposal can never be stale at approval time. The server computes it again from the current
  records and checks every version.
- Authorization needs no second copy. Each read applies the caller's own read rule, so a stored
  proposal can never outlive a change of ownership or visibility.
- No new collection to provision, size or clean up. The owner asked for no new datastore.
- If the read-time cost proves too high, a later worker job (#1078) can file proposals into a
  collection. The proposal shape and the ids of D3 do not change.

Alternatives:

- A separate Qdrant collection of proposals with an expiry. Rejected for now. It needs a writer,
  which is the worker of #1078, a provisioning step and its own authorization filter. It can also
  show a proposal whose records changed since the write.
- Proposals as a new category in the memory collection. Rejected. Recall then needs a new gate to
  hide them, and each read path must exclude them.

### D2: The detector catalogue

| Detector | Runs | Evidence | Action |
|---|---|---|---|
| `expired` | Server alone | `not_after`, `handoff` | `delete_memory` |
| `named_predecessor` | Server alone | matched sentence or tag | `supersede_memory` of A and B |
| `scope_twin` | Server alone | twin scope | `supersede_memory` into the twin |
| `rule_twin` | Server alone | score, rule id | `archive_memory` on the twin |
| `rule_copies` | Server alone, needs the user tier | scopes | `store_rule`, then `delete_memory` |
| `stale_pull_request` | Needs a client fact | reference, client state | `archive_memory` |
| retired workflow | Deferred | none | none |

- `named_predecessor` cue words: `supersedes`, `superseded`, `replaces`, `replaced`, `corrects`,
  `obsoletes`, `updates`, and `instead of`. A cue counts only in the same sentence as the
  id. A link tag `<cue>-<short id>` counts for a cue in the same list. Other link tags,
  such as `relates-<short id>`, are not proposals (see Not covered).
- `named_predecessor` approval calls `supersede_memory` with every field of B and `supersedes`
  equal to A and B. This merges both into one new head and keeps the history of both. It uses the
  existing verb. A link-only verb that sets `superseded_by` on A with no new record was rejected,
  because it is a new write path.
- `scope_twin` approval calls `supersede_memory` with every field of the record except `scope`,
  which becomes the twin. engram has no rescope verb, and #872 names supersede as the move.
- `rule_twin` reads stored vectors only. For each owned rule it runs one neighbour query over the
  caller's owned, recall-visible records of the curated categories other than rule. This is the
  `QueryBatch` pattern of `NearDuplicates`. No embedder runs. The floor is a setting (D9).
- `rule_copies` folds content by case and by runs of white space, then groups rules by the
  folded text. It emits only where the user rule scope of `user-scope-tier` exists. The two
  actions run in order. If `store_rule` fails, no delete runs.
- `stale_pull_request` matches a pull request reference in the content: a GitHub pull URL, or
  `PR #<n>` or `pull request #<n>` next to the word `open`. The reference is the URL, or `#<n>`
  for the short form. The client supplies the state, because the server holds no forge token and
  calls no forge. The evidence marks the state `source: client`.
- The retired-workflow detector is deferred. The server has no list of retired workflows for a
  repository. A term list from the client matches prose loosely and can fill the queue with
  noise. A later rule-lifecycle change (#1086) can give a trustworthy source.

### D3: Record version and proposal id

The record version is the first 16 hex digits of a SHA-256 over a canonical JSON of the fields
that a person can see change. These are content, summary, tags (sorted), scope, category,
visibility, `not_before`, `not_after`, `superseded_by` and `archived_at`. It leaves out
`access_count`, `last_accessed_at`, `summary_egress_at`, the embedder stamp and
`review_dismissals`, so a recall or a dismissal never changes it. The version is computed on read
and never stored.

The proposal id is the first 16 hex digits of a SHA-256 over the detector, the action and the
sorted list of `<record id>@<version>`. A change to any record of a proposal gives a new id. So a
dismissal keyed by id lapses after a record change, with no extra rule.

`expires_at` is the read time plus `ENGRAM_REVIEW_PROPOSAL_TTL`. Under read-time compute it tells
a client how long to trust a listed proposal. The server checks the versions again at approval
time in any case.

- Alternative: a stored `updated_at` or revision counter. Rejected. It needs a payload key on
  every write path and a backfill. The digest needs neither.

### D4: Dismissal is a server-owned payload key

A dismissal adds the proposal id to `review_dismissals` on each record of the proposal. The key
holds at most 32 ids per record, newest last. A new id drops the oldest. The write is a targeted
`SetPayload` under the per-record lock (`Store.locker`), as `Store.Archive` does in
`internal/store/spine.go`. It changes no other key.

A read drops each proposal whose id is in `review_dismissals` of any of its records.

- Absence reads as no dismissal, as with `access_count`. No backfill and no step in
  `internal/migrate` are needed, so the registry stays unchanged.
- Recall never reads the key. It is not in the MCP or Connect record views.
- Alternative: a dismissal collection. Rejected with D1. It is a new datastore for a list of ids.

### D5: One owner-only read rule for every detector

A new store helper, `ownedVisibleFilter(ctx, scope, subj)`, joins `ownerOnlyCondition` with the
recall gate of `recallVisibleFilter`. Every detector except `expired` reads through it. The
`expired` detector uses `ownerOnlyCondition` with the expired condition of `expiredFilter` and
the `archived_at` and `superseded_by` emptiness conditions.

`NearDuplicates` gains a Subject-aware form, `NearDuplicatesAs`, that applies
`ownedVisibleFilter` to both the enumeration and each neighbour query. The Subject-less
`NearDuplicates` stays as it is for `spine-review consolidate`.

This rule is narrower than recall, which also grants `shared` records of other owners. It closes
the leak that #737 names. No proposal can name a record that its action cannot change.

### D6: The review form

`review` selects up to five proposals: the given `proposal_ids`, or the first `limit` of the
queue. The form schema has one string property per proposal, named by the proposal id. Each has
`enum` `["approve","dismiss","skip"]`, `default` `"skip"` and a title from the record lines.

`consentCall` gains an optional requested schema. `ask` sends that schema in place of the empty
object. The binding `Targets` is the sorted list of `<proposal id>` values. The proposal id
already holds every record version (D3), so a changed record changes `Targets`.

On an accepting answer the handler reads each property. It runs approved actions through the
core methods of D2 as the caller, one proposal at a time, in form order. A failed action reports
`failed` with its field and hint and does not stop the next one. Each dismiss runs D4. A property
with a value outside the enum reads as `skip`.

- The `review` tool annotation is destructive, as `delete_memory` is.
- Alternative: call the MCP tool handlers of each verb. Rejected. Each handler runs its own
  consent gate, and the user then gets a second form.
- Alternative: one form per proposal. Rejected. Five forms in a row tire the user, and the issue
  asks for up to five in one form.

### D7: The near-duplicate read and the shared verdict pass

`runVerdictPass` moves from `cmd/engram/spine_review_consolidate.go` to a new file,
`internal/server/verdictpass.go`, with the same body. `spine-review consolidate` calls it there.
The new read calls `NearDuplicatesAs`, cuts the pairs at `limit`, then runs the verdict pass on
the cut pairs only. A call therefore sends at most 100 decision requests.

The verdict object has the shape of the consolidate JSON (`relation`, `probabilities`,
`same_subject`, `needs_review`, `model`, or `error` alone). The pairs keep score order. The
verdict never filters, orders or gates a pair, and it is not used by any detector.

- Alternative: a near-duplicate detector in the queue. Rejected. A cosine score alone is weak
  evidence for a merge, and the only way to raise its precision is the verdict. Using the verdict
  to pick queue entries makes it a filter, which the advisory rule forbids.

### D8: The three lanes

| Surface | MCP | Connect | CLI |
|---|---|---|---|
| List proposals | `list_review_proposals` | `ListReviewProposals` | `engram review` |
| Approve | `review` form | existing write RPCs | existing write verbs |
| Dismiss | `review` form | `DismissReviewProposals` | `engram review dismiss` |
| Near-duplicate pairs | `list_near_duplicates` | `ListNearDuplicates` | `engram duplicates` |

Connect has no elicitation, so it has no `review` RPC. A Connect client approves by calling the
existing RPC that the proposal names. That RPC runs its own CSRF gate. An MCP client with no
form elicitation can list proposals and call the write tools, which ask through their own consent
gate where one exists. It cannot dismiss. The reference page documents both differences, as the
owner asked.

`DismissReviewProposals` is a CSRF-gated write, as `ArchiveMemory` is in
`internal/server/connectcsrf.go`. The `facts` argument holds `ref` and `state` pairs. Connect
carries them as a repeated message, MCP as an array of objects, and the CLI as the repeated
`--pr-state ref=state` flag.

### D9: Settings

| Key | Default | Validation | Helm value |
|---|---|---|---|
| `ENGRAM_REVIEW_QUEUE_MAX` | 50 | integer, 1 to 200 | `memory.reviewQueueMax` |
| `ENGRAM_REVIEW_PROPOSAL_TTL` | 1h | duration, 1m to 24h | `memory.reviewProposalTtl` |
| `ENGRAM_REVIEW_PR_MIN_AGE` | 720h | duration, 24h to 8760h | `memory.reviewPrMinAge` |
| `ENGRAM_REVIEW_TWIN_MIN_SCORE` | 0.95 | number, 0.5 to 1.0 | `memory.reviewTwinMinScore` |

Each key gets a row in `internal/config/registry.go` and validation in `internal/config`. The
default twin floor is a guess. Measure it before shipping (Risks).

### D10: Cost of a read

One read scrolls the caller's owned records once with a small payload selector: id, short id,
scope, category, tags, content, summary, created time, window and state keys. Each detector works
on that set in memory, except `rule_twin`, which adds one batched neighbour query per owned rule.
The `scope` argument narrows the scroll. Without it the read spans every scope the caller owns
records in.

Content is part of the selector because two detectors read prose. The response never carries
content, only summaries and short evidence strings of at most 200 bytes.

### D11: Test kinds

- Scenario tests in `internal/server` for each scenario of `review-queue` and
  `near-duplicate-pairs`, titled by scenario, against the real store.
- `TestModelReviewQueue`: a rapid state machine against the real store. The model is a map of
  record id to state (content digest, window, archived, superseded, owner) plus a set of dismissed
  proposal ids. Actions: store, update, archive, supersede, dismiss, read, and a review answer of
  approve, skip or decline. After each step the test checks three things. The records that changed
  are the approved targets. A read changed nothing. No record of another owner changed.
- `TestPropertyRecordVersion`: a pure property. A change of a listed field changes the version.
  A change of an excluded field leaves it as it is.
- `TestModelNearDuplicatesVerdictNeutral`: the pairs with a fake decider equal the pairs with no
  decider, for random stores.
- `FuzzPullRequestRef` for the reference matcher, and `FuzzReviewAnswer` for the form answer
  decoder.

## Risks / Trade-offs

- [A read over a large owned set is slow] → `scope` narrows it, the cap bounds the response, and
  task 3.6 measures the latency at production shape before shipping. If it is too slow, the owner
  can pick the collection option of D1, fed by the worker of #1078.
- [The cue words of `named_predecessor` match a sentence that is not a supersession] → the user
  approves each proposal, and a dismissal holds until the record changes. The evidence shows the
  matched sentence, so the user can judge it.
- [The twin floor of 0.95 is unmeasured] → task 4.3 measures precision on the labelled pairs of
  `internal/curationeval` before shipping and records the floor it picks.
- [A client fact is false] → a false `merged` fact only creates a proposal. The user still
  approves it, and the evidence names the client as the source.
- [A partial `rule_copies` approval] → `store_rule` runs first. A failed delete leaves a copy,
  which the next read proposes again. Nothing is lost.
- [Dismissal writes to a record] → the write touches one server-owned key under the record lock,
  leaves the version as it is, and never touches content.

## Requirement map

| Requirement | Decision |
|---|---|
| The proposal read lists proposals for the caller's own records | D5, D8 |
| A proposal carries its evidence, its record versions and an expiry | D3 |
| Detectors use no model | D2, D7 |
| Detectors read only recall-visible records, except the expired detector | D5 |
| The expired detector proposes a delete | D2 |
| The named predecessor detector proposes a supersede | D2 |
| The scope twin detector proposes a move to the full-id scope | D2 |
| The rule twin detector proposes an archive of the memory twin | D2, D9 |
| The rule copy detector runs only where the user rule tier exists | D2 |
| A stale pull request becomes a proposal only with a client fact | D2, D8 |
| The queue is capped and ordered | D9, D10 |
| A dismissed proposal stays dismissed until a record changes | D3, D4 |
| Dismissal reports one outcome per proposal id | D4, D8 |
| The review tool shows up to five proposals in one form | D6 |
| An approval runs the core of the named write verb | D2, D6 |
| The review tool without form elicitation changes nothing | D6, D8 |
| The queue never writes without an accepted answer | D1, D6 |
| The near-duplicate read lists pairs among the caller's own records | D5, D7 |
| The near-duplicate read is bounded and ordered | D7 |
| With a decision provider a pair carries the advisory verdict | D7 |
| A verdict never filters or orders the pairs | D7 |
| The near-duplicate read never writes | D7 |
| The review form binds proposal ids and record versions | D3, D6 |
| The review form names only the caller's records | D5, D6 |
| engram review lists the proposals and the commands that approve them | D8 |
| engram review dismiss dismisses proposals by id | D4, D8 |
| engram duplicates lists near-duplicate pairs | D7, D8 |

## Reuse

- `internal/server/review.go` (new): the detectors and the proposal read. It follows the core
  pattern of `internal/server/tags.go` and `internal/server/related.go`.
- `internal/server/reviewform.go` (new): the `review` tool. It extends the consent flow of
  `internal/server/consent.go`.
- `internal/server/verdictpass.go` (new): the verdict pass, moved from
  `cmd/engram/spine_review_consolidate.go`.
- `internal/store/review.go` (new): `ownedVisibleFilter`, the owned scroll and the dismissal
  write. It follows `internal/store/listtags.go` for the filter and `internal/store/spine.go` for
  the locked `SetPayload`.
- `internal/store/spine.go`: `NearDuplicatesAs` beside `NearDuplicates`.
- `internal/server/connectapi.go`: the three new RPC handlers, with the CSRF gate of
  `internal/server/connectcsrf.go` on `DismissReviewProposals`.
- `proto/engram/v1/engram.proto`: the three RPCs and their messages, generated with `buf`.
- `cmd/engram/client_review.go` (new) and `cmd/engram/client_duplicates.go` (new): client verbs,
  following `cmd/engram/client_related.go`.
- `internal/config/registry.go`: four registry rows.
- `charts/engram/values.yaml` and `charts/engram/templates/_helpers.tpl`: four values.
- `internal/shortid/shortid.go`: the alphabet and length for the id matcher.
- `go.mod`: the rapid library (pgregory.net/rapid v1.3.0) for the state machine and the property
  test, as the repository uses today.

## Invariants

- I1: A proposal read and a near-duplicate read change no payload and no point count. Enforced:
  `internal/server/review.go`. Test: `TestModelReviewQueue`.
- I2: The records that change are exactly the targets of approved proposals in accepted answers.
  Enforced: `internal/server/reviewform.go`. Test: `TestModelReviewQueue`.
- I3: No proposal and no pair names a record that the caller does not own. Enforced:
  `internal/store/review.go`. Test: `TestModelReviewQueue`.
- I4: The pairs and their order do not depend on the decision provider. Enforced:
  `internal/server/verdictpass.go`. Test: `TestModelNearDuplicatesVerdictNeutral`.
- I5: A change of a listed field changes the record version, and no other change does. Enforced:
  `internal/server/review.go`. Test: `TestPropertyRecordVersion`.

## Not covered

- The retired-workflow detector. No trustworthy source exists (D2).
- Link tags with a relation other than a supersede cue. engram has no typed link other than
  supersession, and removing the tag loses the only trace of the link.
- Pull request references in a form other than a GitHub URL, `PR #<n>` or `pull request #<n>`.
- A short-name scope with two or more twins. The right target is ambiguous.
- Proposals across owners, for example a shared rule of a team mate. The owner-only rule (D5)
  excludes them.
- A dismissal stays only while the record keeps its version. When a record changes for an
  unrelated reason, a proposal that the user dismissed can come back. This is the intended rule.
- Parity of the dismiss step on MCP clients without form elicitation (D8).

## Open Questions

- Proposals at read time, or in a separate collection with an expiry? The owner has not decided.
  The recommendation is read time (D1). If the owner picks the collection, D1, D4 and task group
  3 change. The specs, the ids of D3 and the form of D6 stay.
- The exact detector names and the payload key name `review_dismissals` are proposed and not
  decided.
