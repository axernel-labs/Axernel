from dataclasses import dataclass
from datetime import datetime
from enum import StrEnum
from typing import Protocol, TypeVar

from ._generated import models as api
from ._generated.types import Unset


@dataclass(frozen=True)
class RunQuestion:
    id: str
    prompt: str


@dataclass(frozen=True)
class RunNeedsInput:
    questions: list[RunQuestion]


@dataclass(frozen=True)
class RunUnable:
    reason: str


@dataclass(frozen=True)
class RunFailure:
    code: str
    message: str


class RunUsageState(StrEnum):
    PENDING = "pending"
    RECORDED = "recorded"
    UNAVAILABLE = "unavailable"


@dataclass(frozen=True)
class RunUsage:
    state: str
    input_tokens: int
    output_tokens: int
    cache_read_input_tokens: int
    cache_write_input_tokens: int
    reasoning_output_tokens: int
    requests: int
    failed_requests: int
    cost_usd: str | None
    recorded_at: datetime | None
    unavailable_reason: str | None


def _usage(usage: api.RunUsage | Unset) -> RunUsage | None:
    if isinstance(usage, Unset):
        return None
    return RunUsage(
        state=usage.state,
        input_tokens=usage.input_tokens,
        output_tokens=usage.output_tokens,
        cache_read_input_tokens=usage.cache_read_input_tokens,
        cache_write_input_tokens=usage.cache_write_input_tokens,
        reasoning_output_tokens=usage.reasoning_output_tokens,
        requests=usage.requests,
        failed_requests=usage.failed_requests,
        cost_usd=usage.cost_usd or None,
        recorded_at=usage.recorded_at or None,
        unavailable_reason=usage.unavailable_reason or None,
    )


T = TypeVar("T", covariant=True)


class _OutputModel(Protocol[T]):
    def model_validate(self, value: object, /) -> T: ...


class RunData:
    def __init__(self, data: api.Run | api.APIError | None) -> None:
        if not isinstance(data, api.Run):
            raise RuntimeError("Axernel returned an unexpected run response.")

        status = data.status
        self.id = data.id
        self.session_id = data.session_id
        self.phase = status.phase
        self.created_at = data.created_at
        self.updated_at = data.updated_at
        self.cancellation_requested_at = data.cancellation_requested_at or None
        self.execution_started_at = status.execution_started_at or None
        self.completed_at = status.completed_at or None
        self.usage = _usage(data.usage)
        self._artifacts = status.artifacts or []

        self.failure: RunFailure | None = None
        if isinstance(status.failure, api.RunFailure):
            self.failure = RunFailure(status.failure.code, status.failure.message)

        submission = status.submission if self.phase == api.RunStatusPhase.COMPLETED else None
        self.has_output = isinstance(submission, api.RunResultSubmission)
        self.output: object = None
        self.needs_input: RunNeedsInput | None = None
        self.unable: RunUnable | None = None
        if isinstance(submission, api.RunResultSubmission):
            self.output = submission.result.value
        elif isinstance(submission, api.RunNeedsInputSubmission):
            questions = submission.needs_input.questions
            self.needs_input = RunNeedsInput([RunQuestion(q.id, q.prompt) for q in questions])
        elif isinstance(submission, api.RunUnableToCompleteSubmission):
            self.unable = RunUnable(submission.unable_to_complete.reason)

    @property
    def ended(self) -> bool:
        return self.completed_at is not None

    def output_as(self, model: _OutputModel[T]) -> T:
        """Validate the result with a Pydantic model."""
        if not self.has_output:
            raise ValueError(f"Run {self.id} has no output (phase {self.phase}).")
        return model.model_validate(self.output)
