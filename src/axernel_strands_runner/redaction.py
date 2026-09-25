"""Exact-value replacement for credentials known to the runner."""

from collections.abc import Iterable

from pydantic import JsonValue


class SecretRedactor:
    def __init__(self, values: Iterable[str]) -> None:
        self._values = tuple(sorted({value for value in values if value}, key=len, reverse=True))

    def text(self, value: str) -> str:
        for secret in self._values:
            value = value.replace(secret, "[REDACTED]")
        return value

    def json(self, value: JsonValue) -> JsonValue:
        if isinstance(value, str):
            return self.text(value)
        if isinstance(value, list):
            return [self.json(item) for item in value]
        if isinstance(value, dict):
            return {self.text(key): self.json(item) for key, item in value.items()}
        return value
