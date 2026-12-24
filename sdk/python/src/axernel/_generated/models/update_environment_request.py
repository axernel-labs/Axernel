from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.environment_spec import EnvironmentSpec


T = TypeVar("T", bound="UpdateEnvironmentRequest")


@_attrs_define
class UpdateEnvironmentRequest:
    """
    Attributes:
        base_version (int): The currentVersion.version this edit is based on.
        description (str):
        name (str):
        spec (EnvironmentSpec):
    """

    base_version: int
    description: str
    name: str
    spec: EnvironmentSpec

    def to_dict(self) -> dict[str, Any]:
        base_version = self.base_version

        description = self.description

        name = self.name

        spec = self.spec.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "baseVersion": base_version,
                "description": description,
                "name": name,
                "spec": spec,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.environment_spec import EnvironmentSpec  # noqa: PLC0415

        d = dict(src_dict)
        base_version = d.pop("baseVersion")

        description = d.pop("description")

        name = d.pop("name")

        spec = EnvironmentSpec.from_dict(d.pop("spec"))

        update_environment_request = cls(
            base_version=base_version,
            description=description,
            name=name,
            spec=spec,
        )

        return update_environment_request
