from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.secret_data import SecretData


T = TypeVar("T", bound="CreateSecretRequest")


@_attrs_define
class CreateSecretRequest:
    """
    Attributes:
        data (SecretData): Key names mapped to values. A key has 1 to 128 letters, digits, '_', '-' or '.'. Values are
            never returned.
        name (str): Unique within the project.
        description (str | Unset):
    """

    data: SecretData
    name: str
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        data = self.data.to_dict()

        name = self.name

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "data": data,
                "name": name,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.secret_data import SecretData  # noqa: PLC0415

        d = dict(src_dict)
        data = SecretData.from_dict(d.pop("data"))

        name = d.pop("name")

        description = d.pop("description", UNSET)

        create_secret_request = cls(
            data=data,
            name=name,
            description=description,
        )

        return create_secret_request
