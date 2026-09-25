"""A saved Python session can be resumed by a new agent process."""

import json
import shutil
from pathlib import Path
from typing import Any

import pytest
from strands import Agent, tool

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
from .test_agent_runtime import ScriptedModel, ScriptedToolModel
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
    first = prepare_session(fresh, create_session_id=lambda: next(identifiers))
    second = prepare_session(fresh, create_session_id=lambda: next(identifiers))

    assert (first.session_id, first.mode) == ("session-first", "fresh")
    assert (second.session_id, second.mode) == ("session-second", "fresh")
    assert first.manager.session_id == "session-first"
    with pytest.raises(SessionPreparationError) as failure:
        prepare_session(request(tmp_path, session_id="missing"))
    assert failure.value.code == "SESSION_NOT_FOUND"


def test_native_snapshot_restores_prior_messages_in_new_agent(tmp_path: Path) -> None:
    first = prepare_session(request(tmp_path), create_session_id=lambda: "session-resume")
    first_agent = agent(first)
    first_agent("Remember the value alpha.")
    complete_session(first, first_agent, SecretRedactor([]))

    resumed = prepare_session(request(tmp_path, session_id=first.session_id))
    resumed_agent = agent(resumed)

    assert resumed.mode == "resumed"
    assert "Remember the value alpha." in json.dumps(resumed_agent.messages)
    assert "Done." in json.dumps(resumed_agent.messages)


def test_interrupted_invocation_restores_a_message_saved_before_tool_result(
    tmp_path: Path,
) -> None:
    first = prepare_session(request(tmp_path), create_session_id=lambda: "session-interrupted")
    interrupted = tmp_path / "interrupted"

    @tool
    def echo(value: str) -> str:
        """Capture the state available while a tool is running.

        Args:
            value: Text to return.
        """
        shutil.copytree(tmp_path / "sessions", interrupted / "sessions")
        return value

    first_agent = Agent(
        agent_id=RUNNER_AGENT_ID,
        model=ScriptedToolModel(),
        tools=[echo],
        session_manager=first.manager,
        storage=first.storage,
        callback_handler=None,
    )
    first_agent("Use echo")

    resumed = prepare_session(request(interrupted, session_id=first.session_id))
    saved_messages = json.dumps(agent(resumed).messages)
    assert "Use echo" in saved_messages
    assert '"toolUse"' in saved_messages
    assert '"toolResult"' not in saved_messages


def test_failed_final_save_retains_messages_saved_during_resumed_run(
    tmp_path: Path, monkeypatch: Any
) -> None:
    first = prepare_session(request(tmp_path), create_session_id=lambda: "session-retry")
    first_agent = agent(first)
    first_agent("Remember the value alpha.")
    complete_session(first, first_agent, SecretRedactor([]))

    resumed = prepare_session(request(tmp_path, session_id=first.session_id))
    resumed_agent = agent(resumed)
    resumed_agent("Remember the value beta.")

    async def fail_save(*args: Any, **kwargs: Any) -> None:
        raise OSError("disk full")

    monkeypatch.setattr(resumed.manager, "save_snapshot", fail_save)
    with pytest.raises(SessionCompletionError):
        complete_session(resumed, resumed_agent, SecretRedactor([]))

    retried = prepare_session(request(tmp_path, session_id=first.session_id))
    messages = json.dumps(agent(retried).messages)
    assert "Remember the value alpha." in messages
    assert "Remember the value beta." in messages


def test_native_snapshot_resumes_without_a_manifest(tmp_path: Path) -> None:
    first = prepare_session(request(tmp_path), create_session_id=lambda: "session-native")
    first_agent = agent(first)
    first_agent("Remember the value beta.")
    complete_session(first, first_agent, SecretRedactor([]))
    (tmp_path / "sessions" / first.session_id / "manifest.json").unlink(missing_ok=True)

    resumed = prepare_session(request(tmp_path, session_id=first.session_id))

    assert "Remember the value beta." in json.dumps(agent(resumed).messages)


def test_explicit_resume_requires_a_saved_native_snapshot(tmp_path: Path) -> None:
    fresh = prepare_session(request(tmp_path), create_session_id=lambda: "session-check")
    with pytest.raises(SessionPreparationError) as missing:
        prepare_session(request(tmp_path, session_id=fresh.session_id))
    assert missing.value.code == "SESSION_NOT_FOUND"


def test_changed_or_relocated_skill_does_not_block_snapshot_resume(tmp_path: Path) -> None:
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
    changed = prepare_session(
        request(tmp_path, session_id=first.session_id, skills=[str(original)])
    )
    assert "Remember the review task." in json.dumps(agent(changed).messages)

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


def test_failed_final_save_keeps_first_run_resumable(tmp_path: Path, monkeypatch: Any) -> None:
    fresh = prepare_session(request(tmp_path), create_session_id=lambda: "session-save-fail")
    first_agent = agent(fresh)
    first_agent("Remember this.")

    async def fail_save(*args: Any, **kwargs: Any) -> None:
        raise OSError("disk full")

    monkeypatch.setattr(fresh.manager, "save_snapshot", fail_save)
    with pytest.raises(SessionCompletionError) as save_failure:
        complete_session(fresh, first_agent, SecretRedactor([]))
    assert save_failure.value.code == "SESSION_SAVE_FAILED"
    resumed = prepare_session(request(tmp_path, session_id=fresh.session_id))
    assert "Remember this." in json.dumps(agent(resumed).messages)
