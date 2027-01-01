from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.agent_spec import AgentSpec


T = TypeVar("T", bound="UpdateAgentRequest")


@_attrs_define
class UpdateAgentRequest:
    """
    Attributes:
        base_version (int): The currentVersion.version this edit is based on.
        configured_model_id (UUID): Platform-owned or owned by the project's organization.
        description (str):
        environment_version_id (UUID): A version of a platform-owned environment or this project's environment.
        name (str):
        spec (AgentSpec): Returned by reads and accepted by updates. Updates retain the current harness when it is
            omitted. Updates retain the current built-in tools when omitted. Each skill bundle and environment secret must
            specify its version.
    """

    base_version: int
    configured_model_id: UUID
    description: str
    environment_version_id: UUID
    name: str
    spec: AgentSpec

    def to_dict(self) -> dict[str, Any]:
        base_version = self.base_version

        configured_model_id = str(self.configured_model_id)

        description = self.description

        environment_version_id = str(self.environment_version_id)

        name = self.name

        spec = self.spec.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "baseVersion": base_version,
                "configuredModelId": configured_model_id,
                "description": description,
                "environmentVersionId": environment_version_id,
                "name": name,
                "spec": spec,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.agent_spec import AgentSpec  # noqa: PLC0415

        d = dict(src_dict)
        base_version = d.pop("baseVersion")

        configured_model_id = UUID(d.pop("configuredModelId"))

        description = d.pop("description")

        environment_version_id = UUID(d.pop("environmentVersionId"))

        name = d.pop("name")

        spec = AgentSpec.from_dict(d.pop("spec"))

        update_agent_request = cls(
            base_version=base_version,
            configured_model_id=configured_model_id,
            description=description,
            environment_version_id=environment_version_id,
            name=name,
            spec=spec,
        )

        return update_agent_request
