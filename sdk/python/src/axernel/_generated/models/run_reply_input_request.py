from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.attachment_input import AttachmentInput
    from ..models.run_reply import RunReply


T = TypeVar("T", bound="RunReplyInputRequest")


@_attrs_define
class RunReplyInputRequest:
    """
    Attributes:
        reply (RunReply):
        attachments (list[AttachmentInput] | Unset):
    """

    reply: RunReply
    attachments: list[AttachmentInput] | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        reply = self.reply.to_dict()

        attachments: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.attachments, Unset):
            attachments = []
            for attachments_item_data in self.attachments:
                attachments_item = attachments_item_data.to_dict()
                attachments.append(attachments_item)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "reply": reply,
            }
        )
        if attachments is not UNSET:
            field_dict["attachments"] = attachments

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.attachment_input import AttachmentInput  # noqa: PLC0415
        from ..models.run_reply import RunReply  # noqa: PLC0415

        d = dict(src_dict)
        reply = RunReply.from_dict(d.pop("reply"))

        _attachments = d.pop("attachments", UNSET)
        attachments: list[AttachmentInput] | Unset = UNSET
        if _attachments is not UNSET:
            attachments = []
            for attachments_item_data in _attachments:
                attachments_item = AttachmentInput.from_dict(attachments_item_data)

                attachments.append(attachments_item)

        run_reply_input_request = cls(
            reply=reply,
            attachments=attachments,
        )

        return run_reply_input_request
