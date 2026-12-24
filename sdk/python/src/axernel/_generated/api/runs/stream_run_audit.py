from http import HTTPStatus
from typing import Any
from urllib.parse import quote
from uuid import UUID

import httpx2

from ... import errors
from ...client import AuthenticatedClient, Client
from ...models.api_error import APIError
from ...types import UNSET, Response, Unset


def _get_kwargs(
    project_id: UUID,
    session_id: UUID,
    run_id: UUID,
    *,
    last_event_id: str | Unset = UNSET,
) -> dict[str, Any]:
    headers: dict[str, Any] = {}
    if not isinstance(last_event_id, Unset):
        headers["Last-Event-ID"] = last_event_id

    _kwargs: dict[str, Any] = {
        "method": "get",
        "url": "/api/v1/projects/{project_id}/sessions/{session_id}/runs/{run_id}/audit".format(
            project_id=quote(str(project_id), safe=""),
            session_id=quote(str(session_id), safe=""),
            run_id=quote(str(run_id), safe=""),
        ),
    }

    _kwargs["headers"] = headers
    return _kwargs


def _parse_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> APIError | str | None:
    if response.status_code == 200:
        response_200 = response.text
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

    if response.status_code == 410:
        response_410 = APIError.from_dict(response.json())

        return response_410

    if response.status_code == 500:
        response_500 = APIError.from_dict(response.json())

        return response_500

    if response.status_code == 503:
        response_503 = APIError.from_dict(response.json())

        return response_503

    if client.raise_on_unexpected_status:
        raise errors.UnexpectedStatus(response.status_code, response.content)
    else:
        return None


def _build_response(
    *, client: AuthenticatedClient | Client, response: httpx2.Response
) -> Response[APIError | str]:
    return Response(
        status_code=HTTPStatus(response.status_code),
        content=response.content,
        headers=response.headers,
        parsed=_parse_response(client=client, response=response),
    )


def sync_detailed(
    project_id: UUID,
    session_id: UUID,
    run_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    last_event_id: str | Unset = UNSET,
) -> Response[APIError | str]:
    """Stream run audit records

     Replays and follows redacted tool audit records. Resume with Last-Event-ID. Records are lost with
    the compute instance. Frames contain AuditRecord, stream.end, or stream.error (APIError).

    Args:
        project_id (UUID):
        session_id (UUID):
        run_id (UUID):
        last_event_id (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | str]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        session_id=session_id,
        run_id=run_id,
        last_event_id=last_event_id,
    )

    response = client.get_httpx_client().request(
        **kwargs,
    )

    return _build_response(client=client, response=response)


def sync(
    project_id: UUID,
    session_id: UUID,
    run_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    last_event_id: str | Unset = UNSET,
) -> APIError | str | None:
    """Stream run audit records

     Replays and follows redacted tool audit records. Resume with Last-Event-ID. Records are lost with
    the compute instance. Frames contain AuditRecord, stream.end, or stream.error (APIError).

    Args:
        project_id (UUID):
        session_id (UUID):
        run_id (UUID):
        last_event_id (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | str
    """

    return sync_detailed(
        project_id=project_id,
        session_id=session_id,
        run_id=run_id,
        client=client,
        last_event_id=last_event_id,
    ).parsed


async def asyncio_detailed(
    project_id: UUID,
    session_id: UUID,
    run_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    last_event_id: str | Unset = UNSET,
) -> Response[APIError | str]:
    """Stream run audit records

     Replays and follows redacted tool audit records. Resume with Last-Event-ID. Records are lost with
    the compute instance. Frames contain AuditRecord, stream.end, or stream.error (APIError).

    Args:
        project_id (UUID):
        session_id (UUID):
        run_id (UUID):
        last_event_id (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        Response[APIError | str]
    """

    kwargs = _get_kwargs(
        project_id=project_id,
        session_id=session_id,
        run_id=run_id,
        last_event_id=last_event_id,
    )

    response = await client.get_async_httpx_client().request(**kwargs)

    return _build_response(client=client, response=response)


async def asyncio(
    project_id: UUID,
    session_id: UUID,
    run_id: UUID,
    *,
    client: AuthenticatedClient | Client,
    last_event_id: str | Unset = UNSET,
) -> APIError | str | None:
    """Stream run audit records

     Replays and follows redacted tool audit records. Resume with Last-Event-ID. Records are lost with
    the compute instance. Frames contain AuditRecord, stream.end, or stream.error (APIError).

    Args:
        project_id (UUID):
        session_id (UUID):
        run_id (UUID):
        last_event_id (str | Unset):

    Raises:
        errors.UnexpectedStatus: If the server returns an undocumented status code and Client.raise_on_unexpected_status is True.
        httpx2.TimeoutException: If the request takes longer than Client.timeout.

    Returns:
        APIError | str
    """

    return (
        await asyncio_detailed(
            project_id=project_id,
            session_id=session_id,
            run_id=run_id,
            client=client,
            last_event_id=last_event_id,
        )
    ).parsed
