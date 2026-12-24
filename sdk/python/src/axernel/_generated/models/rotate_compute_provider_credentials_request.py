from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.rotate_compute_provider_credentials_request_credentials import (
        RotateComputeProviderCredentialsRequestCredentials,
    )


T = TypeVar("T", bound="RotateComputeProviderCredentialsRequest")


@_attrs_define
class RotateComputeProviderCredentialsRequest:
    """
    Attributes:
        credentials (RotateComputeProviderCredentialsRequestCredentials): Replacement credentials; never returned by
            this API.
    """

    credentials: RotateComputeProviderCredentialsRequestCredentials

    def to_dict(self) -> dict[str, Any]:
        credentials = self.credentials.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "credentials": credentials,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.rotate_compute_provider_credentials_request_credentials import (
            RotateComputeProviderCredentialsRequestCredentials,  # noqa: PLC0415
        )

        d = dict(src_dict)
        credentials = RotateComputeProviderCredentialsRequestCredentials.from_dict(
            d.pop("credentials")
        )

        rotate_compute_provider_credentials_request = cls(
            credentials=credentials,
        )

        return rotate_compute_provider_credentials_request
