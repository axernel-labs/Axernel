from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="AttachmentInput")


@_attrs_define
class AttachmentInput:
    """
    Attributes:
        file_id (UUID):
        description (str | Unset):
    """

    file_id: UUID
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        file_id = str(self.file_id)

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "fileId": file_id,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        file_id = UUID(d.pop("fileId"))

        description = d.pop("description", UNSET)

        attachment_input = cls(
            file_id=file_id,
            description=description,
        )

        return attachment_input
