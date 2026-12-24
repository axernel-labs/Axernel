from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="InlineSkillSourceInput")


@_attrs_define
class InlineSkillSourceInput:
    """
    Attributes:
        content (str): Complete SKILL.md content.
    """

    content: str

    def to_dict(self) -> dict[str, Any]:
        content = self.content

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "content": content,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        content = d.pop("content")

        inline_skill_source_input = cls(
            content=content,
        )

        return inline_skill_source_input
