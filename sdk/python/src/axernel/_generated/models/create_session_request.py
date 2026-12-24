from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.attachment_input import AttachmentInput
    from ..models.create_session_request_secrets import CreateSessionRequestSecrets
    from ..models.mcp_credentials_input import MCPCredentialsInput
    from ..models.session_metadata import SessionMetadata


T = TypeVar("T", bound="CreateSessionRequest")


@_attrs_define
class CreateSessionRequest:
    """
    Attributes:
        agent_version_id (UUID): An agent version belonging to this project.
        attachments (list[AttachmentInput] | Unset): Files every run of the session can read. Fixed when the session is
            created.
        checkpoint_enabled (bool | Unset): Enable recovery checkpoints for this session. Defaults to true.
        compute_idle_timeout_minutes (int | Unset): Omit to inherit the provider idle timeout. Zero disables idle
            deletion; positive values override it.
        compute_provider_id (UUID | Unset): Optional provider selection. Defaults to the organisation default, then the
            platform default.
        mcp_credentials (list[MCPCredentialsInput] | Unset): Optional credential defaults for the agent's MCP
            connections.
        metadata (SessionMetadata | Unset): Application-defined metadata using only ASCII letters, digits, underscores,
            hyphens, and dots. Keys must be nonempty and at most 128 characters. Values also allow ASCII spaces, may be
            empty, and must not exceed 1024 characters. Spaces are preserved exactly.
        name (str | Unset): Optional display name. Generated when omitted or blank; does not need to be unique.
        secrets (CreateSessionRequestSecrets | Unset): Secret environment variables for this session, for example one
            end user's token. Each replaces the agent's secret for the same variable, or adds a new one. Agent code can read
            them. Stored encrypted, never returned, and deleted when the session closes.
    """

    agent_version_id: UUID
    attachments: list[AttachmentInput] | Unset = UNSET
    checkpoint_enabled: bool | Unset = UNSET
    compute_idle_timeout_minutes: int | Unset = UNSET
    compute_provider_id: UUID | Unset = UNSET
    mcp_credentials: list[MCPCredentialsInput] | Unset = UNSET
    metadata: SessionMetadata | Unset = UNSET
    name: str | Unset = UNSET
    secrets: CreateSessionRequestSecrets | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        agent_version_id = str(self.agent_version_id)

        attachments: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.attachments, Unset):
            attachments = []
            for attachments_item_data in self.attachments:
                attachments_item = attachments_item_data.to_dict()
                attachments.append(attachments_item)

        checkpoint_enabled = self.checkpoint_enabled

        compute_idle_timeout_minutes = self.compute_idle_timeout_minutes

        compute_provider_id: str | Unset = UNSET
        if not isinstance(self.compute_provider_id, Unset):
            compute_provider_id = str(self.compute_provider_id)

        mcp_credentials: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.mcp_credentials, Unset):
            mcp_credentials = []
            for mcp_credentials_item_data in self.mcp_credentials:
                mcp_credentials_item = mcp_credentials_item_data.to_dict()
                mcp_credentials.append(mcp_credentials_item)

        metadata: dict[str, Any] | Unset = UNSET
        if not isinstance(self.metadata, Unset):
            metadata = self.metadata.to_dict()

        name = self.name

        secrets: dict[str, Any] | Unset = UNSET
        if not isinstance(self.secrets, Unset):
            secrets = self.secrets.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "agentVersionId": agent_version_id,
            }
        )
        if attachments is not UNSET:
            field_dict["attachments"] = attachments
        if checkpoint_enabled is not UNSET:
            field_dict["checkpointEnabled"] = checkpoint_enabled
        if compute_idle_timeout_minutes is not UNSET:
            field_dict["computeIdleTimeoutMinutes"] = compute_idle_timeout_minutes
        if compute_provider_id is not UNSET:
            field_dict["computeProviderId"] = compute_provider_id
        if mcp_credentials is not UNSET:
            field_dict["mcpCredentials"] = mcp_credentials
        if metadata is not UNSET:
            field_dict["metadata"] = metadata
        if name is not UNSET:
            field_dict["name"] = name
        if secrets is not UNSET:
            field_dict["secrets"] = secrets

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.attachment_input import AttachmentInput  # noqa: PLC0415
        from ..models.create_session_request_secrets import CreateSessionRequestSecrets  # noqa: PLC0415
        from ..models.mcp_credentials_input import MCPCredentialsInput  # noqa: PLC0415
        from ..models.session_metadata import SessionMetadata  # noqa: PLC0415

        d = dict(src_dict)
        agent_version_id = UUID(d.pop("agentVersionId"))

        _attachments = d.pop("attachments", UNSET)
        attachments: list[AttachmentInput] | Unset = UNSET
        if _attachments is not UNSET:
            attachments = []
            for attachments_item_data in _attachments:
                attachments_item = AttachmentInput.from_dict(attachments_item_data)

                attachments.append(attachments_item)

        checkpoint_enabled = d.pop("checkpointEnabled", UNSET)

        compute_idle_timeout_minutes = d.pop("computeIdleTimeoutMinutes", UNSET)

        _compute_provider_id = d.pop("computeProviderId", UNSET)
        compute_provider_id: UUID | Unset
        if isinstance(_compute_provider_id, Unset):
            compute_provider_id = UNSET
        else:
            compute_provider_id = UUID(_compute_provider_id)

        _mcp_credentials = d.pop("mcpCredentials", UNSET)
        mcp_credentials: list[MCPCredentialsInput] | Unset = UNSET
        if _mcp_credentials is not UNSET:
            mcp_credentials = []
            for mcp_credentials_item_data in _mcp_credentials:
                mcp_credentials_item = MCPCredentialsInput.from_dict(mcp_credentials_item_data)

                mcp_credentials.append(mcp_credentials_item)

        _metadata = d.pop("metadata", UNSET)
        metadata: SessionMetadata | Unset
        if isinstance(_metadata, Unset):
            metadata = UNSET
        else:
            metadata = SessionMetadata.from_dict(_metadata)

        name = d.pop("name", UNSET)

        _secrets = d.pop("secrets", UNSET)
        secrets: CreateSessionRequestSecrets | Unset
        if isinstance(_secrets, Unset):
            secrets = UNSET
        else:
            secrets = CreateSessionRequestSecrets.from_dict(_secrets)

        create_session_request = cls(
            agent_version_id=agent_version_id,
            attachments=attachments,
            checkpoint_enabled=checkpoint_enabled,
            compute_idle_timeout_minutes=compute_idle_timeout_minutes,
            compute_provider_id=compute_provider_id,
            mcp_credentials=mcp_credentials,
            metadata=metadata,
            name=name,
            secrets=secrets,
        )

        return create_session_request
