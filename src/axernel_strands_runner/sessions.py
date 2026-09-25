"""Prepare resumable Python SDK sessions and commit accepted turns."""

import asyncio
import os
import re
import tempfile
import uuid
from collections.abc import Callable
from dataclasses import dataclass
from datetime import UTC, datetime
from importlib.metadata import version
from pathlib import Path
from typing import Literal

from pydantic import BaseModel, ConfigDict, ValidationError
from pydantic.alias_generators import to_camel
from strands import Agent
from strands.session import SnapshotSessionManager
from strands.storage import LocalFileStorage

from .protocol import RunRequest
from .redaction import SecretRedactor
from .skills import SelectedSkills, SkillIdentity, load_selected_skills

MANIFEST_SCHEMA_VERSION = 1
RUNNER_AGENT_ID = "axernel-agent"
MAX_ID_ATTEMPTS = 16
_SESSION_ID = re.compile(r"^[a-z0-9_-]{1,128}$")
type PreparationCode = Literal[
    "SESSION_NOT_FOUND",
    "SESSION_INCOMPATIBLE",
    "SESSION_CORRUPT",
    "SESSION_INCOMPLETE",
    "INITIALIZATION_FAILED",
]


class SessionPreparationError(Exception):
    def __init__(self, code: PreparationCode, message: str) -> None:
        super().__init__(message)
        self.code = code


class SessionCompletionError(Exception):
    code: Literal["SESSION_SAVE_FAILED"] = "SESSION_SAVE_FAILED"


class _ManifestSkill(BaseModel):
    model_config = ConfigDict(extra="forbid", frozen=True, strict=True)

    name: str
    sha256: str


class _Manifest(BaseModel):
    model_config = ConfigDict(
        alias_generator=to_camel, populate_by_name=True, extra="forbid", frozen=True, strict=True
    )

    schema_version: int
    runner_version: str
    sdk_version: str
    harness_version: str
    session_id: str
    agent_id: str
    state: Literal["in_progress", "completed"]
    updated_at: str
    skills: list[_ManifestSkill]


@dataclass(frozen=True)
class PreparedSession:
    session_id: str
    mode: Literal["fresh", "resumed"]
    agent_id: str
    root: Path
    storage: LocalFileStorage
    manager: SnapshotSessionManager
    selected_skills: SelectedSkills


def _current_manifest(
    session_id: str,
    state: Literal["in_progress", "completed"],
    identities: tuple[SkillIdentity, ...],
    now: Callable[[], datetime],
) -> _Manifest:
    return _Manifest(
        schema_version=MANIFEST_SCHEMA_VERSION,
        runner_version=version("axernel-strands-runner"),
        sdk_version=version("strands-agents"),
        harness_version=version("strands-harness"),
        session_id=session_id,
        agent_id=RUNNER_AGENT_ID,
        state=state,
        updated_at=now().isoformat(timespec="milliseconds"),
        skills=[_ManifestSkill(name=item.name, sha256=item.sha256) for item in identities],
    )


def _write_manifest(root: Path, manifest: _Manifest) -> None:
    destination = root / "manifest.json"
    temporary: Path | None = None
    try:
        with tempfile.NamedTemporaryFile(dir=root, prefix=".manifest-", delete=False) as output:
            temporary = Path(output.name)
            output.write(manifest.model_dump_json(by_alias=True).encode())
            output.flush()
            os.fsync(output.fileno())
        os.replace(temporary, destination)
    finally:
        if temporary is not None:
            temporary.unlink(missing_ok=True)


def _prepared(
    root: Path, session_id: str, mode: Literal["fresh", "resumed"], skills: SelectedSkills
) -> PreparedSession:
    storage = LocalFileStorage(str(root))
    manager = SnapshotSessionManager(session_id, storage=storage, save_latest_on="trigger")
    return PreparedSession(session_id, mode, RUNNER_AGENT_ID, root, storage, manager, skills)


def _prepare_fresh(
    request: RunRequest,
    skills: SelectedSkills,
    create_session_id: Callable[[], str],
    now: Callable[[], datetime],
) -> PreparedSession:
    base = Path(request.session_directory)
    try:
        base.mkdir(parents=True, exist_ok=True, mode=0o700)
        for _ in range(MAX_ID_ATTEMPTS):
            session_id = create_session_id()
            if _SESSION_ID.fullmatch(session_id) is None:
                raise SessionPreparationError(
                    "INITIALIZATION_FAILED", "Generated session ID is invalid"
                )
            root = base / session_id
            try:
                root.mkdir(mode=0o700)
            except FileExistsError:
                continue
            _write_manifest(
                root, _current_manifest(session_id, "in_progress", skills.identities, now)
            )
            return _prepared(root, session_id, "fresh", skills)
    except SessionPreparationError:
        raise
    except OSError as error:
        raise SessionPreparationError(
            "INITIALIZATION_FAILED", "Could not initialize session storage"
        ) from error
    raise SessionPreparationError("INITIALIZATION_FAILED", "Could not allocate a unique session ID")


def _read_manifest(root: Path) -> _Manifest:
    try:
        raw = (root / "manifest.json").read_bytes()
    except FileNotFoundError as error:
        raise SessionPreparationError(
            "SESSION_NOT_FOUND", "Saved session manifest was not found"
        ) from error
    except OSError as error:
        raise SessionPreparationError(
            "SESSION_CORRUPT", "Saved session manifest could not be read"
        ) from error
    try:
        return _Manifest.model_validate_json(raw)
    except ValidationError as error:
        raise SessionPreparationError(
            "SESSION_CORRUPT", "Saved session manifest is invalid"
        ) from error


def _prepare_resume(
    request: RunRequest, skills: SelectedSkills, now: Callable[[], datetime]
) -> PreparedSession:
    assert request.session_id is not None
    session_id = request.session_id
    root = Path(request.session_directory) / session_id
    if not root.is_dir():
        raise SessionPreparationError("SESSION_NOT_FOUND", "Saved session state was not found")
    saved = _read_manifest(root)
    expected = _current_manifest(session_id, "completed", skills.identities, now)
    if (
        saved.schema_version != expected.schema_version
        or saved.runner_version != expected.runner_version
        or saved.sdk_version != expected.sdk_version
        or saved.harness_version != expected.harness_version
        or saved.session_id != session_id
        or saved.agent_id != RUNNER_AGENT_ID
        or saved.skills != expected.skills
    ):
        raise SessionPreparationError(
            "SESSION_INCOMPATIBLE", "Saved session is incompatible with this runner"
        )
    if saved.state != "completed":
        raise SessionPreparationError(
            "SESSION_INCOMPLETE", "Saved session did not complete its previous run"
        )
    snapshot = (
        root
        / "session"
        / session_id
        / "scopes"
        / "agent"
        / RUNNER_AGENT_ID
        / "snapshots"
        / "snapshot_latest.json"
    )
    if not snapshot.is_file():
        raise SessionPreparationError(
            "SESSION_NOT_FOUND", "Saved native session snapshot was not found"
        )
    try:
        _write_manifest(root, _current_manifest(session_id, "in_progress", skills.identities, now))
    except OSError as error:
        raise SessionPreparationError(
            "SESSION_CORRUPT", "Could not update session manifest"
        ) from error
    return _prepared(root, session_id, "resumed", skills)


def prepare_session(
    request: RunRequest,
    *,
    create_session_id: Callable[[], str] = lambda: str(uuid.uuid4()),
    now: Callable[[], datetime] = lambda: datetime.now(UTC),
) -> PreparedSession:
    try:
        skills = load_selected_skills(request.configuration.skills or [])
    except (OSError, ValueError) as error:
        code: PreparationCode = (
            "SESSION_INCOMPATIBLE" if request.session_id is not None else "INITIALIZATION_FAILED"
        )
        raise SessionPreparationError(code, "Selected skills could not be loaded") from error
    if request.session_id is None:
        return _prepare_fresh(request, skills, create_session_id, now)
    return _prepare_resume(request, skills, now)


def _redact_assistant_messages(agent: Agent, redactor: SecretRedactor) -> None:
    for message in agent.messages:
        if message["role"] != "assistant":
            continue
        for block in message["content"]:
            if "text" in block:
                block["text"] = redactor.text(block["text"])


def complete_session(
    session: PreparedSession,
    agent: Agent,
    redactor: SecretRedactor,
    *,
    now: Callable[[], datetime] = lambda: datetime.now(UTC),
) -> None:
    try:
        _redact_assistant_messages(agent, redactor)
        asyncio.run(session.manager.save_snapshot(agent, is_latest=True))
        _write_manifest(
            session.root,
            _current_manifest(
                session.session_id, "completed", session.selected_skills.identities, now
            ),
        )
    except Exception as error:
        raise SessionCompletionError("Could not save the completed session") from error
