"""Connect the run-scoped submission MCP and interpret its in-turn feedback."""

import asyncio
from collections.abc import Callable
from dataclasses import dataclass
from typing import Literal, Self, cast

from pydantic import BaseModel, ConfigDict, Field, ValidationError, model_validator
from strands import Agent
from strands.hooks import AfterToolCallEvent, AfterToolsEvent, BeforeToolCallEvent
from strands.tools.mcp import MCPClient, MCPServerConfig
from strands.types.tools import AgentTool

from .protocol import RunRequest

MAX_SUBMISSION_ATTEMPTS = 20
SUBMISSION_TOOL_NAME = "submission_submit_response"
type Outcome = Literal["result", "needs_input", "unable_to_complete"]


class SubmissionInitializationError(Exception):
    """The required Go submission MCP could not be connected or verified."""


class SubmissionFeedback(BaseModel):
    model_config = ConfigDict(strict=True, extra="ignore", frozen=True)

    accepted: bool
    attempt: int = Field(ge=1, le=MAX_SUBMISSION_ATTEMPTS)
    maxAttempts: Literal[20]
    attemptsRemaining: int = Field(ge=0, le=MAX_SUBMISSION_ATTEMPTS - 1)
    errors: list[str] = Field(default_factory=list)
    guidance: str

    @model_validator(mode="after")
    def consistent(self) -> Self:
        if self.attemptsRemaining != MAX_SUBMISSION_ATTEMPTS - self.attempt:
            raise ValueError("Submission attempt accounting is inconsistent")
        if self.accepted and self.errors:
            raise ValueError("Accepted submission feedback contains errors")
        return self


def parse_feedback(text: str, tool_status: Literal["success", "error"]) -> SubmissionFeedback:
    try:
        feedback = SubmissionFeedback.model_validate_json(text)
    except ValidationError as error:
        raise ValueError("Submission feedback is invalid") from error
    if feedback.accepted != (tool_status == "success"):
        raise ValueError("Submission feedback status disagrees with MCP tool status")
    return feedback


class Missing:
    status: Literal["missing"] = "missing"


@dataclass(frozen=True)
class Rejected:
    attempt: int
    attempts_remaining: int
    status: Literal["rejected"] = "rejected"


@dataclass(frozen=True)
class Accepted:
    outcome: Outcome
    attempt: int
    status: Literal["accepted"] = "accepted"


class Unavailable:
    status: Literal["unavailable"] = "unavailable"


type SubmissionResult = Missing | Rejected | Accepted | Unavailable


def build_submission_server(request: RunRequest) -> dict[str, MCPServerConfig]:
    return {
        "submission": {
            "command": request.submission.runtime_executable,
            "args": ["submit", request.submission.supervisor_url, request.run_id],
            "env": {},
            "transport": "stdio",
            "continue_on_error": False,
            "prefix": "submission",
        }
    }


@dataclass(frozen=True)
class ConnectedSubmission:
    tool: AgentTool
    close: Callable[[], None]


def connect_submission_tool(request: RunRequest) -> ConnectedSubmission:
    try:
        clients = MCPClient.load_servers(build_submission_server(request))
    except Exception as error:
        raise SubmissionInitializationError("Submission MCP could not initialize") from error
    if len(clients) != 1:
        raise SubmissionInitializationError("Submission MCP did not initialize exactly one client")
    client = clients[0]
    try:
        tools = asyncio.run(client.load_tools())
        if len(tools) != 1 or tools[0].tool_name != SUBMISSION_TOOL_NAME:
            raise ValueError("Submission MCP did not expose exactly one trusted submission tool")
        return ConnectedSubmission(tools[0], lambda: client.stop(None, None, None))
    except Exception as error:
        client.stop(None, None, None)
        raise SubmissionInitializationError(
            "Submission MCP could not connect or expose its tool"
        ) from error


def _feedback_text(event: AfterToolCallEvent) -> str:
    content = event.result["content"]
    if len(content) != 1 or "text" not in content[0]:
        raise ValueError("Submission feedback must contain one text block")
    return content[0]["text"]


def _outcome(event: AfterToolCallEvent) -> Outcome:
    kind = event.tool_use["input"].get("kind")
    if kind not in ("result", "needs_input", "unable_to_complete"):
        raise ValueError("Accepted submission has an invalid outcome")
    return cast(Outcome, kind)


class SubmissionMonitor:
    """Track only the trusted tool object; rejected feedback remains visible to the agent."""

    def __init__(self, trusted_tool: AgentTool) -> None:
        self._trusted_tool = trusted_tool
        self._state: SubmissionResult = Missing()

    def result(self) -> SubmissionResult:
        return self._state

    def install(self, agent: Agent) -> None:
        agent.add_hook(self.before_tool_call)
        agent.add_hook(self.after_tool_call)
        agent.add_hook(self.after_tools)

    def _final(self) -> bool:
        return isinstance(self._state, Accepted | Unavailable) or (
            isinstance(self._state, Rejected) and self._state.attempts_remaining == 0
        )

    def before_tool_call(self, event: BeforeToolCallEvent) -> None:
        if self._final():
            event.cancel_tool = "Submission is final; no more tools may run."

    def after_tool_call(self, event: AfterToolCallEvent) -> None:
        if event.selected_tool is not self._trusted_tool or self._final() or event.retry:
            return
        try:
            feedback = parse_feedback(_feedback_text(event), event.result["status"])
            if feedback.accepted:
                self._state = Accepted(_outcome(event), feedback.attempt)
            else:
                self._state = Rejected(feedback.attempt, feedback.attemptsRemaining)
        except ValueError:
            self._state = Unavailable()

    def after_tools(self, event: AfterToolsEvent) -> None:
        if self._final():
            # A bare True makes Strands append a synthetic assistant sentence.
            event.end_turn = [{"text": ""}]
