from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, cast
from uuid import UUID

from attrs import define as _attrs_define

T = TypeVar("T", bound="CLILoginScope")


@_attrs_define
class CLILoginScope:
    """
    Attributes:
        organisation_grants (list[str]):
        organisation_id (UUID):
        project_grants (list[str]):
        project_ids (list[UUID]):
    """

    organisation_grants: list[str]
    organisation_id: UUID
    project_grants: list[str]
    project_ids: list[UUID]

    def to_dict(self) -> dict[str, Any]:
        organisation_grants = self.organisation_grants

        organisation_id = str(self.organisation_id)

        project_grants = self.project_grants

        project_ids = []
        for project_ids_item_data in self.project_ids:
            project_ids_item = str(project_ids_item_data)
            project_ids.append(project_ids_item)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "organisationGrants": organisation_grants,
                "organisationId": organisation_id,
                "projectGrants": project_grants,
                "projectIds": project_ids,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        organisation_grants = cast(list[str], d.pop("organisationGrants"))

        organisation_id = UUID(d.pop("organisationId"))

        project_grants = cast(list[str], d.pop("projectGrants"))

        project_ids = []
        _project_ids = d.pop("projectIds")
        for project_ids_item_data in _project_ids:
            project_ids_item = UUID(project_ids_item_data)

            project_ids.append(project_ids_item)

        cli_login_scope = cls(
            organisation_grants=organisation_grants,
            organisation_id=organisation_id,
            project_grants=project_grants,
            project_ids=project_ids,
        )

        return cli_login_scope
