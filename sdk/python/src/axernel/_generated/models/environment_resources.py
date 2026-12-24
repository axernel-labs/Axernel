from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="EnvironmentResources")


@_attrs_define
class EnvironmentResources:
    """
    Attributes:
        cpu (int):
        memory_mi_b (int):
    """

    cpu: int
    memory_mi_b: int

    def to_dict(self) -> dict[str, Any]:
        cpu = self.cpu

        memory_mi_b = self.memory_mi_b

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "cpu": cpu,
                "memoryMiB": memory_mi_b,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        cpu = d.pop("cpu")

        memory_mi_b = d.pop("memoryMiB")

        environment_resources = cls(
            cpu=cpu,
            memory_mi_b=memory_mi_b,
        )

        return environment_resources
