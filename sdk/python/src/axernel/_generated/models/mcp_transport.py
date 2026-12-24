from enum import StrEnum


class MCPTransport(StrEnum):
    STREAMABLE_HTTP = "streamable-http"

    def __str__(self) -> str:
        return str(self.value)
