import { writeFileSync } from "node:fs";
import { boundedText, maxRecordBytes, toolCall, type ToolStatus, type WriteLine } from "./output.js";

export class AuditOutputError extends Error {}

function writeToAudit(line: string): void {
    writeFileSync(3, line);
}

export class AuditWriter {
    private sequence = 1;
    private state: "open" | "sealed" | "failed" = "open";

    constructor(
        private readonly runId: string,
        private readonly runAttempt: number,
        private readonly writeLine: WriteLine = writeToAudit,
    ) {}

    toolInput(toolCallId: string, toolName: string, input: unknown): void {
        this.write(toolCallId, toolName, input);
    }

    toolOutput(toolCallId: string, toolName: string, status: ToolStatus, output: unknown, truncated = false): void {
        this.write(toolCallId, toolName, output, status, truncated);
    }

    seal(): void {
        this.checkOpen();
        this.state = "sealed";
    }

    private checkOpen(): void {
        if (this.state !== "open") {
            throw new AuditOutputError("Audit stream is " + this.state);
        }
    }

    private write(id: string, name: string, value: unknown, status?: ToolStatus, truncated = false): void {
        this.checkOpen();
        try {
            const record = {
                auditVersion: 1,
                runId: this.runId,
                runAttempt: this.runAttempt,
                sequence: this.sequence,
                timestamp: new Date().toISOString(),
                type: status === undefined ? "tool.input" : "tool.output",
                ...toolCall(id, name),
                status,
                payload: boundedText(JSON.stringify(value), truncated),
            };
            const json = JSON.stringify(record);
            if (Buffer.byteLength(json) > maxRecordBytes) {
                throw new Error("Audit record exceeds 1 MiB");
            }
            this.writeLine(json + "\n");
            this.sequence++;
        } catch (cause) {
            this.state = "failed";
            throw new AuditOutputError("Runner audit output failed", { cause });
        }
    }
}
