from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.api_token import APIToken


T = TypeVar("T", bound="CreatedAPIToken")


@_attrs_define
class CreatedAPIToken:
    """
    Attributes:
        secret (str): Send as "Authorization: Bearer <secret>". Shown only once.
        token (APIToken):
    """

    secret: str
    token: APIToken

    def to_dict(self) -> dict[str, Any]:
        secret = self.secret

        token = self.token.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "secret": secret,
                "token": token,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.api_token import APIToken  # noqa: PLC0415

        d = dict(src_dict)
        secret = d.pop("secret")

        token = APIToken.from_dict(d.pop("token"))

        created_api_token = cls(
            secret=secret,
            token=token,
        )

        return created_api_token
