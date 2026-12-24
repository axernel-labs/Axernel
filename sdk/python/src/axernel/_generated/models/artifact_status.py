from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.artifact_status_phase import ArtifactStatusPhase
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.artifact_condition import ArtifactCondition


T = TypeVar("T", bound="ArtifactStatus")


@_attrs_define
class ArtifactStatus:
    """
    Attributes:
        phase (ArtifactStatusPhase):
        conditions (list[ArtifactCondition] | Unset):
        published_at (datetime.datetime | Unset):
        sha256 (str | Unset):
        size_bytes (int | Unset):
    """

    phase: ArtifactStatusPhase
    conditions: list[ArtifactCondition] | Unset = UNSET
    published_at: datetime.datetime | Unset = UNSET
    sha256: str | Unset = UNSET
    size_bytes: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        phase = self.phase.value

        conditions: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.conditions, Unset):
            conditions = []
            for conditions_item_data in self.conditions:
                conditions_item = conditions_item_data.to_dict()
                conditions.append(conditions_item)

        published_at: str | Unset = UNSET
        if not isinstance(self.published_at, Unset):
            published_at = self.published_at.isoformat()

        sha256 = self.sha256

        size_bytes = self.size_bytes

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "phase": phase,
            }
        )
        if conditions is not UNSET:
            field_dict["conditions"] = conditions
        if published_at is not UNSET:
            field_dict["publishedAt"] = published_at
        if sha256 is not UNSET:
            field_dict["sha256"] = sha256
        if size_bytes is not UNSET:
            field_dict["sizeBytes"] = size_bytes

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.artifact_condition import ArtifactCondition  # noqa: PLC0415

        d = dict(src_dict)
        phase = ArtifactStatusPhase(d.pop("phase"))

        _conditions = d.pop("conditions", UNSET)
        conditions: list[ArtifactCondition] | Unset = UNSET
        if _conditions is not UNSET:
            conditions = []
            for conditions_item_data in _conditions:
                conditions_item = ArtifactCondition.from_dict(conditions_item_data)

                conditions.append(conditions_item)

        _published_at = d.pop("publishedAt", UNSET)
        published_at: datetime.datetime | Unset
        if isinstance(_published_at, Unset):
            published_at = UNSET
        else:
            published_at = datetime.datetime.fromisoformat(_published_at)

        sha256 = d.pop("sha256", UNSET)

        size_bytes = d.pop("sizeBytes", UNSET)

        artifact_status = cls(
            phase=phase,
            conditions=conditions,
            published_at=published_at,
            sha256=sha256,
            size_bytes=size_bytes,
        )

        return artifact_status
