from enum import StrEnum


class AuditRecordType(StrEnum):
    TOOL_INPUT = "tool.input"
    TOOL_OUTPUT = "tool.output"

    def __str__(self) -> str:
        return str(self.value)
