from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

T = TypeVar("T", bound="EnvironmentSecret")


@_attrs_define
class EnvironmentSecret:
    """
    Attributes:
        key (str):
        secret_id (UUID):
        variable (str):
        version (int): The secret version this agent uses. After rotating the secret, update the agent to use the new
            version.
    """

    key: str
    secret_id: UUID
    variable: str
    version: int

    def to_dict(self) -> dict[str, Any]:
        key = self.key

        secret_id = str(self.secret_id)

        variable = self.variable

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "key": key,
                "secretId": secret_id,
                "variable": variable,
                "version": version,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        key = d.pop("key")

        secret_id = UUID(d.pop("secretId"))

        variable = d.pop("variable")

        version = d.pop("version")

        environment_secret = cls(
            key=key,
            secret_id=secret_id,
            variable=variable,
            version=version,
        )

        return environment_secret
