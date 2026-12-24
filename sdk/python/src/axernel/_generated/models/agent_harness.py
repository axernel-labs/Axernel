from enum import StrEnum


class AgentHarness(StrEnum):
    PI = "pi"
    STRANDS = "strands"

    def __str__(self) -> str:
        return str(self.value)
