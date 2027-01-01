from dataclasses import dataclass, field
from uuid import UUID

from ._generated import models as api
from ._generated.models import AgentBuiltinToolsItem as BuiltinTool
from ._generated.models import AgentHarness as Harness
from ._generated.types import UNSET, Unset


@dataclass(kw_only=True)
class AgentArtifact:
    name: str
    file_name: str
    optional: bool = False
    media_type: str | None = None


@dataclass(kw_only=True)
class DynamicArtifactPolicy:
    min_files: int | None = None
    max_files: int | None = None


@dataclass(kw_only=True)
class AgentSkillBundle:
    name: str
    version: int | None = None


@dataclass(kw_only=True)
class AgentMCPConnection:
    name: str
    allowed_tools: list[str]


@dataclass(kw_only=True)
class AgentSecret:
    variable: str
    secret_id: UUID | str
    key: str
    version: int | None = None


@dataclass(kw_only=True)
class AgentParams:
    name: str
    instructions: str
    output_schema: dict[str, object]
    max_steps: int
    timeout_minutes: int
    description: str = ""
    model: str | None = None
    model_id: UUID | str | None = None
    environment: str | None = None
    environment_version_id: UUID | str | None = None
    harness: Harness | None = None
    builtin_tools: list[BuiltinTool] | None = None
    input_schema: dict[str, object] | None = None
    max_output_tokens: int | None = None
    artifacts: list[AgentArtifact] = field(default_factory=list)
    dynamic_artifacts: DynamicArtifactPolicy | None = None
    skill_bundles: list[AgentSkillBundle] = field(default_factory=list)
    mcp_connections: list[AgentMCPConnection] = field(default_factory=list)
    secrets: list[AgentSecret] = field(default_factory=list)


def agent_settings(agent: api.Agent) -> AgentParams:
    version = agent.current_version
    spec = version.spec
    max_tokens = None
    if isinstance(spec.model_settings, api.AgentModelSettings):
        if isinstance(spec.model_settings.max_output_tokens, int):
            max_tokens = spec.model_settings.max_output_tokens

    dynamic_artifacts = None
    policy = spec.dynamic_artifacts
    if isinstance(policy, api.DynamicArtifactPolicy):
        dynamic_artifacts = DynamicArtifactPolicy(
            min_files=None if isinstance(policy.min_files, Unset) else policy.min_files,
            max_files=None if isinstance(policy.max_files, Unset) else policy.max_files,
        )

    return AgentParams(
        name=agent.name,
        description=agent.description,
        model_id=version.configured_model_id,
        environment_version_id=version.environment_version_id,
        harness=None if isinstance(spec.harness, Unset) else spec.harness,
        builtin_tools=None if isinstance(spec.builtin_tools, Unset) else spec.builtin_tools,
        instructions=spec.instructions,
        input_schema=None if isinstance(spec.input_schema, Unset) else spec.input_schema.to_dict(),
        output_schema=spec.output_schema.to_dict(),
        max_steps=spec.limits.max_steps,
        timeout_minutes=spec.limits.timeout_minutes,
        max_output_tokens=max_tokens,
        artifacts=[
            AgentArtifact(
                name=item.name,
                file_name=item.file_name,
                optional=not item.required,
                media_type=None if isinstance(item.media_type, Unset) else item.media_type,
            )
            for item in spec.artifacts
        ],
        dynamic_artifacts=dynamic_artifacts,
        skill_bundles=[
            AgentSkillBundle(name=bundle.name, version=bundle.version)
            for bundle in spec.skill_bundles
        ],
        mcp_connections=[
            AgentMCPConnection(
                name=connection.connection_name, allowed_tools=connection.allowed_tools
            )
            for connection in spec.mcp_connections
        ],
        secrets=[
            AgentSecret(
                variable=secret.variable,
                secret_id=secret.secret_id,
                key=secret.key,
                version=secret.version,
            )
            for secret in spec.environment_secrets
        ],
    )


def _artifacts(params: AgentParams) -> list[api.AgentArtifactRequirement]:
    return [
        api.AgentArtifactRequirement(
            name=item.name,
            file_name=item.file_name,
            required=not item.optional,
            media_type=UNSET if item.media_type is None else item.media_type,
        )
        for item in params.artifacts
    ]


def _dynamic_artifacts(params: AgentParams) -> api.DynamicArtifactPolicy | Unset:
    policy = params.dynamic_artifacts
    if policy is None:
        return UNSET

    return api.DynamicArtifactPolicy(
        min_files=UNSET if policy.min_files is None else policy.min_files,
        max_files=UNSET if policy.max_files is None else policy.max_files,
    )


def _connections(params: AgentParams) -> list[api.AgentMCPConnection]:
    return [
        api.AgentMCPConnection(connection_name=item.name, allowed_tools=item.allowed_tools)
        for item in params.mcp_connections
    ]


def _model_settings(params: AgentParams) -> api.AgentModelSettings | Unset:
    if params.max_output_tokens is None:
        return UNSET
    return api.AgentModelSettings(max_output_tokens=params.max_output_tokens)


def _pinned_version(version: int | None, name: str) -> int:
    if version is None:
        raise ValueError(f"Specify a version for {name!r} when updating an agent.")
    return version


def create_request(
    params: AgentParams, model_id: UUID, environment_version_id: UUID
) -> api.CreateAgentRequest:
    spec = api.CreateAgentSpec(
        harness=params.harness or UNSET,
        builtin_tools=UNSET if params.builtin_tools is None else params.builtin_tools,
        instructions=params.instructions,
        input_schema=(
            api.CreateAgentSpecInputSchema.from_dict(params.input_schema)
            if params.input_schema is not None
            else UNSET
        ),
        output_schema=api.CreateAgentSpecOutputSchema.from_dict(params.output_schema),
        limits=api.AgentLimits(max_steps=params.max_steps, timeout_minutes=params.timeout_minutes),
        model_settings=_model_settings(params),
        artifacts=_artifacts(params),
        dynamic_artifacts=_dynamic_artifacts(params),
        mcp_connections=_connections(params),
        skill_bundles=[
            api.AgentSkillBundleInput(
                name=bundle.name, version=UNSET if bundle.version is None else bundle.version
            )
            for bundle in params.skill_bundles
        ],
        environment_secrets=[
            api.EnvironmentSecretInput(
                variable=secret.variable,
                secret_id=UUID(str(secret.secret_id)),
                key=secret.key,
                version=UNSET if secret.version is None else secret.version,
            )
            for secret in params.secrets
        ],
    )
    return api.CreateAgentRequest(
        name=params.name,
        description=params.description,
        configured_model_id=model_id,
        environment_version_id=environment_version_id,
        spec=spec,
    )


def update_request(
    params: AgentParams, model_id: UUID, environment_version_id: UUID, base_version: int
) -> api.UpdateAgentRequest:
    spec = api.AgentSpec(
        harness=params.harness or UNSET,
        builtin_tools=UNSET if params.builtin_tools is None else params.builtin_tools,
        instructions=params.instructions,
        input_schema=(
            api.AgentSpecInputSchema.from_dict(params.input_schema)
            if params.input_schema is not None
            else UNSET
        ),
        output_schema=api.AgentSpecOutputSchema.from_dict(params.output_schema),
        limits=api.AgentLimits(max_steps=params.max_steps, timeout_minutes=params.timeout_minutes),
        model_settings=_model_settings(params),
        artifacts=_artifacts(params),
        dynamic_artifacts=_dynamic_artifacts(params),
        mcp_connections=_connections(params),
        skill_bundles=[
            api.AgentSkillBundle(
                name=bundle.name, version=_pinned_version(bundle.version, bundle.name)
            )
            for bundle in params.skill_bundles
        ],
        environment_secrets=[
            api.EnvironmentSecret(
                variable=secret.variable,
                secret_id=UUID(str(secret.secret_id)),
                key=secret.key,
                version=_pinned_version(secret.version, secret.variable),
            )
            for secret in params.secrets
        ],
    )
    return api.UpdateAgentRequest(
        base_version=base_version,
        name=params.name,
        description=params.description,
        configured_model_id=model_id,
        environment_version_id=environment_version_id,
        spec=spec,
    )
