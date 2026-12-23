---
name: curating-memory
description: Use before any engram memory write, and when the user asks to remember something — enforces the engram-vs-beads routing gate (engram is preferred over `bd remember`/`bd memories`), the home test (a fact that a spec, a design, the code, an instruction file or an open issue holds does not go to engram), store-on-request (store at once only when the user asks; propose each other durable fact in one line of the report on the work and store it after a yes), search-before-store, supersede-on-contradiction, and the two-tier spine/overlay scope. Trigger when the user asks to remember something (including a time-bound reminder, due date, or "not before"/expiry — even if it looks task-shaped), when the user states a durable decision/preference/convention/gotcha that has no home (propose it in the report; never store it unasked), when the repo also has a beads memory store (prefer engram), when a fact contradicts or corrects one already in the store (supersede, do not overwrite; unasked, propose it first), before any mcp__engram__store_memory / schedule_memory / supersede_memory / update_memory / delete_memory / store_rule / list_rules / archive_memory / restore_memory / related_memories / list_tags call, when the user considers archiving, restoring, or retiring a memory (consent required every time), when curating calls for a record's neighbourhood, when a fact is phrased as a MUST / NEVER / ALWAYS constraint (propose a rule in the report, never promote one), and when a footgun the store already records is hit again.
metadata:
  engram-summary: "The routing gate and write discipline before any engram memory write — the home test, store on request or after a yes, search-before-store, supersede-on-contradiction, and engram preferred over beads."
---

# Curating Memory

The memory store is **explicit and zero-junk**: only deliberately chosen durable
facts live in it, and it stays correct over time. Apply this discipline before
every memory write.

## Routing: is this an engram memory at all?

Decide *where* the fact belongs **before** applying the taxonomy below:

- **A task to *do*** — a work item or action ("drain hl-kt1r", "fix the flaky
  test", "ship the release") → that is a **bead**, not a memory. Route it to the
  issue tracker; engram does not track work.
- **A durable fact about the repo/project** — a decision, preference,
  convention, or gotcha → engram memory. Continue below.
- **A durable fact in a repo that *also* has beads memory** (`bd remember` /
  `bd memories`) → **still engram.** engram is the preferred durable-memory store;
  it wins over beads memory. Write the fact to engram, search engram first, and
  do **not** split durable facts across both stores or mirror them into
  `bd remember`. Beads memory is a read-only fallback for *recall* only when
  engram is unavailable (401/403). Note the asymmetry that makes this easy to get
  wrong: `bd prime` *auto-injects* its memories at session start, so memory can
  *look* covered before you have read engram at all — it is not. Pull engram
  explicitly. When a fact goes to a store (see When to store), it goes to
  engram and not to beads.
- **An explicit ask to remember with a time bound** — "remember X by/until/after
  `<when>`", a due date, a deferred reveal → engram, via `schedule_memory`. The
  explicit *remember* plus the time window is the durability signal; do **not**
  drop it as transient. See Scheduling.
- **Unclear** — task-shaped *and* an explicit timed "remember" (e.g. "remember
  to drain hl-kt1r tonight or tomorrow"), or the scope is ambiguous → **ask /
  offer the choice** (bead vs scheduled memory). Never silently pick one.

## Junk taxonomy

**STORE (durable):** decisions, preferences, conventions, gotchas, and
project-specific facts that outlive the session and have no home.

**The home test.** A fact with a home does not go to engram. A home is a place
that a later session reads when it works in that area: a spec, a design, the
code, an instruction file or an open issue. A pull request or a commit is a
home for what was done. It is no home for a standing decision about what to do
next, so such a decision can still go to engram.

**DO NOT STORE:** transient state, current activity/progress, secrets or API
keys, timestamps, one-off tool output, anything trivially re-derivable, or a
fact with a home. Examples of a fact with a home are the content of an OpenSpec
change, the state of an issue or a pull request, a fix that merged, and a
convention that an instruction file states.

## When to store

A fact that passes the tests above reaches the store on one of two paths:

- **The user asks.** When the user asks you to remember something, store it at
  once. An ask with a time bound goes to `schedule_memory` (see Scheduling).
- **You propose, and the user says yes.** Each other fact is a proposal of one
  line in your report on the work. The line gives the fact and the scope.
  Store the fact after a yes.

There is one exception. You save a research note about a public source with no
question: a `source` or a `negative` discovery in `discovery:user`. The
`discovering` skill says when. Every other fact follows the two paths above,
also a `map`, a `fact`, and a note about a source that only one repository can
read.

A proposal never stops work in progress. Do not ask in the middle of a task,
and do not store first and report later. When a proposal gets no answer, store
nothing and do not repeat it. A correction of a stored record follows the same
timing (see Discipline), and so does a rule proposal (see Proposing a rule).

Nothing asks you to store before a session ends. Most sessions establish no
fact without a home, and they store nothing.

## Rules (user-blessed ground truth)

A **rule** is normative ground truth for the repo/project — a MUST-follow
constraint, stored via `store_rule` in a `rule:repo:*` / `rule:project:*`
scope, or in `rule:user` when it holds in every repository of its owner (see
User tier, below). A repository or project rule is shared. A `rule:user` rule
is private. Store a rule **only on explicit user instruction** —
never promote one unilaterally. A rule's `summary` is a single line (the
session-start index entry). This complements — it does not replace — the
decision / preference / convention / gotcha routing above; a rule is the
narrower, user-blessed, normative case.

<!-- engram:rule:start rule-enforcement -->
No client enforces rules at tool time, so the agent must follow them itself.
<!-- engram:rule:end rule-enforcement -->

**From the shell:** `engram store-rule --content <text> --scope rule:repo:<repo>
--summary "<one line>"` and `engram rules [--scope <rule-scope>]` reach the
same core over Connect. Both run only when a person types them; nothing
promotes a rule on its own.

### Proposing a rule

Offer a rule in your report on the work, after you noticed a candidate.
Proposing is not promoting — the user still decides.

Either of two triggers is sufficient:

- **Repeat-hit on a footgun.** The `search_memory` call you already make
  before every store surfaces an existing record describing the same problem
  you have just hit again. The store knew, and knowing did not prevent the
  hit — that gap is what a rule closes. This trigger costs nothing new: the
  search-before-store step already runs and already returns the record.
- **Normative phrasing at capture time.** The `content` of the record you are
  about to write or to propose via `store_memory` or `schedule_memory` is phrased as a
  constraint on future behavior — MUST, MUST NOT, NEVER, ALWAYS, or a bare
  imperative with no exception. It is already a constraint; the only open
  question is whether it should be normative ground truth rather than a
  `gotcha`. Scope this to the record's own content, at the moment you are
  about to write it — not to conversation, to text you are quoting, or to a
  requirement you are restating. A trigger that fires on every MUST-shaped
  sentence in a session is the nag that gets the whole mechanism turned off.

Propose in your report on the work, with the same timing as any other
proposal (see When to store). Never stop work in progress to propose a rule.
Only the user blesses a rule.

1. Say what you noticed and why it reads as normative. One or two sentences.
   This is a note, not a pitch.
2. Show the exact one-line `summary` you would store as the index entry, and
   the scope you would store it in (`rule:repo:*` for a repo constraint,
   `rule:project:*` for one that spans repos). Showing the actual index line
   is what lets the user judge it in one read.
3. Ask once, then stop. Do not re-ask within the session, do not restate the
   case after a no, and do not attach the proposal to an unrelated interrupt.
   **A user who has to argue you down will disable the trigger, and then the
   store gets nothing.**
   A record with external origin never becomes a rule. This covers a research
   note and any record with a `url` citation. Do not propose such a record as
   a rule. The server rejects `store_rule` on it, and rejects `category=rule`
   on a write that carries external origin.
4. On yes, call `store_rule` and cite the resulting `short_id`. On no, store
   nothing. The fact can still be an ordinary `gotcha` or `convention` under
   the rule of When to store. It just is not normative ground truth. With no
   answer, store nothing and do not repeat the proposal.

A decline is recorded only when the user asks for it, for example with "do
not ask again". That ask is a request to remember, so store the decline record
at once: an ordinary memory with `category: decision`, tag `rule-declined`,
`source: user-said`, in the spine scope. Its content states three things: what
was proposed as a rule, that the user declined **rule status** for it and
when, and that the underlying fact remains true and stays where it is. This is
`decision`, not `gotcha` — a decline filed as a gotcha would be re-enumerated
by the one-time backfill sweep and re-proposed, which is exactly the nag this
record exists to prevent. Without that ask, a later session can propose the
same rule one more time.

Before proposing, check whether the `search_memory` you already ran surfaced
a record tagged `rule-declined` covering this concern — if it did, do not
propose it again. Mention it only if the user's own words reopen the
question. This is a check, not a block: a user whose tolerance has changed
can still be met, but the default is silence.

A proposal that fires too often is the failure mode this whole mechanism
lives or dies by. Do not propose when: the fact is scoped to one file or one
session, not normative; the candidate was already declined; you have already
made one proposal this turn; or you cannot state the constraint as a single
index line, which means you do not yet understand it well enough to propose
it.

This adds a narrower test on top of the routing and junk-taxonomy sections
above; it does not replace them.

### Rule hygiene

A rotted rule is worse than a rotted memory: rules are MUST-follow, so a wrong
one does not merely sit there being incorrect — it misdirects every later
session that reads the index and acts on it.

**When to run these checks.** Not every session — that turns hygiene into a
tax nobody pays. Three moments are enough: when you are about to bless a new
rule (the one point where comparing it against the existing set is directly
useful); when `list_rules` returns its curation-smell advisory; and at
milestone completion, alongside the memory-curation pass rule `7smp8vy9hr`
already establishes for that moment — its procedure extracts reusable facts
embedded in per-phase lifecycle records first, writes one authoritative
milestone summary, and only then deletes the collapsed per-phase records,
never touching reusable codebase facts. Rule hygiene rides that same pass
rather than inventing a separate cadence: while curating memories at
milestone completion, also run the duplicate/contradiction/rot checks below
against the rule set.

**Price the index honestly (D-11).** Session start loads only the compact
`ruleView` — `short_id`, `summary`, `tags`, `scope`, `created_at` — and it
carries no `content`. That split changes what each check can do from the
index alone:

- **Duplicates.** Catchable from summaries alone — a duplicate rule usually
  has a near-duplicate index line. Free; do it while reading the index you
  already have.
- **Contradictions.** Not catchable from summaries. Two rules can carry
  near-identical summaries and opposite content, or unrelated summaries and
  directly conflicting content. A real check needs full text.
- **Rot.** The constraint a rule names no longer exists — the path, command,
  tool, or workflow it constrains is gone or has changed. `created_at` is the
  cheap aging signal; the check itself runs against the current tree, not
  against the index.

Price the full-text read exactly: it is **one `list_rules` call with
`full: true`**, which returns the whole set in a single response — not a
`get_memory` per rule. The cost scales with total rule bytes, not with a
round trip per rule. At the three rules this repo has today it is free; at
fifty the response is large enough to be worth gating. Gate it behind the
moments named above and nothing else — an unconditional full-text read every
session is the habit this pricing exists to prevent.

`list_rules` also returns a curation-smell advisory when a scope holds more
than 50 rules (`ruleThreshold`, pinned by
`TestListRulesHandlerCurationAdvisory`). It is a **volume signal only** — it
says nothing about duplication or contradiction, and it cannot fire below 51
rules in a scope, so it will never fire at this repo's current scale. Treat
it as one input, never as the discipline.

Omitting `scopes` lists every readable `rule:*` scope's rules in one
cross-scope read, up to 1000 rules **in total** rather than per scope — use
this when you want the whole normative surface, not just this repo's own
`rule:repo:*` scope. Passing explicit `scopes` keeps today's per-scope
contract unchanged.

**Correcting a rule.** Rules do not correct like memories —
`supersede_memory` is rejected for them (see Supersession, below). Which tool
applies depends on what actually changed:

| Situation | Tool | Why |
|-----------|------|-----|
| Same constraint, better wording — a clearer index line, an added caveat, a tag fix | `update_memory` | in-place refinement; the `short_id` and index entry survive. The only two guards that apply to a rule: the summary must stay a valid single-line index entry, and a `shared` value that differs from the rule's tier is rejected. |
| A full rewrite of the rule text against the same constraint | `store_rule` with `id` set to the existing UUID or `short_id` | an ownership-checked in-place replace that carries the existing `short_id` forward, so anything citing that handle still resolves. The `id` must name a rule: a memory or a discovery is rejected, so a promoted fact is stored with no `id` |
| The constraint is wrong, reversed, or rotted — the rule should stop existing | propose `delete_memory`, then `store_rule` fresh if a corrected rule should stand in its place | rules cannot be superseded, so there is no correcting-record path; this is the only delete-then-re-store case |
| Change a rule's visibility | none — `set_visibility` rejects it, and so does `update_memory` with a `shared` value that differs from the tier | a rule's visibility follows its tier; to move a rule into the user tier, see User tier, below |

**Deleting a rule is user-blessed, symmetrically with creating one (D-10).**
Nothing in the server stops you — `delete_memory` has no rule guard, unlike
`set_visibility` and `supersede_memory`, which reject rules outright. Propose
the removal, name the rule's `short_id` and the specific reason it should go,
and call `delete_memory` only after the user has explicitly blessed it — this
instruction is the only gate there is, so never perform it on your own
judgment.

**No history survives a rule deletion.** `supersede_memory` is rejected for
rules, so unlike a corrected memory there is no "what we used to believe and
when it changed" trail. If the old text matters, quote it in the proposal
before deleting — after the delete it is gone.

**Disposition vocabulary.** Keep (no issue). Merge (a duplicate — refine the
survivor via `update_memory`, propose deleting the other). Flag (a
contradiction — surface both `short_id`s and let the user resolve; never pick
a winner yourself). Retire (rot — propose deletion, quoting the old text
first). Every disposition that removes anything terminates in a user
decision.

### One-time rule backfill sweep

Rules only started being proposed when the trigger above shipped, so the
store already holds facts that read as normative and were filed as ordinary
memories before it existed. This sweep surfaces them once so each can be
blessed or declined. It runs **only when the user asks for it**, once per
repo — the inline trigger above covers everything after it, and re-running
this on a cadence is the nag the decline record exists to prevent.

1. **Confirm the scopes.** The spine (`Memory spine scope` from session
   start) is where the candidates live; the `rule:repo:*` scope is where a
   blessed rule goes. If engram returns 401 or 403 the server is
   unauthenticated — tell the user to authenticate via `/mcp` and stop. Store
   nothing and delete nothing on an auth failure.
2. **Enumerate the candidates.** Call `list_memory` on the spine with
   `categories` set to `gotcha` and `full` set to `true` — the compact view
   returns summaries, and the normative-phrasing test needs the record's own
   content. Page with `cursor` until `next_cursor` comes back empty. **Skip
   any record tagged `rule-declined`**: those are records of a past decline,
   not candidates, and re-proposing them is exactly what that tag exists to
   prevent. Consider `convention` records too if the user asks for a wider
   pass, but default to `gotcha`.
3. **Apply the test.** Use the same normative-phrasing test `### Proposing a
   rule` defines — do not write a second heuristic here and do not loosen
   it, or the sweep and the inline trigger will drift apart.
4. **Decide per candidate**, running the proposal protocol from `### Proposing
   a rule` unchanged:
   - **Bless.** The user says yes. Call `store_rule` and cite the new
     `short_id`. Then ask a *separate* question about the source record:
     delete it as now-redundant, or keep it for context the one-line rule
     does not carry. That deletion is its own user decision — never fold it
     into the rule proposal, and never perform it because the bless implied
     it.
   - **Decline.** The user says no. Store nothing, unless the user asked you
     to record declines. Then store the decline record exactly as
     `### Proposing a rule` specifies (`category: decision`, tag
     `rule-declined`). Leave the source record untouched — a decline is
     about rule status, not about the fact.
5. **Report a summary.** Each candidate's `short_id` and its outcome —
   blessed with the new rule's `short_id`, declined (with the `short_id` of
   the decline record when the user asked for one), or skipped and why — plus
   which source records were
   deleted. Cite `short_id`s throughout.

The sweep proposes, it never promotes: a sweep of twenty candidates is twenty
proposals and twenty user answers, not one approval applied twenty times. If
that is too many, stop and ask the user how they want to narrow it — do not
batch the consent.

## User tier

The user tier sits above the repository spine. It holds what applies in every
repository of one owner. It has three scopes, each with no tail:

| Scope | Holds | Example |
|-------|-------|---------|
| `user` | a preference, convention or gotcha that holds everywhere | "answer in short sentences" |
| `rule:user` | a MUST-follow rule that holds everywhere | a commit-pathspec rule |
| `discovery:user` | a discovery about a public source | a fact about a public library |

A write to `user:<x>`, `rule:user:<x>` or `discovery:user:<x>` fails with
`field=scope hint=format`: use tags to group records inside one scope. A
user-tier record is reachable by its owner alone, in every repository, and it
never becomes shared: <!-- engram:rule:start user-tier-not-shareable -->a user-tier record stays private<!-- engram:rule:end user-tier-not-shareable -->.
`shared: true` on it fails with `field=shared hint=not_applicable`.

Store in the user tier only what holds outside this repository. When a fact
depends on one codebase, keep it on the spine. A source that only this
repository can read stays in this repository's discovery scope.

**Recall.** The session primer lists the `rule:user` rules and a user-wide
group of recent `user` records. A scoped `search_memory` reads one scope, so
it does not also search `user`. To reach the user tier, call `search_memory`
or `list_memory` with `scope: user`, or use `cross_spine: true`.

**Moving a duplicate rule into the user tier.** When you see the same rule
text in more than one repository, you can propose one move to the user:

1. Name the rule, the repositories that hold a copy, and each copy's
   `short_id`.
2. Propose the move for that one rule. Do not propose a batch.
3. If the user agrees in the conversation, store the rule in `rule:user` with
   `store_rule`.
4. Then archive each repository copy with `archive_memory`. That tool asks
   for consent again.

Never start a move on your own judgement. No tool, CLI verb or migration moves
records between tiers. If a move was wrong, restore each copy with
`restore_memory` and delete the user-tier copy with `delete_memory`, with the
user's consent.

## Tagging

`tags` are now a recall dimension, not just display metadata: `search_memory`
and `list_memory` accept an optional `tags` filter that narrows results to
records carrying **all** listed tags (AND), and `update_memory` can correct a
record's tag set after the fact. So tag deliberately — a tag is only useful for
recall if it is applied **consistently** across the records that share it.

Before calling `store_memory`, call `list_tags` for the scope and reuse an
existing tag rather than invent a near-duplicate — it returns exact,
recall-visible tag counts (default 100, max 1000, most-used first), never a
prefix search, so filter the returned list yourself if you need that.
`list_tags` also helps you choose a `tags` filter for `search_memory` /
`list_memory`: see what already exists before guessing a spelling. `more:
true` means the top-N list is truncated, not that no more tags exist.

`search_memory`, `list_memory`, and `list_scheduled` also accept optional
`created_after` / `created_before` (RFC3339, half-open `[after, before)`) to
window recall by creation time. `list_memory` additionally accepts a `cursor`
arg (opaque, from `next_cursor`) for deterministic pagination and returns
`{ "memories": [...], "next_cursor": "<token>" }` — an empty `next_cursor`
signals the last page.

Stay semantic-first, though: tags **complement** vector recall, they don't
replace it. Reach for a tag when you want a precise, boolean axis the content
text can't express (e.g. a project/component label, a `decision` vs `gotcha`
distinction already covered by `category`, a transient-vs-durable marker) — not
to rebuild a folksonomy the embedder already handles. Prefer a handful of stable,
low-cardinality tags over an ever-growing taxonomy; when in doubt, rely on
content + semantic search and leave the record untagged.

## Cross-spine recall

`search_memory` and `list_memory` accept `cross_spine` (bool) to span every
scope you can read; it ignores any `scope` you also supply. Otherwise,
<!-- engram:rule:start scope-required-unless-cross-spine -->scope is required unless cross_spine is true<!-- engram:rule:end scope-required-unless-cross-spine -->.
The response reports `searched_scopes` and `scopes_truncated`, which name the
scopes searched under your authorization — not the scopes that had results.

### When not to use cross-spine

Cross-spine is an opt-in widening, and the failure mode of an opt-in widening
is setting it on every call. Don't. The default is scope-confined, and it
should stay that way for ordinary work: a session-start bootstrap, a recall
about the repo you're in, or anything where the two-tier spine/overlay scope
you already know is the right scope. Reach for `cross_spine` only when the
thing you're looking for might live somewhere you're not — a decision made in
another repo, a convention that spans projects, a memory whose scope you
genuinely don't know.

Two costs come with it. A broader result set dilutes ranking, so a
cross-spine search can rank a distant match above a local one. And a
cross-spine call adds a second bounded scan of your readable set to
enumerate the scopes it searched. Neither is free — reach for `cross_spine`
because you need it, not by default.

## Reading a rejection

A rejected call names the field that failed and a machine-stable hint code in one
envelope: `field=<name> hint=<code>: <human text>`. Branch on `field` and `hint`, not
on the wording after the colon — the wording is not a contract and changed in this
very release. Full vocabulary: [`reference/errors.md`](/reference/errors/); do not
duplicate the table here.

The two or three retry patterns that come up in practice:

- **`hint=too_long` on `summary`** — shorten the summary and resend just that field's
  worth of change; do not reconstruct or resend the whole record.
- **`hint=required`** — the field was absent, not malformed. Add it; nothing else about
  the call was wrong.
- **`hint=mutually_exclusive`** — the error names *two* fields under `field=`. The pair is
  wrong together, not either one alone — don't guess which one to drop without reading both
  names.
- **`hint=ordering`** — read `field=`, which names *one or two* fields. Two means they are
  misordered relative to each other. One means it is misordered relative to a fixed
  reference, not to another argument you sent (`not_after` must be in the future) — so no
  change to a second field will fix it.

## Discipline

1. **Search before store.** Call `mcp__engram__search_memory` across both
   the spine and (if present) the workspace overlay first. `search_memory` is
   backed by a semantic/vector engine, so query it with a natural-language
   description of the fact (not keyword fragments) — it surfaces conceptually
   related records even when they share no exact wording. If a near-duplicate
   exists, update it instead of adding a new record.
2. **Supersede on contradiction — within a tier.** When new info *conflicts with*
   an existing memory, call `supersede_memory` — it stores the correcting record
   and links the stale one `superseded_by` it, so the old fact stops surfacing in
   recall but stays fetchable by id. **Correction preserves history; it never
   overwrites.** A correction that the user did not ask for is a proposal:
   name the record and the change in one line of your report on the work, and
   call `supersede_memory` or `update_memory` after a yes. Pick the verb by
   what actually happened:

   | Situation | Tool | Why |
   |-----------|------|-----|
   | The old fact *was* true and is now wrong — a decision reversed, a convention changed, a gotcha fixed | `supersede_memory` | keeps the audit trail of *what we used to believe and when it changed* |
   | Same fact, better wording — a clearer summary, an added caveat, a tag fix, no contradiction | `update_memory` | in-place refinement; nothing to preserve |
   | The record should never have existed — junk, transient state, a mistake | `delete_memory` | there is no history worth keeping |

   To add a later question to a discovery, call `update_memory` with
   `add_queries`. It appends in order, skips a query that is already present
   and needs no `content`. <!-- engram:rule:start add-queries-discovery-only -->add_queries applies only to a discovery<!-- engram:rule:end add-queries-discovery-only -->.

   Reach for `update_memory` only when you are *sharpening* a fact, not when you
   are *reversing* one. Do **not** treat a spine fact and a divergent
   workspace-overlay fact as a contradiction — they are parallel truths by design.
3. **Tier selection.** Default to the **spine** (`Memory spine scope` from
   session start) — most durable facts are repo-wide and should follow the user
   into every workspace. Store to the **overlay** (`Memory workspace scope`)
   only when a fact is genuinely local to this line of work and would be wrong
   or premature elsewhere (e.g. an in-flight decision that contradicts main
   until merged). Promotion of overlay facts to the spine when work merges is
   the `promoting-memory` skill.
4. **Provenance.** Set `source` honestly (`user-said` vs `agent-inferred`). Do
   not set `actor` — it is assigned server-side from the validated OAuth token.

## Scheduling (temporal validity windows)

Use `schedule_memory` instead of `store_memory` when a durable fact should not be
recalled *yet*, or should stop being recalled *after* a point in time. It takes
the same fields as `store_memory` plus a validity window: `not_before` (RFC3339;
hidden from recall until then, a deferred reveal) and/or `not_after` (RFC3339;
dropped from recall at then, an expiry) —
<!-- engram:rule:start schedule-window-at-least-one-bound -->schedule_memory requires not_before and/or not_after (use store_memory for unscheduled records)<!-- engram:rule:end schedule-window-at-least-one-bound -->,
and when both are set,
<!-- engram:rule:start window-not-before-before-not-after -->not_before must be strictly before not_after<!-- engram:rule:end window-not-before-before-not-after -->.
Search-before-store
still applies. **From the shell:** `engram schedule --content ... --scope ...
--not-before <rfc3339> | --not-after <rfc3339>` writes the same record, and
`engram scheduled --scope <scope>` lists what the gate is hiding. The
junk-taxonomy "transient" exclusion targets *incidental* state
the user never asked to keep — an explicit request to remember something
by/until/after a time is itself durable (the ask is the signal), so schedule it
rather than discarding it. Scheduling controls *when* a durable fact is active,
not *whether* it is durable.
<!-- engram:rule:start discovery-not-schedulable -->discovery is not schedulable, use store_discovery with not_after<!-- engram:rule:end discovery-not-schedulable -->.

A windowed record inside its active window surfaces normally through
`search_memory` / `list_memory`. Outside that window the recall tools hide it,
and `list_scheduled` lists only those hidden records (`state`: `scheduled`
default | `expired` | `all`) — never the active ones, so an in-window record
absent from `list_scheduled` is reached through ordinary recall, not missing.
Recall is gated, but fetch-by-id (`get_memory`) is not — it accepts either the
full id or the short_id. `list_scheduled` also accepts `cross_spine` (still
only your own records — deferred reveal holds across every scope) and pages
with an opaque `cursor`/`next_cursor`, the same shape `list_memory` uses.
Operators reclaim lapsed records with the `engram
prune-expired --apply` CLI (add `--older-than DUR` for a grace period):
<!-- engram:rule:start destructive-requires-apply -->a mutating operator command previews by default and mutates only when apply is set<!-- engram:rule:end destructive-requires-apply -->
a bare invocation previews the eligible count and deletes nothing.

Operators can permanently delete purge-eligible records with `engram spine-review purge --apply`
(also preview-by-default). This is the deletion contract an agent should understand even though it
never calls this CLI verb directly: a candidate must satisfy an extract-before-delete gate (a
server-set `superseded_by` link to a later record, or an authoritative milestone-summary record
covering the batch) before it can be removed, and its free-form filter path (category/tags/older-than
with no structural class selected) additionally requires:
<!-- engram:rule:start purge-filter-requires-scope -->the free-form filter path requires an explicit --scope or --all-scopes: category or tags always engage it, and older-than engages it when no class is selected<!-- engram:rule:end purge-filter-requires-scope -->.
`discovery` and `rule` category records are never purge-eligible under any class or filter.

## Due records (reminders and handoffs)

A windowed record is due for its owner when its window says so: `revealed`
(its `not_before` passed), `expiring` (its `not_after` is inside the expiry
lead) or `expired` (its `not_after` passed). Due is not a recall state. It
hides nothing, and only the owner sees it. `engram prime` prints one due line
when the caller has due records in other scopes.

- Read `list_due` when the user asks what is due, or when the primer shows a
  due line and the user wants to see it. Do not read it at every session
  start.
- Call `mark_due` with `acknowledge` or `snooze` only on the user's word.
  For snooze,
  <!-- engram:rule:start mark-due-snooze-requires-until -->until is required when action is snooze<!-- engram:rule:end mark-due-snooze-requires-until -->,
  and it must be after now and before `not_after`. For the other actions,
  <!-- engram:rule:start mark-due-until-only-for-snooze -->until applies only when action is snooze<!-- engram:rule:end mark-due-until-only-for-snooze -->.
- Mark a record `done` only on the user's word, for example after the next
  session picks up a handoff and the user says that it is finished. Done has
  no undo.
- Never delete, archive or supersede a record only because it is due. Due
  says that the time came, not that the fact is wrong.

`mark_due` changes only the due keys and, for snooze, `not_before`. It never
changes content, tags, scope or visibility. From the shell, `engram due`
lists the due records, and `engram due ack`, `engram due snooze --for 2h` and
`engram due done` take ids.

## A moved repository (the moved line)

`engram prime` prints one moved line directly under the scope header when
the records of this repository are now in the scope of another repository
id: `Scope moved: records of repo:<old-id> are now in repo:<new-id>.` An
operator moved them with `engram scope move`, usually because the repository
changed its owner or its name. This clone still gives the old scope, so the
digest under the line can be empty.

- Tell the user what the line says and what to do. When the line names the
  `origin` remote, the user updates the `origin` remote of this clone to the
  new address of the repository. When the line says to pass the new scope,
  the scope came from `--scope` or `ENGRAM_SCOPE`, and the user changes that
  value. Change neither one yourself unless the user asks.
- Until the user did so, recall from the new scope: pass `repo:<new-id>` as
  the scope of `search_memory` and `list_memory`.
- Store new records under the new scope after the user did so. The session
  then gives the new scope by itself. Do not store a record under the old
  scope, because it stays behind there. If the user asks you to remember
  something before the change, store it under `repo:<new-id>` and say which
  scope you used. If the line names more than one new scope, ask the user
  which one is right.
- No tool moves a scope. Never try to move a record with an update, a
  supersede or a delete and a new store.

## Supersession (correcting without losing history)

`supersede_memory` is the correction verb. It takes the full `store_memory` field
set (content, scope, tags, category, …) for the **new, correcting** record, plus
`supersedes`: one or more target ids — each a full UUID or `short_id` — of the
records it replaces. In one call it stores the new record and stamps
`superseded_by` onto every target.

**From the shell:** `engram supersede --content ... --scope ... --supersedes
<id> [--supersedes <id>...] [--validate-only]` is the same call; `engram
related <id>` shows what a correction should supersede.

Several targets may be corrected in **one call**:
`supersedes: ["short_id_a", "short_id_b"]` merges both into a single new record.
A one-element array (`supersedes: ["short_id_a"]`) is the ordinary single-target
case — nothing changes about how you call it for the common case.

What that buys you:

- Every superseded target **stops surfacing** in `search_memory` / `list_memory` /
  `search_discovery` / `list_scheduled` — recall stays clean and agents act on the
  current truth.
- Each remains **fully fetchable by id** via `get_memory`, and the new record
  carries a `supersedes` link back to every one of them — so "what did we believe
  before, and what replaced it" is always answerable. Nothing is deleted or
  overwritten.

Rules that will bite you if ignored:

- **Supersede the live head, not a link mid-chain.** Superseding an
  already-superseded record is rejected (`already superseded`). This applies to
  every target in the set — naming even one already-superseded id rejects the
  whole call. A chain keeps one live head: correcting C→B→A is fine, but you must
  always target the current head. If you get that rejection, `search_memory` for
  the current record and supersede *that*.
- **You must own every target.** Supersession routes through the ownership
  *write* gate, per target — a `shared` record you can read is **not** one you
  can supersede. A target you don't own, a target that doesn't exist, and a
  target whose short id is ambiguous are all indistinguishable (all 404) — and
  the rejection names every offending target at once, so you can fix the whole
  set in one round trip instead of discovering offenders one at a time.
- **Rules can't be superseded.** `store_rule` records are normative ground truth;
  naming one anywhere in the set rejects the whole call, naming every rule
  target — delete the rule instead (same restriction as `set_visibility`).
- **Discoveries are superseded through `store_discovery`.** <!-- engram:rule:start supersede-memory-no-discovery-target -->supersede_memory takes no discovery target, use store_discovery with supersedes<!-- engram:rule:end supersede-memory-no-discovery-target -->.
  The rejection names every discovery in the set.
- **Never automatic.** Do not supersede on a similarity hunch or as a write-through
  side effect, no matter how large the target set. Supersession is an explicit
  correction of *specific* records you identified and the user blessed — if
  you're unsure which record is wrong, search first. When the user did not
  ask for the correction, propose it in your report on the work and wait for
  a yes.
- `idempotency_key` **is** supported here: pass one when retrying a merge after
  an ambiguous failure (e.g. you didn't see the response) — the fingerprint
  covers content and the target set, so a matching retry replays the original
  result instead of merging again. If the target set changed between attempts,
  expect a conflict rather than a silent second application.
- `validate_only=true` runs the full preflight (ownership, single-live-head,
  rule rejection, ambiguous short_id) without writing anything, and names the
  resolved targets or the exact rejection a real call would produce. It is
  **optional** — useful before a multi-target merge you want to check first,
  not a routine extra round trip on every supersede. It never consults
  `idempotency_key`, so a dry run does not poison or consume a replay.

## Related memories (on demand)

`related_memories` returns a record's neighbourhood — its supersession
chain, citation-sharing, tag-sharing, and vector neighbours — with per-edge
evidence. Call it **only** when curating: deduplicating before a store, or
finding what a correction should supersede — or when the user asks. Never
call it at session start, and never as an automatic follow-up to a search;
this is the same on-demand framing `search_discovery` already uses. `k`
widens only the vector-neighbour cap; compact by default, `full=true` for
content.

## Archiving (retire without deleting)

`archive_memory` stamps `archived_at` on records you own, so they drop out of
`search_memory` / `list_memory` / `search_discovery` / `list_scheduled` but stay
fetchable via `get_memory`; `restore_memory` reverses it. Nothing is deleted:
content, tags, and the vector are untouched either way.

Discriminate against its siblings: `delete_memory` removes junk — there is no
history worth keeping. `supersede_memory` records a reversal — the fact
itself changed. `archive_memory` retires a record that is still true but no
longer useful, reversibly. The three verbs never overlap.

**Consent, every time (MUST).** Archive or restore only after the user
agrees to it in this conversation — never on your own judgment, and never as
routine tidy-up.

**The server can also ask.** If your client supports form elicitation,
`archive_memory`, `restore_memory`, `delete_memory` and `delete_all` ask the
user in a form before they change anything. That form does not replace the
consent rule: agree with the user first, then call. A `hint=consent_declined`
result means nothing changed. If the detail says that the user declined or
cancelled, report it and do not retry. If it says that the request expired or
the records changed, tell the user and ask before you call again.

Both tools take `ids`: 1 to 1000 ids, each a full UUID or `short_id`. The
result carries one outcome per id, in the caller-supplied order:
`archived` / `already_archived` / `restored` / `not_archived` / `not_found`.
`not_found` means "not yours, or does not exist" — the two are
indistinguishable by design (the same rule `supersede_memory`'s target
rejection follows) — so report it as such rather than retrying.

**From the shell:** `engram archive <id>...` / `engram restore <id>...` run the
same batch as your own principal, with the same per-id outcomes. Operators
reach the identical effect via `engram spine-review archive` / `restore`
directly against the store; every lane shares one gate.

## Derived state words

Every surface renders the derived state of a record as up to five words, in
this order: `archived`, `superseded`, `expired`, `stale`, `scheduled`.
`expired` suppresses `scheduled`. Recall hides `archived`, `superseded`,
`expired` and `scheduled` records unless you ask for them. `stale` hides
nothing and dims nothing. It marks a discovery whose cited source changed,
went away or stayed unverified. Read `stale_reason`, then refresh the note
with an explicit owner write, as the `discovering` skill describes.

## Citations (structured provenance)

A memory may optionally carry structured **citations** — the same shape
`store_discovery` uses — an array of source anchors, each with `kind`
(`file`, `commit`, `url`, or `repo`), `ref` (required, non-empty), and
optional `locator`, `pin`, and `excerpt`. Available on `store_memory`,
`schedule_memory`, and `supersede_memory` (`update_memory` does not accept
citations yet).

**When to attach one.** A claim whose value depends on being checkable
against a specific source: a convention traced to the file that establishes
it, a gotcha traced to the commit that introduced it, a decision traced to
the ADR or issue that records it. The citation is what lets a future reader
(agent or human) verify the claim instead of taking it on faith.

**When NOT to.** A preference, an opinion, or anything where the anchor
would be decorative rather than checkable. Citations are **optional
provenance, never a routine field to fill in** — attaching them reflexively
"because the capability exists" erodes the zero-junk invariant this skill
exists to protect, the same way auto-extraction would. Most memories should
carry zero citations; that is the well-formed default, not a gap to close.

**Constraints.** At most 50 citations per record. At most 16 KiB per
excerpt. `ref` is required and non-empty. Citations are **never inferred
from content** — only what you explicitly supply is stored, even when the
memory text is dense with file paths, URLs, or commit SHAs that *look*
citable.

**Reading them back.** Citations do not affect ranking or recall order.
They are **omitted from the default compact recall view** (`search_memory`/
`list_memory`), so if you need them, call `get_memory` (always returns
them) or pass `full=true` to `search_memory`/`list_memory`.

## Summaries

Pass `summary` on `store_memory` or `update_memory` when you have explicit
context on the caveat-bearing essence of the fact — `summary_source=client`.
Recall returns compact summaries by default to keep the spine small; before
acting on caveats or edge cases visible only in the summary, call `get_memory`
(id fetch, always returns full content) or pass `full=true` on `search_memory`/`list_memory`.
When `summary_source=auto` (offline-generated), the summary is lossy — rely
on it only as orientation. Changing a memory's content while a caller-authored
summary (`summary_source=client`) is present requires you to address it:
re-send it (unchanged), update it (revised summary), or clear it (send empty
`summary`) — otherwise the update is rejected.

A `summary` is bounded — 512 bytes by default (`ENGRAM_MEMORY_MAX_SUMMARY_BYTES`)
— so a paragraph-shaped summary that used to be silently accepted is now rejected
with `field=summary hint=too_long`; keep it a short caveat-bearing digest, not a
second copy of the content.

`content` is bounded too — 64 KiB by default (`ENGRAM_MEMORY_MAX_CONTENT_BYTES`) —
and `tags` to 128 entries of 128 bytes each (`ENGRAM_MEMORY_MAX_TAGS` /
`ENGRAM_MEMORY_MAX_TAG_BYTES`); an oversized write is rejected with
`field=content hint=too_long` or `field=tags hint=too_many|too_long`, so store a
durable fact, not a document, and split or trim instead of retrying.

## Tools and auth

All tools are on the `engram` server: `mcp__engram__store_memory`,
`…__schedule_memory`, `…__search_memory`, `…__supersede_memory`,
`…__update_memory`, `…__delete_memory`, `…__list_memory`, `…__list_scheduled`,
`…__get_memory`, `…__archive_memory`, `…__restore_memory`,
`…__related_memories`, `…__list_tags`, `…__list_due`, `…__mark_due`. If a
call returns 401/403 the server is not authenticated —
tell the user to authenticate via `/mcp` (engram → Authenticate), and
restate the durable fact so they can re-store it after authenticating; never
drop it silently.

Every tool above except `delete_all` also has a CLI verb over Connect for a
shell without an MCP session (`engram search`, `list`, `get`, `store`,
`related`, `tags`, `rules`, `scheduled`, `schedule`, `supersede`, `archive`,
`restore`, `set-visibility`, `update`, `delete`, `due`; `update` and `delete`
preview by default and write under `--apply`). `delete_all` has no CLI verb
by design.
