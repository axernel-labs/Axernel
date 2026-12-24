from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="EnvironmentSecretInput")


@_attrs_define
class EnvironmentSecretInput:
    """
    Attributes:
        key (str): A key in that version.
        secret_id (UUID): A secret in this project.
        variable (str): Environment variable name: letters, digits and '_', not starting with a digit or the reserved
            prefix AXERNEL_. Unique within the agent, and not set by the environment.
        version (int | Unset): Defaults to the secret's current version.
    """

    key: str
    secret_id: UUID
    variable: str
    version: int | Unset = UNSET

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
            }
        )
        if version is not UNSET:
            field_dict["version"] = version

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        key = d.pop("key")

        secret_id = UUID(d.pop("secretId"))

        variable = d.pop("variable")

        version = d.pop("version", UNSET)

        environment_secret_input = cls(
            key=key,
            secret_id=secret_id,
            variable=variable,
            version=version,
        )

        return environment_secret_input
