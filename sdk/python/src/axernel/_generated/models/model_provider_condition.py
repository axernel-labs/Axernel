from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.model_provider_condition_status import ModelProviderConditionStatus

T = TypeVar("T", bound="ModelProviderCondition")


@_attrs_define
class ModelProviderCondition:
    """
    Attributes:
        last_transition_time (datetime.datetime):
        message (str):
        observed_generation (int):
        reason (str):
        status (ModelProviderConditionStatus):
        type_ (str):
    """

    last_transition_time: datetime.datetime
    message: str
    observed_generation: int
    reason: str
    status: ModelProviderConditionStatus
    type_: str

    def to_dict(self) -> dict[str, Any]:
        last_transition_time = self.last_transition_time.isoformat()

        message = self.message

        observed_generation = self.observed_generation

        reason = self.reason

        status = self.status.value

        type_ = self.type_

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "lastTransitionTime": last_transition_time,
                "message": message,
                "observedGeneration": observed_generation,
                "reason": reason,
                "status": status,
                "type": type_,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        last_transition_time = datetime.datetime.fromisoformat(d.pop("lastTransitionTime"))

        message = d.pop("message")

        observed_generation = d.pop("observedGeneration")

        reason = d.pop("reason")

        status = ModelProviderConditionStatus(d.pop("status"))

        type_ = d.pop("type")

        model_provider_condition = cls(
            last_transition_time=last_transition_time,
            message=message,
            observed_generation=observed_generation,
            reason=reason,
            status=status,
            type_=type_,
        )

        return model_provider_condition
