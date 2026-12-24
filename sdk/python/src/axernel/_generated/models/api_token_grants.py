from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, cast

from attrs import define as _attrs_define

T = TypeVar("T", bound="APITokenGrants")


@_attrs_define
class APITokenGrants:
    """
    Attributes:
        organisation_grants (list[str]):
        project_grants (list[str]):
    """

    organisation_grants: list[str]
    project_grants: list[str]

    def to_dict(self) -> dict[str, Any]:
        organisation_grants = self.organisation_grants

        project_grants = self.project_grants

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "organisationGrants": organisation_grants,
                "projectGrants": project_grants,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        organisation_grants = cast(list[str], d.pop("organisationGrants"))

        project_grants = cast(list[str], d.pop("projectGrants"))

        api_token_grants = cls(
            organisation_grants=organisation_grants,
            project_grants=project_grants,
        )

        return api_token_grants
