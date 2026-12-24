from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.run_reply_answer import RunReplyAnswer


T = TypeVar("T", bound="RunReply")


@_attrs_define
class RunReply:
    """
    Attributes:
        answers (list[RunReplyAnswer]):
        to_run_id (UUID):
    """

    answers: list[RunReplyAnswer]
    to_run_id: UUID

    def to_dict(self) -> dict[str, Any]:
        answers = []
        for answers_item_data in self.answers:
            answers_item = answers_item_data.to_dict()
            answers.append(answers_item)

        to_run_id = str(self.to_run_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "answers": answers,
                "toRunId": to_run_id,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_reply_answer import RunReplyAnswer  # noqa: PLC0415

        d = dict(src_dict)
        answers = []
        _answers = d.pop("answers")
        for answers_item_data in _answers:
            answers_item = RunReplyAnswer.from_dict(answers_item_data)

            answers.append(answers_item)

        to_run_id = UUID(d.pop("toRunId"))

        run_reply = cls(
            answers=answers,
            to_run_id=to_run_id,
        )

        return run_reply
