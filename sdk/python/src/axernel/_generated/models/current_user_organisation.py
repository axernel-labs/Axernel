from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.organisation_role import OrganisationRole

if TYPE_CHECKING:
    from ..models.organisation import Organisation


T = TypeVar("T", bound="CurrentUserOrganisation")


@_attrs_define
class CurrentUserOrganisation:
    """
    Attributes:
        organisation (Organisation):
        role (OrganisationRole):
    """

    organisation: Organisation
    role: OrganisationRole

    def to_dict(self) -> dict[str, Any]:
        organisation = self.organisation.to_dict()

        role = self.role.value

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "organisation": organisation,
                "role": role,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.organisation import Organisation  # noqa: PLC0415

        d = dict(src_dict)
        organisation = Organisation.from_dict(d.pop("organisation"))

        role = OrganisationRole(d.pop("role"))

        current_user_organisation = cls(
            organisation=organisation,
            role=role,
        )

        return current_user_organisation
