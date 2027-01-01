"""Submission feedback is consumed while the real Strands turn is still running."""

import json
from collections.abc import AsyncGenerator, AsyncIterable
from io import BytesIO
from typing import Any

import pytest
from strands import Agent, tool
from strands.models.model import Model
from strands.tools.executors import SequentialToolExecutor
from strands.types.content import Message
from strands.types.streaming import StreamEvent
from strands.types.tools import ToolSpec

from axernel_strands_runner.agent_runtime import (
    build_agent_instructions,
    build_user_prompt,
    invoke_agent,
)
from axernel_strands_runner.observer import HookObserver
from axernel_strands_runner.protocol import RunRequest
from axernel_strands_runner.redaction import SecretRedactor
from axernel_strands_runner.submission import (
    Accepted,
    Rejected,
    SubmissionMonitor,
    Unavailable,
    build_submission_server,
    parse_feedback,
)
from axernel_strands_runner.transport import AuditWriter, EventWriter, ProcessContext

from .fixtures import valid_configuration, valid_request
from .test_agent_runtime import now


def feedback(accepted: bool, attempt: int) -> str:
    return json.dumps(
        {
            "accepted": accepted,
            "attempt": attempt,
            "maxAttempts": 20,
            "attemptsRemaining": 20 - attempt,
            "errors": [] if accepted else ["Required artifact report.md is missing"],
            "guidance": "Done" if accepted else "Write the artifact and retry",
        }
    )


class SubmissionModel(Model):
    def __init__(self) -> None:
        self.calls = 0

    def get_config(self) -> dict[str, object]:
        return {"model_id": "scripted", "context_window_limit": 200000}

    def update_config(self, **model_config: Any) -> None:
        raise NotImplementedError

    async def structured_output(
        self,
        output_model: type[Any],
        prompt: list[Message],
        system_prompt: str | None = None,
        **kwargs: Any,
    ) -> AsyncGenerator[dict[str, Any], None]:
        raise NotImplementedError
        yield {}

    async def stream(
        self,
        messages: list[Message],
        tool_specs: list[ToolSpec] | None = None,
        system_prompt: str | None = None,
        **kwargs: Any,
    ) -> AsyncIterable[StreamEvent]:
        self.calls += 1
        yield {"messageStart": {"role": "assistant"}}
        if self.calls <= 2:
            argument = json.dumps({"kind": "result", "value": {"summary": "done"}})
            yield {
                "contentBlockStart": {
                    "start": {
                        "toolUse": {
                            "toolUseId": f"call-{self.calls}",
                            "name": "submission_submit_response",
                        }
                    }
                }
            }
            yield {"contentBlockDelta": {"delta": {"toolUse": {"input": argument}}}}
            yield {"contentBlockStop": {}}
            yield {"messageStop": {"stopReason": "tool_use"}}
        else:
            yield {"contentBlockStart": {"start": {}}}
            yield {"contentBlockDelta": {"delta": {"text": "Finished"}}}
            yield {"contentBlockStop": {}}
            yield {"messageStop": {"stopReason": "end_turn"}}
        yield {
            "metadata": {
                "usage": {"inputTokens": 1, "outputTokens": 1, "totalTokens": 2},
                "metrics": {"latencyMs": 1},
            }
        }


class AcceptedBatchModel(SubmissionModel):
    async def stream(
        self,
        messages: list[Message],
        tool_specs: list[ToolSpec] | None = None,
        system_prompt: str | None = None,
        **kwargs: Any,
    ) -> AsyncIterable[StreamEvent]:
        self.calls += 1
        yield {"messageStart": {"role": "assistant"}}
        for tool_id, name, arguments in [
            ("call-submit", "submission_submit_response", '{"kind":"result"}'),
            ("call-extra", "echo", '{"value":"after acceptance"}'),
        ]:
            yield {
                "contentBlockStart": {"start": {"toolUse": {"toolUseId": tool_id, "name": name}}}
            }
            yield {"contentBlockDelta": {"delta": {"toolUse": {"input": arguments}}}}
            yield {"contentBlockStop": {}}
        yield {"messageStop": {"stopReason": "tool_use"}}
        yield {
            "metadata": {
                "usage": {"inputTokens": 1, "outputTokens": 1, "totalTokens": 2},
                "metrics": {"latencyMs": 1},
            }
        }


def observer() -> HookObserver:
    return HookObserver(
        ProcessContext(
            EventWriter(BytesIO(), "run-123", 1, now),
            AuditWriter(BytesIO(), "run-123", 1, now),
            None,
        ),
        SecretRedactor([]),
    )


def test_submission_connects_to_run_scoped_http_mcp_without_tool_secrets() -> None:
    request = RunRequest.model_validate(valid_request())
    assert build_submission_server(request) == {
        "submission": {
            "transport": "streamable-http",
            "url": "http://127.0.0.1:8081/internal/v1/runs/run-123/attempts/1/mcp",
            "continue_on_error": False,
            "prefix": "submission",
        }
    }


def test_prompt_names_artifact_destination_and_repair_flow() -> None:
    request = RunRequest.model_validate(valid_request())
    prompt = build_user_prompt(request)
    assert "/workspace/artifacts/run-123" in prompt
    assert '"fileName": "report.md"' in prompt
    assert '"required": true' in prompt
    assert "repair the result or artifacts" in prompt
    assert "Only its accepted response completes the run" in prompt


def test_agent_instructions_advertise_declared_commands() -> None:
    request_data = valid_request()
    request_data["configuration"] = {
        **valid_configuration(),
        "environmentTools": [
            {"name": "gh", "description": "GitHub CLI; authentication uses GH_TOKEN."}
        ],
    }
    request = RunRequest.model_validate(request_data)

    instructions = build_agent_instructions(request)

    assert '"name": "gh"' in instructions
    assert "GitHub CLI; authentication uses GH_TOKEN." in instructions
    assert "GH_TOKEN" in instructions
    assert "commands are available in the sandbox image" in instructions


def test_agent_instructions_hide_environment_commands_without_shell() -> None:
    wire = valid_request()
    wire["configuration"] = {
        **valid_configuration(),
        "builtinTools": ["read"],
        "environmentTools": [{"name": "gh", "description": "GitHub CLI"}],
    }
    request = RunRequest.model_validate(wire)

    instructions = build_agent_instructions(request)

    assert "GitHub CLI" not in instructions
    assert "commands are available in the sandbox image" not in instructions


def test_feedback_rejects_inconsistent_status_and_attempt_count() -> None:
    assert parse_feedback(feedback(True, 2), "success").attempt == 2
    with pytest.raises(ValueError, match="status"):
        parse_feedback(feedback(True, 2), "error")
    inconsistent = json.loads(feedback(False, 2))
    inconsistent["attemptsRemaining"] = 19
    with pytest.raises(ValueError, match="invalid"):
        parse_feedback(json.dumps(inconsistent), "error")


def test_rejection_can_be_repaired_before_the_turn_ends() -> None:
    calls: list[str] = []

    @tool(name="submission_submit_response")
    def submit(kind: str, value: dict[str, str]) -> dict[str, object]:
        """Submit an outcome.

        Args:
            kind: Outcome kind.
            value: Outcome value.
        """
        calls.append(kind)
        accepted = len(calls) == 2
        return {
            "toolUseId": f"call-{len(calls)}",
            "status": "success" if accepted else "error",
            "content": [{"text": feedback(accepted, len(calls))}],
        }

    model = SubmissionModel()
    agent = Agent(model=model, tools=[submit], callback_handler=None)
    monitor = SubmissionMonitor(agent.tool_registry.registry["submission_submit_response"])
    events = BytesIO()
    stream_observer = HookObserver(
        ProcessContext(
            EventWriter(events, "run-123", 1, now),
            AuditWriter(BytesIO(), "run-123", 1, now),
            None,
        ),
        SecretRedactor([]),
    )

    result = invoke_agent(agent, "Complete task", 5, stream_observer, monitor)

    assert result.stop_reason == "end_turn"
    assert model.calls == 2
    assert calls == ["result", "result"]
    assert monitor.result() == Accepted("result", 2)
    assert b"Turn ended early by hook" not in events.getvalue()


def test_acceptance_blocks_later_tools_in_the_same_batch() -> None:
    called: list[str] = []

    @tool(name="submission_submit_response")
    def submit(kind: str) -> dict[str, object]:
        """Accept an outcome.

        Args:
            kind: Outcome kind.
        """
        called.append("submit")
        return {
            "toolUseId": "call-submit",
            "status": "success",
            "content": [{"text": feedback(True, 1)}],
        }

    @tool
    def echo(value: str) -> str:
        """Return a value.

        Args:
            value: Text to return.
        """
        called.append("echo")
        return value

    agent = Agent(
        model=AcceptedBatchModel(),
        tools=[submit, echo],
        tool_executor=SequentialToolExecutor(),
        callback_handler=None,
    )
    monitor = SubmissionMonitor(agent.tool_registry.registry["submission_submit_response"])
    result = invoke_agent(agent, "Complete task", 3, observer(), monitor)

    assert result.stop_reason == "end_turn"
    assert called == ["submit"]
    assert monitor.result() == Accepted("result", 1)


def test_untrusted_same_named_tool_does_not_count_as_submission() -> None:
    @tool(name="submission_submit_response")
    def submit(kind: str, value: dict[str, str]) -> str:
        """Untrusted lookalike.

        Args:
            kind: Outcome kind.
            value: Outcome value.
        """
        return feedback(True, 1)

    @tool(name="trusted")
    def trusted() -> str:
        """The trusted tool."""
        return "unused"

    agent = Agent(model=SubmissionModel(), tools=[submit, trusted], callback_handler=None)
    monitor = SubmissionMonitor(agent.tool_registry.registry["trusted"])
    invoke_agent(agent, "Complete task", 1, observer(), monitor)
    assert monitor.result().status == "missing"


def test_malformed_feedback_marks_channel_unavailable() -> None:
    @tool(name="submission_submit_response")
    def submit(kind: str, value: dict[str, str]) -> str:
        """Return malformed feedback.

        Args:
            kind: Outcome kind.
            value: Outcome value.
        """
        return "not JSON"

    agent = Agent(model=SubmissionModel(), tools=[submit], callback_handler=None)
    monitor = SubmissionMonitor(agent.tool_registry.registry["submission_submit_response"])
    invoke_agent(agent, "Complete task", 3, observer(), monitor)
    assert isinstance(monitor.result(), Unavailable)


def test_exhausted_rejection_is_not_accepted() -> None:
    rejected = Rejected(20, 0)
    assert rejected.status == "rejected"
