from enum import StrEnum


class RunEventMode(StrEnum):
    FRESH = "fresh"
    RESUMED = "resumed"

    def __str__(self) -> str:
        return str(self.value)
