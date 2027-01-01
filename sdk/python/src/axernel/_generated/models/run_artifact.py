from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="RunArtifact")


@_attrs_define
class RunArtifact:
    """
    Attributes:
        artifact_id (UUID):
        name (str):
        relative_path (str): File path relative to the run's artifact directory.
        size_bytes (int):
        media_type (str | Unset):
    """

    artifact_id: UUID
    name: str
    relative_path: str
    size_bytes: int
    media_type: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        artifact_id = str(self.artifact_id)

        name = self.name

        relative_path = self.relative_path

        size_bytes = self.size_bytes

        media_type = self.media_type

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "artifactId": artifact_id,
                "name": name,
                "relativePath": relative_path,
                "sizeBytes": size_bytes,
            }
        )
        if media_type is not UNSET:
            field_dict["mediaType"] = media_type

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        artifact_id = UUID(d.pop("artifactId"))

        name = d.pop("name")

        relative_path = d.pop("relativePath")

        size_bytes = d.pop("sizeBytes")

        media_type = d.pop("mediaType", UNSET)

        run_artifact = cls(
            artifact_id=artifact_id,
            name=name,
            relative_path=relative_path,
            size_bytes=size_bytes,
            media_type=media_type,
        )

        return run_artifact
