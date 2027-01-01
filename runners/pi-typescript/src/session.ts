import { createHash } from "node:crypto";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { SessionManager, type SessionEntry } from "@earendil-works/pi-coding-agent";
import { arr, compile, obj, oneOf, str } from "@earendil-works/pi-schema";
import { RunFailure } from "./failure.js";
import { requestFormats, type RunnerRequest } from "./request.js";

export const taskListEntry = "axernel-tasks";

export const taskListSchema = arr(obj({
    title: str({ minLength: 1 }),
    status: oneOf(["pending", "in_progress", "completed"]),
}), { maxItems: 100 });

const isTaskList = compile(taskListSchema).check;

export function latestTaskList(session: SessionManager) {
    const entries = session.getBranch();
    const latest = entries.findLast(entry =>
        entry.type === "custom" && entry.customType === taskListEntry
    );

    if (latest?.type !== "custom") return undefined;

    if (!isTaskList(latest.data)) {
        throw new RunFailure("SESSION_CORRUPT", "Invalid saved task list.");
    }

    return latest.data;
}

export function openSession(request: RunnerRequest): SessionManager {
    const { runId, sessionId, workingDirectory } = request;
    const id = sessionId ?? createHash("sha256").update(runId).digest("hex");
    const directory = join(request.sessionDirectory, id, "session");

    try {
        const files = existsSync(directory)
            ? readdirSync(directory).filter(name => name.endsWith(".jsonl"))
            : [];
        if (files.length === 0) {
            if (sessionId) {
                throw new RunFailure("SESSION_NOT_FOUND", "The requested Pi session is missing.");
            }
            return SessionManager.create(workingDirectory, directory, { id });
        }
        if (files.length !== 1) {
            throw new Error("Ambiguous session");
        }

        const file = join(directory, files[0]);
        const lines = readFileSync(file, "utf8").trimEnd().split("\n");
        const header = JSON.parse(lines[0]);
        if (header.type !== "session" || header.id !== id || header.cwd !== workingDirectory) {
            throw new Error("Invalid session header");
        }
        const ids = new Set<string>();
        let previousId: string | null = null;
        for (const line of lines.slice(1)) {
            const entry = JSON.parse(line);
            if (!entry.type || typeof entry.id !== "string" || !entry.id || ids.has(entry.id)) {
                throw new Error("Invalid session entry");
            }
            if (entry.parentId !== previousId) {
                throw new Error("Invalid session parent");
            }
            if (entry.type === "compaction" && !ids.has(entry.firstKeptEntryId)) {
                throw new Error("Invalid compaction boundary");
            }
            ids.add(entry.id);
            previousId = entry.id;
        }
        return SessionManager.open(file, directory, workingDirectory);
    } catch (error) {
        if (error instanceof RunFailure) throw error;
        throw new RunFailure("SESSION_CORRUPT", "Cannot restore the saved Pi session.");
    }
}

export function restoreCallBudget(session: SessionManager, request: RunnerRequest, signal: AbortSignal) {
    const { runId, limits } = request;
    let used = session.getBranch().filter(entry =>
        entry.type === "custom" && entry.customType === "axernel-call" && entry.data === runId
    ).length;

    return {
        get remaining() { return limits.maxSteps - used; },
        recordCall() {
            signal.throwIfAborted();
            try {
                session.appendCustomEntry("axernel-call", runId);
            } catch {
                throw new RunFailure("SESSION_SAVE_FAILED", "Cannot record the model request.");
            }
            used++;
        },
    };
}

export function prepareInput(session: SessionManager, request: RunnerRequest, prompt: string): void {
    const entries = session.getBranch();
    const marker = entries.findIndex(entry =>
        entry.type === "custom" && entry.customType === "axernel-run" && entry.data === request.runId
    );
    const runEntries = marker < 0 ? [] : entries.slice(marker + 1);
    if (runEntries.some(entry => entry.type === "custom" && entry.customType === "axernel-run")) {
        throw new RunFailure("SESSION_CORRUPT", "A later run is already present in the session.");
    }
    const saved = runEntries.some(entry =>
        entry.type === "message" && entry.message.role === "user"
    );

    if (!saved && request.resumeInterrupted) {
        throw new RunFailure("SESSION_CORRUPT", "The acknowledged input is missing.");
    }
    if (!saved) {
        try {
            if (marker < 0) session.appendCustomEntry("axernel-run", request.runId);
            session.appendMessage({ role: "user", content: prompt, timestamp: Date.now() });
        } catch {
            throw new RunFailure("SESSION_SAVE_FAILED", "Cannot save the run input.");
        }
        return;
    }

    const pending = findPendingToolCalls(runEntries);
    recordInterruptedToolCalls(session, pending);

    if (session.buildSessionContext().messages.at(-1)?.role === "assistant") {
        throw new RunFailure("SUBMISSION_MISSING", "The previous attempt ended without a submission.");
    }
}

function findPendingToolCalls(entries: SessionEntry[]): Map<string, string> {
    const pending = new Map<string, string>();
    const missingResult = "A tool result is missing. Check its effects before retrying.";

    for (const entry of entries) {
        if (entry.type !== "message") continue;
        const message = entry.message;
        if (!message?.role) throw new RunFailure("SESSION_CORRUPT", "Invalid saved message.");
        if (message.role === "toolResult") {
            const name = pending.get(message.toolCallId);
            if (!name || name !== message.toolName) {
                throw new RunFailure("SESSION_CORRUPT", "A tool result does not match a pending call.");
            }
            pending.delete(message.toolCallId);
            continue;
        }
        if (pending.size > 0) throw new RunFailure("SESSION_CORRUPT", missingResult);
        if (message.role !== "assistant") continue;
        if (!Array.isArray(message.content)) {
            throw new RunFailure("SESSION_CORRUPT", "Invalid saved assistant message.");
        }
        for (const block of message.content) {
            if (!block?.type) throw new RunFailure("SESSION_CORRUPT", "Invalid saved content block.");
            if (block.type !== "toolCall") continue;
            if (typeof block.id !== "string" || !requestFormats.nonBlank(block.id) || pending.has(block.id)) {
                throw new RunFailure("SESSION_CORRUPT", "Invalid or duplicate tool call in a saved turn.");
            }
            if (typeof block.name !== "string" || !requestFormats.nonBlank(block.name)) {
                throw new RunFailure("SESSION_CORRUPT", "Invalid tool name in a saved turn.");
            }
            const args = block.arguments;
            if (args === null || typeof args !== "object" || Array.isArray(args)) {
                throw new RunFailure("SESSION_CORRUPT", "Invalid tool arguments in a saved turn.");
            }
            pending.set(block.id, block.name);
        }
    }
    return pending;
}

function recordInterruptedToolCalls(
    session: SessionManager,
    pending: Map<string, string>,
): void {
    const text =
        "Execution was interrupted before the result was saved. " +
        "The operation may have completed. Check its effects before " +
        "repeating it. If you cannot verify the outcome and repeating " +
        "the operation could cause harm, ask the user.";

    try {
        for (const [toolCallId, toolName] of pending) {
            session.appendMessage({
                role: "toolResult",
                toolCallId,
                toolName,
                isError: true,
                content: [{ type: "text", text }],
                timestamp: Date.now(),
            });
        }
    } catch {
        throw new RunFailure(
            "SESSION_SAVE_FAILED",
            "Cannot save interrupted tool results.",
        );
    }
}
