"""SDK hooks become bounded, redacted records rather than token deltas."""

import json
from datetime import UTC, datetime
from io import BytesIO
from typing import cast

import pytest
from strands import Agent
from strands.hooks import AfterToolCallEvent, BeforeToolCallEvent, MessageAddedEvent
from strands.types.content import Message
from strands.types.tools import ToolResult, ToolUse

from axernel_strands_runner.observer import HookObserver
from axernel_strands_runner.redaction import SecretRedactor
from axernel_strands_runner.transport import AuditWriter, EventWriter, ProcessContext


def now() -> datetime:
    return datetime(2026, 9, 25, tzinfo=UTC)


def records(stream: BytesIO) -> list[dict[str, object]]:
    return [json.loads(line) for line in stream.getvalue().splitlines()]


def observer() -> tuple[HookObserver, BytesIO, BytesIO]:
    output, audit = BytesIO(), BytesIO()
    context = ProcessContext(
        EventWriter(output, "run-123", 1, now), AuditWriter(audit, "run-123", 1, now), None
    )
    return HookObserver(context, SecretRedactor(["top-secret"])), output, audit


def test_completed_assistant_text_and_reasoning_are_separate_redacted_events() -> None:
    observe, output, audit = observer()
    agent = cast(Agent, object())
    user_message: Message = {"role": "user", "content": [{"text": "top-secret"}]}
    assistant_message: Message = {
        "role": "assistant",
        "content": [
            {"text": "Done: top-secret"},
            {"reasoningContent": {"reasoningText": {"text": "Thinking: top-secret"}}},
        ],
    }

    observe.message_added(MessageAddedEvent(agent=agent, message=user_message))
    observe.message_added(MessageAddedEvent(agent=agent, message=assistant_message))

    assert records(output) == [
        {
            "type": "execution.started",
            "protocolVersion": 2,
            "runId": "run-123",
            "runAttempt": 1,
            "sequence": 1,
            "timestamp": "2026-09-25T00:00:00.000Z",
        },
        {
            "type": "assistant.reasoning",
            "text": "Thinking: [REDACTED]",
            "truncated": False,
            "protocolVersion": 2,
            "runId": "run-123",
            "runAttempt": 1,
            "sequence": 2,
            "timestamp": "2026-09-25T00:00:00.000Z",
        },
        {
            "type": "assistant.message",
            "text": "Done: [REDACTED]",
            "truncated": False,
            "protocolVersion": 2,
            "runId": "run-123",
            "runAttempt": 1,
            "sequence": 3,
            "timestamp": "2026-09-25T00:00:00.000Z",
        },
    ]
    assert audit.getvalue() == b""


def test_reasoning_only_message_is_emitted_without_exposing_redacted_content() -> None:
    observe, output, audit = observer()
    agent = cast(Agent, object())
    assistant_message: Message = {
        "role": "assistant",
        "content": [
            {"reasoningContent": {"reasoningText": {"text": "I should check this."}}},
            {"reasoningContent": {"redactedContent": b"private-provider-bytes"}},
            {"reasoningContent": {"reasoningText": {"signature": "private-signature"}}},
        ],
    }

    observe.message_added(MessageAddedEvent(agent=agent, message=assistant_message))

    assert [(record["type"], record["text"]) for record in records(output)] == [
        ("assistant.reasoning", "I should check this.")
    ]
    assert audit.getvalue() == b""


def test_tool_hooks_emit_lifecycle_and_redacted_audit_payloads() -> None:
    observe, output, audit = observer()
    agent = cast(Agent, object())
    tool: ToolUse = {
        "toolUseId": "call-1",
        "name": "shell",
        "input": {"command": "printf top-secret"},
    }
    result: ToolResult = {
        "toolUseId": "call-1",
        "status": "success",
        "content": [{"text": "top-secret received"}],
    }

    observe.before_tool_call(
        BeforeToolCallEvent(agent=agent, selected_tool=None, tool_use=tool, invocation_state={})
    )
    observe.after_tool_call(
        AfterToolCallEvent(
            agent=agent, selected_tool=None, tool_use=tool, invocation_state={}, result=result
        )
    )
    observe.assert_complete()

    assert [(event["type"], event["toolCallId"]) for event in records(output)] == [
        ("tool.started", "call-1"),
        ("tool.completed", "call-1"),
    ]
    assert records(audit)[0]["payload"] == {
        "text": '{"command":"printf [REDACTED]"}',
        "truncated": False,
    }
    assert records(audit)[1]["payload"] == {
        "text": '{"content":[{"text":"[REDACTED] received"}]}',
        "truncated": False,
    }
    assert records(output)[-1]["status"] == "succeeded"


def test_cancelled_tool_is_not_reported_as_executed() -> None:
    observe, output, audit = observer()
    agent = cast(Agent, object())
    tool: ToolUse = {"toolUseId": "call-1", "name": "shell", "input": {"command": "ls"}}
    result: ToolResult = {"toolUseId": "call-1", "status": "error", "content": []}
    observe.before_tool_call(
        BeforeToolCallEvent(
            agent=agent,
            selected_tool=None,
            tool_use=tool,
            invocation_state={},
            cancel_tool="Blocked",
        )
    )
    observe.after_tool_call(
        AfterToolCallEvent(
            agent=agent,
            selected_tool=None,
            tool_use=tool,
            invocation_state={},
            result=result,
            cancel_message="Blocked",
        )
    )
    observe.assert_complete()
    assert output.getvalue() == b""
    assert audit.getvalue() == b""


def test_retry_does_not_complete_or_restart_the_same_tool_call() -> None:
    observe, output, audit = observer()
    agent = cast(Agent, object())
    tool: ToolUse = {"toolUseId": "call-1", "name": "shell", "input": {"command": "ls"}}
    failed: ToolResult = {"toolUseId": "call-1", "status": "error", "content": []}
    succeeded: ToolResult = {"toolUseId": "call-1", "status": "success", "content": []}
    before = BeforeToolCallEvent(
        agent=agent, selected_tool=None, tool_use=tool, invocation_state={}
    )
    observe.before_tool_call(before)
    observe.after_tool_call(
        AfterToolCallEvent(
            agent=agent,
            selected_tool=None,
            tool_use=tool,
            invocation_state={},
            result=failed,
            retry=True,
        )
    )
    observe.before_tool_call(before)
    observe.after_tool_call(
        AfterToolCallEvent(
            agent=agent, selected_tool=None, tool_use=tool, invocation_state={}, result=succeeded
        )
    )
    observe.assert_complete()
    assert [event["type"] for event in records(output)] == ["tool.started", "tool.completed"]
    assert [event["type"] for event in records(audit)] == ["tool.input", "tool.output"]


def test_missing_tool_completion_fails_before_reporting_execution_done() -> None:
    observe, _, _ = observer()
    agent = cast(Agent, object())
    tool: ToolUse = {"toolUseId": "call-1", "name": "shell", "input": {"command": "ls"}}
    observe.before_tool_call(
        BeforeToolCallEvent(agent=agent, selected_tool=None, tool_use=tool, invocation_state={})
    )
    with pytest.raises(ValueError, match="tool completion"):
        observe.assert_complete()


def test_duplicate_tool_start_without_retry_is_rejected() -> None:
    observe, _, _ = observer()
    agent = cast(Agent, object())
    tool: ToolUse = {"toolUseId": "call-1", "name": "shell", "input": {"command": "ls"}}
    event = BeforeToolCallEvent(agent=agent, selected_tool=None, tool_use=tool, invocation_state={})
    observe.before_tool_call(event)
    with pytest.raises(ValueError, match="more than once"):
        observe.before_tool_call(event)
