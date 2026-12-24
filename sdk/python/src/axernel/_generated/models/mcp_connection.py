from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..models.mcp_transport import MCPTransport
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_authentication import MCPAuthentication


T = TypeVar("T", bound="MCPConnection")


@_attrs_define
class MCPConnection:
    """
    Attributes:
        authentication (MCPAuthentication): Configuration must match the selected authentication type.
        created_at (datetime.datetime):
        endpoint_url (str):
        id (UUID):
        name (str):
        org_id (UUID):
        transport (MCPTransport):
        updated_at (datetime.datetime):
        description (str | Unset):
    """

    authentication: MCPAuthentication
    created_at: datetime.datetime
    endpoint_url: str
    id: UUID
    name: str
    org_id: UUID
    transport: MCPTransport
    updated_at: datetime.datetime
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        authentication = self.authentication.to_dict()

        created_at = self.created_at.isoformat()

        endpoint_url = self.endpoint_url

        id = str(self.id)

        name = self.name

        org_id = str(self.org_id)

        transport = self.transport.value

        updated_at = self.updated_at.isoformat()

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "authentication": authentication,
                "createdAt": created_at,
                "endpointUrl": endpoint_url,
                "id": id,
                "name": name,
                "orgId": org_id,
                "transport": transport,
                "updatedAt": updated_at,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_authentication import MCPAuthentication  # noqa: PLC0415

        d = dict(src_dict)
        authentication = MCPAuthentication.from_dict(d.pop("authentication"))

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        endpoint_url = d.pop("endpointUrl")

        id = UUID(d.pop("id"))

        name = d.pop("name")

        org_id = UUID(d.pop("orgId"))

        transport = MCPTransport(d.pop("transport"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        description = d.pop("description", UNSET)

        mcp_connection = cls(
            authentication=authentication,
            created_at=created_at,
            endpoint_url=endpoint_url,
            id=id,
            name=name,
            org_id=org_id,
            transport=transport,
            updated_at=updated_at,
            description=description,
        )

        return mcp_connection
