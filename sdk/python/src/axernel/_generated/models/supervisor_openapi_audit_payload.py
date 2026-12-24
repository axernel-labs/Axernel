from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="SupervisorOpenapiAuditPayload")


@_attrs_define
class SupervisorOpenapiAuditPayload:
    """
    Attributes:
        text (str):
        truncated (bool):
    """

    text: str
    truncated: bool

    def to_dict(self) -> dict[str, Any]:
        text = self.text

        truncated = self.truncated

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "text": text,
                "truncated": truncated,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        text = d.pop("text")

        truncated = d.pop("truncated")

        supervisor_openapi_audit_payload = cls(
            text=text,
            truncated=truncated,
        )

        return supervisor_openapi_audit_payload
