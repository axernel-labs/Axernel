from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="RunQuestion")


@_attrs_define
class RunQuestion:
    """
    Attributes:
        id (str):
        prompt (str):
    """

    id: str
    prompt: str

    def to_dict(self) -> dict[str, Any]:
        id = self.id

        prompt = self.prompt

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "id": id,
                "prompt": prompt,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        id = d.pop("id")

        prompt = d.pop("prompt")

        run_question = cls(
            id=id,
            prompt=prompt,
        )

        return run_question
