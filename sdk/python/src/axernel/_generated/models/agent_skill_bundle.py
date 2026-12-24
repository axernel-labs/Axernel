from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="AgentSkillBundle")


@_attrs_define
class AgentSkillBundle:
    """
    Attributes:
        name (str):
        version (int):
    """

    name: str
    version: int

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
                "version": version,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        name = d.pop("name")

        version = d.pop("version")

        agent_skill_bundle = cls(
            name=name,
            version=version,
        )

        return agent_skill_bundle
