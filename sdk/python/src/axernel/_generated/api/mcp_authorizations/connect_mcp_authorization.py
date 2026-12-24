from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.mcp_authorization_connect_response import MCPAuthorizationConnectResponse
from ...types import Response


def _get_kwargs(
    project_id: UUID,
    authorization_id: UUID,
) -> dict[str, Any]:

    _kwargs: dict[str, Any] = {
        "method": "post",
        "url": "/api/v1/projects/{project_id}/mcp-authorizations/{authorization_id}/connect".format(
            project_id=quote(str(project_id), safe=""),
            authorization_id=quote(str(authorization_id), safe=""),
        ),
    }

    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | MCPAuthorizationConnectResponse | None:
    if response.status_code == 200:
        response_200 = MCPAuthorizationConnectResponse.from_dict(response.json())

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

    if response.status_code == 502:
        response_502 = APIError.from_dict(response.json())

        return response_502

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> Response[APIError | MCPAuthorizationConnectResponse]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    project_id: UUID,
    authorization_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> Response[APIError | MCPAuthorizationConnectResponse]:
    """Start OAuth authorization

     Starts a new consent flow and returns its URL, replacing an unfinished one. Call verify after
    granting access.

    Args:
        project_id (UUID):
        authorization_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | MCPAuthorizationConnectResponse]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        authorization_id=authorization_id,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    authorization_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> APIError | MCPAuthorizationConnectResponse | None:
    """Start OAuth authorization

     Starts a new consent flow and returns its URL, replacing an unfinished one. Call verify after
    granting access.

    Args:
        project_id (UUID):
        authorization_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | MCPAuthorizationConnectResponse
    """

    return sync_detailed(
        project_id=project_id,
        authorization_id=authorization_id,
        client=client,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    authorization_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> Response[APIError | MCPAuthorizationConnectResponse]:
    """Start OAuth authorization

     Starts a new consent flow and returns its URL, replacing an unfinished one. Call verify after
    granting access.

    Args:
        project_id (UUID):
        authorization_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | MCPAuthorizationConnectResponse]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        authorization_id=authorization_id,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    authorization_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> APIError | MCPAuthorizationConnectResponse | None:
    """Start OAuth authorization

     Starts a new consent flow and returns its URL, replacing an unfinished one. Call verify after
    granting access.

    Args:
        project_id (UUID):
        authorization_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | MCPAuthorizationConnectResponse
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            authorization_id=authorization_id,
            client=client,
        )
    ).parsed
