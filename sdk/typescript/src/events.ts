import type { components } from "./api/types.js";
import type { RunFailure } from "./run.js";

type Schemas = components["schemas"];

export type EventType = Schemas["RunEvent"]["type"];
export const EventType = {
  SessionReady: "session.ready",
  RunStarted: "execution.started",
  Reasoning: "assistant.reasoning",
  Message: "assistant.message",
  ToolStarted: "tool.started",
  ToolFinished: "tool.completed",
  RunFinished: "execution.finished",
} as const satisfies Record<string, EventType>;

export type AuditType = Schemas["AuditRecord"]["type"];
export const AuditType = {
  ToolInput: "tool.input",
  ToolOutput: "tool.output",
} as const satisfies Record<string, AuditType>;

export type EventStatus = NonNullable<Schemas["RunEvent"]["status"]>;
export const EventStatus = {
  Succeeded: "succeeded",
  Failed: "failed",
  Completed: "completed",
  NeedsInput: "needs_input",
  UnableToComplete: "unable_to_complete",
  Cancelled: "cancelled",
} as const satisfies Record<string, EventStatus>;

export type SessionMode = NonNullable<Schemas["RunEvent"]["mode"]>;
export const SessionMode = {
  Fresh: "fresh",
  Resumed: "resumed",
} as const satisfies Record<string, SessionMode>;

interface RecordInfo {
  readonly runId: string;
  readonly runAttempt: number;
  readonly sequence: number;
  readonly timestamp: string;
}

interface ToolCall {
  readonly toolCallId: string;
  readonly name: string;
}

interface TextContent {
  readonly text: string;
  readonly truncated: boolean;
}

type ToolStatus = NonNullable<Schemas["AuditRecord"]["status"]>;

export type RunEvent = RecordInfo & (
  | { type: typeof EventType.SessionReady; sessionId: string; mode: SessionMode }
  | { type: typeof EventType.RunStarted }
  | ({ type: typeof EventType.Message } & TextContent)
  | ({ type: typeof EventType.Reasoning } & TextContent)
  | ({ type: typeof EventType.ToolStarted } & ToolCall)
  | ({ type: typeof EventType.ToolFinished; status: ToolStatus } & ToolCall)
  | {
      type: typeof EventType.RunFinished;
      status: EventStatus;
      sessionId?: string;
      reason?: string;
      error?: RunFailure;
    }
);

export type AuditRecord = RecordInfo & ToolCall & TextContent & (
  | { type: typeof AuditType.ToolInput }
  | { type: typeof AuditType.ToolOutput; status: ToolStatus }
);

type Fields = Record<string, unknown>;

export function isObject(value: unknown): value is Fields {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function recordInfo(data: Fields): RecordInfo {
  const { runId, runAttempt, sequence, timestamp } = data;
  if (
    typeof runId !== "string" ||
    typeof runAttempt !== "number" ||
    typeof sequence !== "number" ||
    typeof timestamp !== "string"
  ) {
    throw new Error("Invalid stream record.");
  }
  return { runId, runAttempt, sequence, timestamp };
}

function toolCall(data: Fields): ToolCall {
  if (typeof data.toolCallId !== "string" || typeof data.toolName !== "string") {
    throw new Error("Invalid tool call.");
  }
  return { toolCallId: data.toolCallId, name: data.toolName };
}

function toolStatus(status: unknown): ToolStatus {
  if (status === EventStatus.Succeeded || status === EventStatus.Failed) return status;
  throw new Error("Invalid tool status.");
}

function textContent(data: unknown): TextContent {
  if (!isObject(data) || typeof data.text !== "string" || typeof data.truncated !== "boolean") {
    throw new Error("Invalid stream text.");
  }
  return { text: data.text, truncated: data.truncated };
}

export function decodeEvent(data: Fields): RunEvent {
  const info = recordInfo(data);
  const { type, sessionId, mode, status, reason, error } = data;
  switch (type) {
    case EventType.SessionReady:
      if (typeof sessionId !== "string" || (mode !== SessionMode.Fresh && mode !== SessionMode.Resumed)) {
        throw new Error("Invalid session.ready event.");
      }
      return { ...info, type, sessionId, mode };
    case EventType.RunStarted:
      return { ...info, type };
    case EventType.Message:
    case EventType.Reasoning:
      return { ...info, type, ...textContent(data) };
    case EventType.ToolStarted:
      return { ...info, type, ...toolCall(data) };
    case EventType.ToolFinished:
      return { ...info, type, ...toolCall(data), status: toolStatus(status) };
    case EventType.RunFinished: {
      if (
        status !== EventStatus.Completed &&
        status !== EventStatus.NeedsInput &&
        status !== EventStatus.UnableToComplete &&
        status !== EventStatus.Failed &&
        status !== EventStatus.Cancelled
      ) {
        throw new Error("Invalid execution.finished status.");
      }
      const event: RunEvent = { ...info, type, status };
      if (typeof sessionId === "string") event.sessionId = sessionId;
      if (typeof reason === "string") event.reason = reason;
      if (error !== undefined) {
        if (!isObject(error) || typeof error.code !== "string" || typeof error.message !== "string") {
          throw new Error("Invalid execution.finished error.");
        }
        event.error = { code: error.code, message: error.message };
      }
      return event;
    }
    default:
      throw new Error("Unknown run event.");
  }
}

export function decodeAudit(data: Fields): AuditRecord {
  const fields = { ...recordInfo(data), ...toolCall(data), ...textContent(data.payload) };
  switch (data.type) {
    case AuditType.ToolInput:
      return { ...fields, type: data.type };
    case AuditType.ToolOutput:
      return { ...fields, type: data.type, status: toolStatus(data.status) };
    default:
      throw new Error("Unknown audit record.");
  }
}
