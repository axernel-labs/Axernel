from enum import StrEnum


class SupervisorOpenapiRunEventType(StrEnum):
    ASSISTANT_MESSAGE = "assistant.message"
    ASSISTANT_REASONING = "assistant.reasoning"
    EXECUTION_FINISHED = "execution.finished"
    EXECUTION_STARTED = "execution.started"
    SESSION_READY = "session.ready"
    TOOL_COMPLETED = "tool.completed"
    TOOL_STARTED = "tool.started"

    def __str__(self) -> str:
        return str(self.value)
