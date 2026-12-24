from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.run_result import RunResult


T = TypeVar("T", bound="RunResultSubmission")


@_attrs_define
class RunResultSubmission:
    """
    Attributes:
        result (RunResult):
    """

    result: RunResult

    def to_dict(self) -> dict[str, Any]:
        result = self.result.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "result": result,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_result import RunResult  # noqa: PLC0415

        d = dict(src_dict)
        result = RunResult.from_dict(d.pop("result"))

        run_result_submission = cls(
            result=result,
        )

        return run_result_submission
