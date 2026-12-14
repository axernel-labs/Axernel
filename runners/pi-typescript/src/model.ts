import type { Model } from "@earendil-works/pi-ai";
import { stream } from "@earendil-works/pi-ai/api/openai-completions";
import { generateSummary } from "@earendil-works/pi-coding-agent";
import type { AgentMessage, StreamFn } from "@earendil-works/pi-agent-core";
import type { RunnerRequest } from "./request.js";

export function createModel(settings: RunnerRequest["model"], key: string) {
    const model: Model<"openai-completions"> = {
        provider: "axernel",
        api: "openai-completions",
        id: settings.modelId,
        name: settings.modelId,
        baseUrl: settings.baseUrl,
        reasoning: false,
        input: ["text"],
        contextWindow: settings.contextWindowLimit,
        maxTokens: settings.maxOutputTokens ?? settings.contextWindowLimit,
        cost: { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 },
        compat: {
            supportsStore: false,
            supportsDeveloperRole: false,
            maxTokensField: "max_tokens",
        },
    };
    const streamFn: StreamFn = (_, context, options) => stream(model, context, {
        ...options,
        apiKey: key,
        maxTokens: options?.maxTokens ?? settings.maxOutputTokens,
        maxRetries: 0,
        onPayload(payload) {
            if (settings.reasoningEffort && payload && typeof payload === "object") {
                return { ...payload, reasoning_effort: settings.reasoningEffort };
            }
            return payload;
        },
    });

    function summarize(messages: AgentMessage[], previous: string | undefined, signal: AbortSignal) {
        // Leave room for the task, recent results and the next model response.
        const limit = Math.min(2048, model.maxTokens, Math.max(1, Math.floor(model.contextWindow / 8)));
        const summaryStream: StreamFn = (model, context, options) =>
            streamFn(model, context, { ...options, maxTokens: limit });
        return generateSummary(
            messages, model, undefined, key, undefined, signal,
            "Rewrite the entire summary in at most 250 words. Keep verified findings, decisions, " +
            "changes already made and remaining work. Omit raw logs, code listings and superseded details.",
            previous, undefined, summaryStream,
        );
    }
    return { model, streamFn, summarize };
}
