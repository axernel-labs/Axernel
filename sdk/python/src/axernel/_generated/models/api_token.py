from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar, cast
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="APIToken")


@_attrs_define
class APIToken:
    """
    Attributes:
        created_at (datetime.datetime):
        display_prefix (str): First characters of the secret, to recognise the token.
        id (UUID):
        name (str):
        organisation_grants (list[str]):
        project_grants (list[str]):
        project_ids (list[UUID]):
        expires_at (datetime.datetime | Unset):
        revoked_at (datetime.datetime | Unset):
    """

    created_at: datetime.datetime
    display_prefix: str
    id: UUID
    name: str
    organisation_grants: list[str]
    project_grants: list[str]
    project_ids: list[UUID]
    expires_at: datetime.datetime | Unset = UNSET
    revoked_at: datetime.datetime | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        display_prefix = self.display_prefix

        id = str(self.id)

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

        revoked_at: str | Unset = UNSET
        if not isinstance(self.revoked_at, Unset):
            revoked_at = self.revoked_at.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "displayPrefix": display_prefix,
                "id": id,
                "name": name,
                "organisationGrants": organisation_grants,
                "projectGrants": project_grants,
                "projectIds": project_ids,
            }
        )
        if expires_at is not UNSET:
            field_dict["expiresAt"] = expires_at
        if revoked_at is not UNSET:
            field_dict["revokedAt"] = revoked_at

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        display_prefix = d.pop("displayPrefix")

        id = UUID(d.pop("id"))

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

        _revoked_at = d.pop("revokedAt", UNSET)
        revoked_at: datetime.datetime | Unset
        if isinstance(_revoked_at, Unset):
            revoked_at = UNSET
        else:
            revoked_at = datetime.datetime.fromisoformat(_revoked_at)

        api_token = cls(
            created_at=created_at,
            display_prefix=display_prefix,
            id=id,
            name=name,
            organisation_grants=organisation_grants,
            project_grants=project_grants,
            project_ids=project_ids,
            expires_at=expires_at,
            revoked_at=revoked_at,
        )

        return api_token
