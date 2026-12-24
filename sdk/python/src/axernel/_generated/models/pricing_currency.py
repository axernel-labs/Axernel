from enum import StrEnum


class PricingCurrency(StrEnum):
    PRICING_CURRENCY_USD = "USD"

    def __str__(self) -> str:
        return str(self.value)
