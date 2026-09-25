"""A saved Python session can be resumed by a new agent process."""

import json
import shutil
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

import pytest
from strands import Agent

from axernel_strands_runner.protocol import RunRequest
from axernel_strands_runner.redaction import SecretRedactor
from axernel_strands_runner.sessions import (
    RUNNER_AGENT_ID,
    SessionCompletionError,
    SessionPreparationError,
    complete_session,
    prepare_session,
)

from .fixtures import valid_request
from .test_agent_runtime import ScriptedModel
from .test_skills import skill


def request(
    root: Path, *, session_id: str | None = None, skills: list[str] | None = None
) -> RunRequest:
    wire = valid_request()
    wire["sessionDirectory"] = str(root / "sessions")
    configuration = wire["configuration"]
    assert isinstance(configuration, dict)
    wire["configuration"] = {**configuration, "skills": skills or [], "mcpServers": {}}
    if session_id is not None:
        wire["sessionId"] = session_id
    return RunRequest.model_validate(wire)


def fixed_time() -> datetime:
    return datetime(2026, 9, 25, tzinfo=UTC)


def agent(session: Any) -> Agent:
    return Agent(
        agent_id=RUNNER_AGENT_ID,
        model=ScriptedModel(),
        tools=[],
        session_manager=session.manager,
        storage=session.storage,
        callback_handler=None,
    )


def test_fresh_ids_do_not_overwrite_and_explicit_missing_resume_fails(tmp_path: Path) -> None:
    identifiers = iter(["session-first", "session-first", "session-second"])
    fresh = request(tmp_path)
    first = prepare_session(fresh, create_session_id=lambda: next(identifiers), now=fixed_time)
    second = prepare_session(fresh, create_session_id=lambda: next(identifiers), now=fixed_time)

    assert (first.session_id, first.mode) == ("session-first", "fresh")
    assert (second.session_id, second.mode) == ("session-second", "fresh")
    assert first.manager.session_id == "session-first"
    with pytest.raises(SessionPreparationError) as failure:
        prepare_session(request(tmp_path, session_id="missing"))
    assert failure.value.code == "SESSION_NOT_FOUND"


def test_native_snapshot_restores_prior_messages_in_new_agent(tmp_path: Path) -> None:
    first = prepare_session(
        request(tmp_path), create_session_id=lambda: "session-resume", now=fixed_time
    )
    first_agent = agent(first)
    first_agent("Remember the value alpha.")
    complete_session(first, first_agent, SecretRedactor([]), now=fixed_time)

    resumed = prepare_session(request(tmp_path, session_id=first.session_id), now=fixed_time)
    resumed_agent = agent(resumed)

    assert resumed.mode == "resumed"
    assert "Remember the value alpha." in json.dumps(resumed_agent.messages)
    assert "Done." in json.dumps(resumed_agent.messages)


def test_incomplete_corrupt_and_incompatible_sessions_fail_explicitly(tmp_path: Path) -> None:
    fresh = prepare_session(request(tmp_path), create_session_id=lambda: "session-check")
    with pytest.raises(SessionPreparationError) as incomplete:
        prepare_session(request(tmp_path, session_id=fresh.session_id))
    assert incomplete.value.code == "SESSION_INCOMPLETE"

    manifest = tmp_path / "sessions" / fresh.session_id / "manifest.json"
    manifest.write_text("{", encoding="utf-8")
    with pytest.raises(SessionPreparationError) as corrupt:
        prepare_session(request(tmp_path, session_id=fresh.session_id))
    assert corrupt.value.code == "SESSION_CORRUPT"

    other = prepare_session(request(tmp_path), create_session_id=lambda: "session-version")
    version_manifest = tmp_path / "sessions" / other.session_id / "manifest.json"
    saved = json.loads(version_manifest.read_text(encoding="utf-8"))
    saved["sdkVersion"] = "0.0.0"
    version_manifest.write_text(json.dumps(saved), encoding="utf-8")
    with pytest.raises(SessionPreparationError) as incompatible:
        prepare_session(request(tmp_path, session_id=other.session_id))
    assert incompatible.value.code == "SESSION_INCOMPATIBLE"


def test_missing_native_snapshot_rejects_completed_manifest(tmp_path: Path) -> None:
    fresh = prepare_session(request(tmp_path), create_session_id=lambda: "session-no-snapshot")
    manifest = tmp_path / "sessions" / fresh.session_id / "manifest.json"
    saved = json.loads(manifest.read_text(encoding="utf-8"))
    saved["state"] = "completed"
    manifest.write_text(json.dumps(saved), encoding="utf-8")

    with pytest.raises(SessionPreparationError) as missing:
        prepare_session(request(tmp_path, session_id=fresh.session_id))
    assert missing.value.code == "SESSION_NOT_FOUND"


def test_changed_skill_is_incompatible_but_relocated_skill_resumes(tmp_path: Path) -> None:
    original = skill(tmp_path / "original" / "review", name="review")
    reference = original / "references" / "checklist.md"
    reference.parent.mkdir()
    reference.write_text("Check correctness.", encoding="utf-8")
    first = prepare_session(
        request(tmp_path, skills=[str(original)]), create_session_id=lambda: "session-skills"
    )
    first_agent = agent(first)
    first_agent("Remember the review task.")
    complete_session(first, first_agent, SecretRedactor([]))

    reference.write_text("Skip correctness.", encoding="utf-8")
    with pytest.raises(SessionPreparationError) as changed:
        prepare_session(request(tmp_path, session_id=first.session_id, skills=[str(original)]))
    assert changed.value.code == "SESSION_INCOMPATIBLE"

    reference.write_text("Check correctness.", encoding="utf-8")
    relocated = tmp_path / "relocated" / "review"
    shutil.copytree(original, relocated)
    shutil.rmtree(original)
    resumed = prepare_session(
        request(tmp_path, session_id=first.session_id, skills=[str(relocated)])
    )
    assert resumed.mode == "resumed"
    assert "Remember the review task." in json.dumps(agent(resumed).messages)


def test_completed_snapshot_redacts_assistant_text(tmp_path: Path) -> None:
    session = prepare_session(request(tmp_path), create_session_id=lambda: "session-redacted")
    first_agent = agent(session)
    first_agent("Say a secret")
    first_agent.messages[-1]["content"][0]["text"] = "token-secret"
    complete_session(session, first_agent, SecretRedactor(["token-secret"]))
    snapshot = (
        tmp_path
        / "sessions"
        / session.session_id
        / "session"
        / session.session_id
        / "scopes"
        / "agent"
        / RUNNER_AGENT_ID
        / "snapshots"
        / "snapshot_latest.json"
    )
    assert b"token-secret" not in snapshot.read_bytes()
    assert b"[REDACTED]" in snapshot.read_bytes()


def test_failed_snapshot_save_leaves_session_incomplete(tmp_path: Path, monkeypatch: Any) -> None:
    fresh = prepare_session(request(tmp_path), create_session_id=lambda: "session-save-fail")
    first_agent = agent(fresh)
    first_agent("Remember this.")

    async def fail_save(*args: Any, **kwargs: Any) -> None:
        raise OSError("disk full")

    monkeypatch.setattr(fresh.manager, "save_snapshot", fail_save)
    with pytest.raises(SessionCompletionError) as save_failure:
        complete_session(fresh, first_agent, SecretRedactor([]))
    assert save_failure.value.code == "SESSION_SAVE_FAILED"
    with pytest.raises(SessionPreparationError) as resume_failure:
        prepare_session(request(tmp_path, session_id=fresh.session_id))
    assert resume_failure.value.code == "SESSION_INCOMPLETE"
