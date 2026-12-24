from enum import StrEnum


class SkillBundleSourceType(StrEnum):
    ARCHIVE = "archive"
    GITHUB = "github"
    INLINE = "inline"

    def __str__(self) -> str:
        return str(self.value)
