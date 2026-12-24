import type { components } from "./api/types.js";
import { type Attachment, type MCPCredentials, credentialInputs } from "./session-params.js";

type Schemas = components["schemas"];

export interface RunOptions {
  attachments?: Attachment[];
  mcpCredentials?: MCPCredentials[];
  timeoutMinutes?: number;
  idempotencyKey?: string;
}

export interface RunParams extends RunOptions {
  input: unknown;
  replacePendingInput?: boolean;
}

export interface ReplyParams extends RunOptions {
  answers: Record<string, string>;
}

export function taskRequest(params: RunParams): Schemas["CreateRunRequest"] {
  if (params.input === undefined) throw new TypeError("Provide input for the run.");
  const body = createRequest({ data: params.input }, params);
  if (params.replacePendingInput) body.replacePendingInput = true;
  return body;
}

export function replyRequest(runId: string, params: ReplyParams): Schemas["CreateRunRequest"] {
  const answers = Object.keys(params.answers).sort().map((questionId) => ({
    questionId,
    value: params.answers[questionId]!,
  }));
  return createRequest({ reply: { toRunId: runId, answers } }, params);
}

function createRequest(input: Schemas["RunInputRequest"], options: RunOptions): Schemas["CreateRunRequest"] {
  const body: Schemas["CreateRunRequest"] = { input };
  if (options.attachments?.length) input.attachments = options.attachments;
  if (options.timeoutMinutes !== undefined) body.timeoutMinutes = options.timeoutMinutes;
  if (options.mcpCredentials?.length) body.mcpCredentials = credentialInputs(options.mcpCredentials);
  return body;
}
