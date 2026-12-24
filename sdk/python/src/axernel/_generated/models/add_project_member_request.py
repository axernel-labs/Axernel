from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.project_role import ProjectRole

T = TypeVar("T", bound="AddProjectMemberRequest")


@_attrs_define
class AddProjectMemberRequest:
    """
    Attributes:
        email (str):
        role (ProjectRole):
    """

    email: str
    role: ProjectRole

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

        role = ProjectRole(d.pop("role"))

        add_project_member_request = cls(
            email=email,
            role=role,
        )

        return add_project_member_request
