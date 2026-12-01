#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.12"
# dependencies = []
# ///
"""Read-only audit of the tracking state of engram.

It compares the GitHub Project, the issues, the milestones, the recent pull
requests and the OpenSpec change folders, and prints one line for each gap.
It changes nothing. Exit status 1 means that it found a gap.
"""

from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

OWNER = os.environ.get("TRACKING_PROJECT_OWNER", "seanb4t")
PROJECT = os.environ.get("TRACKING_PROJECT_NUMBER", "3")
REPO = os.environ.get("TRACKING_REPO", "seanb4t/engram")
ACTIVE = {"In progress", "In review"}
# A change folder exists from the proposal on: the plan review runs before the work.
CHANGE_OK = ACTIVE | {"Next"}
ONE_AT_A_TIME = ("kind:change", "kind:spike")
NO_ISSUE_PR = re.compile(r"^(chore|fix)\((openspec|deps)\)")
BOTS = {
    "app/renovate",
    "app/fzymgc-renovate",
    "app/fzy-release-please",
    "renovate",
    "renovate[bot]",
}
ISSUE_REF = re.compile(r"#(\d+)")
ORIGIN_REF = re.compile(
    r"(?:comes from|Originating issue:)\s*(?:issue\s+)?#(\d+)", re.IGNORECASE
)
CLOSES_NONE = re.compile(r"^[\s>*-]*Closes:\s*none\b", re.IGNORECASE | re.MULTILINE)
PART_OF = re.compile(
    r"^[\s>*-]*(?:Part of|Refs)\s+#(\d+)", re.IGNORECASE | re.MULTILINE
)


def gh(*args: str) -> object:
    out = subprocess.run(["gh", *args], check=True, capture_output=True, text=True)
    return json.loads(out.stdout)


PLANS = """
query($owner: String!, $name: String!) {
  repository(owner: $owner, name: $name) {
    issues(first: 100, states: OPEN, labels: ["kind:plan"]) {
      nodes {
        number
        milestone { title }
        subIssues(first: 100) {
          nodes { number state blockedBy(first: 50) { nodes { state } } }
        }
      }
    }
  }
}
"""


def plans() -> list[dict]:
    """Each plan issue with its milestone and its sub-issues in order."""
    owner, name = REPO.split("/")
    data = gh(
        "api",
        "graphql",
        "-f",
        f"query={PLANS}",
        "-F",
        f"owner={owner}",
        "-F",
        f"name={name}",
    )
    return [
        {
            "number": plan["number"],
            "milestone": (plan["milestone"] or {}).get("title"),
            "subs": [
                {
                    "number": sub["number"],
                    "open": sub["state"] == "OPEN",
                    "blocked": any(
                        b["state"] == "OPEN" for b in sub["blockedBy"]["nodes"]
                    ),
                }
                for sub in plan["subIssues"]["nodes"]
            ],
        }
        for plan in data["data"]["repository"]["issues"]["nodes"]
    ]


def plan_gaps(
    issues: list[dict], status: dict[int, str], plans: list[dict]
) -> list[str]:
    """Gaps between the changes of a phase and the sub-issues of its plan.

    Each change with the milestone of a plan is a sub-issue of that plan. A change with
    the status Next is the first open sub-issue that no open issue blocks and that
    is not in progress or in review.
    """
    gaps: list[str] = []
    per_milestone: dict[str, list[int]] = defaultdict(list)
    for plan in plans:
        if plan["milestone"]:
            per_milestone[plan["milestone"]].append(plan["number"])
    for milestone, numbers in sorted(per_milestone.items()):
        if len(numbers) > 1:
            refs = " ".join(f"#{n}" for n in sorted(numbers))
            gaps.append(f"duplicate-plan {milestone}: {refs}")
    by_milestone = {plan["milestone"]: plan for plan in plans if plan["milestone"]}
    for issue in issues:
        labels = {label["name"] for label in issue["labels"]}
        milestone = (issue["milestone"] or {}).get("title")
        plan = by_milestone.get(milestone)
        if "kind:change" not in labels or plan is None:
            continue
        n = issue["number"]
        subs = [sub["number"] for sub in plan["subs"]]
        if n not in subs:
            gaps.append(f"change-not-in-plan #{n} is no sub-issue of #{plan['number']}")
            continue
        if status.get(n) == "Next":
            first = next(
                (
                    s["number"]
                    for s in plan["subs"]
                    if s["open"]
                    and not s["blocked"]
                    and status.get(s["number"]) not in ACTIVE
                ),
                None,
            )
            if n != first:
                where = f"#{first}" if first else "none"
                gaps.append(
                    f"next-out-of-order #{n} (the first open, unblocked: {where})"
                )
    return gaps


def issue_of(text: str) -> int | None:
    """The issue a proposal comes from: its origin line, else its first #N."""
    match = ORIGIN_REF.search(text) or ISSUE_REF.search(text)
    return int(match[1]) if match else None


def first_issue(proposal: Path) -> int | None:
    return issue_of(proposal.read_text())


def in_progress_gaps(issues: list[dict], status: dict[int, str]) -> list[str]:
    """More than one change, or more than one spike, in progress."""
    gaps: list[str] = []
    for kind in ONE_AT_A_TIME:
        numbers = sorted(
            i["number"]
            for i in issues
            if status.get(i["number"]) == "In progress"
            and kind in {label["name"] for label in i["labels"]}
        )
        if len(numbers) > 1:
            refs = " ".join(f"#{n}" for n in numbers)
            gaps.append(f"too-many-in-progress {kind} {refs} (rule: one at a time)")
    return gaps


def change_issue_gap(name: str, n: int, status: dict[int, str]) -> str | None:
    """A change folder whose issue is not Next, In progress or In review."""
    if status.get(n) in CHANGE_OK:
        return None
    return f"change-issue-status {name} #{n} is {status.get(n, 'not on the board')}"


def audit(root: Path) -> list[str]:
    issues = gh(
        "issue",
        "list",
        "-R",
        REPO,
        "--state",
        "all",
        "--limit",
        "1000",
        "--json",
        "number,state,title,labels,milestone,body",
    )
    items = gh(
        "project",
        "item-list",
        PROJECT,
        "--owner",
        OWNER,
        "--limit",
        "1000",
        "--format",
        "json",
    )["items"]
    prs = gh(
        "pr",
        "list",
        "-R",
        REPO,
        "--state",
        "merged",
        "--limit",
        "30",
        "--json",
        "number,title,author,body,closingIssuesReferences",
    )

    status = {
        i["content"]["number"]: i.get("status") or "none"
        for i in items
        if i["content"].get("type") == "Issue"
    }
    priority = {
        i["content"]["number"]: i.get("priority")
        for i in items
        if i["content"].get("type") == "Issue"
    }
    by_number = {i["number"]: i for i in issues}
    gaps: list[str] = []

    for issue in issues:
        n, title, is_open = issue["number"], issue["title"], issue["state"] == "OPEN"
        labels = {label["name"] for label in issue["labels"]}
        st = status.get(n)
        if st is None:
            if is_open:
                gaps.append(f"not-on-board #{n} {title}")
        elif not is_open and st != "Done":
            gaps.append(f"closed-not-done #{n} ({st}) {title}")
        elif is_open and st == "Done":
            gaps.append(f"open-but-done #{n} {title}")
        elif st == "none":
            gaps.append(f"no-status #{n} {title}")
        if is_open and not labels:
            gaps.append(f"no-label #{n} {title}")
        if (
            is_open
            and st is not None
            and "kind:plan" not in labels
            and not priority.get(n)
        ):
            gaps.append(f"no-priority #{n} {title}")
        if not is_open and "kind:change" in labels and issue["milestone"] is None:
            gaps.append(f"change-no-milestone #{n} {title}")

    bodies: dict[str, list[int]] = defaultdict(list)
    for issue in issues:
        if issue["state"] == "OPEN" and len(issue["body"]) > 40:
            bodies[issue["body"]].append(issue["number"])
    for numbers in bodies.values():
        if len(numbers) > 1:
            gaps.append("duplicate-body " + " ".join(f"#{n}" for n in sorted(numbers)))

    for pr in prs:
        if pr["author"]["login"] in BOTS or NO_ISSUE_PR.match(pr["title"]):
            continue
        if pr["closingIssuesReferences"]:
            continue
        links = [int(n) for n in PART_OF.findall(pr["body"])]
        unknown = [n for n in links if n not in by_number]
        if unknown:
            refs = " ".join(f"#{n}" for n in unknown)
            gaps.append(f"pr-links-no-issue #{pr['number']} names {refs}")
        elif not links and not CLOSES_NONE.search(pr["body"]):
            gaps.append(f"pr-closes-no-issue #{pr['number']} {pr['title']}")

    gaps.extend(plan_gaps(issues, status, plans()))

    gaps.extend(in_progress_gaps(issues, status))

    changes = root / "openspec" / "changes"
    for folder in sorted(p for p in changes.iterdir() if p.is_dir()):
        if folder.name == "archive":
            continue
        proposal = folder / "proposal.md"
        if not proposal.is_file():
            gaps.append(f"change-without-proposal openspec/changes/{folder.name}")
            continue
        n = first_issue(proposal)
        if n is None:
            gaps.append(f"change-names-no-issue {folder.name}")
        elif gap := change_issue_gap(folder.name, n, status):
            gaps.append(gap)

    for proposal in sorted((changes / "archive").glob("*/proposal.md")):
        n = first_issue(proposal)
        if n is not None and by_number.get(n, {}).get("state") == "OPEN":
            gaps.append(f"archived-change-issue-open {proposal.parent.name} #{n}")

    return gaps


def main() -> int:
    root = Path(
        subprocess.run(
            ["git", "rev-parse", "--show-toplevel"],
            check=True,
            capture_output=True,
            text=True,
        ).stdout.strip()
    )
    gaps = audit(root)
    print("\n".join(gaps) if gaps else "no gaps")
    return 1 if gaps else 0


if __name__ == "__main__":
    sys.exit(main())
