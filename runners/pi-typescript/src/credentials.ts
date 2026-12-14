import type { AssistantMessage, JsonObject, JsonValue } from "@earendil-works/pi-ai";
import type { RunnerRequest } from "./request.js";
import { RunFailure } from "./failure.js";

export function credentials(request: RunnerRequest, env: NodeJS.ProcessEnv = process.env) {
    function required(name: string): string {
        const value = env[name];
        if (!value) throw new RunFailure("INITIALIZATION_FAILED", "Missing credential: " + name);
        return value;
    }

    const modelKey = required(request.model.apiKeyEnvironmentVariable);
    const secrets = new Set([modelKey]);
    const toolEnv: NodeJS.ProcessEnv = {};
    for (const name of ["PATH", "LANG", "LC_ALL", "TZ", "TMPDIR", "TERM", "HOME"]) {
        if (env[name]) toolEnv[name] = env[name];
    }
    toolEnv.HOME = request.workingDirectory;
    for (const name of request.secretEnvironmentVariables) {
        const alias = "AXERNEL_TOOL_SECRET_" + name;
        const value = required(env[alias] === undefined ? name : alias);
        secrets.add(value);
        toolEnv[name] = value;
    }

    const servers = [];
    for (const [name, server] of Object.entries(request.configuration.mcpServers)) {
        const headers: Record<string, string> = {};
        for (const [header, reference] of Object.entries(server.headers)) {
            headers[header] = reference.replace(/\$\{(?:env:)?(\w+)\}/, (_, variable) => {
                const secret = required(variable);
                secrets.add(secret);
                return secret;
            });
        }
        servers.push({ name, ...server, headers });
    }
    const redact = redactor([...secrets]);
    return { modelKey, toolEnv, servers, redact };
}

export type Credentials = ReturnType<typeof credentials>;

export function redactor(values: string[]) {
    const patterns = values.filter(Boolean).flatMap(value => [value, JSON.stringify(value).slice(1, -1)]);
    const secrets = [...new Set(patterns)].sort((a, b) => b.length - a.length);

    // Pi can store JSON-encoded reasoning in a signature. Drop unsafe signatures
    // whole because editing a signature can invalidate it.
    function signature(value?: string): string | undefined {
        if (value && secrets.some(secret => value.includes(secret))) return undefined;
        return value;
    }

    function text(value: string): string {
        for (const secret of secrets) value = value.replaceAll(secret, "[REDACTED]");
        return value;
    }

    function reasoning(block: AssistantMessage["content"][number]) {
        if (block.type === "thinking") {
            return {
                ...block,
                thinking: text(block.thinking),
                thinkingSignature: signature(block.thinkingSignature),
            };
        }
        if (block.type === "toolCall" && block.thoughtSignature) {
            return { ...block, thoughtSignature: signature(block.thoughtSignature) };
        }
        return block;
    }

    function stream() {
        const pending = secrets.map(() => "");
        return (value: string, finished: boolean) => {
            for (const [i, secret] of secrets.entries()) {
                value = (pending[i] + value).replaceAll(secret, "[REDACTED]");
                pending[i] = "";
                if (finished) continue;

                const start = Math.max(0, value.length - secret.length + 1);
                for (let j = start; j < value.length; j++) {
                    if (!secret.startsWith(value.slice(j))) continue;
                    pending[i] = value.slice(j);
                    value = value.slice(0, j);
                    break;
                }
            }
            return value;
        };
    }
    function fields(value: object): JsonObject {
        return Object.fromEntries(Object.entries(value).map(([key, item]) => [text(key), clean(item)]));
    }

    function clean(value: unknown): JsonValue {
        if (typeof value === "string") return text(value);
        if (Array.isArray(value)) return value.map(clean);
        if (value !== null && typeof value === "object") return fields(value);
        return typeof value === "boolean" || typeof value === "number" ? value : null;
    }
    return { text, stream, clean, fields, reasoning };
}
