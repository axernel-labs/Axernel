from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.discover_mcp_tools_request_headers import DiscoverMCPToolsRequestHeaders


T = TypeVar("T", bound="DiscoverMCPToolsRequest")


@_attrs_define
class DiscoverMCPToolsRequest:
    """Supply authorizationId or headers, never both. Omit both for unauthenticated connections.

    Attributes:
        authorization_id (UUID | Unset):
        headers (DiscoverMCPToolsRequestHeaders | Unset): Transient credentials used only for this discovery request.
    """

    authorization_id: UUID | Unset = UNSET
    headers: DiscoverMCPToolsRequestHeaders | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        authorization_id: str | Unset = UNSET
        if not isinstance(self.authorization_id, Unset):
            authorization_id = str(self.authorization_id)

        headers: dict[str, Any] | Unset = UNSET
        if not isinstance(self.headers, Unset):
            headers = self.headers.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if authorization_id is not UNSET:
            field_dict["authorizationId"] = authorization_id
        if headers is not UNSET:
            field_dict["headers"] = headers

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.discover_mcp_tools_request_headers import DiscoverMCPToolsRequestHeaders  # noqa: PLC0415

        d = dict(src_dict)
        _authorization_id = d.pop("authorizationId", UNSET)
        authorization_id: UUID | Unset
        if isinstance(_authorization_id, Unset):
            authorization_id = UNSET
        else:
            authorization_id = UUID(_authorization_id)

        _headers = d.pop("headers", UNSET)
        headers: DiscoverMCPToolsRequestHeaders | Unset
        if isinstance(_headers, Unset):
            headers = UNSET
        else:
            headers = DiscoverMCPToolsRequestHeaders.from_dict(_headers)

        discover_mcp_tools_request = cls(
            authorization_id=authorization_id,
            headers=headers,
        )

        return discover_mcp_tools_request
