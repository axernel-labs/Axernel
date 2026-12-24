from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.attachment_input import AttachmentInput


T = TypeVar("T", bound="RunDataInputRequest")


@_attrs_define
class RunDataInputRequest:
    """
    Attributes:
        data (Any):
        attachments (list[AttachmentInput] | Unset):
    """

    data: Any
    attachments: list[AttachmentInput] | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        data = self.data

        attachments: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.attachments, Unset):
            attachments = []
            for attachments_item_data in self.attachments:
                attachments_item = attachments_item_data.to_dict()
                attachments.append(attachments_item)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "data": data,
            }
        )
        if attachments is not UNSET:
            field_dict["attachments"] = attachments

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.attachment_input import AttachmentInput  # noqa: PLC0415

        d = dict(src_dict)
        data = d.pop("data")

        _attachments = d.pop("attachments", UNSET)
        attachments: list[AttachmentInput] | Unset = UNSET
        if _attachments is not UNSET:
            attachments = []
            for attachments_item_data in _attachments:
                attachments_item = AttachmentInput.from_dict(attachments_item_data)

                attachments.append(attachments_item)

        run_data_input_request = cls(
            data=data,
            attachments=attachments,
        )

        return run_data_input_request
