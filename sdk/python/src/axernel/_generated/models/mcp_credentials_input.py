from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_credentials_input_headers import MCPCredentialsInputHeaders


T = TypeVar("T", bound="MCPCredentialsInput")


@_attrs_define
class MCPCredentialsInput:
    """
    Attributes:
        connection_name (str):
        authorization_id (UUID | Unset): Reusable authorization belonging to this project.
        headers (MCPCredentialsInputHeaders | Unset): Inline headers, supplied instead of an authorization ID.
    """

    connection_name: str
    authorization_id: UUID | Unset = UNSET
    headers: MCPCredentialsInputHeaders | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        connection_name = self.connection_name

        authorization_id: str | Unset = UNSET
        if not isinstance(self.authorization_id, Unset):
            authorization_id = str(self.authorization_id)

        headers: dict[str, Any] | Unset = UNSET
        if not isinstance(self.headers, Unset):
            headers = self.headers.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "connectionName": connection_name,
            }
        )
        if authorization_id is not UNSET:
            field_dict["authorizationId"] = authorization_id
        if headers is not UNSET:
            field_dict["headers"] = headers

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_credentials_input_headers import MCPCredentialsInputHeaders  # noqa: PLC0415

        d = dict(src_dict)
        connection_name = d.pop("connectionName")

        _authorization_id = d.pop("authorizationId", UNSET)
        authorization_id: UUID | Unset
        if isinstance(_authorization_id, Unset):
            authorization_id = UNSET
        else:
            authorization_id = UUID(_authorization_id)

        _headers = d.pop("headers", UNSET)
        headers: MCPCredentialsInputHeaders | Unset
        if isinstance(_headers, Unset):
            headers = UNSET
        else:
            headers = MCPCredentialsInputHeaders.from_dict(_headers)

        mcp_credentials_input = cls(
            connection_name=connection_name,
            authorization_id=authorization_id,
            headers=headers,
        )

        return mcp_credentials_input
