"""Synchronous JSON-lines process transport, independent of agent execution."""

import json
from collections.abc import Callable
from dataclasses import dataclass, field
from datetime import UTC, datetime
from threading import Event
from typing import BinaryIO, Literal, TypedDict

from pydantic import BaseModel, ValidationError

from .protocol import (
    AUDIT_VERSION,
    PROTOCOL_VERSION,
    AuditPayload,
    FailureCode,
    InvalidRequest,
    RunnerEvent,
    RunRequest,
    parse_audit_record,
    parse_runner_event,
    read_run_request,
)


class AcceptedOutcome(TypedDict):
    status: Literal["completed", "needs_input", "unable_to_complete"]
    sessionId: str


class FailureInput(TypedDict):
    code: FailureCode
    message: str


class FailedOutcome(TypedDict):
    status: Literal["failed"]
    sessionId: str | None
    error: FailureInput


class CancelledOutcome(TypedDict):
    status: Literal["cancelled"]
    sessionId: str | None
    reason: str


type RunOutcome = AcceptedOutcome | FailedOutcome | CancelledOutcome


class AuditOutputError(OSError):
    """The audit stream or its record could not be written."""


def _timestamp(now: Callable[[], datetime]) -> str:
    return now().astimezone(UTC).isoformat(timespec="milliseconds").replace("+00:00", "Z")


def _json_line(record: BaseModel) -> bytes:
    return (
        json.dumps(record.model_dump(by_alias=True), ensure_ascii=False, separators=(",", ":"))
        + "\n"
    ).encode()


def _write_line(output: BinaryIO, line: bytes) -> None:
    written = output.write(line)
    if written != len(line):
        raise OSError("The output stream did not write the complete record")
    output.flush()


class EventWriter:
    def __init__(
        self,
        output: BinaryIO,
        run_id: str | None,
        run_attempt: int | None,
        now: Callable[[], datetime],
    ) -> None:
        self._output = output
        self._run_id = run_id
        self._run_attempt = run_attempt
        self._now = now
        self._sequence = 1
        self._state: Literal["open", "finished", "failed"] = "open"

    def _assert_open(self) -> None:
        if self._state != "open":
            raise RuntimeError(f"Runner event stream is already {self._state}")

    def _write(self, record: RunnerEvent, terminal: bool) -> None:
        try:
            _write_line(self._output, _json_line(record))
        except OSError:
            self._state = "failed"
            raise
        self._sequence += 1
        if terminal:
            self._state = "finished"

    def _emit(self, fields: dict[str, object]) -> None:
        self._assert_open()
        value = {
            **fields,
            "protocolVersion": PROTOCOL_VERSION,
            "runId": self._run_id,
            "runAttempt": self._run_attempt,
            "sequence": self._sequence,
            "timestamp": _timestamp(self._now),
        }
        record = parse_runner_event(value)
        self._write(record, terminal=False)

    def session_ready(self, session_id: str, mode: Literal["fresh", "resumed"]) -> None:
        self._emit({"type": "session.ready", "sessionId": session_id, "mode": mode})

    def execution_started(self) -> None:
        self._emit({"type": "execution.started"})

    def assistant_message(self, text: str, truncated: bool) -> None:
        self._emit({"type": "assistant.message", "text": text, "truncated": truncated})

    def assistant_reasoning(self, text: str, truncated: bool) -> None:
        self._emit({"type": "assistant.reasoning", "text": text, "truncated": truncated})

    def tool_started(self, tool_call_id: str, tool_name: str) -> None:
        self._emit({"type": "tool.started", "toolCallId": tool_call_id, "toolName": tool_name})

    def tool_completed(
        self, tool_call_id: str, tool_name: str, status: Literal["succeeded", "failed"]
    ) -> None:
        self._emit(
            {
                "type": "tool.completed",
                "toolCallId": tool_call_id,
                "toolName": tool_name,
                "status": status,
            }
        )

    def finish(self, outcome: RunOutcome) -> None:
        self._assert_open()
        value = {
            **outcome,
            "protocolVersion": PROTOCOL_VERSION,
            "runId": self._run_id,
            "runAttempt": self._run_attempt,
            "sequence": self._sequence,
            "timestamp": _timestamp(self._now),
            "type": "execution.finished",
        }
        record = parse_runner_event(value)
        if record.type != "execution.finished":
            raise ValueError("A terminal event must finish execution")
        self._write(record, terminal=True)


class AuditWriter:
    def __init__(
        self, output: BinaryIO, run_id: str, run_attempt: int, now: Callable[[], datetime]
    ) -> None:
        self._output = output
        self._run_id = run_id
        self._run_attempt = run_attempt
        self._now = now
        self._sequence = 1
        self._state: Literal["open", "sealed", "failed"] = "open"

    def _emit(self, fields: dict[str, object]) -> None:
        if self._state != "open":
            raise AuditOutputError(f"Audit stream is already {self._state}")
        value = {
            **fields,
            "auditVersion": AUDIT_VERSION,
            "runId": self._run_id,
            "runAttempt": self._run_attempt,
            "sequence": self._sequence,
            "timestamp": _timestamp(self._now),
        }
        try:
            record = parse_audit_record(value)
            _write_line(self._output, _json_line(record))
        except (OSError, ValidationError) as error:
            self._state = "failed"
            raise AuditOutputError("Runner audit output failed") from error
        self._sequence += 1

    def tool_input(self, tool_call_id: str, tool_name: str, payload: AuditPayload) -> None:
        self._emit(
            {
                "type": "tool.input",
                "toolCallId": tool_call_id,
                "toolName": tool_name,
                "payload": payload,
            }
        )

    def tool_output(
        self,
        tool_call_id: str,
        tool_name: str,
        status: Literal["succeeded", "failed"],
        payload: AuditPayload,
    ) -> None:
        self._emit(
            {
                "type": "tool.output",
                "toolCallId": tool_call_id,
                "toolName": tool_name,
                "status": status,
                "payload": payload,
            }
        )

    def seal(self) -> None:
        if self._state != "open":
            raise AuditOutputError(f"Audit stream is already {self._state}")
        self._state = "sealed"


@dataclass
class ProcessContext:
    """One place for the runner and hooks to write their validated records."""

    events: EventWriter
    audits: AuditWriter
    session_id: str | None
    cancel_signal: Event = field(default_factory=Event)

    def session_ready(self, session_id: str, mode: Literal["fresh", "resumed"]) -> None:
        self.events.session_ready(session_id, mode)
        self.session_id = session_id

    def execution_started(self) -> None:
        self.events.execution_started()

    def assistant_message(self, text: str, truncated: bool) -> None:
        self.events.assistant_message(text, truncated)

    def assistant_reasoning(self, text: str, truncated: bool) -> None:
        self.events.assistant_reasoning(text, truncated)

    def tool_started(self, tool_call_id: str, tool_name: str) -> None:
        self.events.tool_started(tool_call_id, tool_name)

    def tool_completed(
        self, tool_call_id: str, tool_name: str, status: Literal["succeeded", "failed"]
    ) -> None:
        self.events.tool_completed(tool_call_id, tool_name, status)

    def audit_tool_input(self, tool_call_id: str, tool_name: str, payload: AuditPayload) -> None:
        self.audits.tool_input(tool_call_id, tool_name, payload)

    def audit_tool_output(
        self,
        tool_call_id: str,
        tool_name: str,
        status: Literal["succeeded", "failed"],
        payload: AuditPayload,
    ) -> None:
        self.audits.tool_output(tool_call_id, tool_name, status, payload)


type RunExecutor = Callable[[RunRequest, ProcessContext], RunOutcome]


def _write_diagnostic(stderr: BinaryIO, message: str) -> None:
    try:
        _write_line(stderr, (message + "\n").encode())
    except OSError:
        pass


def _finish(writer: EventWriter, outcome: RunOutcome, stderr: BinaryIO, code: int) -> int:
    try:
        writer.finish(outcome)
    except (OSError, RuntimeError, ValidationError):
        _write_diagnostic(stderr, "Runner output failed.")
        return 1
    return code


def _exit_code(outcome: RunOutcome) -> int:
    if outcome["status"] == "cancelled":
        return 130
    if outcome["status"] == "failed":
        return 1
    return 0


def run_process(
    stdin: BinaryIO,
    stdout: BinaryIO,
    stderr: BinaryIO,
    audit: BinaryIO,
    execute: RunExecutor,
    now: Callable[[], datetime],
    cancel_signal: Event | None = None,
) -> int:
    """Decode once, invoke an injected executor, and end with one outcome."""

    try:
        decoded = read_run_request(stdin)
    except OSError:
        _write_diagnostic(stderr, "Runner input failed.")
        return 1

    if isinstance(decoded, InvalidRequest):
        writer = EventWriter(stdout, decoded.run_id, decoded.run_attempt, now)
        return _finish(
            writer,
            {
                "status": "failed",
                "sessionId": None,
                "error": {"code": "INVALID_REQUEST", "message": decoded.error.message},
            },
            stderr,
            2,
        )

    writer = EventWriter(stdout, decoded.request.run_id, decoded.request.run_attempt, now)
    audit_writer = AuditWriter(audit, decoded.request.run_id, decoded.request.run_attempt, now)
    context = ProcessContext(
        writer, audit_writer, decoded.request.session_id, cancel_signal or Event()
    )
    try:
        outcome = execute(decoded.request, context)
    except AuditOutputError:
        outcome = {
            "status": "failed",
            "sessionId": context.session_id,
            "error": {"code": "OUTPUT_FAILED", "message": "Runner audit output failed."},
        }
    except Exception:
        outcome = {
            "status": "failed",
            "sessionId": context.session_id,
            "error": {"code": "INTERNAL_ERROR", "message": "Runner execution failed."},
        }
    try:
        audit_writer.seal()
    except AuditOutputError:
        outcome = {
            "status": "failed",
            "sessionId": context.session_id,
            "error": {"code": "OUTPUT_FAILED", "message": "Runner audit output failed."},
        }
    return _finish(writer, outcome, stderr, _exit_code(outcome))
