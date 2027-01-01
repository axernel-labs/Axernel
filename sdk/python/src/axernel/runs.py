from __future__ import annotations

import asyncio
import time
from collections.abc import AsyncGenerator, AsyncIterator, Generator, Iterator, Mapping
from pathlib import Path
from typing import Unpack
from uuid import UUID, uuid4

from ._generated import models as api
from ._generated.api.runs import cancel_run, create_run, get_run, list_runs
from ._generated.client import Client
from ._pagination import paginate, paginate_async
from ._stream import follow_stream, follow_stream_async
from .events import AuditRecord, RunEvent, decode_audit, decode_event
from .files import Artifact, AsyncArtifact, _download_to, _download_to_async
from .run_data import RunData
from .run_params import RunOptions, create_request, reply_input, task_input

_POLL_INTERVAL = 1.0


def _artifacts_zip_url(runs: Runs | AsyncRuns, run_id: UUID) -> str:
    session = f"/api/v1/projects/{runs._project_id}/sessions/{runs._session_id}"
    return f"{session}/runs/{run_id}/artifacts.zip"


class Run(RunData):
    def __init__(self, data: api.Run | api.APIError | None, runs: Runs) -> None:
        super().__init__(data)
        self._runs = runs
        self.artifacts = [
            Artifact(runs._client, runs._project_id, item) for item in self._artifacts
        ]

    def download_artifacts_zip(self, path: str | Path) -> None:
        client = self._runs._client.get_httpx_client()
        _download_to(client, _artifacts_zip_url(self._runs, self.id), path)

    def events(self) -> Generator[RunEvent, None, None]:
        """Replay the run's activity and follow it until the stream ends."""
        return follow_stream(self._runs, self.id, "events", decode_event)

    def audit(self) -> Generator[AuditRecord, None, None]:
        """Stream redacted tool inputs and outputs."""
        return follow_stream(self._runs, self.id, "audit", decode_audit)

    def wait(self, *, timeout: float | None = None) -> Run:
        """Return the finished run. The optional polling timeout is in seconds."""
        if self.ended:
            return self

        deadline = None if timeout is None else time.monotonic() + timeout
        while True:
            if deadline is not None and time.monotonic() >= deadline:
                raise TimeoutError(f"Timed out waiting for run {self.id}.")
            current = self._runs.get(self.id)
            if current.ended:
                return current
            delay = _POLL_INTERVAL
            if deadline is not None:
                delay = min(delay, max(0, deadline - time.monotonic()))
            time.sleep(delay)

    def cancel(self) -> Run:
        """Request cancellation. Call wait() to wait for it to finish."""
        return self._runs.cancel(self.id)

    def reply(self, answers: Mapping[str, str], **options: Unpack[RunOptions]) -> Run:
        """Start a new run with answers keyed by question ID."""
        return self._runs.reply(self.id, answers, **options)


class AsyncRun(RunData):
    def __init__(self, data: api.Run | api.APIError | None, runs: AsyncRuns) -> None:
        super().__init__(data)
        self._runs = runs
        self.artifacts = [
            AsyncArtifact(runs._client, runs._project_id, item) for item in self._artifacts
        ]

    async def download_artifacts_zip(self, path: str | Path) -> None:
        client = self._runs._client.get_async_httpx_client()
        await _download_to_async(client, _artifacts_zip_url(self._runs, self.id), path)

    def events(self) -> AsyncGenerator[RunEvent, None]:
        """Replay the run's activity and follow it until the stream ends."""
        return follow_stream_async(self._runs, self.id, "events", decode_event)

    def audit(self) -> AsyncGenerator[AuditRecord, None]:
        """Stream redacted tool inputs and outputs."""
        return follow_stream_async(self._runs, self.id, "audit", decode_audit)

    async def wait(self, *, timeout: float | None = None) -> AsyncRun:
        """Return the finished run. The optional polling timeout is in seconds."""
        if self.ended:
            return self

        async with asyncio.timeout(timeout):
            while True:
                current = await self._runs.get(self.id)
                if current.ended:
                    return current
                await asyncio.sleep(_POLL_INTERVAL)

    async def cancel(self) -> AsyncRun:
        """Request cancellation. Call wait() to wait for it to finish."""
        return await self._runs.cancel(self.id)

    async def reply(self, answers: Mapping[str, str], **options: Unpack[RunOptions]) -> AsyncRun:
        """Start a new run with answers keyed by question ID."""
        return await self._runs.reply(self.id, answers, **options)


class Runs:
    def __init__(self, client: Client, project_id: UUID, session_id: UUID) -> None:
        self._client = client
        self._project_id = project_id
        self._session_id = session_id

    def create(
        self, *, input: object, replace_pending_input: bool = False, **options: Unpack[RunOptions]
    ) -> Run:
        body = create_request(task_input(input), options, replace_pending_input)
        return self._create(body, options.get("idempotency_key"))

    def reply(
        self, run_id: UUID | str, answers: Mapping[str, str], **options: Unpack[RunOptions]
    ) -> Run:
        if isinstance(run_id, str):
            run_id = UUID(run_id)
        body = create_request(reply_input(run_id, answers), options)
        return self._create(body, options.get("idempotency_key"))

    def _create(self, body: api.CreateRunRequest, key: str | None) -> Run:
        result = create_run.sync(
            self._project_id,
            self._session_id,
            client=self._client,
            body=body,
            idempotency_key=key or str(uuid4()),
        )
        return Run(result, self)

    def get(self, run_id: UUID | str) -> Run:
        if isinstance(run_id, str):
            run_id = UUID(run_id)
        result = get_run.sync(self._project_id, self._session_id, run_id, client=self._client)
        return Run(result, self)

    def list(self) -> Iterator[Run]:
        for item in paginate(
            lambda page, size: list_runs.sync(
                self._project_id, self._session_id, client=self._client, page=page, page_size=size
            )
        ):
            yield Run(item, self)

    def cancel(self, run_id: UUID | str) -> Run:
        if isinstance(run_id, str):
            run_id = UUID(run_id)
        result = cancel_run.sync(self._project_id, self._session_id, run_id, client=self._client)
        return Run(result, self)


class AsyncRuns:
    def __init__(self, client: Client, project_id: UUID, session_id: UUID) -> None:
        self._client = client
        self._project_id = project_id
        self._session_id = session_id

    async def create(
        self, *, input: object, replace_pending_input: bool = False, **options: Unpack[RunOptions]
    ) -> AsyncRun:
        body = create_request(task_input(input), options, replace_pending_input)
        return await self._create(body, options.get("idempotency_key"))

    async def reply(
        self, run_id: UUID | str, answers: Mapping[str, str], **options: Unpack[RunOptions]
    ) -> AsyncRun:
        if isinstance(run_id, str):
            run_id = UUID(run_id)
        body = create_request(reply_input(run_id, answers), options)
        return await self._create(body, options.get("idempotency_key"))

    async def _create(self, body: api.CreateRunRequest, key: str | None) -> AsyncRun:
        result = await create_run.asyncio(
            self._project_id,
            self._session_id,
            client=self._client,
            body=body,
            idempotency_key=key or str(uuid4()),
        )
        return AsyncRun(result, self)

    async def get(self, run_id: UUID | str) -> AsyncRun:
        if isinstance(run_id, str):
            run_id = UUID(run_id)
        result = await get_run.asyncio(
            self._project_id, self._session_id, run_id, client=self._client
        )
        return AsyncRun(result, self)

    async def list(self) -> AsyncIterator[AsyncRun]:
        async for item in paginate_async(
            lambda page, size: list_runs.asyncio(
                self._project_id, self._session_id, client=self._client, page=page, page_size=size
            )
        ):
            yield AsyncRun(item, self)

    async def cancel(self, run_id: UUID | str) -> AsyncRun:
        if isinstance(run_id, str):
            run_id = UUID(run_id)
        result = await cancel_run.asyncio(
            self._project_id, self._session_id, run_id, client=self._client
        )
        return AsyncRun(result, self)
