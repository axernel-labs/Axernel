from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..models.pricing_currency import PricingCurrency
from ..types import UNSET, Unset

T = TypeVar("T", bound="ModelPricing")


@_attrs_define
class ModelPricing:
    """Prices per token this organisation's usage is metered at; used for run cost and budgets. Zero is allowed. Without a
    cache-read price, cached input tokens are charged at the input price.

        Attributes:
            currency (PricingCurrency):
            input_per_million_tokens (str): Decimal price per million input tokens. Example: 0.30.
            output_per_million_tokens (str): Decimal price per million output tokens, including reasoning tokens.
            cache_read_per_million_tokens (str | Unset): Decimal price per million cache-read tokens.
            cache_write_per_million_tokens (str | Unset): Decimal price per million cache-write tokens.
    """

    currency: PricingCurrency
    input_per_million_tokens: str
    output_per_million_tokens: str
    cache_read_per_million_tokens: str | Unset = UNSET
    cache_write_per_million_tokens: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        currency = self.currency.value

        input_per_million_tokens = self.input_per_million_tokens

        output_per_million_tokens = self.output_per_million_tokens

        cache_read_per_million_tokens = self.cache_read_per_million_tokens

        cache_write_per_million_tokens = self.cache_write_per_million_tokens

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "currency": currency,
                "inputPerMillionTokens": input_per_million_tokens,
                "outputPerMillionTokens": output_per_million_tokens,
            }
        )
        if cache_read_per_million_tokens is not UNSET:
            field_dict["cacheReadPerMillionTokens"] = cache_read_per_million_tokens
        if cache_write_per_million_tokens is not UNSET:
            field_dict["cacheWritePerMillionTokens"] = cache_write_per_million_tokens

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        currency = PricingCurrency(d.pop("currency"))

        input_per_million_tokens = d.pop("inputPerMillionTokens")

        output_per_million_tokens = d.pop("outputPerMillionTokens")

        cache_read_per_million_tokens = d.pop("cacheReadPerMillionTokens", UNSET)

        cache_write_per_million_tokens = d.pop("cacheWritePerMillionTokens", UNSET)

        model_pricing = cls(
            currency=currency,
            input_per_million_tokens=input_per_million_tokens,
            output_per_million_tokens=output_per_million_tokens,
            cache_read_per_million_tokens=cache_read_per_million_tokens,
            cache_write_per_million_tokens=cache_write_per_million_tokens,
        )

        return model_pricing
