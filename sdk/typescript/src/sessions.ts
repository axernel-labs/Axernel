import type { Client } from "openapi-fetch";
import type { Agents } from "./agents.js";
import type { components, paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import type { ComputeProviders } from "./compute-providers.js";
import { unwrap } from "./errors.js";
import { paginate } from "./pagination.js";
import { Runs } from "./runs.js";
import { createRequest, listQuery, type SessionFilter, type SessionParams } from "./session-params.js";

type Schemas = components["schemas"];

export type SessionAttachment = Schemas["Attachment"];
export type SessionMCPDefault = Schemas["SessionMCPDefault"];
export type SessionRequiredAction = Schemas["SessionRequiredAction"];
export type SessionInputRequest = Schemas["SessionInputRequest"];
export type RunQuestion = Schemas["RunQuestion"];

export interface Session extends Readonly<Schemas["Session"]> {
  readonly runs: Runs;
  close(options?: RequestOptions): Promise<Session>;
}

export class Sessions {
  constructor(
    private readonly api: Client<paths>,
    private readonly projectId: string,
    private readonly agents: Agents,
    private readonly providers: ComputeProviders,
  ) {}

  async create(params: SessionParams, options: RequestOptions = {}): Promise<Session> {
    let versionId: string;
    if (params.agentId && params.agentVersionId === undefined) {
      const agent = await this.agents.get(params.agentId, options);
      versionId = agent.currentVersion.id;
    } else if (params.agentVersionId && params.agentId === undefined) {
      versionId = params.agentVersionId;
    } else {
      throw new TypeError("Provide either agentId or agentVersionId.");
    }

    let providerId = params.computeProviderId;
    if (params.computeProvider) {
      const provider = await this.providers.find(params.computeProvider, options);
      providerId = provider.id;
    }

    const result = await this.api.POST("/api/v1/projects/{projectId}/sessions", {
      ...options,
      params: { path: { projectId: this.projectId } },
      body: createRequest(params, versionId, providerId),
    });
    return this.session(unwrap(result));
  }

  async get(sessionId: string, options: RequestOptions = {}): Promise<Session> {
    const result = await this.api.GET("/api/v1/projects/{projectId}/sessions/{sessionId}", {
      ...options,
      params: { path: { projectId: this.projectId, sessionId } },
    });
    return this.session(unwrap(result));
  }

  async *list(filters: SessionFilter = {}, options: RequestOptions = {}): AsyncGenerator<Session> {
    const query = listQuery(filters);
    const sessions = paginate(async (page) => {
      const result = await this.api.GET("/api/v1/projects/{projectId}/sessions", {
        ...options,
        params: { path: { projectId: this.projectId }, query: { ...query, ...page } },
        querySerializer: { array: { style: "form", explode: false } },
      });
      return unwrap(result);
    });

    for await (const item of sessions) {
      yield this.session(item);
    }
  }

  async close(sessionId: string, options: RequestOptions = {}): Promise<Session> {
    const result = await this.api.POST("/api/v1/projects/{projectId}/sessions/{sessionId}/close", {
      ...options,
      params: { path: { projectId: this.projectId, sessionId } },
    });
    return this.session(unwrap(result));
  }

  private session(data: Schemas["Session"]): Session {
    return {
      ...data,
      runs: new Runs(this.api, this.projectId, data.id),
      close: (options) => this.close(data.id, options),
    };
  }
}
