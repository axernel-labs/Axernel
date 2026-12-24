from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="AgentModelSettings")


@_attrs_define
class AgentModelSettings:
    """
    Attributes:
        max_output_tokens (int | Unset): Optional override bounded by the selected model's limits.
    """

    max_output_tokens: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        max_output_tokens = self.max_output_tokens

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if max_output_tokens is not UNSET:
            field_dict["maxOutputTokens"] = max_output_tokens

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        max_output_tokens = d.pop("maxOutputTokens", UNSET)

        agent_model_settings = cls(
            max_output_tokens=max_output_tokens,
        )

        return agent_model_settings
