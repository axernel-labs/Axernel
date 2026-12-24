from enum import StrEnum


class SessionState(StrEnum):
    SESSION_STATE_CLOSED = "closed"
    SESSION_STATE_IDLE = "idle"
    SESSION_STATE_REQUIRES_ACTION = "requires_action"
    SESSION_STATE_RUNNING = "running"

    def __str__(self) -> str:
        return str(self.value)
