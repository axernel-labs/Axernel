from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.run_status_phase import RunStatusPhase
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.run_artifact import RunArtifact
    from ..models.run_checkpoint import RunCheckpoint
    from ..models.run_condition import RunCondition
    from ..models.run_failure import RunFailure
    from ..models.run_needs_input_submission import RunNeedsInputSubmission
    from ..models.run_result_submission import RunResultSubmission
    from ..models.run_unable_to_complete_submission import RunUnableToCompleteSubmission


T = TypeVar("T", bound="RunStatus")


@_attrs_define
class RunStatus:
    """
    Attributes:
        phase (RunStatusPhase):
        artifacts (list[RunArtifact] | Unset):
        checkpoint (RunCheckpoint | Unset):
        completed_at (datetime.datetime | Unset):
        conditions (list[RunCondition] | Unset):
        execution_completed_at (datetime.datetime | Unset): When the agent stopped with an accepted submission. Not set
            for failed, interrupted or cancelled runs. completedAt is later, after artifacts and the checkpoint are
            published.
        execution_started_at (datetime.datetime | Unset): When the agent started.
        failure (RunFailure | Unset):
        submission (RunNeedsInputSubmission | RunResultSubmission | RunUnableToCompleteSubmission | Unset):
    """

    phase: RunStatusPhase
    artifacts: list[RunArtifact] | Unset = UNSET
    checkpoint: RunCheckpoint | Unset = UNSET
    completed_at: datetime.datetime | Unset = UNSET
    conditions: list[RunCondition] | Unset = UNSET
    execution_completed_at: datetime.datetime | Unset = UNSET
    execution_started_at: datetime.datetime | Unset = UNSET
    failure: RunFailure | Unset = UNSET
    submission: (
        RunNeedsInputSubmission | RunResultSubmission | RunUnableToCompleteSubmission | Unset
    ) = UNSET

    def to_dict(self) -> dict[str, Any]:
        from ..models.run_needs_input_submission import RunNeedsInputSubmission  # noqa: PLC0415
        from ..models.run_result_submission import RunResultSubmission  # noqa: PLC0415

        phase = self.phase.value

        artifacts: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.artifacts, Unset):
            artifacts = []
            for artifacts_item_data in self.artifacts:
                artifacts_item = artifacts_item_data.to_dict()
                artifacts.append(artifacts_item)

        checkpoint: dict[str, Any] | Unset = UNSET
        if not isinstance(self.checkpoint, Unset):
            checkpoint = self.checkpoint.to_dict()

        completed_at: str | Unset = UNSET
        if not isinstance(self.completed_at, Unset):
            completed_at = self.completed_at.isoformat()

        conditions: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.conditions, Unset):
            conditions = []
            for conditions_item_data in self.conditions:
                conditions_item = conditions_item_data.to_dict()
                conditions.append(conditions_item)

        execution_completed_at: str | Unset = UNSET
        if not isinstance(self.execution_completed_at, Unset):
            execution_completed_at = self.execution_completed_at.isoformat()

        execution_started_at: str | Unset = UNSET
        if not isinstance(self.execution_started_at, Unset):
            execution_started_at = self.execution_started_at.isoformat()

        failure: dict[str, Any] | Unset = UNSET
        if not isinstance(self.failure, Unset):
            failure = self.failure.to_dict()

        submission: dict[str, Any] | Unset
        if isinstance(self.submission, Unset):
            submission = UNSET
        elif isinstance(self.submission, RunResultSubmission):
            submission = self.submission.to_dict()
        elif isinstance(self.submission, RunNeedsInputSubmission):
            submission = self.submission.to_dict()
        else:
            submission = self.submission.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "phase": phase,
            }
        )
        if artifacts is not UNSET:
            field_dict["artifacts"] = artifacts
        if checkpoint is not UNSET:
            field_dict["checkpoint"] = checkpoint
        if completed_at is not UNSET:
            field_dict["completedAt"] = completed_at
        if conditions is not UNSET:
            field_dict["conditions"] = conditions
        if execution_completed_at is not UNSET:
            field_dict["executionCompletedAt"] = execution_completed_at
        if execution_started_at is not UNSET:
            field_dict["executionStartedAt"] = execution_started_at
        if failure is not UNSET:
            field_dict["failure"] = failure
        if submission is not UNSET:
            field_dict["submission"] = submission

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_artifact import RunArtifact  # noqa: PLC0415
        from ..models.run_checkpoint import RunCheckpoint  # noqa: PLC0415
        from ..models.run_condition import RunCondition  # noqa: PLC0415
        from ..models.run_failure import RunFailure  # noqa: PLC0415
        from ..models.run_needs_input_submission import RunNeedsInputSubmission  # noqa: PLC0415
        from ..models.run_result_submission import RunResultSubmission  # noqa: PLC0415
        from ..models.run_unable_to_complete_submission import RunUnableToCompleteSubmission  # noqa: PLC0415

        d = dict(src_dict)
        phase = RunStatusPhase(d.pop("phase"))

        _artifacts = d.pop("artifacts", UNSET)
        artifacts: list[RunArtifact] | Unset = UNSET
        if _artifacts is not UNSET:
            artifacts = []
            for artifacts_item_data in _artifacts:
                artifacts_item = RunArtifact.from_dict(artifacts_item_data)

                artifacts.append(artifacts_item)

        _checkpoint = d.pop("checkpoint", UNSET)
        checkpoint: RunCheckpoint | Unset
        if isinstance(_checkpoint, Unset):
            checkpoint = UNSET
        else:
            checkpoint = RunCheckpoint.from_dict(_checkpoint)

        _completed_at = d.pop("completedAt", UNSET)
        completed_at: datetime.datetime | Unset
        if isinstance(_completed_at, Unset):
            completed_at = UNSET
        else:
            completed_at = datetime.datetime.fromisoformat(_completed_at)

        _conditions = d.pop("conditions", UNSET)
        conditions: list[RunCondition] | Unset = UNSET
        if _conditions is not UNSET:
            conditions = []
            for conditions_item_data in _conditions:
                conditions_item = RunCondition.from_dict(conditions_item_data)

                conditions.append(conditions_item)

        _execution_completed_at = d.pop("executionCompletedAt", UNSET)
        execution_completed_at: datetime.datetime | Unset
        if isinstance(_execution_completed_at, Unset):
            execution_completed_at = UNSET
        else:
            execution_completed_at = datetime.datetime.fromisoformat(_execution_completed_at)

        _execution_started_at = d.pop("executionStartedAt", UNSET)
        execution_started_at: datetime.datetime | Unset
        if isinstance(_execution_started_at, Unset):
            execution_started_at = UNSET
        else:
            execution_started_at = datetime.datetime.fromisoformat(_execution_started_at)

        _failure = d.pop("failure", UNSET)
        failure: RunFailure | Unset
        if isinstance(_failure, Unset):
            failure = UNSET
        else:
            failure = RunFailure.from_dict(_failure)

        def _parse_submission(
            data: object,
        ) -> RunNeedsInputSubmission | RunResultSubmission | RunUnableToCompleteSubmission | Unset:
            if isinstance(data, Unset):
                return data
            try:
                if not isinstance(data, dict):
                    raise TypeError()
                componentsschemas_run_submission_type_0 = RunResultSubmission.from_dict(data)

                return componentsschemas_run_submission_type_0
            except (TypeError, ValueError, AttributeError, KeyError):
                pass
            try:
                if not isinstance(data, dict):
                    raise TypeError()
                componentsschemas_run_submission_type_1 = RunNeedsInputSubmission.from_dict(data)

                return componentsschemas_run_submission_type_1
            except (TypeError, ValueError, AttributeError, KeyError):
                pass
            if not isinstance(data, dict):
                raise TypeError()
            componentsschemas_run_submission_type_2 = RunUnableToCompleteSubmission.from_dict(data)

            return componentsschemas_run_submission_type_2

        submission = _parse_submission(d.pop("submission", UNSET))

        run_status = cls(
            phase=phase,
            artifacts=artifacts,
            checkpoint=checkpoint,
            completed_at=completed_at,
            conditions=conditions,
            execution_completed_at=execution_completed_at,
            execution_started_at=execution_started_at,
            failure=failure,
            submission=submission,
        )

        return run_status
