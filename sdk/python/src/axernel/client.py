import os
from dataclasses import dataclass
from typing import Self
from uuid import UUID

import httpx2

from ._generated.api.organisations import list_current_user_organisations
from ._generated.api.users import get_current_user
from ._generated.client import Client
from ._generated.models import APIError as GeneratedAPIError
from ._generated.models import CurrentUserOrganisationList, Organisation, User
from ._retry import AsyncRetryClient, RetryClient
from .compute_providers import AsyncComputeProviders, ComputeProviders
from .errors import APIError
from .files import AsyncFiles, Files
from .models import AsyncModelProviders, AsyncModels, ModelProviders, Models
from .projects import AsyncProject, AsyncProjects, Project, Projects


@dataclass(frozen=True)
class CallerIdentity:
    """The user and organisation the API token belongs to."""

    user_id: UUID
    user_name: str
    user_email: str
    organisation_id: UUID
    organisation_name: str


def _token_organisation(
    memberships: CurrentUserOrganisationList | GeneratedAPIError | None,
) -> Organisation:
    if not isinstance(memberships, CurrentUserOrganisationList):
        raise RuntimeError("Axernel returned an unexpected organisation response.")

    if len(memberships.items) != 1 or memberships.total != 1:
        raise RuntimeError("Expected exactly one organisation for this API token.")

    return memberships.items[0].organisation


def _caller_identity(
    user: User | GeneratedAPIError | None,
    memberships: CurrentUserOrganisationList | GeneratedAPIError | None,
) -> CallerIdentity:
    if not isinstance(user, User):
        raise RuntimeError("Axernel returned an unexpected identity response.")

    organisation = _token_organisation(memberships)

    return CallerIdentity(
        user_id=user.id,
        user_name=user.name,
        user_email=user.email,
        organisation_id=organisation.id,
        organisation_name=organisation.name,
    )


def _make_client(
    base_url: str | None,
    api_token: str | None,
    max_retries: int,
    *,
    asynchronous: bool = False,
) -> Client:
    if type(max_retries) is not int or max_retries < 0:
        raise ValueError("max_retries must be a non-negative integer.")
    if base_url is None:
        base_url = os.getenv("AXERNEL_URL")
    if api_token is None:
        api_token = os.getenv("AXERNEL_API_TOKEN")

    if not base_url or not base_url.strip():
        raise ValueError("Provide base_url or set AXERNEL_URL.")
    if not api_token or not api_token.strip():
        raise ValueError("Provide api_token or set AXERNEL_API_TOKEN.")

    url = httpx2.URL(base_url.strip())
    if not url.is_absolute_url or url.scheme not in ("http", "https"):
        raise ValueError("Axernel requires an absolute HTTP or HTTPS URL.")
    if url.userinfo or url.query or url.fragment:
        raise ValueError("base_url cannot include credentials, a query or a fragment.")

    token = api_token.strip()

    def authorize(request: httpx2.Request) -> httpx2.Request:
        if request.url.origin != url.origin:
            raise ValueError("Cannot send the Axernel token to another origin.")
        request.headers["Authorization"] = f"Bearer {token}"
        return request

    client = Client(base_url=str(url))
    if asynchronous:
        return client.set_async_httpx_client(
            AsyncRetryClient(
                base_url=url,
                max_retries=max_retries,
                timeout=30.0,
                auth=authorize,
                event_hooks={"response": [_check_async_response]},
            )
        )
    return client.set_httpx_client(
        RetryClient(
            base_url=url,
            max_retries=max_retries,
            timeout=30.0,
            auth=authorize,
            event_hooks={"response": [_check_response]},
        )
    )


def _check_response(response: httpx2.Response) -> None:
    if not response.is_success:
        response.read()
        raise APIError.from_response(response)


async def _check_async_response(response: httpx2.Response) -> None:
    if not response.is_success:
        await response.aread()
        raise APIError.from_response(response)


@dataclass(frozen=True)
class OrganisationResources:
    models: Models
    model_providers: ModelProviders
    compute_providers: ComputeProviders
    files: Files


@dataclass(frozen=True)
class AsyncOrganisationResources:
    models: AsyncModels
    model_providers: AsyncModelProviders
    compute_providers: AsyncComputeProviders
    files: AsyncFiles


class Axernel:
    """Synchronous Axernel client. Reads AXERNEL_URL and AXERNEL_API_TOKEN by default."""

    def __init__(
        self, *, base_url: str | None = None, api_token: str | None = None, max_retries: int = 2
    ) -> None:
        self._client = _make_client(base_url, api_token, max_retries)
        self.api = self._client.get_httpx_client()
        self._organisation_id: UUID | None = None
        self.organisation = OrganisationResources(
            models=Models(self._client, self._get_organisation_id),
            model_providers=ModelProviders(self._client, self._get_organisation_id),
            compute_providers=ComputeProviders(self._client, self._get_organisation_id),
            files=Files(self._client, self._get_organisation_id),
        )
        self.projects = Projects(self._client, self._get_organisation_id, self.organisation)

    def project(self, project_id: UUID | str) -> Project:
        """Select a project by ID without making a request."""
        if isinstance(project_id, str):
            project_id = UUID(project_id)
        return Project(self._client, project_id, self.organisation)

    def _get_organisation_id(self) -> UUID:
        if self._organisation_id is None:
            memberships = list_current_user_organisations.sync(client=self._client)
            self._organisation_id = _token_organisation(memberships).id

        return self._organisation_id

    def caller_identity(self) -> CallerIdentity:
        """Return the user and organisation the API token belongs to."""
        user = get_current_user.sync(client=self._client)
        memberships = list_current_user_organisations.sync(client=self._client)

        return _caller_identity(user, memberships)

    def close(self) -> None:
        """Close HTTP connections. Remote sessions remain open."""
        self.api.close()

    def __enter__(self) -> Self:
        self._client.__enter__()
        return self

    def __exit__(self, *exc_info: object) -> None:
        self._client.__exit__(*exc_info)


class AsyncAxernel:
    """Asynchronous Axernel client. Reads AXERNEL_URL and AXERNEL_API_TOKEN by default."""

    def __init__(
        self, *, base_url: str | None = None, api_token: str | None = None, max_retries: int = 2
    ) -> None:
        self._client = _make_client(base_url, api_token, max_retries, asynchronous=True)
        self.api = self._client.get_async_httpx_client()
        self._organisation_id: UUID | None = None
        self.organisation = AsyncOrganisationResources(
            models=AsyncModels(self._client, self._get_organisation_id),
            model_providers=AsyncModelProviders(self._client, self._get_organisation_id),
            compute_providers=AsyncComputeProviders(self._client, self._get_organisation_id),
            files=AsyncFiles(self._client, self._get_organisation_id),
        )
        self.projects = AsyncProjects(self._client, self._get_organisation_id, self.organisation)

    def project(self, project_id: UUID | str) -> AsyncProject:
        """Select a project by ID without making a request."""
        if isinstance(project_id, str):
            project_id = UUID(project_id)
        return AsyncProject(self._client, project_id, self.organisation)

    async def _get_organisation_id(self) -> UUID:
        if self._organisation_id is None:
            memberships = await list_current_user_organisations.asyncio(client=self._client)
            self._organisation_id = _token_organisation(memberships).id

        return self._organisation_id

    async def caller_identity(self) -> CallerIdentity:
        """Return the user and organisation the API token belongs to."""
        user = await get_current_user.asyncio(client=self._client)
        memberships = await list_current_user_organisations.asyncio(client=self._client)

        return _caller_identity(user, memberships)

    async def aclose(self) -> None:
        """Close HTTP connections. Remote sessions remain open."""
        await self.api.aclose()

    async def __aenter__(self) -> Self:
        await self._client.__aenter__()
        return self

    async def __aexit__(self, *exc_info: object) -> None:
        await self._client.__aexit__(*exc_info)
