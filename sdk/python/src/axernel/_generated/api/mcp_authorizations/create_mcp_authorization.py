from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.create_mcp_authorization_request import CreateMCPAuthorizationRequest
from ...models.mcp_authorization import MCPAuthorization
from ...types import Response


def _get_kwargs(
    project_id: UUID,
    connection_id: UUID,
    *,
    body: CreateMCPAuthorizationRequest,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}

    _kwargs: dict[str, Any] = {
        "method": "post",
        "url": "/api/v1/projects/{project_id}/mcp-connections/{connection_id}/authorizations".format(
            project_id=quote(str(project_id), safe=""),
            connection_id=quote(str(connection_id), safe=""),
        ),
    }

    _kwargs["json"] = body.to_dict()

    headers["Content-Type"] = "application/json"

    _kwargs["headers"] = headers
    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | MCPAuthorization | None:
    if response.status_code == 201:
        response_201 = MCPAuthorization.from_dict(response.json())

        return response_201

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
) -> Response[APIError | MCPAuthorization]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    project_id: UUID,
    connection_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: CreateMCPAuthorizationRequest,
) -> Response[APIError | MCPAuthorization]:
    """Create a reusable MCP authorization

     Header credentials are verified after creation. OAuth consent is a separate step.

    Args:
        project_id (UUID):
        connection_id (UUID):
        body (CreateMCPAuthorizationRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | MCPAuthorization]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        connection_id=connection_id,
        body=body,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    connection_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: CreateMCPAuthorizationRequest,
) -> APIError | MCPAuthorization | None:
    """Create a reusable MCP authorization

     Header credentials are verified after creation. OAuth consent is a separate step.

    Args:
        project_id (UUID):
        connection_id (UUID):
        body (CreateMCPAuthorizationRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | MCPAuthorization
    """

    return sync_detailed(
        project_id=project_id,
        connection_id=connection_id,
        client=client,
        body=body,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    connection_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: CreateMCPAuthorizationRequest,
) -> Response[APIError | MCPAuthorization]:
    """Create a reusable MCP authorization

     Header credentials are verified after creation. OAuth consent is a separate step.

    Args:
        project_id (UUID):
        connection_id (UUID):
        body (CreateMCPAuthorizationRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | MCPAuthorization]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        connection_id=connection_id,
        body=body,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    connection_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: CreateMCPAuthorizationRequest,
) -> APIError | MCPAuthorization | None:
    """Create a reusable MCP authorization

     Header credentials are verified after creation. OAuth consent is a separate step.

    Args:
        project_id (UUID):
        connection_id (UUID):
        body (CreateMCPAuthorizationRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | MCPAuthorization
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            connection_id=connection_id,
            client=client,
            body=body,
        )
    ).parsed
