from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.agent_builtin_tools_item import AgentBuiltinToolsItem
from ..models.agent_harness import AgentHarness
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.agent_artifact_requirement import AgentArtifactRequirement
    from ..models.agent_limits import AgentLimits
    from ..models.agent_mcp_connection import AgentMCPConnection
    from ..models.agent_model_settings import AgentModelSettings
    from ..models.agent_skill_bundle_input import AgentSkillBundleInput
    from ..models.create_agent_spec_input_schema import CreateAgentSpecInputSchema
    from ..models.create_agent_spec_output_schema import CreateAgentSpecOutputSchema
    from ..models.dynamic_artifact_policy import DynamicArtifactPolicy
    from ..models.environment_secret_input import EnvironmentSecretInput


T = TypeVar("T", bound="CreateAgentSpec")


@_attrs_define
class CreateAgentSpec:
    """A new agent specification. The harness defaults to Pi. Omitting builtinTools enables the runner's default tools.
    Skill bundle and environment secret versions may be omitted.

        Attributes:
            instructions (str):
            limits (AgentLimits):
            output_schema (CreateAgentSpecOutputSchema): Required JSON Schema document with no external references.
            artifacts (list[AgentArtifactRequirement] | Unset): Artifact names and destination filenames must be unique.
            builtin_tools (list[AgentBuiltinToolsItem] | Unset): Built-in tools available to the agent. An empty list
                disables all configurable built-in tools.
            dynamic_artifacts (DynamicArtifactPolicy | Unset): Collect files from the current run's artifact directory. An
                empty object enables collection without requiring files. Omitting this field disables collection on create and
                update. Cannot be combined with a nonempty artifacts list.
            environment_secrets (list[EnvironmentSecretInput] | Unset): Project secrets set as environment variables for the
                agent's tools. Needs secrets:execute on each secret.
            harness (AgentHarness | Unset):
            input_schema (CreateAgentSpecInputSchema | Unset): Optional JSON Schema document with no external references.
            mcp_connections (list[AgentMCPConnection] | Unset): MCP connections in the project's organisation, by name.
            model_settings (AgentModelSettings | Unset):
            skill_bundles (list[AgentSkillBundleInput] | Unset): Skill bundles in the project's organisation, by name.
    """

    instructions: str
    limits: AgentLimits
    output_schema: CreateAgentSpecOutputSchema
    artifacts: list[AgentArtifactRequirement] | Unset = UNSET
    builtin_tools: list[AgentBuiltinToolsItem] | Unset = UNSET
    dynamic_artifacts: DynamicArtifactPolicy | Unset = UNSET
    environment_secrets: list[EnvironmentSecretInput] | Unset = UNSET
    harness: AgentHarness | Unset = UNSET
    input_schema: CreateAgentSpecInputSchema | Unset = UNSET
    mcp_connections: list[AgentMCPConnection] | Unset = UNSET
    model_settings: AgentModelSettings | Unset = UNSET
    skill_bundles: list[AgentSkillBundleInput] | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        instructions = self.instructions

        limits = self.limits.to_dict()

        output_schema = self.output_schema.to_dict()

        artifacts: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.artifacts, Unset):
            artifacts = []
            for artifacts_item_data in self.artifacts:
                artifacts_item = artifacts_item_data.to_dict()
                artifacts.append(artifacts_item)

        builtin_tools: list[str] | Unset = UNSET
        if not isinstance(self.builtin_tools, Unset):
            builtin_tools = []
            for componentsschemas_agent_builtin_tools_item_data in self.builtin_tools:
                componentsschemas_agent_builtin_tools_item = (
                    componentsschemas_agent_builtin_tools_item_data.value
                )
                builtin_tools.append(componentsschemas_agent_builtin_tools_item)

        dynamic_artifacts: dict[str, Any] | Unset = UNSET
        if not isinstance(self.dynamic_artifacts, Unset):
            dynamic_artifacts = self.dynamic_artifacts.to_dict()

        environment_secrets: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.environment_secrets, Unset):
            environment_secrets = []
            for environment_secrets_item_data in self.environment_secrets:
                environment_secrets_item = environment_secrets_item_data.to_dict()
                environment_secrets.append(environment_secrets_item)

        harness: str | Unset = UNSET
        if not isinstance(self.harness, Unset):
            harness = self.harness.value

        input_schema: dict[str, Any] | Unset = UNSET
        if not isinstance(self.input_schema, Unset):
            input_schema = self.input_schema.to_dict()

        mcp_connections: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.mcp_connections, Unset):
            mcp_connections = []
            for mcp_connections_item_data in self.mcp_connections:
                mcp_connections_item = mcp_connections_item_data.to_dict()
                mcp_connections.append(mcp_connections_item)

        model_settings: dict[str, Any] | Unset = UNSET
        if not isinstance(self.model_settings, Unset):
            model_settings = self.model_settings.to_dict()

        skill_bundles: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.skill_bundles, Unset):
            skill_bundles = []
            for skill_bundles_item_data in self.skill_bundles:
                skill_bundles_item = skill_bundles_item_data.to_dict()
                skill_bundles.append(skill_bundles_item)

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "instructions": instructions,
                "limits": limits,
                "outputSchema": output_schema,
            }
        )
        if artifacts is not UNSET:
            field_dict["artifacts"] = artifacts
        if builtin_tools is not UNSET:
            field_dict["builtinTools"] = builtin_tools
        if dynamic_artifacts is not UNSET:
            field_dict["dynamicArtifacts"] = dynamic_artifacts
        if environment_secrets is not UNSET:
            field_dict["environmentSecrets"] = environment_secrets
        if harness is not UNSET:
            field_dict["harness"] = harness
        if input_schema is not UNSET:
            field_dict["inputSchema"] = input_schema
        if mcp_connections is not UNSET:
            field_dict["mcpConnections"] = mcp_connections
        if model_settings is not UNSET:
            field_dict["modelSettings"] = model_settings
        if skill_bundles is not UNSET:
            field_dict["skillBundles"] = skill_bundles

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.agent_artifact_requirement import AgentArtifactRequirement  # noqa: PLC0415
        from ..models.agent_limits import AgentLimits  # noqa: PLC0415
        from ..models.agent_mcp_connection import AgentMCPConnection  # noqa: PLC0415
        from ..models.agent_model_settings import AgentModelSettings  # noqa: PLC0415
        from ..models.agent_skill_bundle_input import AgentSkillBundleInput  # noqa: PLC0415
        from ..models.create_agent_spec_input_schema import CreateAgentSpecInputSchema  # noqa: PLC0415
        from ..models.create_agent_spec_output_schema import CreateAgentSpecOutputSchema  # noqa: PLC0415
        from ..models.dynamic_artifact_policy import DynamicArtifactPolicy  # noqa: PLC0415
        from ..models.environment_secret_input import EnvironmentSecretInput  # noqa: PLC0415

        d = dict(src_dict)
        instructions = d.pop("instructions")

        limits = AgentLimits.from_dict(d.pop("limits"))

        output_schema = CreateAgentSpecOutputSchema.from_dict(d.pop("outputSchema"))

        _artifacts = d.pop("artifacts", UNSET)
        artifacts: list[AgentArtifactRequirement] | Unset = UNSET
        if _artifacts is not UNSET:
            artifacts = []
            for artifacts_item_data in _artifacts:
                artifacts_item = AgentArtifactRequirement.from_dict(artifacts_item_data)

                artifacts.append(artifacts_item)

        _builtin_tools = d.pop("builtinTools", UNSET)
        builtin_tools: list[AgentBuiltinToolsItem] | Unset = UNSET
        if _builtin_tools is not UNSET:
            builtin_tools = []
            for componentsschemas_agent_builtin_tools_item_data in _builtin_tools:
                componentsschemas_agent_builtin_tools_item = AgentBuiltinToolsItem(
                    componentsschemas_agent_builtin_tools_item_data
                )

                builtin_tools.append(componentsschemas_agent_builtin_tools_item)

        _dynamic_artifacts = d.pop("dynamicArtifacts", UNSET)
        dynamic_artifacts: DynamicArtifactPolicy | Unset
        if isinstance(_dynamic_artifacts, Unset):
            dynamic_artifacts = UNSET
        else:
            dynamic_artifacts = DynamicArtifactPolicy.from_dict(_dynamic_artifacts)

        _environment_secrets = d.pop("environmentSecrets", UNSET)
        environment_secrets: list[EnvironmentSecretInput] | Unset = UNSET
        if _environment_secrets is not UNSET:
            environment_secrets = []
            for environment_secrets_item_data in _environment_secrets:
                environment_secrets_item = EnvironmentSecretInput.from_dict(
                    environment_secrets_item_data
                )

                environment_secrets.append(environment_secrets_item)

        _harness = d.pop("harness", UNSET)
        harness: AgentHarness | Unset
        if isinstance(_harness, Unset):
            harness = UNSET
        else:
            harness = AgentHarness(_harness)

        _input_schema = d.pop("inputSchema", UNSET)
        input_schema: CreateAgentSpecInputSchema | Unset
        if isinstance(_input_schema, Unset):
            input_schema = UNSET
        else:
            input_schema = CreateAgentSpecInputSchema.from_dict(_input_schema)

        _mcp_connections = d.pop("mcpConnections", UNSET)
        mcp_connections: list[AgentMCPConnection] | Unset = UNSET
        if _mcp_connections is not UNSET:
            mcp_connections = []
            for mcp_connections_item_data in _mcp_connections:
                mcp_connections_item = AgentMCPConnection.from_dict(mcp_connections_item_data)

                mcp_connections.append(mcp_connections_item)

        _model_settings = d.pop("modelSettings", UNSET)
        model_settings: AgentModelSettings | Unset
        if isinstance(_model_settings, Unset):
            model_settings = UNSET
        else:
            model_settings = AgentModelSettings.from_dict(_model_settings)

        _skill_bundles = d.pop("skillBundles", UNSET)
        skill_bundles: list[AgentSkillBundleInput] | Unset = UNSET
        if _skill_bundles is not UNSET:
            skill_bundles = []
            for skill_bundles_item_data in _skill_bundles:
                skill_bundles_item = AgentSkillBundleInput.from_dict(skill_bundles_item_data)

                skill_bundles.append(skill_bundles_item)

        create_agent_spec = cls(
            instructions=instructions,
            limits=limits,
            output_schema=output_schema,
            artifacts=artifacts,
            builtin_tools=builtin_tools,
            dynamic_artifacts=dynamic_artifacts,
            environment_secrets=environment_secrets,
            harness=harness,
            input_schema=input_schema,
            mcp_connections=mcp_connections,
            model_settings=model_settings,
            skill_bundles=skill_bundles,
        )

        return create_agent_spec
