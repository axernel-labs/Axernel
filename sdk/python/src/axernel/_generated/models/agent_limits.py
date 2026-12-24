from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="AgentLimits")


@_attrs_define
class AgentLimits:
    """
    Attributes:
        max_steps (int):
        timeout_minutes (int):
    """

    max_steps: int
    timeout_minutes: int

    def to_dict(self) -> dict[str, Any]:
        max_steps = self.max_steps

        timeout_minutes = self.timeout_minutes

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "maxSteps": max_steps,
                "timeoutMinutes": timeout_minutes,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        max_steps = d.pop("maxSteps")

        timeout_minutes = d.pop("timeoutMinutes")

        agent_limits = cls(
            max_steps=max_steps,
            timeout_minutes=timeout_minutes,
        )

        return agent_limits
