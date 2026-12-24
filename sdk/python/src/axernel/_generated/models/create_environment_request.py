from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.environment_spec import EnvironmentSpec


T = TypeVar("T", bound="CreateEnvironmentRequest")


@_attrs_define
class CreateEnvironmentRequest:
    """
    Attributes:
        name (str): Unique within the project.
        spec (EnvironmentSpec):
        description (str | Unset):
    """

    name: str
    spec: EnvironmentSpec
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        spec = self.spec.to_dict()

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
                "spec": spec,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.environment_spec import EnvironmentSpec  # noqa: PLC0415

        d = dict(src_dict)
        name = d.pop("name")

        spec = EnvironmentSpec.from_dict(d.pop("spec"))

        description = d.pop("description", UNSET)

        create_environment_request = cls(
            name=name,
            spec=spec,
            description=description,
        )

        return create_environment_request
