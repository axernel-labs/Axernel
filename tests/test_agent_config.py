"""Gateway and MCP credentials are resolved before the agent can use tools."""

import pytest

from axernel_strands_runner.agent_config import (
    build_mcp_servers,
    build_model,
    credential_values,
    scrub_connection_credentials,
)
from axernel_strands_runner.protocol import RunRequest

from .fixtures import valid_configuration, valid_request


def request() -> RunRequest:
    wire = valid_request()
    wire["configuration"] = {
        **valid_configuration(),
        "mcpServers": {
            "github": {
                "transport": "streamable-http",
                "url": "https://gateway.example/mcp",
                "headers": {"x-bf-vk": "${BIFROST_MCP_KEY}"},
            },
            "local": {
                "transport": "stdio",
                "executable": "/opt/tools/local-mcp",
                "args": ["serve"],
                "environmentVariables": ["LOCAL_MCP_KEY"],
            },
        },
    }
    return RunRequest.model_validate(wire)


def environment() -> dict[str, str]:
    return {
        "BIFROST_MODEL_KEY": "model-secret",
        "BIFROST_MCP_KEY": "mcp-secret",
        "LOCAL_MCP_KEY": "local-secret",
        "GH_TOKEN": "tool-secret",
    }


def test_model_uses_request_gateway_key_url_and_per_response_limit() -> None:
    model = build_model(request(), environment())
    assert model.client_args == {
        "api_key": "model-secret",
        "base_url": "https://gateway.example/v1",
    }
    config = model.get_config()
    assert config["model_id"] == "provider/model"
    assert config["context_window_limit"] == 131072
    assert config["params"] == {"max_tokens": 4096}


def test_mcp_config_resolves_only_declared_environment_credentials() -> None:
    servers = build_mcp_servers(request(), environment())
    assert servers == {
        "github": {
            "url": "https://gateway.example/mcp",
            "transport": "streamable-http",
            "headers": {"x-bf-vk": "mcp-secret"},
            "continue_on_error": False,
            "prefix": "github",
        },
        "local": {
            "command": "/opt/tools/local-mcp",
            "args": ["serve"],
            "env": {"LOCAL_MCP_KEY": "local-secret"},
            "transport": "stdio",
            "continue_on_error": False,
            "prefix": "local",
        },
    }


def test_scrubbing_removes_connection_keys_but_leaves_tool_environment() -> None:
    variables = environment()
    assert set(credential_values(request(), variables)) == {
        "model-secret",
        "mcp-secret",
        "local-secret",
        "tool-secret",
    }
    scrub_connection_credentials(request(), variables)
    assert variables == {"GH_TOKEN": "tool-secret"}


def test_missing_model_or_mcp_credential_fails_without_exposing_a_value() -> None:
    variables = environment()
    del variables["BIFROST_MODEL_KEY"]
    with pytest.raises(ValueError, match="Model credential is unavailable"):
        build_model(request(), variables)
    variables = environment()
    del variables["BIFROST_MCP_KEY"]
    with pytest.raises(ValueError, match="MCP credential is unavailable"):
        build_mcp_servers(request(), variables)
