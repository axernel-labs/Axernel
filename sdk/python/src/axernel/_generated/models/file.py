from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define
from attrs import field as _attrs_field

from ..types import UNSET, Unset

T = TypeVar("T", bound="File")


@_attrs_define
class File:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        media_type (str):
        name (str):
        org_id (UUID):
        sha256 (str):
        size_bytes (int):
        project_id (UUID | Unset): Present for project-owned files.
    """

    created_at: datetime.datetime
    id: UUID
    media_type: str
    name: str
    org_id: UUID
    sha256: str
    size_bytes: int
    project_id: UUID | Unset = UNSET
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        media_type = self.media_type

        name = self.name

        org_id = str(self.org_id)

        sha256 = self.sha256

        size_bytes = self.size_bytes

        project_id: str | Unset = UNSET
        if not isinstance(self.project_id, Unset):
            project_id = str(self.project_id)

        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "mediaType": media_type,
                "name": name,
                "orgId": org_id,
                "sha256": sha256,
                "sizeBytes": size_bytes,
            }
        )
        if project_id is not UNSET:
            field_dict["projectId"] = project_id

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        media_type = d.pop("mediaType")

        name = d.pop("name")

        org_id = UUID(d.pop("orgId"))

        sha256 = d.pop("sha256")

        size_bytes = d.pop("sizeBytes")

        _project_id = d.pop("projectId", UNSET)
        project_id: UUID | Unset
        if isinstance(_project_id, Unset):
            project_id = UNSET
        else:
            project_id = UUID(_project_id)

        file = cls(
            created_at=created_at,
            id=id,
            media_type=media_type,
            name=name,
            org_id=org_id,
            sha256=sha256,
            size_bytes=size_bytes,
            project_id=project_id,
        )

        file.additional_properties = d
        return file

    @property
    def additional_keys(self) -> list[str]:
        return list(self.additional_properties.keys())

    def __getitem__(self, key: str) -> Any:
        return self.additional_properties[key]

    def __setitem__(self, key: str, value: Any) -> None:
        self.additional_properties[key] = value

    def __delitem__(self, key: str) -> None:
        del self.additional_properties[key]

    def __contains__(self, key: str) -> bool:
        return key in self.additional_properties
