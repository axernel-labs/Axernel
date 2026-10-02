"""End-to-end process outcomes with a real Strands loop and temporary sessions."""

import json
from collections.abc import AsyncGenerator, AsyncIterable, Callable
from datetime import UTC, datetime
from io import BytesIO
from pathlib import Path
from typing import Any

import pytest
from strands import Agent, tool
from strands.models.model import Model
from strands.storage import LocalFileStorage
from strands.tools.executors import SequentialToolExecutor
from strands.types.content import Message
from strands.types.streaming import StreamEvent
from strands.types.tools import ToolSpec

from axernel_strands_runner import runner
from axernel_strands_runner.agent_runtime import PreparedAgent
from axernel_strands_runner.redaction import SecretRedactor
from axernel_strands_runner.sessions import PreparedSession
from axernel_strands_runner.transport import EventWriter, run_process

from .fixtures import valid_request


def now() -> datetime:
    return datetime(2026, 9, 25, tzinfo=UTC)


def request(
    root: Path, *, session_id: str | None = None, kind: str = "result"
) -> dict[str, object]:
    wire = valid_request()
    wire["sessionDirectory"] = str(root / "sessions")
    wire["workingDirectory"] = str(root)
    wire["artifacts"] = {"directory": str(root / "artifacts"), "requirements": []}
    configuration = wire["configuration"]
    assert isinstance(configuration, dict)
    wire["configuration"] = {**configuration, "mcpServers": {}, "skills": []}
    wire["input"] = {"data": {"task": "Complete this.", "kind": kind}}
    if session_id is not None:
        wire["sessionId"] = session_id
        wire["input"] = {
            "reply": {
                "toRunId": "run-123",
                "answers": [{"questionId": "detail", "value": "The answer is alpha."}],
            }
        }
    return wire


def records(stream: BytesIO) -> list[dict[str, Any]]:
    return [json.loads(line) for line in stream.getvalue().splitlines()]


class OutcomeModel(Model):
    def __init__(self, kind: str | None, *, repeat_tool: bool = False) -> None:
        self.kind = kind
        self.repeat_tool = repeat_tool
        self.calls = 0
        self.observed_messages: list[list[Message]] = []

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
        self.observed_messages.append(list(messages))
        yield {"messageStart": {"role": "assistant"}}
        if self.kind is None and not self.repeat_tool:
            yield {"contentBlockStart": {"start": {}}}
            yield {"contentBlockDelta": {"delta": {"text": "I stopped early."}}}
            yield {"contentBlockStop": {}}
            yield {"messageStop": {"stopReason": "end_turn"}}
        else:
            name = "echo" if self.repeat_tool else "submission_submit_response"
            arguments = (
                '{"value":"keep going"}' if self.repeat_tool else json.dumps({"kind": self.kind})
            )
            yield {
                "contentBlockStart": {
                    "start": {"toolUse": {"toolUseId": f"call-{self.calls}", "name": name}}
                }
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


def factory(model: OutcomeModel) -> Callable[..., PreparedAgent]:
    def create(_request: Any, _environment: Any, session: PreparedSession) -> PreparedAgent:
        @tool(name="submission_submit_response")
        def submit(kind: str) -> dict[str, object]:
            """Submit an outcome.

            Args:
                kind: Outcome kind.
            """
            return {
                "toolUseId": f"call-{model.calls}",
                "status": "success",
                "content": [
                    {
                        "text": json.dumps(
                            {
                                "accepted": True,
                                "attempt": 1,
                                "maxAttempts": 20,
                                "attemptsRemaining": 19,
                                "errors": [],
                                "guidance": "Accepted",
                            }
                        )
                    }
                ],
            }

        @tool
        def echo(value: str) -> str:
            """Return a value.

            Args:
                value: Value to return.
            """
            return value

        agent = Agent(
            model=model,
            tools=[submit, echo],
            tool_executor=SequentialToolExecutor(),
            agent_id=session.agent_id,
            session_manager=session.manager,
            storage=session.storage,
            callback_handler=None,
        )
        return PreparedAgent(
            agent,
            SecretRedactor(["secret-value"]),
            agent.tool_registry.registry["submission_submit_response"],
            lambda: None,
        )

    return create


def run(
    wire: dict[str, object], model: OutcomeModel, monkeypatch: Any
) -> tuple[int, list[dict[str, Any]]]:
    monkeypatch.setattr(runner, "create_agent", factory(model))
    monkeypatch.setenv("BIFROST_MODEL_KEY", "fake-key")
    monkeypatch.setenv("GH_TOKEN", "secret-value")
    output, audit, diagnostics = BytesIO(), BytesIO(), BytesIO()
    code = run_process(
        BytesIO(json.dumps(wire).encode()),
        output,
        diagnostics,
        audit,
        runner.execute_run,
        now,
    )
    return code, records(output)


@pytest.mark.parametrize(
    ("kind", "status"),
    [
        ("result", "completed"),
        ("needs_input", "needs_input"),
        ("unable_to_complete", "unable_to_complete"),
    ],
)
def test_accepted_submission_maps_to_terminal_outcome(
    tmp_path: Path, monkeypatch: Any, kind: str, status: str
) -> None:
    code, events = run(request(tmp_path, kind=kind), OutcomeModel(kind), monkeypatch)
    assert code == 0
    assert [event["type"] for event in events[:2]] == ["session.ready", "execution.started"]
    assert events[-1]["status"] == status
    assert events[-1]["sessionId"] == events[0]["sessionId"]


def test_missing_submission_and_step_limit_are_failures(tmp_path: Path, monkeypatch: Any) -> None:
    code, events = run(request(tmp_path), OutcomeModel(None), monkeypatch)
    assert code == 1
    assert events[-1]["error"]["code"] == "SUBMISSION_MISSING"

    wire = request(tmp_path)
    wire["limits"] = {"maxSteps": 1}
    code, events = run(wire, OutcomeModel(None, repeat_tool=True), monkeypatch)
    assert code == 1
    assert events[-1]["error"]["code"] == "STEP_LIMIT_REACHED"


def test_needs_input_session_resumes_with_reply(tmp_path: Path, monkeypatch: Any) -> None:
    code, events = run(
        request(tmp_path, kind="needs_input"), OutcomeModel("needs_input"), monkeypatch
    )
    assert code == 0
    session_id = events[-1]["sessionId"]

    model = OutcomeModel("result")
    code, resumed_events = run(request(tmp_path, session_id=session_id), model, monkeypatch)
    assert code == 0
    assert resumed_events[0]["mode"] == "resumed"
    assert resumed_events[-1]["status"] == "completed"
    assert "The answer is alpha." in json.dumps(model.observed_messages)


def test_retry_of_same_run_uses_saved_task_without_adding_it_again(
    tmp_path: Path, monkeypatch: Any
) -> None:
    original = request(tmp_path)
    first_code, first_events = run(original, OutcomeModel(None), monkeypatch)
    assert first_code == 1
    session_id = first_events[-1]["sessionId"]

    retry = {**original, "sessionId": session_id, "resumeInterrupted": True}
    model = OutcomeModel("result")
    code, events = run(retry, model, monkeypatch)

    assert code == 0
    assert events[0]["mode"] == "resumed"
    assert [event["type"] for event in events].count("execution.started") == 1
    assert events[1]["type"] == "execution.started"
    assert events[-1]["status"] == "completed"
    assert json.dumps(model.observed_messages[0]).count("Complete this.") == 1


def test_explicit_resume_without_storage_fails_before_agent_starts(
    tmp_path: Path, monkeypatch: Any
) -> None:
    code, events = run(request(tmp_path, session_id="missing"), OutcomeModel("result"), monkeypatch)
    assert code == 1
    assert [event["type"] for event in events] == ["execution.finished"]
    assert events[-1]["error"]["code"] == "SESSION_NOT_FOUND"


def test_explicit_resume_with_corrupt_native_snapshot_fails(
    tmp_path: Path, monkeypatch: Any
) -> None:
    _, first = run(request(tmp_path), OutcomeModel("result"), monkeypatch)
    session_id = first[-1]["sessionId"]
    snapshot = (
        tmp_path
        / "sessions"
        / session_id
        / "session"
        / session_id
        / "scopes"
        / "agent"
        / "axernel-agent"
        / "snapshots"
        / "snapshot_latest.json"
    )
    snapshot.write_text("{", encoding="utf-8")

    code, events = run(
        request(tmp_path, session_id=session_id), OutcomeModel("result"), monkeypatch
    )

    assert code == 1
    assert events[-1]["error"]["code"] == "SESSION_CORRUPT"


@pytest.mark.parametrize("with_reply", [False, True])
def test_execution_started_acknowledges_saved_input(
    tmp_path: Path, monkeypatch: Any, with_reply: bool
) -> None:
    wire = request(tmp_path)
    expected_input = "Complete this."
    if with_reply:
        _, first = run(wire, OutcomeModel("needs_input"), monkeypatch)
        wire = request(tmp_path, session_id=first[-1]["sessionId"])
        expected_input = "The answer is alpha."

    model = OutcomeModel("result")
    saved_inputs: list[str] = []
    emit_started = EventWriter.execution_started

    def check_saved_input(writer: EventWriter) -> None:
        (snapshot,) = (tmp_path / "sessions").rglob("snapshot_latest.json")
        saved_inputs.append(snapshot.read_text())
        assert expected_input in saved_inputs[-1]
        assert model.calls == 0
        emit_started(writer)

    monkeypatch.setattr(EventWriter, "execution_started", check_saved_input)
    code, events = run(wire, model, monkeypatch)

    assert code == 0
    assert len(saved_inputs) == 1
    assert [event["type"] for event in events].count("execution.started") == 1


def test_snapshot_write_failure_does_not_acknowledge_execution(
    tmp_path: Path, monkeypatch: Any
) -> None:
    async def fail_write(storage: LocalFileStorage, *args: Any, **kwargs: Any) -> None:
        raise OSError("Snapshot storage unavailable")

    monkeypatch.setattr(LocalFileStorage, "write", fail_write)
    model = OutcomeModel("result")
    code, events = run(request(tmp_path), model, monkeypatch)

    assert code == 1
    assert model.calls == 0
    assert [event["type"] for event in events] == ["session.ready", "execution.finished"]
    assert events[-1]["status"] == "failed"
