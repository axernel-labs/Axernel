import { arr, bool, compile, int, obj, opt, str } from "@earendil-works/pi-schema";
import type { CallToolResult } from "@earendil-works/pi-mcp";
import type { AcceptedStatus } from "./events.js";
import { RunFailure } from "./failure.js";

export const submissionName = "submission_submit_response";

const feedback = compile(obj({
    accepted: bool(),
    attempt: int({ minimum: 1 }),
    maxAttempts: int({ minimum: 1 }),
    attemptsRemaining: int({ minimum: 0 }),
    errors: opt(arr(str())),
    guidance: str(),
}, { open: true }));

export class Submission {
    status?: AcceptedStatus;
    failure?: RunFailure;
    rejected = false;

    get finished(): boolean {
        return this.status !== undefined || this.failure !== undefined;
    }

    unavailable(): void {
        this.failure = new RunFailure("SUBMISSION_UNAVAILABLE", "The supervisor could not confirm the submission.");
    }

    record(kind: unknown, result: CallToolResult): void {
        if (this.finished) throw new Error("Submission is closed");
        const block = result.content[0];
        if (block?.type !== "text" || result.content.length !== 1) {
            this.unavailable();
            return;
        }

        let value: unknown;
        try {
            value = JSON.parse(block.text);
        } catch {
            this.unavailable();
            return;
        }
        if (!feedback.check(value) || value.accepted === Boolean(result.isError) ||
            value.attempt + value.attemptsRemaining !== value.maxAttempts) {
            this.unavailable();
            return;
        }
        if (!value.accepted) {
            this.rejected = true;
            if (value.attemptsRemaining === 0) {
                this.failure = new RunFailure("SUBMISSION_REJECTED", "Submission attempts exhausted.");
            }
            return;
        }
        if (value.errors?.length) {
            this.unavailable();
            return;
        }
        switch (kind) {
            case "result":
                this.status = "completed";
                break;
            case "needs_input":
            case "unable_to_complete":
                this.status = kind;
                break;
            default:
                this.unavailable();
        }
    }
}
