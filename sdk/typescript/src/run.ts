import { setTimeout as delay } from "node:timers/promises";
import type { components } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import type { AuditRecord, RunEvent } from "./events.js";
import type { Artifact } from "./files.js";
import type { ReplyParams } from "./run-params.js";
import type { Runs } from "./runs.js";

type Schemas = components["schemas"];

export type RunPhase = Schemas["RunStatus"]["phase"];
export const RunPhase = {
  Pending: "Pending",
  Preparing: "Preparing",
  Running: "Running",
  Publishing: "Publishing",
  Completed: "Completed",
  Failed: "Failed",
  Cancelled: "Cancelled",
} as const satisfies Record<string, RunPhase>;

export type RunUsageState = Schemas["RunUsageState"];
export const RunUsageState = {
  Pending: "pending",
  Recorded: "recorded",
  Unavailable: "unavailable",
} as const satisfies Record<string, RunUsageState>;

export type RunUsage = Schemas["RunUsage"];
export type RunFailure = Schemas["RunFailure"];
export type RunNeedsInput = Schemas["RunNeedsInput"];
export type RunUnable = Schemas["RunUnableToComplete"];

export class Run {
  readonly #runs: Runs;
  readonly id: string;
  readonly sessionId: string;
  readonly phase: RunPhase;
  readonly createdAt: string;
  readonly updatedAt: string;
  readonly cancellationRequestedAt: string | undefined;
  readonly executionStartedAt: string | undefined;
  readonly completedAt: string | undefined;
  readonly artifacts: Artifact[];
  readonly usage: RunUsage | undefined;
  readonly failure: RunFailure | undefined;
  readonly needsInput?: RunNeedsInput;
  readonly unable?: RunUnable;
  readonly output: unknown;

  constructor(data: Schemas["Run"], runs: Runs, artifacts: Artifact[]) {
    this.#runs = runs;
    this.id = data.id;
    this.sessionId = data.sessionId;
    this.createdAt = data.createdAt;
    this.updatedAt = data.updatedAt;
    this.cancellationRequestedAt = data.cancellationRequestedAt;
    this.executionStartedAt = data.status.executionStartedAt;
    this.usage = data.usage;

    const { phase, completedAt, failure, submission } = data.status;
    this.phase = phase;
    this.completedAt = completedAt;
    this.failure = failure;
    this.artifacts = artifacts;

    if (phase !== RunPhase.Completed) return;

    if (submission && "result" in submission) {
      this.output = submission.result.value;
    } else if (submission && "needsInput" in submission) {
      this.needsInput = submission.needsInput;
    } else if (submission && "unableToComplete" in submission) {
      this.unable = submission.unableToComplete;
    }
  }

  get ended(): boolean {
    return this.completedAt !== undefined;
  }

  get hasOutput(): boolean {
    return this.output !== undefined;
  }

  outputAs<T>(schema: { parse(value: unknown): T }): T {
    if (!this.hasOutput) {
      throw new Error(`Run ${this.id} has no output (phase ${this.phase}).`);
    }
    return schema.parse(this.output);
  }

  downloadArtifactsZip(path: string, options: RequestOptions = {}): Promise<void> {
    return this.#runs.downloadArtifactsZip(this.id, path, options);
  }

  events(options: RequestOptions = {}): AsyncGenerator<RunEvent> {
    return this.#runs.events(this.id, options);
  }

  audit(options: RequestOptions = {}): AsyncGenerator<AuditRecord> {
    return this.#runs.audit(this.id, options);
  }

  async wait(options: RequestOptions = {}): Promise<Run> {
    if (this.ended) return this;
    while (true) {
      const current = await this.#runs.get(this.id, options);
      if (current.ended) return current;
      await delay(1000, undefined, options);
    }
  }

  cancel(options: RequestOptions = {}): Promise<Run> {
    return this.#runs.cancel(this.id, options);
  }

  reply(params: ReplyParams, options: RequestOptions = {}): Promise<Run> {
    return this.#runs.reply(this.id, params, options);
  }
}
