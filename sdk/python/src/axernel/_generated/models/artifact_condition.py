from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.artifact_condition_status import ArtifactConditionStatus
from ..types import UNSET, Unset

T = TypeVar("T", bound="ArtifactCondition")


@_attrs_define
class ArtifactCondition:
    """
    Attributes:
        last_transition_time (datetime.datetime):
        message (str):
        reason (str):
        status (ArtifactConditionStatus):
        type_ (str):
        observed_generation (int | Unset):
    """

    last_transition_time: datetime.datetime
    message: str
    reason: str
    status: ArtifactConditionStatus
    type_: str
    observed_generation: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        last_transition_time = self.last_transition_time.isoformat()

        message = self.message

        reason = self.reason

        status = self.status.value

        type_ = self.type_

        observed_generation = self.observed_generation

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "lastTransitionTime": last_transition_time,
                "message": message,
                "reason": reason,
                "status": status,
                "type": type_,
            }
        )
        if observed_generation is not UNSET:
            field_dict["observedGeneration"] = observed_generation

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        last_transition_time = datetime.datetime.fromisoformat(d.pop("lastTransitionTime"))

        message = d.pop("message")

        reason = d.pop("reason")

        status = ArtifactConditionStatus(d.pop("status"))

        type_ = d.pop("type")

        observed_generation = d.pop("observedGeneration", UNSET)

        artifact_condition = cls(
            last_transition_time=last_transition_time,
            message=message,
            reason=reason,
            status=status,
            type_=type_,
            observed_generation=observed_generation,
        )

        return artifact_condition
