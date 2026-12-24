from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="ModalProviderConfiguration")


@_attrs_define
class ModalProviderConfiguration:
    """
    Attributes:
        app_name (str):
        environment (str | Unset):
    """

    app_name: str
    environment: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        app_name = self.app_name

        environment = self.environment

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "appName": app_name,
            }
        )
        if environment is not UNSET:
            field_dict["environment"] = environment

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        app_name = d.pop("appName")

        environment = d.pop("environment", UNSET)

        modal_provider_configuration = cls(
            app_name=app_name,
            environment=environment,
        )

        return modal_provider_configuration
