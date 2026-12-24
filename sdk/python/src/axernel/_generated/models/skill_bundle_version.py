from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.skill_bundle_source import SkillBundleSource


T = TypeVar("T", bound="SkillBundleVersion")


@_attrs_define
class SkillBundleVersion:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        source (SkillBundleSource): Provide exactly one source configuration matching type.
        version (int):
    """

    created_at: datetime.datetime
    id: UUID
    source: SkillBundleSource
    version: int

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        source = self.source.to_dict()

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "source": source,
                "version": version,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.skill_bundle_source import SkillBundleSource  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        source = SkillBundleSource.from_dict(d.pop("source"))

        version = d.pop("version")

        skill_bundle_version = cls(
            created_at=created_at,
            id=id,
            source=source,
            version=version,
        )

        return skill_bundle_version
