import type { AgentTool } from "@earendil-works/pi-agent-core";
import {
    createMcpToolName, McpClient, normalizeMcpInputSchema, StreamableHttpTransport, toLlmContent,
    type Tool,
} from "@earendil-works/pi-mcp";
import type { Credentials } from "./credentials.js";
import { RunFailure } from "./failure.js";
import { Submission, submissionName } from "./submission.js";

async function connect(url: string, headers: Record<string, string>) {
    const client = new McpClient({
        name: "axernel", version: "1", connectTimeoutMs: 15000, requestTimeoutMs: 120000,
    });
    try {
        await client.connect(new StreamableHttpTransport({ url, headers, openGetStream: false }));
        const tools = await client.listTools();
        return { client, tools };
    } catch (error) {
        await client.close().catch(() => {});
        throw error;
    }
}

function isObject(value: unknown): value is Record<string, unknown> {
    return value !== null && typeof value === "object" && !Array.isArray(value);
}

// Some providers use only top-level properties when generating arguments.
// Show the expected value type, leaving nested validation and $refs to Go.
export function submissionParameters(schema: Record<string, unknown>) {
    const parameters = normalizeMcpInputSchema(structuredClone(schema));
    if (!Array.isArray(parameters.oneOf)) return parameters;

    const properties: Record<string, unknown> = {};
    const kinds: string[] = [];
    for (const outcome of parameters.oneOf) {
        if (!isObject(outcome) || !isObject(outcome.properties)) continue;
        const { kind, value } = outcome.properties;
        if (isObject(kind) && Array.isArray(kind.enum)) kinds.push(...kind.enum);
        if (isObject(value)) {
            outcome.properties.value = {
                ...(value.type ? { type: value.type } : {}),
                description: "The actual JSON value matching the output schema. Do not serialize it as a string.",
            };
        }
        Object.assign(properties, outcome.properties);
    }
    if (kinds.length) properties.kind = { type: "string", enum: kinds };
    return { ...parameters, properties };
}

function remoteTool(client: McpClient, tool: Tool, name: string, submission?: Submission): AgentTool {
    return {
        name,
        label: name,
        description: tool.description ?? tool.name,
        parameters: submission ? submissionParameters(tool.inputSchema) : normalizeMcpInputSchema(tool.inputSchema),
        async execute(_, params, signal) {
            if (!isObject(params)) {
                throw new Error("Expected an object for tool arguments.");
            }
            const response = await client.callTool(tool.name, params, { signal }).catch(() => {
                submission?.unavailable();
                throw new Error("The MCP response was lost. The operation may have succeeded. " +
                    "Check the external state before repeating it.");
            });
            submission?.record(params.kind, response);
            const content = toLlmContent(response);
            if (response.isError) {
                const errors = content.filter(block => block.type === "text");
                throw new Error(errors.map(block => block.text).join("\n") || "MCP call failed.");
            }
            return { content, details: undefined };
        },
    };
}

// The gateway puts its registration's name, new on every run, before each tool.
const registrationPrefix = /^axernel_(?:mcp|oauth)_[0-9a-f]+[-_]/;

export function remoteToolName(server: string, tool: string, names: Set<string>) {
    const name = createMcpToolName(server, tool.replace(registrationPrefix, ""));
    return names.has(name) ? createMcpToolName(server, tool, candidate => names.has(candidate)) : name;
}

export async function connectTools(url: string, credentials: Credentials, submission: Submission) {
    const clients: McpClient[] = [];
    const tools: AgentTool[] = [];
    const close = async () => {
        await Promise.allSettled(clients.map(client => client.close()));
    };

    try {
        const supervisor = await connect(url, {});
        clients.push(supervisor.client);
        const [tool] = supervisor.tools;
        if (supervisor.tools.length !== 1 || tool.name !== "submit_response") {
            throw new Error("Missing submission tool");
        }
        tools.push(remoteTool(supervisor.client, tool, submissionName, submission));
    } catch {
        await close();
        throw new RunFailure("SUBMISSION_UNAVAILABLE", "Cannot connect to the supervisor submission tool.");
    }

    try {
        const names = new Set([submissionName]);
        for (const server of credentials.servers) {
            const connection = await connect(server.url, server.headers).catch(() => {
                if (server.continueOnError) return;
                throw new Error("Connection failed");
            });
            if (!connection) continue;
            clients.push(connection.client);
            for (const tool of connection.tools) {
                const name = remoteToolName(server.name, tool.name, names);
                if (names.has(name)) throw new Error("Duplicate tool name");
                names.add(name);
                tools.push(remoteTool(connection.client, tool, name));
            }
        }
        return { tools, close };
    } catch {
        await close();
        throw new RunFailure("INITIALIZATION_FAILED", "Cannot initialize external MCP tools.");
    }
}
