from __future__ import annotations

import asyncio
from collections.abc import AsyncIterator, Awaitable, Callable, Iterator
from contextlib import contextmanager
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path
from typing import BinaryIO
from uuid import UUID

import httpx2

from ._generated import models as api
from ._generated.client import Client
from ._pagination import paginate, paginate_async
from .ownership import ResourceOwner


@dataclass(frozen=True)
class File:
    id: UUID
    name: str
    media_type: str
    size_bytes: int
    sha256: str
    created_at: datetime
    organisation_id: UUID
    project_id: UUID | None

    @property
    def owner(self) -> ResourceOwner:
        return ResourceOwner.PROJECT if self.project_id else ResourceOwner.ORGANISATION


def _file(data: api.File) -> File:
    return File(
        id=data.id,
        name=data.name,
        media_type=data.media_type,
        size_bytes=data.size_bytes,
        sha256=data.sha256,
        created_at=data.created_at,
        organisation_id=data.org_id,
        project_id=data.project_id or None,
    )


_Source = str | Path | bytes | BinaryIO


@contextmanager
def _upload(
    source: _Source, name: str | None, media_type: str
) -> Iterator[tuple[str, bytes | BinaryIO, str]]:
    if "/" not in media_type or not media_type.isprintable():
        raise ValueError("Invalid file media type.")
    if name is None and isinstance(source, str | Path):
        name = Path(source).name
    if not name or not name.strip():
        raise ValueError("Provide a file name for the upload.")

    if isinstance(source, str | Path):
        with Path(source).open("rb") as stream:
            yield name, stream, media_type
    else:
        yield name, source, media_type


@contextmanager
def _destination(path: str | Path) -> Iterator[BinaryIO]:
    target = Path(path)
    stream = target.open("xb")
    try:
        with stream:
            yield stream
    except BaseException:
        target.unlink(missing_ok=True)
        raise


def _download_to(client: httpx2.Client, url: str, path: str | Path) -> None:
    with client.stream("GET", url) as response, _destination(path) as stream:
        for chunk in response.iter_bytes():
            stream.write(chunk)


async def _download_to_async(client: httpx2.AsyncClient, url: str, path: str | Path) -> None:
    async with client.stream("GET", url) as response:
        with _destination(path) as stream:
            async for chunk in response.aiter_bytes():
                await asyncio.to_thread(stream.write, chunk)


class Files:
    def __init__(self, client: Client, owner: UUID | Callable[[], UUID]) -> None:
        self._api = client.get_httpx_client()
        self._owner = owner

    def _path(self) -> str:
        if isinstance(self._owner, UUID):
            return f"/api/v1/projects/{self._owner}/files"
        return f"/api/v1/organisations/{self._owner()}/files"

    def upload(
        self,
        source: _Source,
        *,
        name: str | None = None,
        media_type: str = "application/octet-stream",
    ) -> File:
        """Upload a local path, or pass bytes or a binary stream with a name."""
        with _upload(source, name, media_type) as part:
            response = self._api.post(self._path(), files={"file": part})
        return _file(api.File.from_dict(response.json()))

    def get(self, file_id: UUID | str) -> File:
        response = self._api.get(f"{self._path()}/{UUID(str(file_id))}")
        return _file(api.File.from_dict(response.json()))

    def list(self) -> Iterator[File]:
        path = self._path()

        def fetch(page: int, size: int) -> api.FileList:
            response = self._api.get(path, params={"page": page, "page_size": size})
            return api.FileList.from_dict(response.json())

        for item in paginate(fetch):
            yield _file(item)

    def download(self, file_id: UUID | str) -> bytes:
        return self._api.get(f"{self._path()}/{UUID(str(file_id))}/content").content

    def download_to(self, file_id: UUID | str, path: str | Path) -> None:
        """Stream the file to a new local path."""
        _download_to(self._api, f"{self._path()}/{UUID(str(file_id))}/content", path)


class AsyncFiles:
    def __init__(self, client: Client, owner: UUID | Callable[[], Awaitable[UUID]]) -> None:
        self._api = client.get_async_httpx_client()
        self._owner = owner

    async def _path(self) -> str:
        if isinstance(self._owner, UUID):
            return f"/api/v1/projects/{self._owner}/files"
        return f"/api/v1/organisations/{await self._owner()}/files"

    async def upload(
        self,
        source: _Source,
        *,
        name: str | None = None,
        media_type: str = "application/octet-stream",
    ) -> File:
        """Upload a local path, or pass bytes or a binary stream with a name."""
        with _upload(source, name, media_type) as part:
            response = await self._api.post(await self._path(), files={"file": part})
        return _file(api.File.from_dict(response.json()))

    async def get(self, file_id: UUID | str) -> File:
        response = await self._api.get(f"{await self._path()}/{UUID(str(file_id))}")
        return _file(api.File.from_dict(response.json()))

    async def list(self) -> AsyncIterator[File]:
        path = await self._path()

        async def fetch(page: int, size: int) -> api.FileList:
            response = await self._api.get(path, params={"page": page, "page_size": size})
            return api.FileList.from_dict(response.json())

        async for item in paginate_async(fetch):
            yield _file(item)

    async def download(self, file_id: UUID | str) -> bytes:
        response = await self._api.get(f"{await self._path()}/{UUID(str(file_id))}/content")
        return response.content

    async def download_to(self, file_id: UUID | str, path: str | Path) -> None:
        """Stream the file to a new local path."""
        await _download_to_async(
            self._api, f"{await self._path()}/{UUID(str(file_id))}/content", path
        )


@dataclass(frozen=True)
class _ArtifactData:
    id: UUID
    name: str
    relative_path: str
    size_bytes: int
    media_type: str | None


class Artifact(_ArtifactData):
    def __init__(self, client: Client, project_id: UUID, data: api.RunArtifact) -> None:
        super().__init__(
            id=data.artifact_id,
            name=data.name,
            relative_path=data.relative_path,
            size_bytes=data.size_bytes,
            media_type=data.media_type or None,
        )
        self._api = client.get_httpx_client()
        self._url = f"/api/v1/projects/{project_id}/artifacts/{self.id}/content"

    def download(self) -> bytes:
        return self._api.get(self._url).content

    def download_to(self, path: str | Path) -> None:
        """Stream the artifact to a new local path."""
        _download_to(self._api, self._url, path)


class AsyncArtifact(_ArtifactData):
    def __init__(self, client: Client, project_id: UUID, data: api.RunArtifact) -> None:
        super().__init__(
            id=data.artifact_id,
            name=data.name,
            relative_path=data.relative_path,
            size_bytes=data.size_bytes,
            media_type=data.media_type or None,
        )
        self._api = client.get_async_httpx_client()
        self._url = f"/api/v1/projects/{project_id}/artifacts/{self.id}/content"

    async def download(self) -> bytes:
        return (await self._api.get(self._url)).content

    async def download_to(self, path: str | Path) -> None:
        """Stream the artifact to a new local path."""
        await _download_to_async(self._api, self._url, path)
