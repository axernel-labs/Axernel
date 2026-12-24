from collections.abc import AsyncIterable, Iterable
from typing import Protocol, TypeVar
from uuid import UUID

from .errors import NotFoundError


class NamedResource(Protocol):
    @property
    def id(self) -> UUID: ...

    @property
    def name(self) -> str: ...


Item = TypeVar("Item", bound=NamedResource)


def find_by_name(items: Iterable[Item], kind: str, name: str) -> Item:
    matches = [item for item in items if item.name == name]
    return _unique_match(matches, kind, name)


async def find_by_name_async(items: AsyncIterable[Item], kind: str, name: str) -> Item:
    matches = [item async for item in items if item.name == name]
    return _unique_match(matches, kind, name)


def _unique_match(matches: list[Item], kind: str, name: str) -> Item:
    if not matches:
        raise NotFoundError(f"No {kind} named {name!r}.")
    if len(matches) > 1:
        ids = ", ".join(str(item.id) for item in matches)
        raise ValueError(f"Multiple {kind}s named {name!r}. Select by ID ({ids}).")
    return matches[0]
