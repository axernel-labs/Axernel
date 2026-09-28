"""Small wire examples shared by the protocol tests."""

from collections.abc import Mapping


def valid_configuration() -> dict[str, object]:
    return {
        "instructions": "Complete the task and submit the result.",
        "outputSchema": {"type": "object", "properties": {"summary": {"type": "string"}}},
        "skills": ["/axernel/skills/review"],
        "mcpServers": {
            "github": {
                "transport": "streamable-http",
                "url": "https://gateway.example/mcp",
                "headers": {"x-bf-vk": "${BIFROST_MCP_KEY}"},
            }
        },
    }


def valid_request() -> dict[str, object]:
    return {
        "protocolVersion": 2,
        "runId": "run-123",
        "runAttempt": 1,
        "sessionDirectory": "/state/sessions",
        "workingDirectory": "/workspace",
        "secretEnvironmentVariables": ["GH_TOKEN"],
        "configuration": valid_configuration(),
        "submission": {
            "runtimeExecutable": "/opt/axernel/agent-runtime",
            "supervisorUrl": "http://127.0.0.1:8081",
        },
        "artifacts": {
            "directory": "/workspace/artifacts/run-123",
            "requirements": [{"name": "report", "fileName": "report.md", "required": True}],
        },
        "input": {"data": {"task": "Write a short report."}},
        "model": {
            "baseUrl": "https://gateway.example/v1",
            "modelId": "provider/model",
            "apiKeyEnvironmentVariable": "BIFROST_MODEL_KEY",
            "contextWindowLimit": 131072,
            "maxOutputTokens": 4096,
        },
        "limits": {"maxSteps": 30},
    }


def with_field(request: Mapping[str, object], key: str, value: object) -> dict[str, object]:
    return {**request, key: value}
