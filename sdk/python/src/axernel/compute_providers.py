from collections.abc import AsyncIterator, Awaitable, Callable, Iterator
from dataclasses import dataclass
from uuid import UUID

from ._find import find_by_name, find_by_name_async
from ._generated.api.compute_providers import list_compute_providers
from ._generated.client import Client
from ._generated.models import ComputeProvider as GeneratedComputeProvider
from ._generated.models import ComputeProviderType
from ._pagination import paginate, paginate_async
from .ownership import OrganisationResourceOwner, organisation_resource_owner


@dataclass(frozen=True)
class ComputeProvider:
    """A compute provider available to the organisation."""

    id: UUID
    name: str
    type: ComputeProviderType
    owner: OrganisationResourceOwner


def _compute_provider(provider: GeneratedComputeProvider) -> ComputeProvider:
    return ComputeProvider(
        id=provider.id,
        name=provider.name,
        type=provider.type_,
        owner=organisation_resource_owner(provider.owner),
    )


class ComputeProviders:
    def __init__(self, client: Client, get_organisation_id: Callable[[], UUID]) -> None:
        self._client = client
        self._get_organisation_id = get_organisation_id

    def list(self) -> Iterator[ComputeProvider]:
        """List built-in compute providers and those owned by the organisation."""
        org_id = self._get_organisation_id()
        providers = paginate(
            lambda page, size: list_compute_providers.sync(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        for provider in providers:
            yield _compute_provider(provider)

    def find(self, name: str) -> ComputeProvider:
        """Find a compute provider by its exact name. Use list() to discover names."""
        return find_by_name(self.list(), "compute provider", name)


class AsyncComputeProviders:
    def __init__(self, client: Client, get_organisation_id: Callable[[], Awaitable[UUID]]) -> None:
        self._client = client
        self._get_organisation_id = get_organisation_id

    async def list(self) -> AsyncIterator[ComputeProvider]:
        """List built-in compute providers and those owned by the organisation."""
        org_id = await self._get_organisation_id()
        providers = paginate_async(
            lambda page, size: list_compute_providers.asyncio(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        async for provider in providers:
            yield _compute_provider(provider)

    async def find(self, name: str) -> ComputeProvider:
        """Find a compute provider by its exact name. Use list() to discover names."""
        return await find_by_name_async(self.list(), "compute provider", name)
