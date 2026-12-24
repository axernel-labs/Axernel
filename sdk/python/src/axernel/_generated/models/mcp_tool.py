from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_tool_input_schema import MCPToolInputSchema


T = TypeVar("T", bound="MCPTool")


@_attrs_define
class MCPTool:
    """
    Attributes:
        input_schema (MCPToolInputSchema): JSON Schema describing the tool input.
        name (str):
        description (str | Unset):
    """

    input_schema: MCPToolInputSchema
    name: str
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        input_schema = self.input_schema.to_dict()

        name = self.name

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "inputSchema": input_schema,
                "name": name,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_tool_input_schema import MCPToolInputSchema  # noqa: PLC0415

        d = dict(src_dict)
        input_schema = MCPToolInputSchema.from_dict(d.pop("inputSchema"))

        name = d.pop("name")

        description = d.pop("description", UNSET)

        mcp_tool = cls(
            input_schema=input_schema,
            name=name,
            description=description,
        )

        return mcp_tool
