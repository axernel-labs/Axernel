from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.environment import Environment
from ...models.update_environment_request import UpdateEnvironmentRequest
from ...types import Response


def _get_kwargs(
    project_id: UUID,
    environment_id: UUID,
    *,
    body: UpdateEnvironmentRequest,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}

    _kwargs: dict[str, Any] = {
        "method": "put",
        "url": "/api/v1/projects/{project_id}/environments/{environment_id}".format(
            project_id=quote(str(project_id), safe=""),
            environment_id=quote(str(environment_id), safe=""),
        ),
    }

    _kwargs["json"] = body.to_dict()

    headers["Content-Type"] = "application/json"

    _kwargs["headers"] = headers
    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | Environment | None:
    if response.status_code == 200:
        response_200 = Environment.from_dict(response.json())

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

    if response.status_code == 409:
        response_409 = APIError.from_dict(response.json())

        return response_409

    if response.status_code == 500:
        response_500 = APIError.from_dict(response.json())

        return response_500

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> Response[APIError | Environment]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    project_id: UUID,
    environment_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateEnvironmentRequest,
) -> Response[APIError | Environment]:
    """Update a project environment

     Replaces name, description and spec. A changed spec publishes a new version and makes it current;
    agents and sessions keep the version they pinned. Platform environments cannot be updated.

    Args:
        project_id (UUID):
        environment_id (UUID):
        body (UpdateEnvironmentRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | Environment]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        environment_id=environment_id,
        body=body,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    environment_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateEnvironmentRequest,
) -> APIError | Environment | None:
    """Update a project environment

     Replaces name, description and spec. A changed spec publishes a new version and makes it current;
    agents and sessions keep the version they pinned. Platform environments cannot be updated.

    Args:
        project_id (UUID):
        environment_id (UUID):
        body (UpdateEnvironmentRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | Environment
    """

    return sync_detailed(
        project_id=project_id,
        environment_id=environment_id,
        client=client,
        body=body,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    environment_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateEnvironmentRequest,
) -> Response[APIError | Environment]:
    """Update a project environment

     Replaces name, description and spec. A changed spec publishes a new version and makes it current;
    agents and sessions keep the version they pinned. Platform environments cannot be updated.

    Args:
        project_id (UUID):
        environment_id (UUID):
        body (UpdateEnvironmentRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | Environment]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        environment_id=environment_id,
        body=body,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    environment_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateEnvironmentRequest,
) -> APIError | Environment | None:
    """Update a project environment

     Replaces name, description and spec. A changed spec publishes a new version and makes it current;
    agents and sessions keep the version they pinned. Platform environments cannot be updated.

    Args:
        project_id (UUID):
        environment_id (UUID):
        body (UpdateEnvironmentRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | Environment
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            environment_id=environment_id,
            client=client,
            body=body,
        )
    ).parsed
