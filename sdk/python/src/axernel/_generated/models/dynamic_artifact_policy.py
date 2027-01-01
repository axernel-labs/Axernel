from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="DynamicArtifactPolicy")


@_attrs_define
class DynamicArtifactPolicy:
    """Collect files from the current run's artifact directory. An empty object enables collection without requiring files.
    Omitting this field disables collection on create and update. Cannot be combined with a nonempty artifacts list.

        Attributes:
            max_files (int | Unset):
            min_files (int | Unset):
    """

    max_files: int | Unset = UNSET
    min_files: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        max_files = self.max_files

        min_files = self.min_files

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if max_files is not UNSET:
            field_dict["maxFiles"] = max_files
        if min_files is not UNSET:
            field_dict["minFiles"] = min_files

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        max_files = d.pop("maxFiles", UNSET)

        min_files = d.pop("minFiles", UNSET)

        dynamic_artifact_policy = cls(
            max_files=max_files,
            min_files=min_files,
        )

        return dynamic_artifact_policy
