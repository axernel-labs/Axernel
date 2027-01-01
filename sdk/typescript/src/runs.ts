import type { Client } from "openapi-fetch";
import type { components, paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import { unwrap } from "./errors.js";
import { type AuditRecord, type RunEvent, decodeAudit, decodeEvent } from "./events.js";
import { Artifact, saveDownload } from "./files.js";
import { paginate } from "./pagination.js";
import { Run } from "./run.js";
import { type ReplyParams, type RunParams, replyRequest, taskRequest } from "./run-params.js";
import { followStream } from "./stream.js";

export class Runs {
  readonly #api: Client<paths>;
  readonly #path: { projectId: string; sessionId: string };

  constructor(api: Client<paths>, projectId: string, sessionId: string) {
    this.#api = api;
    this.#path = { projectId, sessionId };
  }

  private run(data: components["schemas"]["Run"]): Run {
    const artifacts = (data.status.artifacts ?? []).map(
      (artifact) => new Artifact(this.#api, this.#path.projectId, artifact),
    );
    return new Run(data, this, artifacts);
  }

  async create(params: RunParams, options: RequestOptions = {}): Promise<Run> {
    return this.send(taskRequest(params), params.idempotencyKey, options);
  }

  async reply(runId: string, params: ReplyParams, options: RequestOptions = {}): Promise<Run> {
    return this.send(replyRequest(runId, params), params.idempotencyKey, options);
  }

  private async send(
    body: components["schemas"]["CreateRunRequest"],
    key: string | undefined,
    options: RequestOptions,
  ): Promise<Run> {
    const result = await this.#api.POST("/api/v1/projects/{projectId}/sessions/{sessionId}/runs", {
      ...options,
      params: { path: this.#path, header: { "Idempotency-Key": key || crypto.randomUUID() } },
      body,
    });
    return this.run(unwrap(result));
  }

  async get(runId: string, options: RequestOptions = {}): Promise<Run> {
    const result = await this.#api.GET(
      "/api/v1/projects/{projectId}/sessions/{sessionId}/runs/{runId}",
      { ...options, params: { path: { ...this.#path, runId } } },
    );
    return this.run(unwrap(result));
  }

  async *list(options: RequestOptions = {}): AsyncGenerator<Run> {
    const runs = paginate(async (query) => {
      const result = await this.#api.GET("/api/v1/projects/{projectId}/sessions/{sessionId}/runs", {
        ...options,
        params: { path: this.#path, query },
      });
      return unwrap(result);
    });
    for await (const item of runs) {
      yield this.run(item);
    }
  }

  async downloadArtifactsZip(runId: string, path: string, options: RequestOptions = {}): Promise<void> {
    const result = await this.#api.GET(
      "/api/v1/projects/{projectId}/sessions/{sessionId}/runs/{runId}/artifacts.zip",
      { ...options, params: { path: { ...this.#path, runId } }, parseAs: "stream" },
    );
    unwrap(result);
    await saveDownload(result.response, path, options);
  }

  events(runId: string, options: RequestOptions = {}): AsyncGenerator<RunEvent> {
    return followStream(this.#api, {
      ...options,
      path: { ...this.#path, runId },
      name: "events",
      decode: decodeEvent,
      getRun: () => this.get(runId, options),
    });
  }

  audit(runId: string, options: RequestOptions = {}): AsyncGenerator<AuditRecord> {
    return followStream(this.#api, {
      ...options,
      path: { ...this.#path, runId },
      name: "audit",
      decode: decodeAudit,
      getRun: () => this.get(runId, options),
    });
  }

  async cancel(runId: string, options: RequestOptions = {}): Promise<Run> {
    const result = await this.#api.POST(
      "/api/v1/projects/{projectId}/sessions/{sessionId}/runs/{runId}/cancel",
      { ...options, params: { path: { ...this.#path, runId } } },
    );
    return this.run(unwrap(result));
  }
}
