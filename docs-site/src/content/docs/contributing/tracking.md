---
title: OpenSpec and the GitHub Project
description: Where the content of the work lives, and where its status lives.
---

Two tools hold the work. OpenSpec holds the content. The GitHub Project named "engram" holds the status and the priority.

## OpenSpec

`openspec/specs/` holds the requirements of each capability. `openspec/changes/` holds each change in progress: its proposal, its spec deltas, its design, its tasks and its review.

- The file `openspec/config.yaml` holds the project context and the rules for each artifact.
- A change gets a plan review before the work starts and an implementation review before the archive.
- A change names the issue that it comes from in its proposal, with the line `This change comes from #<number>.` The change folder exists from the proposal on, so its issue is Next, In progress or In review.

## GitHub Project

Each change, spike, decision and fix is one issue in the Project. The Project has two fields that you set:

- Status: Parked, Next, In progress, In review or Done.
- Priority: Critical, High, Medium or Low. Each open issue except a `kind:plan` issue has one value. The repository has no priority labels.

Several changes can be in progress at the same time, each in its own worktree. Only one spike is in progress at a time. A new idea becomes a Parked issue. It does not become a task in an open change. The owner reads the Parked issues at the end of each phase. The acceptance outcome of a phase decides that the phase is done. A finished task list does not.

### What sets the status

The workflows of the Project set most of the status. You set the rest by hand.

| Event | Status |
|---|---|
| An issue opens in the repository | The Project adds it as Parked |
| A pull request links to the issue | In review |
| The issue closes | Done |
| The issue opens again | Next |
| You choose an item as next, or a change gets its proposal | Next, by hand |
| The work starts | In progress, by hand |
| You move the item to Done | The Project closes the issue |

The "Sync with issue status" setting of the Project stays off. Before you move an item to Done by hand, write a comment on the issue that gives the evidence: a commit, a pull request, or a file and line.

A pull request names its issue with `Closes #<number>` in its body. The merge then closes the issue, and the Project moves it to Done. A pull request that belongs to an issue but does not finish it writes `Part of #<number>`. Examples are an archive and a follow-up to merged work. Only a trivial fix, such as a typo or a format change, writes `Closes: none` and the reason. Renovate and release-please pull requests need no line.

### Labels and milestones

Each issue has at least one kind label or type label.

- Kind labels: `kind:change`, `kind:spike`, `kind:decision`, `kind:docs`, `kind:plan`, `kind:idea` and `kind:followup`.
- Type labels: `bug`, `enhancement`, `chore`, `testing`, `documentation` and `dependencies`.

A milestone is a phase of work, named `Phase <n>: <name>`. Its description gives the outcome that finishes the phase. A phase milestone is not a release: release-please owns the releases and their SemVer versions. The milestone of an issue is the phase that it serves. An issue with no milestone is not planned for a phase yet. A change that closes gets the milestone of its phase.

Each phase has one plan issue with the label `kind:plan`. The sub-issues of the plan are the work of the phase, in order. If an item needs another item first, the issue of the first item blocks the issue of the second, as a GitHub issue dependency. The order is the recommended order, and several items can be Next at the same time. A change does not go to In progress or In review while an open issue blocks it. The plan issue holds no status, because the Project holds it. So an archive does not edit the plan.

### Follow-up issues

A review can defer rows to follow-up issues. Each follow-up issue gets the label `kind:followup`. At the end of a phase, the owner groups the follow-up issues into themed parent issues with sub-issues, so that no deferred row is lost.

### The audit

The project skill `tracking-audit` compares the Project, the labels, the milestones and the OpenSpec folders, and it lists each gap. The script needs `uv` and a `gh` login with the `project` scope. Run it after each archive and at the end of each phase:

```bash
.agents/skills/tracking-audit/audit.py
```
