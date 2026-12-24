from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.session_input_request import SessionInputRequest


T = TypeVar("T", bound="SessionRequiredAction")


@_attrs_define
class SessionRequiredAction:
    """
    Attributes:
        type_ (str): Which action is needed; its details are in the field of the same name. Known values are listed in
            SessionRequiredActionType; more may be added, so skip types you do not know.
        input_request (SessionInputRequest | Unset):
    """

    type_: str
    input_request: SessionInputRequest | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        type_ = self.type_

        input_request: dict[str, Any] | Unset = UNSET
        if not isinstance(self.input_request, Unset):
            input_request = self.input_request.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "type": type_,
            }
        )
        if input_request is not UNSET:
            field_dict["inputRequest"] = input_request

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.session_input_request import SessionInputRequest  # noqa: PLC0415

        d = dict(src_dict)
        type_ = d.pop("type")

        _input_request = d.pop("inputRequest", UNSET)
        input_request: SessionInputRequest | Unset
        if isinstance(_input_request, Unset):
            input_request = UNSET
        else:
            input_request = SessionInputRequest.from_dict(_input_request)

        session_required_action = cls(
            type_=type_,
            input_request=input_request,
        )

        return session_required_action
