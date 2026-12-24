from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, cast

from attrs import define as _attrs_define

T = TypeVar("T", bound="AgentMCPConnection")


@_attrs_define
class AgentMCPConnection:
    """
    Attributes:
        allowed_tools (list[str]): Exact tool names, or ["*"] for all tools. Do not combine both.
        connection_name (str): Name of an MCP connection in the project's organisation.
    """

    allowed_tools: list[str]
    connection_name: str

    def to_dict(self) -> dict[str, Any]:
        allowed_tools = self.allowed_tools

        connection_name = self.connection_name

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "allowedTools": allowed_tools,
                "connectionName": connection_name,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        allowed_tools = cast(list[str], d.pop("allowedTools"))

        connection_name = d.pop("connectionName")

        agent_mcp_connection = cls(
            allowed_tools=allowed_tools,
            connection_name=connection_name,
        )

        return agent_mcp_connection
