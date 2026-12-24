from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="CreateProjectRequest")


@_attrs_define
class CreateProjectRequest:
    """
    Attributes:
        name (str):
        checkpoint_retention_count (int | Unset): Number of checkpoints to keep per session. Zero keeps all checkpoints.
            Defaults to 3.
    """

    name: str
    checkpoint_retention_count: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        checkpoint_retention_count = self.checkpoint_retention_count

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
            }
        )
        if checkpoint_retention_count is not UNSET:
            field_dict["checkpointRetentionCount"] = checkpoint_retention_count

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        name = d.pop("name")

        checkpoint_retention_count = d.pop("checkpointRetentionCount", UNSET)

        create_project_request = cls(
            name=name,
            checkpoint_retention_count=checkpoint_retention_count,
        )

        return create_project_request
