from enum import StrEnum


class SessionRequiredActionType(StrEnum):
    SESSION_REQUIRED_ACTION_TYPE_INPUT_REQUEST = "input_request"

    def __str__(self) -> str:
        return str(self.value)
