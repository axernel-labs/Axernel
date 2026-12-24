from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.mcp_authentication_type import MCPAuthenticationType
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_header_authentication import MCPHeaderAuthentication
    from ..models.mcpo_auth_configuration import MCPOAuthConfiguration


T = TypeVar("T", bound="MCPAuthentication")


@_attrs_define
class MCPAuthentication:
    """Configuration must match the selected authentication type.

    Attributes:
        type_ (MCPAuthenticationType):
        headers (MCPHeaderAuthentication | Unset):
        oauth (MCPOAuthConfiguration | Unset): Optional OAuth application settings; omitted values use supported gateway
            discovery.
    """

    type_: MCPAuthenticationType
    headers: MCPHeaderAuthentication | Unset = UNSET
    oauth: MCPOAuthConfiguration | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        type_ = self.type_.value

        headers: dict[str, Any] | Unset = UNSET
        if not isinstance(self.headers, Unset):
            headers = self.headers.to_dict()

        oauth: dict[str, Any] | Unset = UNSET
        if not isinstance(self.oauth, Unset):
            oauth = self.oauth.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "type": type_,
            }
        )
        if headers is not UNSET:
            field_dict["headers"] = headers
        if oauth is not UNSET:
            field_dict["oauth"] = oauth

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_header_authentication import MCPHeaderAuthentication  # noqa: PLC0415
        from ..models.mcpo_auth_configuration import MCPOAuthConfiguration  # noqa: PLC0415

        d = dict(src_dict)
        type_ = MCPAuthenticationType(d.pop("type"))

        _headers = d.pop("headers", UNSET)
        headers: MCPHeaderAuthentication | Unset
        if isinstance(_headers, Unset):
            headers = UNSET
        else:
            headers = MCPHeaderAuthentication.from_dict(_headers)

        _oauth = d.pop("oauth", UNSET)
        oauth: MCPOAuthConfiguration | Unset
        if isinstance(_oauth, Unset):
            oauth = UNSET
        else:
            oauth = MCPOAuthConfiguration.from_dict(_oauth)

        mcp_authentication = cls(
            type_=type_,
            headers=headers,
            oauth=oauth,
        )

        return mcp_authentication
