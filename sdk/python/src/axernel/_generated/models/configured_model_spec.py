from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.model_capabilities import ModelCapabilities
    from ..models.model_pricing import ModelPricing


T = TypeVar("T", bound="ConfiguredModelSpec")


@_attrs_define
class ConfiguredModelSpec:
    """
    Attributes:
        capabilities (ModelCapabilities):
        context_window_limit (int):
        pricing (ModelPricing): Prices per token this organisation's usage is metered at; used for run cost and budgets.
            Zero is allowed. Without a cache-read price, cached input tokens are charged at the input price.
        default_max_output_tokens (int | Unset): Default request limit. Must not exceed contextWindowLimit or
            maxOutputTokens when supplied.
        max_output_tokens (int | Unset): Model output ceiling, when known. Must not exceed contextWindowLimit.
    """

    capabilities: ModelCapabilities
    context_window_limit: int
    pricing: ModelPricing
    default_max_output_tokens: int | Unset = UNSET
    max_output_tokens: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        capabilities = self.capabilities.to_dict()

        context_window_limit = self.context_window_limit

        pricing = self.pricing.to_dict()

        default_max_output_tokens = self.default_max_output_tokens

        max_output_tokens = self.max_output_tokens

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "capabilities": capabilities,
                "contextWindowLimit": context_window_limit,
                "pricing": pricing,
            }
        )
        if default_max_output_tokens is not UNSET:
            field_dict["defaultMaxOutputTokens"] = default_max_output_tokens
        if max_output_tokens is not UNSET:
            field_dict["maxOutputTokens"] = max_output_tokens

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.model_capabilities import ModelCapabilities  # noqa: PLC0415
        from ..models.model_pricing import ModelPricing  # noqa: PLC0415

        d = dict(src_dict)
        capabilities = ModelCapabilities.from_dict(d.pop("capabilities"))

        context_window_limit = d.pop("contextWindowLimit")

        pricing = ModelPricing.from_dict(d.pop("pricing"))

        default_max_output_tokens = d.pop("defaultMaxOutputTokens", UNSET)

        max_output_tokens = d.pop("maxOutputTokens", UNSET)

        configured_model_spec = cls(
            capabilities=capabilities,
            context_window_limit=context_window_limit,
            pricing=pricing,
            default_max_output_tokens=default_max_output_tokens,
            max_output_tokens=max_output_tokens,
        )

        return configured_model_spec
