"""Translate a validated request into explicit model and MCP configuration."""

import re
from collections.abc import Mapping, MutableMapping

from strands.models.openai import OpenAIModel
from strands.tools.mcp import MCPServerConfig
from strands_harness import BuiltinPluginName, BuiltinToolName

from .protocol import RunRequest, StdioMcp

_ENV_REFERENCE = re.compile(r"\$\{(?:env:)?([A-Za-z_][A-Za-z0-9_]*)\}")


def build_builtin_tools(request: RunRequest) -> list[BuiltinToolName]:
    enabled = request.configuration.builtin_tools

    return [name for name in enabled if name != "update_tasks"]


def build_builtin_plugins(request: RunRequest) -> list[BuiltinPluginName]:
    enabled = request.configuration.builtin_tools
    plugins: list[BuiltinPluginName] = []

    if "update_tasks" in enabled:
        plugins.append("todos")

    if "read" in enabled and "shell" in enabled:
        plugins.append("environment")

    return plugins


def _required(environment: Mapping[str, str], name: str, purpose: str) -> str:
    value = environment.get(name)
    if not value:
        raise ValueError(f"{purpose} credential is unavailable")
    return value


def _connection_names(request: RunRequest) -> set[str]:
    names = {request.model.api_key_environment_variable}
    for server in request.configuration.mcp_servers.values():
        if isinstance(server, StdioMcp):
            names.update(server.environment_variables)
        else:
            for value in (server.headers or {}).values():
                names.update(_ENV_REFERENCE.findall(value))
    return names


def restore_tool_environment(request: RunRequest, environment: MutableMapping[str, str]) -> None:
    """Resolve tool variables only after the interpreter has started."""
    for name in request.secret_environment_variables:
        alias = f"AXERNEL_TOOL_SECRET_{name}"
        if alias in environment:
            environment[name] = environment.pop(alias)


def credential_values(request: RunRequest, environment: Mapping[str, str]) -> tuple[str, ...]:
    """Values to replace before model text or tool data reaches either stream."""

    names = _connection_names(request) | set(request.secret_environment_variables)
    values = {_required(environment, name, "Secret") for name in names}
    return tuple(sorted(values, key=len, reverse=True))


def scrub_connection_credentials(
    request: RunRequest, environment: MutableMapping[str, str]
) -> None:
    """Keep model/MCP keys out of subprocesses used by shell and file tools."""

    for name in _connection_names(request):
        environment.pop(name, None)


def build_model(request: RunRequest, environment: Mapping[str, str]) -> OpenAIModel:
    key = _required(environment, request.model.api_key_environment_variable, "Model")
    client_args = {"api_key": key, "base_url": request.model.base_url}
    params: dict[str, str | int] = {}
    if request.model.max_output_tokens is not None:
        params["max_tokens"] = request.model.max_output_tokens
    if request.model.reasoning_effort is not None:
        params["reasoning_effort"] = request.model.reasoning_effort
    if not params:
        return OpenAIModel(
            client_args=client_args,
            model_id=request.model.model_id,
            context_window_limit=request.model.context_window_limit,
        )
    return OpenAIModel(
        client_args=client_args,
        model_id=request.model.model_id,
        context_window_limit=request.model.context_window_limit,
        params=params,
    )


def _interpolate(value: str, environment: Mapping[str, str]) -> str:
    return _ENV_REFERENCE.sub(lambda match: _required(environment, match.group(1), "MCP"), value)


def build_mcp_servers(
    request: RunRequest, environment: Mapping[str, str]
) -> dict[str, MCPServerConfig]:
    servers: dict[str, MCPServerConfig] = {}
    for name, server in request.configuration.mcp_servers.items():
        if isinstance(server, StdioMcp):
            config: MCPServerConfig = {
                "command": server.executable,
                "args": server.args,
                "env": {
                    variable: _required(environment, variable, "MCP")
                    for variable in server.environment_variables
                },
                "transport": "stdio",
                "continue_on_error": server.continue_on_error or False,
                "prefix": name,
            }
            if server.working_directory is not None:
                config["cwd"] = server.working_directory
        else:
            config = {
                "url": server.url,
                "transport": server.transport,
                "continue_on_error": server.continue_on_error or False,
                "prefix": name,
            }
            if server.headers is not None:
                config["headers"] = {
                    header: _interpolate(value, environment)
                    for header, value in server.headers.items()
                }
        servers[name] = config
    return servers
