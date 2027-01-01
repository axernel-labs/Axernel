from enum import StrEnum


class AgentBuiltinToolsItem(StrEnum):
    EDIT = "edit"
    READ = "read"
    SHELL = "shell"
    UPDATE_TASKS = "update_tasks"
    WRITE = "write"

    def __str__(self) -> str:
        return str(self.value)
