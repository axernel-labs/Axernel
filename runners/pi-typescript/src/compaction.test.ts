import assert from "node:assert/strict";
import { once } from "node:events";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { AuditWriter } from "./audit.js";
import { EventWriter } from "./events.js";
import type { RunnerRequest } from "./request.js";
import { execute } from "./runner.js";
import { openSession } from "./session.js";
import { submissionName } from "./submission.js";

type ChatRequest = {
    max_tokens?: number;
    tools: { function: { name: string } }[];
    messages: { role: string; content: string; tool_call_id?: string; tool_calls?: { id: string }[] }[];
};

function checkHistory(body: ChatRequest, task: string, remaining: number) {
    const names = body.tools.map(tool => tool.function.name);
    assert.equal(new Set(names).size, names.length);
    for (const name of ["read", "shell", "write", "mcp__catalog__lookup", submissionName]) {
        assert.ok(names.includes(name), "Missing tool " + name);
    }
    assert.equal(body.messages.filter(m => m.role === "system").length, 1);
    assert.ok(JSON.stringify(body.messages).includes(task));
    const reminders = body.messages.filter(m => m.content?.includes("Model calls left"));
    assert.equal(reminders.length, 1);
    assert.ok(reminders[0].content.includes("response: " + remaining + "."));
    const pending = new Set<string>();
    for (const message of body.messages) {
        if (message.role === "tool") {
            assert.ok(pending.delete(message.tool_call_id!), "Orphaned tool result");
        } else {
            assert.equal(pending.size, 0, "Missing tool result");
        }
        for (const call of message.tool_calls ?? []) pending.add(call.id);
    }
    assert.equal(pending.size, 0);
}

test("repeated compaction preserves tools, paired results, budget and submission across restarts", async t => {
    const dir = mkdtempSync(join(tmpdir(), "pi-compaction-"));
    const captured: ChatRequest[] = [];
    let turn = 0;
    let calls = 0;
    let submissions = 0;
    let summaryCalls = 0;
    const steps = 40;
    const server = createServer(async (req, res) => {
        if (req.method !== "POST") return void res.writeHead(405).end();
        let body = "";
        for await (const chunk of req) body += chunk;
        const input = JSON.parse(body);
        if (req.url === "/v1/chat/completions") {
            captured.push(input);
            turn++;
            if (!input.tools?.length) {
                summaryCalls++;
                // Pi must discard an incomplete summary and retain the last good one.
                const incomplete = summaryCalls === 3;
                const content = incomplete ? "Incomplete summary" : "Progress through lookup " + calls;
                const delta = { role: "assistant", content };
                const choices = [{ index: 0, delta, finish_reason: incomplete ? "length" : "stop" }];
                res.writeHead(200, { "content-type": "text/event-stream" });
                res.end("data: " + JSON.stringify({ id: "summary", choices }) + "\n\ndata: [DONE]\n\n");
                return;
            }
            const submit = turn >= steps - 2;
            const name = submit ? submissionName : "mcp__catalog__lookup";
            const args = submit ? { kind: "result", value: { count: calls } } : {};
            const tool_calls = Array.from({ length: submit ? 1 : 2 }, (_, index) => ({
                index, id: "call_" + captured.length + "_" + index, type: "function",
                function: { name, arguments: JSON.stringify(args) },
            }));
            const delta = { role: "assistant", tool_calls };
            const choices = [{ index: 0, delta, finish_reason: "tool_calls" }];
            res.writeHead(200, { "content-type": "text/event-stream" });
            res.end("data: " + JSON.stringify({ id: "answer", choices }) + "\n\ndata: [DONE]\n\n");
            return;
        }
        let result;
        if (input.method === "initialize") {
            result = { protocolVersion: input.params.protocolVersion, capabilities: { tools: {} },
                serverInfo: { name: "fixture", version: "1" } };
        } else if (input.method === "tools/list") {
            const name = req.url === "/catalog" ? "lookup" : "submit_response";
            result = { tools: [{ name, inputSchema: { type: "object" } }] };
        } else if (input.method === "tools/call" && req.url === "/catalog") {
            calls++;
            result = { content: [{ type: "text", text: "Result " + calls + " " + "a".repeat(4900) }] };
        } else if (input.method === "tools/call") {
            submissions++;
            const accepted = submissions % 2 === 0;
            const attempt = accepted ? 2 : 1;
            const text = JSON.stringify({ accepted, attempt, maxAttempts: 4,
                attemptsRemaining: 4 - attempt, guidance: accepted ? "Stop" : "Repair the report." });
            result = { isError: !accepted, content: [{ type: "text", text }] };
        } else return void res.writeHead(202).end();
        res.writeHead(200, { "content-type": "application/json" });
        res.end(JSON.stringify({ jsonrpc: "2.0", id: input.id, result }));
    });
    process.env.AXERNEL_COMPACTION_TEST_KEY = "test-fixture-key";
    t.after(() => {
        server.close();
        delete process.env.AXERNEL_COMPACTION_TEST_KEY;
        rmSync(dir, { recursive: true, force: true });
    });
    server.listen(0, "127.0.0.1");
    await once(server, "listening");
    const address = server.address();
    assert.ok(address && typeof address !== "string");
    const url = "http://127.0.0.1:" + address.port;
    const catalog = { transport: "streamable-http" as const, url: url + "/catalog", headers: {}, continueOnError: false };
    let sessionId: string | undefined;
    let previous = 0;
    for (const capacity of [8192, 16384, 32768]) {
        turn = 0;
        const task = "Review dataset " + capacity;
        const request: RunnerRequest = {
            protocolVersion: 2, runId: "run-" + capacity, runAttempt: 1, sessionId,
            workingDirectory: dir, sessionDirectory: dir, secretEnvironmentVariables: [],
            configuration: { instructions: "Check the report.", outputSchema: {}, mcpServers: { catalog } },
            submission: { url: url + "/mcp" }, artifacts: { directory: dir, requirements: [] },
            input: { data: task }, limits: { maxSteps: steps },
            model: { baseUrl: url + "/v1", modelId: "test", contextWindowLimit: capacity,
                apiKeyEnvironmentVariable: "AXERNEL_COMPACTION_TEST_KEY" },
        };
        // Interrupt a turn after both results have been recorded. Restart the same
        // run with a new attempt, the remaining budget and no duplicate input.
        if (capacity === 16384) {
            const audit = new AuditWriter(request.runId, 1, () => {});
            const controller = new AbortController();
            const stop = new EventWriter(request.runId, 1, line => {
                if (turn >= 12 && calls % 2 === 0 && JSON.parse(line).type === "tool.completed") {
                    controller.abort();
                }
            });
            await assert.rejects(execute(request, stop, audit, controller.signal), { name: "AbortError" });
            assert.ok(turn === 12 || turn === 13);
            request.runAttempt = 2;
            request.resumeInterrupted = true;
        }
        const events = new EventWriter(request.runId, request.runAttempt, () => {});
        const audit = new AuditWriter(request.runId, request.runAttempt, () => {});
        const result = await execute(request, events, audit, new AbortController().signal);
        assert.equal(result.status, "completed");
        if (sessionId) assert.equal(result.sessionId, sessionId);
        sessionId = result.sessionId;
        assert.ok(turn >= steps - 1 && turn <= steps);
        const history = captured.slice(-turn);
        let summaries = 0;
        for (const [i, body] of history.entries()) {
            if (body.tools?.length) {
                checkHistory(body, task, steps - i - 1);
                if (summaries) assert.match(JSON.stringify(body.messages), /Progress through lookup/);
            } else {
                assert.equal(body.max_tokens, Math.min(2048, capacity / 8));
                assert.match(JSON.stringify(body.messages), /<conversation>/);
                if (summaries) assert.match(JSON.stringify(body.messages), /Progress through lookup/);
                summaries++;
            }
        }
        assert.match(JSON.stringify(history.at(-1)), /Repair the report/);
        const session = openSession({ ...request, sessionId });
        const count = session.getBranch().filter(entry => entry.type === "compaction").length;
        t.diagnostic(capacity + " tokens, " + (count - previous) + " compactions");
        assert.ok(summaries >= 2);
        assert.ok(count - previous >= summaries);
        t.diagnostic(turn + " requests, " + summaries + " summaries");
        previous = count;
        const saved = readFileSync(session.getSessionFile()!, "utf8");
        assert.ok(saved.includes("Result 1 "));
        assert.doesNotMatch(saved, /Incomplete summary/);
        const counted = session.getBranch().filter(entry =>
            entry.type === "custom" && entry.customType === "axernel-call" && entry.data === request.runId
        );
        assert.equal(counted.length, turn);
        const inputs = session.getBranch().filter(entry =>
            entry.type === "message" && entry.message.role === "user" && String(entry.message.content).includes(task)
        );
        assert.equal(inputs.length, 1);
        assert.ok(!saved.includes("Model calls left"));
    }
    assert.equal(calls, 2 * (captured.filter(body => body.tools?.length).length - submissions));
    assert.equal(submissions, 6);
});
