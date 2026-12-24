from enum import StrEnum


class ArtifactStatusPhase(StrEnum):
    AVAILABLE = "Available"
    FAILED = "Failed"
    PENDING = "Pending"

    def __str__(self) -> str:
        return str(self.value)
