from enum import StrEnum


class SessionSort(StrEnum):
    SESSION_SORT_NEWEST = "newest"
    SESSION_SORT_OLDEST = "oldest"

    def __str__(self) -> str:
        return str(self.value)
