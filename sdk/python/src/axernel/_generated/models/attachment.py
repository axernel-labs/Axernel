from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="Attachment")


@_attrs_define
class Attachment:
    """
    Attributes:
        file_id (UUID):
        media_type (str):
        name (str):
        description (str | Unset):
    """

    file_id: UUID
    media_type: str
    name: str
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        file_id = str(self.file_id)

        media_type = self.media_type

        name = self.name

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "fileId": file_id,
                "mediaType": media_type,
                "name": name,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        file_id = UUID(d.pop("fileId"))

        media_type = d.pop("mediaType")

        name = d.pop("name")

        description = d.pop("description", UNSET)

        attachment = cls(
            file_id=file_id,
            media_type=media_type,
            name=name,
            description=description,
        )

        return attachment
