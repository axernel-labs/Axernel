from enum import StrEnum


class EnvironmentOwner(StrEnum):
    ENVIRONMENT_OWNER_PLATFORM = "platform"
    ENVIRONMENT_OWNER_PROJECT = "project"

    def __str__(self) -> str:
        return str(self.value)
