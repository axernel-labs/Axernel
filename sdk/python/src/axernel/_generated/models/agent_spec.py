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
    from ..models.agent_skill_bundle import AgentSkillBundle
    from ..models.agent_spec_input_schema import AgentSpecInputSchema
    from ..models.agent_spec_output_schema import AgentSpecOutputSchema
    from ..models.dynamic_artifact_policy import DynamicArtifactPolicy
    from ..models.environment_secret import EnvironmentSecret


T = TypeVar("T", bound="AgentSpec")


@_attrs_define
class AgentSpec:
    """Returned by reads and accepted by updates. Updates retain the current harness when it is omitted. Updates retain the
    current built-in tools when omitted. Each skill bundle and environment secret must specify its version.

        Attributes:
            artifacts (list[AgentArtifactRequirement]): Artifact names and destination filenames must be unique.
            environment_secrets (list[EnvironmentSecret]): Project secrets set as environment variables for the agent's
                tools, each at a pinned version. Agent code can read these values, so prefer short-lived, narrowly scoped
                tokens. Values are redacted from run output. Saving needs secrets:execute on every bound secret, including
                unchanged ones.
            instructions (str):
            limits (AgentLimits):
            mcp_connections (list[AgentMCPConnection]): MCP connections in the project's organisation, by name.
            output_schema (AgentSpecOutputSchema): Required JSON Schema document with no external references.
            skill_bundles (list[AgentSkillBundle]): Skill bundles in the project's organisation, each at a pinned version.
            builtin_tools (list[AgentBuiltinToolsItem] | Unset): Built-in tools available to the agent. An empty list
                disables all configurable built-in tools.
            dynamic_artifacts (DynamicArtifactPolicy | Unset): Collect files from the current run's artifact directory. An
                empty object enables collection without requiring files. Omitting this field disables collection on create and
                update. Cannot be combined with a nonempty artifacts list.
            harness (AgentHarness | Unset):
            input_schema (AgentSpecInputSchema | Unset): Optional JSON Schema document with no external references.
            model_settings (AgentModelSettings | Unset):
    """

    artifacts: list[AgentArtifactRequirement]
    environment_secrets: list[EnvironmentSecret]
    instructions: str
    limits: AgentLimits
    mcp_connections: list[AgentMCPConnection]
    output_schema: AgentSpecOutputSchema
    skill_bundles: list[AgentSkillBundle]
    builtin_tools: list[AgentBuiltinToolsItem] | Unset = UNSET
    dynamic_artifacts: DynamicArtifactPolicy | Unset = UNSET
    harness: AgentHarness | Unset = UNSET
    input_schema: AgentSpecInputSchema | Unset = UNSET
    model_settings: AgentModelSettings | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        artifacts = []
        for artifacts_item_data in self.artifacts:
            artifacts_item = artifacts_item_data.to_dict()
            artifacts.append(artifacts_item)

        environment_secrets = []
        for environment_secrets_item_data in self.environment_secrets:
            environment_secrets_item = environment_secrets_item_data.to_dict()
            environment_secrets.append(environment_secrets_item)

        instructions = self.instructions

        limits = self.limits.to_dict()

        mcp_connections = []
        for mcp_connections_item_data in self.mcp_connections:
            mcp_connections_item = mcp_connections_item_data.to_dict()
            mcp_connections.append(mcp_connections_item)

        output_schema = self.output_schema.to_dict()

        skill_bundles = []
        for skill_bundles_item_data in self.skill_bundles:
            skill_bundles_item = skill_bundles_item_data.to_dict()
            skill_bundles.append(skill_bundles_item)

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

        harness: str | Unset = UNSET
        if not isinstance(self.harness, Unset):
            harness = self.harness.value

        input_schema: dict[str, Any] | Unset = UNSET
        if not isinstance(self.input_schema, Unset):
            input_schema = self.input_schema.to_dict()

        model_settings: dict[str, Any] | Unset = UNSET
        if not isinstance(self.model_settings, Unset):
            model_settings = self.model_settings.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "artifacts": artifacts,
                "environmentSecrets": environment_secrets,
                "instructions": instructions,
                "limits": limits,
                "mcpConnections": mcp_connections,
                "outputSchema": output_schema,
                "skillBundles": skill_bundles,
            }
        )
        if builtin_tools is not UNSET:
            field_dict["builtinTools"] = builtin_tools
        if dynamic_artifacts is not UNSET:
            field_dict["dynamicArtifacts"] = dynamic_artifacts
        if harness is not UNSET:
            field_dict["harness"] = harness
        if input_schema is not UNSET:
            field_dict["inputSchema"] = input_schema
        if model_settings is not UNSET:
            field_dict["modelSettings"] = model_settings

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.agent_artifact_requirement import AgentArtifactRequirement  # noqa: PLC0415
        from ..models.agent_limits import AgentLimits  # noqa: PLC0415
        from ..models.agent_mcp_connection import AgentMCPConnection  # noqa: PLC0415
        from ..models.agent_model_settings import AgentModelSettings  # noqa: PLC0415
        from ..models.agent_skill_bundle import AgentSkillBundle  # noqa: PLC0415
        from ..models.agent_spec_input_schema import AgentSpecInputSchema  # noqa: PLC0415
        from ..models.agent_spec_output_schema import AgentSpecOutputSchema  # noqa: PLC0415
        from ..models.dynamic_artifact_policy import DynamicArtifactPolicy  # noqa: PLC0415
        from ..models.environment_secret import EnvironmentSecret  # noqa: PLC0415

        d = dict(src_dict)
        artifacts = []
        _artifacts = d.pop("artifacts")
        for artifacts_item_data in _artifacts:
            artifacts_item = AgentArtifactRequirement.from_dict(artifacts_item_data)

            artifacts.append(artifacts_item)

        environment_secrets = []
        _environment_secrets = d.pop("environmentSecrets")
        for environment_secrets_item_data in _environment_secrets:
            environment_secrets_item = EnvironmentSecret.from_dict(environment_secrets_item_data)

            environment_secrets.append(environment_secrets_item)

        instructions = d.pop("instructions")

        limits = AgentLimits.from_dict(d.pop("limits"))

        mcp_connections = []
        _mcp_connections = d.pop("mcpConnections")
        for mcp_connections_item_data in _mcp_connections:
            mcp_connections_item = AgentMCPConnection.from_dict(mcp_connections_item_data)

            mcp_connections.append(mcp_connections_item)

        output_schema = AgentSpecOutputSchema.from_dict(d.pop("outputSchema"))

        skill_bundles = []
        _skill_bundles = d.pop("skillBundles")
        for skill_bundles_item_data in _skill_bundles:
            skill_bundles_item = AgentSkillBundle.from_dict(skill_bundles_item_data)

            skill_bundles.append(skill_bundles_item)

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

        _harness = d.pop("harness", UNSET)
        harness: AgentHarness | Unset
        if isinstance(_harness, Unset):
            harness = UNSET
        else:
            harness = AgentHarness(_harness)

        _input_schema = d.pop("inputSchema", UNSET)
        input_schema: AgentSpecInputSchema | Unset
        if isinstance(_input_schema, Unset):
            input_schema = UNSET
        else:
            input_schema = AgentSpecInputSchema.from_dict(_input_schema)

        _model_settings = d.pop("modelSettings", UNSET)
        model_settings: AgentModelSettings | Unset
        if isinstance(_model_settings, Unset):
            model_settings = UNSET
        else:
            model_settings = AgentModelSettings.from_dict(_model_settings)

        agent_spec = cls(
            artifacts=artifacts,
            environment_secrets=environment_secrets,
            instructions=instructions,
            limits=limits,
            mcp_connections=mcp_connections,
            output_schema=output_schema,
            skill_bundles=skill_bundles,
            builtin_tools=builtin_tools,
            dynamic_artifacts=dynamic_artifacts,
            harness=harness,
            input_schema=input_schema,
            model_settings=model_settings,
        )

        return agent_spec
