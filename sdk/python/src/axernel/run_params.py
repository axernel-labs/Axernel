from collections.abc import Mapping, Sequence
from typing import Literal, Protocol, TypedDict, runtime_checkable
from uuid import UUID

from ._generated import models as api
from .session_params import Attachment, MCPCredentials, attachment_input, credential_input


class RunOptions(TypedDict, total=False):
    attachments: Sequence[Attachment]
    mcp_credentials: Sequence[MCPCredentials]
    timeout_minutes: int
    idempotency_key: str


@runtime_checkable
class _InputModel(Protocol):
    def model_dump(self, *, mode: Literal["json"], by_alias: bool) -> object: ...


def task_input(value: object) -> api.RunDataInputRequest:
    if isinstance(value, _InputModel):
        value = value.model_dump(mode="json", by_alias=True)
    return api.RunDataInputRequest(data=value)


def reply_input(run_id: UUID, answers: Mapping[str, str]) -> api.RunReplyInputRequest:
    reply = api.RunReply(
        to_run_id=run_id,
        answers=[
            api.RunReplyAnswer(question_id=key, value=value)
            for key, value in sorted(answers.items())
        ],
    )
    return api.RunReplyInputRequest(reply=reply)


def create_request(
    task: api.RunDataInputRequest | api.RunReplyInputRequest,
    options: RunOptions,
    replace_pending_input: bool = False,
) -> api.CreateRunRequest:
    if attachments := options.get("attachments"):
        task.attachments = [attachment_input(item) for item in attachments]
    request = api.CreateRunRequest(input_=task)
    if credentials := options.get("mcp_credentials"):
        request.mcp_credentials = [credential_input(item) for item in credentials]
    if "timeout_minutes" in options:
        request.timeout_minutes = options["timeout_minutes"]
    if replace_pending_input:
        request.replace_pending_input = True
    return request
