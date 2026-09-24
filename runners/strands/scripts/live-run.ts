import { spawn } from 'node:child_process'
import { constants } from 'node:fs'
import { access, mkdir, mkdtemp, readFile, stat } from 'node:fs/promises'
import { createServer, type IncomingMessage } from 'node:http'
import { tmpdir } from 'node:os'
import path from 'node:path'
import process from 'node:process'
import { randomUUID } from 'node:crypto'
import { Readable } from 'node:stream'
import { fileURLToPath } from 'node:url'

import { saveLiveAudit, validateLiveAudit } from './live-audit.js'
import { parseRunnerEvent } from '../src/protocol/events.js'
import type { RunRequest } from '../src/protocol/request.js'

type Options = {
  readonly workspace: string
  readonly task: string
  readonly gatewayUrl: string
  readonly model: string
  readonly runtimeExecutable: string
  readonly maxSteps: number
}

type Submission =
  | { readonly kind: 'result'; readonly value: { readonly summary: string; readonly tests: string } }
  | { readonly kind: 'needs_input'; readonly questions: readonly object[] }
  | { readonly kind: 'unable_to_complete'; readonly reason: string }

const help = `Usage:
  pnpm live:run --workspace <absolute-or-relative-path> --task <text>

Required environment:
  BIFROST_MODEL_KEY       model-only Bifrost virtual key
  BIFROST_MCP_KEY         MCP-only Bifrost virtual key
  AXERNEL_AGENT_RUNTIME   absolute path to the Go agent-runtime executable

Optional environment:
  BIFROST_URL             gateway root URL (default: http://127.0.0.1:8080)
  BIFROST_MODEL           model ID (default: openrouter/deepseek/deepseek-v4.1-flash)
  AXERNEL_MAX_STEPS       positive integer (default: 30)
`

function argument(args: readonly string[], name: string): string | undefined {
  const index = args.indexOf(name)
  return index < 0 ? undefined : args[index + 1]
}

function requiredEnvironment(name: string): string {
  const value = process.env[name]
  if (value === undefined || value.length === 0) throw new Error(`${name} is required`)
  return value
}

function parseOptions(args: readonly string[]): Options {
  if (args.includes('--help')) {
    process.stdout.write(help)
    process.exit(0)
  }
  const workspace = argument(args, '--workspace')
  const task = argument(args, '--task')
  if (workspace === undefined || task === undefined || task.trim().length === 0) throw new Error(help)
  const maxStepsText = process.env.AXERNEL_MAX_STEPS ?? '30'
  const maxSteps = Number(maxStepsText)
  if (!Number.isSafeInteger(maxSteps) || maxSteps <= 0)
    throw new Error('AXERNEL_MAX_STEPS must be a positive integer')
  return {
    workspace: path.resolve(workspace),
    task,
    gatewayUrl: (process.env.BIFROST_URL ?? 'http://127.0.0.1:8080').replace(/\/$/u, ''),
    model: process.env.BIFROST_MODEL ?? 'openrouter/deepseek/deepseek-v4.1-flash',
    runtimeExecutable: path.resolve(requiredEnvironment('AXERNEL_AGENT_RUNTIME')),
    maxSteps,
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function parseSubmission(value: unknown): { readonly submission?: Submission; readonly errors: string[] } {
  if (!isRecord(value) || typeof value.kind !== 'string') return { errors: ['submission must have a kind'] }
  if (value.kind === 'result') {
    if (
      !isRecord(value.value) ||
      typeof value.value.summary !== 'string' ||
      typeof value.value.tests !== 'string'
    )
      return { errors: ['result.value must contain string summary and tests fields'] }
    return {
      submission: { kind: 'result', value: { summary: value.value.summary, tests: value.value.tests } },
      errors: [],
    }
  }
  if (value.kind === 'needs_input') {
    if (!Array.isArray(value.questions) || value.questions.length === 0)
      return { errors: ['needs_input must contain at least one question'] }
    return { submission: { kind: 'needs_input', questions: value.questions.filter(isRecord) }, errors: [] }
  }
  if (value.kind === 'unable_to_complete') {
    if (typeof value.reason !== 'string' || value.reason.trim().length === 0)
      return { errors: ['unable_to_complete must contain a reason'] }
    return { submission: { kind: 'unable_to_complete', reason: value.reason }, errors: [] }
  }
  return { errors: ['unsupported submission kind'] }
}

async function readJson(request: IncomingMessage): Promise<unknown> {
  const chunks: Buffer[] = []
  let size = 0
  for await (const chunk of request) {
    const bytes = Buffer.from(chunk as Uint8Array)
    size += bytes.length
    if (size > 1024 * 1024) throw new Error('submission is too large')
    chunks.push(bytes)
  }
  return JSON.parse(Buffer.concat(chunks).toString('utf8')) as unknown
}

async function main(): Promise<number> {
  const options = parseOptions(process.argv.slice(2))
  requiredEnvironment('BIFROST_MODEL_KEY')
  requiredEnvironment('BIFROST_MCP_KEY')
  const workspace = await stat(options.workspace)
  if (!workspace.isDirectory()) throw new Error('workspace must be a directory')
  await access(options.runtimeExecutable, constants.X_OK)
  const packageRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
  const runner = path.join(packageRoot, 'dist', 'main.js')
  await access(runner, constants.R_OK)

  const runId = `live-${randomUUID()}`
  const runRoot = await mkdtemp(path.join(tmpdir(), 'axernel-live-run-'))
  const sessionDirectory = path.join(runRoot, 'sessions')
  const artifactDirectory = path.join(runRoot, 'artifacts')
  const auditPath = path.join(runRoot, 'audit.ndjson')
  await Promise.all([
    mkdir(sessionDirectory, { recursive: true }),
    mkdir(artifactDirectory, { recursive: true }),
  ])

  const outputSchema: RunRequest['configuration']['outputSchema'] = {
    type: 'object',
    properties: { summary: { type: 'string' }, tests: { type: 'string' } },
    required: ['summary', 'tests'],
    additionalProperties: false,
  }
  const submissions: Submission[] = []
  let attempts = 0
  const server = createServer((request, response) => {
    void (async () => {
      if (request.method === 'GET' && request.url?.endsWith('/submissions')) {
        response.setHeader('content-type', 'application/json')
        response.end(JSON.stringify({ submissions: [], maxAttempts: 20, outputSchema }))
        return
      }
      if (request.method === 'POST' && request.url?.endsWith('/submissions')) {
        attempts += 1
        const parsed = parseSubmission(await readJson(request))
        const accepted = parsed.submission !== undefined
        if (parsed.submission !== undefined) submissions.push(parsed.submission)
        response.setHeader('content-type', 'application/json')
        response.end(JSON.stringify({ accepted, attempt: attempts, errors: parsed.errors }))
        return
      }
      response.writeHead(404).end()
    })().catch(() => response.writeHead(500).end())
  })
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  const address = server.address()
  if (address === null || typeof address === 'string') throw new Error('local supervisor did not bind')

  const runRequest: RunRequest = {
    protocolVersion: 2,
    runId,
    sessionDirectory,
    workingDirectory: options.workspace,
    secretEnvironmentVariables: [],
    configuration: {
      instructions:
        'Complete the user task in the working directory. Use the configured MCP gateway when the task requires external context. Run relevant checks. When finished, call submission_submit_response with kind result and string summary and tests fields. If blocked on user information, submit needs_input. If the task cannot be completed, submit unable_to_complete with a concrete reason.',
      outputSchema,
      mcpServers: {
        bifrost: {
          transport: 'streamable-http',
          url: `${options.gatewayUrl}/mcp`,
          headers: { 'x-bf-vk': '${BIFROST_MCP_KEY}' },
          continueOnError: false,
        },
      },
    },
    submission: {
      runtimeExecutable: options.runtimeExecutable,
      supervisorUrl: `http://127.0.0.1:${address.port}`,
    },
    artifacts: { directory: artifactDirectory, requirements: [] },
    input: { data: { task: options.task } },
    model: {
      baseUrl: `${options.gatewayUrl}/v1`,
      modelId: options.model,
      apiKeyEnvironmentVariable: 'BIFROST_MODEL_KEY',
      maxOutputTokens: 8192,
    },
    limits: { maxSteps: options.maxSteps },
  }

  process.stderr.write(`Run: ${runId}\nState: ${runRoot}\nAudit: ${auditPath}\n`)
  const child = spawn(process.execPath, [runner], {
    cwd: packageRoot,
    env: process.env,
    stdio: ['pipe', 'pipe', 'pipe', 'pipe'],
  })
  const auditChannel = child.stdio[3]
  if (!(auditChannel instanceof Readable)) {
    child.kill()
    throw new Error('Runner audit channel is unavailable')
  }
  const auditCopy = saveLiveAudit(auditChannel, auditPath).then(
    () => false,
    () => true,
  )
  child.stdin.end(JSON.stringify(runRequest))
  const stdout: Buffer[] = []
  child.stdout.on('data', (chunk: Buffer) => {
    stdout.push(chunk)
    process.stdout.write(chunk)
  })
  child.stderr.pipe(process.stderr)
  const forwardSignal = () => child.kill('SIGTERM')
  process.once('SIGINT', forwardSignal)
  process.once('SIGTERM', forwardSignal)
  const exit = await new Promise<{ readonly code: number | null; readonly signal: NodeJS.Signals | null }>(
    (resolve, reject) => {
      child.once('error', reject)
      child.once('close', (code, signal) => resolve({ code, signal }))
    },
  )
  process.removeListener('SIGINT', forwardSignal)
  process.removeListener('SIGTERM', forwardSignal)
  const auditCopyFailed = await auditCopy
  await new Promise<void>((resolve, reject) =>
    server.close((error) => (error === undefined ? resolve() : reject(error))),
  )
  if (auditCopyFailed) throw new Error('Audit capture failed')

  const lines = Buffer.concat(stdout).toString('utf8').trim().split('\n').filter(Boolean)
  const terminalLine = lines.at(-1)
  const terminal =
    terminalLine === undefined ? undefined : parseRunnerEvent(JSON.parse(terminalLine) as unknown)
  process.stderr.write(`\nAccepted submission:\n${JSON.stringify(submissions.at(-1) ?? null, null, 2)}\n`)
  if (exit.code !== 0) return exit.code ?? 1
  if (terminal === undefined || !terminal.success || terminal.data.type !== 'execution.finished') return 1

  const audit = validateLiveAudit(await readFile(auditPath, 'utf8'), runId, [
    requiredEnvironment('BIFROST_MODEL_KEY'),
    requiredEnvironment('BIFROST_MCP_KEY'),
  ])
  process.stderr.write(
    `Audit validated: ${audit.recordCount} records, ${audit.toolCallCount} tool calls (${audit.toolNames.join(', ')})\n`,
  )
  if (!audit.toolNames.includes('submission_submit_response')) return 1
  return exit.code
}

main()
  .then((code) => {
    process.exitCode = code
  })
  .catch((error: unknown) => {
    process.stderr.write(`${error instanceof Error ? error.message : 'Live run failed'}\n`)
    process.exitCode = 1
  })
