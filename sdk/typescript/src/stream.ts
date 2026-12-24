import { setTimeout as delay } from "node:timers/promises";
import { EventSourceParserStream } from "eventsource-parser/stream";
import type { Client } from "openapi-fetch";
import type { paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import { APIError, unwrap } from "./errors.js";
import { isObject } from "./events.js";
import { retryStatuses } from "./retry.js";
import { type Run, RunPhase } from "./run.js";

const maxEventSize = 2 * 1024 * 1024;
const reconnectDelay = 1000;

type StreamName = "events" | "audit";

interface StreamOptions<T> extends RequestOptions {
  path: { projectId: string; sessionId: string; runId: string };
  name: StreamName;
  decode: (data: Record<string, unknown>) => T;
  getRun: () => Promise<Run>;
}

class Disconnected extends Error {}

function temporary(error: unknown): boolean {
  if (error instanceof APIError) {
    return error.status === 0 || retryStatuses.has(error.status);
  }
  return error instanceof Disconnected || error instanceof TypeError;
}

function parseRecord(event: string | undefined, text: string): Record<string, unknown> {
  let data: unknown;
  try {
    data = JSON.parse(text);
  } catch {
    throw new Error(`Invalid ${event ?? "stream"} payload.`);
  }
  if (!isObject(data)) throw new Error("Expected a stream record.");
  return data;
}

function streamError(data: Record<string, unknown>): APIError {
  if (typeof data.code !== "string" || typeof data.message !== "string") {
    throw new Error("Invalid stream.error payload.");
  }
  return new APIError(0, data.code, data.message);
}

export async function* followStream<T>(
  api: Client<paths>,
  options: StreamOptions<T>,
): AsyncGenerator<T> {
  const { path, name, decode, getRun, signal } = options;
  const headers: Record<string, string> = { Accept: "text/event-stream" };
  let finalRun: Run | undefined;

  while (true) {
    try {
      const result = await api.GET(
        `/api/v1/projects/{projectId}/sessions/{sessionId}/runs/{runId}/${name}`,
        { params: { path }, headers, parseAs: "stream", signal: signal ?? null },
      );
      const body = unwrap(result);
      if (!body) throw new Disconnected("Missing stream body.");
      const contentType = result.response.headers.get("content-type")?.split(";")[0];
      if (contentType?.trim().toLowerCase() !== "text/event-stream") {
        await body.cancel();
        throw new Error("Expected a text/event-stream response.");
      }

      const messages = body
        .pipeThrough(new TextDecoderStream())
        .pipeThrough(new EventSourceParserStream({ maxBufferSize: maxEventSize }));
      for await (const message of messages) {
        if (message.event === "stream.end") return;
        if (Buffer.byteLength(message.data) > maxEventSize) {
          throw new Error("Stream record exceeds 2 MiB.");
        }
        const data = parseRecord(message.event, message.data);
        if (message.event === "stream.error") throw streamError(data);
        const item = decode(data);
        if (message.id) headers["Last-Event-ID"] = message.id;
        yield item;
      }
      throw new Disconnected(`The ${name} stream closed before stream.end.`);
    } catch (error) {
      if (signal?.aborted || !temporary(error)) throw error;
      if (finalRun) {
        const notReady = error instanceof APIError && error.code === "stream_not_ready";
        const started =
          finalRun.executionStartedAt !== undefined ||
          finalRun.phase === RunPhase.Completed ||
          headers["Last-Event-ID"] !== undefined;
        if (!started && notReady) return;
        throw error;
      }
      const run = await getRun();
      if (run.ended) finalRun = run;
    }
    await delay(reconnectDelay, undefined, { signal });
  }
}
