import type { Agent, AgentSpec } from '@/api/agents'
import type { CreateRunRequest } from '@/api/runs'
import type { CreateSessionRequest } from '@/api/sessions'
import { skeleton } from './contract-schema'
import { toYaml } from './yaml'

export type CodeLanguage = 'go' | 'http' | 'yaml'

/** Where the SDKs look when no project is named. */
export const SDK_DEFAULT_PROJECT = 'Default'

export type AgentCall = {
  project: { id: string; name: string }
  agent: { id: string; name: string }
  session: CreateSessionRequest
  run: CreateRunRequest
  /** Names for the ids in the two bodies, written beside them as comments. */
  names?: Record<string, string>
}

/** The call an agent's page shows before anything is filled in: a blank of
 *  its input, and a placeholder for each authorization it needs. */
export function blankCall(project: AgentCall['project'], agent: Agent, connectionsNeedingAuthorization: string[]): AgentCall {
  const { id, spec } = agent.currentVersion
  const mcpCredentials = spec.mcpConnections
    .filter(({ connectionName }) => connectionsNeedingAuthorization.includes(connectionName))
    .map(({ connectionName }) => ({ connectionName, authorizationId: 'AUTHORIZATION_ID' }))
  return {
    project,
    agent,
    session: { agentVersionId: id, ...(mcpCredentials.length > 0 ? { mcpCredentials } : {}) },
    run: { input: { data: skeleton(spec.inputSchema) ?? {} } },
  }
}

function goValue(value: unknown): string {
  if (value === null) return 'nil'
  if (Array.isArray(value)) return `[]any{${value.map(goValue).join(', ')}}`
  if (typeof value === 'object') return `map[string]any{${Object.entries(value as object).map(([key, child]) => `${JSON.stringify(key)}: ${goValue(child)}`).join(', ')}}`
  return JSON.stringify(value)
}

const CHECK = 'if err != nil {\n\treturn err\n}'

function goBlock(field: string, type: string, lines: string[]): string[] {
  return lines.length === 0 ? [] : [`\t${field}: ${type}{`, ...lines.map((line) => `\t\t${line}`), '\t},']
}

function goCredentials(credentials: CreateSessionRequest['mcpCredentials'] = []): string[] {
  return goBlock(
    'MCPCredentials',
    '[]axernel.MCPCredentials',
    credentials.map(({ connectionName, authorizationId }) => `{ConnectionName: ${JSON.stringify(connectionName)}, AuthorizationID: ${JSON.stringify(authorizationId)}},`),
  )
}

function goAttachments(attachments: CreateSessionRequest['attachments'] = [], names: Record<string, string>): string[] {
  return goBlock(
    'Attachments',
    '[]axernel.Attachment',
    attachments.map(({ fileId, description }) => {
      const comment = names[fileId] ? ` // ${names[fileId]}` : ''
      return `{FileID: ${JSON.stringify(fileId)}${description ? `, Description: ${JSON.stringify(description)}` : ''}},${comment}`
    }),
  )
}

function goInput(input: CreateRunRequest['input']): string[] {
  const data = 'data' in input ? input.data : null
  if (typeof data !== 'object' || data === null || Array.isArray(data)) return [`\tInput: ${goValue(data)},`]
  const entries = Object.entries(data)
  if (entries.length === 0) return ['\tInput: map[string]any{},']
  return goBlock('Input', 'map[string]any', entries.map(([key, value]) => `${JSON.stringify(key)}: ${goValue(value)},`))
}

function goCode({ project, agent, session, run, names = {} }: AgentCall): string {
  const find = project.name === SDK_DEFAULT_PROJECT ? 'Default(ctx)' : `Find(ctx, ${JSON.stringify(project.name)})`
  return [
    'client, err := axernel.NewClientFromEnv()',
    CHECK,
    `project, err := client.Projects.${find}`,
    CHECK,
    '',
    '// One session per conversation or customer',
    'session, err := project.Sessions.Create(ctx, axernel.SessionParams{',
    `\tAgentID: ${JSON.stringify(agent.id)}, // ${agent.name}`,
    ...(session.name ? [`\tName: ${JSON.stringify(session.name)},`] : []),
    ...goCredentials(session.mcpCredentials),
    ...(session.computeProviderId ? [`\tComputeProviderID: ${JSON.stringify(session.computeProviderId)},`] : []),
    ...(session.computeIdleTimeoutMinutes !== undefined ? [`\tComputeIdleTimeoutMinutes: new(${session.computeIdleTimeoutMinutes}),`] : []),
    ...(session.checkpointEnabled === false ? ['\tDisableCheckpoints: true,'] : []),
    ...goAttachments(session.attachments, names),
    ...goBlock('Metadata', 'map[string]string', Object.entries(session.metadata ?? {}).map(([key, value]) => `${JSON.stringify(key)}: ${JSON.stringify(value)},`)),
    ...goBlock('Secrets', 'map[string]string', Object.keys(session.secrets ?? {}).map((key) => `${JSON.stringify(key)}: os.Getenv(${JSON.stringify(key)}),`)),
    '})',
    CHECK,
    'defer session.Close(ctx)',
    '',
    'run, err := session.Runs.Create(ctx, axernel.RunParams{',
    ...goInput(run.input),
    ...(run.timeoutMinutes ? [`\tTimeoutMinutes: ${run.timeoutMinutes},`] : []),
    ...goCredentials(run.mcpCredentials),
    ...goAttachments('data' in run.input ? run.input.attachments : undefined, names),
    '})',
    CHECK,
    'run, err = run.Wait(ctx)',
  ].join('\n')
}

function curl(path: string, headers: string[], body: unknown): string {
  return [
    `curl -X POST "$AXERNEL_URL${path}"`,
    ...['Authorization: Bearer $AXERNEL_API_TOKEN', 'Content-Type: application/json', ...headers].map((header) => `  -H "${header}"`),
    // A single quote inside a single-quoted shell string closes it, says the quote, and opens it again.
    `  -d '${JSON.stringify(body, null, 2).replace(/'/g, "'\\''")}'`,
  ].join(' \\\n')
}

function httpCode({ project, session, run }: AgentCall): string {
  const path = `/api/v1/projects/${project.id}/sessions`
  // A session secret's value never goes on screen: the code says where it goes.
  const secrets = session.secrets && Object.fromEntries(Object.keys(session.secrets).map((key) => [key, 'SECRET_VALUE']))
  return [
    '# 1. Start a session',
    curl(path, [], { ...session, ...(secrets ? { secrets } : {}) }),
    '',
    '# 2. Run it, with the session ID from step 1',
    curl(`${path}/SESSION_ID/runs`, ['Idempotency-Key: $(uuidgen)'], run),
  ].join('\n')
}

const CALL_CODE = { go: goCode, http: httpCode }

/** The two requests the console sends, as code that sends the same. */
export function callCode(call: AgentCall, language: Exclude<CodeLanguage, 'yaml'>): string {
  return CALL_CODE[language](call)
}

/** What the file needs that an agent names only by id. */
export type ManifestNames = { name: string; description: string; model: string; environment: string }

/** The agent as the file `axernel agent import` reads. Lists it leaves empty
 *  are left out. */
export function agentManifest({ name, description, model, environment }: ManifestNames, spec: AgentSpec): string {
  const filled = Object.fromEntries(Object.entries(spec).filter(([, value]) => !(Array.isArray(value) && value.length === 0)))
  return toYaml({ version: 'v1', name, ...(description ? { description } : {}), model, environment, spec: filled })
}

export function importCommand(projectId: string): string {
  return `axernel agent import --project ${projectId} --file agent.yaml`
}
