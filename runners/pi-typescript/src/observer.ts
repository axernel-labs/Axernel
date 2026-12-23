import type { AssistantMessage, ToolResultMessage } from "@earendil-works/pi-ai";
import type { AgentEvent } from "@earendil-works/pi-agent-core";
import type { SessionManager } from "@earendil-works/pi-coding-agent";
import type { EventWriter } from "./events.js";
import type { AuditWriter } from "./audit.js";
import type { Credentials } from "./credentials.js";
import { RunFailure } from "./failure.js";

// Preserve the role, block types and call IDs used to recover interrupted turns.
export function savedMessage(message: AssistantMessage | ToolResultMessage, redact: Credentials["redact"]) {
    if (message.role === "toolResult") {
        const content = message.content.map(block =>
            block.type === "text" ? { ...block, text: redact.text(block.text) } : block);
        return { ...message, content, details: undefined, nestedCalls: undefined };
    }

    const content = message.content.map(redact.reasoning).map(block => {
        switch (block.type) {
            case "text":
                return { ...block, text: redact.text(block.text) };
            case "thinking":
                return block;
            case "toolCall":
                return {
                    ...block,
                    arguments: redact.fields(block.arguments),
                    argumentsError: block.argumentsError && redact.text(block.argumentsError),
                };
        }
    });
    return { ...message, content, diagnostics: undefined };
}

export function observe(session: SessionManager, events: EventWriter, audit: AuditWriter, secrets: Credentials) {
    const { redact } = secrets;
    return async (event: AgentEvent) => {
        if (event.type === "tool_execution_start") {
            const id = redact.text(event.toolCallId);
            const name = redact.text(event.toolName);
            await events.toolStarted(id, name);
            audit.toolInput(id, name, redact.clean(event.args));
        }
        if (event.type === "tool_execution_end") {
            const id = redact.text(event.toolCallId);
            const name = redact.text(event.toolName);
            const status = event.isError ? "failed" : "succeeded";
            const content = event.result.content.map((block: { type: string; text?: string }) =>
                block.type === "text" ? { text: redact.text(block.text ?? "") } : { type: block.type });
            const truncated = event.result.details?.truncated === true || event.result.content.some(
                (block: { type: string }) => block.type !== "text"
            );
            audit.toolOutput(id, name, status, content, truncated);
            await events.toolCompleted(id, name, status);
        }

        if (event.type !== "message_end") return;
        const message = event.message;
        if (message.role !== "assistant" && message.role !== "toolResult") return;
        if (message.role === "assistant" && ["error", "aborted"].includes(message.stopReason)) return;
        try {
            session.appendMessage(savedMessage(message, redact));
        } catch {
            throw new RunFailure("SESSION_SAVE_FAILED", "Cannot save the Pi session.");
        }
        if (message.role === "assistant") {
            let text = "";
            let reasoning = "";
            for (const block of message.content) {
                if (block.type === "text") text += block.text;
                if (block.type === "thinking" && !block.redacted) reasoning += block.thinking;
            }
            if (reasoning) await events.assistantReasoning(redact.text(reasoning));
            if (text) await events.assistantMessage(redact.text(text));
        }
    };
}
