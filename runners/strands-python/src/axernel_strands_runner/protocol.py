"""Versioned requests, events, and audit records for the Python runner."""

import json
import re
from dataclasses import dataclass
from datetime import datetime
from pathlib import Path
from typing import Annotated, BinaryIO, Literal, Self
from urllib.parse import urlsplit

from pydantic import (
    AfterValidator,
    BaseModel,
    ConfigDict,
    Field,
    JsonValue,
    TypeAdapter,
    ValidationError,
    model_validator,
)
from pydantic.alias_generators import to_camel

PROTOCOL_VERSION = 2
AUDIT_VERSION = 1
MAX_REQUEST_BYTES = 2 * 1024 * 1024
MAX_EVENT_BYTES = 1024 * 1024
MAX_DETAIL_BYTES = 64 * 1024
MAX_ERROR_BYTES = 4 * 1024
MAX_SAFE_INTEGER = 2**53 - 1

_ENVIRONMENT_NAME = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*$")
_MCP_NAME = re.compile(r"^[A-Za-z0-9_-]{1,128}$")
_SESSION_ID = re.compile(r"^[a-z0-9_-]{1,128}$")
_SHA256 = re.compile(r"^[a-f0-9]{64}$")


def _json_bytes(value: object) -> bytes:
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"), allow_nan=False).encode()


def _non_blank(value: str) -> str:
    if not value.strip() or len(value.encode()) > MAX_ERROR_BYTES:
        raise ValueError("Must be non-blank text of at most 4096 UTF-8 bytes")
    return value


def _instruction(value: str) -> str:
    if not value.strip():
        raise ValueError("Instructions must not be blank")
    return value


def _bounded_detail(value: str) -> str:
    if len(value.encode()) > MAX_DETAIL_BYTES:
        raise ValueError("Detail exceeds 65536 UTF-8 bytes")
    return value


def _session_id(value: str) -> str:
    if _SESSION_ID.fullmatch(value) is None:
        raise ValueError("Invalid session ID")
    return value


def _absolute_path(value: str) -> str:
    if not Path(value).is_absolute() or "\x00" in value or not value.strip():
        raise ValueError("Must be an absolute path without null bytes")
    if len(value.encode()) > MAX_ERROR_BYTES:
        raise ValueError("Path exceeds 4096 UTF-8 bytes")
    return value


def _skill_path(value: str) -> str:
    _absolute_path(value)
    if any(part in {".", ".."} for part in value.split("/")):
        raise ValueError("Skill directory contains a dot or parent segment")
    return value


def _artifact_filename(value: str) -> str:
    _non_blank(value)
    if (
        "\x00" in value
        or "\\" in value
        or any(part in {"", ".", ".."} for part in value.split("/"))
    ):
        raise ValueError("Artifact filename must be a safe relative path")
    return value


def _environment_name(value: str) -> str:
    if _ENVIRONMENT_NAME.fullmatch(value) is None:
        raise ValueError("Invalid environment variable name")
    return value


def _endpoint(value: str) -> str:
    parsed = urlsplit(value)
    if (
        parsed.scheme not in {"http", "https"}
        or not parsed.hostname
        or parsed.username is not None
        or parsed.password is not None
        or parsed.query
        or parsed.fragment
    ):
        raise ValueError("Must be an HTTP(S) URL without credentials, query, or fragment")
    return value


def _timestamp(value: str) -> str:
    try:
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError as error:
        raise ValueError("Timestamp must be ISO 8601") from error
    if parsed.tzinfo is None:
        raise ValueError("Timestamp must include a timezone")
    return value


type NonBlank = Annotated[str, AfterValidator(_non_blank)]
type Instruction = Annotated[str, AfterValidator(_instruction)]
type Detail = Annotated[str, AfterValidator(_bounded_detail)]
type SessionId = Annotated[str, AfterValidator(_session_id)]
type AbsolutePath = Annotated[str, AfterValidator(_absolute_path)]
type SkillPath = Annotated[str, AfterValidator(_skill_path)]
type ArtifactFilename = Annotated[str, AfterValidator(_artifact_filename)]
type EnvironmentName = Annotated[str, AfterValidator(_environment_name)]
type Endpoint = Annotated[str, AfterValidator(_endpoint)]
type Timestamp = Annotated[str, AfterValidator(_timestamp)]
type Count = Annotated[int, Field(ge=0, le=MAX_SAFE_INTEGER)]
type PositiveCount = Annotated[int, Field(ge=1, le=MAX_SAFE_INTEGER)]


class WireModel(BaseModel):
    """Strict, frozen model with Python names and unchanged JSON field aliases."""

    model_config = ConfigDict(
        alias_generator=to_camel,
        extra="forbid",
        frozen=True,
        strict=True,
    )

    @model_validator(mode="before")
    @classmethod
    def reject_explicit_null_optionals(cls, value: object) -> object:
        if isinstance(value, dict):
            for name, field in cls.model_fields.items():
                alias = field.alias or name
                if not field.is_required() and alias in value and value[alias] is None:
                    raise ValueError(f"Optional field {alias} cannot be null")
        return value


class RemoteMcp(WireModel):
    url: Endpoint
    headers: dict[NonBlank, NonBlank] | None = None
    continue_on_error: bool | None = None

    @model_validator(mode="after")
    def validate_headers(self) -> Self:
        _validate_headers(self.headers)
        return self


class RemoteHttpMcp(RemoteMcp):
    transport: Literal["streamable-http"]


class RemoteSseMcp(RemoteMcp):
    transport: Literal["sse"]


def _validate_headers(headers: dict[str, str] | None) -> None:
    for name, value in (headers or {}).items():
        expression = (
            r"Bearer \$\{(?:env:)?[A-Za-z_][A-Za-z0-9_]*\}"
            if name.lower() == "authorization"
            else r"\$\{(?:env:)?[A-Za-z_][A-Za-z0-9_]*\}"
        )
        if re.fullmatch(expression, value) is None:
            raise ValueError(f"Header {name} must reference one credential environment variable")


class StdioMcp(WireModel):
    transport: Literal["stdio"]
    executable: AbsolutePath
    args: list[Annotated[str, Field(max_length=4096)]] = Field(max_length=128)
    working_directory: AbsolutePath | None = None
    environment_variables: list[EnvironmentName] = Field(max_length=128)
    continue_on_error: bool | None = None


type McpServer = Annotated[
    RemoteHttpMcp | RemoteSseMcp | StdioMcp, Field(discriminator="transport")
]


class Attachment(WireModel):
    name: NonBlank
    path: AbsolutePath
    media_type: NonBlank
    size_bytes: Count | None = None
    sha256: str | None = None
    description: NonBlank | None = None

    @model_validator(mode="after")
    def validate_hash(self) -> Self:
        if self.sha256 is not None and _SHA256.fullmatch(self.sha256) is None:
            raise ValueError("Attachment SHA-256 must be lowercase hex")
        return self


class DataInput(WireModel):
    data: JsonValue
    session_attachments: list[Attachment] | None = Field(default=None, max_length=128)
    run_attachments: list[Attachment] | None = Field(default=None, max_length=128)


class ReplyAnswer(WireModel):
    question_id: NonBlank
    value: NonBlank


class Reply(WireModel):
    to_run_id: NonBlank
    answers: list[ReplyAnswer] = Field(min_length=1, max_length=128)


class ReplyInput(WireModel):
    reply: Reply
    session_attachments: list[Attachment] | None = Field(default=None, max_length=128)
    run_attachments: list[Attachment] | None = Field(default=None, max_length=128)


class ArtifactRequirement(WireModel):
    name: NonBlank
    file_name: ArtifactFilename
    required: bool
    media_type: NonBlank | None = None


class DynamicArtifactPolicy(WireModel):
    min_files: int = Field(ge=0)
    max_files: int | None = Field(default=None, ge=1)

    @model_validator(mode="after")
    def validate_policy(self) -> Self:
        if self.max_files is not None and self.min_files > self.max_files:
            raise ValueError("Minimum file count cannot exceed maximum file count.")

        return self


class Artifacts(WireModel):
    directory: AbsolutePath
    requirements: list[ArtifactRequirement]
    dynamic: DynamicArtifactPolicy | None = None

    @model_validator(mode="after")
    def validate_artifacts(self) -> Self:
        if self.dynamic is not None and self.requirements:
            raise ValueError("Choose either declared or dynamic artifacts.")

        names = [item.name for item in self.requirements]
        filenames = [item.file_name for item in self.requirements]
        if len(set(names)) != len(names) or len(set(filenames)) != len(filenames):
            raise ValueError("Artifact names and destinations must be unique")
        return self


class EnvironmentTool(WireModel):
    name: NonBlank
    description: NonBlank


type BuiltinTool = Literal["shell", "read", "write", "edit", "update_tasks"]


def default_builtin_tools() -> list[BuiltinTool]:
    return ["shell", "read", "write", "edit", "update_tasks"]


class Configuration(WireModel):
    instructions: Instruction
    output_schema: dict[str, JsonValue]
    mcp_servers: dict[str, McpServer]
    builtin_tools: list[BuiltinTool] = Field(default_factory=default_builtin_tools)
    skills: list[SkillPath] | None = Field(default=None, max_length=64)
    environment_tools: list[EnvironmentTool] | None = Field(default=None, max_length=64)

    @model_validator(mode="after")
    def validate_names(self) -> Self:
        if len(self.builtin_tools) != len(set(self.builtin_tools)):
            raise ValueError("Built-in tool names must be unique")

        if len(self.mcp_servers) > 64 or any(
            _MCP_NAME.fullmatch(name) is None or name == "submission" for name in self.mcp_servers
        ):
            raise ValueError("MCP server names are invalid or reserved")
        if self.skills is not None and len({str(Path(item)) for item in self.skills}) != len(
            self.skills
        ):
            raise ValueError("Skill directories must be unique")
        if self.environment_tools is not None and len(
            {tool.name for tool in self.environment_tools}
        ) != len(self.environment_tools):
            raise ValueError("Environment tool names must be unique")
        return self


class Submission(WireModel):
    url: Endpoint


class ModelSettings(WireModel):
    base_url: Endpoint
    model_id: NonBlank
    api_key_environment_variable: EnvironmentName
    context_window_limit: PositiveCount
    max_output_tokens: PositiveCount | None = None
    reasoning_effort: NonBlank | None = None


class Limits(WireModel):
    max_steps: PositiveCount
    deadline_at: NonBlank | None = None


class RunRequest(WireModel):
    protocol_version: Literal[2]
    run_id: NonBlank
    run_attempt: PositiveCount
    session_directory: AbsolutePath
    working_directory: AbsolutePath
    secret_environment_variables: list[EnvironmentName] = Field(max_length=128)
    configuration: Configuration
    submission: Submission
    artifacts: Artifacts
    input: DataInput | ReplyInput
    model: ModelSettings
    limits: Limits
    session_id: SessionId | None = None
    resume_interrupted: bool = False

    @model_validator(mode="after")
    def validate_request(self) -> Self:
        if len(set(self.secret_environment_variables)) != len(self.secret_environment_variables):
            raise ValueError("Secret environment variable names must be unique")
        if isinstance(self.input, ReplyInput) and self.session_id is None:
            raise ValueError("A reply requires an existing session ID")
        if self.resume_interrupted and self.session_id is None:
            raise ValueError("Interrupted-run retry requires an existing session ID")
        if len(_json_bytes(self.model_dump(by_alias=True, exclude_none=True))) > MAX_REQUEST_BYTES:
            raise ValueError("Serialized request exceeds 2097152 UTF-8 bytes")
        return self


type FailureCode = Literal[
    "INVALID_REQUEST",
    "SESSION_NOT_FOUND",
    "SESSION_CORRUPT",
    "INITIALIZATION_FAILED",
    "MODEL_FAILED",
    "STEP_LIMIT_REACHED",
    "SUBMISSION_MISSING",
    "SUBMISSION_REJECTED",
    "SUBMISSION_UNAVAILABLE",
    "SESSION_SAVE_FAILED",
    "OUTPUT_FAILED",
    "INTERNAL_ERROR",
]


class Failure(WireModel):
    code: FailureCode
    message: NonBlank


class EventEnvelope(WireModel):
    protocol_version: Literal[2]
    run_id: NonBlank
    run_attempt: PositiveCount
    sequence: PositiveCount
    timestamp: Timestamp

    @model_validator(mode="after")
    def bounded_record(self) -> Self:
        if len(_json_bytes(self.model_dump(by_alias=True))) > MAX_EVENT_BYTES:
            raise ValueError("Event exceeds 1048576 UTF-8 bytes")
        return self


class SessionReadyEvent(EventEnvelope):
    type: Literal["session.ready"]
    session_id: SessionId
    mode: Literal["fresh", "resumed"]


class ExecutionStartedEvent(EventEnvelope):
    type: Literal["execution.started"]


class AssistantMessageEvent(EventEnvelope):
    type: Literal["assistant.message"]
    text: Detail
    truncated: bool


class AssistantReasoningEvent(EventEnvelope):
    type: Literal["assistant.reasoning"]
    text: Detail
    truncated: bool


class ToolStartedEvent(EventEnvelope):
    type: Literal["tool.started"]
    tool_call_id: NonBlank
    tool_name: NonBlank


class ToolCompletedEvent(EventEnvelope):
    type: Literal["tool.completed"]
    tool_call_id: NonBlank
    tool_name: NonBlank
    status: Literal["succeeded", "failed"]


class TerminalEnvelope(WireModel):
    protocol_version: Literal[2]
    run_id: NonBlank | None
    run_attempt: PositiveCount | None
    sequence: PositiveCount
    timestamp: Timestamp
    type: Literal["execution.finished"]

    @model_validator(mode="after")
    def bounded_record(self) -> Self:
        if len(_json_bytes(self.model_dump(by_alias=True))) > MAX_EVENT_BYTES:
            raise ValueError("Event exceeds 1048576 UTF-8 bytes")
        return self


class AcceptedTerminalEvent(TerminalEnvelope):
    session_id: SessionId

    @model_validator(mode="after")
    def require_run_correlation(self) -> Self:
        if self.run_id is None or self.run_attempt is None:
            raise ValueError("Completed event requires a run ID and attempt")
        return self


class CompletedEvent(AcceptedTerminalEvent):
    status: Literal["completed"]


class NeedsInputEvent(AcceptedTerminalEvent):
    status: Literal["needs_input"]


class UnableToCompleteEvent(AcceptedTerminalEvent):
    status: Literal["unable_to_complete"]


class FailedEvent(TerminalEnvelope):
    status: Literal["failed"]
    session_id: SessionId | None
    error: Failure

    @model_validator(mode="after")
    def nullable_run_only_for_invalid_request(self) -> Self:
        if (
            self.run_id is None or self.run_attempt is None
        ) and self.error.code != "INVALID_REQUEST":
            raise ValueError("Only INVALID_REQUEST may omit run correlation")
        return self


class CancelledEvent(TerminalEnvelope):
    status: Literal["cancelled"]
    session_id: SessionId | None
    reason: NonBlank

    @model_validator(mode="after")
    def nullable_run_only_before_execution(self) -> Self:
        if (self.run_id is None or self.run_attempt is None) and self.session_id is not None:
            raise ValueError("Cancellation without run correlation must precede execution")
        return self


type ProgressEvent = (
    SessionReadyEvent
    | ExecutionStartedEvent
    | AssistantMessageEvent
    | AssistantReasoningEvent
    | ToolStartedEvent
    | ToolCompletedEvent
)
type TerminalEvent = (
    CompletedEvent | NeedsInputEvent | UnableToCompleteEvent | FailedEvent | CancelledEvent
)
type RunnerEvent = ProgressEvent | TerminalEvent
_progress_adapter: TypeAdapter[ProgressEvent] = TypeAdapter(
    Annotated[ProgressEvent, Field(discriminator="type")]
)
_terminal_adapter: TypeAdapter[TerminalEvent] = TypeAdapter(
    Annotated[TerminalEvent, Field(discriminator="status")]
)


def parse_runner_event(value: object) -> RunnerEvent:
    if isinstance(value, dict) and value.get("type") == "execution.finished":
        return _terminal_adapter.validate_python(value)
    return _progress_adapter.validate_python(value)


class AuditPayload(WireModel):
    text: Detail
    truncated: bool


class AuditEnvelope(WireModel):
    audit_version: Literal[1]
    run_id: NonBlank
    run_attempt: PositiveCount
    sequence: PositiveCount
    timestamp: Timestamp
    tool_call_id: NonBlank
    tool_name: NonBlank
    payload: AuditPayload

    @model_validator(mode="after")
    def bounded_record(self) -> Self:
        if len(_json_bytes(self.model_dump(by_alias=True))) > MAX_EVENT_BYTES:
            raise ValueError("Audit record exceeds 1048576 UTF-8 bytes")
        return self


class ToolInputAudit(AuditEnvelope):
    type: Literal["tool.input"]


class ToolOutputAudit(AuditEnvelope):
    type: Literal["tool.output"]
    status: Literal["succeeded", "failed"]


type AuditRecord = ToolInputAudit | ToolOutputAudit
_audit_adapter: TypeAdapter[AuditRecord] = TypeAdapter(
    Annotated[AuditRecord, Field(discriminator="type")]
)


def parse_audit_record(value: object) -> AuditRecord:
    return _audit_adapter.validate_python(value)


@dataclass(frozen=True)
class ValidRequest:
    request: RunRequest


@dataclass(frozen=True)
class InvalidRequest:
    run_id: str | None
    run_attempt: int | None
    error: Failure


type DecodedResult = ValidRequest | InvalidRequest


def _invalid(
    message: str, run_id: str | None = None, run_attempt: int | None = None
) -> InvalidRequest:
    return InvalidRequest(run_id, run_attempt, Failure(code="INVALID_REQUEST", message=message))


def decode_run_request(text: str) -> DecodedResult:
    if len(text.encode()) > MAX_REQUEST_BYTES:
        return _invalid(f"Request input exceeds {MAX_REQUEST_BYTES} UTF-8 bytes")
    if not text.strip():
        return _invalid("Request input is empty")
    try:
        decoded = json.loads(text, parse_constant=lambda value: _reject_json_constant(value))
    except (json.JSONDecodeError, ValueError):
        return _invalid("Request must contain one valid JSON document")
    run_id: str | None = None
    run_attempt: int | None = None
    if isinstance(decoded, dict):
        candidate = decoded.get("runId")
        if isinstance(candidate, str):
            try:
                run_id = _non_blank(candidate)
            except ValueError:
                pass
        candidate_attempt = decoded.get("runAttempt")
        if type(candidate_attempt) is int and 1 <= candidate_attempt <= MAX_SAFE_INTEGER:
            run_attempt = candidate_attempt
    try:
        return ValidRequest(RunRequest.model_validate(decoded))
    except ValidationError as error:
        issue = error.errors()[0]
        location = ".".join(str(part) for part in issue["loc"]) or "request"
        return _invalid(f"Invalid {location}: {issue['msg']}", run_id, run_attempt)


def _reject_json_constant(value: str) -> object:
    raise ValueError(f"Invalid JSON constant {value}")


def read_run_request(stream: BinaryIO) -> DecodedResult:
    chunks: list[bytes] = []
    size = 0
    while chunk := stream.read(65536):
        size += len(chunk)
        if size > MAX_REQUEST_BYTES:
            return _invalid(f"Request input exceeds {MAX_REQUEST_BYTES} UTF-8 bytes")
        chunks.append(chunk)
    try:
        text = b"".join(chunks).decode("utf-8", errors="strict")
    except UnicodeDecodeError:
        return _invalid("Request input is not valid UTF-8")
    return decode_run_request(text)
