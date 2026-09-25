"""Process streams have independent ordering and one final outcome."""

import json
from collections.abc import Buffer
from datetime import UTC, datetime
from io import BytesIO

import pytest

from axernel_strands_runner.protocol import RunRequest
from axernel_strands_runner.transport import (
    AuditOutputError,
    AuditWriter,
    EventWriter,
    ProcessContext,
    RunOutcome,
    run_process,
)

from .fixtures import valid_request


def now() -> datetime:
    return datetime(2026, 9, 25, tzinfo=UTC)


def records(stream: BytesIO) -> list[dict[str, object]]:
    return [json.loads(line) for line in stream.getvalue().splitlines()]


def test_event_writer_numbers_records_and_finishes_once() -> None:
    output = BytesIO()
    writer = EventWriter(output, "run-123", now)
    writer.emit({"type": "session.ready", "sessionId": "session-1", "mode": "fresh"})
    writer.emit({"type": "execution.started"})
    writer.finish({"status": "needs_input", "sessionId": "session-1"})

    events = records(output)
    assert [event["sequence"] for event in events] == [1, 2, 3]
    assert [event["type"] for event in events] == [
        "session.ready",
        "execution.started",
        "execution.finished",
    ]
    assert all(event["runId"] == "run-123" for event in events)
    assert events[-1]["status"] == "needs_input"
    with pytest.raises(RuntimeError, match="finished"):
        writer.finish({"status": "completed", "sessionId": "session-1"})


def test_audit_writer_has_its_own_sequence_and_can_be_sealed() -> None:
    output = BytesIO()
    writer = AuditWriter(output, "run-123", now)
    writer.emit(
        {
            "type": "tool.input",
            "toolCallId": "call-1",
            "toolName": "shell",
            "payload": {"text": "ls", "truncated": False},
        }
    )
    writer.emit(
        {
            "type": "tool.output",
            "toolCallId": "call-1",
            "toolName": "shell",
            "status": "succeeded",
            "payload": {"text": "file.txt", "truncated": False},
        }
    )
    writer.seal()
    assert [event["sequence"] for event in records(output)] == [1, 2]
    with pytest.raises(AuditOutputError, match="sealed"):
        writer.emit(
            {
                "type": "tool.input",
                "toolCallId": "call-2",
                "toolName": "shell",
                "payload": {"text": "pwd", "truncated": False},
            }
        )


def test_process_routes_output_and_audit_to_separate_streams() -> None:
    output, audit, diagnostics = BytesIO(), BytesIO(), BytesIO()

    def execute(request: RunRequest, context: ProcessContext) -> RunOutcome:
        assert request.run_id == "run-123"
        context.emit({"type": "session.ready", "sessionId": "session-1", "mode": "fresh"})
        context.audit(
            {
                "type": "tool.input",
                "toolCallId": "call-1",
                "toolName": "shell",
                "payload": {"text": "ls", "truncated": False},
            }
        )
        return {"status": "completed", "sessionId": "session-1"}

    code = run_process(
        BytesIO(json.dumps(valid_request()).encode()), output, diagnostics, audit, execute, now
    )
    assert code == 0
    assert [event["type"] for event in records(output)] == ["session.ready", "execution.finished"]
    assert [event["type"] for event in records(audit)] == ["tool.input"]
    assert diagnostics.getvalue() == b""


@pytest.mark.parametrize(
    ("outcome", "expected_code"),
    [
        ({"status": "needs_input", "sessionId": "session-1"}, 0),
        ({"status": "unable_to_complete", "sessionId": "session-1"}, 0),
        (
            {
                "status": "failed",
                "sessionId": "session-1",
                "error": {"code": "MODEL_FAILED", "message": "Model unavailable."},
            },
            1,
        ),
        ({"status": "cancelled", "sessionId": "session-1", "reason": "Stopped."}, 130),
    ],
)
def test_process_preserves_terminal_outcome_and_exit_code(
    outcome: RunOutcome, expected_code: int
) -> None:
    output = BytesIO()

    def execute(_request: RunRequest, _context: ProcessContext) -> RunOutcome:
        return outcome

    code = run_process(
        BytesIO(json.dumps(valid_request()).encode()),
        output,
        BytesIO(),
        BytesIO(),
        execute,
        now,
    )
    assert code == expected_code
    assert len(records(output)) == 1
    assert records(output)[0]["status"] == outcome["status"]


def test_invalid_request_emits_correlated_failure_without_calling_executor() -> None:
    output, audit, diagnostics = BytesIO(), BytesIO(), BytesIO()

    def execute(_request: RunRequest, _context: ProcessContext) -> RunOutcome:
        pytest.fail("Invalid requests cannot start the executor")

    code = run_process(BytesIO(b'{"runId":"run-123"}'), output, diagnostics, audit, execute, now)
    assert code == 2
    error = records(output)[0]["error"]
    assert isinstance(error, dict)
    assert error["code"] == "INVALID_REQUEST"
    assert records(output)[0]["runId"] == "run-123"
    assert audit.getvalue() == b""


def test_audit_failure_becomes_terminal_output_failure() -> None:
    class BrokenStream(BytesIO):
        def write(self, value: Buffer) -> int:
            raise OSError("audit unavailable")

    output, diagnostics = BytesIO(), BytesIO()

    def execute(_request: RunRequest, context: ProcessContext) -> RunOutcome:
        context.emit({"type": "session.ready", "sessionId": "session-1", "mode": "fresh"})
        context.audit(
            {
                "type": "tool.input",
                "toolCallId": "call-1",
                "toolName": "shell",
                "payload": {"text": "ls", "truncated": False},
            }
        )
        return {"status": "completed", "sessionId": "session-1"}

    code = run_process(
        BytesIO(json.dumps(valid_request()).encode()),
        output,
        diagnostics,
        BrokenStream(),
        execute,
        now,
    )
    assert code == 1
    error = records(output)[-1]["error"]
    assert isinstance(error, dict)
    assert error["code"] == "OUTPUT_FAILED"
