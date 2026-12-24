from enum import StrEnum


class ModelAPIFormat(StrEnum):
    ANTHROPIC_MESSAGES = "anthropic-messages"
    OPENAI_CHAT_COMPLETIONS = "openai-chat-completions"

    def __str__(self) -> str:
        return str(self.value)
