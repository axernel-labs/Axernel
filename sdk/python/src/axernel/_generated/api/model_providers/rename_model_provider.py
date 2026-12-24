from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.model_provider import ModelProvider
from ...models.rename_model_provider_request import RenameModelProviderRequest
from ...types import Response


def _get_kwargs(
    org_id: UUID,
    provider_id: UUID,
    *,
    body: RenameModelProviderRequest,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}

    _kwargs: dict[str, Any] = {
        "method": "put",
        "url": "/api/v1/organisations/{org_id}/model-providers/{provider_id}".format(
            org_id=quote(str(org_id), safe=""),
            provider_id=quote(str(provider_id), safe=""),
        ),
    }

    _kwargs["json"] = body.to_dict()

    headers["Content-Type"] = "application/json"

    _kwargs["headers"] = headers
    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | ModelProvider | None:
    if response.status_code == 200:
        response_200 = ModelProvider.from_dict(response.json())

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
) -> Response[APIError | ModelProvider]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    org_id: UUID,
    provider_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: RenameModelProviderRequest,
) -> Response[APIError | ModelProvider]:
    """Rename an organisation's model provider

     Only the name can change, and it must be unique within the organisation. Base URL and API format are
    fixed; create a new provider to use a different endpoint. Platform providers return forbidden.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RenameModelProviderRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | ModelProvider]
    """

    kwargs = _get_kwargs(
        org_id=org_id,
        provider_id=provider_id,
        body=body,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    org_id: UUID,
    provider_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: RenameModelProviderRequest,
) -> APIError | ModelProvider | None:
    """Rename an organisation's model provider

     Only the name can change, and it must be unique within the organisation. Base URL and API format are
    fixed; create a new provider to use a different endpoint. Platform providers return forbidden.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RenameModelProviderRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | ModelProvider
    """

    return sync_detailed(
        org_id=org_id,
        provider_id=provider_id,
        client=client,
        body=body,
    ).parsed


async def asyncio_detailed(
    org_id: UUID,
    provider_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: RenameModelProviderRequest,
) -> Response[APIError | ModelProvider]:
    """Rename an organisation's model provider

     Only the name can change, and it must be unique within the organisation. Base URL and API format are
    fixed; create a new provider to use a different endpoint. Platform providers return forbidden.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RenameModelProviderRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | ModelProvider]
    """

    kwargs = _get_kwargs(
        org_id=org_id,
        provider_id=provider_id,
        body=body,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    org_id: UUID,
    provider_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: RenameModelProviderRequest,
) -> APIError | ModelProvider | None:
    """Rename an organisation's model provider

     Only the name can change, and it must be unique within the organisation. Base URL and API format are
    fixed; create a new provider to use a different endpoint. Platform providers return forbidden.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RenameModelProviderRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | ModelProvider
    """

    return (
        await asyncio_detailed(
            org_id=org_id,
            provider_id=provider_id,
            client=client,
            body=body,
        )
    ).parsed
