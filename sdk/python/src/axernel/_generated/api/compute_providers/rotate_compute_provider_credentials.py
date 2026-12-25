from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.compute_provider import ComputeProvider
from ...models.rotate_compute_provider_credentials_request import (
    RotateComputeProviderCredentialsRequest,
)
from ...types import Response


def _get_kwargs(
    org_id: UUID,
    provider_id: UUID,
    *,
    body: RotateComputeProviderCredentialsRequest,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}

    _kwargs: dict[str, Any] = {
        "method": "put",
        "url": "/api/v1/organisations/{org_id}/compute-providers/{provider_id}/credentials".format(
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
) -> APIError | ComputeProvider | None:
    if response.status_code == 200:
        response_200 = ComputeProvider.from_dict(response.json())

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
) -> Response[APIError | ComputeProvider]:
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
    body: RotateComputeProviderCredentialsRequest,
) -> Response[APIError | ComputeProvider]:
    """Rotate an organisation-owned compute provider's credentials

     Modal credentials are checked with Modal before they are saved. They must belong to the same Modal
    workspace and environment, so running sandboxes and saved checkpoints stay reachable.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RotateComputeProviderCredentialsRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | ComputeProvider]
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
    body: RotateComputeProviderCredentialsRequest,
) -> APIError | ComputeProvider | None:
    """Rotate an organisation-owned compute provider's credentials

     Modal credentials are checked with Modal before they are saved. They must belong to the same Modal
    workspace and environment, so running sandboxes and saved checkpoints stay reachable.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RotateComputeProviderCredentialsRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | ComputeProvider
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
    body: RotateComputeProviderCredentialsRequest,
) -> Response[APIError | ComputeProvider]:
    """Rotate an organisation-owned compute provider's credentials

     Modal credentials are checked with Modal before they are saved. They must belong to the same Modal
    workspace and environment, so running sandboxes and saved checkpoints stay reachable.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RotateComputeProviderCredentialsRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | ComputeProvider]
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
    body: RotateComputeProviderCredentialsRequest,
) -> APIError | ComputeProvider | None:
    """Rotate an organisation-owned compute provider's credentials

     Modal credentials are checked with Modal before they are saved. They must belong to the same Modal
    workspace and environment, so running sandboxes and saved checkpoints stay reachable.

    Args:
        org_id (UUID):
        provider_id (UUID):
        body (RotateComputeProviderCredentialsRequest):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | ComputeProvider
    """

    return (
        await asyncio_detailed(
            org_id=org_id,
            provider_id=provider_id,
            client=client,
            body=body,
        )
    ).parsed
