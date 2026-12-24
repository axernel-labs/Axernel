import type { components, operations } from "./api/types.js";

type Schemas = components["schemas"];

export type SessionState = Schemas["SessionState"];

export const SessionState = {
  Idle: "idle",
  Running: "running",
  RequiresAction: "requires_action",
  Closed: "closed",
} as const satisfies Record<string, SessionState>;

export type Attachment = Schemas["AttachmentInput"];

export type MCPCredentials = { connectionName: string } & (
  | { authorizationId: string; headers?: never }
  | { headers: Record<string, string>; authorizationId?: never }
);

type AgentSelection =
  | { agentId: string; agentVersionId?: never }
  | { agentVersionId: string; agentId?: never };

export type SessionParams = AgentSelection & {
  name?: string;
  metadata?: Record<string, string>;
  computeProvider?: string;
  computeProviderId?: string;
  computeIdleTimeoutMinutes?: number;
  checkpointEnabled?: boolean;
  mcpCredentials?: MCPCredentials[];
  attachments?: Attachment[];
  secrets?: Record<string, string>;
};

export interface SessionFilter {
  agentId?: string;
  states?: SessionState[];
  metadata?: Record<string, string>;
  nameContains?: string;
  newestFirst?: boolean;
}

export function credentialInputs(items: MCPCredentials[]): Schemas["MCPCredentialsInput"][] {
  for (const item of items) {
    if ((item.authorizationId === undefined) === (item.headers === undefined)) {
      throw new TypeError("Provide either authorizationId or headers for an MCP connection.");
    }
  }
  return items;
}

export function createRequest(
  params: SessionParams,
  agentVersionId: string,
  providerId: string | undefined,
): Schemas["CreateSessionRequest"] {
  const body: Schemas["CreateSessionRequest"] = { agentVersionId };
  if (providerId !== undefined) body.computeProviderId = providerId;
  if (params.name !== undefined) body.name = params.name;
  if (params.metadata) body.metadata = params.metadata;
  if (params.computeIdleTimeoutMinutes !== undefined) {
    body.computeIdleTimeoutMinutes = params.computeIdleTimeoutMinutes;
  }
  if (params.checkpointEnabled !== undefined) body.checkpointEnabled = params.checkpointEnabled;
  if (params.attachments?.length) body.attachments = params.attachments;
  if (params.mcpCredentials?.length) body.mcpCredentials = credentialInputs(params.mcpCredentials);
  if (params.secrets) body.secrets = params.secrets;
  return body;
}

export function listQuery(filters: SessionFilter) {
  const query: operations["listSessions"]["parameters"]["query"] = {};
  if (filters.agentId) query.agentId = filters.agentId;
  if (filters.states?.length) query.state = filters.states;
  if (filters.metadata) {
    const metadata = filters.metadata;
    const keys = Object.keys(metadata).sort();
    if (keys.length) query.metadataSelector = keys.map((key) => `${key}=${metadata[key]}`).join(",");
  }
  if (filters.nameContains) query.search = filters.nameContains;
  if (filters.newestFirst) query.sort = "newest";
  return query;
}
