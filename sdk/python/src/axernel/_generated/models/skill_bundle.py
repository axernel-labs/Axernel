from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.skill_bundle_version import SkillBundleVersion


T = TypeVar("T", bound="SkillBundle")


@_attrs_define
class SkillBundle:
    """
    Attributes:
        created_at (datetime.datetime):
        current_version (SkillBundleVersion):
        description (str):
        id (UUID):
        name (str):
        org_id (UUID):
        updated_at (datetime.datetime):
    """

    created_at: datetime.datetime
    current_version: SkillBundleVersion
    description: str
    id: UUID
    name: str
    org_id: UUID
    updated_at: datetime.datetime

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        current_version = self.current_version.to_dict()

        description = self.description

        id = str(self.id)

        name = self.name

        org_id = str(self.org_id)

        updated_at = self.updated_at.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "currentVersion": current_version,
                "description": description,
                "id": id,
                "name": name,
                "orgId": org_id,
                "updatedAt": updated_at,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.skill_bundle_version import SkillBundleVersion  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        current_version = SkillBundleVersion.from_dict(d.pop("currentVersion"))

        description = d.pop("description")

        id = UUID(d.pop("id"))

        name = d.pop("name")

        org_id = UUID(d.pop("orgId"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        skill_bundle = cls(
            created_at=created_at,
            current_version=current_version,
            description=description,
            id=id,
            name=name,
            org_id=org_id,
            updated_at=updated_at,
        )

        return skill_bundle
