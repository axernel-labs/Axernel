"""Translate Strands hook events into the runner's two output streams."""

import json
from typing import Literal

from pydantic import JsonValue, TypeAdapter
from strands.hooks import AfterToolCallEvent, BeforeToolCallEvent, MessageAddedEvent
from strands.types.tools import ToolResultContent

from .protocol import MAX_DETAIL_BYTES, AuditPayload
from .redaction import SecretRedactor
from .transport import ProcessContext

_json_value: TypeAdapter[JsonValue] = TypeAdapter(JsonValue)


def _bounded_text(value: str) -> tuple[str, bool]:
    encoded = value.encode()
    if len(encoded) <= MAX_DETAIL_BYTES:
        return value, False
    return encoded[:MAX_DETAIL_BYTES].decode("utf-8", errors="ignore"), True


def _result_content(value: ToolResultContent) -> JsonValue:
    if "text" in value:
        return {"text": value["text"]}
    if "json" in value:
        return {"json": _json_value.validate_python(value["json"])}
    if "image" in value:
        image = value["image"]
        source = image["source"]
        return {
            "image": {
                "format": image["format"],
                "source": "bytes" if "bytes" in source else "location",
                **({"byteLength": len(source["bytes"])} if "bytes" in source else {}),
            }
        }
    document = value["document"]
    source = document["source"]
    return {
        "document": {
            "name": document["name"],
            "format": document["format"],
            "source": "bytes" if "bytes" in source else "location",
            **({"byteLength": len(source["bytes"])} if "bytes" in source else {}),
        }
    }


class HookObserver:
    def __init__(self, context: ProcessContext, redactor: SecretRedactor) -> None:
        self._context = context
        self._redactor = redactor
        self._execution_started = False
        self._active_tools: dict[str, str] = {}
        self._cancelled_tools: dict[str, str] = {}
        self._retrying_tools: set[str] = set()

    def _audit_payload(self, value: JsonValue) -> AuditPayload:
        safe = self._redactor.json(value)
        serialized = json.dumps(safe, ensure_ascii=False, separators=(",", ":"))
        text, truncated = _bounded_text(serialized)
        return AuditPayload(text=text, truncated=truncated)

    def execution_started(self) -> None:
        if self._execution_started:
            return
        self._context.execution_started()
        self._execution_started = True

    def message_added(self, event: MessageAddedEvent) -> None:
        message = event.message
        if message["role"] == "user":
            self.execution_started()
            return
        if message["role"] != "assistant":
            return
        reasoning = "".join(
            block["reasoningContent"]["reasoningText"].get("text", "")
            for block in message["content"]
            if "reasoningContent" in block and "reasoningText" in block["reasoningContent"]
        )
        if reasoning:
            safe, truncated = _bounded_text(self._redactor.text(reasoning))
            self._context.assistant_reasoning(safe, truncated)
        text = "".join(block["text"] for block in message["content"] if "text" in block)
        if not text:
            return
        safe, truncated = _bounded_text(self._redactor.text(text))
        self._context.assistant_message(safe, truncated)

    def before_tool_call(self, event: BeforeToolCallEvent) -> None:
        tool = event.tool_use
        tool_id, name = tool["toolUseId"], tool["name"]
        if event.cancel_tool is not False:
            self._cancelled_tools[tool_id] = name
            return
        active_name = self._active_tools.get(tool_id)
        if active_name is not None:
            if active_name != name:
                raise ValueError("A retried tool call changed its name")
            if tool_id not in self._retrying_tools:
                raise ValueError("Observed a tool start more than once")
            self._retrying_tools.remove(tool_id)
            return
        self._active_tools[tool_id] = name
        self._context.tool_started(tool_id, name)
        self._context.audit_tool_input(
            tool_id,
            name,
            self._audit_payload(_json_value.validate_python(tool["input"])),
        )

    def after_tool_call(self, event: AfterToolCallEvent) -> None:
        tool = event.tool_use
        tool_id, name = tool["toolUseId"], tool["name"]
        cancelled_name = self._cancelled_tools.pop(tool_id, None)
        if cancelled_name is not None:
            if cancelled_name != name:
                raise ValueError("A cancelled tool completion changed its name")
            return
        if self._active_tools.get(tool_id) != name:
            raise ValueError("Observed a tool completion without a matching start")
        if event.retry:
            self._retrying_tools.add(tool_id)
            return
        if event.result["toolUseId"] != tool_id:
            raise ValueError("Tool result ID does not match its call")
        self._active_tools.pop(tool_id)
        self._retrying_tools.discard(tool_id)
        status: Literal["succeeded", "failed"] = (
            "succeeded"
            if event.result["status"] == "success" and event.exception is None
            else "failed"
        )
        self._context.tool_completed(tool_id, name, status)
        result: dict[str, JsonValue] = {
            "content": [_result_content(item) for item in event.result["content"]]
        }
        if event.exception is not None:
            result["error"] = str(event.exception)
        self._context.audit_tool_output(tool_id, name, status, self._audit_payload(result))

    def assert_complete(self) -> None:
        if self._active_tools or self._cancelled_tools:
            raise ValueError("A tool completion observation is missing")
