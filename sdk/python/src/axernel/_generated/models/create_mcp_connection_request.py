from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.mcp_transport import MCPTransport
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_authentication import MCPAuthentication


T = TypeVar("T", bound="CreateMCPConnectionRequest")


@_attrs_define
class CreateMCPConnectionRequest:
    """
    Attributes:
        authentication (MCPAuthentication): Configuration must match the selected authentication type.
        endpoint_url (str):
        name (str):
        transport (MCPTransport):
        description (str | Unset):
        oauth_client_secret (str | Unset): OAuth application secret. Cannot accompany clientSecretId.
    """

    authentication: MCPAuthentication
    endpoint_url: str
    name: str
    transport: MCPTransport
    description: str | Unset = UNSET
    oauth_client_secret: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        authentication = self.authentication.to_dict()

        endpoint_url = self.endpoint_url

        name = self.name

        transport = self.transport.value

        description = self.description

        oauth_client_secret = self.oauth_client_secret

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "authentication": authentication,
                "endpointUrl": endpoint_url,
                "name": name,
                "transport": transport,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description
        if oauth_client_secret is not UNSET:
            field_dict["oauthClientSecret"] = oauth_client_secret

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_authentication import MCPAuthentication  # noqa: PLC0415

        d = dict(src_dict)
        authentication = MCPAuthentication.from_dict(d.pop("authentication"))

        endpoint_url = d.pop("endpointUrl")

        name = d.pop("name")

        transport = MCPTransport(d.pop("transport"))

        description = d.pop("description", UNSET)

        oauth_client_secret = d.pop("oauthClientSecret", UNSET)

        create_mcp_connection_request = cls(
            authentication=authentication,
            endpoint_url=endpoint_url,
            name=name,
            transport=transport,
            description=description,
            oauth_client_secret=oauth_client_secret,
        )

        return create_mcp_connection_request
