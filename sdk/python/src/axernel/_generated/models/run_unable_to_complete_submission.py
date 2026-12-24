from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.run_unable_to_complete import RunUnableToComplete


T = TypeVar("T", bound="RunUnableToCompleteSubmission")


@_attrs_define
class RunUnableToCompleteSubmission:
    """
    Attributes:
        unable_to_complete (RunUnableToComplete):
    """

    unable_to_complete: RunUnableToComplete

    def to_dict(self) -> dict[str, Any]:
        unable_to_complete = self.unable_to_complete.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "unableToComplete": unable_to_complete,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_unable_to_complete import RunUnableToComplete  # noqa: PLC0415

        d = dict(src_dict)
        unable_to_complete = RunUnableToComplete.from_dict(d.pop("unableToComplete"))

        run_unable_to_complete_submission = cls(
            unable_to_complete=unable_to_complete,
        )

        return run_unable_to_complete_submission
