from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.project_usage_totals import ProjectUsageTotals


T = TypeVar("T", bound="ProjectUsageDay")


@_attrs_define
class ProjectUsageDay:
    """
    Attributes:
        day (datetime.date):
        usage (ProjectUsageTotals): Usage summed over recorded runs. Runs still being measured are counted in
            pendingRuns and are not in the totals yet.
    """

    day: datetime.date
    usage: ProjectUsageTotals

    def to_dict(self) -> dict[str, Any]:
        day = self.day.isoformat()

        usage = self.usage.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "day": day,
                "usage": usage,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.project_usage_totals import ProjectUsageTotals  # noqa: PLC0415

        d = dict(src_dict)
        day = datetime.date.fromisoformat(d.pop("day"))

        usage = ProjectUsageTotals.from_dict(d.pop("usage"))

        project_usage_day = cls(
            day=day,
            usage=usage,
        )

        return project_usage_day
