import { execFile, spawn } from 'node:child_process'
import { cp, mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { createServer, type IncomingMessage, type ServerResponse } from 'node:http'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { promisify } from 'node:util'

import { afterAll, beforeAll, describe, expect, it } from 'vitest'

import { parseAuditRecord, type AuditRecord } from '../src/protocol/audit.js'
import type { RunnerEvent } from '../src/protocol/events.js'
import { parseRunnerEvent } from '../src/protocol/events.js'
import type { RunRequest } from '../src/protocol/request.js'
import { freshRequest } from './fixtures.js'

const executeFile = promisify(execFile)
let runnerExecutable: string

async function body(request: IncomingMessage): Promise<Record<string, unknown>> {
  const chunks: Buffer[] = []
  for await (const chunk of request) chunks.push(Buffer.from(chunk as Uint8Array))
  return JSON.parse(Buffer.concat(chunks).toString('utf8')) as Record<string, unknown>
}

function toolStream(response: ServerResponse, name: string, id: string, input: object): void {
  response.writeHead(200, { 'content-type': 'text/event-stream' })
  const chunk = (value: object) => response.write(`data: ${JSON.stringify(value)}\n\n`)
  chunk({
    id: 'chatcmpl-local',
    object: 'chat.completion.chunk',
    created: 1,
    model: 'test/model',
    choices: [
      {
        index: 0,
        delta: {
          role: 'assistant',
          tool_calls: [
            {
              index: 0,
              id,
              type: 'function',
              function: { name, arguments: JSON.stringify(input) },
            },
          ],
        },
        finish_reason: null,
      },
    ],
  })
  chunk({
    id: 'chatcmpl-local',
    object: 'chat.completion.chunk',
    created: 1,
    model: 'test/model',
    choices: [{ index: 0, delta: {}, finish_reason: 'tool_calls' }],
  })
  chunk({
    id: 'chatcmpl-local',
    object: 'chat.completion.chunk',
    created: 1,
    model: 'test/model',
    choices: [],
    usage: { prompt_tokens: 1, completion_tokens: 1, total_tokens: 2 },
  })
  response.end('data: [DONE]\n\n')
}

async function runChild(
  request: RunRequest,
  environment: NodeJS.ProcessEnv,
  signalAfterStart?: NodeJS.Signals,
  closeAuditAfterStart = false,
) {
  const child = spawn(runnerExecutable, [], {
    cwd: path.resolve('.'),
    env: environment,
    stdio: ['pipe', 'pipe', 'pipe', 'pipe'],
  })
  child.stdin.end(JSON.stringify(request))
  const stdout: Buffer[] = []
  const stderr: Buffer[] = []
  const audit: Buffer[] = []
  child.stdio[3]?.on('data', (chunk: Buffer) => audit.push(chunk))
  let signalled = false
  let auditClosed = false
  child.stdout.on('data', (chunk: Buffer) => {
    stdout.push(chunk)
    if (
      closeAuditAfterStart &&
      !auditClosed &&
      Buffer.concat(stdout).includes(Buffer.from('"type":"execution.started"'))
    ) {
      auditClosed = true
      child.stdio[3]?.destroy()
    }
    if (
      signalAfterStart !== undefined &&
      !signalled &&
      Buffer.concat(stdout).includes(Buffer.from('"type":"execution.started"'))
    ) {
      signalled = true
      setTimeout(() => child.kill(signalAfterStart), 100)
    }
  })
  child.stderr.on('data', (chunk: Buffer) => stderr.push(chunk))
  const exit = await new Promise<{ readonly code: number | null; readonly signal: NodeJS.Signals | null }>(
    (resolve, reject) => {
      child.once('error', reject)
      child.once('close', (code, signal) => resolve({ code, signal }))
    },
  )
  const events = Buffer.concat(stdout)
    .toString('utf8')
    .trim()
    .split('\n')
    .filter((line) => line.length > 0)
    .map((line) => {
      const parsed = parseRunnerEvent(JSON.parse(line) as unknown)
      if (!parsed.success) throw parsed.error
      return parsed.data
    })
  const auditRecords = Buffer.concat(audit)
    .toString('utf8')
    .trim()
    .split('\n')
    .filter((line) => line.length > 0)
    .map((line) => {
      const parsed = parseAuditRecord(JSON.parse(line) as unknown)
      if (!parsed.success) throw parsed.error
      return parsed.data
    })
  return {
    exitCode: exit.code,
    exitSignal: exit.signal,
    events,
    auditRecords,
    stderr: Buffer.concat(stderr).toString('utf8'),
  }
}

describe('compiled standalone runner', () => {
  let root: string
  let binary: string
  let endpoint: string
  let sessionDirectory: string
  let workspaceDirectory: string
  let closeServer = () => Promise.resolve()
  const attempts = new Map<string, number>()
  const modelCalls = new Map<string, number>()
  const observedModelMessages: string[] = []

  beforeAll(async () => {
    root = await mkdtemp(path.join(tmpdir(), 'axernel-standalone-'))
    binary = path.join(root, 'agent-runtime')
    runnerExecutable = path.join(root, 'axernel-strands-runner')
    sessionDirectory = path.join(root, 'sessions')
    workspaceDirectory = path.join(root, 'workspace')
    await mkdir(workspaceDirectory, { recursive: true })
    await Promise.all([
      executeFile('pnpm', ['build:executable'], {
        cwd: path.resolve('.'),
        env: { ...process.env, AXERNEL_BUILD_OUTFILE: runnerExecutable },
      }),
      executeFile('go', ['build', '-o', binary, './cmd/agent-runtime'], {
        cwd: path.resolve('../../../../stackdome/stackdome-org/agentexecution'),
      }),
    ])

    const server = createServer((request, response) => {
      void (async () => {
        if (request.method === 'GET' && request.url?.endsWith('/submissions')) {
          response.setHeader('content-type', 'application/json')
          response.end(
            JSON.stringify({
              submissions: [],
              maxAttempts: 20,
              outputSchema: freshRequest.configuration.outputSchema,
            }),
          )
          return
        }
        if (request.method === 'POST' && request.url?.endsWith('/submissions')) {
          const runId = request.url.split('/').at(-2) ?? 'missing'
          const input = await body(request)
          const attempt = (attempts.get(runId) ?? 0) + 1
          attempts.set(runId, attempt)
          const outcome = input.kind
          const artifact = path.join(workspaceDirectory, 'artifacts', runId, 'report.txt')
          const artifactExists = await readFile(artifact, 'utf8').then(
            () => true,
            () => false,
          )
          const accepted = outcome !== 'result' || artifactExists || runId !== 'artifact-run'
          response.setHeader('content-type', 'application/json')
          response.end(
            JSON.stringify({
              accepted,
              attempt,
              errors: accepted ? [] : ['required artifact "report" is missing'],
            }),
          )
          return
        }
        if (request.method === 'POST' && request.url === '/v1/chat/completions') {
          const input = await body(request)
          const serialized = JSON.stringify(input.messages)
          observedModelMessages.push(serialized)
          const lastUser = [...((input.messages as object[]) ?? [])]
            .reverse()
            .find((message) => (message as { role?: string }).role === 'user')
          const prompt = JSON.stringify(lastUser)
          if (prompt.includes('hang-task')) return
          const task = serialized.includes('skill-task')
            ? 'skill'
            : prompt.includes('artifact-task')
              ? 'artifact'
              : prompt.includes('toRunId')
                ? 'reply'
                : 'question'
          const call = (modelCalls.get(task) ?? 0) + 1
          modelCalls.set(task, call)
          if (task === 'artifact' && call === 1) {
            toolStream(response, 'submission_submit_response', 'submit-rejected', {
              kind: 'result',
              value: { summary: 'artifact ready local-test-key' },
            })
            return
          }
          if (task === 'artifact' && call === 2) {
            toolStream(response, 'write', 'write-artifact', {
              path: path.join(workspaceDirectory, 'artifacts', 'artifact-run', 'report.txt'),
              content: 'qualified artifact\n',
            })
            return
          }
          if (task === 'skill' && call === 1) {
            toolStream(response, 'skills', 'activate-review', { skill_name: 'review' })
            return
          }
          if (task === 'question') {
            toolStream(response, 'submission_submit_response', 'submit-question', {
              kind: 'needs_input',
              questions: [{ id: 'answer', prompt: 'What is the answer?' }],
            })
            return
          }
          toolStream(response, 'submission_submit_response', `submit-${task}-${call}`, {
            kind: 'result',
            value: { summary: task === 'reply' ? 'continued' : 'artifact ready' },
          })
          return
        }
        response.writeHead(404).end()
      })().catch((error: unknown) => {
        response.writeHead(500).end(String(error))
      })
    })
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    const address = server.address()
    if (address === null || typeof address === 'string') throw new Error('Fixture server did not bind')
    endpoint = `http://127.0.0.1:${address.port}`
    closeServer = () =>
      new Promise<void>((resolve, reject) =>
        server.close((error) => (error === undefined ? resolve() : reject(error))),
      )
  }, 120_000)

  afterAll(async () => {
    await closeServer()
    if (root) await rm(root, { recursive: true, force: true })
  })

  function request(runId: string, input: RunRequest['input'], sessionId?: string): RunRequest {
    const artifactDirectory = path.join(workspaceDirectory, 'artifacts', runId)
    return {
      ...freshRequest,
      runId,
      sessionDirectory,
      ...(sessionId === undefined ? {} : { sessionId }),
      workingDirectory: workspaceDirectory,
      submission: { runtimeExecutable: binary, supervisorUrl: endpoint },
      artifacts: {
        directory: artifactDirectory,
        requirements:
          runId === 'artifact-run'
            ? [{ name: 'report', fileName: 'report.txt', mediaType: 'text/plain', required: true }]
            : [],
      },
      input,
      model: {
        baseUrl: `${endpoint}/v1`,
        modelId: 'test/model',
        apiKeyEnvironmentVariable: 'LOCAL_MODEL_KEY',
        maxOutputTokens: 1024,
      },
      limits: { maxSteps: 8 },
    }
  }

  it('fails before reading a request when the audit channel is missing', async () => {
    const child = spawn(runnerExecutable, [], {
      cwd: path.resolve('.'),
      env: process.env,
      stdio: ['pipe', 'pipe', 'pipe'],
    })
    child.stdin.end()
    const stdout: Buffer[] = []
    const stderr: Buffer[] = []
    child.stdout.on('data', (chunk: Buffer) => stdout.push(chunk))
    child.stderr.on('data', (chunk: Buffer) => stderr.push(chunk))

    const exitCode = await new Promise<number | null>((resolve, reject) => {
      child.once('error', reject)
      child.once('close', resolve)
    })

    expect(exitCode).toBe(1)
    expect(Buffer.concat(stdout).toString('utf8')).toBe('')
    expect(Buffer.concat(stderr).toString('utf8')).toBe('Runner process failed.\n')
  })

  it('activates a selected skill in the compiled runner', async () => {
    const skillDirectory = path.join(root, 'skills', 'review')
    await mkdir(skillDirectory, { recursive: true })
    await writeFile(
      path.join(skillDirectory, 'SKILL.md'),
      '---\nname: review\ndescription: Reviews code.\n---\nFollow the PACKAGED_SKILL_MARKER.',
    )
    const base = request('skill-run', { data: { task: 'skill-task' } })
    const result = await runChild(
      { ...base, configuration: { ...base.configuration, skills: [skillDirectory] } },
      { ...process.env, LOCAL_MODEL_KEY: 'local-test-key' },
    )

    expect(result.exitCode, result.stderr).toBe(0)
    expect(result.events).toContainEqual(
      expect.objectContaining({ type: 'tool.started', toolName: 'skills' }),
    )
    expect(result.events.at(-1)).toMatchObject({ type: 'execution.finished', status: 'completed' })
    expect(observedModelMessages.at(-1)).toContain('PACKAGED_SKILL_MARKER')
  })

  it('repairs artifacts, resumes in new processes, and completes a needs-input reply', async () => {
    await mkdir(path.join(workspaceDirectory, 'artifacts', 'artifact-run'), { recursive: true })
    const environment = { ...process.env, LOCAL_MODEL_KEY: 'local-test-key' }
    const artifact = await runChild(request('artifact-run', { data: { task: 'artifact-task' } }), environment)
    expect(artifact.exitCode, artifact.stderr).toBe(0)
    const submissionInput = artifact.auditRecords.find(
      (record): record is Extract<AuditRecord, { type: 'tool.input' }> =>
        record.type === 'tool.input' && record.toolCallId === 'submit-rejected',
    )
    expect(submissionInput).toMatchObject({
      runId: 'artifact-run',
      toolName: 'submission_submit_response',
      payload: { truncated: false },
    })
    expect(submissionInput?.payload.text).toContain('artifact ready [REDACTED]')
    expect(artifact.auditRecords).toContainEqual(
      expect.objectContaining({
        type: 'tool.output',
        toolCallId: 'submit-rejected',
        toolName: 'submission_submit_response',
      }),
    )
    expect(
      artifact.auditRecords.some((record) => record.type === 'tool.input' && record.toolName === 'write'),
    ).toBe(true)
    expect(JSON.stringify(artifact.auditRecords)).not.toContain('local-test-key')
    expect(attempts.get('artifact-run')).toBe(2)
    expect(
      await readFile(path.join(workspaceDirectory, 'artifacts', 'artifact-run', 'report.txt'), 'utf8'),
    ).toBe('qualified artifact\n')
    const artifactFinished = artifact.events.at(-1)
    expect(artifactFinished).toMatchObject({ type: 'execution.finished', status: 'completed' })
    const artifactSession = (artifactFinished as Extract<RunnerEvent, { status: 'completed' }>).sessionId

    const relocatedSessions = path.join(root, 'relocated-sessions')
    const relocatedWorkspace = path.join(root, 'relocated-workspace')
    await mkdir(relocatedSessions, { recursive: true })
    await cp(path.join(sessionDirectory, artifactSession), path.join(relocatedSessions, artifactSession), {
      recursive: true,
    })
    await cp(workspaceDirectory, relocatedWorkspace, { recursive: true })
    await rm(sessionDirectory, { recursive: true })
    await rm(workspaceDirectory, { recursive: true })
    sessionDirectory = relocatedSessions
    workspaceDirectory = relocatedWorkspace

    const question = await runChild(
      request('question-run', { data: { task: 'question-task' } }, artifactSession),
      environment,
    )
    expect(question.exitCode, question.stderr).toBe(0)
    expect(question.events.at(-1)).toMatchObject({
      type: 'execution.finished',
      status: 'needs_input',
      sessionId: artifactSession,
    })

    const reply = await runChild(
      request(
        'reply-run',
        { reply: { toRunId: 'question-run', answers: [{ questionId: 'answer', value: '42' }] } },
        artifactSession,
      ),
      environment,
    )
    expect(reply.exitCode, reply.stderr).toBe(0)
    expect(reply.events.at(-1)).toMatchObject({
      type: 'execution.finished',
      status: 'completed',
      sessionId: artifactSession,
    })
    expect(observedModelMessages.at(-1)).toContain('artifact-task')
    expect(observedModelMessages.at(-1)).toContain('question-task')
    expect(observedModelMessages.at(-1)).toContain('toRunId')
  }, 120_000)

  it('reports missing resume state and an unavailable submission process with typed failures', async () => {
    const environment = { ...process.env, LOCAL_MODEL_KEY: 'local-test-key' }
    const missingResume = await runChild(
      request('missing-resume-run', { data: { task: 'never starts' } }, 'missing-session'),
      environment,
    )
    expect(missingResume.exitCode).toBe(1)
    expect(missingResume.events.at(-1)).toMatchObject({
      type: 'execution.finished',
      status: 'failed',
      error: { code: 'SESSION_NOT_FOUND' },
    })

    const unavailableRequest = request('unavailable-run', { data: { task: 'never reaches model' } })
    const unavailable = await runChild(
      {
        ...unavailableRequest,
        submission: { ...unavailableRequest.submission, runtimeExecutable: '/missing/agent-runtime' },
      },
      environment,
    )
    expect(unavailable.exitCode).toBe(1)
    expect(unavailable.events.at(-1)).toMatchObject({
      type: 'execution.finished',
      status: 'failed',
      error: { code: 'SUBMISSION_UNAVAILABLE' },
    })
  })

  it('fails with OUTPUT_FAILED when the audit reader closes during a tool call', async () => {
    const environment = { ...process.env, LOCAL_MODEL_KEY: 'local-test-key' }
    const result = await runChild(
      request('audit-failure-run', { data: { task: 'question-task' } }),
      environment,
      undefined,
      true,
    )

    expect(result.exitCode, result.stderr).toBe(1)
    expect(result.events.at(-1)).toMatchObject({
      type: 'execution.finished',
      status: 'failed',
      error: { code: 'OUTPUT_FAILED', message: 'Runner audit output failed.' },
    })
  })

  it('handles SIGTERM cooperatively while SIGKILL may leave no terminal event', async () => {
    const environment = { ...process.env, LOCAL_MODEL_KEY: 'local-test-key' }
    const term = await runChild(request('term-run', { data: { task: 'hang-task' } }), environment, 'SIGTERM')
    expect(term.exitCode, JSON.stringify(term)).toBe(130)
    expect(term.events.at(-1)).toMatchObject({ type: 'execution.finished', status: 'cancelled' })

    const killed = await runChild(
      request('kill-run', { data: { task: 'hang-task' } }),
      environment,
      'SIGKILL',
    )
    expect(killed.exitCode).toBeNull()
    expect(killed.exitSignal).toBe('SIGKILL')
    expect(killed.events.some((event) => event.type === 'execution.finished')).toBe(false)
  })
})
