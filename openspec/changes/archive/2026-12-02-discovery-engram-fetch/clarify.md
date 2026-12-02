# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: Which part of the fetch tool ships before research notes (#1093) exist, and which part waits?

**Answer:** This change ships the shared outbound guard and the fetch provider interface. It also
ships the built-in fetch and reduction, the fetch tool on the three lanes (off by default), the
external mark and the signed receipt. Two parts wait for issues #1093 and #1094: lookup first, and
a store that names the receipt. A follow-up issue holds them. The pull request says
`Part of #1106`, so the issue stays open. The owner gave this answer on 2026-12-01.

### Q2: Does an operator configuration key permit a note to be stored at fetch time, or is the store always a separate call?

**Answer:** The store is always a separate, explicit call. No configuration key permits a store at fetch
time. The owner gave this answer on 2026-12-01.

### Q3: Which sources never go through an external provider?

**Answer:** A call flag `private` forces the built-in path, and an operator list of hosts never
goes to an external provider. For a note that goes to a repository discovery scope, the skill
sets the flag. Both land with the first external provider. The owner gave this answer on
2026-12-01.

### Q4: What form does the receipt take?

**Answer:** A token that the server signs, with no stored state. The key derives from the
`ui.cookie_key` configuration key, after the pattern of the consent form state. The owner gave this answer
on 2026-12-01.

### Q5: Does a fetch that ends with `too_large` or `redirect_blocked` carry a receipt?

**Answer:** No. The outcomes `ok`, `no_text`, `reduce_failed` and `http_error` read a whole
answer, and only they carry a receipt. A `too_large` or `redirect_blocked` outcome reports
its status, but carries no hash and no receipt. The owner gave this answer on 2026-12-01, after
the plan review asked it.
