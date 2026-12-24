from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.environment_version import EnvironmentVersion
from ...types import Response


def _get_kwargs(
    project_id: UUID,
    environment_id: UUID,
    version_id: UUID,
) -> dict[str, Any]:

    _kwargs: dict[str, Any] = {
        "method": "get",
        "url": "/api/v1/projects/{project_id}/environments/{environment_id}/versions/{version_id}".format(
            project_id=quote(str(project_id), safe=""),
            environment_id=quote(str(environment_id), safe=""),
            version_id=quote(str(version_id), safe=""),
        ),
    }

    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | EnvironmentVersion | None:
    if response.status_code == 200:
        response_200 = EnvironmentVersion.from_dict(response.json())

        return response_200

    if response.status_code == 400:
        response_400 = APIError.from_dict(response.json())

        return response_400

    if response.status_code == 401:
        response_401 = APIError.from_dict(response.json())

        return response_401

    if response.status_code == 403:
        response_403 = APIError.from_dict(response.json())

        return response_403

    if response.status_code == 404:
        response_404 = APIError.from_dict(response.json())

        return response_404

    if response.status_code == 500:
        response_500 = APIError.from_dict(response.json())

        return response_500

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> Response[APIError | EnvironmentVersion]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    project_id: UUID,
    environment_id: UUID,
    version_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> Response[APIError | EnvironmentVersion]:
    """Get one version of an environment

     A version of another environment, or of an environment not available to this project, returns
    not_found.

    Args:
        project_id (UUID):
        environment_id (UUID):
        version_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | EnvironmentVersion]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        environment_id=environment_id,
        version_id=version_id,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    environment_id: UUID,
    version_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> APIError | EnvironmentVersion | None:
    """Get one version of an environment

     A version of another environment, or of an environment not available to this project, returns
    not_found.

    Args:
        project_id (UUID):
        environment_id (UUID):
        version_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | EnvironmentVersion
    """

    return sync_detailed(
        project_id=project_id,
        environment_id=environment_id,
        version_id=version_id,
        client=client,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    environment_id: UUID,
    version_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> Response[APIError | EnvironmentVersion]:
    """Get one version of an environment

     A version of another environment, or of an environment not available to this project, returns
    not_found.

    Args:
        project_id (UUID):
        environment_id (UUID):
        version_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | EnvironmentVersion]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        environment_id=environment_id,
        version_id=version_id,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    environment_id: UUID,
    version_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> APIError | EnvironmentVersion | None:
    """Get one version of an environment

     A version of another environment, or of an environment not available to this project, returns
    not_found.

    Args:
        project_id (UUID):
        environment_id (UUID):
        version_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | EnvironmentVersion
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            environment_id=environment_id,
            version_id=version_id,
            client=client,
        )
    ).parsed
