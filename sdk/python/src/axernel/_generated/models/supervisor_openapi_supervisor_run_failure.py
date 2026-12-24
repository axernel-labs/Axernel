from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.supervisor_openapi_supervisor_run_failure_code import (
    SupervisorOpenapiSupervisorRunFailureCode,
)

T = TypeVar("T", bound="SupervisorOpenapiSupervisorRunFailure")


@_attrs_define
class SupervisorOpenapiSupervisorRunFailure:
    """
    Attributes:
        code (SupervisorOpenapiSupervisorRunFailureCode):
        message (str):
    """

    code: SupervisorOpenapiSupervisorRunFailureCode
    message: str

    def to_dict(self) -> dict[str, Any]:
        code = self.code.value

        message = self.message

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "code": code,
                "message": message,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        code = SupervisorOpenapiSupervisorRunFailureCode(d.pop("code"))

        message = d.pop("message")

        supervisor_openapi_supervisor_run_failure = cls(
            code=code,
            message=message,
        )

        return supervisor_openapi_supervisor_run_failure
