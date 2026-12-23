import { compile } from "@earendil-works/pi-schema";
import { boundedText, maxRecordBytes, toolCall, type ToolStatus } from "./output.js";
import { protocolVersion, requestFormats, sessionIdSchema } from "./request.js";

const isSessionId = compile(sessionIdSchema).check;

type SessionMode = "fresh" | "resumed";
export type FailureCode =
    | "INVALID_REQUEST" | "SESSION_NOT_FOUND" | "SESSION_CORRUPT"
    | "INITIALIZATION_FAILED" | "MODEL_FAILED" | "STEP_LIMIT_REACHED"
    | "SUBMISSION_MISSING" | "SUBMISSION_REJECTED" | "SUBMISSION_UNAVAILABLE"
    | "SESSION_SAVE_FAILED" | "OUTPUT_FAILED" | "INTERNAL_ERROR";

export type AcceptedStatus = "completed" | "needs_input" | "unable_to_complete";
export type Outcome =
    | { status: AcceptedStatus; sessionId: string }
    | { status: "failed"; sessionId: string | null; error: { code: FailureCode; message: string } }
    | { status: "cancelled"; sessionId: string | null; reason: string };

type RunnerEvent =
    | { type: "session.ready"; sessionId: string; mode: SessionMode }
    | { type: "execution.started" }
    | { type: "assistant.message" | "assistant.reasoning"; text: string; truncated: boolean }
    | { type: "tool.started"; toolCallId: string; toolName: string }
    | { type: "tool.completed"; toolCallId: string; toolName: string; status: ToolStatus }
    | ({ type: "execution.finished" } & Outcome);

function writeToStdout(line: string): Promise<void> {
    return new Promise((resolve, reject) => {
        process.stdout.write(line, error => {
            if (error) reject(error);
            else resolve();
        });
    });
}

export class EventWriter {
    private sequence = 1;
    sessionId?: string;
    private state: "open" | "finished" | "failed" = "open";

    constructor(
        private readonly runId: string,
        private readonly runAttempt: number,
        private readonly writeLine: (line: string) => void | Promise<void> = writeToStdout,
    ) {}

    async sessionReady(sessionId: string, mode: SessionMode): Promise<void> {
        if (!isSessionId(sessionId)) {
            throw new Error("Invalid session ID");
        }
        await this.write({ type: "session.ready", sessionId, mode });
        this.sessionId = sessionId;
    }

    async executionStarted(): Promise<void> {
        await this.write({ type: "execution.started" });
    }

    async assistantMessage(text: string, truncated = false): Promise<void> {
        await this.write({ type: "assistant.message", ...boundedText(text, truncated) });
    }

    async assistantReasoning(text: string, truncated = false): Promise<void> {
        await this.write({ type: "assistant.reasoning", ...boundedText(text, truncated) });
    }

    async toolStarted(toolCallId: string, toolName: string): Promise<void> {
        await this.write({ type: "tool.started", ...toolCall(toolCallId, toolName) });
    }

    async toolCompleted(toolCallId: string, toolName: string, status: ToolStatus): Promise<void> {
        await this.write({ type: "tool.completed", ...toolCall(toolCallId, toolName), status });
    }

    async finish(outcome: Outcome): Promise<void> {
        if (outcome.sessionId !== null && !isSessionId(outcome.sessionId)) {
            throw new Error("Invalid session ID");
        }
        if (outcome.status === "failed" && !requestFormats.nonBlank(outcome.error.message)) {
            throw new Error("Invalid failure message");
        }
        if (outcome.status === "cancelled" && !requestFormats.nonBlank(outcome.reason)) {
            throw new Error("Invalid cancellation reason");
        }
        await this.write({ ...outcome, type: "execution.finished" });
        this.state = "finished";
    }

    private async write(event: RunnerEvent): Promise<void> {
        if (this.state !== "open") {
            throw new Error("Runner event stream has " + this.state);
        }

        const record = {
            protocolVersion,
            runId: this.runId,
            runAttempt: this.runAttempt,
            sequence: this.sequence,
            timestamp: new Date().toISOString(),
            ...event,
        };

        const json = JSON.stringify(record);
        if (Buffer.byteLength(json) > maxRecordBytes) {
            throw new Error("Runner event exceeds 1 MiB");
        }

        try {
            await this.writeLine(json + "\n");
        } catch (error) {
            this.state = "failed";
            throw error;
        }
        this.sequence++;
    }
}
