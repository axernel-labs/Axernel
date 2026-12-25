from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="RunCheckpoint")


@_attrs_define
class RunCheckpoint:
    """
    Attributes:
        deleted_at (datetime.datetime | Unset): When the checkpoint was deleted. Not set while it is still kept.
        size_bytes (int | Unset):
    """

    deleted_at: datetime.datetime | Unset = UNSET
    size_bytes: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        deleted_at: str | Unset = UNSET
        if not isinstance(self.deleted_at, Unset):
            deleted_at = self.deleted_at.isoformat()

        size_bytes = self.size_bytes

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if deleted_at is not UNSET:
            field_dict["deletedAt"] = deleted_at
        if size_bytes is not UNSET:
            field_dict["sizeBytes"] = size_bytes

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        _deleted_at = d.pop("deletedAt", UNSET)
        deleted_at: datetime.datetime | Unset
        if isinstance(_deleted_at, Unset):
            deleted_at = UNSET
        else:
            deleted_at = datetime.datetime.fromisoformat(_deleted_at)

        size_bytes = d.pop("sizeBytes", UNSET)

        run_checkpoint = cls(
            deleted_at=deleted_at,
            size_bytes=size_bytes,
        )

        return run_checkpoint
