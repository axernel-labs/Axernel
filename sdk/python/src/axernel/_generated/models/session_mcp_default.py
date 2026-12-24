from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="SessionMCPDefault")


@_attrs_define
class SessionMCPDefault:
    """
    Attributes:
        connection_id (UUID):
        authorization_id (UUID | Unset): The reusable authorization selected for this connection. Omitted when the
            session uses inline credentials.
    """

    connection_id: UUID
    authorization_id: UUID | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        connection_id = str(self.connection_id)

        authorization_id: str | Unset = UNSET
        if not isinstance(self.authorization_id, Unset):
            authorization_id = str(self.authorization_id)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "connectionId": connection_id,
            }
        )
        if authorization_id is not UNSET:
            field_dict["authorizationId"] = authorization_id

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        connection_id = UUID(d.pop("connectionId"))

        _authorization_id = d.pop("authorizationId", UNSET)
        authorization_id: UUID | Unset
        if isinstance(_authorization_id, Unset):
            authorization_id = UNSET
        else:
            authorization_id = UUID(_authorization_id)

        session_mcp_default = cls(
            connection_id=connection_id,
            authorization_id=authorization_id,
        )

        return session_mcp_default
