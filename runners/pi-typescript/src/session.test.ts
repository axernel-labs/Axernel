import assert from "node:assert/strict";
import { createServer } from "node:http";
import { once } from "node:events";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test, type TestContext } from "node:test";
import { runAgentLoopContinue } from "@earendil-works/pi-agent-core";
import type { AssistantMessage, ToolResultMessage } from "@earendil-works/pi-ai";
import { convertToLlm } from "@earendil-works/pi-coding-agent";
import { redactor } from "./credentials.js";
import { savedMessage } from "./observer.js";
import { systemPrompt, userPrompt } from "./prompts.js";
import { compactHistory, sessionMessages } from "./context.js";
import { createModel } from "./model.js";
import { latestTaskList, openSession, prepareInput, taskListEntry } from "./session.js";
import type { RunnerRequest } from "./request.js";

function requestFor(t: TestContext): RunnerRequest {
    const dir = mkdtempSync(join(tmpdir(), "pi-test-"));
    t.after(() => rmSync(dir, { recursive: true, force: true }));
    return {
        protocolVersion: 2, runId: "run-1", runAttempt: 1,
        workingDirectory: dir, sessionDirectory: dir, secretEnvironmentVariables: [],
        configuration: { instructions: "Help", outputSchema: {}, mcpServers: {} },
        submission: { url: "http://localhost/mcp" },
        artifacts: { directory: dir, requirements: [] },
        input: { data: "hello" }, limits: { maxSteps: 3 },
        model: { baseUrl: "http://localhost", modelId: "example", contextWindowLimit: 8192,
            apiKeyEnvironmentVariable: "KEY" },
    };
}

test("shell command descriptions require shell access", t => {
    const request = requestFor(t);
    request.configuration.environmentTools = [
        { name: "git", description: "Inspect repositories" },
    ];
    const redact = redactor([]);

    request.configuration.builtinTools = ["read"];
    assert.ok(!systemPrompt(request, redact).includes("Inspect repositories"));

    request.configuration.builtinTools = ["shell"];
    assert.ok(systemPrompt(request, redact).includes("Inspect repositories"));
});

test("agent instructions remain the final system prompt section", t => {
    const request = requestFor(t);
    request.configuration.instructions = "Produce an architecture plan only.";
    request.configuration.environmentTools = [
        { name: "git", description: "Inspect repositories" },
    ];

    const prompt = systemPrompt(request, redactor([]));

    assert.ok(prompt.includes("# Completion protocol"));
    assert.ok(prompt.includes("# Output contract"));
    assert.ok(prompt.includes("Inspect repositories"));
    assert.ok(prompt.endsWith("# Agent assignment\nProduce an architecture plan only."));
});

test("a run without artifacts receives no workspace or file-writing instructions", t => {
    const request = requestFor(t);
    request.input = { data: "Build an incident management application." };
    const redact = redactor([]);

    const system = systemPrompt(request, redact);
    const user = userPrompt(request, redact);

    assert.ok(!system.includes(request.workingDirectory));
    assert.ok(!system.includes("update_tasks"));
    assert.ok(!user.includes(request.artifacts.directory));
    assert.ok(!user.includes("Write declared artifacts"));
    assert.ok(user.startsWith("<task_input>\n"));
    assert.ok(user.endsWith("\n</task_input>"));
    assert.ok(user.includes("Build an incident management application."));
});

test("artifact instructions follow the current run directory", t => {
    const request = requestFor(t);
    request.artifacts = {
        directory: "/workspace/artifacts/run-1",
        requirements: [
            { name: "report", fileName: "report.json", required: true },
        ],
    };
    const redact = redactor([]);
    const system = systemPrompt(request, redact);

    const first = userPrompt(request, redact);
    request.artifacts.directory = "/workspace/artifacts/run-2";
    const second = userPrompt(request, redact);

    assert.ok(first.includes("/workspace/artifacts/run-1"));
    assert.ok(second.includes("/workspace/artifacts/run-2"));
    assert.ok(!second.includes("/workspace/artifacts/run-1"));
    assert.ok(second.includes("report.json"));
    assert.equal(systemPrompt(request, redact), system);
});

test("optional artifacts retain their declared requirements", t => {
    const request = requestFor(t);
    request.artifacts.requirements = [
        { name: "notes", fileName: "notes.md", required: false },
    ];

    const prompt = userPrompt(request, redactor([]));

    assert.ok(prompt.includes(request.artifacts.directory));
    assert.ok(prompt.includes("notes.md"));
    assert.ok(prompt.includes('"required": false'));
});

test("recovers before and after acknowledgement with a single saved input", async t => {
    const request = requestFor(t);
    const initial = openSession(request);
    const sessionId = initial.getSessionId();
    const retry = openSession({ ...request, runAttempt: 2 });
    assert.equal(retry.getSessionId(), sessionId);
    prepareInput(retry, request, "hello");
    const beforeAck = openSession({ ...request, runAttempt: 3 });
    prepareInput(beforeAck, request, "hello");
    const resumed = { ...request, sessionId, runAttempt: 4, resumeInterrupted: true };
    const session = openSession(resumed);
    prepareInput(session, resumed, "hello");
    const bodies: string[] = [];
    const server = createServer(async (req, res) => {
        let body = "";
        for await (const chunk of req) body += chunk;
        bodies.push(body);
        res.writeHead(200, { "content-type": "text/event-stream" });
        const delta = { role: "assistant", content: "done" };
        const choices = [{ index: 0, delta, finish_reason: "stop" }];
        res.end("data: " + JSON.stringify({ id: "answer", choices }) + "\n\ndata: [DONE]\n\n");
    });
    server.listen(0, "127.0.0.1");
    t.after(() => { server.close(); });
    await once(server, "listening");
    const address = server.address();
    assert.ok(address && typeof address === "object");
    request.model.baseUrl = "http://127.0.0.1:" + address.port + "/v1";

    for (const maxOutputTokens of [undefined, 100]) {
        const reasoningEffort = maxOutputTokens ? "none" : undefined;
        const { model, streamFn } = createModel({ ...request.model, maxOutputTokens, reasoningEffort }, "test");
        const result = await runAgentLoopContinue(
            session.buildSessionContext(), { model, convertToLlm }, () => {}, undefined, streamFn,
        );
        const assistant = result.at(-1);
        assert.ok(assistant?.role === "assistant");
        assert.equal(assistant.stopReason, "stop", assistant.errorMessage);
        const body = JSON.parse(bodies.at(-1)!);
        assert.equal(body.model, "example");
        assert.equal(body.max_tokens, maxOutputTokens);
        assert.equal(body.max_completion_tokens, undefined);
        assert.equal(body.reasoning_effort, reasoningEffort);
        assert.equal(body.messages.length, 1);
        assert.equal(body.messages[0].content, "hello");
    }
    assert.equal(bodies.length, 2);
});

test("missing and corrupt sessions fail explicitly", t => {
    const req = requestFor(t);
    assert.throws(() => openSession({ ...req, sessionId: "missing" }), { code: "SESSION_NOT_FOUND" });
    const session = openSession(req);
    prepareInput(session, req, "hello");
    writeFileSync(session.getSessionFile()!, "broken");
    assert.throws(() => openSession(req), { code: "SESSION_CORRUPT" });
});

test("resumes a saved tool result without repeating an uncertain call", t => {
    const request = requestFor(t);
    const session = openSession(request);
    prepareInput(session, request, "hello");
    const resume = { ...request, sessionId: session.getSessionId(), resumeInterrupted: true };
    const cost = { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 };
    session.appendMessage({
        role: "assistant", timestamp: Date.now(), api: "openai-completions", provider: "axernel",
        model: "example", stopReason: "toolUse", usage: { ...cost, totalTokens: 0, cost: { ...cost, total: 0 } },
        content: [{ type: "toolCall", name: "write", id: "call-1", arguments: {} }],
    });
    session.appendMessage({
        role: "toolResult", toolCallId: "call-1", toolName: "write", timestamp: Date.now(),
        isError: false, content: [{ type: "text", text: "saved" }],
    });
    const restored = openSession(resume);
    prepareInput(restored, resume, "hello");
    const messages = restored.buildSessionContext().messages;
    assert.deepEqual(messages.map(message => message.role), ["user", "assistant", "toolResult"]);
    prepareInput(restored, { ...resume, runId: "run-2", resumeInterrupted: false }, "next");
    assert.equal(restored.buildSessionContext().messages.length, 4);
    assert.throws(() => prepareInput(openSession(resume), resume, "hello"), { code: "SESSION_CORRUPT" });
});

test("recovery matches each result to one tool call in the same turn", async t => {
    const cost = { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 };
    const call = { type: "toolCall" as const, name: "write", id: "call-1", arguments: {} };
    const write: AssistantMessage = {
        role: "assistant", timestamp: Date.now(), api: "openai-completions", provider: "axernel",
        model: "example", stopReason: "toolUse", usage: { ...cost, totalTokens: 0, cost: { ...cost, total: 0 } },
        content: [call],
    };
    const result: ToolResultMessage = {
        role: "toolResult", toolCallId: call.id, toolName: call.name, timestamp: Date.now(),
        isError: false, content: [{ type: "text", text: "saved" }],
    };
    const invalid: Record<string, (AssistantMessage | ToolResultMessage)[]> = {
        "duplicate call ID": [{ ...write, content: [call, call] }, result],
        "empty call ID": [{ ...write, content: [{ ...call, id: "" }] }, { ...result, toolCallId: "" }],
        "empty tool name": [{ ...write, content: [{ ...call, name: "" }] }, { ...result, toolName: "" }],
        "blank call ID": [{ ...write, content: [{ ...call, id: "  " }] }],
        "blank tool name": [{ ...write, content: [{ ...call, name: "  " }] }],
        "oversized call ID": [{ ...write, content: [{ ...call, id: "x".repeat(4097) }] }],
        "oversized tool name": [{ ...write, content: [{ ...call, name: "é".repeat(2049) }] }],
        "wrong tool": [write, { ...result, toolName: "read" }],
        "unknown call ID": [write, { ...result, toolCallId: "unknown" }, result],
        "duplicate result": [write, result, result],
        "result before call": [result, write, result],
        "result from a later turn": [write, write, result],
    };
    for (const [name, messages] of Object.entries(invalid)) {
        await t.test(name, t => {
            const request = requestFor(t);
            const session = openSession(request);
            prepareInput(session, request, "task");
            for (const message of messages) session.appendMessage(message);
            const resume = { ...request, sessionId: session.getSessionId(), resumeInterrupted: true };
            assert.throws(() => prepareInput(openSession(resume), resume, "task"), { code: "SESSION_CORRUPT" });
        });
    }

    await t.test("rejects malformed arguments before recording any interruption", t => {
        const request = requestFor(t);
        const session = openSession(request);
        prepareInput(session, request, "task");
        session.appendMessage({ ...write, content: [call, { ...call, id: "call-2" }] });

        const file = session.getSessionFile()!;
        const lines = readFileSync(file, "utf8").trimEnd().split("\n");
        const last = JSON.parse(lines.pop()!);
        for (const args of [undefined, null, [], "invalid"]) {
            last.message.content[1].arguments = args;
            const history = [...lines, JSON.stringify(last), ""].join("\n");
            writeFileSync(file, history);
            assert.throws(() => prepareInput(openSession(request), request, "task"), { code: "SESSION_CORRUPT" });
            assert.equal(readFileSync(file, "utf8"), history);
        }
    });

    await t.test("recovers two pending calls once before acknowledgement", t => {
        const request = requestFor(t);
        const session = openSession(request);
        prepareInput(session, request, "task");
        const second = { ...call, id: "call-2", name: "publish" };
        session.appendMessage({ ...write, content: [call, second] });

        for (const runAttempt of [2, 3]) {
            const retry = { ...request, runAttempt };
            prepareInput(openSession(retry), retry, "task");
            const messages = openSession(retry).buildSessionContext().messages;
            assert.equal(messages.length, 4);
            const results = messages.filter(message => message.role === "toolResult");
            assert.deepEqual(results.map(result => result.toolCallId), [call.id, second.id]);
            assert.deepEqual(results.map(result => result.toolName), [call.name, second.name]);
            assert.ok(results.every(result => result.isError));
        }
    });

    await t.test("recovers only the interrupted tool calls", t => {
        const request = requestFor(t);
        const session = openSession(request);
        prepareInput(session, request, "task");

        const second = { ...call, id: "call-2", name: "publish" };
        session.appendMessage({ ...write, content: [call, second] });
        session.appendMessage(result);

        const resume = {
            ...request,
            sessionId: session.getSessionId(),
            resumeInterrupted: true,
        };

        const restored = openSession(resume);
        prepareInput(restored, resume, "task");

        const messages = restored.buildSessionContext().messages;
        assert.equal(messages.length, 4);
        assert.deepEqual(messages[2], result);

        const interrupted = messages.at(-1);
        assert.ok(interrupted?.role === "toolResult");
        assert.equal(interrupted.toolCallId, second.id);
        assert.equal(interrupted.toolName, second.name);
        assert.equal(interrupted.isError, true);

        const retry = openSession(resume);
        prepareInput(retry, resume, "task");
        assert.deepEqual(retry.buildSessionContext().messages, messages);
    });

    await t.test("a later turn can reuse a completed call ID", t => {
        const request = requestFor(t);
        const session = openSession(request);
        prepareInput(session, request, "task");
        session.appendMessage(write);
        session.appendMessage({ ...result, isError: true });
        session.appendMessage(write);
        session.appendMessage(result);
        const resume = { ...request, sessionId: session.getSessionId(), resumeInterrupted: true };
        prepareInput(openSession(resume), resume, "task");
    });
});

test("keeps the conversation when summarization fails and the reply fits", async t => {
    const request = requestFor(t);
    const session = openSession(request);

    prepareInput(session, request,
        "Use PostgreSQL. Reject responses over 250 ms.\n" + "a".repeat(25000));
    prepareInput(session, { ...request, runId: "run-2" }, "Continue");

    const before = session.buildSessionContext().messages;
    let attempted = false;

    const compacted = await compactHistory(session, before, 8192, {
        maxOutputTokens: 1024,
        summarize: async () => {
            attempted = true;
            return undefined;
        },
    });

    assert.equal(attempted, true);
    assert.equal(compacted, undefined);
    assert.deepEqual(session.buildSessionContext().messages, before);
});

test("compaction restores recent messages and keeps earlier text searchable", async t => {
    const request = requestFor(t);
    const session = openSession(request);
    prepareInput(session, request, "old " + "a".repeat(5000));
    session.appendMessage({ role: "user", content: "new", timestamp: Date.now() });
    const before = session.buildSessionContext().messages;
    assert.equal(await compactHistory(session, before, 8000), undefined);
    const after = await compactHistory(session, before, 1000);
    assert.ok(after);
    assert.match(JSON.stringify(after), /new/);
    assert.doesNotMatch(JSON.stringify(after), /aaaaa/);
    const loaded = openSession({ ...request, sessionId: session.getSessionId() });
    assert.match(JSON.stringify(loaded.getEntries()), /old aaaa/);
    assert.equal(loaded.buildSessionContext().messages.at(-1)?.role, "user");
});

test("restores the latest task list across runs", t => {
    const request = requestFor(t);
    const session = openSession(request);
    prepareInput(session, request, "Build the application");

    assert.equal(latestTaskList(session), undefined);

    session.appendCustomEntry(taskListEntry, [
        { title: "Design API", status: "in_progress" },
    ]);

    const revised = [
        { title: "Design API", status: "completed" },
        { title: "Implement API", status: "in_progress" },
    ];
    session.appendCustomEntry(taskListEntry, revised);

    const next = { ...request, runId: "run-2", sessionId: session.getSessionId() };
    const restored = openSession(next);
    prepareInput(restored, next, "Continue");

    assert.deepEqual(latestTaskList(restored), revised);

    restored.appendCustomEntry(taskListEntry, []);
    assert.deepEqual(latestTaskList(restored), []);
});

test("repeated compaction restores the latest tasks across runs", async t => {
    const request = requestFor(t);
    const session = openSession(request);
    const cost = { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 };
    const reply: AssistantMessage = {
        role: "assistant", timestamp: Date.now(), api: "openai-completions", provider: "axernel",
        model: "example", stopReason: "stop", usage: { ...cost, totalTokens: 0, cost: { ...cost, total: 0 } },
        content: [{ type: "text", text: "Done" }],
    };
    prepareInput(session, request, "Prepare April");
    session.appendCustomEntry("axernel-tasks", [{ title: "Review April", status: "pending" }]);
    session.appendMessage(reply);
    const first = await compactHistory(session, [], 100000, {
        taskTracking: true,
        overflow: true, summarize: async () => "The source file was verified.",
    });
    assert.match(JSON.stringify(first), /Review April/);
    assert.doesNotMatch(JSON.stringify(session.buildSessionContext().messages), /Review April/);

    const next = { ...request, runId: "run-2", sessionId: session.getSessionId() };
    const restored = openSession(next);
    prepareInput(restored, next, "Prepare May");
    assert.match(JSON.stringify(sessionMessages(restored, true)), /Review April/);
    assert.doesNotMatch(JSON.stringify(sessionMessages(restored, false)), /Review April/);

    const skipped = await compactHistory(restored, [], 100000, {
        overflow: true, taskTracking: true,
    });
    assert.match(JSON.stringify(skipped), /Review April/);
    assert.match(JSON.stringify(skipped), /Prepare May/);

    restored.appendCustomEntry("axernel-tasks", [{ title: "Review May", status: "pending" }]);
    restored.appendMessage(reply);
    const failed = await compactHistory(restored, [], 100000, {
        overflow: true,
        taskTracking: true,
        summarize: async (_, prior) => {
            assert.equal(prior, "The source file was verified.");
            return undefined;
        },
    });
    const text = JSON.stringify(failed);
    assert.match(text, /source file was verified/);
    assert.doesNotMatch(text, /April/);
    for (const label of ["Older messages", "Current request", "Prepare May", "Saved task progress", "Review May"]) {
        assert.equal(text.split(label).length, 2, label);
    }
    assert.match(JSON.stringify(restored.getEntries()), /Review April/);
});

test("a disconnected history fails before a run can resume", t => {
    const request = requestFor(t);
    const session = openSession(request);
    prepareInput(session, request, "task");
    session.appendCustomEntry("axernel-call", request.runId);
    const file = session.getSessionFile()!;
    const lines = readFileSync(file, "utf8").trimEnd().split("\n");
    const last = JSON.parse(lines.pop()!);
    const runMarkerId = JSON.parse(lines[1]).id;
    for (const parentId of ["missing", last.id, null, runMarkerId]) {
        const entry = JSON.stringify({ ...last, parentId });
        writeFileSync(file, [...lines, entry, ""].join("\n"));
        assert.throws(() => openSession(request), { code: "SESSION_CORRUPT" });
    }
});

test("redaction keeps the pending tool call recognizable after a restart", t => {
    const request = requestFor(t);
    const session = openSession(request);
    const redact = redactor(["assistant", "sensitive\nvalue"]);
    request.input = { data: "sensitive\nvalue" };
    prepareInput(session, request, userPrompt(request, redact));
    const cost = { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 };
    session.appendMessage(savedMessage({
        role: "assistant", timestamp: Date.now(), api: "openai-completions", provider: "axernel",
        model: "example", stopReason: "toolUse", usage: { ...cost, totalTokens: 0, cost: { ...cost, total: 0 } },
        content: [{
            type: "toolCall", name: "write", id: "call-1", arguments: { body: "sensitive\nvalue" },
            thoughtSignature: JSON.stringify({ type: "reasoning.text", text: "sensitive\nvalue" }),
        }],
    }, redact));
    const resume = { ...request, sessionId: session.getSessionId(), resumeInterrupted: true };
    const restored = openSession(resume);
    assert.doesNotMatch(JSON.stringify(restored.getEntries()), /sensitive/);
    prepareInput(restored, resume, "task");

    const recovered = restored.buildSessionContext().messages.at(-1);
    assert.ok(recovered?.role === "toolResult");
    assert.equal(recovered.toolCallId, "call-1");
    assert.equal(recovered.toolName, "write");
    assert.equal(recovered.isError, true);
    assert.doesNotMatch(JSON.stringify(restored.getEntries()), /sensitive/);
});
