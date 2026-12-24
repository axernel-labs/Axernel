from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.user import User


T = TypeVar("T", bound="SignedInUser")


@_attrs_define
class SignedInUser:
    """
    Attributes:
        access_token (str): Signed JWT for the Authorization header. Valid for one hour.
        access_token_expires_at (datetime.datetime):
        refresh_token (str): Single-use credential for obtaining a new access token. Valid for 30 days.
        refresh_token_expires_at (datetime.datetime):
        user (User):
    """

    access_token: str
    access_token_expires_at: datetime.datetime
    refresh_token: str
    refresh_token_expires_at: datetime.datetime
    user: User

    def to_dict(self) -> dict[str, Any]:
        access_token = self.access_token

        access_token_expires_at = self.access_token_expires_at.isoformat()

        refresh_token = self.refresh_token

        refresh_token_expires_at = self.refresh_token_expires_at.isoformat()

        user = self.user.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "accessToken": access_token,
                "accessTokenExpiresAt": access_token_expires_at,
                "refreshToken": refresh_token,
                "refreshTokenExpiresAt": refresh_token_expires_at,
                "user": user,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.user import User  # noqa: PLC0415

        d = dict(src_dict)
        access_token = d.pop("accessToken")

        access_token_expires_at = datetime.datetime.fromisoformat(d.pop("accessTokenExpiresAt"))

        refresh_token = d.pop("refreshToken")

        refresh_token_expires_at = datetime.datetime.fromisoformat(d.pop("refreshTokenExpiresAt"))

        user = User.from_dict(d.pop("user"))

        signed_in_user = cls(
            access_token=access_token,
            access_token_expires_at=access_token_expires_at,
            refresh_token=refresh_token,
            refresh_token_expires_at=refresh_token_expires_at,
            user=user,
        )

        return signed_in_user
