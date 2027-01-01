"""The Python boundary validates requests and output records."""

import json
from io import BytesIO

import pytest
from pydantic import ValidationError

from axernel_strands_runner.protocol import (
    Attachment,
    InvalidRequest,
    ValidRequest,
    decode_run_request,
    parse_audit_record,
    parse_runner_event,
    read_run_request,
)

from .fixtures import valid_configuration, valid_request, with_field


@pytest.mark.parametrize(
    "metadata",
    [{}, {"sizeBytes": 0}, {"sha256": "a" * 64}, {"sizeBytes": 1200, "sha256": "a" * 64}],
)
def test_attachment_size_and_hash_are_optional(metadata: dict[str, object]) -> None:
    value = {
        "name": "design.md",
        "path": "/workspace/attachments/design.md",
        "mediaType": "text/markdown",
        **metadata,
    }
    attachment = Attachment.model_validate(value)
    assert attachment.model_dump(by_alias=True, exclude_none=True) == value


@pytest.mark.parametrize("metadata", [{"sizeBytes": -1}, {"sha256": ""}, {"sha256": "invalid"}])
def test_attachment_metadata_is_validated_when_supplied(metadata: dict[str, object]) -> None:
    with pytest.raises(ValidationError):
        Attachment.model_validate(
            {
                "name": "design.md",
                "path": "/workspace/attachments/design.md",
                "mediaType": "text/markdown",
                **metadata,
            }
        )


def test_decodes_fresh_and_resumed_requests() -> None:
    fresh = decode_run_request(json.dumps(valid_request()))
    assert isinstance(fresh, ValidRequest)
    assert fresh.request.run_id == "run-123"
    assert fresh.request.configuration.skills == ["/axernel/skills/review"]
    assert fresh.request.session_id is None

    resumed = decode_run_request(json.dumps(with_field(valid_request(), "sessionId", "session-1")))
    assert isinstance(resumed, ValidRequest)
    assert resumed.request.session_id == "session-1"


@pytest.mark.parametrize("attempt", [None, 0, -1, True, "2", 1.5, 2**53])
def test_run_attempt_must_be_a_positive_integer(attempt: object) -> None:
    request = {**valid_request(), "runAttempt": attempt}
    assert isinstance(decode_run_request(json.dumps(request)), InvalidRequest)


def test_run_attempt_is_required_and_preserved() -> None:
    request = {**valid_request(), "runAttempt": 7}
    decoded = decode_run_request(json.dumps(request))
    assert isinstance(decoded, ValidRequest)
    assert decoded.request.run_attempt == 7
    del request["runAttempt"]
    assert isinstance(decode_run_request(json.dumps(request)), InvalidRequest)


def test_model_context_window_limit_is_required_and_positive() -> None:
    request = valid_request()
    decoded = decode_run_request(json.dumps(request))
    assert isinstance(decoded, ValidRequest)
    assert decoded.request.model.context_window_limit == 131072

    model = request["model"]
    assert isinstance(model, dict)
    for value in (None, 0, -1, "131072"):
        invalid_model = {**model}
        if value is None:
            del invalid_model["contextWindowLimit"]
        else:
            invalid_model["contextWindowLimit"] = value
        assert isinstance(
            decode_run_request(json.dumps({**request, "model": invalid_model})), InvalidRequest
        )


@pytest.mark.parametrize(
    "tools",
    [
        None,
        ["read", "read"],
        ["unknown"],
        ["todo_write"],
        ["shell_job"],
        ["submission_submit_response"],
    ],
)
def test_rejects_invalid_builtin_tools(tools: object) -> None:
    wire = valid_request()
    wire["configuration"] = {**valid_configuration(), "builtinTools": tools}

    result = decode_run_request(json.dumps(wire))

    assert isinstance(result, InvalidRequest)


def test_environment_tools_are_validated_as_curated_command_descriptions() -> None:
    request = valid_request()
    configuration = {
        **valid_configuration(),
        "environmentTools": [
            {"name": "gh", "description": "GitHub CLI for issues and pull requests."},
            {"name": "python3", "description": "Python interpreter for scripts."},
        ],
    }
    decoded = decode_run_request(json.dumps({**request, "configuration": configuration}))
    assert isinstance(decoded, ValidRequest)
    assert [tool.name for tool in decoded.request.configuration.environment_tools or []] == [
        "gh",
        "python3",
    ]

    for tools in (
        [{"name": "gh", "description": "GitHub CLI"}, {"name": "gh", "description": "Other"}],
        [{"name": "gh", "description": " "}],
        [{"name": "gh", "description": "GitHub CLI", "credentialValue": "secret"}],
    ):
        invalid = {**configuration, "environmentTools": tools}
        assert isinstance(
            decode_run_request(json.dumps({**request, "configuration": invalid})), InvalidRequest
        )


@pytest.mark.parametrize(
    "patch",
    [
        {"executionId": "extra"},
        {"limits": {"maxSteps": 30, "totalTokens": 1000}},
        {"sessionId": "../escape"},
        {"configuration": {**valid_configuration(), "skills": ["relative"]}},
        {"configuration": {**valid_configuration(), "skills": ["/a", "/a"]}},
    ],
)
def test_rejects_invalid_or_unknown_request_fields(patch: dict[str, object]) -> None:
    decoded = decode_run_request(json.dumps({**valid_request(), **patch}))
    assert isinstance(decoded, InvalidRequest)
    assert decoded.run_id == "run-123"
    assert decoded.error.code == "INVALID_REQUEST"


def test_reply_requires_an_existing_session() -> None:
    reply = {"reply": {"toRunId": "run-previous", "answers": [{"questionId": "q", "value": "yes"}]}}
    missing = decode_run_request(json.dumps(with_field(valid_request(), "input", reply)))
    assert isinstance(missing, InvalidRequest)
    resumed = decode_run_request(
        json.dumps({**valid_request(), "sessionId": "session-1", "input": reply})
    )
    assert isinstance(resumed, ValidRequest)


def test_interrupted_retry_requires_a_saved_session() -> None:
    retry = {**valid_request(), "resumeInterrupted": True}
    assert isinstance(decode_run_request(json.dumps(retry)), InvalidRequest)

    retry["sessionId"] = "session-1"
    decoded = decode_run_request(json.dumps(retry))
    assert isinstance(decoded, ValidRequest)
    assert decoded.request.resume_interrupted is True

    new_turn = decode_run_request(json.dumps({**valid_request(), "sessionId": "session-1"}))
    assert isinstance(new_turn, ValidRequest)
    assert new_turn.request.resume_interrupted is False


def test_instructions_use_the_request_byte_limit_not_the_short_identifier_limit() -> None:
    request = valid_request()
    request["configuration"] = {**valid_configuration(), "instructions": "Review " * 1000}
    assert isinstance(decode_run_request(json.dumps(request)), ValidRequest)


def test_accepts_dynamic_artifact_constraints() -> None:
    request = valid_request()
    request["artifacts"] = {
        "directory": "/workspace/artifacts/run-123",
        "requirements": [],
        "dynamic": {
            "minFiles": 1,
            "maxFiles": 5,
        },
    }

    decoded = decode_run_request(json.dumps(request))

    assert isinstance(decoded, ValidRequest)
    policy = decoded.request.artifacts.dynamic
    assert policy is not None
    assert policy.min_files == 1
    assert policy.max_files == 5


def test_rejects_conflicting_artifact_modes() -> None:
    request = valid_request()
    artifacts = request["artifacts"]
    assert isinstance(artifacts, dict)
    artifacts["dynamic"] = {"minFiles": 0}

    assert isinstance(decode_run_request(json.dumps(request)), InvalidRequest)


def test_rejects_duplicate_artifact_destinations() -> None:
    request = valid_request()
    artifacts = request["artifacts"]
    assert isinstance(artifacts, dict)
    request["artifacts"] = {
        **artifacts,
        "requirements": [
            {"name": "one", "fileName": "same.md", "required": True},
            {"name": "two", "fileName": "same.md", "required": True},
        ],
    }
    assert isinstance(decode_run_request(json.dumps(request)), InvalidRequest)


def test_decoder_checks_utf8_and_raw_byte_limit_before_json() -> None:
    assert isinstance(read_run_request(BytesIO(b"\xff")), InvalidRequest)
    assert isinstance(read_run_request(BytesIO(b" " * (2 * 1024 * 1024 + 1))), InvalidRequest)
    assert isinstance(decode_run_request("{} {}"), InvalidRequest)


def test_event_contract_rejects_unknown_fields_and_inconsistent_terminal_records() -> None:
    envelope = {
        "protocolVersion": 2,
        "runId": "run-123",
        "runAttempt": 1,
        "sequence": 1,
        "timestamp": "2026-09-25T00:00:00Z",
    }
    assert parse_runner_event({**envelope, "type": "execution.started"}).type == "execution.started"
    with pytest.raises(ValidationError):
        parse_runner_event({**envelope, "type": "execution.started", "extra": True})
    for status in ("completed", "needs_input", "unable_to_complete"):
        with pytest.raises(ValidationError):
            parse_runner_event(
                {
                    **envelope,
                    "runAttempt": None,
                    "type": "execution.finished",
                    "status": status,
                    "sessionId": "session-1",
                }
            )
    with pytest.raises(ValidationError):
        parse_runner_event(
            {**envelope, "type": "execution.finished", "status": "completed", "sessionId": None}
        )
    with pytest.raises(ValidationError):
        parse_runner_event(
            {
                **envelope,
                "runId": None,
                "type": "execution.finished",
                "status": "failed",
                "sessionId": None,
                "error": {"code": "MODEL_FAILED", "message": "Model failed."},
            }
        )


def test_audit_contract_checks_payload_and_size() -> None:
    record = {
        "auditVersion": 1,
        "runId": "run-123",
        "runAttempt": 1,
        "sequence": 1,
        "timestamp": "2026-09-25T00:00:00Z",
        "type": "tool.input",
        "toolCallId": "call-1",
        "toolName": "shell",
        "payload": {"text": "ls", "truncated": False},
    }
    assert parse_audit_record(record).type == "tool.input"
    with pytest.raises(ValidationError):
        parse_audit_record(
            {**record, "payload": {"text": "x" * (64 * 1024 + 1), "truncated": False}}
        )


def test_submission_uses_the_supplied_http_endpoint() -> None:
    url = "http://127.0.0.1:9090/internal/v1/runs/run-123/attempts/7/mcp"
    request = {**valid_request(), "submission": {"url": url}}
    decoded = decode_run_request(json.dumps(request))
    assert isinstance(decoded, ValidRequest)
    assert decoded.request.submission.url == url


@pytest.mark.parametrize(
    "submission",
    [
        {},
        {"url": "file:///tmp/submission"},
        {
            "runtimeExecutable": "/opt/axernel/agent-runtime",
            "supervisorUrl": "http://127.0.0.1:8081",
        },
        {"url": "http://127.0.0.1:8081/mcp", "runtimeExecutable": "/opt/axernel/agent-runtime"},
    ],
)
def test_submission_rejects_invalid_or_executable_configuration(
    submission: dict[str, str],
) -> None:
    request = {**valid_request(), "submission": submission}
    assert isinstance(decode_run_request(json.dumps(request)), InvalidRequest)
