from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.artifact_status import ArtifactStatus


T = TypeVar("T", bound="Artifact")


@_attrs_define
class Artifact:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        name (str):
        run_id (UUID):
        status (ArtifactStatus):
        media_type (str | Unset):
    """

    created_at: datetime.datetime
    id: UUID
    name: str
    run_id: UUID
    status: ArtifactStatus
    media_type: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        name = self.name

        run_id = str(self.run_id)

        status = self.status.to_dict()

        media_type = self.media_type

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "name": name,
                "runId": run_id,
                "status": status,
            }
        )
        if media_type is not UNSET:
            field_dict["mediaType"] = media_type

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.artifact_status import ArtifactStatus  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        name = d.pop("name")

        run_id = UUID(d.pop("runId"))

        status = ArtifactStatus.from_dict(d.pop("status"))

        media_type = d.pop("mediaType", UNSET)

        artifact = cls(
            created_at=created_at,
            id=id,
            name=name,
            run_id=run_id,
            status=status,
            media_type=media_type,
        )

        return artifact
