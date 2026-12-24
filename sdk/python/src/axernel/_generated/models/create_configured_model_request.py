from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.configured_model_spec import ConfiguredModelSpec


T = TypeVar("T", bound="CreateConfiguredModelRequest")


@_attrs_define
class CreateConfiguredModelRequest:
    """
    Attributes:
        model_id (str): Upstream model identifier, distinct from this resource's generated ID.
        name (str):
        provider_id (UUID): Must reference a provider owned by the organization in the URL.
        spec (ConfiguredModelSpec):
    """

    model_id: str
    name: str
    provider_id: UUID
    spec: ConfiguredModelSpec

    def to_dict(self) -> dict[str, Any]:
        model_id = self.model_id

        name = self.name

        provider_id = str(self.provider_id)

        spec = self.spec.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "modelId": model_id,
                "name": name,
                "providerId": provider_id,
                "spec": spec,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.configured_model_spec import ConfiguredModelSpec  # noqa: PLC0415

        d = dict(src_dict)
        model_id = d.pop("modelId")

        name = d.pop("name")

        provider_id = UUID(d.pop("providerId"))

        spec = ConfiguredModelSpec.from_dict(d.pop("spec"))

        create_configured_model_request = cls(
            model_id=model_id,
            name=name,
            provider_id=provider_id,
            spec=spec,
        )

        return create_configured_model_request
