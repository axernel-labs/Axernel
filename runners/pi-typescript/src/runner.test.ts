import assert from "node:assert/strict";
import { once } from "node:events";
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { createServer, type ServerResponse } from "node:http";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test, type TestContext } from "node:test";
import { AuditWriter } from "./audit.js";
import { EventWriter } from "./events.js";
import type { RunnerRequest } from "./request.js";
import { execute } from "./runner.js";
import { openSession, prepareInput } from "./session.js";
import { submissionName } from "./submission.js";

function call(index: number, name: string, args: object) {
    const fn = { name, arguments: JSON.stringify(args) };
    return { index, id: "call_" + index, type: "function", function: fn };
}

type ChatRequest = {
    messages: { role: string; content: string; reasoning_details?: unknown }[];
    tools?: { function: { name: string } }[];
    max_tokens?: number;
};

function answer(res: ServerResponse, calls: ReturnType<typeof call>[], tokens = 0) {
    const delta = { role: "assistant", tool_calls: calls };
    const choices = [{ index: 0, delta, finish_reason: "tool_calls" }];
    const usage = tokens ? { prompt_tokens: tokens - 50, completion_tokens: 50, total_tokens: tokens } : undefined;
    res.writeHead(200, { "content-type": "text/event-stream" });
    res.end("data: " + JSON.stringify({ id: "answer", choices, usage }) + "\n\ndata: [DONE]\n\n");
}

function answerSummary(res: ServerResponse, content: string) {
    const delta = { role: "assistant", content };
    const choices = [{ index: 0, delta, finish_reason: "stop" }];
    res.writeHead(200, { "content-type": "text/event-stream" });
    res.end("data: " + JSON.stringify({ id: "summary", choices }) + "\n\ndata: [DONE]\n\n");
}

async function setup(t: TestContext, respond: (input: ChatRequest, res: ServerResponse) => void) {
    const dir = mkdtempSync(join(tmpdir(), "pi-runner-"));
    const report = join(dir, "report.txt");
    let writtenBeforeSubmission = false;
    let submissions = 0;
    const server = createServer(async (req, res) => {
        if (req.method !== "POST") {
            res.writeHead(405).end();
            return;
        }
        let body = "";
        for await (const chunk of req) body += chunk;
        const input = JSON.parse(body);
        if (req.url === "/v1/chat/completions") {
            respond(input, res);
            return;
        }
        let result;
        switch (input.method) {
            case "initialize":
                result = {
                    protocolVersion: input.params.protocolVersion, capabilities: { tools: {} },
                    serverInfo: { name: "test", version: "1" },
                };
                break;
            case "tools/list":
                result = { tools: [{ name: "submit_response", inputSchema: { type: "object" } }] };
                break;
            case "tools/call":
                submissions++;
                writtenBeforeSubmission = existsSync(report) && readFileSync(report, "utf8") === "first";
                const text = JSON.stringify({
                    accepted: true, attempt: 1, maxAttempts: 20, attemptsRemaining: 19, guidance: "Stop.",
                });
                result = { content: [{ type: "text", text }] };
                break;
            default:
                res.writeHead(202).end();
                return;
        }
        res.writeHead(200, { "content-type": "application/json" });
        res.end(JSON.stringify({ jsonrpc: "2.0", id: input.id, result }));
    });
    server.listen(0, "127.0.0.1");
    process.env.AXERNEL_TEST_MODEL_KEY = "model-fixture";
    t.after(() => {
        delete process.env.AXERNEL_TEST_MODEL_KEY;
        server.close();
        rmSync(dir, { recursive: true, force: true });
    });
    await once(server, "listening");
    const address = server.address();
    assert.ok(address && typeof address !== "string");
    const url = "http://127.0.0.1:" + address.port;
    const events = new EventWriter("order", 1, () => {});
    const auditLines: string[] = [];
    const audit = new AuditWriter("order", 1, line => auditLines.push(line));
    const request: RunnerRequest = {
        protocolVersion: 2, runId: "order", runAttempt: 1,
        workingDirectory: dir, sessionDirectory: dir, secretEnvironmentVariables: [],
        configuration: { instructions: "Write a report.", outputSchema: {}, mcpServers: {} },
        submission: { url: url + "/mcp" },
        artifacts: { directory: dir, requirements: [] },
        input: { data: {} }, limits: { maxSteps: 1 },
        model: { baseUrl: url + "/v1", modelId: "test", contextWindowLimit: 8192,
            apiKeyEnvironmentVariable: "AXERNEL_TEST_MODEL_KEY" },
    };
    const run = (signal = new AbortController().signal) => execute(request, events, audit, signal);
    return {
        request, report, run, auditLines,
        writtenBeforeSubmission: () => writtenBeforeSubmission,
        submissions: () => submissions,
    };
}

async function advertisedTools(
    t: TestContext,
    builtinTools?: RunnerRequest["configuration"]["builtinTools"],
) {
    const requests: ChatRequest[] = [];
    const fixture = await setup(t, (body, res) => {
        requests.push(body);
        answer(res, [call(0, submissionName, { kind: "result", value: {} })]);
    });

    if (builtinTools !== undefined) {
        fixture.request.configuration.builtinTools = builtinTools;
    }

    const result = await fixture.run();
    assert.equal(result.status, "completed");

    return requests[0].tools?.map(tool => tool.function.name);
}

test("omitting built-in tools preserves all existing tools", async t => {
    assert.deepEqual(await advertisedTools(t), [
        "read", "write", "edit", "update_tasks",
        "shell", "shell_job", submissionName,
    ]);
});

test("an empty list disables all built-in tools", async t => {
    assert.deepEqual(await advertisedTools(t, []), [
        submissionName,
    ]);
});

test("a reviewer can be limited to reading files", async t => {
    assert.deepEqual(await advertisedTools(t, ["read"]), [
        "read", submissionName,
    ]);
});

test("shell access includes job control", async t => {
    assert.deepEqual(await advertisedTools(t, ["shell"]), [
        "shell", "shell_job", submissionName,
    ]);
});

test("a read-only agent cannot execute a write call", async t => {
    const requests: ChatRequest[] = [];
    const fixture = await setup(t, (body, res) => {
        requests.push(body);

        if (requests.length === 1) {
            answer(res, [call(0, "write", {
                path: "report.txt",
                content: "unauthorized",
            })]);
            return;
        }

        answer(res, [call(1, submissionName, { kind: "result", value: {} })]);
    });

    fixture.request.configuration.builtinTools = ["read"];
    fixture.request.limits.maxSteps = 2;

    const result = await fixture.run();

    assert.equal(result.status, "completed");
    assert.equal(existsSync(fixture.report), false);
    assert.equal(requests.length, 2);
    assert.match(JSON.stringify(requests[1].messages), /not found/i);
});

for (const scenario of ["plain credential", "escaped credential", "safe metadata"]) {
    test("reasoning replay during execution and after restore: " + scenario, async t => {
        const secret = scenario === "escaped credential" ? 'fixture-"quoted"\nvalue' : "model-fixture";
        const safe = scenario === "safe metadata";
        const thinking = scenario === "plain credential" ? "private " + secret : "public";
        const details = [{ type: "reasoning.text", text: safe ? "public detail" : secret }];
        const requests: ChatRequest[] = [];
        const fixture = await setup(t, (body, res) => {
            requests.push(body);
            if (requests.length > 1) {
                answer(res, [call(requests.length, submissionName, { kind: "result", value: {} })]);
                return;
            }
            const delta = {
                role: "assistant", reasoning: thinking, content: safe ? "checking" : secret,
                reasoning_details: details, tool_calls: [call(0, "shell", { command: safe ? "echo checked" : "echo '" + secret + "'" })],
            };
            const choices = [{ index: 0, delta, finish_reason: "tool_calls" }];
            res.writeHead(200, { "content-type": "text/event-stream" });
            res.end("data: " + JSON.stringify({ id: "reasoning", choices }) + "\n\ndata: [DONE]\n\n");
        });
        if (scenario === "escaped credential") {
            process.env.AXERNEL_TOOL_SECRET_EXAMPLE = secret;
            fixture.request.secretEnvironmentVariables = ["EXAMPLE"];
            t.after(() => { delete process.env.AXERNEL_TOOL_SECRET_EXAMPLE; });
        }
        fixture.request.limits.maxSteps = 2;
        const first = await fixture.run();
        const next = { ...fixture.request, runId: "followup", sessionId: first.sessionId };
        const restored = openSession(next);
        const saved = restored.buildSessionContext().messages.find(m => m.role === "assistant");
        const block = saved?.content.find(b => b.type === "thinking");
        assert.ok(block);
        assert.equal(block.thinking, scenario === "plain credential" ? "private [REDACTED]" : "public");
        assert.equal(block.thinkingSignature, safe ? JSON.stringify(details) : undefined);
        const transcript = readFileSync(restored.getSessionFile()!, "utf8");
        if (!safe) assert.doesNotMatch(transcript, /model-fixture|quoted/);

        await execute(next, new EventWriter("followup", 1, () => {}),
            new AuditWriter("followup", 1, () => {}), new AbortController().signal);
        assert.equal(requests.length, 3);
        for (const request of requests.slice(1)) {
            const assistant = request.messages.find(m => m.role === "assistant");
            assert.ok(assistant);
            assert.deepEqual(assistant.reasoning_details, safe ? details : undefined);
            if (!safe) assert.doesNotMatch(JSON.stringify(assistant), /model-fixture|quoted/);
        }
    });
}

for (const reason of ["length", "stop"]) {
    test("completion without submission: " + reason, async t => {
        const fixture = await setup(t, (_, res) => {
            const delta = { role: "assistant", content: "Partial answer" };
            const choices = [{ index: 0, delta, finish_reason: reason }];
            res.writeHead(200, { "content-type": "text/event-stream" });
            res.end("data: " + JSON.stringify({ choices }) + "\n\ndata: [DONE]\n\n");
        });
        if (reason === "length") {
            await assert.rejects(fixture.run(), {
                code: "MODEL_FAILED",
                message: "The model reached the output token limit.",
            });
        } else {
            await assert.rejects(fixture.run(), { code: "SUBMISSION_MISSING" });
        }
    });
}

test("two transient provider errors can recover within one model step", async t => {
    const requests: ChatRequest[] = [];
    const fixture = await setup(t, (body, res) => {
        requests.push(body);
        if (requests.length <= 2) {
            const status = requests.length === 1 ? 429 : 503;
            res.writeHead(status, { "retry-after-ms": "1" }).end();
            return;
        }
        answer(res, [call(0, submissionName, { kind: "result", value: {} })]);
    });

    const outcome = await fixture.run();
    assert.equal(outcome.status, "completed");
    assert.equal(requests.length, 3);
    assert.deepEqual(requests[1], requests[0]);
    assert.deepEqual(requests[2], requests[0]);
    assert.equal(fixture.submissions(), 1);
});

test("stops after two provider retries", async t => {
    let attempts = 0;
    const fixture = await setup(t, (_, res) => {
        attempts++;
        res.writeHead(503, { "retry-after-ms": "1" }).end();
    });

    await assert.rejects(fixture.run(), { code: "MODEL_FAILED" });
    assert.equal(attempts, 3);
    assert.equal(fixture.submissions(), 0);
});

test("restarting after the final model request does not grant another call", async t => {
    let calls = 0;
    const fixture = await setup(t, (_, res) => {
        calls++;
        answer(res, [call(0, submissionName, { kind: "result", value: {} })]);
    });
    const { request } = fixture;
    const session = openSession(request);
    prepareInput(session, request, "Write a report.");
    session.appendCustomEntry("axernel-call", request.runId);
    request.runAttempt = 2;
    request.sessionId = session.getSessionId();
    request.resumeInterrupted = true;
    await assert.rejects(fixture.run(), { code: "STEP_LIMIT_REACHED" });
    assert.equal(calls, 0);
});

test("the last model call can write and submit, but cannot write again after acceptance", async t => {
    let requests = 0;
    const fixture = await setup(t, (_, res) => {
        requests++;
        answer(res, [
            call(0, "write", { path: fixture.report, content: "first" }),
            call(1, submissionName, { kind: "result", value: {} }),
            call(2, "write", { path: late, content: "second" }),
        ]);
    });
    const late = join(fixture.request.workingDirectory, "late.txt");
    const outcome = await fixture.run();
    assert.equal(outcome.status, "completed");
    assert.equal(requests, 1);
    assert.ok(fixture.writtenBeforeSubmission());
    assert.equal(existsSync(late), false);
});

test("audit preserves Pi's file truncation flag when both reads fit the preview limit", async t => {
    const fixture = await setup(t, (_, res) => {
        answer(res, [
            call(0, "read", { path: "report.txt" }),
            call(1, "read", { path: "report.txt", offset: 2001 }),
            call(2, submissionName, { kind: "result", value: {} }),
        ]);
    });
    fixture.request.model.contextWindowLimit = 100000;
    writeFileSync(fixture.report, "x\n".repeat(2499) + "last line");
    await fixture.run();

    const reads = fixture.auditLines.map(line => JSON.parse(line))
        .filter(record => record.type === "tool.output" && record.toolName === "read");
    assert.equal(reads.length, 2);
    assert.match(reads[0].payload.text, /offset=2001/);
    assert.equal(reads[0].payload.truncated, true);
    assert.match(reads[1].payload.text, /last line/);
    assert.equal(reads[1].payload.truncated, false);
});

test("early submission leaves a background job available to finish the report", async t => {
    const requests: ChatRequest[] = [];
    let jobId: string | undefined;
    const fixture = await setup(t, (body, res) => {
        requests.push(body);
        if (requests.length === 1) {
            const command = "until test -f proceed; do sleep 0.1; done; printf first > report.txt; echo finished";
            answer(res, [
                call(0, "shell", { command, background: true }),
                call(1, submissionName, { kind: "result", value: {} }),
            ]);
        } else if (requests.length === 2) {
            jobId = JSON.stringify(body.messages).match(/Running\. Use shell_job with id ([a-f0-9-]+)/)?.[1];
            answer(res, [
                call(2, "shell", { command: "touch proceed" }),
                call(3, "shell_job", { id: jobId, wait: 5 }),
            ]);
        } else {
            answer(res, [call(4, submissionName, { kind: "result", value: {} })]);
        }
    });
    fixture.request.limits.maxSteps = 3;
    const outcome = await fixture.run();
    assert.equal(outcome.status, "completed");
    assert.equal(requests.length, 3);
    const feedback = JSON.stringify(requests[1].messages.at(-1));
    assert.match(feedback, /Collect or stop/);
    assert.ok(jobId && feedback.includes(jobId));
    assert.match(JSON.stringify(requests[2].messages.at(-1)), /exit 0.*finished/);
    assert.equal(fixture.submissions(), 1);
    assert.ok(fixture.writtenBeforeSubmission());
});

test("cancelling after a blocked submission stops the outstanding job", async t => {
    const controller = new AbortController();
    const fixture = await setup(t, (body, res) => {
        if (body.messages.some(message => message.role === "tool")) {
            controller.abort();
            res.end();
            return;
        }
        answer(res, [
            call(0, "shell", { command: "echo $$ > job.pid; exec sleep 60", background: true }),
            call(1, submissionName, { kind: "result", value: {} }),
        ]);
    });
    fixture.request.limits.maxSteps = 2;
    await assert.rejects(fixture.run(controller.signal), { name: "AbortError" });
    assert.equal(fixture.submissions(), 0);
    const pid = Number(readFileSync(join(fixture.request.workingDirectory, "job.pid"), "utf8"));
    assert.throws(() => process.kill(pid, 0), { code: "ESRCH" });
});

test("provider usage and the new tool result trigger compaction before the next request", async t => {
    const requests: ChatRequest[] = [];
    const fixture = await setup(t, (body, res) => {
        requests.push(body);
        if (requests.length === 1) {
            answer(res, [call(0, "shell", { command: "printf '%01024d' 1" })], 6000);
        } else if (!body.tools?.length) {
            answerSummary(res, "Checked the report.");
        } else {
            answer(res, [call(1, submissionName, { kind: "result", value: {} })]);
        }
    });
    fixture.request.limits.maxSteps = 3;
    await fixture.run();
    assert.equal(requests.length, 3);
    assert.ok(!requests[1].tools?.length);
    assert.match(JSON.stringify(requests[2].messages), /Checked the report/);
    assert.match(JSON.stringify(requests[2].messages), /response: 0/);
});

test("a failed summary does not consume the submission step on retries", async t => {
    let summaries = 0;
    let actions = 0;

    const fixture = await setup(t, (body, res) => {
        if (!body.tools?.length) {
            summaries++;
            answerSummary(res, "");
            return;
        }

        actions++;
        if (actions <= 3) {
            answer(res, [call(actions, "write", {
                path: "step-" + actions,
                content: "done",
            })], 6500);
            return;
        }

        answer(res, [call(actions, submissionName, { kind: "result", value: {} })]);
    });

    fixture.request.model.maxOutputTokens = 1024;
    fixture.request.limits.maxSteps = 5;

    const result = await fixture.run();

    assert.equal(result.status, "completed");
    assert.equal(summaries, 1);
});

test("overflow after compaction does not spend calls removing only a call marker", async t => {
    const requests: ChatRequest[] = [];
    const fixture = await setup(t, (body, res) => {
        requests.push(body);
        if (requests.length === 1) {
            answer(res, [call(1, "shell", { command: "echo ready" })]);
        } else if (requests.length === 2) {
            // The latest tool call fills the space reserved for recent messages.
            answer(res, [call(2, "write", { path: "report.txt", content: "x".repeat(12000) })], 6500);
        } else if (!body.tools?.length) {
            answerSummary(res, "Ready to write.");
        } else {
            res.writeHead(400, { "content-type": "application/json" });
            res.end(JSON.stringify({ error: { message: "This model's maximum context length is 8192 tokens" } }));
        }
    });
    fixture.request.limits.maxSteps = 6;
    await assert.rejects(fixture.run(), { code: "MODEL_FAILED", message: /cannot be compacted/ });
    const calls = requests.map(body => body.tools?.length ? "agent" : "summary");
    assert.deepEqual(calls, ["agent", "agent", "summary", "agent"]);
});

for (const capacity of [8192, 16384, 32768]) {
    test("recovers once from a strict " + capacity + " token limit without replaying tools", async t => {
        const requests: ChatRequest[] = [];
        let overflows = 0;
        const fixture = await setup(t, (body, res) => {
            requests.push(body);
            const results = body.messages.filter(m => m.role === "tool");
            const inputTokens = 1400 + results.length * (capacity / 2);
            if (inputTokens + (body.max_tokens ?? 0) > capacity) {
                overflows++;
                res.writeHead(400, { "content-type": "application/json" });
                res.end(JSON.stringify({ error: { message: "This model's maximum context length is " + capacity + " tokens" } }));
            } else if (requests.length <= 2) {
                const step = requests.length;
                const command = "echo " + step + " >> report.txt; echo result-" + step;
                answer(res, [call(step, "shell", { command })], inputTokens + 50);
            } else {
                answer(res, [call(3, submissionName, { kind: "result", value: {} })]);
            }
        });
        fixture.request.model.contextWindowLimit = capacity;
        fixture.request.model.maxOutputTokens = 256;
        fixture.request.limits.maxSteps = 4;
        const outcome = await fixture.run();
        assert.equal(outcome.status, "completed");
        assert.equal(overflows, 1);
        assert.equal(requests.length, 4);
        const retry = JSON.stringify(requests[3].messages);
        assert.match(retry, /response: 0/);
        assert.match(retry, /result-2/);
        assert.doesNotMatch(retry, /result-1/);
        assert.equal(readFileSync(fixture.report, "utf8"), "1\n2\n");
    });
}

for (const scenario of ["second overflow", "unrelated error", "no calls left", "nothing to compact"]) {
    test("stops on " + scenario, async t => {
        const overflow = "This model's maximum context length is 8192 tokens";
        const message = scenario === "unrelated error" ? "Invalid API key" : overflow;
        let calls = 0;
        const fixture = await setup(t, (_, res) => {
            calls++;
            if (calls === 1 && scenario !== "nothing to compact") {
                answer(res, [call(0, "shell", { command: "echo saved >> report.txt" })]);
                return;
            }
            res.writeHead(400, { "content-type": "application/json" });
            res.end(JSON.stringify({ error: { message } }));
        });
        fixture.request.limits.maxSteps = scenario === "no calls left" ? 2 : 5;
        await assert.rejects(fixture.run(), {
            code: "MODEL_FAILED",
            message: scenario === "unrelated error" ? /Model request failed/ : /context window/,
        });
        if (scenario === "nothing to compact") {
            assert.equal(calls, 1);
        } else {
            assert.equal(calls, scenario === "second overflow" ? 4 : 2);
            assert.equal(readFileSync(fixture.report, "utf8"), "saved\n");
        }
    });
}

test("an explicit output limit leaves room for the input and tools", async t => {
    let limit: number | undefined;
    const fixture = await setup(t, (body, res) => {
        limit = body.max_tokens;
        answer(res, [call(0, submissionName, { kind: "result", value: {} })]);
    });
    fixture.request.model.maxOutputTokens = 8192;
    await fixture.run();
    assert.ok(limit && limit > 0 && limit < fixture.request.model.contextWindowLimit);
});

test("two large results share the preview space after compaction", async t => {
    const requests: ChatRequest[] = [];
    const fixture = await setup(t, (body, res) => {
        requests.push(body);
        if (requests.length === 1) {
            const command = "printf 'start\\n'; printf '%018000d' 1; printf '\\nend'";
            answer(res, [call(0, "shell", { command }), call(1, "shell", { command })], 9400);
        } else {
            answer(res, [call(2, submissionName, { kind: "result", value: {} })]);
        }
    });
    fixture.request.model.contextWindowLimit = 12288;
    fixture.request.limits.maxSteps = 2;
    await fixture.run();
    assert.equal(requests.length, 2);
    const messages = requests[1].messages;
    assert.match(JSON.stringify(messages), /Older messages are available/);
    const results = messages.filter(message => message.role === "tool");
    assert.equal(results.length, 2);
    assert.ok(Buffer.byteLength(JSON.stringify(results)) < 12288);
    for (const result of results) {
        const preview = JSON.stringify(result.content);
        assert.match(preview, /start/);
        assert.match(preview, /end/);
        const path = preview.match(/Full output: (\S+\.txt)/)?.[1];
        assert.ok(path);
        assert.match(readFileSync(path, "utf8"), /start\n0{17999}1\nend/);
    }
});
