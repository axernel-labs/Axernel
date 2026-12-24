from collections.abc import AsyncIterator, Awaitable, Callable, Iterator
from dataclasses import dataclass
from uuid import UUID

from ._find import find_by_name, find_by_name_async
from ._generated.api.configured_models import list_configured_models
from ._generated.api.model_providers import list_model_providers
from ._generated.client import Client
from ._generated.models import ConfiguredModel
from ._generated.models import ModelProvider as GeneratedModelProvider
from ._pagination import paginate, paginate_async
from .ownership import OrganisationResourceOwner, ResourceOwner, organisation_resource_owner


@dataclass(frozen=True)
class Model:
    """An Axernel model and the identifier its provider uses."""

    id: UUID
    name: str
    upstream_id: str
    provider_id: UUID
    owner: OrganisationResourceOwner

    @property
    def built_in(self) -> bool:
        return self.owner == ResourceOwner.PLATFORM


def _model(model: ConfiguredModel) -> Model:
    return Model(
        id=model.id,
        name=model.name,
        upstream_id=model.model_id,
        provider_id=model.provider_id,
        owner=organisation_resource_owner(model.owner),
    )


class Models:
    def __init__(self, client: Client, get_organisation_id: Callable[[], UUID]) -> None:
        self._client = client
        self._get_organisation_id = get_organisation_id

    def list(self) -> Iterator[Model]:
        """List built-in models and models owned by the organisation."""
        org_id = self._get_organisation_id()
        models = paginate(
            lambda page, size: list_configured_models.sync(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        for model in models:
            yield _model(model)

    def find(self, name: str) -> Model:
        """Find the only model with this exact Axernel name."""
        return find_by_name(self.list(), "model", name)


class AsyncModels:
    def __init__(self, client: Client, get_organisation_id: Callable[[], Awaitable[UUID]]) -> None:
        self._client = client
        self._get_organisation_id = get_organisation_id

    async def list(self) -> AsyncIterator[Model]:
        """List built-in models and models owned by the organisation."""
        org_id = await self._get_organisation_id()
        models = paginate_async(
            lambda page, size: list_configured_models.asyncio(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        async for model in models:
            yield _model(model)

    async def find(self, name: str) -> Model:
        """Find the only model with this exact Axernel name."""
        return await find_by_name_async(self.list(), "model", name)


@dataclass(frozen=True)
class ModelProvider:
    """A model provider available to the organisation."""

    id: UUID
    name: str
    base_url: str
    owner: OrganisationResourceOwner


def _model_provider(provider: GeneratedModelProvider) -> ModelProvider:
    return ModelProvider(
        id=provider.id,
        name=provider.name,
        base_url=provider.base_url,
        owner=organisation_resource_owner(provider.owner),
    )


class ModelProviders:
    def __init__(self, client: Client, get_organisation_id: Callable[[], UUID]) -> None:
        self._client = client
        self._get_organisation_id = get_organisation_id

    def list(self) -> Iterator[ModelProvider]:
        """List built-in model providers and those owned by the organisation."""
        org_id = self._get_organisation_id()
        providers = paginate(
            lambda page, size: list_model_providers.sync(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        for provider in providers:
            yield _model_provider(provider)

    def find(self, name: str) -> ModelProvider:
        """Find the only model provider with this exact name."""
        return find_by_name(self.list(), "model provider", name)


class AsyncModelProviders:
    def __init__(self, client: Client, get_organisation_id: Callable[[], Awaitable[UUID]]) -> None:
        self._client = client
        self._get_organisation_id = get_organisation_id

    async def list(self) -> AsyncIterator[ModelProvider]:
        """List built-in model providers and those owned by the organisation."""
        org_id = await self._get_organisation_id()
        providers = paginate_async(
            lambda page, size: list_model_providers.asyncio(
                org_id, client=self._client, page=page, page_size=size
            )
        )
        async for provider in providers:
            yield _model_provider(provider)

    async def find(self, name: str) -> ModelProvider:
        """Find the only model provider with this exact name."""
        return await find_by_name_async(self.list(), "model provider", name)
