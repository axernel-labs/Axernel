from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="AgentArtifactRequirement")


@_attrs_define
class AgentArtifactRequirement:
    """
    Attributes:
        file_name (str): Safe relative path within the artifact directory.
        name (str):
        required (bool):
        media_type (str | Unset):
    """

    file_name: str
    name: str
    required: bool
    media_type: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        file_name = self.file_name

        name = self.name

        required = self.required

        media_type = self.media_type

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "fileName": file_name,
                "name": name,
                "required": required,
            }
        )
        if media_type is not UNSET:
            field_dict["mediaType"] = media_type

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        file_name = d.pop("fileName")

        name = d.pop("name")

        required = d.pop("required")

        media_type = d.pop("mediaType", UNSET)

        agent_artifact_requirement = cls(
            file_name=file_name,
            name=name,
            required=required,
            media_type=media_type,
        )

        return agent_artifact_requirement
