"""Load only requested Agent Skills and identify their exact contents."""

import hashlib
import stat
from collections.abc import Sequence
from dataclasses import dataclass
from pathlib import Path

from strands.vended_plugins.skills import Skill


@dataclass(frozen=True)
class SkillIdentity:
    name: str
    sha256: str


@dataclass(frozen=True)
class SelectedSkills:
    skills: tuple[Skill, ...]
    identities: tuple[SkillIdentity, ...]


def _skill_files(root: Path) -> list[Path]:
    if not stat.S_ISDIR(root.lstat().st_mode):
        raise ValueError(f"Skill directory is not a directory: {root}")
    files: list[Path] = []

    def collect(directory: Path) -> None:
        for child in directory.iterdir():
            mode = child.lstat().st_mode
            relative = child.relative_to(root)
            if stat.S_ISLNK(mode):
                raise ValueError(f"Skill contains a symbolic link: {relative}")
            if stat.S_ISDIR(mode):
                collect(child)
            elif stat.S_ISREG(mode):
                files.append(child)
            else:
                raise ValueError(f"Skill contains an unsupported file: {relative}")

    collect(root)
    return sorted(files, key=lambda file: file.relative_to(root).as_posix())


def _skill_digest(root: Path) -> str:
    digest = hashlib.sha256()
    for file in _skill_files(root):
        relative = file.relative_to(root).as_posix()
        mode = file.lstat().st_mode
        if not stat.S_ISREG(mode):
            raise ValueError(f"Skill file changed while loading: {relative}")
        content_digest = hashlib.sha256()
        with file.open("rb") as source:
            for chunk in iter(lambda: source.read(1024 * 1024), b""):
                content_digest.update(chunk)
        digest.update(relative.encode())
        digest.update(b"\0")
        digest.update(str(stat.S_IMODE(mode)).encode())
        digest.update(b"\0")
        digest.update(content_digest.hexdigest().encode())
        digest.update(b"\n")
    return digest.hexdigest()


def load_selected_skills(directories: Sequence[str]) -> SelectedSkills:
    entries = [
        (Skill.from_file(directory, strict=True), _skill_digest(Path(directory)))
        for directory in directories
    ]
    identities = tuple(
        sorted(
            (SkillIdentity(skill.name, digest) for skill, digest in entries),
            key=lambda identity: identity.name,
        )
    )
    if len({identity.name for identity in identities}) != len(identities):
        raise ValueError("Selected skill names must be unique")
    return SelectedSkills(tuple(skill for skill, _ in entries), identities)
