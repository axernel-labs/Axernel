from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..models.compute_provider_owner import ComputeProviderOwner
from ..models.compute_provider_type import ComputeProviderType
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.compute_provider_configuration import ComputeProviderConfiguration


T = TypeVar("T", bound="ComputeProvider")


@_attrs_define
class ComputeProvider:
    """
    Attributes:
        configuration (ComputeProviderConfiguration): Configuration matching the provider type.
        created_at (datetime.datetime):
        id (UUID):
        name (str):
        owner (ComputeProviderOwner):
        preload_images (bool):  Default: False.
        type_ (ComputeProviderType):
        updated_at (datetime.datetime):
        deletion_timestamp (datetime.datetime | Unset):
        idle_timeout_minutes (int | Unset): Default session idle timeout. Zero disables idle deletion; omit for no
            configured timeout. Modal providers default to 10 minutes when maxLifetimeMinutes is unset or above 10.
        max_lifetime_minutes (int | Unset): Maximum instance lifetime. Omit for no Axernel-configured limit.
        org_id (UUID | Unset): Present when owner is organisation.
    """

    configuration: ComputeProviderConfiguration
    created_at: datetime.datetime
    id: UUID
    name: str
    owner: ComputeProviderOwner
    type_: ComputeProviderType
    updated_at: datetime.datetime
    preload_images: bool = False
    deletion_timestamp: datetime.datetime | Unset = UNSET
    idle_timeout_minutes: int | Unset = UNSET
    max_lifetime_minutes: int | Unset = UNSET
    org_id: UUID | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        configuration = self.configuration.to_dict()

        created_at = self.created_at.isoformat()

        id = str(self.id)

        name = self.name

        owner = self.owner.value

        preload_images = self.preload_images

        type_ = self.type_.value

        updated_at = self.updated_at.isoformat()

        deletion_timestamp: str | Unset = UNSET
        if not isinstance(self.deletion_timestamp, Unset):
            deletion_timestamp = self.deletion_timestamp.isoformat()

        idle_timeout_minutes = self.idle_timeout_minutes

        max_lifetime_minutes = self.max_lifetime_minutes

        org_id: str | Unset = UNSET
        if not isinstance(self.org_id, Unset):
            org_id = str(self.org_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "configuration": configuration,
                "createdAt": created_at,
                "id": id,
                "name": name,
                "owner": owner,
                "preloadImages": preload_images,
                "type": type_,
                "updatedAt": updated_at,
            }
        )
        if deletion_timestamp is not UNSET:
            field_dict["deletionTimestamp"] = deletion_timestamp
        if idle_timeout_minutes is not UNSET:
            field_dict["idleTimeoutMinutes"] = idle_timeout_minutes
        if max_lifetime_minutes is not UNSET:
            field_dict["maxLifetimeMinutes"] = max_lifetime_minutes
        if org_id is not UNSET:
            field_dict["orgId"] = org_id

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.compute_provider_configuration import ComputeProviderConfiguration  # noqa: PLC0415

        d = dict(src_dict)
        configuration = ComputeProviderConfiguration.from_dict(d.pop("configuration"))

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        name = d.pop("name")

        owner = ComputeProviderOwner(d.pop("owner"))

        preload_images = d.pop("preloadImages")

        type_ = ComputeProviderType(d.pop("type"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        _deletion_timestamp = d.pop("deletionTimestamp", UNSET)
        deletion_timestamp: datetime.datetime | Unset
        if isinstance(_deletion_timestamp, Unset):
            deletion_timestamp = UNSET
        else:
            deletion_timestamp = datetime.datetime.fromisoformat(_deletion_timestamp)

        idle_timeout_minutes = d.pop("idleTimeoutMinutes", UNSET)

        max_lifetime_minutes = d.pop("maxLifetimeMinutes", UNSET)

        _org_id = d.pop("orgId", UNSET)
        org_id: UUID | Unset
        if isinstance(_org_id, Unset):
            org_id = UNSET
        else:
            org_id = UUID(_org_id)

        compute_provider = cls(
            configuration=configuration,
            created_at=created_at,
            id=id,
            name=name,
            owner=owner,
            preload_images=preload_images,
            type_=type_,
            updated_at=updated_at,
            deletion_timestamp=deletion_timestamp,
            idle_timeout_minutes=idle_timeout_minutes,
            max_lifetime_minutes=max_lifetime_minutes,
            org_id=org_id,
        )

        return compute_provider
