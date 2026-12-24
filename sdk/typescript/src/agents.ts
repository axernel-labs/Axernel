import type { Client } from "openapi-fetch";
import { type AgentParams, agentSettings, createSpec, updateSpec } from "./agent-params.js";
import type { components, paths } from "./api/types.js";
import type { RequestOptions } from "./client.js";
import type { Environments } from "./environments.js";
import { unwrap } from "./errors.js";
import { findByName } from "./find.js";
import type { Models } from "./models.js";
import { paginate } from "./pagination.js";

export interface AgentVersion {
  readonly id: string;
  readonly number: number;
  readonly createdAt: string;
}

export interface Agent {
  readonly id: string;
  readonly name: string;
  readonly description: string;
  readonly currentVersion: AgentVersion;
  readonly createdAt: string;
  readonly updatedAt: string;
  settings(): AgentParams;
}

function toAgent(agent: components["schemas"]["Agent"]): Agent {
  const version = agent.currentVersion;
  const settings = agentSettings(agent);
  return {
    id: agent.id,
    name: agent.name,
    description: agent.description,
    currentVersion: {
      id: version.id,
      number: version.version,
      createdAt: version.createdAt,
    },
    createdAt: agent.createdAt,
    updatedAt: agent.updatedAt,
    settings: () => structuredClone(settings),
  };
}

export class Agents {
  constructor(
    private readonly api: Client<paths>,
    private readonly projectId: string,
    private readonly models: Models,
    private readonly environments: Environments,
  ) {}

  async get(agentId: string, options: RequestOptions = {}): Promise<Agent> {
    const result = await this.api.GET("/api/v1/projects/{projectId}/agents/{agentId}", {
      ...options,
      params: { path: { projectId: this.projectId, agentId } },
    });
    return toAgent(unwrap(result));
  }

  async *list(options: RequestOptions = {}): AsyncGenerator<Agent> {
    const agents = paginate(async (query) => {
      const result = await this.api.GET("/api/v1/projects/{projectId}/agents", {
        ...options,
        params: { path: { projectId: this.projectId }, query },
      });
      return unwrap(result);
    });

    for await (const agent of agents) {
      yield toAgent(agent);
    }
  }

  find(name: string, options: RequestOptions = {}): Promise<Agent> {
    return findByName(this.list(options), "agent", name);
  }

  async create(params: AgentParams, options: RequestOptions = {}): Promise<Agent> {
    const ids = await this.resolveIds(params, options);
    const result = await this.api.POST("/api/v1/projects/{projectId}/agents", {
      ...options,
      params: { path: { projectId: this.projectId } },
      body: {
        name: params.name,
        description: params.description ?? "",
        ...ids,
        spec: createSpec(params),
      },
    });
    return toAgent(unwrap(result));
  }

  async update(agent: Agent, settings: AgentParams, options: RequestOptions = {}): Promise<Agent> {
    const ids = await this.resolveIds(settings, options);
    const result = await this.api.PUT("/api/v1/projects/{projectId}/agents/{agentId}", {
      ...options,
      params: { path: { projectId: this.projectId, agentId: agent.id } },
      body: {
        baseVersion: agent.currentVersion.number,
        name: settings.name,
        description: settings.description ?? "",
        ...ids,
        spec: updateSpec(settings),
      },
    });
    return toAgent(unwrap(result));
  }

  private async resolveIds(params: AgentParams, options: RequestOptions) {
    let configuredModelId = params.modelId;
    if (params.model) {
      configuredModelId = (await this.models.find(params.model, options)).id;
    }
    if (!configuredModelId) {
      throw new TypeError("Provide model or modelId.");
    }

    let environmentVersionId = params.environmentVersionId;
    if (params.environment) {
      const environment = await this.environments.find(params.environment, options);
      environmentVersionId = environment.currentVersion.id;
    }
    if (!environmentVersionId) {
      throw new TypeError("Provide environment or environmentVersionId.");
    }

    return { configuredModelId, environmentVersionId };
  }
}
