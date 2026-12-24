from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

T = TypeVar("T", bound="User")


@_attrs_define
class User:
    """
    Attributes:
        email (str):
        has_password (bool): False for an account that signs in only with GitHub. Changing the password needs one.
        id (UUID):
        name (str):
    """

    email: str
    has_password: bool
    id: UUID
    name: str

    def to_dict(self) -> dict[str, Any]:
        email = self.email

        has_password = self.has_password

        id = str(self.id)

        name = self.name

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "email": email,
                "hasPassword": has_password,
                "id": id,
                "name": name,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        email = d.pop("email")

        has_password = d.pop("hasPassword")

        id = UUID(d.pop("id"))

        name = d.pop("name")

        user = cls(
            email=email,
            has_password=has_password,
            id=id,
            name=name,
        )

        return user
