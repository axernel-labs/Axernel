from dataclasses import dataclass, field
from enum import StrEnum
from uuid import UUID

from ._generated import models as api


class SessionState(StrEnum):
    IDLE = "idle"
    RUNNING = "running"
    REQUIRES_ACTION = "requires_action"
    CLOSED = "closed"


@dataclass(kw_only=True)
class Attachment:
    file_id: UUID | str
    description: str | None = None


@dataclass(kw_only=True)
class MCPCredentials:
    connection_name: str
    authorization_id: UUID | str | None = None
    headers: dict[str, str] | None = field(default=None, repr=False)


@dataclass(kw_only=True)
class SessionParams:
    agent_id: UUID | str | None = None
    agent_version_id: UUID | str | None = None
    name: str | None = None
    metadata: dict[str, str] = field(default_factory=dict)
    compute_provider: str | None = None
    compute_provider_id: UUID | str | None = None
    compute_idle_timeout_minutes: int | None = None
    checkpoint_enabled: bool | None = None
    mcp_credentials: list[MCPCredentials] = field(default_factory=list)
    attachments: list[Attachment] = field(default_factory=list)
    secrets: dict[str, str] = field(default_factory=dict, repr=False)


@dataclass(kw_only=True)
class SessionFilter:
    agent_id: UUID | str | None = None
    states: list[SessionState] = field(default_factory=list)
    metadata: dict[str, str] = field(default_factory=dict)
    name_contains: str | None = None
    newest_first: bool = False


def attachment_input(item: Attachment) -> api.AttachmentInput:
    attachment = api.AttachmentInput(file_id=UUID(str(item.file_id)))
    if item.description is not None:
        attachment.description = item.description
    return attachment


def credential_input(item: MCPCredentials) -> api.MCPCredentialsInput:
    if (item.authorization_id is None) == (item.headers is None):
        raise ValueError("Provide either authorization_id or headers for an MCP connection.")
    credential = api.MCPCredentialsInput(connection_name=item.connection_name)
    if item.authorization_id is not None:
        credential.authorization_id = UUID(str(item.authorization_id))
    if item.headers is not None:
        credential.headers = api.MCPCredentialsInputHeaders.from_dict(item.headers)
    return credential


def create_request(
    params: SessionParams, version_id: UUID, provider_id: UUID | str | None
) -> api.CreateSessionRequest:
    request = api.CreateSessionRequest(agent_version_id=version_id)
    if provider_id is not None:
        request.compute_provider_id = UUID(str(provider_id))
    if params.name is not None:
        request.name = params.name
    if params.metadata:
        request.metadata = api.SessionMetadata.from_dict(params.metadata)
    if params.compute_idle_timeout_minutes is not None:
        request.compute_idle_timeout_minutes = params.compute_idle_timeout_minutes
    if params.checkpoint_enabled is not None:
        request.checkpoint_enabled = params.checkpoint_enabled
    if params.attachments:
        request.attachments = [attachment_input(item) for item in params.attachments]
    if params.mcp_credentials:
        request.mcp_credentials = [credential_input(item) for item in params.mcp_credentials]
    if params.secrets:
        request.secrets = api.CreateSessionRequestSecrets.from_dict(params.secrets)
    return request


def list_query(filters: SessionFilter) -> dict[str, str]:
    query = {}
    if filters.agent_id is not None:
        query["agentId"] = str(filters.agent_id)
    if filters.states:
        query["state"] = ",".join(filters.states)
    if filters.metadata:
        query["metadataSelector"] = ",".join(
            f"{key}={value}" for key, value in sorted(filters.metadata.items())
        )
    if filters.name_contains:
        query["search"] = filters.name_contains
    if filters.newest_first:
        query["sort"] = "newest"
    return query
