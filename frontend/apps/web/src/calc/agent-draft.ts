import type {
  Agent,
  AgentArtifactRequirement,
  AgentMCPConnection,
  AgentSkillBundle,
  AgentSpec,
  CreateAgentRequest,
  EnvironmentSecret,
  UpdateAgentRequest,
} from '@/api/agents'
import type { ConfiguredModel } from '@/api/configured-models'
import { AgentHarness } from '@/api/contract'
import { countOf } from './count-of'
import type { EnvironmentChoice } from './environment-choices'
import { firstDuplicate, VARIABLE_NAME, wholeNumberProblem } from './form-rules'
import { parseJsonText } from './json-tokens'

export type SkillBundleRow = { name: string; version: number }
export type MCPConnectionRow = { connectionName: string; allTools: boolean; toolsText: string }
export type SecretRow = { variable: string; secretId: string; version: number; key: string }
export type ArtifactRow = { name: string; fileName: string; mediaType: string; required: boolean }

/** The editor's one piece of state: every field as the form shows it, never
 *  the request shape, so a half-typed schema or number stays on screen.
 *  `environmentId` exists only to list the versions an agent can pin. */
export type AgentDraft = {
  name: string
  description: string
  configuredModelId: string
  harness: AgentHarness
  environmentId: string
  environmentVersionId: string
  instructions: string
  /** Blank means the agent takes no input schema. */
  inputSchemaText: string
  outputSchemaText: string
  /** Blank means the model's own ceiling. */
  maxOutputTokensText: string
  maxSteps: number
  timeoutMinutes: number
  skillBundles: SkillBundleRow[]
  mcpConnections: MCPConnectionRow[]
  secrets: SecretRow[]
  artifacts: ArtifactRow[]
}

export const HARNESS_LABEL: Record<AgentHarness, string> = {
  [AgentHarness.pi]: 'Pi',
  [AgentHarness.strands]: 'Strands',
}

export const NEW_SKILL_BUNDLE: SkillBundleRow = { name: '', version: 0 }
export const NEW_MCP_CONNECTION: MCPConnectionRow = { connectionName: '', allTools: true, toolsText: '' }
export const NEW_SECRET: SecretRow = { variable: '', secretId: '', version: 0, key: '' }
export const NEW_ARTIFACT: ArtifactRow = { name: '', fileName: '', mediaType: '', required: true }

/** The allowed-tools entry that lets an agent use every tool of an MCP connection. */
export const ALL_TOOLS = '*'
const MINIMAL_OUTPUT_SCHEMA = { type: 'object' }
const RESERVED_VARIABLE_PREFIX = 'AXERNEL_'

function schemaText(schema: object | undefined): string {
  return schema ? JSON.stringify(schema, null, 2) : ''
}

export function blankAgentDraft(): AgentDraft {
  return {
    name: '',
    description: '',
    configuredModelId: '',
    harness: AgentHarness.pi,
    environmentId: '',
    environmentVersionId: '',
    instructions: '',
    inputSchemaText: '',
    outputSchemaText: schemaText(MINIMAL_OUTPUT_SCHEMA),
    maxOutputTokensText: '',
    maxSteps: 50,
    timeoutMinutes: 15,
    skillBundles: [],
    mcpConnections: [],
    secrets: [],
    artifacts: [],
  }
}

/** A new agent's draft with a model and an environment already picked, so
 *  nobody has to choose one before they know why they would. */
export function newAgentDraft(models: ConfiguredModel[], environments: EnvironmentChoice[]): AgentDraft {
  const environment = environments[0]?.environment
  return {
    ...blankAgentDraft(),
    configuredModelId: models[0]?.id ?? '',
    environmentId: environment?.id ?? '',
    environmentVersionId: environment?.currentVersion.id ?? '',
  }
}

export function draftFromAgent(agent: Agent, environmentId: string): AgentDraft {
  const { configuredModelId, environmentVersionId, spec } = agent.currentVersion
  return {
    name: agent.name,
    description: agent.description,
    configuredModelId,
    harness: spec.harness ?? AgentHarness.pi,
    environmentId,
    environmentVersionId,
    instructions: spec.instructions,
    inputSchemaText: schemaText(spec.inputSchema),
    outputSchemaText: schemaText(spec.outputSchema),
    maxOutputTokensText: spec.modelSettings?.maxOutputTokens?.toString() ?? '',
    maxSteps: spec.limits.maxSteps,
    timeoutMinutes: spec.limits.timeoutMinutes,
    skillBundles: spec.skillBundles.map(({ name, version }) => ({ name, version })),
    mcpConnections: spec.mcpConnections.map(({ connectionName, allowedTools }) => {
      const allTools = allowedTools.includes(ALL_TOOLS)
      return { connectionName, allTools, toolsText: allTools ? '' : allowedTools.join('\n') }
    }),
    secrets: spec.environmentSecrets.map(({ variable, secretId, version, key }) => ({ variable, secretId, version, key })),
    artifacts: spec.artifacts.map(({ name, fileName, mediaType, required }) => ({ name, fileName, mediaType: mediaType ?? '', required })),
  }
}

export type AgentDraftProblems = Partial<
  Record<
    | 'name'
    | 'configuredModelId'
    | 'environmentVersionId'
    | 'instructions'
    | 'inputSchema'
    | 'outputSchema'
    | 'maxOutputTokens'
    | 'maxSteps'
    | 'timeoutMinutes'
    | 'skillBundles'
    | 'mcpConnections'
    | 'secrets'
    | 'artifacts',
    string
  >
>

function schemaProblem(text: string): string | undefined {
  const parsed = parseJsonText(text)
  if (!parsed.ok) return parsed.error
  const value = parsed.value
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? undefined : 'A schema must be a JSON object.'
}

function toolNames(text: string): string[] {
  return text
    .split(/[\n,]/)
    .map((name) => name.trim())
    .filter(Boolean)
}

/** "All tools", "3 tools": what a connection row lets the agent use. */
export function mcpToolsSummary({ allTools, toolsText }: MCPConnectionRow): string {
  return allTools ? 'All tools' : countOf(toolNames(toolsText).length, 'tool')
}

export function skillBundlesProblem(rows: SkillBundleRow[]): string | undefined {
  if (rows.some((row) => !row.name || row.version < 1)) return 'Choose a skill and its version on every row.'
  const repeated = firstDuplicate(rows.map((row) => row.name))
  return repeated && `Skill ${repeated} is listed more than once.`
}

export function mcpConnectionsProblem(rows: MCPConnectionRow[]): string | undefined {
  if (rows.some((row) => !row.connectionName)) return 'Choose an MCP connection on every row.'
  const repeated = firstDuplicate(rows.map((row) => row.connectionName))
  if (repeated) return `MCP connection ${repeated} is listed more than once.`
  const toolless = rows.find((row) => !row.allTools && toolNames(row.toolsText).length === 0)
  if (toolless) return `List the tools ${toolless.connectionName} may use, or allow all of them.`
  const starred = rows.find((row) => !row.allTools && toolNames(row.toolsText).includes(ALL_TOOLS))
  return starred && `Allow all tools of ${starred.connectionName} with the switch, not with ${ALL_TOOLS}.`
}

export function secretsProblem(rows: SecretRow[]): string | undefined {
  for (const row of rows) {
    const variable = row.variable.trim()
    if (!VARIABLE_NAME.test(variable)) return 'Each variable is letters, digits and underscores, and does not start with a digit.'
    if (variable.startsWith(RESERVED_VARIABLE_PREFIX)) return `${variable} starts with ${RESERVED_VARIABLE_PREFIX}, which the platform reserves.`
    if (!row.secretId || row.version < 1 || !row.key) return `Choose a secret, its version and a key for ${variable}.`
  }
  const repeated = firstDuplicate(rows.map((row) => row.variable.trim()))
  return repeated && `Variable ${repeated} is set more than once.`
}

export function artifactsProblem(rows: ArtifactRow[]): string | undefined {
  if (rows.some((row) => !row.name.trim() || !row.fileName.trim())) return 'Every artifact needs a name and a file name.'
  const repeatedName = firstDuplicate(rows.map((row) => row.name.trim()))
  if (repeatedName) return `Artifact ${repeatedName} is listed more than once.`
  const repeatedFile = firstDuplicate(rows.map((row) => row.fileName.trim()))
  return repeatedFile && `File ${repeatedFile} is named by more than one artifact.`
}

/** What is wrong before the platform sees the draft. The platform still
 *  checks references and schema content; its refusal is shown as it says it. */
export function agentDraftProblems(draft: AgentDraft): AgentDraftProblems {
  const problems: AgentDraftProblems = {
    name: draft.name.trim() ? undefined : 'Enter a name.',
    configuredModelId: draft.configuredModelId ? undefined : 'Choose a model.',
    environmentVersionId: draft.environmentVersionId ? undefined : 'Choose an environment.',
    instructions: draft.instructions.trim() ? undefined : 'Enter instructions.',
    inputSchema: draft.inputSchemaText.trim() ? schemaProblem(draft.inputSchemaText) : undefined,
    outputSchema: schemaProblem(draft.outputSchemaText),
    maxOutputTokens: draft.maxOutputTokensText.trim() ? wholeNumberProblem(Number(draft.maxOutputTokensText)) : undefined,
    maxSteps: wholeNumberProblem(draft.maxSteps),
    timeoutMinutes: wholeNumberProblem(draft.timeoutMinutes),
    skillBundles: skillBundlesProblem(draft.skillBundles),
    mcpConnections: mcpConnectionsProblem(draft.mcpConnections),
    secrets: secretsProblem(draft.secrets),
    artifacts: artifactsProblem(draft.artifacts),
  }
  return Object.fromEntries(Object.entries(problems).filter(([, problem]) => problem)) as AgentDraftProblems
}

export function hasAgentDraftProblems(problems: AgentDraftProblems): boolean {
  return Object.keys(problems).length > 0
}

/** Only called once both schemas parse. */
export function specFromDraft(draft: AgentDraft): AgentSpec {
  const maxOutputTokens = draft.maxOutputTokensText.trim()
  return {
    instructions: draft.instructions,
    harness: draft.harness,
    ...(draft.inputSchemaText.trim() ? { inputSchema: JSON.parse(draft.inputSchemaText) as Record<string, unknown> } : {}),
    outputSchema: JSON.parse(draft.outputSchemaText) as Record<string, unknown>,
    ...(maxOutputTokens ? { modelSettings: { maxOutputTokens: Number(maxOutputTokens) } } : {}),
    limits: { maxSteps: draft.maxSteps, timeoutMinutes: draft.timeoutMinutes },
    skillBundles: draft.skillBundles.map(({ name, version }): AgentSkillBundle => ({ name, version })),
    mcpConnections: draft.mcpConnections.map(
      ({ connectionName, allTools, toolsText }): AgentMCPConnection => ({ connectionName, allowedTools: allTools ? [ALL_TOOLS] : toolNames(toolsText) }),
    ),
    environmentSecrets: draft.secrets.map(({ variable, secretId, version, key }): EnvironmentSecret => ({ variable: variable.trim(), secretId, version, key })),
    artifacts: draft.artifacts.map(
      ({ name, fileName, mediaType, required }): AgentArtifactRequirement => ({
        name: name.trim(),
        fileName: fileName.trim(),
        required,
        ...(mediaType.trim() ? { mediaType: mediaType.trim() } : {}),
      }),
    ),
  }
}

function requestFromDraft(draft: AgentDraft) {
  return {
    name: draft.name.trim(),
    description: draft.description.trim(),
    configuredModelId: draft.configuredModelId,
    environmentVersionId: draft.environmentVersionId,
    spec: specFromDraft(draft),
  }
}

export function createAgentRequestFromDraft(draft: AgentDraft): CreateAgentRequest {
  return requestFromDraft(draft)
}

export function updateAgentRequestFromDraft(draft: AgentDraft, baseVersion: number): UpdateAgentRequest {
  return { ...requestFromDraft(draft), baseVersion }
}

/** Versions newest first, for a picker that pins one. */
export function versionNumbers(current: number): number[] {
  return Array.from({ length: current }, (_, index) => current - index)
}
