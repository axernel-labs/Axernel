from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.create_mcp_authorization_request_headers import (
        CreateMCPAuthorizationRequestHeaders,
    )


T = TypeVar("T", bound="CreateMCPAuthorizationRequest")


@_attrs_define
class CreateMCPAuthorizationRequest:
    """
    Attributes:
        name (str):
        headers (CreateMCPAuthorizationRequestHeaders | Unset): Required for header authentication; omitted for OAuth.
    """

    name: str
    headers: CreateMCPAuthorizationRequestHeaders | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        headers: dict[str, Any] | Unset = UNSET
        if not isinstance(self.headers, Unset):
            headers = self.headers.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
            }
        )
        if headers is not UNSET:
            field_dict["headers"] = headers

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.create_mcp_authorization_request_headers import (
            CreateMCPAuthorizationRequestHeaders,  # noqa: PLC0415
        )

        d = dict(src_dict)
        name = d.pop("name")

        _headers = d.pop("headers", UNSET)
        headers: CreateMCPAuthorizationRequestHeaders | Unset
        if isinstance(_headers, Unset):
            headers = UNSET
        else:
            headers = CreateMCPAuthorizationRequestHeaders.from_dict(_headers)

        create_mcp_authorization_request = cls(
            name=name,
            headers=headers,
        )

        return create_mcp_authorization_request
