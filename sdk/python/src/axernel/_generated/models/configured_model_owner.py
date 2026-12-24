from enum import StrEnum


class ConfiguredModelOwner(StrEnum):
    CONFIGURED_MODEL_OWNER_ORGANISATION = "organisation"
    CONFIGURED_MODEL_OWNER_PLATFORM = "platform"

    def __str__(self) -> str:
        return str(self.value)
