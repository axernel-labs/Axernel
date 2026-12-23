import { writeFileSync } from "node:fs";
import { AuditOutputError, AuditWriter } from "./audit.js";
import { EventWriter, type Outcome } from "./events.js";
import { RunFailure } from "./failure.js";
import { readRequest } from "./read-request.js";
import { InvalidRequest, type RunnerRequest } from "./request.js";
import { execute } from "./runner.js";

async function main(): Promise<number> {
    const controller = new AbortController();
    process.stdout.on("error", error => controller.abort(error));
    process.once("SIGTERM", () => controller.abort());
    process.once("SIGINT", () => controller.abort());

    let request: RunnerRequest;
    try {
        request = await readRequest();
    } catch (error) {
        if (!(error instanceof InvalidRequest)) throw error;
        if (error.runId && error.runAttempt) {
            await new EventWriter(error.runId, error.runAttempt).finish({
                status: "failed", sessionId: null,
                error: { code: "INVALID_REQUEST", message: error.message },
            });
        } else {
            writeFileSync(2, "Invalid runner request.\n");
        }
        return 2;
    }

    const events = new EventWriter(request.runId, request.runAttempt);
    const audit = new AuditWriter(request.runId, request.runAttempt);
    let outcome: Outcome;
    try {
        outcome = await execute(request, events, audit, controller.signal);
    } catch (error) {
        const sessionId = events.sessionId ?? request.sessionId ?? null;
        if (controller.signal.aborted) {
            outcome = { status: "cancelled", sessionId, reason: "Execution cancelled." };
        } else {
            const failure = error instanceof RunFailure ? error :
                new RunFailure("INTERNAL_ERROR", "Runner execution failed.");
            outcome = { status: "failed", sessionId, error: { code: failure.code, message: failure.message } };
        }
    }
    try {
        audit.seal();
    } catch (error) {
        if (!(error instanceof AuditOutputError)) throw error;
        outcome = { status: "failed", sessionId: outcome.sessionId,
            error: { code: "OUTPUT_FAILED", message: "Runner audit output failed." } };
    }
    await events.finish(outcome);
    if (outcome.status === "cancelled") return 130;
    return outcome.status === "failed" ? 1 : 0;
}

main().then(code => { process.exitCode = code; }).catch(() => {
    writeFileSync(2, "Runner input or output failed.\n");
    process.exitCode = 1;
});
