"""The real Strands agent invokes the hook observer without a live gateway."""

import json
from collections.abc import AsyncGenerator, AsyncIterable
from datetime import UTC, datetime
from io import BytesIO
from pathlib import Path
from typing import Any, cast

import pytest
from strands import Agent, tool
from strands.injection.types import InjectionContext
from strands.models.model import Model
from strands.types.content import Message
from strands.types.streaming import StreamEvent
from strands.types.tools import ToolSpec
from strands.vended_plugins.context_injector import ContextInjector

from axernel_strands_runner import agent_runtime
from axernel_strands_runner.agent_runtime import create_agent, invoke_agent
from axernel_strands_runner.observer import HookObserver
from axernel_strands_runner.protocol import RunRequest
from axernel_strands_runner.redaction import SecretRedactor
from axernel_strands_runner.sessions import prepare_session
from axernel_strands_runner.step_budget import step_budget_notice
from axernel_strands_runner.submission import ConnectedSubmission
from axernel_strands_runner.transport import AuditWriter, EventWriter, ProcessContext

from .fixtures import valid_configuration, valid_request


class ScriptedModel(Model):
    """One deterministic model response; the SDK still runs its real loop and hooks."""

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
        yield {"messageStart": {"role": "assistant"}}
        yield {"contentBlockStart": {"start": {}}}
        yield {"contentBlockDelta": {"delta": {"text": "Done."}}}
        yield {"contentBlockStop": {}}
        yield {"messageStop": {"stopReason": "end_turn"}}
        yield {
            "metadata": {
                "usage": {"inputTokens": 1, "outputTokens": 1, "totalTokens": 2},
                "metrics": {"latencyMs": 1},
            }
        }


class ScriptedToolModel(ScriptedModel):
    def __init__(self) -> None:
        self.calls = 0

    async def stream(
        self,
        messages: list[Message],
        tool_specs: list[ToolSpec] | None = None,
        system_prompt: str | None = None,
        **kwargs: Any,
    ) -> AsyncIterable[StreamEvent]:
        self.calls += 1
        yield {"messageStart": {"role": "assistant"}}
        if self.calls == 1:
            yield {
                "contentBlockStart": {"start": {"toolUse": {"toolUseId": "call-1", "name": "echo"}}}
            }
            yield {"contentBlockDelta": {"delta": {"toolUse": {"input": '{"value":"hello"}'}}}}
            yield {"contentBlockStop": {}}
            yield {"messageStop": {"stopReason": "tool_use"}}
        else:
            yield {"contentBlockStart": {"start": {}}}
            yield {"contentBlockDelta": {"delta": {"text": "Done."}}}
            yield {"contentBlockStop": {}}
            yield {"messageStop": {"stopReason": "end_turn"}}
        yield {
            "metadata": {
                "usage": {"inputTokens": 1, "outputTokens": 1, "totalTokens": 2},
                "metrics": {"latencyMs": 1},
            }
        }


@tool
def echo(value: str) -> str:
    """Return the supplied value.

    Args:
        value: Text to return.
    """
    return value


def now() -> datetime:
    return datetime(2026, 9, 25, tzinfo=UTC)


def test_real_agent_hooks_emit_one_completed_message() -> None:
    output, audit = BytesIO(), BytesIO()
    context = ProcessContext(
        EventWriter(output, "run-123", 1, now), AuditWriter(audit, "run-123", 1, now), None
    )
    observer = HookObserver(context, SecretRedactor([]))
    agent = Agent(model=ScriptedModel(), tools=[], callback_handler=None)

    result = invoke_agent(agent, "Say done", max_steps=2, observer=observer)

    assert result.stop_reason == "end_turn"
    assert b'"type":"assistant.message"' in output.getvalue()
    assert b'"text":"Done."' in output.getvalue()
    assert audit.getvalue() == b""


def test_real_agent_hooks_emit_tool_start_completion_and_audit() -> None:
    output, audit = BytesIO(), BytesIO()
    context = ProcessContext(
        EventWriter(output, "run-123", 1, now), AuditWriter(audit, "run-123", 1, now), None
    )
    observer = HookObserver(context, SecretRedactor([]))
    agent = Agent(model=ScriptedToolModel(), tools=[echo], callback_handler=None)

    result = invoke_agent(agent, "Use echo", max_steps=3, observer=observer)

    assert result.stop_reason == "end_turn"
    events = [json.loads(line) for line in output.getvalue().splitlines()]
    audits = [json.loads(line) for line in audit.getvalue().splitlines()]
    assert [event["type"] for event in events] == [
        "execution.started",
        "tool.started",
        "tool.completed",
        "assistant.message",
    ]
    assert events[2]["status"] == "succeeded"
    assert [event["type"] for event in audits] == ["tool.input", "tool.output"]
    assert audits[0]["payload"]["text"] == '{"value":"hello"}'
    assert audits[1]["payload"]["text"] == '{"content":[{"text":"hello"}]}'


def test_request_turn_limit_reaches_the_sdk() -> None:
    output, audit = BytesIO(), BytesIO()
    context = ProcessContext(
        EventWriter(output, "run-123", 1, now), AuditWriter(audit, "run-123", 1, now), None
    )
    observer = HookObserver(context, SecretRedactor([]))
    agent = Agent(model=ScriptedToolModel(), tools=[echo], callback_handler=None)

    result = invoke_agent(agent, "Use echo", max_steps=1, observer=observer)

    assert result.stop_reason == "limit_turns"


def test_step_budget_notice_is_limited_to_the_last_three_turns() -> None:
    notice = step_budget_notice(5)
    unused_context = cast(InjectionContext, object())

    assert notice(unused_context) is None
    assert notice(unused_context) is None
    assert "Only 3 turns remain" in (notice(unused_context) or "")
    assert "Only 2 turns remain" in (notice(unused_context) or "")
    assert "Only 1 turn remains" in (notice(unused_context) or "")


def test_step_budget_notice_reaches_model_ephemerally() -> None:
    class ObservingModel(ScriptedToolModel):
        def __init__(self) -> None:
            super().__init__()
            self.inputs: list[str] = []

        async def stream(
            self,
            messages: list[Message],
            tool_specs: list[ToolSpec] | None = None,
            system_prompt: str | None = None,
            **kwargs: Any,
        ) -> AsyncIterable[StreamEvent]:
            self.inputs.append(json.dumps(messages))
            async for event in super().stream(messages, tool_specs, system_prompt, **kwargs):
                yield event

    model = ObservingModel()
    agent = Agent(
        model=model,
        tools=[echo],
        plugins=[ContextInjector(step_budget_notice(4), trigger="everyTurn")],
        callback_handler=None,
    )
    agent("Use echo", limits={"turns": 4})

    assert "Only 3 turns remain" not in model.inputs[0]
    assert "Only 3 turns remain" in model.inputs[1]
    assert "Only 3 turns remain" not in json.dumps(agent.messages)


@pytest.mark.parametrize(
    ("configuration", "expected_tools"),
    [
        ({}, {"shell", "read", "write", "edit", "todo_write"}),
        ({"builtinTools": []}, set()),
        ({"builtinTools": ["read"]}, {"read"}),
        ({"builtinTools": ["read", "edit"]}, {"read", "edit"}),
        ({"builtinTools": ["shell"]}, {"shell"}),
        ({"builtinTools": ["update_tasks"]}, {"todo_write"}),
    ],
)
def test_harness_registers_configured_builtin_tools(
    monkeypatch: Any,
    tmp_path: Path,
    configuration: dict[str, object],
    expected_tools: set[str],
) -> None:
    @tool(name="submission_submit_response")
    def submit(kind: str) -> str:
        """Submit an outcome.

        Args:
            kind: Outcome kind.
        """
        return kind

    closed = []
    monkeypatch.setattr(
        agent_runtime,
        "connect_submission_tool",
        lambda request: ConnectedSubmission(submit, lambda: closed.append(True)),
    )
    wire = valid_request()
    wire["configuration"] = {
        **valid_configuration(),
        "mcpServers": {},
        "skills": [],
        **configuration,
    }
    wire["sessionDirectory"] = str(tmp_path / "sessions")
    request = RunRequest.model_validate(wire)
    session = prepare_session(request)
    environment = {"BIFROST_MODEL_KEY": "fake", "GH_TOKEN": "tool-secret"}
    prepared = create_agent(request, environment, session)
    agent = prepared.agent

    names = {spec["name"] for spec in agent.tool_registry.get_all_tool_specs()}
    internal_tools = {
        "submission_submit_response",
        "retrieve_context",
        "retrieve_offloaded_content",
    }

    assert names == expected_tools | internal_tools

    assert agent.system_prompt is not None
    assert "Complete the task and submit the result." in agent.system_prompt
    assert "judge completion against the entire requested deliverable" in agent.system_prompt
    assert environment == {"GH_TOKEN": "tool-secret"}
    assert prepared.redactor.text("fake") == "[REDACTED]"
    assert agent.tool_registry.registry["submission_submit_response"] is prepared.submission_tool
    assert agent.storage is session.storage
    prepared.close()
    assert closed == [True]
