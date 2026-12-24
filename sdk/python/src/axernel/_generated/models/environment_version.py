from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.environment_spec import EnvironmentSpec


T = TypeVar("T", bound="EnvironmentVersion")


@_attrs_define
class EnvironmentVersion:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID): Use as environmentVersionId when creating an agent.
        spec (EnvironmentSpec):
        version (int):
    """

    created_at: datetime.datetime
    id: UUID
    spec: EnvironmentSpec
    version: int

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        spec = self.spec.to_dict()

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "spec": spec,
                "version": version,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.environment_spec import EnvironmentSpec  # noqa: PLC0415

        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        spec = EnvironmentSpec.from_dict(d.pop("spec"))

        version = d.pop("version")

        environment_version = cls(
            created_at=created_at,
            id=id,
            spec=spec,
            version=version,
        )

        return environment_version
