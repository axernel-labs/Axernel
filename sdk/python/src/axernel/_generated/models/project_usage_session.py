from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.project_usage_totals import ProjectUsageTotals


T = TypeVar("T", bound="ProjectUsageSession")


@_attrs_define
class ProjectUsageSession:
    """
    Attributes:
        agent_id (UUID):
        created_at (datetime.datetime): When the session was created.
        name (str):
        session_id (UUID):
        usage (ProjectUsageTotals): Usage summed over recorded runs. Runs still being measured are counted in
            pendingRuns and are not in the totals yet.
    """

    agent_id: UUID
    created_at: datetime.datetime
    name: str
    session_id: UUID
    usage: ProjectUsageTotals

    def to_dict(self) -> dict[str, Any]:
        agent_id = str(self.agent_id)

        created_at = self.created_at.isoformat()

        name = self.name

        session_id = str(self.session_id)

        usage = self.usage.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "agentId": agent_id,
                "createdAt": created_at,
                "name": name,
                "sessionId": session_id,
                "usage": usage,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.project_usage_totals import ProjectUsageTotals  # noqa: PLC0415

        d = dict(src_dict)
        agent_id = UUID(d.pop("agentId"))

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        name = d.pop("name")

        session_id = UUID(d.pop("sessionId"))

        usage = ProjectUsageTotals.from_dict(d.pop("usage"))

        project_usage_session = cls(
            agent_id=agent_id,
            created_at=created_at,
            name=name,
            session_id=session_id,
            usage=usage,
        )

        return project_usage_session
