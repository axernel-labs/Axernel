from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

T = TypeVar("T", bound="ArchiveSkillSource")


@_attrs_define
class ArchiveSkillSource:
    """
    Attributes:
        file_id (UUID): Organisation-owned ZIP or tar.gz file uploaded through the files API.
    """

    file_id: UUID

    def to_dict(self) -> dict[str, Any]:
        file_id = str(self.file_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "fileId": file_id,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        file_id = UUID(d.pop("fileId"))

        archive_skill_source = cls(
            file_id=file_id,
        )

        return archive_skill_source
