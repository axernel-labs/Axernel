from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.run_data_input import RunDataInput
    from ..models.run_reply_input import RunReplyInput


T = TypeVar("T", bound="RunSpec")


@_attrs_define
class RunSpec:
    """
    Attributes:
        input_ (RunDataInput | RunReplyInput):
        timeout_minutes (int):
    """

    input_: RunDataInput | RunReplyInput
    timeout_minutes: int

    def to_dict(self) -> dict[str, Any]:
        from ..models.run_data_input import RunDataInput  # noqa: PLC0415

        input_: dict[str, Any]
        if isinstance(self.input_, RunDataInput):
            input_ = self.input_.to_dict()
        else:
            input_ = self.input_.to_dict()

        timeout_minutes = self.timeout_minutes

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "input": input_,
                "timeoutMinutes": timeout_minutes,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_data_input import RunDataInput  # noqa: PLC0415
        from ..models.run_reply_input import RunReplyInput  # noqa: PLC0415

        d = dict(src_dict)

        def _parse_input_(data: object) -> RunDataInput | RunReplyInput:
            try:
                if not isinstance(data, dict):
                    raise TypeError()
                componentsschemas_run_input_type_0 = RunDataInput.from_dict(data)

                return componentsschemas_run_input_type_0
            except (TypeError, ValueError, AttributeError, KeyError):
                pass
            if not isinstance(data, dict):
                raise TypeError()
            componentsschemas_run_input_type_1 = RunReplyInput.from_dict(data)

            return componentsschemas_run_input_type_1

        input_ = _parse_input_(d.pop("input"))

        timeout_minutes = d.pop("timeoutMinutes")

        run_spec = cls(
            input_=input_,
            timeout_minutes=timeout_minutes,
        )

        return run_spec
