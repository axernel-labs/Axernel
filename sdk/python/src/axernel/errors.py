from typing import Self

import httpx2


class NotFoundError(LookupError):
    """No resource matched the requested name."""


class APIError(Exception):
    """An unsuccessful HTTP response from Axernel."""

    def __init__(self, status_code: int, message: str, *, code: str | None = None) -> None:
        super().__init__(message)
        self.status_code = status_code
        self.code = code

    @classmethod
    def from_response(cls, response: httpx2.Response) -> Self:
        try:
            body = response.json()
        except ValueError:
            body = None

        match body:
            case {"code": str(code), "message": str(message)}:
                return cls(response.status_code, message, code=code)
            case _:
                return cls(response.status_code, f"HTTP {response.status_code}")
