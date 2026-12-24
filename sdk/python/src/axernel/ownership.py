from enum import StrEnum
from typing import Literal


class ResourceOwner(StrEnum):
    PLATFORM = "platform"
    ORGANISATION = "organisation"
    PROJECT = "project"


OrganisationResourceOwner = Literal[ResourceOwner.PLATFORM, ResourceOwner.ORGANISATION]
ProjectResourceOwner = Literal[ResourceOwner.PLATFORM, ResourceOwner.PROJECT]


def organisation_resource_owner(value: str) -> OrganisationResourceOwner:
    owner = ResourceOwner(value)
    if owner is ResourceOwner.PROJECT:
        raise ValueError("An organisation resource cannot belong to a project.")
    return owner


def project_resource_owner(value: str) -> ProjectResourceOwner:
    owner = ResourceOwner(value)
    if owner is ResourceOwner.ORGANISATION:
        raise ValueError("A project resource cannot belong to an organisation.")
    return owner
