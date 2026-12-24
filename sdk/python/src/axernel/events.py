from dataclasses import dataclass
from datetime import datetime
from typing import ClassVar, TypeAlias, TypeVar

from ._generated import models as api
from ._generated.models import AuditRecordType as AuditType
from ._generated.models import RunEventMode as SessionMode
from ._generated.models import RunEventStatus as EventStatus
from ._generated.models import RunEventType as EventType
from ._generated.types import Unset
from .run_data import RunFailure


@dataclass(frozen=True)
class _Record:
    run_id: str
    run_attempt: int
    sequence: int
    timestamp: datetime


@dataclass(frozen=True)
class SessionReadyEvent(_Record):
    type: ClassVar[EventType] = EventType.SESSION_READY
    session_id: str
    mode: SessionMode


@dataclass(frozen=True)
class RunStartedEvent(_Record):
    type: ClassVar[EventType] = EventType.EXECUTION_STARTED


@dataclass(frozen=True)
class ReasoningEvent(_Record):
    type: ClassVar[EventType] = EventType.ASSISTANT_REASONING
    text: str
    truncated: bool


@dataclass(frozen=True)
class MessageEvent(_Record):
    type: ClassVar[EventType] = EventType.ASSISTANT_MESSAGE
    text: str
    truncated: bool


@dataclass(frozen=True)
class ToolStartedEvent(_Record):
    type: ClassVar[EventType] = EventType.TOOL_STARTED
    tool_call_id: str
    name: str


@dataclass(frozen=True)
class ToolFinishedEvent(_Record):
    type: ClassVar[EventType] = EventType.TOOL_COMPLETED
    tool_call_id: str
    name: str
    status: EventStatus


@dataclass(frozen=True)
class RunFinishedEvent(_Record):
    type: ClassVar[EventType] = EventType.EXECUTION_FINISHED
    status: EventStatus
    session_id: str | None
    error: RunFailure | None
    reason: str | None


RunEvent: TypeAlias = (
    SessionReadyEvent
    | RunStartedEvent
    | ReasoningEvent
    | MessageEvent
    | ToolStartedEvent
    | ToolFinishedEvent
    | RunFinishedEvent
)


@dataclass(frozen=True)
class ToolInputRecord(_Record):
    type: ClassVar[AuditType] = AuditType.TOOL_INPUT
    tool_call_id: str
    name: str
    text: str
    truncated: bool


@dataclass(frozen=True)
class ToolOutputRecord(_Record):
    type: ClassVar[AuditType] = AuditType.TOOL_OUTPUT
    tool_call_id: str
    name: str
    text: str
    truncated: bool
    status: EventStatus


AuditRecord: TypeAlias = ToolInputRecord | ToolOutputRecord
T = TypeVar("T")


def _required(value: T | Unset, field: str) -> T:
    if isinstance(value, Unset) or value is None:
        raise ValueError(f"Missing {field} in stream record.")
    return value


def decode_event(data: dict[str, object]) -> RunEvent:
    event = api.RunEvent.from_dict(data)
    fields = (event.run_id, event.run_attempt, event.sequence, event.timestamp)
    match event.type_:
        case EventType.SESSION_READY:
            return SessionReadyEvent(
                *fields, _required(event.session_id, "sessionId"), _required(event.mode, "mode")
            )
        case EventType.EXECUTION_STARTED:
            return RunStartedEvent(*fields)
        case EventType.ASSISTANT_MESSAGE | EventType.ASSISTANT_REASONING:
            text = _required(event.text, "text")
            truncated = _required(event.truncated, "truncated")
            if event.type_ == EventType.ASSISTANT_MESSAGE:
                return MessageEvent(*fields, text, truncated)
            return ReasoningEvent(*fields, text, truncated)
        case EventType.TOOL_STARTED | EventType.TOOL_COMPLETED:
            call_id = _required(event.tool_call_id, "toolCallId")
            name = _required(event.tool_name, "toolName")
            if event.type_ == EventType.TOOL_STARTED:
                return ToolStartedEvent(*fields, call_id, name)
            return ToolFinishedEvent(*fields, call_id, name, _required(event.status, "status"))
        case EventType.EXECUTION_FINISHED:
            failure = None
            if not isinstance(event.error, Unset):
                failure = RunFailure(event.error.code.value, event.error.message)
            return RunFinishedEvent(
                *fields,
                _required(event.status, "status"),
                event.session_id or None,
                failure,
                event.reason or None,
            )


def decode_audit(data: dict[str, object]) -> AuditRecord:
    record = api.AuditRecord.from_dict(data)
    fields = (
        record.run_id,
        record.run_attempt,
        record.sequence,
        record.timestamp,
        record.tool_call_id,
        record.tool_name,
        record.payload.text,
        record.payload.truncated,
    )
    if record.type_ == AuditType.TOOL_INPUT:
        return ToolInputRecord(*fields)
    status = _required(record.status, "status")
    return ToolOutputRecord(*fields, EventStatus(status.value))
