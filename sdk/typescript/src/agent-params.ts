import type { components } from "./api/types.js";

type Schemas = components["schemas"];

export type Harness = Schemas["AgentHarness"];

export const Harness = {
  Pi: "pi",
  Strands: "strands",
} as const satisfies Record<string, Harness>;

export type BuiltinTool = Schemas["AgentBuiltinTools"][number];

export const BuiltinTool = {
  Read: "read",
  Write: "write",
  Edit: "edit",
  Shell: "shell",
  UpdateTasks: "update_tasks",
} as const satisfies Record<string, BuiltinTool>;

export interface AgentArtifact {
  name: string;
  fileName: string;
  optional?: boolean;
  mediaType?: string;
}

export type DynamicArtifactPolicy = Schemas["DynamicArtifactPolicy"];
export type AgentSkillBundle = Schemas["AgentSkillBundleInput"];
export type AgentSecret = Schemas["EnvironmentSecretInput"];

export interface AgentMCPConnection {
  name: string;
  allowedTools: string[];
}

export interface AgentParams {
  name: string;
  description?: string;
  model?: string;
  modelId?: string;
  environment?: string;
  environmentVersionId?: string;
  harness?: Harness;
  builtinTools?: BuiltinTool[];
  instructions: string;
  inputSchema?: Record<string, unknown>;
  outputSchema: Record<string, unknown>;
  maxSteps: number;
  timeoutMinutes: number;
  maxOutputTokens?: number;
  artifacts?: AgentArtifact[];
  dynamicArtifacts?: DynamicArtifactPolicy;
  skillBundles?: AgentSkillBundle[];
  mcpConnections?: AgentMCPConnection[];
  secrets?: AgentSecret[];
}

export function agentSettings(agent: Schemas["Agent"]): AgentParams {
  const version = agent.currentVersion;
  const spec = version.spec;
  const settings: AgentParams = {
    name: agent.name,
    description: agent.description,
    modelId: version.configuredModelId,
    environmentVersionId: version.environmentVersionId,
    instructions: spec.instructions,
    outputSchema: spec.outputSchema,
    maxSteps: spec.limits.maxSteps,
    timeoutMinutes: spec.limits.timeoutMinutes,
    artifacts: spec.artifacts.map(({ required, ...artifact }) => ({
      ...artifact,
      optional: !required,
    })),
    skillBundles: spec.skillBundles,
    mcpConnections: spec.mcpConnections.map(({ connectionName, allowedTools }) => ({
      name: connectionName,
      allowedTools,
    })),
    secrets: spec.environmentSecrets,
  };
  if (spec.harness !== undefined) settings.harness = spec.harness;
  if (spec.builtinTools !== undefined) settings.builtinTools = spec.builtinTools;
  if (spec.dynamicArtifacts !== undefined) settings.dynamicArtifacts = spec.dynamicArtifacts;
  if (spec.inputSchema !== undefined) settings.inputSchema = spec.inputSchema;
  if (spec.modelSettings?.maxOutputTokens !== undefined) {
    settings.maxOutputTokens = spec.modelSettings.maxOutputTokens;
  }
  return settings;
}

function agentSpec(params: AgentParams) {
  const spec: Omit<Schemas["AgentSpec"], "skillBundles" | "environmentSecrets"> = {
    instructions: params.instructions,
    outputSchema: params.outputSchema,
    limits: { maxSteps: params.maxSteps, timeoutMinutes: params.timeoutMinutes },
    artifacts: (params.artifacts ?? []).map(({ optional, ...artifact }) => ({
      ...artifact,
      required: !optional,
    })),
    mcpConnections: (params.mcpConnections ?? []).map(({ name, allowedTools }) => ({
      connectionName: name,
      allowedTools,
    })),
  };
  if (params.harness !== undefined) spec.harness = params.harness;
  if (params.builtinTools !== undefined) spec.builtinTools = params.builtinTools;
  if (params.dynamicArtifacts !== undefined) spec.dynamicArtifacts = params.dynamicArtifacts;
  if (params.inputSchema !== undefined) spec.inputSchema = params.inputSchema;
  if (params.maxOutputTokens !== undefined) {
    spec.modelSettings = { maxOutputTokens: params.maxOutputTokens };
  }
  return spec;
}

export function createSpec(params: AgentParams): Schemas["CreateAgentSpec"] {
  return {
    ...agentSpec(params),
    skillBundles: params.skillBundles ?? [],
    environmentSecrets: params.secrets ?? [],
  };
}

function pinnedVersion(version: number | undefined, name: string): number {
  if (version === undefined) {
    throw new TypeError(`Specify a version for "${name}" when updating an agent.`);
  }
  return version;
}

export function updateSpec(params: AgentParams): Schemas["AgentSpec"] {
  return {
    ...agentSpec(params),
    skillBundles: (params.skillBundles ?? []).map((bundle) => ({
      ...bundle,
      version: pinnedVersion(bundle.version, bundle.name),
    })),
    environmentSecrets: (params.secrets ?? []).map((secret) => ({
      ...secret,
      version: pinnedVersion(secret.version, secret.variable),
    })),
  };
}
