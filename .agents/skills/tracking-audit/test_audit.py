"""Tests of the plan checks of audit.py. Run: task test:python"""

import unittest

from audit import change_issue_gap, in_progress_gaps, issue_of, plan_gaps

PHASE = {"title": "Phase 1"}


def change(n: int, milestone: dict | None = PHASE) -> dict:
    return {"number": n, "labels": [{"name": "kind:change"}], "milestone": milestone}


def plan(*subs: tuple[int, bool, bool]) -> dict:
    return {
        "number": 61,
        "milestone": "Phase 1",
        "subs": [{"number": n, "open": o, "blocked": b} for n, o, b in subs],
    }


class PlanGaps(unittest.TestCase):
    def test_a_change_in_the_plan_is_no_gap(self) -> None:
        self.assertEqual(plan_gaps([change(1)], {}, [plan((1, True, False))]), [])

    def test_a_change_outside_the_plan(self) -> None:
        self.assertEqual(
            plan_gaps([change(2)], {}, [plan((1, True, False))]),
            ["change-not-in-plan #2 is no sub-issue of #61"],
        )

    def test_a_change_of_another_milestone_is_no_gap(self) -> None:
        other = change(2, {"title": "Phase 2"})
        self.assertEqual(plan_gaps([other, change(3, None)], {}, [plan()]), [])

    def test_an_issue_that_is_no_change_is_no_gap(self) -> None:
        bug = {"number": 2, "labels": [{"name": "bug"}], "milestone": PHASE}
        self.assertEqual(plan_gaps([bug], {}, [plan()]), [])

    def test_next_is_the_first_open_unblocked_sub_issue(self) -> None:
        subs = plan(
            (1, False, False), (2, True, True), (3, True, False), (4, True, False)
        )
        changes = [change(n) for n in (1, 2, 3, 4)]
        self.assertEqual(plan_gaps(changes, {3: "Next"}, [subs]), [])
        self.assertEqual(
            plan_gaps(changes, {4: "Next"}, [subs]),
            ["next-out-of-order #4 (the first open, unblocked: #3)"],
        )

    def test_next_skips_a_change_in_progress(self) -> None:
        subs = plan((1, True, False), (2, True, False))
        changes = [change(1), change(2)]
        status = {1: "In progress", 2: "Next"}
        self.assertEqual(plan_gaps(changes, status, [subs]), [])

    def test_two_plans_on_one_milestone(self) -> None:
        second = {**plan(), "number": 62}
        self.assertEqual(
            plan_gaps([], {}, [plan(), second]),
            ["duplicate-plan Phase 1: #61 #62"],
        )

    def test_a_blocked_change_is_not_next(self) -> None:
        self.assertEqual(
            plan_gaps([change(2)], {2: "Next"}, [plan((2, True, True))]),
            ["next-out-of-order #2 (the first open, unblocked: none)"],
        )


def labelled(n: int, *labels: str) -> dict:
    return {"number": n, "labels": [{"name": name} for name in labels]}


class InProgress(unittest.TestCase):
    def test_one_change_and_one_spike_is_no_gap(self) -> None:
        issues = [
            labelled(1, "kind:change"),
            labelled(2, "kind:spike"),
            labelled(3, "bug"),
        ]
        status = {1: "In progress", 2: "In progress", 3: "In progress"}
        self.assertEqual(in_progress_gaps(issues, status), [])

    def test_two_changes_in_progress(self) -> None:
        issues = [labelled(1, "kind:change"), labelled(2, "kind:change")]
        status = {1: "In progress", 2: "In progress"}
        self.assertEqual(
            in_progress_gaps(issues, status),
            ["too-many-in-progress kind:change #1 #2 (rule: one at a time)"],
        )


class ChangeIssue(unittest.TestCase):
    def test_next_in_progress_and_in_review_are_no_gap(self) -> None:
        for st in ("Next", "In progress", "In review"):
            self.assertIsNone(change_issue_gap("c", 1, {1: st}))

    def test_parked_is_a_gap(self) -> None:
        self.assertEqual(
            change_issue_gap("c", 1, {1: "Parked"}),
            "change-issue-status c #1 is Parked",
        )


class IssueOf(unittest.TestCase):
    def test_the_origin_line_wins_over_an_earlier_reference(self) -> None:
        text = "The console (#819, PR #832) works. This change comes from #834."
        self.assertEqual(issue_of(text), 834)

    def test_comes_from_issue(self) -> None:
        self.assertEqual(issue_of("See #1. This change comes from issue #1061."), 1061)

    def test_the_first_reference_without_an_origin_line(self) -> None:
        self.assertEqual(issue_of("Issue #1059. Some clients (#5)."), 1059)


if __name__ == "__main__":
    unittest.main()
