from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_authorization_condition import MCPAuthorizationCondition


T = TypeVar("T", bound="MCPAuthorizationStatus")


@_attrs_define
class MCPAuthorizationStatus:
    """
    Attributes:
        conditions (list[MCPAuthorizationCondition] | Unset):
        last_verified_at (datetime.datetime | Unset): Most recent successful tool discovery.
    """

    conditions: list[MCPAuthorizationCondition] | Unset = UNSET
    last_verified_at: datetime.datetime | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        conditions: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.conditions, Unset):
            conditions = []
            for conditions_item_data in self.conditions:
                conditions_item = conditions_item_data.to_dict()
                conditions.append(conditions_item)

        last_verified_at: str | Unset = UNSET
        if not isinstance(self.last_verified_at, Unset):
            last_verified_at = self.last_verified_at.isoformat()

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if conditions is not UNSET:
            field_dict["conditions"] = conditions
        if last_verified_at is not UNSET:
            field_dict["lastVerifiedAt"] = last_verified_at

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_authorization_condition import MCPAuthorizationCondition  # noqa: PLC0415

        d = dict(src_dict)
        _conditions = d.pop("conditions", UNSET)
        conditions: list[MCPAuthorizationCondition] | Unset = UNSET
        if _conditions is not UNSET:
            conditions = []
            for conditions_item_data in _conditions:
                conditions_item = MCPAuthorizationCondition.from_dict(conditions_item_data)

                conditions.append(conditions_item)

        _last_verified_at = d.pop("lastVerifiedAt", UNSET)
        last_verified_at: datetime.datetime | Unset
        if isinstance(_last_verified_at, Unset):
            last_verified_at = UNSET
        else:
            last_verified_at = datetime.datetime.fromisoformat(_last_verified_at)

        mcp_authorization_status = cls(
            conditions=conditions,
            last_verified_at=last_verified_at,
        )

        return mcp_authorization_status
