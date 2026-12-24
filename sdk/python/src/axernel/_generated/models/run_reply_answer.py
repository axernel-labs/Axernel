from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="RunReplyAnswer")


@_attrs_define
class RunReplyAnswer:
    """
    Attributes:
        question_id (str):
        value (str):
    """

    question_id: str
    value: str

    def to_dict(self) -> dict[str, Any]:
        question_id = self.question_id

        value = self.value

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "questionId": question_id,
                "value": value,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        question_id = d.pop("questionId")

        value = d.pop("value")

        run_reply_answer = cls(
            question_id=question_id,
            value=value,
        )

        return run_reply_answer
