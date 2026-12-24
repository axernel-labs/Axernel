from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.secret_version import SecretVersion


T = TypeVar("T", bound="Secret")


@_attrs_define
class Secret:
    """
    Attributes:
        created_at (datetime.datetime):
        current_version (SecretVersion):
        description (str):
        id (UUID):
        name (str):
        project_id (UUID):
        updated_at (datetime.datetime):
    """

    created_at: datetime.datetime
    current_version: SecretVersion
    description: str
    id: UUID
    name: str
    project_id: UUID
    updated_at: datetime.datetime

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        current_version = self.current_version.to_dict()

        description = self.description

        id = str(self.id)

        name = self.name

        project_id = str(self.project_id)

        updated_at = self.updated_at.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "currentVersion": current_version,
                "description": description,
                "id": id,
                "name": name,
                "projectId": project_id,
                "updatedAt": updated_at,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.secret_version import SecretVersion  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        current_version = SecretVersion.from_dict(d.pop("currentVersion"))

        description = d.pop("description")

        id = UUID(d.pop("id"))

        name = d.pop("name")

        project_id = UUID(d.pop("projectId"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        secret = cls(
            created_at=created_at,
            current_version=current_version,
            description=description,
            id=id,
            name=name,
            project_id=project_id,
            updated_at=updated_at,
        )

        return secret
