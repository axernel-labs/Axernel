from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar, cast
from uuid import UUID

from attrs import define as _attrs_define

T = TypeVar("T", bound="SecretVersion")


@_attrs_define
class SecretVersion:
    """
    Attributes:
        created_at (datetime.datetime):
        id (UUID):
        keys (list[str]): Key names in this version, sorted.
        version (int):
    """

    created_at: datetime.datetime
    id: UUID
    keys: list[str]
    version: int

    def to_dict(self) -> dict[str, Any]:
        created_at = self.created_at.isoformat()

        id = str(self.id)

        keys = self.keys

        version = self.version

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "createdAt": created_at,
                "id": id,
                "keys": keys,
                "version": version,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        keys = cast(list[str], d.pop("keys"))

        version = d.pop("version")

        secret_version = cls(
            created_at=created_at,
            id=id,
            keys=keys,
            version=version,
        )

        return secret_version
