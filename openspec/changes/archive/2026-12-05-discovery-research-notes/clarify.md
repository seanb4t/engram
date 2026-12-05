# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: How long can a negative result live before it must expire?

**Answer:** Hours to days at most, under a ceiling that the server enforces from an operator
setting. The owner gave this direction on 2026-12-01. The default of 72 hours and the range of 1
hour to 7 days are design choices in design.md D5.

### Q2: Where does a research note about a source go?

**Answer:** Scope follows who can read the source. A public source goes to the user tier that
`user-scope-tier` adds. A source private to one repository stays in that repository's discovery
scope. There are no topic scopes. The owner gave this direction on 2026-12-01.

### Q3: Are the search terms a field or a set of tags?

**Answer:** A field, not tags. The owner gave this direction on 2026-12-01. Whether the field
exists on every record or only on discoveries stays open in design.md.

### Q4: Does the stored note hold the page?

**Answer:** No. The note is the distilled text, never the page. The owner gave this direction on
2026-12-01.

### Q5: Is a discovery with an expiry due?

The due job of #1132 flags each record with a window, of each category. So each `negative` note
showed in `list_due` as expiring and then as expired.

**Answer:** No. A discovery is never due, because its `not_after` is a cache lifetime and not a
reminder. `list_due`, `mark_due`, the due job and `engram prime` leave a discovery out. The owner
decided this on 2026-12-03 (engram record `jq7wcn9fh6`). The change folder of #1078 stays as it
is.

### Q6: How does a legacy record get `origin`?

**Answer:** A read derives it. If the stored key is `external`, or if the kind or a `url`
citation meets the rule, the read reports external origin. No migration step is added. The owner
decided this on 2026-12-03 (engram record `jq7wcn9fh6`). The plan review showed the reason: a
step that adds the key to only some records fails the additive check of `internal/migrate`.

### Q7: How does `store_rule` reject an external record?

The plan named a declared rule with `field=id hint=not_applicable`. The code shows that it cannot
bind. The surface gate needs the rule sentence on each commented proto field named `id`, and one
of them is in the imported `buf/validate` proto.

**Answer:** A typed sentinel, as the tier rejection of `store_rule` is. Connect maps it to
`failed_precondition`. The owner decided this on 2026-12-03.
