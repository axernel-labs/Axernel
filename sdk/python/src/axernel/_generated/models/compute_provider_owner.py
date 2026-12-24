from enum import StrEnum


class ComputeProviderOwner(StrEnum):
    COMPUTE_PROVIDER_OWNER_ORGANISATION = "organisation"
    COMPUTE_PROVIDER_OWNER_PLATFORM = "platform"

    def __str__(self) -> str:
        return str(self.value)
