from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.supervisor_openapi_run_event_mode import SupervisorOpenapiRunEventMode
from ..models.supervisor_openapi_run_event_status import SupervisorOpenapiRunEventStatus
from ..models.supervisor_openapi_run_event_type import SupervisorOpenapiRunEventType
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.supervisor_openapi_supervisor_run_failure import (
        SupervisorOpenapiSupervisorRunFailure,
    )


T = TypeVar("T", bound="SupervisorOpenapiRunEvent")


@_attrs_define
class SupervisorOpenapiRunEvent:
    """SSE data record. Fields required by each event type are described below; events do not include token deltas or tool
    input/output payloads.

        Attributes:
            run_attempt (int): Sandbox-local runner execution attempt.
            run_id (str):
            sequence (int): Supervisor database cursor for this stream; independent of the runner sequence.
            timestamp (datetime.datetime):
            type_ (SupervisorOpenapiRunEventType):
            error (SupervisorOpenapiSupervisorRunFailure | Unset):
            mode (SupervisorOpenapiRunEventMode | Unset): Required on session.ready.
            reason (str | Unset): Present on cancelled execution.finished.
            session_id (str | Unset): Required on session.ready and successful execution.finished.
            status (SupervisorOpenapiRunEventStatus | Unset): Tool outcome on tool.completed or runner outcome on
                execution.finished.
            text (str | Unset): Required on assistant.reasoning and assistant.message.
            tool_call_id (str | Unset): Required on tool events.
            tool_name (str | Unset): Required on tool events.
            truncated (bool | Unset): Required on assistant.reasoning and assistant.message.
    """

    run_attempt: int
    run_id: str
    sequence: int
    timestamp: datetime.datetime
    type_: SupervisorOpenapiRunEventType
    error: SupervisorOpenapiSupervisorRunFailure | Unset = UNSET
    mode: SupervisorOpenapiRunEventMode | Unset = UNSET
    reason: str | Unset = UNSET
    session_id: str | Unset = UNSET
    status: SupervisorOpenapiRunEventStatus | Unset = UNSET
    text: str | Unset = UNSET
    tool_call_id: str | Unset = UNSET
    tool_name: str | Unset = UNSET
    truncated: bool | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        run_attempt = self.run_attempt

        run_id = self.run_id

        sequence = self.sequence

        timestamp = self.timestamp.isoformat()

        type_ = self.type_.value

        error: dict[str, Any] | Unset = UNSET
        if not isinstance(self.error, Unset):
            error = self.error.to_dict()

        mode: str | Unset = UNSET
        if not isinstance(self.mode, Unset):
            mode = self.mode.value

        reason = self.reason

        session_id = self.session_id

        status: str | Unset = UNSET
        if not isinstance(self.status, Unset):
            status = self.status.value

        text = self.text

        tool_call_id = self.tool_call_id

        tool_name = self.tool_name

        truncated = self.truncated

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "runAttempt": run_attempt,
                "runId": run_id,
                "sequence": sequence,
                "timestamp": timestamp,
                "type": type_,
            }
        )
        if error is not UNSET:
            field_dict["error"] = error
        if mode is not UNSET:
            field_dict["mode"] = mode
        if reason is not UNSET:
            field_dict["reason"] = reason
        if session_id is not UNSET:
            field_dict["sessionId"] = session_id
        if status is not UNSET:
            field_dict["status"] = status
        if text is not UNSET:
            field_dict["text"] = text
        if tool_call_id is not UNSET:
            field_dict["toolCallId"] = tool_call_id
        if tool_name is not UNSET:
            field_dict["toolName"] = tool_name
        if truncated is not UNSET:
            field_dict["truncated"] = truncated

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.supervisor_openapi_supervisor_run_failure import (
            SupervisorOpenapiSupervisorRunFailure,  # noqa: PLC0415
        )

        d = dict(src_dict)
        run_attempt = d.pop("runAttempt")

        run_id = d.pop("runId")

        sequence = d.pop("sequence")

        timestamp = datetime.datetime.fromisoformat(d.pop("timestamp"))

        type_ = SupervisorOpenapiRunEventType(d.pop("type"))

        _error = d.pop("error", UNSET)
        error: SupervisorOpenapiSupervisorRunFailure | Unset
        if isinstance(_error, Unset):
            error = UNSET
        else:
            error = SupervisorOpenapiSupervisorRunFailure.from_dict(_error)

        _mode = d.pop("mode", UNSET)
        mode: SupervisorOpenapiRunEventMode | Unset
        if isinstance(_mode, Unset):
            mode = UNSET
        else:
            mode = SupervisorOpenapiRunEventMode(_mode)

        reason = d.pop("reason", UNSET)

        session_id = d.pop("sessionId", UNSET)

        _status = d.pop("status", UNSET)
        status: SupervisorOpenapiRunEventStatus | Unset
        if isinstance(_status, Unset):
            status = UNSET
        else:
            status = SupervisorOpenapiRunEventStatus(_status)

        text = d.pop("text", UNSET)

        tool_call_id = d.pop("toolCallId", UNSET)

        tool_name = d.pop("toolName", UNSET)

        truncated = d.pop("truncated", UNSET)

        supervisor_openapi_run_event = cls(
            run_attempt=run_attempt,
            run_id=run_id,
            sequence=sequence,
            timestamp=timestamp,
            type_=type_,
            error=error,
            mode=mode,
            reason=reason,
            session_id=session_id,
            status=status,
            text=text,
            tool_call_id=tool_call_id,
            tool_name=tool_name,
            truncated=truncated,
        )

        return supervisor_openapi_run_event
