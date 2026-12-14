import assert from "node:assert/strict";
import { test } from "node:test";
import { EventWriter } from "./events.js";

test("writes one JSON line per startup event", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 1, line => lines.push(line));

    events.sessionReady("session-1", "fresh");
    events.executionStarted();

    assert.equal(lines.length, 2);
    const [ready, started] = lines.map(line => {
        const record = JSON.parse(line);
        assert.equal(line, JSON.stringify(record) + "\n");
        assert.equal(new Date(record.timestamp).toISOString(), record.timestamp);
        return record;
    });

    assert.deepEqual(ready, {
        protocolVersion: 2,
        runId: "run-1",
        runAttempt: 1,
        sequence: 1,
        timestamp: ready.timestamp,
        type: "session.ready",
        sessionId: "session-1",
        mode: "fresh",
    });
    assert.deepEqual(started, {
        protocolVersion: 2,
        runId: "run-1",
        runAttempt: 1,
        sequence: 2,
        timestamp: started.timestamp,
        type: "execution.started",
    });
});

test("a resumed attempt starts its own sequence", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 2, line => lines.push(line));

    events.sessionReady("session-1", "resumed");

    const ready = JSON.parse(lines[0]);
    assert.equal(ready.runAttempt, 2);
    assert.equal(ready.sequence, 1);
    assert.equal(ready.mode, "resumed");
});

test("rejects an invalid session ID before writing", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 1, line => lines.push(line));

    assert.throws(() => events.sessionReady("../bad", "fresh"), /Invalid session ID/);
    assert.equal(lines.length, 0);
});

test("stops writing after an output failure", () => {
    const events = new EventWriter("run-1", 1, () => {
        throw new Error("Broken pipe");
    });

    assert.throws(() => events.sessionReady("session-1", "fresh"), /Broken pipe/);
    assert.throws(() => events.executionStarted(), /stream has failed/);
});

test("messages and tool calls share the startup sequence", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 2, line => lines.push(line));

    events.sessionReady("session-1", "resumed");
    events.executionStarted();
    events.assistantMessage("First line\nSecond line");
    events.toolStarted("call-1", "read");
    events.toolCompleted("call-1", "read", "succeeded");
    events.assistantReasoning("Provider text", true);
    events.toolStarted("call-2", "read");
    events.toolCompleted("call-2", "read", "failed");

    const progress = lines.slice(2).map((line, index) => {
        const record = JSON.parse(line);
        assert.equal(line, JSON.stringify(record) + "\n");
        const { protocolVersion, runId, runAttempt, sequence, timestamp, ...event } = record;
        assert.equal(protocolVersion, 2);
        assert.equal(runId, "run-1");
        assert.equal(runAttempt, 2);
        assert.equal(sequence, index + 3);
        assert.ok(Date.parse(timestamp));
        return event;
    });
    assert.deepEqual(progress, [
        { type: "assistant.message", text: "First line\nSecond line", truncated: false },
        { type: "tool.started", toolCallId: "call-1", toolName: "read" },
        { type: "tool.completed", toolCallId: "call-1", toolName: "read", status: "succeeded" },
        { type: "assistant.reasoning", text: "Provider text", truncated: true },
        { type: "tool.started", toolCallId: "call-2", toolName: "read" },
        { type: "tool.completed", toolCallId: "call-2", toolName: "read", status: "failed" },
    ]);
});

test("limits assistant text to 64 KiB without splitting a UTF-8 character", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 1, line => lines.push(line));
    const prefix = "a".repeat(65535);

    events.assistantReasoning(prefix + "b");
    events.assistantMessage(prefix + "é");

    assert.equal(JSON.parse(lines[0]).text, prefix + "b");
    assert.equal(JSON.parse(lines[0]).truncated, false);
    assert.equal(JSON.parse(lines[1]).text, prefix);
    assert.equal(JSON.parse(lines[1]).truncated, true);
});

test("invalid tool calls do not consume a sequence number", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 1, line => lines.push(line));

    assert.throws(() => events.toolStarted("", "read"), /Invalid tool/);
    assert.throws(() => events.toolCompleted("call-1", " ", "failed"), /Invalid tool/);
    assert.throws(() => events.toolStarted("call-1", "é".repeat(2049)), /Invalid tool/);
    events.toolStarted("call-1", "read");
    assert.equal(lines.length, 1);
    assert.equal(JSON.parse(lines[0]).sequence, 1);
});

test("finishing an attempt closes the event stream", () => {
    for (const status of ["completed", "needs_input", "unable_to_complete"] as const) {
        const lines: string[] = [];
        const events = new EventWriter("run-1", 1, line => lines.push(line));
        events.sessionReady("session-1", "fresh");
        events.executionStarted();
        const outcome = { status, sessionId: "session-1" };
        events.finish(outcome);

        const record = JSON.parse(lines[2]);
        assert.equal(record.type, "execution.finished");
        assert.equal(record.status, status);
        assert.equal(record.sessionId, "session-1");
        assert.equal(record.sequence, 3);
        assert.throws(() => events.finish(outcome), /finished/);
        assert.throws(() => events.toolStarted("call-1", "read"), /finished/);
        assert.equal(lines.length, 3);
    }
});

test("reports a failure before session creation", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 1, line => lines.push(line));
    const error = { code: "INVALID_REQUEST" as const, message: "Invalid limits" };
    events.finish({ status: "failed", sessionId: null, error });

    const record = JSON.parse(lines[0]);
    assert.equal(record.status, "failed");
    assert.equal(record.sessionId, null);
    assert.deepEqual(record.error, error);
});

test("reports cancellation with a reason", () => {
    const lines: string[] = [];
    const events = new EventWriter("run-1", 1, line => lines.push(line));
    events.finish({ status: "cancelled", sessionId: "session-1", reason: "Cancelled" });
    assert.equal(JSON.parse(lines[0]).reason, "Cancelled");
    assert.equal(JSON.parse(lines[0]).status, "cancelled");
});
