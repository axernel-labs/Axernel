from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.api_error_code import APIErrorCode

T = TypeVar("T", bound="APIError")


@_attrs_define
class APIError:
    """
    Attributes:
        code (APIErrorCode): Machine-readable error classification.
        message (str): Client-safe explanation
    """

    code: APIErrorCode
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
        code = APIErrorCode(d.pop("code"))

        message = d.pop("message")

        api_error = cls(
            code=code,
            message=message,
        )

        return api_error
