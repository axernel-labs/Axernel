from enum import StrEnum


class SupervisorOpenapiRunEventStatus(StrEnum):
    CANCELLED = "cancelled"
    COMPLETED = "completed"
    FAILED = "failed"
    NEEDS_INPUT = "needs_input"
    SUCCEEDED = "succeeded"
    UNABLE_TO_COMPLETE = "unable_to_complete"

    def __str__(self) -> str:
        return str(self.value)
