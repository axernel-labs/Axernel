from enum import StrEnum


class MCPAuthenticationType(StrEnum):
    HEADERS = "headers"
    NONE = "none"
    OAUTH = "oauth"

    def __str__(self) -> str:
        return str(self.value)
