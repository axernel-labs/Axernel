from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.secret_data import SecretData


T = TypeVar("T", bound="UpdateSecretRequest")


@_attrs_define
class UpdateSecretRequest:
    """
    Attributes:
        base_version (int): The currentVersion.version this edit is based on.
        description (str):
        name (str):
        data (SecretData | Unset): Key names mapped to values. A key has 1 to 128 letters, digits, '_', '-' or '.'.
            Values are never returned.
    """

    base_version: int
    description: str
    name: str
    data: SecretData | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        base_version = self.base_version

        description = self.description

        name = self.name

        data: dict[str, Any] | Unset = UNSET
        if not isinstance(self.data, Unset):
            data = self.data.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "baseVersion": base_version,
                "description": description,
                "name": name,
            }
        )
        if data is not UNSET:
            field_dict["data"] = data

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.secret_data import SecretData  # noqa: PLC0415

        d = dict(src_dict)
        base_version = d.pop("baseVersion")

        description = d.pop("description")

        name = d.pop("name")

        _data = d.pop("data", UNSET)
        data: SecretData | Unset
        if isinstance(_data, Unset):
            data = UNSET
        else:
            data = SecretData.from_dict(_data)

        update_secret_request = cls(
            base_version=base_version,
            description=description,
            name=name,
            data=data,
        )

        return update_secret_request
