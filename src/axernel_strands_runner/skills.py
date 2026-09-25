"""Load only the Agent Skills selected by the request."""

import stat
from collections.abc import Sequence
from pathlib import Path

from strands.vended_plugins.skills import Skill


def _validate_skill_files(root: Path) -> None:
    if not stat.S_ISDIR(root.lstat().st_mode):
        raise ValueError(f"Skill directory is not a directory: {root}")

    def check(directory: Path) -> None:
        for child in directory.iterdir():
            mode = child.lstat().st_mode
            relative = child.relative_to(root)
            if stat.S_ISLNK(mode):
                raise ValueError(f"Skill contains a symbolic link: {relative}")
            if stat.S_ISDIR(mode):
                check(child)
            elif not stat.S_ISREG(mode):
                raise ValueError(f"Skill contains an unsupported file: {relative}")

    check(root)


def load_selected_skills(directories: Sequence[str]) -> tuple[Skill, ...]:
    skills = tuple(Skill.from_file(directory, strict=True) for directory in directories)
    for directory in directories:
        _validate_skill_files(Path(directory))
    if len({skill.name for skill in skills}) != len(skills):
        raise ValueError("Selected skill names must be unique")
    return skills
