from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.docker_provider_configuration import DockerProviderConfiguration
    from ..models.modal_provider_configuration import ModalProviderConfiguration
    from ..models.open_sandbox_provider_configuration import OpenSandboxProviderConfiguration


T = TypeVar("T", bound="ComputeProviderConfiguration")


@_attrs_define
class ComputeProviderConfiguration:
    """Configuration matching the provider type.

    Attributes:
        docker (DockerProviderConfiguration | Unset):
        modal (ModalProviderConfiguration | Unset):
        opensandbox (OpenSandboxProviderConfiguration | Unset):
    """

    docker: DockerProviderConfiguration | Unset = UNSET
    modal: ModalProviderConfiguration | Unset = UNSET
    opensandbox: OpenSandboxProviderConfiguration | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        docker: dict[str, Any] | Unset = UNSET
        if not isinstance(self.docker, Unset):
            docker = self.docker.to_dict()

        modal: dict[str, Any] | Unset = UNSET
        if not isinstance(self.modal, Unset):
            modal = self.modal.to_dict()

        opensandbox: dict[str, Any] | Unset = UNSET
        if not isinstance(self.opensandbox, Unset):
            opensandbox = self.opensandbox.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if docker is not UNSET:
            field_dict["docker"] = docker
        if modal is not UNSET:
            field_dict["modal"] = modal
        if opensandbox is not UNSET:
            field_dict["opensandbox"] = opensandbox

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.docker_provider_configuration import DockerProviderConfiguration  # noqa: PLC0415
        from ..models.modal_provider_configuration import ModalProviderConfiguration  # noqa: PLC0415
        from ..models.open_sandbox_provider_configuration import OpenSandboxProviderConfiguration  # noqa: PLC0415

        d = dict(src_dict)
        _docker = d.pop("docker", UNSET)
        docker: DockerProviderConfiguration | Unset
        if isinstance(_docker, Unset):
            docker = UNSET
        else:
            docker = DockerProviderConfiguration.from_dict(_docker)

        _modal = d.pop("modal", UNSET)
        modal: ModalProviderConfiguration | Unset
        if isinstance(_modal, Unset):
            modal = UNSET
        else:
            modal = ModalProviderConfiguration.from_dict(_modal)

        _opensandbox = d.pop("opensandbox", UNSET)
        opensandbox: OpenSandboxProviderConfiguration | Unset
        if isinstance(_opensandbox, Unset):
            opensandbox = UNSET
        else:
            opensandbox = OpenSandboxProviderConfiguration.from_dict(_opensandbox)

        compute_provider_configuration = cls(
            docker=docker,
            modal=modal,
            opensandbox=opensandbox,
        )

        return compute_provider_configuration
