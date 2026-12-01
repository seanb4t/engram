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
