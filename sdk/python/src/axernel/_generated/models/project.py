from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="Project")


@_attrs_define
class Project:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        name (str):
        org_id (UUID):
        updated_at (datetime.datetime):
        checkpoint_retention_count (int | Unset): Number of checkpoints to keep per session. Zero keeps all checkpoints.
    """

    created_at: datetime.datetime
    id: UUID
    name: str
    org_id: UUID
    updated_at: datetime.datetime
    checkpoint_retention_count: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        name = self.name

        org_id = str(self.org_id)

        updated_at = self.updated_at.isoformat()

        checkpoint_retention_count = self.checkpoint_retention_count

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "name": name,
                "orgId": org_id,
                "updatedAt": updated_at,
            }
        )
        if checkpoint_retention_count is not UNSET:
            field_dict["checkpointRetentionCount"] = checkpoint_retention_count

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        name = d.pop("name")

        org_id = UUID(d.pop("orgId"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        checkpoint_retention_count = d.pop("checkpointRetentionCount", UNSET)

        project = cls(
            created_at=created_at,
            id=id,
            name=name,
            org_id=org_id,
            updated_at=updated_at,
            checkpoint_retention_count=checkpoint_retention_count,
        )

        return project
