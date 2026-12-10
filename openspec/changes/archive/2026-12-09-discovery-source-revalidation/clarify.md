# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: Does a stale note leave recall, like an archived or an expired note?

**Answer:** No. `stale` is a fifth derived state that flags a record and does not hide it. The
owner gave this answer in the direction of 2026-12-01.

### Q2: Does the server check sources by a sweep, or when a note is used?

**Answer:** On use. A lookup that returns a note with an old check queues one conditional GET,
in the pattern of HTTP stale-while-revalidate. The owner gave this answer in the direction of
2026-12-01 and in #1094.

### Q3: Is revalidation on by default?

**Answer:** No. It is off by default, with an egress allowlist. The owner gave this answer in the
direction of 2026-12-01 and in #1094.

### Q4: Does this change refresh a stale note, for example by a new fetch and a new summary?

**Answer:** No. The change shows the stale state and leaves the refresh to an explicit call. A
worker job never changes content. The owner gave this answer in the direction of 2026-12-01.

### Q5: Does `update_memory` with content equal to the stored content clear the stale mark?

**Answer:** Yes. An `update_memory` call that sends `content` is the owner's confirmation that
the note is current, so it clears the stale mark even when the text does not change. The owner
gave this answer in the plan review of 2026-12-08.
