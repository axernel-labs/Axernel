import assert from "node:assert/strict";
import { Readable } from "node:stream";
import { test } from "node:test";
import { credentials } from "./credentials.js";
import { readRequest } from "./read-request.js";
import { compile } from "@earendil-works/pi-schema";
import {
    InvalidRequest, validateRequest,
    artifactsSchema, configurationSchema, inputSchema, limitsSchema, modelSchema, requestFormats,
} from "./request.js";

const limits = compile(limitsSchema, { formats: requestFormats });
const model = compile(modelSchema, { formats: requestFormats });

const settings = {
    baseUrl: "https://model.example/v1",
    modelId: "example-model",
    apiKeyEnvironmentVariable: "AXERNEL_MODEL_API_KEY",
    contextWindowLimit: 200000,
};

test("requires a positive integer step limit", () => {
    assert.ok(limits.check({ maxSteps: 100 }));
    assert.ok(limits.check({ maxSteps: 100, deadlineAt: "2026-12-14T12:00:00Z" }));
    assert.ok(!limits.check({ maxSteps: 100, deadlineAt: "invalid" }));
    for (const maxSteps of [0, -1, 1.5, "100", Number.MAX_SAFE_INTEGER + 1]) {
        assert.ok(!limits.check({ maxSteps }));
    }
    assert.ok(!limits.check({}));
    assert.ok(!limits.check({ maxSteps: 100, totalTokens: 1000 }));
});

test("accepts model settings with or without an output limit", () => {
    assert.ok(model.check(settings));
    assert.ok(model.check({ ...settings, maxOutputTokens: 1000 }));
});

test("rejects invalid model settings", () => {
    assert.ok(!model.check({ ...settings, modelId: "  " }));
    assert.ok(!model.check({ ...settings, modelId: "é".repeat(2049) }));
    assert.ok(!model.check({ ...settings, apiKeyEnvironmentVariable: "bad-key" }));
    assert.ok(!model.check({ ...settings, contextWindowLimit: 0 }));
    assert.ok(!model.check({ ...settings, maxOutputTokens: null }));
});

test("rejects invalid model endpoints", () => {
    const invalidUrls = [
        "file:///tmp/model",
        "https://",
        "https://user@host",
        "https://host?a=b",
        "https://host#part",
    ];
    for (const baseUrl of invalidUrls) {
        assert.ok(!model.check({ ...settings, baseUrl }));
    }
});

const configuration = compile(configurationSchema, { formats: requestFormats });
const artifacts = compile(artifactsSchema, { formats: requestFormats });

const agent = {
    instructions: "Review the pull request.",
    outputSchema: { type: "object" },
    mcpServers: {},
};

test("accepts the Bifrost credential reference and reserves submission", () => {
    const bifrost = {
        transport: "streamable-http",
        url: "http://bifrost:8080/mcp",
        headers: { "x-bf-vk": "${AXERNEL_MCP_GATEWAY_KEY}" },
        continueOnError: false,
    };
    assert.ok(configuration.check({ ...agent, mcpServers: { bifrost } }));
    assert.ok(!configuration.check({ ...agent, mcpServers: { submission: bifrost } }));

    const literal = { "x-bf-vk": "plain-text" };
    const blankName = { " ": "${KEY}" };
    for (const headers of [literal, blankName]) {
        const invalid = { ...bifrost, headers };
        assert.ok(!configuration.check({ ...agent, mcpServers: { bifrost: invalid } }));
    }
});

test("validates the configured built-in tools", () => {
    assert.ok(configuration.check(agent));
    assert.ok(configuration.check({ ...agent, builtinTools: [] }));
    assert.ok(configuration.check({ ...agent, builtinTools: ["read"] }));
    assert.ok(configuration.check({
        ...agent,
        builtinTools: ["read", "write", "edit", "shell", "update_tasks"],
    }));

    for (const builtinTools of [
        ["read", "read"],
        ["unknown"],
        ["shell_job"],
        ["submission_submit_response"],
        null,
    ]) {
        assert.ok(!configuration.check({ ...agent, builtinTools }));
    }
});

test("checks instructions, skill directories and tool descriptions", () => {
    const skills = ["/workspace/.axernel/skills/review"];
    const environmentTools = [{ name: "pdfinfo", description: "Inspect a PDF" }];
    assert.ok(configuration.check({ ...agent, skills, environmentTools }));
    assert.ok(!configuration.check({ ...agent, instructions: " " }));
    assert.ok(!configuration.check({ ...agent, environmentTools: [{ name: "pdfinfo" }] }));
    for (const invalid of [["review"], ["/a/../review"], ["/a", "/a"]]) {
        assert.ok(!configuration.check({ ...agent, skills: invalid }));
    }
});

test("requires an absolute artifact directory and relative file names", () => {
    const directory = "/workspace/artifacts/run-1";
    const review = { name: "review", fileName: "reports/review.pdf", required: true };
    assert.ok(artifacts.check({ directory, requirements: [review] }));
    assert.ok(!artifacts.check({ directory: "reports", requirements: [] }));
    for (const fileName of ["/review.pdf", "../review.pdf", "a//b", "a\\b"]) {
        assert.ok(!artifacts.check({ directory, requirements: [{ ...review, fileName }] }));
    }
});

const input = compile(inputSchema, { formats: requestFormats });
const answer = { questionId: "context", value: "See attached file" };
const reply = { toRunId: "earlier-run", answers: [answer] };
const file = { name: "context", path: "/workspace/context.txt", mediaType: "text/plain" };

test("requires exactly one of data and reply", () => {
    for (const data of [null, false, 0, "task", [1, 2], { items: [{ id: 1 }] }]) {
        assert.ok(input.check({ data }));
    }
    assert.ok(input.check({ reply }));
    assert.ok(!input.check({}));
    assert.ok(!input.check({ data: null, reply }));
    assert.ok(!input.check({ data: {}, reply: null }));
    assert.ok(!input.check({ data: {}, attachments: [file] }));
});

test("requires a previous run and between 1 and 128 valid answers", () => {
    assert.ok(!input.check({ reply: { ...reply, toRunId: " " } }));
    assert.ok(input.check({ reply: { ...reply, answers: Array(128).fill(answer) } }));
    for (const answers of [[], Array(129).fill(answer), [{ ...answer, value: "" }], [{}]]) {
        assert.ok(!input.check({ reply: { ...reply, answers } }));
    }
});

test("accepts session and run attachments on tasks and replies", () => {
    const emptyFile = {
        ...file,
        sizeBytes: 0,
        sha256: "a".repeat(64),
        description: "Task context",
    };
    const files = { sessionAttachments: [file], runAttachments: [emptyFile] };
    assert.ok(input.check({ data: {}, ...files }));
    assert.ok(input.check({ reply, ...files }));
});

test("checks attachment metadata and limits each list to 128 files", () => {
    const invalidFiles = [
        { ...file, path: "relative.txt" },
        { ...file, sizeBytes: -1 },
        { ...file, sha256: "a".repeat(63) },
        { ...file, sha256: "A".repeat(64) },
        { ...file, description: null },
    ];
    for (const invalid of invalidFiles) {
        assert.ok(!input.check({ data: {}, runAttachments: [invalid] }));
    }
    const files = Array(128).fill(file);
    assert.ok(input.check({ reply, sessionAttachments: files, runAttachments: files }));
    assert.ok(!input.check({ reply, sessionAttachments: [...files, file] }));
    assert.ok(!input.check({ data: {}, runAttachments: [...files, file] }));
});

const request = {
    protocolVersion: 2, runId: "run-1", runAttempt: 2,
    workingDirectory: "/workspace", sessionDirectory: "/axernel/sessions",
    secretEnvironmentVariables: [], configuration: agent,
    submission: { url: "http://127.0.0.1:8081/internal/v1/runs/run-1/attempts/2/mcp" },
    artifacts: { directory: "/workspace/artifacts/run-1", requirements: [] },
    input: { data: null }, model: settings, limits: { maxSteps: 100 },
};

test("reads a complete request and keeps run details on validation failures", async () => {
    const stream = Readable.from([Buffer.from(JSON.stringify(request) + "\n")]);
    assert.deepEqual(await readRequest(stream), request);
    assert.throws(() => validateRequest({ ...request, protocolVersion: 3 }), {
        message: "Invalid protocolVersion", runId: "run-1", runAttempt: 2,
    });
});

test("replies and interrupted runs require a session", () => {
    for (const fields of [{ input: { reply } }, { resumeInterrupted: true }]) {
        const value = { ...request, ...fields };
        assert.throws(() => validateRequest(value), InvalidRequest);
        assert.deepEqual(validateRequest({ ...value, sessionId: "session-1" }).input, value.input);
    }
});

test("accepts dynamic artifact constraints", () => {
    const dynamic = {
        minFiles: 1,
        maxFiles: 5,
    };
    const artifacts = { ...request.artifacts, dynamic };

    assert.deepEqual(validateRequest({ ...request, artifacts }).artifacts.dynamic, dynamic);
});

test("rejects conflicting artifact modes", () => {
    const artifacts = {
        ...request.artifacts,
        requirements: [{ name: "report", fileName: "report.pdf", required: true }],
        dynamic: { minFiles: 0 },
    };

    assert.throws(() => validateRequest({ ...request, artifacts }), InvalidRequest);
});

test("rejects duplicate skills, tools and artifact destinations", () => {
    const tool = { name: "pdfinfo", description: "Inspect a PDF" };
    for (const fields of [{ skills: ["/a", "/a/"] }, { environmentTools: [tool, tool] }]) {
        const configuration = { ...agent, ...fields };
        assert.throws(() => validateRequest({ ...request, configuration }), InvalidRequest);
    }
    const report = { name: "report", fileName: "report.pdf", required: true };
    for (const change of [{ name: "copy" }, { fileName: "copy.pdf" }]) {
        const artifacts = { ...request.artifacts, requirements: [report, { ...report, ...change }] };
        assert.throws(() => validateRequest({ ...request, artifacts }), InvalidRequest);
    }
});

test("only tool secrets reach the shell", () => {
    const server = {
        url: "http://example.test", transport: "streamable-http", continueOnError: false,
        headers: { Authorization: "Bearer ${env:MCP}" },
    };
    const source = validateRequest({
        ...request,
        model: { ...settings, apiKeyEnvironmentVariable: "MODEL" },
        secretEnvironmentVariables: ["TOOL", "NODE_OPTIONS"],
        configuration: { ...agent, mcpServers: { test: server } },
    });
    const env = { MODEL: "model-key", MCP: "gateway-key", TOOL: "tool-key", AXERNEL_TOOL_SECRET_NODE_OPTIONS: "tool-only", EXTRA: "ambient" };
    const keys = credentials(source, env);
    assert.deepEqual(keys.toolEnv, { HOME: source.workingDirectory, TOOL: "tool-key", NODE_OPTIONS: "tool-only" });
    assert.equal(keys.servers[0].headers.Authorization, "Bearer gateway-key");
    assert.equal(keys.redact.text("model-key gateway-key tool-key"), "[REDACTED] [REDACTED] [REDACTED]");
    assert.throws(() => credentials(source, { ...env, MCP: "" }), /Missing credential/);
});
