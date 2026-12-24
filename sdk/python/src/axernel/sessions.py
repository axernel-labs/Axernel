from __future__ import annotations

from collections.abc import AsyncIterator, Iterator
from dataclasses import dataclass
from typing import TypeVar
from uuid import UUID

from ._generated import models as api
from ._generated.api.sessions import close_session, create_session, get_session
from ._generated.client import Client
from ._generated.types import Unset
from ._pagination import paginate, paginate_async
from .agents import Agents, AsyncAgents
from .compute_providers import AsyncComputeProviders, ComputeProviders
from .run_data import RunQuestion
from .runs import AsyncRuns, Runs
from .session_params import SessionFilter, SessionParams, create_request, list_query


@dataclass(frozen=True)
class SessionMCPDefault:
    connection_id: UUID
    authorization_id: UUID | None


@dataclass(frozen=True)
class SessionAttachment:
    file_id: UUID
    name: str
    media_type: str
    description: str | None


@dataclass(frozen=True)
class SessionInputRequest:
    run_id: UUID
    questions: list[RunQuestion]


@dataclass(frozen=True)
class SessionRequiredAction:
    type: str
    input_request: SessionInputRequest | None


T = TypeVar("T")


def _optional(value: T | Unset) -> T | None:
    return None if isinstance(value, Unset) else value


def _action(action: api.SessionRequiredAction) -> SessionRequiredAction:
    request = action.input_request
    if isinstance(request, Unset):
        return SessionRequiredAction(action.type_, None)
    questions = [RunQuestion(q.id, q.prompt) for q in request.questions]
    return SessionRequiredAction(action.type_, SessionInputRequest(request.run_id, questions))


class _SessionData:
    def __init__(self, data: api.Session | api.APIError | None) -> None:
        if not isinstance(data, api.Session):
            raise RuntimeError("Axernel returned an unexpected session response.")
        self.id = data.id
        self.project_id = data.project_id
        self.name = data.name
        self.state = data.state
        self.agent_id = data.agent_id
        self.agent_version_id = data.agent_version_id
        self.latest_run_id = _optional(data.latest_run_id)
        self.metadata = dict(data.metadata.additional_properties)
        self.compute_provider_id = data.compute_provider_id
        self.compute_idle_timeout_minutes = _optional(data.compute_idle_timeout_minutes)
        self.checkpoint_enabled = data.checkpoint_enabled
        self.created_at = data.created_at
        self.updated_at = data.updated_at
        self.closed_at = _optional(data.closed_at)
        self.attachments = [
            SessionAttachment(item.file_id, item.name, item.media_type, _optional(item.description))
            for item in data.attachments
        ]
        self.required_actions = [_action(action) for action in data.required_actions]
        self.mcp_defaults = (
            None
            if isinstance(data.mcp_defaults, Unset)
            else [
                SessionMCPDefault(item.connection_id, _optional(item.authorization_id))
                for item in data.mcp_defaults
            ]
        )


class Session(_SessionData):
    def __init__(self, data: api.Session | api.APIError | None, sessions: Sessions) -> None:
        super().__init__(data)
        self._sessions = sessions
        self.runs = Runs(sessions._client, sessions._project_id, self.id)

    def close(self) -> Session:
        """Close this session permanently and return its final state."""
        return self._sessions.close(self.id)


class AsyncSession(_SessionData):
    def __init__(self, data: api.Session | api.APIError | None, sessions: AsyncSessions) -> None:
        super().__init__(data)
        self._sessions = sessions
        self.runs = AsyncRuns(sessions._client, sessions._project_id, self.id)

    async def close(self) -> AsyncSession:
        """Close this session permanently and return its final state."""
        return await self._sessions.close(self.id)


class Sessions:
    def __init__(
        self, client: Client, project_id: UUID, agents: Agents, providers: ComputeProviders
    ) -> None:
        self._client = client
        self._project_id = project_id
        self._agents = agents
        self._providers = providers

    def create(self, params: SessionParams) -> Session:
        if params.agent_id is not None and params.agent_version_id is None:
            agent = self._agents.get(params.agent_id)
            version_id = agent.current_version.id
        elif params.agent_version_id is not None and params.agent_id is None:
            version_id = UUID(str(params.agent_version_id))
        else:
            raise ValueError("Provide either agent_id or agent_version_id.")

        provider_id = params.compute_provider_id
        if params.compute_provider:
            provider = self._providers.find(params.compute_provider)
            provider_id = provider.id

        body = create_request(params, version_id, provider_id)
        result = create_session.sync(self._project_id, client=self._client, body=body)
        return Session(result, self)

    def get(self, session_id: UUID | str) -> Session:
        if isinstance(session_id, str):
            session_id = UUID(session_id)
        result = get_session.sync(self._project_id, session_id, client=self._client)
        return Session(result, self)

    def list(self, filters: SessionFilter | None = None) -> Iterator[Session]:
        query = list_query(filters or SessionFilter())
        client = self._client.get_httpx_client()

        def fetch(page: int, size: int) -> api.SessionList:
            response = client.get(
                f"/api/v1/projects/{self._project_id}/sessions",
                params={**query, "page": page, "page_size": size},
            )
            return api.SessionList.from_dict(response.json())

        for item in paginate(fetch):
            yield Session(item, self)

    def close(self, session_id: UUID | str) -> Session:
        if isinstance(session_id, str):
            session_id = UUID(session_id)
        result = close_session.sync(self._project_id, session_id, client=self._client)
        return Session(result, self)


class AsyncSessions:
    def __init__(
        self,
        client: Client,
        project_id: UUID,
        agents: AsyncAgents,
        providers: AsyncComputeProviders,
    ) -> None:
        self._client = client
        self._project_id = project_id
        self._agents = agents
        self._providers = providers

    async def create(self, params: SessionParams) -> AsyncSession:
        if params.agent_id is not None and params.agent_version_id is None:
            agent = await self._agents.get(params.agent_id)
            version_id = agent.current_version.id
        elif params.agent_version_id is not None and params.agent_id is None:
            version_id = UUID(str(params.agent_version_id))
        else:
            raise ValueError("Provide either agent_id or agent_version_id.")

        provider_id = params.compute_provider_id
        if params.compute_provider:
            provider = await self._providers.find(params.compute_provider)
            provider_id = provider.id

        body = create_request(params, version_id, provider_id)
        result = await create_session.asyncio(self._project_id, client=self._client, body=body)
        return AsyncSession(result, self)

    async def get(self, session_id: UUID | str) -> AsyncSession:
        if isinstance(session_id, str):
            session_id = UUID(session_id)
        result = await get_session.asyncio(self._project_id, session_id, client=self._client)
        return AsyncSession(result, self)

    async def list(self, filters: SessionFilter | None = None) -> AsyncIterator[AsyncSession]:
        query = list_query(filters or SessionFilter())
        client = self._client.get_async_httpx_client()

        async def fetch(page: int, size: int) -> api.SessionList:
            response = await client.get(
                f"/api/v1/projects/{self._project_id}/sessions",
                params={**query, "page": page, "page_size": size},
            )
            return api.SessionList.from_dict(response.json())

        async for item in paginate_async(fetch):
            yield AsyncSession(item, self)

    async def close(self, session_id: UUID | str) -> AsyncSession:
        if isinstance(session_id, str):
            session_id = UUID(session_id)
        result = await close_session.asyncio(self._project_id, session_id, client=self._client)
        return AsyncSession(result, self)
