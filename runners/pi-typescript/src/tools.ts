import { randomUUID } from "node:crypto";
import { mkdir, writeFile } from "node:fs/promises";
import { MCP_OUTPUT_MAX_BYTES } from "@earendil-works/pi-mcp";
import { join } from "node:path";
import type { AgentTool, AfterToolCallContext } from "@earendil-works/pi-agent-core";
import { arr, obj, oneOf, str } from "@earendil-works/pi-schema";
import {
    createReadTool, createWriteTool, createEditTool, truncateHead, truncateLine, truncateTail, type SessionManager,
} from "@earendil-works/pi-coding-agent";
import type { Credentials } from "./credentials.js";
import { defaultBuiltinTools, type RunnerRequest } from "./request.js";
import type { Shell } from "./shell.js";

const todoParameters = obj({
    tasks: arr(obj({
        title: str({ minLength: 1 }),
        status: oneOf(["pending", "in_progress", "completed"]),
    }), { maxItems: 100 }),
});

export function builtinTools(
    request: RunnerRequest,
    session: SessionManager,
    credentials: Credentials,
    shell: Shell,
) {
    const cwd = request.workingDirectory;
    const enabled = request.configuration.builtinTools ?? defaultBuiltinTools;
    const tools = [];

    if (enabled.includes("read")) {
        tools.push(createReadTool(cwd));
    }

    if (enabled.includes("write")) {
        tools.push(createWriteTool(cwd));
    }

    if (enabled.includes("edit")) {
        tools.push(createEditTool(cwd));
    }

    if (enabled.includes("update_tasks")) {
        tools.push(createTaskListTool(session, credentials));
    }

    if (enabled.includes("shell")) {
        tools.push(shell.command, shell.control);
    }

    return tools;
}

function createTaskListTool(
    session: SessionManager,
    credentials: Credentials,
): AgentTool<typeof todoParameters> {
    return {
        name: "update_tasks",
        label: "Task list",
        description: "Replace the progress list for multi-step work. Send the complete list.",
        parameters: todoParameters,
        async execute(_, args) {
            const tasks = credentials.redact.clean(args.tasks);
            session.appendCustomEntry("axernel-tasks", tasks);
            return { content: [{ type: "text", text: JSON.stringify(tasks) }], details: undefined };
        },
    };
}

export async function toolResult(
    result: AfterToolCallContext["result"], directory: string, redact: Credentials["redact"],
    maxBytes = MCP_OUTPUT_MAX_BYTES,
) {
    const blocks = result.content.map(block =>
        block.type === "text" ? { ...block, text: redact.text(block.text) } : block);
    const text = blocks.filter(block => block.type === "text").map(block => block.text).join("\n");
    const limit = Math.min(maxBytes, MCP_OUTPUT_MAX_BYTES);
    if (Buffer.byteLength(text) <= limit) {
        const truncated = result.details?.truncation?.truncated === true;
        return { content: blocks, details: { truncated } };
    }

    let file = result.details?.fullOutputPath;
    if (!file && !result.details?.fullOutputError) {
        try {
            await mkdir(directory, { recursive: true, mode: 0o700 });
            const path = join(directory, randomUUID() + ".txt");
            await writeFile(path, text, { mode: 0o600, flag: "wx" });
            file = path;
        } catch {
            // The preview is still useful if the log cannot be saved.
        }
    }
    const notice = file ? "[Output truncated. Full output: " + file + " (read with offset/limit)]"
        : "[Output truncated. Could not save the full output.]";

    const half = Math.max(0, Math.floor((limit - Buffer.byteLength(notice) - 2) / 2));
    const head = truncateHead(text, { maxBytes: half });
    const start = head.firstLineExceedsLimit ? truncateLine(text, Math.floor(half / 3)).text : head.content;
    const end = truncateTail(text, { maxBytes: half }).content;
    const preview = { type: "text" as const, text: [start, notice, end].join("\n") };
    const images = blocks.filter(block => block.type === "image");
    return { content: [preview, ...images], details: { truncated: true } };
}
