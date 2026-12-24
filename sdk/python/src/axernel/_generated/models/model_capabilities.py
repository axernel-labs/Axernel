from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="ModelCapabilities")


@_attrs_define
class ModelCapabilities:
    """
    Attributes:
        streaming (bool):
        tool_calling (bool):
    """

    streaming: bool
    tool_calling: bool

    def to_dict(self) -> dict[str, Any]:
        streaming = self.streaming

        tool_calling = self.tool_calling

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "streaming": streaming,
                "toolCalling": tool_calling,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        streaming = d.pop("streaming")

        tool_calling = d.pop("toolCalling")

        model_capabilities = cls(
            streaming=streaming,
            tool_calling=tool_calling,
        )

        return model_capabilities
