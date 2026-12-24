from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, cast

from attrs import define as _attrs_define

T = TypeVar("T", bound="MCPHeaderAuthentication")


@_attrs_define
class MCPHeaderAuthentication:
    """
    Attributes:
        required_headers (list[str]): HTTP header names, unique without regard to case.
    """

    required_headers: list[str]

    def to_dict(self) -> dict[str, Any]:
        required_headers = self.required_headers

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "requiredHeaders": required_headers,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        required_headers = cast(list[str], d.pop("requiredHeaders"))

        mcp_header_authentication = cls(
            required_headers=required_headers,
        )

        return mcp_header_authentication
