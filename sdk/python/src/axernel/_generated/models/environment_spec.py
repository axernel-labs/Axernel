from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.environment_resources import EnvironmentResources
    from ..models.environment_spec_variables import EnvironmentSpecVariables
    from ..models.environment_tool import EnvironmentTool


T = TypeVar("T", bound="EnvironmentSpec")


@_attrs_define
class EnvironmentSpec:
    """
    Attributes:
        image (str):
        resources (EnvironmentResources):
        tools (list[EnvironmentTool] | Unset):
        variables (EnvironmentSpecVariables | Unset): Plain environment variables. Not for secrets.
    """

    image: str
    resources: EnvironmentResources
    tools: list[EnvironmentTool] | Unset = UNSET
    variables: EnvironmentSpecVariables | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        image = self.image

        resources = self.resources.to_dict()

        tools: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.tools, Unset):
            tools = []
            for tools_item_data in self.tools:
                tools_item = tools_item_data.to_dict()
                tools.append(tools_item)

        variables: dict[str, Any] | Unset = UNSET
        if not isinstance(self.variables, Unset):
            variables = self.variables.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "image": image,
                "resources": resources,
            }
        )
        if tools is not UNSET:
            field_dict["tools"] = tools
        if variables is not UNSET:
            field_dict["variables"] = variables

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.environment_resources import EnvironmentResources  # noqa: PLC0415
        from ..models.environment_spec_variables import EnvironmentSpecVariables  # noqa: PLC0415
        from ..models.environment_tool import EnvironmentTool  # noqa: PLC0415

        d = dict(src_dict)
        image = d.pop("image")

        resources = EnvironmentResources.from_dict(d.pop("resources"))

        _tools = d.pop("tools", UNSET)
        tools: list[EnvironmentTool] | Unset = UNSET
        if _tools is not UNSET:
            tools = []
            for tools_item_data in _tools:
                tools_item = EnvironmentTool.from_dict(tools_item_data)

                tools.append(tools_item)

        _variables = d.pop("variables", UNSET)
        variables: EnvironmentSpecVariables | Unset
        if isinstance(_variables, Unset):
            variables = UNSET
        else:
            variables = EnvironmentSpecVariables.from_dict(_variables)

        environment_spec = cls(
            image=image,
            resources=resources,
            tools=tools,
            variables=variables,
        )

        return environment_spec
