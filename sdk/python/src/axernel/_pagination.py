from collections.abc import AsyncIterator, Awaitable, Callable, Iterator
from itertools import count
from typing import Protocol, TypeVar

from ._generated.models import APIError as GeneratedAPIError

PAGE_SIZE = 100
Item = TypeVar("Item")


class Page(Protocol[Item]):
    items: list[Item]
    total_pages: int


PageResult = Page[Item] | GeneratedAPIError | None


def _require_page(result: PageResult[Item]) -> Page[Item]:
    if result is None or isinstance(result, GeneratedAPIError):
        raise RuntimeError("Axernel returned an unexpected list response.")
    if not isinstance(result.total_pages, int) or result.total_pages < 0:
        raise RuntimeError("Axernel returned an invalid page count.")
    return result


def paginate(fetch_page: Callable[[int, int], PageResult[Item]]) -> Iterator[Item]:
    for page in count(1):
        result = _require_page(fetch_page(page, PAGE_SIZE))
        yield from result.items

        if page >= result.total_pages:
            return


async def paginate_async(
    fetch_page: Callable[[int, int], Awaitable[PageResult[Item]]],
) -> AsyncIterator[Item]:
    for page in count(1):
        result = _require_page(await fetch_page(page, PAGE_SIZE))
        for item in result.items:
            yield item

        if page >= result.total_pages:
            return
