from __future__ import annotations

from collections.abc import AsyncIterator, Awaitable, Callable, Iterator
from dataclasses import dataclass
from typing import TYPE_CHECKING
from uuid import UUID

from ._find import find_by_name, find_by_name_async
from ._generated.api.projects import list_projects
from ._generated.client import Client
from ._pagination import paginate, paginate_async
from .agents import Agents, AsyncAgents
from .environments import AsyncEnvironments, Environments
from .files import AsyncFiles, Files
from .sessions import AsyncSessions, Sessions

if TYPE_CHECKING:
    from .client import AsyncOrganisationResources, OrganisationResources


@dataclass(frozen=True)
class _ProjectData:
    id: UUID
    name: str


class Project(_ProjectData):
    """A project returned by Axernel."""

    def __init__(
        self, client: Client, project_id: UUID, organisation: OrganisationResources, name: str = ""
    ) -> None:
        super().__init__(project_id, name)
        self.environments = Environments(client, project_id)
        self.files = Files(client, project_id)
        self.agents = Agents(client, project_id, organisation.models, self.environments)
        self.sessions = Sessions(client, project_id, self.agents, organisation.compute_providers)


class AsyncProject(_ProjectData):
    """A project returned by AsyncAxernel."""

    def __init__(
        self,
        client: Client,
        project_id: UUID,
        organisation: AsyncOrganisationResources,
        name: str = "",
    ) -> None:
        super().__init__(project_id, name)
        self.environments = AsyncEnvironments(client, project_id)
        self.files = AsyncFiles(client, project_id)
        self.agents = AsyncAgents(client, project_id, organisation.models, self.environments)
        self.sessions = AsyncSessions(
            client, project_id, self.agents, organisation.compute_providers
        )


class Projects:
    def __init__(
        self,
        client: Client,
        get_organisation_id: Callable[[], UUID],
        organisation: OrganisationResources,
    ) -> None:
        self._organisation = organisation
        self._client = client
        self._get_organisation_id = get_organisation_id

    def list(self) -> Iterator[Project]:
        """List the projects visible to this token, fetching each page on demand."""
        org_id = self._get_organisation_id()
        projects = paginate(
            lambda page, size: list_projects.sync(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        for project in projects:
            yield Project(self._client, project.id, self._organisation, project.name)

    def find(self, name: str) -> Project:
        """Find the only project with this exact name."""
        return find_by_name(self.list(), "project", name)

    def default(self) -> Project:
        """Find the project named Default. Fails if it was renamed."""
        return self.find("Default")


class AsyncProjects:
    def __init__(
        self,
        client: Client,
        get_organisation_id: Callable[[], Awaitable[UUID]],
        organisation: AsyncOrganisationResources,
    ) -> None:
        self._organisation = organisation
        self._client = client
        self._get_organisation_id = get_organisation_id

    async def list(self) -> AsyncIterator[AsyncProject]:
        """List the projects visible to this token, fetching each page on demand."""
        org_id = await self._get_organisation_id()
        projects = paginate_async(
            lambda page, size: list_projects.asyncio(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        async for project in projects:
            yield AsyncProject(self._client, project.id, self._organisation, project.name)

    async def find(self, name: str) -> AsyncProject:
        """Find the only project with this exact name."""
        return await find_by_name_async(self.list(), "project", name)

    async def default(self) -> AsyncProject:
        """Find the project named Default. Fails if it was renamed."""
        return await self.find("Default")
