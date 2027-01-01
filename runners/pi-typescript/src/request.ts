import { resolve } from "node:path";
import {
    arr, bool, compile, int, lit, map, nul, num, obj, oneOf, opt, recursive, str, union, unknown,
    type Schema, type Static,
} from "@earendil-works/pi-schema";

export const requestFormats = {
    deadline(value: string): boolean {
        return Number.isFinite(Date.parse(value));
    },

    endpoint(value: string): boolean {
        if (!/^https?:\/\/[^/]/i.test(value)) {
            return false;
        }
        const url = URL.parse(value);
        if (!url || !url.hostname) {
            return false;
        }
        return !url.username && !url.password && !url.search && !url.hash;
    },

    nonBlank(value: string): boolean {
        return value.trim().length > 0 && Buffer.byteLength(value) <= 4096;
    },

    absolutePath(value: string): boolean {
        return value.startsWith("/") && !value.includes("\0") && Buffer.byteLength(value) <= 4096;
    },

    skillDirectory(value: string): boolean {
        if (!requestFormats.absolutePath(value)) {
            return false;
        }
        return value.split("/").every(part => part !== "." && part !== "..");
    },

    artifactFileName(value: string): boolean {
        if (!requestFormats.nonBlank(value) || value.includes("\0") || value.includes("\\")) {
            return false;
        }
        return value.split("/").every(part => part !== "" && part !== "." && part !== "..");
    },

    credentialReference(value: string): boolean {
        const reference = /^(Bearer )?\$\{(env:)?[A-Za-z_][A-Za-z0-9_]*\}$/;
        return requestFormats.nonBlank(value) && reference.test(value);
    },
};

const positiveInteger = int({ minimum: 1, maximum: Number.MAX_SAFE_INTEGER });
const environmentName = str({ pattern: "^[A-Za-z_][A-Za-z0-9_]*$" });

export const modelSchema = obj({
    baseUrl: str({ format: "endpoint" }),
    modelId: str({ format: "nonBlank" }),
    apiKeyEnvironmentVariable: environmentName,
    contextWindowLimit: positiveInteger,
    maxOutputTokens: opt(positiveInteger),
    reasoningEffort: opt(str({ format: "nonBlank" })),
});

export const limitsSchema = obj({
    maxSteps: positiveInteger,
    deadlineAt: opt(str({ format: "deadline" })),
});

const nonBlank = str({ format: "nonBlank" });

const httpMcpServer = obj({
    transport: lit("streamable-http"),
    url: str({ format: "endpoint" }),
    headers: {
        ...map(str({ format: "credentialReference" })),
        propertyNames: nonBlank,
    },
    continueOnError: bool(),
});

const environmentTool = obj({ name: nonBlank, description: nonBlank });

export const defaultBuiltinTools = [
    "read",
    "write",
    "edit",
    "update_tasks",
    "shell",
] as const;

const builtinTool = oneOf(defaultBuiltinTools);

export const configurationSchema = obj({
    instructions: str({ pattern: "\\S" }),
    outputSchema: map(unknown()),
    builtinTools: opt(arr(builtinTool, { uniqueItems: true })),
    mcpServers: {
        ...map(httpMcpServer),
        maxProperties: 64,
        propertyNames: { pattern: "^[A-Za-z0-9_-]{1,128}$", not: lit("submission") },
    },
    skills: opt(arr(str({ format: "skillDirectory" }), { maxItems: 64, uniqueItems: true })),
    environmentTools: opt(arr(environmentTool, { maxItems: 64 })),
});

const artifactRequirement = obj({
    name: nonBlank,
    fileName: str({ format: "artifactFileName" }),
    required: bool(),
    mediaType: opt(nonBlank),
});

const dynamicArtifactPolicy = obj({
    minFiles: int({ minimum: 0, maximum: Number.MAX_SAFE_INTEGER }),
    maxFiles: opt(positiveInteger),
});

export const artifactsSchema = obj({
    directory: str({ format: "absolutePath" }),
    requirements: arr(artifactRequirement),
    dynamic: opt(dynamicArtifactPolicy),
});

const attachment = obj({
    name: nonBlank,
    path: str({ format: "absolutePath" }),
    mediaType: nonBlank,
    sizeBytes: opt(int({ minimum: 0, maximum: Number.MAX_SAFE_INTEGER })),
    sha256: opt(str({ pattern: "^[a-f0-9]{64}$" })),
    description: opt(nonBlank),
});

const inputFiles = {
    sessionAttachments: opt(arr(attachment, { maxItems: 128 })),
    runAttachments: opt(arr(attachment, { maxItems: 128 })),
};

const answer = obj({ questionId: nonBlank, value: nonBlank });

const reply = obj({
    toRunId: nonBlank,
    answers: arr(answer, { minItems: 1, maxItems: 128 }),
});

const jsonValue = recursive<JsonValue>("urn:axernel:json-value", value =>
    union([str(), num(), bool(), nul(), arr(value), map(value)])
);

const forbidden: Schema<never> = { not: {} };

export const inputSchema = union([
    obj({ data: jsonValue, reply: opt(forbidden), ...inputFiles }),
    obj({ reply, data: opt(forbidden), ...inputFiles }),
]);

export const protocolVersion = 2;
export const sessionIdSchema = str({ pattern: "^[a-z0-9_-]{1,128}$" });

const requestFields = {
    protocolVersion: lit(protocolVersion),
    runId: nonBlank,
    runAttempt: positiveInteger,
    sessionId: opt(sessionIdSchema),
    resumeInterrupted: opt(bool()),
    sessionDirectory: str({ format: "absolutePath" }),
    workingDirectory: str({ format: "absolutePath" }),
    secretEnvironmentVariables: arr(environmentName, { maxItems: 128, uniqueItems: true }),
    configuration: configurationSchema,
    submission: obj({ url: str({ format: "endpoint" }) }),
    artifacts: artifactsSchema,
    input: inputSchema,
    model: modelSchema,
    limits: limitsSchema,
};

const requestSchema = obj(requestFields);
const validator = compile(requestSchema, { formats: requestFormats });
export type RunnerRequest = Static<typeof requestSchema>;

const isRunId = compile(nonBlank, { formats: requestFormats }).check;
const isRunAttempt = compile(positiveInteger).check;

export class InvalidRequest extends Error {
    readonly runId?: string;
    readonly runAttempt?: number;

    constructor(message: string, value?: unknown) {
        super(message);
        if (!value || typeof value !== "object") {
            return;
        }
        if ("runId" in value && isRunId(value.runId)) {
            this.runId = value.runId;
        }
        if ("runAttempt" in value && isRunAttempt(value.runAttempt)) {
            this.runAttempt = value.runAttempt;
        }
    }
}

export function validateRequest(value: unknown): RunnerRequest {
    const result = validator.validate(value);
    if (!result.ok) {
        const field = result.errors[0].path.split("/")[1];
        const message = Object.hasOwn(requestFields, field) ? "Invalid " + field : "Invalid runner request";
        throw new InvalidRequest(message, value);
    }

    const request = result.value;
    if (request.input.reply && !request.sessionId) {
        throw new InvalidRequest("A reply requires a session ID", request);
    }
    if (request.resumeInterrupted && !request.sessionId) {
        throw new InvalidRequest("Resuming a run requires a session ID", request);
    }

    const { skills = [], environmentTools = [], mcpServers } = request.configuration;
    const { requirements, dynamic } = request.artifacts;

    if (dynamic && requirements.length > 0) {
        throw new InvalidRequest("Choose either declared or dynamic artifacts.", request);
    }

    if (dynamic?.maxFiles !== undefined && dynamic.minFiles > dynamic.maxFiles) {
        throw new InvalidRequest("Minimum file count cannot exceed maximum file count.", request);
    }

    function requireUnique(values: string[], label: string) {
        if (new Set(values).size !== values.length) {
            throw new InvalidRequest(label + " must be unique", request);
        }
    }

    requireUnique(skills.map(path => resolve(path)), "Skill directories");
    requireUnique(environmentTools.map(tool => tool.name), "Tool names");
    requireUnique(requirements.map(item => item.name), "Artifact names");
    requireUnique(requirements.map(item => item.fileName), "Artifact filenames");

    for (const server of Object.values(mcpServers)) {
        for (const [name, header] of Object.entries(server.headers)) {
            const needsBearer = name.toLowerCase() === "authorization";
            if (needsBearer !== header.startsWith("Bearer ")) {
                throw new InvalidRequest("Invalid Bearer prefix in MCP headers", request);
            }
        }
    }
    return request;
}

interface JsonObject {
    [key: string]: JsonValue;
}

type JsonValue = string | number | boolean | null | JsonObject | JsonValue[];
