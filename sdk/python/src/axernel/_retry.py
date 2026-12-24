import asyncio
import time
from typing import Any

import httpx2

from .errors import APIError

_RETRY_STATUSES = {429, 502, 503, 504}
_NETWORK_ERRORS = (httpx2.NetworkError, httpx2.TimeoutException, httpx2.RemoteProtocolError)


def _repeatable(request: httpx2.Request) -> bool:
    if "text/event-stream" in request.headers.get("Accept", "").lower():
        return False
    if not isinstance(request.stream, httpx2.ByteStream):
        return False
    return request.method == "GET" or bool(request.headers.get("Idempotency-Key"))


class RetryClient(httpx2.Client):
    def __init__(self, *, max_retries: int, **kwargs: Any) -> None:
        super().__init__(**kwargs)
        self._max_retries = max_retries

    def send(self, request: httpx2.Request, **kwargs: Any) -> httpx2.Response:
        if not _repeatable(request):
            return super().send(request, **kwargs)

        delay = 0.5
        for _ in range(self._max_retries):
            try:
                return super().send(request, **kwargs)
            except APIError as error:
                if error.status_code not in _RETRY_STATUSES:
                    raise
            except _NETWORK_ERRORS:
                pass
            time.sleep(delay)
            delay = min(2 * delay, 30)
        return super().send(request, **kwargs)


class AsyncRetryClient(httpx2.AsyncClient):
    def __init__(self, *, max_retries: int, **kwargs: Any) -> None:
        super().__init__(**kwargs)
        self._max_retries = max_retries

    async def send(self, request: httpx2.Request, **kwargs: Any) -> httpx2.Response:
        if not _repeatable(request):
            return await super().send(request, **kwargs)

        delay = 0.5
        for _ in range(self._max_retries):
            try:
                return await super().send(request, **kwargs)
            except APIError as error:
                if error.status_code not in _RETRY_STATUSES:
                    raise
            except _NETWORK_ERRORS:
                pass
            await asyncio.sleep(delay)
            delay = min(2 * delay, 30)
        return await super().send(request, **kwargs)
