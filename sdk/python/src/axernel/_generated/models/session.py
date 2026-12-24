from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar
from uuid import UUID

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.attachment import Attachment
    from ..models.session_mcp_default import SessionMCPDefault
    from ..models.session_metadata import SessionMetadata
    from ..models.session_required_action import SessionRequiredAction


T = TypeVar("T", bound="Session")


@_attrs_define
class Session:
    """
    Attributes:
        agent_id (UUID): The agent whose version this session runs.
        agent_version_id (UUID): The agent version pinned when the session was created.
        attachments (list[Attachment]): Files every run of the session can read.
        checkpoint_enabled (bool):
        compute_provider_id (UUID): Provider selected when the session was created.
        created_at (datetime.datetime):
        id (UUID):
        metadata (SessionMetadata): Application-defined metadata using only ASCII letters, digits, underscores, hyphens,
            and dots. Keys must be nonempty and at most 128 characters. Values also allow ASCII spaces, may be empty, and
            must not exceed 1024 characters. Spaces are preserved exactly.
        name (str): Caller-supplied or generated display name.
        project_id (UUID):
        required_actions (list[SessionRequiredAction]): What the client must do before the session can continue. Empty
            unless state is requires_action.
        state (str): Computed from the latest run. Known values are listed in SessionState; more may be added. idle: no
            runs yet, or the latest run finished, including failed and cancelled runs. running: the latest run has not
            finished. requires_action: see requiredActions. closed: the session was closed.
        updated_at (datetime.datetime):
        closed_at (datetime.datetime | Unset): When the session was closed. New runs are rejected with 409
            session_closed. Omitted while open.
        compute_idle_timeout_minutes (int | Unset): Resolved idle timeout for this session. Zero disables idle deletion;
            omitted when no timeout is configured.
        latest_run_id (UUID | Unset): The session's most recent run. Omitted before the first run.
        mcp_defaults (list[SessionMCPDefault] | Unset): Default MCP credentials for this session. Returned by
            getSession. Empty when no defaults are configured.
    """

    agent_id: UUID
    agent_version_id: UUID
    attachments: list[Attachment]
    checkpoint_enabled: bool
    compute_provider_id: UUID
    created_at: datetime.datetime
    id: UUID
    metadata: SessionMetadata
    name: str
    project_id: UUID
    required_actions: list[SessionRequiredAction]
    state: str
    updated_at: datetime.datetime
    closed_at: datetime.datetime | Unset = UNSET
    compute_idle_timeout_minutes: int | Unset = UNSET
    latest_run_id: UUID | Unset = UNSET
    mcp_defaults: list[SessionMCPDefault] | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        agent_id = str(self.agent_id)

        agent_version_id = str(self.agent_version_id)

        attachments = []
        for attachments_item_data in self.attachments:
            attachments_item = attachments_item_data.to_dict()
            attachments.append(attachments_item)

        checkpoint_enabled = self.checkpoint_enabled

        compute_provider_id = str(self.compute_provider_id)

        created_at = self.created_at.isoformat()

        id = str(self.id)

        metadata = self.metadata.to_dict()

        name = self.name

        project_id = str(self.project_id)

        required_actions = []
        for required_actions_item_data in self.required_actions:
            required_actions_item = required_actions_item_data.to_dict()
            required_actions.append(required_actions_item)

        state = self.state

        updated_at = self.updated_at.isoformat()

        closed_at: str | Unset = UNSET
        if not isinstance(self.closed_at, Unset):
            closed_at = self.closed_at.isoformat()

        compute_idle_timeout_minutes = self.compute_idle_timeout_minutes

        latest_run_id: str | Unset = UNSET
        if not isinstance(self.latest_run_id, Unset):
            latest_run_id = str(self.latest_run_id)

        mcp_defaults: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.mcp_defaults, Unset):
            mcp_defaults = []
            for mcp_defaults_item_data in self.mcp_defaults:
                mcp_defaults_item = mcp_defaults_item_data.to_dict()
                mcp_defaults.append(mcp_defaults_item)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "agentId": agent_id,
                "agentVersionId": agent_version_id,
                "attachments": attachments,
                "checkpointEnabled": checkpoint_enabled,
                "computeProviderId": compute_provider_id,
                "createdAt": created_at,
                "id": id,
                "metadata": metadata,
                "name": name,
                "projectId": project_id,
                "requiredActions": required_actions,
                "state": state,
                "updatedAt": updated_at,
            }
        )
        if closed_at is not UNSET:
            field_dict["closedAt"] = closed_at
        if compute_idle_timeout_minutes is not UNSET:
            field_dict["computeIdleTimeoutMinutes"] = compute_idle_timeout_minutes
        if latest_run_id is not UNSET:
            field_dict["latestRunId"] = latest_run_id
        if mcp_defaults is not UNSET:
            field_dict["mcpDefaults"] = mcp_defaults

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.attachment import Attachment  # noqa: PLC0415
        from ..models.session_mcp_default import SessionMCPDefault  # noqa: PLC0415
        from ..models.session_metadata import SessionMetadata  # noqa: PLC0415
        from ..models.session_required_action import SessionRequiredAction  # noqa: PLC0415

        d = dict(src_dict)
        agent_id = UUID(d.pop("agentId"))

        agent_version_id = UUID(d.pop("agentVersionId"))

        attachments = []
        _attachments = d.pop("attachments")
        for attachments_item_data in _attachments:
            attachments_item = Attachment.from_dict(attachments_item_data)

            attachments.append(attachments_item)

        checkpoint_enabled = d.pop("checkpointEnabled")

        compute_provider_id = UUID(d.pop("computeProviderId"))

        created_at = datetime.datetime.fromisoformat(d.pop("createdAt"))

        id = UUID(d.pop("id"))

        metadata = SessionMetadata.from_dict(d.pop("metadata"))

        name = d.pop("name")

        project_id = UUID(d.pop("projectId"))

        required_actions = []
        _required_actions = d.pop("requiredActions")
        for required_actions_item_data in _required_actions:
            required_actions_item = SessionRequiredAction.from_dict(required_actions_item_data)

            required_actions.append(required_actions_item)

        state = d.pop("state")

        updated_at = datetime.datetime.fromisoformat(d.pop("updatedAt"))

        _closed_at = d.pop("closedAt", UNSET)
        closed_at: datetime.datetime | Unset
        if isinstance(_closed_at, Unset):
            closed_at = UNSET
        else:
            closed_at = datetime.datetime.fromisoformat(_closed_at)

        compute_idle_timeout_minutes = d.pop("computeIdleTimeoutMinutes", UNSET)

        _latest_run_id = d.pop("latestRunId", UNSET)
        latest_run_id: UUID | Unset
        if isinstance(_latest_run_id, Unset):
            latest_run_id = UNSET
        else:
            latest_run_id = UUID(_latest_run_id)

        _mcp_defaults = d.pop("mcpDefaults", UNSET)
        mcp_defaults: list[SessionMCPDefault] | Unset = UNSET
        if _mcp_defaults is not UNSET:
            mcp_defaults = []
            for mcp_defaults_item_data in _mcp_defaults:
                mcp_defaults_item = SessionMCPDefault.from_dict(mcp_defaults_item_data)

                mcp_defaults.append(mcp_defaults_item)

        session = cls(
            agent_id=agent_id,
            agent_version_id=agent_version_id,
            attachments=attachments,
            checkpoint_enabled=checkpoint_enabled,
            compute_provider_id=compute_provider_id,
            created_at=created_at,
            id=id,
            metadata=metadata,
            name=name,
            project_id=project_id,
            required_actions=required_actions,
            state=state,
            updated_at=updated_at,
            closed_at=closed_at,
            compute_idle_timeout_minutes=compute_idle_timeout_minutes,
            latest_run_id=latest_run_id,
            mcp_defaults=mcp_defaults,
        )

        return session
