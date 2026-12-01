---
name: tracking-audit
description: Audit and repair the tracking state of engram, so that it agrees with the code. The state is the Project board, the labels, the milestones, the phase plans and the OpenSpec change folders. Use it after an archive, at the end of a phase, and before you choose the next item. Also use it for a request to triage, sync or clean up the issues, the board or the changes.
---

# Tracking audit

The rules are on the page `docs-site/src/content/docs/contributing/tracking.md`. This skill finds where the tracking state breaks them and repairs it with your consent.

## 1. Run the audit

```bash
.agents/skills/tracking-audit/audit.py
```

The script runs with `uv run --script` and needs a `gh` login with the `project` scope. It is read-only. It prints one line for each gap, or `no gaps`. Exit status 1 means that it found a gap.

| Gap | Repair |
|---|---|
| `not-on-board` | `gh project item-add 3 --owner seanb4t --url <issue url>`. The Project workflow sets Parked |
| `closed-not-done`, `open-but-done`, `no-status` | Set the Status field with `gh project item-edit` |
| `no-label` | Add one kind or type label. The page lists them |
| `no-priority` (`kind:plan` issues are exempt) | Set the Priority field with `gh project item-edit`. Ask the owner when the level is not clear |
| `change-no-milestone` | Set the milestone of the phase that the change served |
| `duplicate-body` | Close the newer issue as a duplicate of the older one, and add the `duplicate` label |
| `pr-closes-no-issue` (a body with `Part of #n`, `Refs #n` or `Closes: none` passes) | If the issue of that work is still open, close it by hand. Otherwise edit the body to name the issue it belongs to. Older pull requests are history only |
| `pr-links-no-issue` | The body names a number that is no issue, such as a pull request. Edit the body |
| `too-many-in-progress` (more than one spike. Changes have no limit) | Ask the owner which spike goes back to Next |
| `change-without-proposal` | An empty folder in `openspec/changes/`. Look at it, then delete it |
| `change-names-no-issue`, `change-issue-status` | Add `This change comes from #<number>.` to the proposal. If the issue is Parked, ask the owner whether the change is Next |
| `archived-change-issue-open` | If the change is merged, close the issue |
| `change-not-in-plan` | Add the change as a sub-issue of the plan, at its place in the order: `gh api -X POST repos/seanb4t/engram/issues/<plan>/sub_issues -F sub_issue_id=<id>`, then `gh api -X PATCH repos/seanb4t/engram/issues/<plan>/sub_issues/priority -F sub_issue_id=<id> -F after_id=<id of the change before it>`. The id is the `id` field of `gh api repos/seanb4t/engram/issues/<n>`, not the number |
| `duplicate-plan` | Two open `kind:plan` issues share a milestone. Ask the owner which plan holds the order, move its missing sub-issues over, and close the other plan with a comment that names the one it duplicates |
| `blocked-in-progress` (a change is In progress or In review while an open issue blocks it) | Ask the owner. Then move the change back to Next, or remove the blocker when the change no longer needs it: `gh api -X DELETE repos/seanb4t/engram/issues/<n>/dependencies/blocked_by/<id of the blocker>` |

## 2. Check what the script cannot check

- Each blocker of a change in the plan matches what the change needs first.
- Each `kind:followup` issue either has a parent issue or is Parked. At the end of a phase, group the follow-up issues into themed parent issues with sub-issues, so that no review row is lost.

## 3. Repair

Show the gaps and the planned repairs to the owner first. Ask once for all of them. Close an issue only with a comment that gives the evidence: a commit, a file and line, or the duplicate issue. Run the script again afterward and report its output.
