from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar, cast
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="MCPOAuthConfiguration")


@_attrs_define
class MCPOAuthConfiguration:
    """Optional OAuth application settings; omitted values use supported gateway discovery.

    Attributes:
        authorization_url (str | Unset):
        client_id (str | Unset):
        client_secret_id (UUID | Unset): Existing internal secret in this organisation containing client_secret.
            Requires clientId.
        scopes (list[str] | Unset):
        token_url (str | Unset):
    """

    authorization_url: str | Unset = UNSET
    client_id: str | Unset = UNSET
    client_secret_id: UUID | Unset = UNSET
    scopes: list[str] | Unset = UNSET
    token_url: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        authorization_url = self.authorization_url

        client_id = self.client_id

        client_secret_id: str | Unset = UNSET
        if not isinstance(self.client_secret_id, Unset):
            client_secret_id = str(self.client_secret_id)

        scopes: list[str] | Unset = UNSET
        if not isinstance(self.scopes, Unset):
            scopes = self.scopes

        token_url = self.token_url

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if authorization_url is not UNSET:
            field_dict["authorizationUrl"] = authorization_url
        if client_id is not UNSET:
            field_dict["clientId"] = client_id
        if client_secret_id is not UNSET:
            field_dict["clientSecretId"] = client_secret_id
        if scopes is not UNSET:
            field_dict["scopes"] = scopes
        if token_url is not UNSET:
            field_dict["tokenUrl"] = token_url

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        authorization_url = d.pop("authorizationUrl", UNSET)

        client_id = d.pop("clientId", UNSET)

        _client_secret_id = d.pop("clientSecretId", UNSET)
        client_secret_id: UUID | Unset
        if isinstance(_client_secret_id, Unset):
            client_secret_id = UNSET
        else:
            client_secret_id = UUID(_client_secret_id)

        scopes = cast(list[str], d.pop("scopes", UNSET))

        token_url = d.pop("tokenUrl", UNSET)

        mcpo_auth_configuration = cls(
            authorization_url=authorization_url,
            client_id=client_id,
            client_secret_id=client_secret_id,
            scopes=scopes,
            token_url=token_url,
        )

        return mcpo_auth_configuration
