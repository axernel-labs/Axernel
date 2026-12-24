from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.cli_login_scope import CLILoginScope


T = TypeVar("T", bound="ApproveCLILoginRequest")


@_attrs_define
class ApproveCLILoginRequest:
    """
    Attributes:
        scope (CLILoginScope):
        user_code (str):
    """

    scope: CLILoginScope
    user_code: str

    def to_dict(self) -> dict[str, Any]:
        scope = self.scope.to_dict()

        user_code = self.user_code

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "scope": scope,
                "userCode": user_code,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.cli_login_scope import CLILoginScope  # noqa: PLC0415

        d = dict(src_dict)
        scope = CLILoginScope.from_dict(d.pop("scope"))

        user_code = d.pop("userCode")

        approve_cli_login_request = cls(
            scope=scope,
            user_code=user_code,
        )

        return approve_cli_login_request
