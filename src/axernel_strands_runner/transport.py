"""Synchronous JSON-lines process transport, independent of agent execution."""

import json
from collections.abc import Callable
from dataclasses import dataclass, field
from datetime import datetime
from threading import Event
from typing import BinaryIO, Literal, TypedDict

from pydantic import BaseModel, ValidationError

from .protocol import (
    AUDIT_VERSION,
    PROTOCOL_VERSION,
    AuditRecord,
    FailureCode,
    InvalidRequest,
    RunnerEvent,
    RunRequest,
    parse_audit_record,
    parse_runner_event,
    read_run_request,
)


class SessionReadyInput(TypedDict):
    type: Literal["session.ready"]
    sessionId: str
    mode: Literal["fresh", "resumed"]


class ExecutionStartedInput(TypedDict):
    type: Literal["execution.started"]


class AssistantMessageInput(TypedDict):
    type: Literal["assistant.message"]
    text: str
    truncated: bool


class ToolStartedInput(TypedDict):
    type: Literal["tool.started"]
    toolCallId: str
    toolName: str


class ToolCompletedInput(TypedDict):
    type: Literal["tool.completed"]
    toolCallId: str
    toolName: str
    status: Literal["succeeded", "failed"]


type ProgressInput = (
    SessionReadyInput
    | ExecutionStartedInput
    | AssistantMessageInput
    | ToolStartedInput
    | ToolCompletedInput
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


class AuditPayloadInput(TypedDict):
    text: str
    truncated: bool


class ToolInputAuditInput(TypedDict):
    type: Literal["tool.input"]
    toolCallId: str
    toolName: str
    payload: AuditPayloadInput


class ToolOutputAuditInput(TypedDict):
    type: Literal["tool.output"]
    toolCallId: str
    toolName: str
    status: Literal["succeeded", "failed"]
    payload: AuditPayloadInput


type AuditInput = ToolInputAuditInput | ToolOutputAuditInput


class AuditOutputError(OSError):
    """The audit stream or its record could not be written."""


def _timestamp(now: Callable[[], datetime]) -> str:
    return now().isoformat(timespec="milliseconds").replace("+00:00", "Z")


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
    def __init__(self, output: BinaryIO, run_id: str | None, now: Callable[[], datetime]) -> None:
        self._output = output
        self._run_id = run_id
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

    def emit(self, event: ProgressInput) -> None:
        self._assert_open()
        value = {
            **event,
            "protocolVersion": PROTOCOL_VERSION,
            "runId": self._run_id,
            "sequence": self._sequence,
            "timestamp": _timestamp(self._now),
        }
        record = parse_runner_event(value)
        if record.type == "execution.finished":
            raise ValueError("A progress event cannot finish execution")
        self._write(record, terminal=False)

    def finish(self, outcome: RunOutcome) -> None:
        self._assert_open()
        value = {
            **outcome,
            "protocolVersion": PROTOCOL_VERSION,
            "runId": self._run_id,
            "sequence": self._sequence,
            "timestamp": _timestamp(self._now),
            "type": "execution.finished",
        }
        record = parse_runner_event(value)
        if record.type != "execution.finished":
            raise ValueError("A terminal event must finish execution")
        self._write(record, terminal=True)


class AuditWriter:
    def __init__(self, output: BinaryIO, run_id: str, now: Callable[[], datetime]) -> None:
        self._output = output
        self._run_id = run_id
        self._now = now
        self._sequence = 1
        self._state: Literal["open", "sealed", "failed"] = "open"

    def emit(self, event: AuditInput) -> None:
        if self._state != "open":
            raise AuditOutputError(f"Audit stream is already {self._state}")
        value = {
            **event,
            "auditVersion": AUDIT_VERSION,
            "runId": self._run_id,
            "sequence": self._sequence,
            "timestamp": _timestamp(self._now),
        }
        try:
            record: AuditRecord = parse_audit_record(value)
            _write_line(self._output, _json_line(record))
        except (OSError, ValidationError) as error:
            self._state = "failed"
            raise AuditOutputError("Runner audit output failed") from error
        self._sequence += 1

    def seal(self) -> None:
        if self._state != "open":
            raise AuditOutputError(f"Audit stream is already {self._state}")
        self._state = "sealed"


@dataclass
class ProcessContext:
    """Validated output functions available to the future Strands executor."""

    events: EventWriter
    audits: AuditWriter
    session_id: str | None
    cancel_signal: Event = field(default_factory=Event)

    def emit(self, event: ProgressInput) -> None:
        self.events.emit(event)
        if event["type"] == "session.ready":
            self.session_id = event["sessionId"]

    def audit(self, event: AuditInput) -> None:
        self.audits.emit(event)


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
        writer = EventWriter(stdout, decoded.run_id, now)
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

    writer = EventWriter(stdout, decoded.request.run_id, now)
    audit_writer = AuditWriter(audit, decoded.request.run_id, now)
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
