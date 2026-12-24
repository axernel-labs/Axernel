from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.compute_provider_type import ComputeProviderType
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.compute_provider_configuration import ComputeProviderConfiguration
    from ..models.create_compute_provider_request_credentials import (
        CreateComputeProviderRequestCredentials,
    )


T = TypeVar("T", bound="CreateComputeProviderRequest")


@_attrs_define
class CreateComputeProviderRequest:
    """
    Attributes:
        configuration (ComputeProviderConfiguration): Configuration matching the provider type.
        name (str):
        type_ (ComputeProviderType):
        credentials (CreateComputeProviderRequestCredentials | Unset): Provider credentials. Omit for local Docker.
        idle_timeout_minutes (int | Unset): Default session idle timeout. Zero disables idle deletion; omit for no
            configured timeout. Modal providers default to 10 minutes when maxLifetimeMinutes is unset or above 10.
        max_lifetime_minutes (int | Unset): Maximum instance lifetime. Omit for no Axernel-configured limit.
        preload_images (bool | Unset):  Default: False.
    """

    configuration: ComputeProviderConfiguration
    name: str
    type_: ComputeProviderType
    credentials: CreateComputeProviderRequestCredentials | Unset = UNSET
    idle_timeout_minutes: int | Unset = UNSET
    max_lifetime_minutes: int | Unset = UNSET
    preload_images: bool | Unset = False

    def to_dict(self) -> dict[str, Any]:
        configuration = self.configuration.to_dict()

        name = self.name

        type_ = self.type_.value

        credentials: dict[str, Any] | Unset = UNSET
        if not isinstance(self.credentials, Unset):
            credentials = self.credentials.to_dict()

        idle_timeout_minutes = self.idle_timeout_minutes

        max_lifetime_minutes = self.max_lifetime_minutes

        preload_images = self.preload_images

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "configuration": configuration,
                "name": name,
                "type": type_,
            }
        )
        if credentials is not UNSET:
            field_dict["credentials"] = credentials
        if idle_timeout_minutes is not UNSET:
            field_dict["idleTimeoutMinutes"] = idle_timeout_minutes
        if max_lifetime_minutes is not UNSET:
            field_dict["maxLifetimeMinutes"] = max_lifetime_minutes
        if preload_images is not UNSET:
            field_dict["preloadImages"] = preload_images

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.compute_provider_configuration import ComputeProviderConfiguration  # noqa: PLC0415
        from ..models.create_compute_provider_request_credentials import (
            CreateComputeProviderRequestCredentials,  # noqa: PLC0415
        )

        d = dict(src_dict)
        configuration = ComputeProviderConfiguration.from_dict(d.pop("configuration"))

        name = d.pop("name")

        type_ = ComputeProviderType(d.pop("type"))

        _credentials = d.pop("credentials", UNSET)
        credentials: CreateComputeProviderRequestCredentials | Unset
        if isinstance(_credentials, Unset):
            credentials = UNSET
        else:
            credentials = CreateComputeProviderRequestCredentials.from_dict(_credentials)

        idle_timeout_minutes = d.pop("idleTimeoutMinutes", UNSET)

        max_lifetime_minutes = d.pop("maxLifetimeMinutes", UNSET)

        preload_images = d.pop("preloadImages", UNSET)

        create_compute_provider_request = cls(
            configuration=configuration,
            name=name,
            type_=type_,
            credentials=credentials,
            idle_timeout_minutes=idle_timeout_minutes,
            max_lifetime_minutes=max_lifetime_minutes,
            preload_images=preload_images,
        )

        return create_compute_provider_request
