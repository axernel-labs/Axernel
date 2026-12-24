from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...models.session_list import SessionList
from ...models.session_sort import SessionSort
from ...models.session_state import SessionState
from ...types import UNSET, Response, Unset


def _get_kwargs(
    project_id: UUID,
    *,
    page: int | Unset = 1,
    page_size: int | Unset = 30,
    metadata_selector: str | Unset = UNSET,
    state: list[SessionState] | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
    search: str | Unset = UNSET,
    sort: SessionSort | Unset = UNSET,
) -> dict[str, Any]:

    params: dict[str, Any] = {}

    params["page"] = page

    params["page_size"] = page_size

    params["metadataSelector"] = metadata_selector

    json_state: list[str] | Unset = UNSET
    if not isinstance(state, Unset):
        json_state = []
        for state_item_data in state:
            state_item = state_item_data.value
            json_state.append(state_item)

    params["state"] = json_state

    json_agent_id: str | Unset = UNSET
    if not isinstance(agent_id, Unset):
        json_agent_id = str(agent_id)
    params["agentId"] = json_agent_id

    params["search"] = search

    json_sort: str | Unset = UNSET
    if not isinstance(sort, Unset):
        json_sort = sort.value

    params["sort"] = json_sort

    params = {k: v for k, v in params.items() if v is not UNSET and v is not None}

    _kwargs: dict[str, Any] = {
        "method": "get",
        "url": "/api/v1/projects/{project_id}/sessions".format(
            project_id=quote(str(project_id), safe=""),
        ),
        "params": params,
    }

    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | SessionList | None:
    if response.status_code == 200:
        response_200 = SessionList.from_dict(response.json())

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

    if response.status_code == 500:
        response_500 = APIError.from_dict(response.json())

        return response_500

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> Response[APIError | SessionList]:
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
    page: int | Unset = 1,
    page_size: int | Unset = 30,
    metadata_selector: str | Unset = UNSET,
    state: list[SessionState] | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
    search: str | Unset = UNSET,
    sort: SessionSort | Unset = UNSET,
) -> Response[APIError | SessionList]:
    """List sessions for a project

    Args:
        project_id (UUID):
        page (int | Unset):  Default: 1.
        page_size (int | Unset):  Default: 30.
        metadata_selector (str | Unset):
        state (list[SessionState] | Unset):
        agent_id (UUID | Unset):
        search (str | Unset):
        sort (SessionSort | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | SessionList]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        page=page,
        page_size=page_size,
        metadata_selector=metadata_selector,
        state=state,
        agent_id=agent_id,
        search=search,
        sort=sort,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    page: int | Unset = 1,
    page_size: int | Unset = 30,
    metadata_selector: str | Unset = UNSET,
    state: list[SessionState] | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
    search: str | Unset = UNSET,
    sort: SessionSort | Unset = UNSET,
) -> APIError | SessionList | None:
    """List sessions for a project

    Args:
        project_id (UUID):
        page (int | Unset):  Default: 1.
        page_size (int | Unset):  Default: 30.
        metadata_selector (str | Unset):
        state (list[SessionState] | Unset):
        agent_id (UUID | Unset):
        search (str | Unset):
        sort (SessionSort | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | SessionList
    """

    return sync_detailed(
        project_id=project_id,
        client=client,
        page=page,
        page_size=page_size,
        metadata_selector=metadata_selector,
        state=state,
        agent_id=agent_id,
        search=search,
        sort=sort,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    page: int | Unset = 1,
    page_size: int | Unset = 30,
    metadata_selector: str | Unset = UNSET,
    state: list[SessionState] | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
    search: str | Unset = UNSET,
    sort: SessionSort | Unset = UNSET,
) -> Response[APIError | SessionList]:
    """List sessions for a project

    Args:
        project_id (UUID):
        page (int | Unset):  Default: 1.
        page_size (int | Unset):  Default: 30.
        metadata_selector (str | Unset):
        state (list[SessionState] | Unset):
        agent_id (UUID | Unset):
        search (str | Unset):
        sort (SessionSort | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | SessionList]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        page=page,
        page_size=page_size,
        metadata_selector=metadata_selector,
        state=state,
        agent_id=agent_id,
        search=search,
        sort=sort,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    page: int | Unset = 1,
    page_size: int | Unset = 30,
    metadata_selector: str | Unset = UNSET,
    state: list[SessionState] | Unset = UNSET,
    agent_id: UUID | Unset = UNSET,
    search: str | Unset = UNSET,
    sort: SessionSort | Unset = UNSET,
) -> APIError | SessionList | None:
    """List sessions for a project

    Args:
        project_id (UUID):
        page (int | Unset):  Default: 1.
        page_size (int | Unset):  Default: 30.
        metadata_selector (str | Unset):
        state (list[SessionState] | Unset):
        agent_id (UUID | Unset):
        search (str | Unset):
        sort (SessionSort | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | SessionList
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            client=client,
            page=page,
            page_size=page_size,
            metadata_selector=metadata_selector,
            state=state,
            agent_id=agent_id,
            search=search,
            sort=sort,
        )
    ).parsed
