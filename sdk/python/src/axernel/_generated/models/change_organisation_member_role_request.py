from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.organisation_role import OrganisationRole

T = TypeVar("T", bound="ChangeOrganisationMemberRoleRequest")


@_attrs_define
class ChangeOrganisationMemberRoleRequest:
    """
    Attributes:
        role (OrganisationRole):
    """

    role: OrganisationRole

    def to_dict(self) -> dict[str, Any]:
        role = self.role.value

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "role": role,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        role = OrganisationRole(d.pop("role"))

        change_organisation_member_role_request = cls(
            role=role,
        )

        return change_organisation_member_role_request
