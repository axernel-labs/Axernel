import { SSEClientTransport } from '@modelcontextprotocol/sdk/client/sse.js'
import { StdioClientTransport } from '@modelcontextprotocol/sdk/client/stdio.js'
import { McpClient, type McpServerConfig, type Tool } from '@strands-agents/sdk'

import { interpolateCredential, type Environment } from './agent-config.js'
import type { RunRequest } from './protocol/request.js'

type DisconnectableMcpClient = Pick<McpClient, 'disconnect'>

export class McpInitializationError extends Error {
  readonly code: 'SUBMISSION_UNAVAILABLE' | 'INITIALIZATION_FAILED'

  constructor(
    code: 'SUBMISSION_UNAVAILABLE' | 'INITIALIZATION_FAILED',
    message: string,
    options?: ErrorOptions,
  ) {
    super(message, options)
    this.name = 'McpInitializationError'
    this.code = code
  }
}

export type ManagedMcp = {
  readonly clients: readonly McpClient[]
  readonly tools: readonly Tool[]
  readonly submissionTool: Tool
  readonly close: () => Promise<readonly Error[]>
}

export function buildMcpServerConfigs(
  request: RunRequest,
  environment: Environment,
): Record<string, McpServerConfig> {
  const configs: Record<string, McpServerConfig> = {
    submission: {
      command: request.submission.runtimeExecutable,
      args: ['submit', request.submission.supervisorUrl, request.runId],
      env: {},
      transport: 'stdio',
      continueOnError: false,
    },
  }

  for (const [name, server] of Object.entries(request.configuration.mcpServers)) {
    if (server.transport === 'stdio') {
      const env = Object.fromEntries(
        server.environmentVariables.map((variable) => {
          const value = environment[variable]
          if (value === undefined || value.length === 0) throw new Error('MCP credential is unavailable')
          return [variable, value]
        }),
      )
      configs[name] = {
        command: server.executable,
        args: [...server.args],
        env,
        transport: 'stdio',
        ...(server.workingDirectory === undefined ? {} : { cwd: server.workingDirectory }),
        ...(server.continueOnError === undefined ? {} : { continueOnError: server.continueOnError }),
      }
      continue
    }

    configs[name] = {
      url: server.url,
      transport: server.transport,
      ...(server.headers === undefined
        ? {}
        : {
            headers: Object.fromEntries(
              Object.entries(server.headers).map(([header, value]) => [
                header,
                interpolateCredential(value, environment),
              ]),
            ),
          }),
      ...(server.continueOnError === undefined ? {} : { continueOnError: server.continueOnError }),
    }
  }
  return configs
}

async function disconnectWithTimeout(client: DisconnectableMcpClient, timeoutMs: number): Promise<void> {
  let timer: NodeJS.Timeout | undefined
  try {
    await Promise.race([
      client.disconnect(),
      new Promise<never>((_resolve, reject) => {
        timer = setTimeout(() => reject(new Error('MCP client cleanup timed out')), timeoutMs)
      }),
    ])
  } finally {
    if (timer !== undefined) clearTimeout(timer)
  }
}

export function createMcpClientCloser(
  clients: readonly DisconnectableMcpClient[],
  timeoutMs = 5_000,
): () => Promise<readonly Error[]> {
  let closing: Promise<readonly Error[]> | undefined
  return async () => {
    closing ??= Promise.allSettled(
      clients.map(async (client) => disconnectWithTimeout(client, timeoutMs)),
    ).then((results) =>
      results.flatMap((result) =>
        result.status === 'fulfilled'
          ? []
          : [result.reason instanceof Error ? result.reason : new Error(String(result.reason))],
      ),
    )
    return closing
  }
}

function clientFromConfig(name: string, config: McpServerConfig): McpClient {
  const shared = {
    applicationName: name,
    applicationVersion: '0.1.0',
    prefix: name,
    continueOnError: config.continueOnError ?? false,
  }
  if (config.transport === 'stdio') {
    if (config.command === undefined) throw new Error('Stdio MCP is missing its executable')
    return new McpClient({
      ...shared,
      transport: new StdioClientTransport({
        command: config.command,
        ...(config.args === undefined ? {} : { args: config.args }),
        ...(config.env === undefined ? {} : { env: config.env }),
        ...(config.cwd === undefined ? {} : { cwd: config.cwd }),
      }),
    })
  }
  if (config.transport === 'sse') {
    if (config.url === undefined) throw new Error('SSE MCP is missing its URL')
    return new McpClient({
      ...shared,
      transport: new SSEClientTransport(new URL(config.url), {
        ...(config.headers === undefined ? {} : { requestInit: { headers: config.headers } }),
      }),
    })
  }
  if (config.url === undefined) throw new Error('HTTP MCP is missing its URL')
  return new McpClient({
    ...shared,
    url: config.url,
    ...(config.headers === undefined ? {} : { headers: config.headers }),
  })
}

export async function connectMcp(request: RunRequest, environment: Environment): Promise<ManagedMcp> {
  const configs = buildMcpServerConfigs(request, environment)
  const clients: McpClient[] = []
  const tools: Tool[] = []
  let submissionTool: Tool | undefined
  const close = createMcpClientCloser(clients)
  let activeName = 'configuration'

  try {
    for (const [name, config] of Object.entries(configs)) {
      activeName = name
      const client = clientFromConfig(name, config)
      clients.push(client)
      const discovered = await client.listTools()
      if (name === 'submission') {
        const trusted = discovered.filter((tool) => tool.name === 'submission_submit_response')
        if (trusted.length !== 1 || discovered.length !== 1)
          throw new Error('Submission MCP did not expose exactly one trusted submission tool')
        submissionTool = trusted[0]
      }
      tools.push(...discovered)
    }

    if (submissionTool === undefined)
      throw new Error('Submission MCP did not expose exactly one trusted submission tool')
    const trustedSubmissionTool = submissionTool
    if (tools.filter((tool) => tool.name === trustedSubmissionTool.name).length !== 1)
      throw new Error('An MCP tool name collides with the trusted submission tool')

    return { clients, tools, submissionTool: trustedSubmissionTool, close }
  } catch (error) {
    await close()
    throw new McpInitializationError(
      activeName === 'submission' ? 'SUBMISSION_UNAVAILABLE' : 'INITIALIZATION_FAILED',
      activeName === 'submission'
        ? 'The submission service is unavailable.'
        : 'An MCP service could not be initialized.',
      { cause: error },
    )
  }
}
