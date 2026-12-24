from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar, cast
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="CreateAPITokenRequest")


@_attrs_define
class CreateAPITokenRequest:
    """
    Attributes:
        name (str):
        organisation_grants (list[str]):
        project_grants (list[str]):
        project_ids (list[UUID]):
        expires_at (datetime.datetime | Unset):
    """

    name: str
    organisation_grants: list[str]
    project_grants: list[str]
    project_ids: list[UUID]
    expires_at: datetime.datetime | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        name = self.name

        organisation_grants = self.organisation_grants

        project_grants = self.project_grants

        project_ids = []
        for project_ids_item_data in self.project_ids:
            project_ids_item = str(project_ids_item_data)
            project_ids.append(project_ids_item)

        expires_at: str | Unset = UNSET
        if not isinstance(self.expires_at, Unset):
            expires_at = self.expires_at.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "name": name,
                "organisationGrants": organisation_grants,
                "projectGrants": project_grants,
                "projectIds": project_ids,
            }
        )
        if expires_at is not UNSET:
            field_dict["expiresAt"] = expires_at

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        name = d.pop("name")

        organisation_grants = cast(list[str], d.pop("organisationGrants"))

        project_grants = cast(list[str], d.pop("projectGrants"))

        project_ids = []
        _project_ids = d.pop("projectIds")
        for project_ids_item_data in _project_ids:
            project_ids_item = UUID(project_ids_item_data)

            project_ids.append(project_ids_item)

        _expires_at = d.pop("expiresAt", UNSET)
        expires_at: datetime.datetime | Unset
        if isinstance(_expires_at, Unset):
            expires_at = UNSET
        else:
            expires_at = datetime.datetime.fromisoformat(_expires_at)

        create_api_token_request = cls(
            name=name,
            organisation_grants=organisation_grants,
            project_grants=project_grants,
            project_ids=project_ids,
            expires_at=expires_at,
        )

        return create_api_token_request
