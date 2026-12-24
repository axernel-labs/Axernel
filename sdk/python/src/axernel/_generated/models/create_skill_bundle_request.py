from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.skill_bundle_source_input import SkillBundleSourceInput


T = TypeVar("T", bound="CreateSkillBundleRequest")


@_attrs_define
class CreateSkillBundleRequest:
    """
    Attributes:
        name (str):
        source (SkillBundleSourceInput): Provide exactly one source configuration matching type.
        description (str | Unset):
    """

    name: str
    source: SkillBundleSourceInput
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        source = self.source.to_dict()

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
                "source": source,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.skill_bundle_source_input import SkillBundleSourceInput  # noqa: PLC0415

        d = dict(src_dict)
        name = d.pop("name")

        source = SkillBundleSourceInput.from_dict(d.pop("source"))

        description = d.pop("description", UNSET)

        create_skill_bundle_request = cls(
            name=name,
            source=source,
            description=description,
        )

        return create_skill_bundle_request
