from enum import StrEnum


class ProjectRole(StrEnum):
    PROJECT_ROLE_ADMIN = "admin"
    PROJECT_ROLE_AGENT_RUNNER = "agent_runner"
    PROJECT_ROLE_EDITOR = "editor"
    PROJECT_ROLE_VIEWER = "viewer"

    def __str__(self) -> str:
        return str(self.value)
