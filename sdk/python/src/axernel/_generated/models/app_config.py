from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

T = TypeVar("T", bound="AppConfig")


@_attrs_define
class AppConfig:
    """
    Attributes:
        github_sign_in_enabled (bool): True when the server is configured for GitHub sign-in.
        signup_enabled (bool): True when anyone may create an account and organisation.
    """

    github_sign_in_enabled: bool
    signup_enabled: bool

    def to_dict(self) -> dict[str, Any]:
        github_sign_in_enabled = self.github_sign_in_enabled

        signup_enabled = self.signup_enabled

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "githubSignInEnabled": github_sign_in_enabled,
                "signupEnabled": signup_enabled,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        github_sign_in_enabled = d.pop("githubSignInEnabled")

        signup_enabled = d.pop("signupEnabled")

        app_config = cls(
            github_sign_in_enabled=github_sign_in_enabled,
            signup_enabled=signup_enabled,
        )

        return app_config
