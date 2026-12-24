from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..models.configured_model_owner import ConfiguredModelOwner

if TYPE_CHECKING:
    from ..models.configured_model_spec import ConfiguredModelSpec


T = TypeVar("T", bound="ConfiguredModel")


@_attrs_define
class ConfiguredModel:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        model_id (str): Upstream model identifier.
        name (str):
        owner (ConfiguredModelOwner):
        provider_id (UUID): Ownership is inherited from this provider.
        spec (ConfiguredModelSpec):
        updated_at (datetime.datetime):
    """

    created_at: datetime.datetime
    id: UUID
    model_id: str
    name: str
    owner: ConfiguredModelOwner
    provider_id: UUID
    spec: ConfiguredModelSpec
    updated_at: datetime.datetime

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        model_id = self.model_id

        name = self.name

        owner = self.owner.value

        provider_id = str(self.provider_id)

        spec = self.spec.to_dict()

        updated_at = self.updated_at.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "modelId": model_id,
                "name": name,
                "owner": owner,
                "providerId": provider_id,
                "spec": spec,
                "updatedAt": updated_at,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.configured_model_spec import ConfiguredModelSpec  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        model_id = d.pop("modelId")

        name = d.pop("name")

        owner = ConfiguredModelOwner(d.pop("owner"))

        provider_id = UUID(d.pop("providerId"))

        spec = ConfiguredModelSpec.from_dict(d.pop("spec"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        configured_model = cls(
            created_at=created_at,
            id=id,
            model_id=model_id,
            name=name,
            owner=owner,
            provider_id=provider_id,
            spec=spec,
            updated_at=updated_at,
        )

        return configured_model
