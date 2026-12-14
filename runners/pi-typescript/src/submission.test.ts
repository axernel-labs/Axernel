import { test } from "node:test";
import assert from "node:assert/strict";
import { Submission } from "./submission.js";

function feedback(accepted: boolean, attempt: number) {
    const text = JSON.stringify({
        accepted, attempt, maxAttempts: 20, attemptsRemaining: 20 - attempt,
        errors: accepted ? [] : ["Missing file"], guidance: "Submit",
    });
    return { content: [{ type: "text" as const, text }], isError: !accepted };
}

test("accepts all three outcomes after a repair", () => {
    for (const kind of ["result", "needs_input", "unable_to_complete"]) {
        const submission = new Submission();
        submission.record("result", feedback(false, 1));
        assert.equal(submission.finished, false);
        submission.record(kind, feedback(true, 2));
        assert.equal(submission.status, kind === "result" ? "completed" : kind);
        assert.throws(() => submission.record("result", feedback(true, 3)));
    }
});

test("stops on exhaustion or untrusted feedback", () => {
    const rejected = new Submission();
    rejected.record("result", feedback(false, 20));
    assert.equal(rejected.failure?.code, "SUBMISSION_REJECTED");
    for (const invalid of [{ content: [] }, { ...feedback(true, 1), isError: true }, feedback(true, 21)]) {
        const submission = new Submission();
        submission.record("result", invalid);
        assert.equal(submission.failure?.code, "SUBMISSION_UNAVAILABLE");
        assert.equal(submission.status, undefined);
    }
});

test("the supervisor determines the submission allowance", () => {
    const submission = new Submission();
    const response = feedback(true, 4);
    response.content[0].text = JSON.stringify({
        accepted: true, attempt: 4, attemptsRemaining: 26, maxAttempts: 30, guidance: "Stop.",
    });
    submission.record("result", response);
    assert.equal(submission.status, "completed");
});
