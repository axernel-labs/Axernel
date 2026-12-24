from enum import StrEnum


class ModelProviderOwner(StrEnum):
    MODEL_PROVIDER_OWNER_ORGANISATION = "organisation"
    MODEL_PROVIDER_OWNER_PLATFORM = "platform"

    def __str__(self) -> str:
        return str(self.value)
