from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..models.environment_owner import EnvironmentOwner
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.environment_version import EnvironmentVersion


T = TypeVar("T", bound="Environment")


@_attrs_define
class Environment:
    """
    Attributes:
        created_at (datetime.datetime):
        current_version (EnvironmentVersion):
        description (str):
        id (UUID):
        name (str):
        owner (EnvironmentOwner):
        updated_at (datetime.datetime):
        project_id (UUID | Unset): Present when owner is project.
    """

    created_at: datetime.datetime
    current_version: EnvironmentVersion
    description: str
    id: UUID
    name: str
    owner: EnvironmentOwner
    updated_at: datetime.datetime
    project_id: UUID | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        current_version = self.current_version.to_dict()

        description = self.description

        id = str(self.id)

        name = self.name

        owner = self.owner.value

        updated_at = self.updated_at.isoformat()

        project_id: str | Unset = UNSET
        if not isinstance(self.project_id, Unset):
            project_id = str(self.project_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "currentVersion": current_version,
                "description": description,
                "id": id,
                "name": name,
                "owner": owner,
                "updatedAt": updated_at,
            }
        )
        if project_id is not UNSET:
            field_dict["projectId"] = project_id

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.environment_version import EnvironmentVersion  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        current_version = EnvironmentVersion.from_dict(d.pop("currentVersion"))

        description = d.pop("description")

        id = UUID(d.pop("id"))

        name = d.pop("name")

        owner = EnvironmentOwner(d.pop("owner"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        _project_id = d.pop("projectId", UNSET)
        project_id: UUID | Unset
        if isinstance(_project_id, Unset):
            project_id = UNSET
        else:
            project_id = UUID(_project_id)

        environment = cls(
            created_at=created_at,
            current_version=current_version,
            description=description,
            id=id,
            name=name,
            owner=owner,
            updated_at=updated_at,
            project_id=project_id,
        )

        return environment
