from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.skill_bundle import SkillBundle
from ...models.update_skill_bundle_request import UpdateSkillBundleRequest
from ...types import Response


def _get_kwargs(
    org_id: UUID,
    bundle_id: UUID,
    *,
    body: UpdateSkillBundleRequest,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}

    _kwargs: dict[str, Any] = {
        "method": "post",
        "url": "/api/v1/organisations/{org_id}/skill-bundles/{bundle_id}".format(
            org_id=quote(str(org_id), safe=""),
            bundle_id=quote(str(bundle_id), safe=""),
        ),
    }

    _kwargs["json"] = body.to_dict()

    headers["Content-Type"] = "application/json"

    _kwargs["headers"] = headers
    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | SkillBundle | None:
    if response.status_code == 200:
        response_200 = SkillBundle.from_dict(response.json())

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

    if response.status_code == 413:
        response_413 = APIError.from_dict(response.json())

        return response_413

    if response.status_code == 500:
        response_500 = APIError.from_dict(response.json())

        return response_500

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> Response[APIError | SkillBundle]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    org_id: UUID,
    bundle_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateSkillBundleRequest,
) -> Response[APIError | SkillBundle]:
    """Update a skill bundle and create a new version

    Args:
        org_id (UUID):
        bundle_id (UUID):
        body (UpdateSkillBundleRequest): Creates a new version. Omitting description clears it.

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | SkillBundle]
    """

    kwargs = _get_kwargs(
        org_id=org_id,
        bundle_id=bundle_id,
        body=body,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    org_id: UUID,
    bundle_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateSkillBundleRequest,
) -> APIError | SkillBundle | None:
    """Update a skill bundle and create a new version

    Args:
        org_id (UUID):
        bundle_id (UUID):
        body (UpdateSkillBundleRequest): Creates a new version. Omitting description clears it.

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | SkillBundle
    """

    return sync_detailed(
        org_id=org_id,
        bundle_id=bundle_id,
        client=client,
        body=body,
    ).parsed


async def asyncio_detailed(
    org_id: UUID,
    bundle_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateSkillBundleRequest,
) -> Response[APIError | SkillBundle]:
    """Update a skill bundle and create a new version

    Args:
        org_id (UUID):
        bundle_id (UUID):
        body (UpdateSkillBundleRequest): Creates a new version. Omitting description clears it.

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | SkillBundle]
    """

    kwargs = _get_kwargs(
        org_id=org_id,
        bundle_id=bundle_id,
        body=body,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    org_id: UUID,
    bundle_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    body: UpdateSkillBundleRequest,
) -> APIError | SkillBundle | None:
    """Update a skill bundle and create a new version

    Args:
        org_id (UUID):
        bundle_id (UUID):
        body (UpdateSkillBundleRequest): Creates a new version. Omitting description clears it.

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | SkillBundle
    """

    return (
        await asyncio_detailed(
            org_id=org_id,
            bundle_id=bundle_id,
            client=client,
            body=body,
        )
    ).parsed
