from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.model_api_format import ModelAPIFormat

if TYPE_CHECKING:
    from ..models.create_model_provider_request_credentials import (
        CreateModelProviderRequestCredentials,
    )


T = TypeVar("T", bound="CreateModelProviderRequest")


@_attrs_define
class CreateModelProviderRequest:
    """
    Attributes:
        api_format (ModelAPIFormat):
        base_url (str): Absolute HTTP or HTTPS endpoint URL. Example: https://openrouter.ai/api/v1.
        credentials (CreateModelProviderRequestCredentials): Credential entries encrypted into an internal secret; never
            returned by this API.
        name (str):
    """

    api_format: ModelAPIFormat
    base_url: str
    credentials: CreateModelProviderRequestCredentials
    name: str

    def to_dict(self) -> dict[str, Any]:
        api_format = self.api_format.value

        base_url = self.base_url

        credentials = self.credentials.to_dict()

        name = self.name

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "apiFormat": api_format,
                "baseUrl": base_url,
                "credentials": credentials,
                "name": name,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.create_model_provider_request_credentials import (
            CreateModelProviderRequestCredentials,  # noqa: PLC0415
        )

        d = dict(src_dict)
        api_format = ModelAPIFormat(d.pop("apiFormat"))

        base_url = d.pop("baseUrl")

        credentials = CreateModelProviderRequestCredentials.from_dict(d.pop("credentials"))

        name = d.pop("name")

        create_model_provider_request = cls(
            api_format=api_format,
            base_url=base_url,
            credentials=credentials,
            name=name,
        )

        return create_model_provider_request
