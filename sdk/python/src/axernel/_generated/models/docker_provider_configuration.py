from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="DockerProviderConfiguration")


@_attrs_define
class DockerProviderConfiguration:
    """
    Attributes:
        host (str):  Example: unix:///var/run/docker.sock.
        network (str | Unset): Docker network for sandboxes. When set, the backend reaches sandboxes by container name
            on this network instead of through ports published on 127.0.0.1. Example: axernel-sandboxes.
    """

    host: str
    network: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        host = self.host

        network = self.network

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "host": host,
            }
        )
        if network is not UNSET:
            field_dict["network"] = network

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        host = d.pop("host")

        network = d.pop("network", UNSET)

        docker_provider_configuration = cls(
            host=host,
            network=network,
        )

        return docker_provider_configuration
