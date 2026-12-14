import assert from "node:assert/strict";
import { test } from "node:test";
import { AuditOutputError, AuditWriter } from "./audit.js";

test("writes audit records with an independent sequence", () => {
    const lines: string[] = [];
    const audit = new AuditWriter("run-1", 2, line => lines.push(line));
    audit.toolInput("call-1", "read", { path: "a.txt" });
    audit.toolOutput("call-1", "read", "succeeded", [{ text: "a\nb" }]);
    audit.seal();

    assert.equal(lines.length, 2);
    const [input, output] = lines.map((line, index) => {
        const record = JSON.parse(line);
        assert.equal(line, JSON.stringify(record) + "\n");
        assert.equal(record.auditVersion, 1);
        assert.equal(record.runId, "run-1");
        assert.equal(record.runAttempt, 2);
        assert.equal(record.sequence, index + 1);
        assert.equal(record.toolName, "read");
        assert.equal(record.toolCallId, "call-1");
        return record;
    });
    assert.equal(input.type, "tool.input");
    assert.ok(!("status" in input));
    assert.deepEqual(JSON.parse(input.payload.text), { path: "a.txt" });
    assert.equal(output.type, "tool.output");
    assert.equal(output.status, "succeeded");
    assert.deepEqual(JSON.parse(output.payload.text), [{ text: "a\nb" }]);
    assert.throws(() => audit.toolInput("call-2", "read", {}), AuditOutputError);
});

test("bounds large audit payloads", () => {
    const lines: string[] = [];
    const audit = new AuditWriter("run-1", 1, line => lines.push(line));
    audit.toolOutput("call", "read", "failed", "é".repeat(40000));
    const record = JSON.parse(lines[0]);
    assert.equal(record.status, "failed");
    assert.equal(record.payload.truncated, true);
    assert.ok(Buffer.byteLength(record.payload.text) <= 65536);
    assert.ok(!record.payload.text.includes("�"));
});

test("a failed audit write prevents successful sealing", () => {
    const audit = new AuditWriter("run-1", 1, () => { throw new Error("pipe closed"); });
    assert.throws(() => audit.toolInput("call", "write", {}), AuditOutputError);
    assert.throws(() => audit.seal(), /failed/);
});

test("retains the truncation marker when the preview fits the audit record", () => {
    const lines: string[] = [];
    const writer = new AuditWriter("run", 1, line => lines.push(line));
    writer.toolOutput("one", "catalog", "succeeded", [{ text: "preview" }], true);
    assert.equal(JSON.parse(lines[0]).payload.truncated, true);
});
