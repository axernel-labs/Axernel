from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.mcp_credentials_input import MCPCredentialsInput
    from ..models.run_data_input_request import RunDataInputRequest
    from ..models.run_reply_input_request import RunReplyInputRequest


T = TypeVar("T", bound="CreateRunRequest")


@_attrs_define
class CreateRunRequest:
    """
    Attributes:
        input_ (RunDataInputRequest | RunReplyInputRequest):
        mcp_credentials (list[MCPCredentialsInput] | Unset): Overrides session credentials for the named MCP
            connections.
        replace_pending_input (bool | Unset): Start a new task while the session is waiting for a reply (state
            requires_action); the pending question is dropped. Not allowed with a reply.
        timeout_minutes (int | Unset): Defaults to the agent version's timeout.
    """

    input_: RunDataInputRequest | RunReplyInputRequest
    mcp_credentials: list[MCPCredentialsInput] | Unset = UNSET
    replace_pending_input: bool | Unset = UNSET
    timeout_minutes: int | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        from ..models.run_data_input_request import RunDataInputRequest  # noqa: PLC0415

        input_: dict[str, Any]
        if isinstance(self.input_, RunDataInputRequest):
            input_ = self.input_.to_dict()
        else:
            input_ = self.input_.to_dict()

        mcp_credentials: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.mcp_credentials, Unset):
            mcp_credentials = []
            for mcp_credentials_item_data in self.mcp_credentials:
                mcp_credentials_item = mcp_credentials_item_data.to_dict()
                mcp_credentials.append(mcp_credentials_item)

        replace_pending_input = self.replace_pending_input

        timeout_minutes = self.timeout_minutes

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "input": input_,
            }
        )
        if mcp_credentials is not UNSET:
            field_dict["mcpCredentials"] = mcp_credentials
        if replace_pending_input is not UNSET:
            field_dict["replacePendingInput"] = replace_pending_input
        if timeout_minutes is not UNSET:
            field_dict["timeoutMinutes"] = timeout_minutes

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.mcp_credentials_input import MCPCredentialsInput  # noqa: PLC0415
        from ..models.run_data_input_request import RunDataInputRequest  # noqa: PLC0415
        from ..models.run_reply_input_request import RunReplyInputRequest  # noqa: PLC0415

        d = dict(src_dict)

        def _parse_input_(data: object) -> RunDataInputRequest | RunReplyInputRequest:
            try:
                if not isinstance(data, dict):
                    raise TypeError()
                componentsschemas_run_input_request_type_0 = RunDataInputRequest.from_dict(data)

                return componentsschemas_run_input_request_type_0
            except (TypeError, ValueError, AttributeError, KeyError):
                pass
            if not isinstance(data, dict):
                raise TypeError()
            componentsschemas_run_input_request_type_1 = RunReplyInputRequest.from_dict(data)

            return componentsschemas_run_input_request_type_1

        input_ = _parse_input_(d.pop("input"))

        _mcp_credentials = d.pop("mcpCredentials", UNSET)
        mcp_credentials: list[MCPCredentialsInput] | Unset = UNSET
        if _mcp_credentials is not UNSET:
            mcp_credentials = []
            for mcp_credentials_item_data in _mcp_credentials:
                mcp_credentials_item = MCPCredentialsInput.from_dict(mcp_credentials_item_data)

                mcp_credentials.append(mcp_credentials_item)

        replace_pending_input = d.pop("replacePendingInput", UNSET)

        timeout_minutes = d.pop("timeoutMinutes", UNSET)

        create_run_request = cls(
            input_=input_,
            mcp_credentials=mcp_credentials,
            replace_pending_input=replace_pending_input,
            timeout_minutes=timeout_minutes,
        )

        return create_run_request
