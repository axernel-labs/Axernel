from enum import StrEnum


class ComputeProviderType(StrEnum):
    DOCKER = "docker"
    MODAL = "modal"
    OPENSANDBOX = "opensandbox"

    def __str__(self) -> str:
        return str(self.value)
