from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..models.project_role import ProjectRole

T = TypeVar("T", bound="ProjectMember")


@_attrs_define
class ProjectMember:
    """
    Attributes:
        email (str):
        joined_at (datetime.datetime):
        name (str):
        role (ProjectRole):
        user_id (UUID):
    """

    email: str
    joined_at: datetime.datetime
    name: str
    role: ProjectRole
    user_id: UUID

    def to_dict(self) -> dict[str, Any]:
        email = self.email

        joined_at = self.joined_at.isoformat()

        name = self.name

        role = self.role.value

        user_id = str(self.user_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "email": email,
                "joinedAt": joined_at,
                "name": name,
                "role": role,
                "userId": user_id,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        email = d.pop("email")

        joined_at = datetime.datetime.fromisoformat(d.pop("joinedAt"))

        name = d.pop("name")

        role = ProjectRole(d.pop("role"))

        user_id = UUID(d.pop("userId"))

        project_member = cls(
            email=email,
            joined_at=joined_at,
            name=name,
            role=role,
            user_id=user_id,
        )

        return project_member
