import { join } from "node:path";
import { isDeepStrictEqual } from "node:util";
import { createInitialSystemMessage, isContextOverflow, toToolDeclaration, type AssistantMessage } from "@earendil-works/pi-ai";
import { runAgentLoopContinue, type AgentLoopConfig, type AgentMessage, type StreamFn } from "@earendil-works/pi-agent-core";
import { convertToLlm, estimateTokens } from "@earendil-works/pi-coding-agent";
import { AuditWriter } from "./audit.js";
import { modelMessages, prepareModelRequest, sessionMessages } from "./context.js";
import { credentials } from "./credentials.js";
import { EventWriter, type AcceptedStatus } from "./events.js";
import { RunFailure } from "./failure.js";
import { connectTools } from "./mcp.js";
import { createModel } from "./model.js";
import { observe, savedMessage } from "./observer.js";
import { systemPrompt, userPrompt } from "./prompts.js";
import { defaultBuiltinTools, type RunnerRequest } from "./request.js";
import { openSession, prepareInput, restoreCallBudget } from "./session.js";
import { Shell } from "./shell.js";
import { Submission, submissionName } from "./submission.js";
import { builtinTools, toolResult } from "./tools.js";

export async function execute(
    request: RunnerRequest, events: EventWriter, audit: AuditWriter, signal: AbortSignal,
): Promise<{ status: AcceptedStatus; sessionId: string }> {
    const keys = credentials(request);
    const { model, streamFn, summarize } = createModel(request.model, keys.modelKey);
    const prompt = keys.redact.text(systemPrompt(request, keys.redact));
    const session = openSession(request);
    const sessionId = session.getSessionId();
    const directory = join(request.sessionDirectory, sessionId, "context");
    const submission = new Submission();
    const remote = await connectTools(request.submission.url, keys, submission);
    const shell = new Shell(request.workingDirectory, keys.toolEnv, keys.redact, directory);
    const stop = () => { void shell.close(); };
    signal.addEventListener("abort", stop, { once: true });
    try {
        const enabled = request.configuration.builtinTools ?? defaultBuiltinTools;
        const taskTracking = enabled.includes("update_tasks");

        const tools = [
            ...builtinTools(request, session, keys, shell),
            ...remote.tools,
        ];
        const resumed = request.sessionId !== undefined || session.getEntries().length > 0;
        prepareInput(session, request, userPrompt(request, keys.redact));
        await events.sessionReady(sessionId, resumed ? "resumed" : "fresh");
        await events.executionStarted();
        const onAgentEvent = observe(session, events, audit, keys);
        const budget = restoreCallBudget(session, request, signal);
        let lastSummaryFailed = false;

        async function summarizeHistory(messages: AgentMessage[], previous?: string) {
            budget.recordCall();
            let summary: string | undefined;

            try {
                summary = keys.redact.text(await summarize(messages, previous, signal));
            } catch {
                signal.throwIfAborted();
            }

            lastSummaryFailed = !summary;
            return summary;
        }

        const system = createInitialSystemMessage(prompt, tools.map(toToolDeclaration));
        if (!system) throw new RunFailure("INITIALIZATION_FAILED", "Missing system prompt.");
        const previewBytes = Math.max(0, model.contextWindow - estimateTokens(system));
        let lastResponse: AssistantMessage | undefined;
        let retryingAfterOverflow = false;
        let maxTokens = request.model.maxOutputTokens;
        const stream: StreamFn = (model, context, options) => streamFn(model, context, { ...options, maxTokens });
        const config: AgentLoopConfig = {
            model,
            toolExecution: "sequential",
            sessionId,
            convertToLlm(history) {
                // Pi keeps the original messages in memory between tool calls.
                const messages = convertToLlm(history).map(message =>
                    message.role === "assistant" || message.role === "toolResult"
                        ? savedMessage(message, keys.redact) : message);
                return modelMessages(messages, budget.remaining, request.limits.deadlineAt);
            },
            async prepareRequest({ context }) {
                signal.throwIfAborted();
                if (budget.remaining <= 0) {
                    throw new RunFailure("STEP_LIMIT_REACHED", "The model call limit was reached.");
                }
                const prepared = await prepareModelRequest(session, context.messages, {
                    model: request.model, system, lastResponse, retryingAfterOverflow,
                    taskTracking,
                    lastSummaryFailed,
                    summarize: budget.remaining > 1 ? summarizeHistory : undefined,
                });
                maxTokens = prepared.maxTokens;
                budget.recordCall();
                if (prepared.updatedMessages) return { context: { ...context, messages: prepared.updatedMessages } };
            },
            async beforeToolCall({ toolCall, args }) {
                if (submission.finished) return { block: true, reason: "Submission closed." };
                const isRemote = remote.tools.some(tool => tool.name === toolCall.name);
                if (isRemote && !isDeepStrictEqual(toolCall.arguments, args)) {
                    return {
                        block: true,
                        reason: "Use the exact argument types in the schema. Pass objects and arrays directly, without quoting them.",
                    };
                }
                if (toolCall.name === submissionName) {
                    const jobs = shell.outstandingJobIds;
                    if (jobs.length > 0) {
                        return {
                            block: true,
                            reason: "Collect or stop each outstanding job with shell_job before submitting. " +
                                "Outstanding job IDs are " + jobs.join(", ") + ".",
                        };
                    }
                }
                return undefined;
            },
            async afterToolCall(call) {
                const calls = call.assistantMessage.content.filter(block => block.type === "toolCall");
                const maxBytes = Math.floor(previewBytes / calls.length);
                return toolResult(call.result, directory, keys.redact, maxBytes);
            },
            finishTurn({ message }) {
                if (submission.finished) return { action: "end" };
                if (message.stopReason !== "error" && message.stopReason !== "aborted") {
                    lastResponse = message;
                    retryingAfterOverflow = false;
                }
            },
        };

        for (;;) {
            const messages = [system, ...sessionMessages(session, taskTracking)];
            const result = await runAgentLoopContinue({ messages, tools }, config, onAgentEvent, signal, stream);
            if (submission.status) return { status: submission.status, sessionId };
            if (submission.failure) throw submission.failure;
            signal.throwIfAborted();
            const last = result.at(-1);
            if (last?.role === "assistant" && last.stopReason === "length") {
                throw new RunFailure("MODEL_FAILED", "The model reached the output token limit.");
            }
            if (last?.role !== "assistant" || last.stopReason !== "error") break;
            if (!isContextOverflow(last)) throw new RunFailure("MODEL_FAILED", "Model request failed.");
            if (retryingAfterOverflow || budget.remaining <= 0) {
                throw new RunFailure("MODEL_FAILED", "The model request exceeded the context window.");
            }
            retryingAfterOverflow = true;
        }
        if (submission.rejected) throw new RunFailure("SUBMISSION_REJECTED", "No submission was accepted.");
        throw new RunFailure("SUBMISSION_MISSING", "The agent stopped without submitting a response.");
    } finally {
        signal.removeEventListener("abort", stop);
        await shell.close();
        await remote.close();
    }
}
