from collections.abc import AsyncIterator, Iterator
from copy import deepcopy
from dataclasses import dataclass, field
from datetime import datetime
from uuid import UUID

from ._find import find_by_name, find_by_name_async
from ._generated.api.agents import create_agent, get_agent, list_agents, update_agent
from ._generated.client import Client
from ._generated.models import Agent as GeneratedAgent
from ._generated.models import APIError as GeneratedAPIError
from ._pagination import paginate, paginate_async
from .agent_params import AgentParams, agent_settings, create_request, update_request
from .environments import AsyncEnvironments, Environments
from .models import AsyncModels, Models


@dataclass(frozen=True)
class AgentVersion:
    id: UUID
    number: int
    created_at: datetime


@dataclass(frozen=True)
class Agent:
    id: UUID
    name: str
    description: str
    current_version: AgentVersion
    created_at: datetime
    updated_at: datetime
    _settings: AgentParams = field(repr=False, compare=False)

    def settings(self) -> AgentParams:
        """Return an editable copy of this version's settings."""
        return deepcopy(self._settings)


def _agent(agent: GeneratedAgent | GeneratedAPIError | None) -> Agent:
    if not isinstance(agent, GeneratedAgent):
        raise RuntimeError("Axernel returned an unexpected agent response.")
    version = agent.current_version
    return Agent(
        id=agent.id,
        name=agent.name,
        description=agent.description,
        current_version=AgentVersion(
            id=version.id, number=version.version, created_at=version.created_at
        ),
        created_at=agent.created_at,
        updated_at=agent.updated_at,
        _settings=agent_settings(agent),
    )


def _required_id(value: UUID | str | None, message: str) -> UUID:
    if value is None:
        raise ValueError(message)
    return UUID(value) if isinstance(value, str) else value


class Agents:
    def __init__(
        self, client: Client, project_id: UUID, models: Models, environments: Environments
    ) -> None:
        self._models = models
        self._environments = environments
        self._client = client
        self._project_id = project_id

    def get(self, agent_id: UUID | str) -> Agent:
        if isinstance(agent_id, str):
            agent_id = UUID(agent_id)
        result = get_agent.sync(self._project_id, agent_id, client=self._client)
        return _agent(result)

    def list(self) -> Iterator[Agent]:
        agents = paginate(
            lambda page, size: list_agents.sync(
                self._project_id, client=self._client, page=page, page_size=size
            )
        )
        for agent in agents:
            yield _agent(agent)

    def find(self, name: str) -> Agent:
        return find_by_name(self.list(), "agent", name)

    def create(self, params: AgentParams) -> Agent:
        model_id, version_id = self._resolve_ids(params)
        body = create_request(params, model_id, version_id)
        result = create_agent.sync(self._project_id, client=self._client, body=body)
        return _agent(result)

    def update(self, agent: Agent, settings: AgentParams) -> Agent:
        """Save the edited settings against the version you read."""
        model_id, version_id = self._resolve_ids(settings)
        body = update_request(settings, model_id, version_id, agent.current_version.number)
        result = update_agent.sync(self._project_id, agent.id, client=self._client, body=body)
        return _agent(result)

    def _resolve_ids(self, params: AgentParams) -> tuple[UUID, UUID]:
        if params.model:
            model_id = self._models.find(params.model).id
        else:
            model_id = _required_id(params.model_id, "Provide model or model_id.")

        if params.environment:
            environment = self._environments.find(params.environment)
            version_id = environment.current_version.id
        else:
            version_id = _required_id(
                params.environment_version_id, "Provide environment or environment_version_id."
            )
        return model_id, version_id


class AsyncAgents:
    def __init__(
        self, client: Client, project_id: UUID, models: AsyncModels, environments: AsyncEnvironments
    ) -> None:
        self._models = models
        self._environments = environments
        self._client = client
        self._project_id = project_id

    async def get(self, agent_id: UUID | str) -> Agent:
        if isinstance(agent_id, str):
            agent_id = UUID(agent_id)
        result = await get_agent.asyncio(self._project_id, agent_id, client=self._client)
        return _agent(result)

    async def list(self) -> AsyncIterator[Agent]:
        agents = paginate_async(
            lambda page, size: list_agents.asyncio(
                self._project_id, client=self._client, page=page, page_size=size
            )
        )
        async for agent in agents:
            yield _agent(agent)

    async def find(self, name: str) -> Agent:
        return await find_by_name_async(self.list(), "agent", name)

    async def create(self, params: AgentParams) -> Agent:
        model_id, version_id = await self._resolve_ids(params)
        body = create_request(params, model_id, version_id)
        result = await create_agent.asyncio(self._project_id, client=self._client, body=body)
        return _agent(result)

    async def update(self, agent: Agent, settings: AgentParams) -> Agent:
        """Save the edited settings against the version you read."""
        model_id, version_id = await self._resolve_ids(settings)
        body = update_request(settings, model_id, version_id, agent.current_version.number)
        result = await update_agent.asyncio(
            self._project_id, agent.id, client=self._client, body=body
        )
        return _agent(result)

    async def _resolve_ids(self, params: AgentParams) -> tuple[UUID, UUID]:
        if params.model:
            model_id = (await self._models.find(params.model)).id
        else:
            model_id = _required_id(params.model_id, "Provide model or model_id.")

        if params.environment:
            environment = await self._environments.find(params.environment)
            version_id = environment.current_version.id
        else:
            version_id = _required_id(
                params.environment_version_id, "Provide environment or environment_version_id."
            )
        return model_id, version_id
