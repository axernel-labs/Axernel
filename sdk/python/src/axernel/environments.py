from collections.abc import AsyncIterator, Iterator
from dataclasses import dataclass
from uuid import UUID

from ._find import find_by_name, find_by_name_async
from ._generated.api.environments import list_environments
from ._generated.client import Client
from ._generated.models import Environment as GeneratedEnvironment
from ._pagination import paginate, paginate_async
from .ownership import ProjectResourceOwner, project_resource_owner


@dataclass(frozen=True)
class EnvironmentVersion:
    id: UUID
    number: int
    image: str


@dataclass(frozen=True)
class Environment:
    id: UUID
    name: str
    description: str
    owner: ProjectResourceOwner
    current_version: EnvironmentVersion


def _environment(environment: GeneratedEnvironment) -> Environment:
    version = environment.current_version
    return Environment(
        id=environment.id,
        name=environment.name,
        description=environment.description,
        owner=project_resource_owner(environment.owner),
        current_version=EnvironmentVersion(
            id=version.id, number=version.version, image=version.spec.image
        ),
    )


class Environments:
    def __init__(self, client: Client, project_id: UUID) -> None:
        self._client = client
        self._project_id = project_id

    def list(self) -> Iterator[Environment]:
        """List built-in environments and those owned by the project."""
        environments = paginate(
            lambda page, size: list_environments.sync(
                self._project_id, client=self._client, page=page, page_size=size
            )
        )
        for environment in environments:
            yield _environment(environment)

    def find(self, name: str) -> Environment:
        """Find an environment by its exact name. Use list() to discover names."""
        return find_by_name(self.list(), "environment", name)


class AsyncEnvironments:
    def __init__(self, client: Client, project_id: UUID) -> None:
        self._client = client
        self._project_id = project_id

    async def list(self) -> AsyncIterator[Environment]:
        """List built-in environments and those owned by the project."""
        environments = paginate_async(
            lambda page, size: list_environments.asyncio(
                self._project_id, client=self._client, page=page, page_size=size
            )
        )
        async for environment in environments:
            yield _environment(environment)

    async def find(self, name: str) -> Environment:
        """Find an environment by its exact name. Use list() to discover names."""
        return await find_by_name_async(self.list(), "environment", name)
