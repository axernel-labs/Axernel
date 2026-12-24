from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_authorization_status import MCPAuthorizationStatus


T = TypeVar("T", bound="MCPAuthorization")


@_attrs_define
class MCPAuthorization:
    """
    Attributes:
        connection_id (UUID):
        created_at (datetime.datetime):
        id (UUID):
        name (str):
        project_id (UUID):
        status (MCPAuthorizationStatus):
        updated_at (datetime.datetime):
        deletion_timestamp (datetime.datetime | Unset): Set when deletion begins. The authorization can no longer be
            used.
    """

    connection_id: UUID
    created_at: datetime.datetime
    id: UUID
    name: str
    project_id: UUID
    status: MCPAuthorizationStatus
    updated_at: datetime.datetime
    deletion_timestamp: datetime.datetime | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        connection_id = str(self.connection_id)

        created_at = self.created_at.isoformat()

        id = str(self.id)

        name = self.name

        project_id = str(self.project_id)

        status = self.status.to_dict()

        updated_at = self.updated_at.isoformat()

        deletion_timestamp: str | Unset = UNSET
        if not isinstance(self.deletion_timestamp, Unset):
            deletion_timestamp = self.deletion_timestamp.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "connectionId": connection_id,
                "createdAt": created_at,
                "id": id,
                "name": name,
                "projectId": project_id,
                "status": status,
                "updatedAt": updated_at,
            }
        )
        if deletion_timestamp is not UNSET:
            field_dict["deletionTimestamp"] = deletion_timestamp

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_authorization_status import MCPAuthorizationStatus  # noqa: PLC0415

        d = dict(src_dict)
        connection_id = UUID(d.pop("connectionId"))

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        name = d.pop("name")

        project_id = UUID(d.pop("projectId"))

        status = MCPAuthorizationStatus.from_dict(d.pop("status"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        _deletion_timestamp = d.pop("deletionTimestamp", UNSET)
        deletion_timestamp: datetime.datetime | Unset
        if isinstance(_deletion_timestamp, Unset):
            deletion_timestamp = UNSET
        else:
            deletion_timestamp = datetime.datetime.fromisoformat(_deletion_timestamp)

        mcp_authorization = cls(
            connection_id=connection_id,
            created_at=created_at,
            id=id,
            name=name,
            project_id=project_id,
            status=status,
            updated_at=updated_at,
            deletion_timestamp=deletion_timestamp,
        )

        return mcp_authorization
