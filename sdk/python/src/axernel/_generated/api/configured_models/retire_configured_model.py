from http import HTTPStatus
from typing import Any, cast
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...types import Response


def _get_kwargs(
    org_id: UUID,
    model_id: UUID,
) -> dict[str, Any]:

    _kwargs: dict[str, Any] = {
        "method": "delete",
        "url": "/api/v1/organisations/{org_id}/configured-models/{model_id}".format(
            org_id=quote(str(org_id), safe=""),
            model_id=quote(str(model_id), safe=""),
        ),
    }

    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | Any | None:
    if response.status_code == 204:
        response_204 = cast(Any, None)
        return response_204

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
) -> Response[APIError | Any]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    org_id: UUID,
    model_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> Response[APIError | Any]:
    """Retire an organisation's configured model

     The model disappears from lists and can no longer be used by new agents or runs. Agent versions that
    use it keep it. The name can be reused. Platform models return forbidden.

    Args:
        org_id (UUID):
        model_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | Any]
    """

    kwargs = _get_kwargs(
        org_id=org_id,
        model_id=model_id,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    org_id: UUID,
    model_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> APIError | Any | None:
    """Retire an organisation's configured model

     The model disappears from lists and can no longer be used by new agents or runs. Agent versions that
    use it keep it. The name can be reused. Platform models return forbidden.

    Args:
        org_id (UUID):
        model_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | Any
    """

    return sync_detailed(
        org_id=org_id,
        model_id=model_id,
        client=client,
    ).parsed


async def asyncio_detailed(
    org_id: UUID,
    model_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> Response[APIError | Any]:
    """Retire an organisation's configured model

     The model disappears from lists and can no longer be used by new agents or runs. Agent versions that
    use it keep it. The name can be reused. Platform models return forbidden.

    Args:
        org_id (UUID):
        model_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | Any]
    """

    kwargs = _get_kwargs(
        org_id=org_id,
        model_id=model_id,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    org_id: UUID,
    model_id: UUID,
    *,
    client: AuthenticatedClient | Client,
) -> APIError | Any | None:
    """Retire an organisation's configured model

     The model disappears from lists and can no longer be used by new agents or runs. Agent versions that
    use it keep it. The name can be reused. Platform models return forbidden.

    Args:
        org_id (UUID):
        model_id (UUID):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | Any
    """

    return (
        await asyncio_detailed(
            org_id=org_id,
            model_id=model_id,
            client=client,
        )
    ).parsed
