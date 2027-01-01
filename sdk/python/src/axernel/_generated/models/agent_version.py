from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.agent_spec import AgentSpec


T = TypeVar("T", bound="AgentVersion")


@_attrs_define
class AgentVersion:
    """
    Attributes:
        configured_model_id (UUID):
        created_at (datetime.datetime):
        environment_version_id (UUID):
        id (UUID):
        spec (AgentSpec): Returned by reads and accepted by updates. Updates retain the current harness when it is
            omitted. Updates retain the current built-in tools when omitted. Each skill bundle and environment secret must
            specify its version.
        version (int):
    """

    configured_model_id: UUID
    created_at: datetime.datetime
    environment_version_id: UUID
    id: UUID
    spec: AgentSpec
    version: int

    def to_dict(self) -> dict[str, Any]:
        configured_model_id = str(self.configured_model_id)

        created_at = self.created_at.isoformat()

        environment_version_id = str(self.environment_version_id)

        id = str(self.id)

        spec = self.spec.to_dict()

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "configuredModelId": configured_model_id,
                "createdAt": created_at,
                "environmentVersionId": environment_version_id,
                "id": id,
                "spec": spec,
                "version": version,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.agent_spec import AgentSpec  # noqa: PLC0415

        d = dict(src_dict)
        configured_model_id = UUID(d.pop("configuredModelId"))

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        environment_version_id = UUID(d.pop("environmentVersionId"))

        id = UUID(d.pop("id"))

        spec = AgentSpec.from_dict(d.pop("spec"))

        version = d.pop("version")

        agent_version = cls(
            configured_model_id=configured_model_id,
            created_at=created_at,
            environment_version_id=environment_version_id,
            id=id,
            spec=spec,
            version=version,
        )

        return agent_version
