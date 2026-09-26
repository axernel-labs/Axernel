"""Ephemeral guidance as a Strands invocation approaches its turn limit."""

from collections.abc import Callable

from strands.injection.types import InjectionContext


def step_budget_notice(max_steps: int) -> Callable[[InjectionContext], str | None]:
    """Count model calls in this invocation; never persist the notice in session history."""

    calls = 0

    def render(_context: InjectionContext) -> str | None:
        nonlocal calls
        calls += 1
        remaining = max_steps - calls + 1
        if not 1 <= remaining <= 3:
            return None
        turns = "turn remains" if remaining == 1 else "turns remain"
        return (
            f"Only {remaining} {turns} before the step limit. Stop exploratory searches "
            "and submit the best honest outcome through submission_submit_response now: "
            "result if the requested work is complete, needs_input if caller information "
            "would unblock it, or unable_to_complete if the requested work cannot be completed."
        )

    return render
