from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

if TYPE_CHECKING:
    from ..models.replace_mcp_authorization_headers_request_headers import (
        ReplaceMCPAuthorizationHeadersRequestHeaders,
    )


T = TypeVar("T", bound="ReplaceMCPAuthorizationHeadersRequest")


@_attrs_define
class ReplaceMCPAuthorizationHeadersRequest:
    """
    Attributes:
        headers (ReplaceMCPAuthorizationHeadersRequestHeaders): Complete replacement for the stored headers.
    """

    headers: ReplaceMCPAuthorizationHeadersRequestHeaders

    def to_dict(self) -> dict[str, Any]:
        headers = self.headers.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "headers": headers,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.replace_mcp_authorization_headers_request_headers import (
            ReplaceMCPAuthorizationHeadersRequestHeaders,  # noqa: PLC0415
        )

        d = dict(src_dict)
        headers = ReplaceMCPAuthorizationHeadersRequestHeaders.from_dict(d.pop("headers"))

        replace_mcp_authorization_headers_request = cls(
            headers=headers,
        )

        return replace_mcp_authorization_headers_request
