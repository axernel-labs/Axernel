from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="AgentSkillBundleInput")


@_attrs_define
class AgentSkillBundleInput:
    """
    Attributes:
        name (str):
        version (int | Unset): Defaults to the bundle's current version.
    """

    name: str
    version: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
            }
        )
        if version is not UNSET:
            field_dict["version"] = version

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        name = d.pop("name")

        version = d.pop("version", UNSET)

        agent_skill_bundle_input = cls(
            name=name,
            version=version,
        )

        return agent_skill_bundle_input
