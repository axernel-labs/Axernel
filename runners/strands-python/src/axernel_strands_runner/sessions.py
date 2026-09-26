"""Prepare native Strands sessions and save agent progress."""

import asyncio
import re
import uuid
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path
from typing import Literal

from strands import Agent
from strands.session import SnapshotSessionManager
from strands.storage import LocalFileStorage
from strands.vended_plugins.skills import Skill

from .protocol import RunRequest
from .redaction import SecretRedactor
from .skills import load_selected_skills

RUNNER_AGENT_ID = "axernel-agent"
MAX_ID_ATTEMPTS = 16
_SESSION_ID = re.compile(r"^[a-z0-9_-]{1,128}$")
type PreparationCode = Literal["SESSION_NOT_FOUND", "INITIALIZATION_FAILED"]


class SessionPreparationError(Exception):
    def __init__(self, code: PreparationCode, message: str) -> None:
        super().__init__(message)
        self.code = code


class SessionCompletionError(Exception):
    code: Literal["SESSION_SAVE_FAILED"] = "SESSION_SAVE_FAILED"


@dataclass(frozen=True)
class PreparedSession:
    session_id: str
    mode: Literal["fresh", "resumed"]
    agent_id: str
    storage: LocalFileStorage
    manager: SnapshotSessionManager
    skills: tuple[Skill, ...]


def _prepared(
    root: Path, session_id: str, mode: Literal["fresh", "resumed"], skills: tuple[Skill, ...]
) -> PreparedSession:
    storage = LocalFileStorage(str(root))
    manager = SnapshotSessionManager(session_id, storage=storage, save_latest_on="message")
    return PreparedSession(session_id, mode, RUNNER_AGENT_ID, storage, manager, skills)


def _prepare_fresh(
    request: RunRequest, skills: tuple[Skill, ...], create_session_id: Callable[[], str]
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
            return _prepared(root, session_id, "fresh", skills)
    except SessionPreparationError:
        raise
    except OSError as error:
        raise SessionPreparationError(
            "INITIALIZATION_FAILED", "Could not initialize session storage"
        ) from error
    raise SessionPreparationError("INITIALIZATION_FAILED", "Could not allocate a unique session ID")


def _prepare_resume(request: RunRequest, skills: tuple[Skill, ...]) -> PreparedSession:
    assert request.session_id is not None
    session_id = request.session_id
    root = Path(request.session_directory) / session_id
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
    return _prepared(root, session_id, "resumed", skills)


def prepare_session(
    request: RunRequest,
    *,
    create_session_id: Callable[[], str] = lambda: str(uuid.uuid4()),
) -> PreparedSession:
    try:
        skills = load_selected_skills(request.configuration.skills or [])
    except (OSError, ValueError) as error:
        raise SessionPreparationError(
            "INITIALIZATION_FAILED", "Selected skills could not be loaded"
        ) from error
    if request.session_id is None:
        return _prepare_fresh(request, skills, create_session_id)
    return _prepare_resume(request, skills)


def _redact_assistant_messages(agent: Agent, redactor: SecretRedactor) -> None:
    for message in agent.messages:
        if message["role"] != "assistant":
            continue
        for block in message["content"]:
            if "text" in block:
                block["text"] = redactor.text(block["text"])


def complete_session(session: PreparedSession, agent: Agent, redactor: SecretRedactor) -> None:
    try:
        _redact_assistant_messages(agent, redactor)
        asyncio.run(session.manager.save_snapshot(agent, is_latest=True))
    except Exception as error:
        raise SessionCompletionError("Could not save the completed session") from error
