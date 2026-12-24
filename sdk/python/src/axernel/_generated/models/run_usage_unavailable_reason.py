from enum import StrEnum


class RunUsageUnavailableReason(StrEnum):
    RUN_USAGE_UNAVAILABLE_REASON_DIRECT_MODEL_ACCESS = "direct_model_access"

    def __str__(self) -> str:
        return str(self.value)
