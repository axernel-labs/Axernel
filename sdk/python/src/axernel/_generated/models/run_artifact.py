from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

T = TypeVar("T", bound="RunArtifact")


@_attrs_define
class RunArtifact:
    """
    Attributes:
        artifact_id (UUID):
        name (str):
    """

    artifact_id: UUID
    name: str

    def to_dict(self) -> dict[str, Any]:
        artifact_id = str(self.artifact_id)

        name = self.name

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "artifactId": artifact_id,
                "name": name,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        artifact_id = UUID(d.pop("artifactId"))

        name = d.pop("name")

        run_artifact = cls(
            artifact_id=artifact_id,
            name=name,
        )

        return run_artifact
