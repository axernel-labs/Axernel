from __future__ import annotations

import asyncio
import time
from collections.abc import AsyncGenerator, Callable, Generator
from typing import TYPE_CHECKING, Literal, TypeVar
from uuid import UUID

import httpx2

from ._generated.models import APIErrorCode, RunStatusPhase
from ._retry import _NETWORK_ERRORS, _RETRY_STATUSES
from .errors import APIError

if TYPE_CHECKING:
    from .run_data import RunData
    from .runs import AsyncRuns, Runs

T = TypeVar("T")
_StreamName = Literal["events", "audit"]
_MAX_EVENT_SIZE = 2 * 1024 * 1024
_RECONNECT_DELAY = 1.0
_DISCONNECTS = (APIError, EOFError, *_NETWORK_ERRORS)


def _decode(message: httpx2.ServerSentEvent, convert: Callable[[dict[str, object]], T]) -> T:
    try:
        data = message.json()
        if not isinstance(data, dict):
            raise ValueError("Expected a JSON object.")
        if message.event == "stream.error":
            code, detail = data["code"], data["message"]
            if not isinstance(code, str) or not isinstance(detail, str):
                raise ValueError("Expected an error code and message.")
            raise APIError(0, detail, code=code)
        return convert(data)
    except (ValueError, KeyError, TypeError, AttributeError) as error:
        raise ValueError(f"Invalid {message.event} payload.") from error


def _temporary(error: Exception) -> bool:
    if isinstance(error, APIError):
        return error.status_code == 0 or error.status_code in _RETRY_STATUSES
    return True


def _empty_stream(run: RunData, headers: dict[str, str], error: Exception) -> bool:
    return (
        run.execution_started_at is None
        and run.phase != RunStatusPhase.COMPLETED
        and "Last-Event-ID" not in headers
        and isinstance(error, APIError)
        and error.code == APIErrorCode.STREAM_NOT_READY
    )


def follow_stream(
    runs: Runs, run_id: UUID, name: _StreamName, convert: Callable[[dict[str, object]], T]
) -> Generator[T, None, None]:
    path = f"/api/v1/projects/{runs._project_id}/sessions/{runs._session_id}/runs/{run_id}/{name}"
    client = runs._client.get_httpx_client()
    headers: dict[str, str] = {}
    final_run = None
    while True:
        try:
            with client.sse(path, headers=headers, max_event_size=_MAX_EVENT_SIZE) as stream:
                for message in stream:
                    if message.event == "stream.end":
                        return
                    item = _decode(message, convert)
                    headers["Last-Event-ID"] = message.id
                    yield item
            raise EOFError(f"The {name} stream closed before stream.end.")
        except _DISCONNECTS as error:
            if final_run and _empty_stream(final_run, headers, error):
                return
            if final_run or not _temporary(error):
                raise
            run = runs.get(run_id)
            if run.ended:
                final_run = run
        time.sleep(_RECONNECT_DELAY)


async def follow_stream_async(
    runs: AsyncRuns, run_id: UUID, name: _StreamName, convert: Callable[[dict[str, object]], T]
) -> AsyncGenerator[T, None]:
    path = f"/api/v1/projects/{runs._project_id}/sessions/{runs._session_id}/runs/{run_id}/{name}"
    client = runs._client.get_async_httpx_client()
    headers: dict[str, str] = {}
    final_run = None
    while True:
        try:
            async with client.sse(path, headers=headers, max_event_size=_MAX_EVENT_SIZE) as stream:
                async for message in stream:
                    if message.event == "stream.end":
                        return
                    item = _decode(message, convert)
                    headers["Last-Event-ID"] = message.id
                    yield item
            raise EOFError(f"The {name} stream closed before stream.end.")
        except _DISCONNECTS as error:
            if final_run and _empty_stream(final_run, headers, error):
                return
            if final_run or not _temporary(error):
                raise
            run = await runs.get(run_id)
            if run.ended:
                final_run = run
        await asyncio.sleep(_RECONNECT_DELAY)
