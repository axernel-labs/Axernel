from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.run_needs_input import RunNeedsInput


T = TypeVar("T", bound="RunNeedsInputSubmission")


@_attrs_define
class RunNeedsInputSubmission:
    """
    Attributes:
        needs_input (RunNeedsInput):
    """

    needs_input: RunNeedsInput

    def to_dict(self) -> dict[str, Any]:
        needs_input = self.needs_input.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "needsInput": needs_input,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_needs_input import RunNeedsInput  # noqa: PLC0415

        d = dict(src_dict)
        needs_input = RunNeedsInput.from_dict(d.pop("needsInput"))

        run_needs_input_submission = cls(
            needs_input=needs_input,
        )

        return run_needs_input_submission
