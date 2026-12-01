# Tasks

## 1. Store: the owner-only read rule and the dismissal key

- [ ] 1.1 Add `ownedVisibleFilter` and an owned scroll with the D10 payload selector in `internal/store/review.go`, as design.md D5 describes. Add `TestOwnedVisibleFilter` with subtests for a `shared` record of another owner, an anonymous caller, and the archived, superseded, expired and scheduled states. Verify with `go test -v ./internal/store -run TestOwnedVisibleFilter` and its `--- PASS: TestOwnedVisibleFilter` line. Covers: none
- [ ] 1.2 Add the dismissal write to `internal/store/review.go`: a locked `SetPayload` of `review_dismissals`, at most 32 ids, newest last. Add `TestDismissalWrite` with subtests for the 33rd id, a record with no key, and a record whose other keys must stay the same. Verify with `go test -v ./internal/store -run TestDismissalWrite` and its `--- PASS` line. Covers: none
- [ ] 1.3 Add `NearDuplicatesAs` in `internal/store/spine.go` with `ownedVisibleFilter` on the enumeration and on each neighbour query. Leave `NearDuplicates` as it is, and make sure that the existing `TestNearDuplicates*` tests pass unchanged. Add `TestNearDuplicatesAsOwnerOnly` with subtests for a `shared` record of another owner and for each derived state. Verify with `go test -v ./internal/store -run 'TestNearDuplicates'` and the `--- PASS: TestNearDuplicatesAsOwnerOnly` line. Covers: none

## 2. Settings

- [ ] 2.1 Add the four keys of design.md D9 to `internal/config` with registry rows in `internal/config/registry.go` and validation. Add `TestReviewSettings` with subtests for each default and for both sides of each bound. Verify with `go test -v ./internal/config -run TestReviewSettings` and its `--- PASS` line. Covers: none
- [ ] 2.2 Add the four Helm values to `charts/engram/values.yaml` and render them in `charts/engram/templates/_helpers.tpl`. Verify with `task chart:validate && helm template charts/engram | rg 'ENGRAM_REVIEW_'`. Covers: none
- [ ] 2.3 Document the four settings in docs-site `guides/configure.md`. Verify with `task lint:markdown`. Covers: none

## 3. The proposal core and the proposal read

- [ ] 3.1 Implement the record version and the proposal id of design.md D3 in `internal/server/review.go`. Add `TestPropertyRecordVersion`, a rapid property over random records and random field changes. Verify with `go test -v ./internal/server -run TestPropertyRecordVersion` and its `--- PASS` line. Covers: A proposal carries its evidence, its record versions and an expiry
- [ ] 3.2 Implement the `expired`, `named_predecessor` and `scope_twin` detectors of design.md D2. Add `TestReviewDetectors` with one subtest per scenario of the three detector requirements and of the recall-visible requirement, each titled by its scenario. Verify with `go test -v ./internal/server -run TestReviewDetectors` and its `--- PASS` line. Covers: Detectors read only recall-visible records, except the expired detector; The expired detector proposes a delete; The named predecessor detector proposes a supersede; The scope twin detector proposes a move to the full-id scope
- [ ] 3.3 Implement the `stale_pull_request` detector, the reference matcher and the `facts` argument of design.md D2 and D8. Add `TestStalePullRequest` with one subtest per scenario of its requirement. Add `FuzzPullRequestRef`, seeded with a pull URL, `PR #12`, `pull request #0` and an id-shaped string. Its oracle: a matched reference round-trips to the same string. Verify with `go test -v ./internal/server -run TestStalePullRequest` and `go test ./internal/server -run '^$' -fuzz FuzzPullRequestRef -fuzztime 60s`. Covers: A stale pull request becomes a proposal only with a client fact
- [ ] 3.4 Register the `list_review_proposals` MCP tool with a read-only annotation, the cap and the fixed order. Add `TestListReviewProposals` with one subtest per scenario of the proposal read, the no-model and the cap requirements. Verify with `go test -v ./internal/server -run TestListReviewProposals` and its `--- PASS` line. Covers: The proposal read lists proposals for the caller's own records; Detectors use no model; The queue is capped and ordered
- [ ] 3.5 Drop dismissed proposals from the read, and add the dismiss core with one outcome per id. Add `TestDismissReviewProposals` with one subtest per scenario of the two dismissal requirements. Verify with `go test -v ./internal/server -run TestDismissReviewProposals` and its `--- PASS` line. Covers: A dismissed proposal stays dismissed until a record changes; Dismissal reports one outcome per proposal id
- [ ] 3.6 Measure the latency of one unscoped proposal read at production shape, with the record count of the store audit of 2026-12-01. Record the numbers and the decision on D1 in a comment on #1083. Verify with `gh issue view 1083 --comments`. Covers: none

## 4. The rule detectors

- [ ] 4.1 Implement the `rule_twin` detector with one batched neighbour query per owned rule, as design.md D2 describes. Add `TestRuleTwin` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRuleTwin` and its `--- PASS` line. Covers: The rule twin detector proposes an archive of the memory twin
- [ ] 4.2 Implement the `rule_copies` detector, on only where the user rule scope of `user-scope-tier` exists. Add `TestRuleCopies` with one subtest per scenario of its requirement. Verify with `go test -v ./internal/server -run TestRuleCopies` and its `--- PASS` line. Covers: The rule copy detector runs only where the user rule tier exists
- [ ] 4.3 Measure the precision of the twin floor on the labelled pairs of `internal/curationeval/pairs.go` at 0.90, 0.95 and 0.98. Record the numbers and the chosen default in a comment on #1083. If the default changes, update D9. Verify with `gh issue view 1083 --comments`. Covers: none

## 5. The review form

- [ ] 5.1 Let `consentCall` in `internal/server/consent.go` carry a requested schema, as design.md D6 describes. The existing consent tests pass unchanged. Verify with `go test ./internal/server -run 'TestConsent'`. Covers: none
- [ ] 5.2 Implement the `review` tool in `internal/server/reviewform.go` with a destructive annotation. Add `TestReviewTool` with one subtest per scenario of the three review tool requirements. Verify with `go test -v ./internal/server -run TestReviewTool` and its `--- PASS` line. Covers: The review tool shows up to five proposals in one form; An approval runs the core of the named write verb; The review tool without form elicitation changes nothing
- [ ] 5.3 Add `TestReviewConsent` with one subtest per scenario of the two `mcp-consent-elicitation` requirements, on both protocol generations. Verify with `go test -v ./internal/server -run TestReviewConsent` and its `--- PASS` line. Covers: The review form binds proposal ids and record versions; The review form names only the caller's records
- [ ] 5.4 Add `FuzzReviewAnswer` over the form answer decoder. Its oracle: a value outside the enum reads as `skip`, and the decoder never panics. Verify with `go test ./internal/server -run '^$' -fuzz FuzzReviewAnswer -fuzztime 60s`. Covers: none
- [ ] 5.5 Add `TestModelReviewQueue`, the rapid state machine of design.md D11, against the real store. Verify with `go test -v ./internal/server -run TestModelReviewQueue` and its `--- PASS` line. Covers: The queue never writes without an accepted answer

## 6. The near-duplicate read

- [ ] 6.1 Move `runVerdictPass` to `internal/server/verdictpass.go` and call it from `spine-review consolidate`. The consolidate tests pass unchanged. Verify with `go test ./cmd/engram -run 'TestSpineReviewConsolidate|TestConsolidate'`. Covers: none
- [ ] 6.2 Register the `list_near_duplicates` MCP tool with a read-only annotation, over `NearDuplicatesAs` and the moved verdict pass. Add `TestListNearDuplicates` with one subtest per scenario of the near-duplicate requirements. Verify with `go test -v ./internal/server -run TestListNearDuplicates` and its `--- PASS` line. Covers: The near-duplicate read lists pairs among the caller's own records; The near-duplicate read is bounded and ordered; With a decision provider a pair carries the advisory verdict; The near-duplicate read never writes
- [ ] 6.3 Add `TestModelNearDuplicatesVerdictNeutral`, a rapid property against the real store with a fake decider that answers every relation. Verify with `go test -v ./internal/server -run TestModelNearDuplicatesVerdictNeutral` and its `--- PASS` line. Covers: A verdict never filters or orders the pairs

## 7. Connect and the CLI

- [ ] 7.1 Add `ListReviewProposals`, `DismissReviewProposals` and `ListNearDuplicates` with their messages to `proto/engram/v1/engram.proto`, and regenerate. Verify with `task proto:lint && task proto:gen && go build ./...`. Covers: none
- [ ] 7.2 Implement the three handlers in `internal/server/connectapi.go`, and add `DismissReviewProposals` to the CSRF write list in `internal/server/connectcsrf.go`. Add `TestConnectReviewParity` with subtests for MCP and Connect agreement and for a dismiss with no CSRF token. Verify with `go test -v ./internal/server -run TestConnectReviewParity` and its `--- PASS` line. Covers: The proposal read lists proposals for the caller's own records
- [ ] 7.3 Add `engram review`, `engram review dismiss` and `engram duplicates` in `cmd/engram/client_review.go` and `cmd/engram/client_duplicates.go`. Add `TestClientReview` and `TestClientDuplicates` with one subtest per scenario of the three CLI requirements. Verify with `go test -v ./cmd/engram -run 'TestClientReview|TestClientDuplicates'` and the `--- PASS` lines. Covers: engram review lists the proposals and the commands that approve them; engram review dismiss dismisses proposals by id; engram duplicates lists near-duplicate pairs
- [ ] 7.4 Regenerate the surface catalog for the three tools, the three RPCs and the three verbs. Verify with `task surfaces:gen && go test ./internal/surfaces`. Covers: none

## 8. Guidance and documentation

- [ ] 8.1 Add a section to the `curating-memory` skill. It names the moments to call `list_review_proposals` and `review`. It says how to supply a pull request fact after a look-up with `gh`. It says that a client without forms approves through the write tools. Re-vendor the skill. Verify with `task skills:vendor && go test -v ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 8.2 Teach the `curating-spine` skill to read `list_near_duplicates` and its verdict as advisory evidence. Re-vendor the skill. Verify with `task skills:vendor && go test -v ./internal/skills -run TestSkillsEmbedMatchesVendored`. Covers: none
- [ ] 8.3 Add `docs-site/src/content/docs/reference/review-queue.md`: the detectors and their split, the proposal shape, dismissal, the cap, the form, the lane table of D8 and the parity gaps. Add the three tools to `reference/tools.md` and the three verbs to `guides/cli.md`. Verify with `task lint:markdown`. Covers: none
- [ ] 8.4 Add one paragraph on the queue and the near-duplicate read to the CLAUDE.md memory contract: owner-only, computed on read, approval through the existing verbs, verdicts advisory. Verify with `task lint:markdown`. Covers: none

## 9. Integration

- [ ] 9.1 Call `review` from one real client that declares form elicitation against a dev deployment. Approve one proposal, dismiss one and skip one. Record the client name, its version and the outcomes in a comment on #1083. Verify with `gh issue view 1083 --comments`. Covers: none
- [ ] 9.2 Run the full gates. Verify with `task && task chart:validate`. Covers: none

## Workflow follow-up

- Run the implementation review before archive.
- Archive the change after merge, then make sure that `openspec/specs/review-queue/spec.md` and `openspec/specs/near-duplicate-pairs/spec.md` exist.
