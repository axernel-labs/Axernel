from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="UpdateProjectRequest")


@_attrs_define
class UpdateProjectRequest:
    """
    Attributes:
        checkpoint_retention_count (int | Unset): Number of checkpoints to keep per session. Zero keeps all checkpoints.
        name (str | Unset):
    """

    checkpoint_retention_count: int | Unset = UNSET
    name: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        checkpoint_retention_count = self.checkpoint_retention_count

        name = self.name

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if checkpoint_retention_count is not UNSET:
            field_dict["checkpointRetentionCount"] = checkpoint_retention_count
        if name is not UNSET:
            field_dict["name"] = name

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        checkpoint_retention_count = d.pop("checkpointRetentionCount", UNSET)

        name = d.pop("name", UNSET)

        update_project_request = cls(
            checkpoint_retention_count=checkpoint_retention_count,
            name=name,
        )

        return update_project_request
