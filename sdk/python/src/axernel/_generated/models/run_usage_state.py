from enum import StrEnum


class RunUsageState(StrEnum):
    RUN_USAGE_STATE_PENDING = "pending"
    RUN_USAGE_STATE_RECORDED = "recorded"
    RUN_USAGE_STATE_UNAVAILABLE = "unavailable"

    def __str__(self) -> str:
        return str(self.value)
