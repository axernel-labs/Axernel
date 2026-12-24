from enum import StrEnum


class OrganisationRole(StrEnum):
    ORGANISATION_ROLE_ADMIN = "admin"
    ORGANISATION_ROLE_MEMBER = "member"

    def __str__(self) -> str:
        return str(self.value)
