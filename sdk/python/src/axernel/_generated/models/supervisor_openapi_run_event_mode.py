from enum import StrEnum


class SupervisorOpenapiRunEventMode(StrEnum):
    FRESH = "fresh"
    RESUMED = "resumed"

    def __str__(self) -> str:
        return str(self.value)
