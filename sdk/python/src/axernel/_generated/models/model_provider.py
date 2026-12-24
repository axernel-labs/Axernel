from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..models.model_api_format import ModelAPIFormat
from ..models.model_provider_owner import ModelProviderOwner
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.model_provider_status import ModelProviderStatus


T = TypeVar("T", bound="ModelProvider")


@_attrs_define
class ModelProvider:
    """
    Attributes:
        api_format (ModelAPIFormat):
        base_url (str):
        created_at (datetime.datetime):
        generation (int):
        id (UUID):
        name (str):
        owner (ModelProviderOwner):
        status (ModelProviderStatus):
        updated_at (datetime.datetime):
        org_id (UUID | Unset): Present when owner is organisation.
    """

    api_format: ModelAPIFormat
    base_url: str
    created_at: datetime.datetime
    generation: int
    id: UUID
    name: str
    owner: ModelProviderOwner
    status: ModelProviderStatus
    updated_at: datetime.datetime
    org_id: UUID | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        api_format = self.api_format.value

        base_url = self.base_url

        created_at = self.created_at.isoformat()

        generation = self.generation

        id = str(self.id)

        name = self.name

        owner = self.owner.value

        status = self.status.to_dict()

        updated_at = self.updated_at.isoformat()

        org_id: str | Unset = UNSET
        if not isinstance(self.org_id, Unset):
            org_id = str(self.org_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "apiFormat": api_format,
                "baseUrl": base_url,
                "createdAt": created_at,
                "generation": generation,
                "id": id,
                "name": name,
                "owner": owner,
                "status": status,
                "updatedAt": updated_at,
            }
        )
        if org_id is not UNSET:
            field_dict["orgId"] = org_id

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.model_provider_status import ModelProviderStatus  # noqa: PLC0415

        d = dict(src_dict)
        api_format = ModelAPIFormat(d.pop("apiFormat"))

        base_url = d.pop("baseUrl")

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        generation = d.pop("generation")

        id = UUID(d.pop("id"))

        name = d.pop("name")

        owner = ModelProviderOwner(d.pop("owner"))

        status = ModelProviderStatus.from_dict(d.pop("status"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        _org_id = d.pop("orgId", UNSET)
        org_id: UUID | Unset
        if isinstance(_org_id, Unset):
            org_id = UNSET
        else:
            org_id = UUID(_org_id)

        model_provider = cls(
            api_format=api_format,
            base_url=base_url,
            created_at=created_at,
            generation=generation,
            id=id,
            name=name,
            owner=owner,
            status=status,
            updated_at=updated_at,
            org_id=org_id,
        )

        return model_provider
