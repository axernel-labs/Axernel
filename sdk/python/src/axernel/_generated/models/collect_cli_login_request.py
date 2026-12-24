from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="CollectCLILoginRequest")


@_attrs_define
class CollectCLILoginRequest:
    """
    Attributes:
        device_code (str):
    """

    device_code: str

    def to_dict(self) -> dict[str, Any]:
        device_code = self.device_code

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "deviceCode": device_code,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        device_code = d.pop("deviceCode")

        collect_cli_login_request = cls(
            device_code=device_code,
        )

        return collect_cli_login_request
