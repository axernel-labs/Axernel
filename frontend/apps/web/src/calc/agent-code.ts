import type { Agent, AgentSpec } from '@/api/agents'
import type { CreateRunRequest } from '@/api/runs'
import type { CreateSessionRequest } from '@/api/sessions'
import { skeleton } from './contract-schema'
import { toYaml } from './yaml'

export type CallLanguage = 'python' | 'typescript' | 'go' | 'http'

/** What a call can be written in, in the order the console offers them. */
export const CALL_LANGUAGES: { value: CallLanguage; label: string }[] = [
  { value: 'python', label: 'Python' },
  { value: 'typescript', label: 'TypeScript' },
  { value: 'go', label: 'Go' },
  { value: 'http', label: 'HTTP' },
]

export const INSTALL_COMMANDS: Record<Exclude<CallLanguage, 'http'>, string> = {
  python: 'pip install axernel',
  typescript: 'npm install axernel',
  go: 'go get github.com/axernel-labs/axernel/sdk/go',
}

/** Where each SDK says how to install it. */
export const SDK_DOCS: Record<Exclude<CallLanguage, 'http'>, { name: string; url: string }> = {
  python: { name: 'Python SDK', url: 'https://github.com/axernel-labs/Axernel/tree/main/sdk/python#installation' },
  typescript: { name: 'TypeScript SDK', url: 'https://github.com/axernel-labs/Axernel/tree/main/sdk/typescript#installation' },
  go: { name: 'Go SDK', url: 'https://pkg.go.dev/github.com/axernel-labs/axernel/sdk/go' },
}

/** Where the SDKs look when no project is named. */
export const SDK_DEFAULT_PROJECT = 'Default'

export type AgentCall = {
  project: { id: string; name: string }
  agent: { id: string; name: string; currentVersion?: Agent['currentVersion'] }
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

/** The lines of a list or an object, indented between its brackets. Nothing when there are none. */
function block(open: string, lines: string[], close: string, indent: string): string[] {
  return lines.length === 0 ? [] : [open, ...lines.map((line) => indent + line), close]
}

function runData({ input }: CreateRunRequest): unknown {
  return 'data' in input ? input.data : null
}

function runAttachments({ input }: CreateRunRequest): CreateSessionRequest['attachments'] {
  return 'data' in input ? input.attachments : undefined
}

function pythonValue(value: unknown): string {
  if (value === null) return 'None'
  if (typeof value === 'boolean') return value ? 'True' : 'False'
  if (Array.isArray(value)) return `[${value.map(pythonValue).join(', ')}]`
  if (typeof value === 'object') return `{${Object.entries(value as object).map(([key, child]) => `${JSON.stringify(key)}: ${pythonValue(child)}`).join(', ')}}`
  return JSON.stringify(value)
}

function pythonInput(data: unknown): string[] {
  const fields = typeof data === 'object' && data !== null && !Array.isArray(data) ? Object.entries(data) : []
  if (fields.length === 0) return [`input=${pythonValue(data)},`]
  return block('input={', fields.map(([key, value]) => `${JSON.stringify(key)}: ${pythonValue(value)},`), '},', '    ')
}

function pythonCredentials(credentials: CreateSessionRequest['mcpCredentials'] = []): string[] {
  const lines = credentials.map(({ connectionName, authorizationId }) => `MCPCredentials(connection_name=${JSON.stringify(connectionName)}, authorization_id=${JSON.stringify(authorizationId)}),`)
  return block('mcp_credentials=[', lines, '],', '    ')
}

function pythonAttachments(attachments: CreateSessionRequest['attachments'] = [], names: Record<string, string>): string[] {
  const lines = attachments.map(({ fileId, description }) => {
    const comment = names[fileId] ? `  # ${names[fileId]}` : ''
    return `Attachment(file_id=${JSON.stringify(fileId)}${description ? `, description=${JSON.stringify(description)}` : ''}),${comment}`
  })
  return block('attachments=[', lines, '],', '    ')
}

function publishesArtifacts(agent: AgentCall['agent']): boolean {
  const spec = agent.currentVersion?.spec
  if (!spec) return false

  return spec.dynamicArtifacts !== undefined || spec.artifacts.length > 0
}

function pythonArtifacts(agent: AgentCall['agent']): string[] {
  if (!publishesArtifacts(agent)) return []

  return [
    '',
    'for artifact in finished.artifacts:',
    '    print(artifact.name, artifact.id)',
    '',
  ]
}

function pythonCode({ project, agent, session, run, names = {} }: AgentCall): string {
  const find = project.name === SDK_DEFAULT_PROJECT ? 'default()' : `find(${JSON.stringify(project.name)})`
  const secrets = Object.keys(session.secrets ?? {})
  const attaches = !!session.attachments?.length || !!runAttachments(run)?.length
  const authorizes = !!session.mcpCredentials?.length || !!run.mcpCredentials?.length
  const imports = [...(attaches ? ['Attachment'] : []), 'Axernel', ...(authorizes ? ['MCPCredentials'] : []), 'SessionParams']

  const sessionParams = [
    `# ${agent.name}`,
    `agent_id=${JSON.stringify(agent.id)},`,
    ...(session.name ? [`name=${JSON.stringify(session.name)},`] : []),
    ...pythonCredentials(session.mcpCredentials),
    ...(session.computeProviderId ? [`compute_provider_id=${JSON.stringify(session.computeProviderId)},`] : []),
    ...(session.computeIdleTimeoutMinutes !== undefined ? [`compute_idle_timeout_minutes=${session.computeIdleTimeoutMinutes},`] : []),
    ...(session.checkpointEnabled === false ? ['checkpoint_enabled=False,'] : []),
    ...pythonAttachments(session.attachments, names),
    ...block('metadata={', Object.entries(session.metadata ?? {}).map(([key, value]) => `${JSON.stringify(key)}: ${JSON.stringify(value)},`), '},', '    '),
    ...block('secrets={', secrets.map((key) => `${JSON.stringify(key)}: os.environ[${JSON.stringify(key)}],`), '},', '    '),
  ]
  const runParams = [
    ...pythonInput(runData(run)),
    ...(run.timeoutMinutes ? [`timeout_minutes=${run.timeoutMinutes},`] : []),
    ...pythonCredentials(run.mcpCredentials),
    ...pythonAttachments(runAttachments(run), names),
  ]
  const body = [
    `project = client.projects.${find}`,
    '',
    '# One session per conversation or customer',
    ...block('session = project.sessions.create(SessionParams(', sessionParams, '))', '    '),
    '',
    ...block('run = session.runs.create(', runParams, ')', '    '),
    '',
    'finished = run.wait()',
    ...pythonArtifacts(agent),
    'session.close()',
  ]
  return [
    ...(secrets.length > 0 ? ['import os', ''] : []),
    `from axernel import ${imports.join(', ')}`,
    '',
    'with Axernel() as client:',
    ...body.map((line) => line && `    ${line}`),
  ].join('\n')
}

function typescriptKey(key: string): string {
  return /^[A-Za-z_$][\w$]*$/.test(key) ? key : JSON.stringify(key)
}

function typescriptValue(value: unknown): string {
  if (Array.isArray(value)) return `[${value.map(typescriptValue).join(', ')}]`
  if (typeof value === 'object' && value !== null) {
    const entries = Object.entries(value).map(([key, child]) => `${typescriptKey(key)}: ${typescriptValue(child)}`)
    return entries.length === 0 ? '{}' : `{ ${entries.join(', ')} }`
  }
  return JSON.stringify(value)
}

function typescriptInput(data: unknown): string[] {
  const fields = typeof data === 'object' && data !== null && !Array.isArray(data) ? Object.entries(data) : []
  if (fields.length === 0) return [`input: ${typescriptValue(data)},`]
  return block('input: {', fields.map(([key, value]) => `${typescriptKey(key)}: ${typescriptValue(value)},`), '},', '  ')
}

function typescriptCredentials(credentials: CreateSessionRequest['mcpCredentials'] = []): string[] {
  return block('mcpCredentials: [', credentials.map(({ connectionName, authorizationId }) => `${typescriptValue({ connectionName, authorizationId })},`), '],', '  ')
}

function typescriptAttachments(attachments: CreateSessionRequest['attachments'] = [], names: Record<string, string>): string[] {
  const lines = attachments.map(({ fileId, description }) => {
    const comment = names[fileId] ? ` // ${names[fileId]}` : ''
    return `${typescriptValue({ fileId, ...(description ? { description } : {}) })},${comment}`
  })
  return block('attachments: [', lines, '],', '  ')
}

function typescriptArtifacts(agent: AgentCall['agent']): string[] {
  if (!publishesArtifacts(agent)) return []

  return [
    '',
    'for (const artifact of finished.artifacts) {',
    '  console.log(artifact.name, artifact.id);',
    '}',
    '',
  ]
}

function typescriptCode({ project, agent, session, run, names = {} }: AgentCall): string {
  const find = project.name === SDK_DEFAULT_PROJECT ? 'default()' : `find(${JSON.stringify(project.name)})`
  const sessionParams = [
    `agentId: ${JSON.stringify(agent.id)}, // ${agent.name}`,
    ...(session.name ? [`name: ${JSON.stringify(session.name)},`] : []),
    ...typescriptCredentials(session.mcpCredentials),
    ...(session.computeProviderId ? [`computeProviderId: ${JSON.stringify(session.computeProviderId)},`] : []),
    ...(session.computeIdleTimeoutMinutes !== undefined ? [`computeIdleTimeoutMinutes: ${session.computeIdleTimeoutMinutes},`] : []),
    ...(session.checkpointEnabled === false ? ['checkpointEnabled: false,'] : []),
    ...typescriptAttachments(session.attachments, names),
    ...block('metadata: {', Object.entries(session.metadata ?? {}).map(([key, value]) => `${typescriptKey(key)}: ${JSON.stringify(value)},`), '},', '  '),
    ...block('secrets: {', Object.keys(session.secrets ?? {}).map((key) => `${typescriptKey(key)}: process.env.${key}!,`), '},', '  '),
  ]
  const runParams = [
    ...typescriptInput(runData(run)),
    ...(run.timeoutMinutes ? [`timeoutMinutes: ${run.timeoutMinutes},`] : []),
    ...typescriptCredentials(run.mcpCredentials),
    ...typescriptAttachments(runAttachments(run), names),
  ]
  return [
    'import { Axernel } from "axernel";',
    '',
    'const client = new Axernel();',
    `const project = await client.projects.${find};`,
    '',
    '// One session per conversation or customer',
    ...block('const session = await project.sessions.create({', sessionParams, '});', '  '),
    '',
    ...block('const run = await session.runs.create({', runParams, '});', '  '),
    '',
    'const finished = await run.wait();',
    ...typescriptArtifacts(agent),
    'await session.close();',
  ].join('\n')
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

function goInput(data: unknown): string[] {
  if (typeof data !== 'object' || data === null || Array.isArray(data)) return [`\tInput: ${goValue(data)},`]
  const entries = Object.entries(data)
  if (entries.length === 0) return ['\tInput: map[string]any{},']
  return goBlock('Input', 'map[string]any', entries.map(([key, value]) => `${JSON.stringify(key)}: ${goValue(value)},`))
}

function goArtifacts(agent: AgentCall['agent']): string[] {
  if (!publishesArtifacts(agent)) return []

  return [
    CHECK,
    '',
    'for _, artifact := range run.Artifacts {',
    '\tfmt.Println(artifact.Name, artifact.ID)',
    '}',
  ]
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
    ...goInput(runData(run)),
    ...(run.timeoutMinutes ? [`\tTimeoutMinutes: ${run.timeoutMinutes},`] : []),
    ...goCredentials(run.mcpCredentials),
    ...goAttachments(runAttachments(run), names),
    '})',
    CHECK,
    'run, err = run.Wait(ctx)',
    ...goArtifacts(agent),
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

const CALL_CODE: Record<CallLanguage, (call: AgentCall) => string> = { python: pythonCode, typescript: typescriptCode, go: goCode, http: httpCode }

/** The two requests the console sends, as code that sends the same. */
export function callCode(call: AgentCall, language: CallLanguage): string {
  return CALL_CODE[language](call)
}

/** What the file needs that an agent names only by id. */
export type ManifestNames = { name: string; description: string; model: string; environment: string }

export function agentManifest({ name, description, model, environment }: ManifestNames, spec: AgentSpec): string {
  const filled = Object.fromEntries(
    Object.entries(spec).filter(([key, value]) => key === 'builtinTools' || !Array.isArray(value) || value.length > 0),
  )
  return toYaml({ version: 'v1', name, ...(description ? { description } : {}), model, environment, spec: filled })
}

export function importCommand(projectId: string): string {
  return `axernel agent import --project ${projectId} --file agent.yaml`
}
