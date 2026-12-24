from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.run_spec import RunSpec
    from ..models.run_status import RunStatus
    from ..models.run_usage import RunUsage


T = TypeVar("T", bound="Run")


@_attrs_define
class Run:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        session_id (UUID):
        spec (RunSpec):
        status (RunStatus):
        updated_at (datetime.datetime):
        cancellation_requested_at (datetime.datetime | Unset): When cancellation was accepted; processing may still be
            active.
        usage (RunUsage | Unset): Model usage measured by the model gateway. Absent until the run is assigned to a
            sandbox. Returned when getting or listing runs.
    """

    created_at: datetime.datetime
    id: UUID
    session_id: UUID
    spec: RunSpec
    status: RunStatus
    updated_at: datetime.datetime
    cancellation_requested_at: datetime.datetime | Unset = UNSET
    usage: RunUsage | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        session_id = str(self.session_id)

        spec = self.spec.to_dict()

        status = self.status.to_dict()

        updated_at = self.updated_at.isoformat()

        cancellation_requested_at: str | Unset = UNSET
        if not isinstance(self.cancellation_requested_at, Unset):
            cancellation_requested_at = self.cancellation_requested_at.isoformat()

        usage: dict[str, Any] | Unset = UNSET
        if not isinstance(self.usage, Unset):
            usage = self.usage.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "sessionId": session_id,
                "spec": spec,
                "status": status,
                "updatedAt": updated_at,
            }
        )
        if cancellation_requested_at is not UNSET:
            field_dict["cancellationRequestedAt"] = cancellation_requested_at
        if usage is not UNSET:
            field_dict["usage"] = usage

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.run_spec import RunSpec  # noqa: PLC0415
        from ..models.run_status import RunStatus  # noqa: PLC0415
        from ..models.run_usage import RunUsage  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        session_id = UUID(d.pop("sessionId"))

        spec = RunSpec.from_dict(d.pop("spec"))

        status = RunStatus.from_dict(d.pop("status"))

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        _cancellation_requested_at = d.pop("cancellationRequestedAt", UNSET)
        cancellation_requested_at: datetime.datetime | Unset
        if isinstance(_cancellation_requested_at, Unset):
            cancellation_requested_at = UNSET
        else:
            cancellation_requested_at = datetime.datetime.fromisoformat(_cancellation_requested_at)

        _usage = d.pop("usage", UNSET)
        usage: RunUsage | Unset
        if isinstance(_usage, Unset):
            usage = UNSET
        else:
            usage = RunUsage.from_dict(_usage)

        run = cls(
            created_at=created_at,
            id=id,
            session_id=session_id,
            spec=spec,
            status=status,
            updated_at=updated_at,
            cancellation_requested_at=cancellation_requested_at,
            usage=usage,
        )

        return run
