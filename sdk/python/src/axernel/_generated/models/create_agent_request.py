from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.create_agent_spec import CreateAgentSpec


T = TypeVar("T", bound="CreateAgentRequest")


@_attrs_define
class CreateAgentRequest:
    """
    Attributes:
        configured_model_id (UUID): Platform-owned or owned by the project's organization.
        environment_version_id (UUID): A version of a platform-owned environment or this project's environment.
        name (str):
        spec (CreateAgentSpec): A new agent specification. The harness defaults to Pi. Omitting builtinTools enables the
            runner's default tools. Skill bundle and environment secret versions may be omitted.
        description (str | Unset):
    """

    configured_model_id: UUID
    environment_version_id: UUID
    name: str
    spec: CreateAgentSpec
    description: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        configured_model_id = str(self.configured_model_id)

        environment_version_id = str(self.environment_version_id)

        name = self.name

        spec = self.spec.to_dict()

        description = self.description

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "configuredModelId": configured_model_id,
                "environmentVersionId": environment_version_id,
                "name": name,
                "spec": spec,
            }
        )
        if description is not UNSET:
            field_dict["description"] = description

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.create_agent_spec import CreateAgentSpec  # noqa: PLC0415

        d = dict(src_dict)
        configured_model_id = UUID(d.pop("configuredModelId"))

        environment_version_id = UUID(d.pop("environmentVersionId"))

        name = d.pop("name")

        spec = CreateAgentSpec.from_dict(d.pop("spec"))

        description = d.pop("description", UNSET)

        create_agent_request = cls(
            configured_model_id=configured_model_id,
            environment_version_id=environment_version_id,
            name=name,
            spec=spec,
            description=description,
        )

        return create_agent_request
