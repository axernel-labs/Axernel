from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.supervisor_openapi_audit_record_status import SupervisorOpenapiAuditRecordStatus
from ..models.supervisor_openapi_audit_record_type import SupervisorOpenapiAuditRecordType
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.supervisor_openapi_audit_payload import SupervisorOpenapiAuditPayload


T = TypeVar("T", bound="SupervisorOpenapiAuditRecord")


@_attrs_define
class SupervisorOpenapiAuditRecord:
    """Redacted tool input or output. The supervisor assigns a durable sequence independent of the runner's process-local
    audit sequence.

        Attributes:
            payload (SupervisorOpenapiAuditPayload):
            run_attempt (int): Sandbox-local runner execution attempt.
            run_id (str):
            sequence (int): Supervisor database cursor for this stream; independent of the runner sequence.
            timestamp (datetime.datetime):
            tool_call_id (str):
            tool_name (str):
            type_ (SupervisorOpenapiAuditRecordType):
            status (SupervisorOpenapiAuditRecordStatus | Unset): Required on tool.output.
    """

    payload: SupervisorOpenapiAuditPayload
    run_attempt: int
    run_id: str
    sequence: int
    timestamp: datetime.datetime
    tool_call_id: str
    tool_name: str
    type_: SupervisorOpenapiAuditRecordType
    status: SupervisorOpenapiAuditRecordStatus | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        payload = self.payload.to_dict()

        run_attempt = self.run_attempt

        run_id = self.run_id

        sequence = self.sequence

        timestamp = self.timestamp.isoformat()

        tool_call_id = self.tool_call_id

        tool_name = self.tool_name

        type_ = self.type_.value

        status: str | Unset = UNSET
        if not isinstance(self.status, Unset):
            status = self.status.value

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "payload": payload,
                "runAttempt": run_attempt,
                "runId": run_id,
                "sequence": sequence,
                "timestamp": timestamp,
                "toolCallId": tool_call_id,
                "toolName": tool_name,
                "type": type_,
            }
        )
        if status is not UNSET:
            field_dict["status"] = status

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.supervisor_openapi_audit_payload import SupervisorOpenapiAuditPayload  # noqa: PLC0415

        d = dict(src_dict)
        payload = SupervisorOpenapiAuditPayload.from_dict(d.pop("payload"))

        run_attempt = d.pop("runAttempt")

        run_id = d.pop("runId")

        sequence = d.pop("sequence")

        timestamp = datetime.datetime.fromisoformat(d.pop("timestamp"))

        tool_call_id = d.pop("toolCallId")

        tool_name = d.pop("toolName")

        type_ = SupervisorOpenapiAuditRecordType(d.pop("type"))

        _status = d.pop("status", UNSET)
        status: SupervisorOpenapiAuditRecordStatus | Unset
        if isinstance(_status, Unset):
            status = UNSET
        else:
            status = SupervisorOpenapiAuditRecordStatus(_status)

        supervisor_openapi_audit_record = cls(
            payload=payload,
            run_attempt=run_attempt,
            run_id=run_id,
            sequence=sequence,
            timestamp=timestamp,
            tool_call_id=tool_call_id,
            tool_name=tool_name,
            type_=type_,
            status=status,
        )

        return supervisor_openapi_audit_record
