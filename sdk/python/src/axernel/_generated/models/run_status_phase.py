from enum import StrEnum


class RunStatusPhase(StrEnum):
    CANCELLED = "Cancelled"
    COMPLETED = "Completed"
    FAILED = "Failed"
    PENDING = "Pending"
    PREPARING = "Preparing"
    PUBLISHING = "Publishing"
    RUNNING = "Running"

    def __str__(self) -> str:
        return str(self.value)
