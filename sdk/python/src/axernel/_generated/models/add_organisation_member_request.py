from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.organisation_role import OrganisationRole

T = TypeVar("T", bound="AddOrganisationMemberRequest")


@_attrs_define
class AddOrganisationMemberRequest:
    """
    Attributes:
        email (str):
        role (OrganisationRole):
    """

    email: str
    role: OrganisationRole

    def to_dict(self) -> dict[str, Any]:
        email = self.email

        role = self.role.value

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "email": email,
                "role": role,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        email = d.pop("email")

        role = OrganisationRole(d.pop("role"))

        add_organisation_member_request = cls(
            email=email,
            role=role,
        )

        return add_organisation_member_request
