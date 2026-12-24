from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.project_usage_agent import ProjectUsageAgent
    from ..models.project_usage_day import ProjectUsageDay
    from ..models.project_usage_session import ProjectUsageSession
    from ..models.project_usage_totals import ProjectUsageTotals


T = TypeVar("T", bound="ProjectUsage")


@_attrs_define
class ProjectUsage:
    """
    Attributes:
        by_agent (list[ProjectUsageAgent]): Agents ordered by input plus output tokens, highest first.
        by_day (list[ProjectUsageDay]): Days with matching runs, oldest first.
        sessions (list[ProjectUsageSession]): Sessions ordered by input plus output tokens, highest first. Session ID
            breaks ties.
        totals (ProjectUsageTotals): Usage summed over recorded runs. Runs still being measured are counted in
            pendingRuns and are not in the totals yet.
    """

    by_agent: list[ProjectUsageAgent]
    by_day: list[ProjectUsageDay]
    sessions: list[ProjectUsageSession]
    totals: ProjectUsageTotals

    def to_dict(self) -> dict[str, Any]:
        by_agent = []
        for by_agent_item_data in self.by_agent:
            by_agent_item = by_agent_item_data.to_dict()
            by_agent.append(by_agent_item)

        by_day = []
        for by_day_item_data in self.by_day:
            by_day_item = by_day_item_data.to_dict()
            by_day.append(by_day_item)

        sessions = []
        for sessions_item_data in self.sessions:
            sessions_item = sessions_item_data.to_dict()
            sessions.append(sessions_item)

        totals = self.totals.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "byAgent": by_agent,
                "byDay": by_day,
                "sessions": sessions,
                "totals": totals,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.project_usage_agent import ProjectUsageAgent  # noqa: PLC0415
        from ..models.project_usage_day import ProjectUsageDay  # noqa: PLC0415
        from ..models.project_usage_session import ProjectUsageSession  # noqa: PLC0415
        from ..models.project_usage_totals import ProjectUsageTotals  # noqa: PLC0415

        d = dict(src_dict)
        by_agent = []
        _by_agent = d.pop("byAgent")
        for by_agent_item_data in _by_agent:
            by_agent_item = ProjectUsageAgent.from_dict(by_agent_item_data)

            by_agent.append(by_agent_item)

        by_day = []
        _by_day = d.pop("byDay")
        for by_day_item_data in _by_day:
            by_day_item = ProjectUsageDay.from_dict(by_day_item_data)

            by_day.append(by_day_item)

        sessions = []
        _sessions = d.pop("sessions")
        for sessions_item_data in _sessions:
            sessions_item = ProjectUsageSession.from_dict(sessions_item_data)

            sessions.append(sessions_item)

        totals = ProjectUsageTotals.from_dict(d.pop("totals"))

        project_usage = cls(
            by_agent=by_agent,
            by_day=by_day,
            sessions=sessions,
            totals=totals,
        )

        return project_usage
