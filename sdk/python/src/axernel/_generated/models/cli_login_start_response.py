from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="CLILoginStartResponse")


@_attrs_define
class CLILoginStartResponse:
    """
    Attributes:
        device_code (str): Private code the CLI uses to exchange the approval.
        expires_in (int): Seconds until the login request expires.
        poll_interval (int): Minimum seconds between exchange requests.
        user_code (str): Short code to enter in the browser.
        verification_path (str): Path on this server to open in the browser.
    """

    device_code: str
    expires_in: int
    poll_interval: int
    user_code: str
    verification_path: str

    def to_dict(self) -> dict[str, Any]:
        device_code = self.device_code

        expires_in = self.expires_in

        poll_interval = self.poll_interval

        user_code = self.user_code

        verification_path = self.verification_path

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "deviceCode": device_code,
                "expiresIn": expires_in,
                "pollInterval": poll_interval,
                "userCode": user_code,
                "verificationPath": verification_path,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        device_code = d.pop("deviceCode")

        expires_in = d.pop("expiresIn")

        poll_interval = d.pop("pollInterval")

        user_code = d.pop("userCode")

        verification_path = d.pop("verificationPath")

        cli_login_start_response = cls(
            device_code=device_code,
            expires_in=expires_in,
            poll_interval=poll_interval,
            user_code=user_code,
            verification_path=verification_path,
        )

        return cli_login_start_response
