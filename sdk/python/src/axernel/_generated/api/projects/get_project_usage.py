import datetime
from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.project_usage import ProjectUsage
from ...types import UNSET, Response, Unset


def _get_kwargs(
    project_id: UUID,
    *,
    from_: datetime.date | Unset = UNSET,
    to: datetime.date | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
) -> dict[str, Any]:

    params: dict[str, Any] = {}

    json_from_: str | Unset = UNSET
    if not isinstance(from_, Unset):
        json_from_ = from_.isoformat()
    params["from"] = json_from_

    json_to: str | Unset = UNSET
    if not isinstance(to, Unset):
        json_to = to.isoformat()
    params["to"] = json_to

    json_agent_id: str | Unset = UNSET
    if not isinstance(agent_id, Unset):
        json_agent_id = str(agent_id)
    params["agentId"] = json_agent_id

    params = {k: v for k, v in params.items() if v is not UNSET and v is not None}

    _kwargs: dict[str, Any] = {
        "method": "get",
        "url": "/api/v1/projects/{project_id}/usage".format(
            project_id=quote(str(project_id), safe=""),
        ),
        "params": params,
    }

    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | ProjectUsage | None:
    if response.status_code == 200:
        response_200 = ProjectUsage.from_dict(response.json())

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
) -> Response[APIError | ProjectUsage]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    from_: datetime.date | Unset = UNSET,
    to: datetime.date | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
) -> Response[APIError | ProjectUsage]:
    """Get a project's model usage

     Requires usage:read on the project. All sections use the same filters. The response includes session
    names, so a token with usage:read can see them without sessions:list.

    Args:
        project_id (UUID):
        from_ (datetime.date | Unset):
        to (datetime.date | Unset):
        agent_id (UUID | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | ProjectUsage]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        from_=from_,
        to=to,
        agent_id=agent_id,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    from_: datetime.date | Unset = UNSET,
    to: datetime.date | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
) -> APIError | ProjectUsage | None:
    """Get a project's model usage

     Requires usage:read on the project. All sections use the same filters. The response includes session
    names, so a token with usage:read can see them without sessions:list.

    Args:
        project_id (UUID):
        from_ (datetime.date | Unset):
        to (datetime.date | Unset):
        agent_id (UUID | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | ProjectUsage
    """

    return sync_detailed(
        project_id=project_id,
        client=client,
        from_=from_,
        to=to,
        agent_id=agent_id,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    from_: datetime.date | Unset = UNSET,
    to: datetime.date | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
) -> Response[APIError | ProjectUsage]:
    """Get a project's model usage

     Requires usage:read on the project. All sections use the same filters. The response includes session
    names, so a token with usage:read can see them without sessions:list.

    Args:
        project_id (UUID):
        from_ (datetime.date | Unset):
        to (datetime.date | Unset):
        agent_id (UUID | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | ProjectUsage]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        from_=from_,
        to=to,
        agent_id=agent_id,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    from_: datetime.date | Unset = UNSET,
    to: datetime.date | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
) -> APIError | ProjectUsage | None:
    """Get a project's model usage

     Requires usage:read on the project. All sections use the same filters. The response includes session
    names, so a token with usage:read can see them without sessions:list.

    Args:
        project_id (UUID):
        from_ (datetime.date | Unset):
        to (datetime.date | Unset):
        agent_id (UUID | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | ProjectUsage
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            client=client,
            from_=from_,
            to=to,
            agent_id=agent_id,
        )
    ).parsed
