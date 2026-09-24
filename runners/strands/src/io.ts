import { type Readable, type Writable } from 'node:stream'
import { TextDecoder } from 'node:util'

import { AuditOutputError, createAuditWriter, type AuditRecordInput } from './audit.js'
import { runnerEventSchema, type ExecutionFinishedEvent, type RunnerEvent } from './protocol/events.js'
import { parseRunRequest, type RunRequest } from './protocol/request.js'
import { identifierSchema, MAX_REQUEST_BYTES, PROTOCOL_VERSION } from './protocol/values.js'

type InvalidRequest = {
  readonly success: false
  readonly runId: string | null
  readonly error: {
    readonly code: 'INVALID_REQUEST'
    readonly message: string
  }
}

export type DecodeRunRequestResult =
  | {
      readonly success: true
      readonly request: RunRequest
    }
  | InvalidRequest

function invalidRequest(message: string, runId: string | null = null): InvalidRequest {
  return { success: false, runId, error: { code: 'INVALID_REQUEST', message } }
}

function candidateRunId(value: unknown): string | null {
  if (typeof value !== 'object' || value === null || !('runId' in value)) return null
  const parsed = identifierSchema.safeParse(value.runId)
  return parsed.success ? parsed.data : null
}

function validationMessage(error: {
  readonly issues: readonly { readonly path: PropertyKey[]; message: string }[]
}) {
  const issue = error.issues[0]
  if (issue === undefined) return 'Request does not match the required schema'
  const location = issue.path.length === 0 ? 'request' : issue.path.map(String).join('.')
  return `Invalid ${location}: ${issue.message}`
}

export function decodeRunRequest(text: string): DecodeRunRequestResult {
  if (Buffer.byteLength(text, 'utf8') > MAX_REQUEST_BYTES)
    return invalidRequest(`Request input exceeds ${MAX_REQUEST_BYTES} UTF-8 bytes`)
  if (text.trim().length === 0) return invalidRequest('Request input is empty')

  let decoded: unknown
  try {
    decoded = JSON.parse(text) as unknown
  } catch {
    return invalidRequest('Request must contain one valid JSON document')
  }

  const runId = candidateRunId(decoded)
  const parsed = parseRunRequest(decoded)
  if (!parsed.success) return invalidRequest(validationMessage(parsed.error), runId)
  return { success: true, request: parsed.data }
}

function chunkBytes(chunk: unknown): Buffer {
  if (Buffer.isBuffer(chunk)) return chunk
  if (typeof chunk === 'string') return Buffer.from(chunk, 'utf8')
  if (chunk instanceof Uint8Array) return Buffer.from(chunk)
  throw new TypeError('Request input stream must contain bytes or strings')
}

function cancellationError(): Error {
  const error = new Error('Request input was cancelled')
  error.name = 'AbortError'
  return error
}

export async function readRunRequest(input: Readable, signal: AbortSignal): Promise<DecodeRunRequestResult> {
  if (signal.aborted) throw cancellationError()

  const decoder = new TextDecoder('utf-8', { fatal: true })
  const parts: string[] = []
  let byteLength = 0
  const cancel = () => input.destroy(cancellationError())
  signal.addEventListener('abort', cancel, { once: true })

  try {
    for await (const chunk of input) {
      if (signal.aborted) throw cancellationError()
      const bytes = chunkBytes(chunk)
      byteLength += bytes.byteLength
      if (byteLength > MAX_REQUEST_BYTES) {
        input.destroy()
        return invalidRequest(`Request input exceeds ${MAX_REQUEST_BYTES} UTF-8 bytes`)
      }

      try {
        parts.push(decoder.decode(bytes, { stream: true }))
      } catch {
        input.destroy()
        return invalidRequest('Request input is not valid UTF-8')
      }
    }

    if (signal.aborted) throw cancellationError()
    try {
      parts.push(decoder.decode())
    } catch {
      return invalidRequest('Request input is not valid UTF-8')
    }
    return decodeRunRequest(parts.join(''))
  } catch (error) {
    if (signal.aborted) throw cancellationError()
    throw error
  } finally {
    signal.removeEventListener('abort', cancel)
  }
}

type EnvelopeField = 'protocolVersion' | 'runId' | 'sequence' | 'timestamp'
type WithoutEnvelope<T> = T extends RunnerEvent ? Omit<T, EnvelopeField> : never
type WithoutEnvelopeOrType<T> = T extends ExecutionFinishedEvent ? Omit<T, EnvelopeField | 'type'> : never
type ProgressEvent = Exclude<RunnerEvent, ExecutionFinishedEvent>
export type ProgressEventInput = WithoutEnvelope<ProgressEvent>
export type RunOutcome = WithoutEnvelopeOrType<ExecutionFinishedEvent>
type WriterState = 'open' | 'writing' | 'finished' | 'failed'

type EventWriterOptions = {
  readonly output: Writable
  readonly runId: string | null
  readonly now: () => Date
}

export type RunProcessIO = {
  readonly stdin: Readable
  readonly stdout: Writable
  readonly stderr: Writable
  readonly audit: Writable
}

export type RunExecutionContext = {
  readonly signal: AbortSignal
  readonly emit: (event: ProgressEventInput) => Promise<void>
  readonly audit: (record: AuditRecordInput) => Promise<void>
}

export type RunExecutor = (request: RunRequest, context: RunExecutionContext) => Promise<RunOutcome>

function exitCodeFor(outcome: RunOutcome): number {
  switch (outcome.status) {
    case 'completed':
    case 'needs_input':
    case 'unable_to_complete':
      return 0
    case 'failed':
      return 1
    case 'cancelled':
      return 130
  }
}

function runnerEventLine(value: unknown, expected: 'progress' | 'terminal'): string {
  const parsed = runnerEventSchema.safeParse(value)
  if (!parsed.success) {
    const issue = parsed.error.issues[0]
    const location = issue?.path.length === 0 ? 'event' : issue?.path.map(String).join('.')
    const detail = issue === undefined ? '' : ` at ${location}: ${issue.message}`
    throw new Error(`Runner event is invalid${detail}`)
  }
  if (expected === 'progress' && parsed.data.type === 'execution.finished')
    throw new Error('Progress output cannot be an execution.finished event')
  if (expected === 'terminal' && parsed.data.type !== 'execution.finished')
    throw new Error('Terminal output must be an execution.finished event')
  return `${JSON.stringify(parsed.data)}\n`
}

function asError(value: unknown): Error {
  return value instanceof Error ? value : new Error(String(value))
}

function isCancellation(value: unknown, signal: AbortSignal): boolean {
  return signal.aborted || (value instanceof Error && value.name === 'AbortError')
}

async function writeDiagnostic(output: Writable, message: string): Promise<void> {
  await new Promise<void>((resolve) => {
    let settled = false
    const settle = () => {
      if (settled) return
      settled = true
      resolve()
    }
    const handleError = () => settle()
    output.once('error', handleError)

    try {
      output.write(`${message}\n`, 'utf8', (error) => {
        if (error === undefined || error === null) output.off('error', handleError)
        else setImmediate(() => output.off('error', handleError))
        settle()
      })
    } catch {
      output.off('error', handleError)
      settle()
    }
  })
}

export function createEventWriter({ output, runId, now }: EventWriterOptions) {
  let state: WriterState = 'open'
  let sequence = 1
  let failure: Error | undefined
  let rejectPendingWrite: ((error: Error) => void) | undefined

  const handleOutputError = (error: Error) => {
    failure ??= error
    if (state !== 'finished') state = 'failed'
    rejectPendingWrite?.(failure)
  }
  output.on('error', handleOutputError)

  function assertOpen(): void {
    if (failure !== undefined) throw failure
    if (state === 'finished') throw new Error('Runner event stream is already finished')
    if (state === 'writing') throw new Error('A runner event write is already pending')
  }

  function envelope() {
    return {
      protocolVersion: PROTOCOL_VERSION,
      runId,
      sequence,
      timestamp: now().toISOString(),
    }
  }

  async function writeLine(line: string): Promise<void> {
    await new Promise<void>((resolve, reject) => {
      let settled = false
      const rejectThisWrite = (error: Error) => settle(error)

      function settle(error?: Error | null): void {
        if (settled) return
        settled = true
        if (rejectPendingWrite === rejectThisWrite) rejectPendingWrite = undefined
        if (error === undefined || error === null) resolve()
        else reject(error)
      }

      rejectPendingWrite = rejectThisWrite
      try {
        output.write(line, 'utf8', settle)
      } catch (error) {
        settle(asError(error))
      }
    })
  }

  async function writeEvent(line: string, terminal: boolean): Promise<void> {
    state = 'writing'
    try {
      await writeLine(line)
    } catch (error) {
      failure ??= asError(error)
      state = 'failed'
      throw failure
    }

    sequence += 1
    state = terminal ? 'finished' : 'open'
    if (terminal) output.off('error', handleOutputError)
  }

  async function emit(event: ProgressEventInput): Promise<void> {
    assertOpen()
    const line = runnerEventLine({ ...event, ...envelope() }, 'progress')
    await writeEvent(line, false)
  }

  async function finish(event: RunOutcome): Promise<void> {
    assertOpen()
    const line = runnerEventLine({ ...event, ...envelope(), type: 'execution.finished' }, 'terminal')
    await writeEvent(line, true)
  }

  return { emit, finish }
}

async function finishProcess(
  writer: ReturnType<typeof createEventWriter>,
  outcome: RunOutcome,
  stderr: Writable,
  exitCode: number,
): Promise<number> {
  try {
    await writer.finish(outcome)
    return exitCode
  } catch {
    await writeDiagnostic(stderr, 'Runner output failed.')
    return 1
  }
}

export async function runProcess(
  { stdin, stdout, stderr, audit }: RunProcessIO,
  execute: RunExecutor,
  signal: AbortSignal,
): Promise<number> {
  let decoded: DecodeRunRequestResult
  try {
    decoded = await readRunRequest(stdin, signal)
  } catch (error) {
    if (!isCancellation(error, signal)) {
      await writeDiagnostic(stderr, 'Runner input failed.')
      return 1
    }
    const writer = createEventWriter({ output: stdout, runId: null, now: () => new Date() })
    return finishProcess(
      writer,
      { status: 'cancelled', sessionId: null, reason: 'Run was cancelled.' },
      stderr,
      130,
    )
  }
  if (!decoded.success) {
    const writer = createEventWriter({ output: stdout, runId: decoded.runId, now: () => new Date() })
    return finishProcess(writer, { status: 'failed', sessionId: null, error: decoded.error }, stderr, 2)
  }

  const writer = createEventWriter({ output: stdout, runId: decoded.request.runId, now: () => new Date() })
  const auditWriter = createAuditWriter({
    output: audit,
    runId: decoded.request.runId,
    now: () => new Date(),
  })
  let sessionId = decoded.request.sessionId ?? null
  const emit = async (event: ProgressEventInput): Promise<void> => {
    await writer.emit(event)
    if (event.type === 'session.ready') sessionId = event.sessionId
  }

  let outcome: RunOutcome
  try {
    outcome = await execute(decoded.request, { signal, emit, audit: auditWriter.emit })
  } catch (error) {
    outcome = isCancellation(error, signal)
      ? { status: 'cancelled', sessionId, reason: 'Run was cancelled.' }
      : error instanceof AuditOutputError
        ? {
            status: 'failed',
            sessionId,
            error: { code: 'OUTPUT_FAILED', message: 'Runner audit output failed.' },
          }
        : {
            status: 'failed',
            sessionId,
            error: { code: 'INTERNAL_ERROR', message: 'Runner execution failed.' },
          }
  }
  try {
    auditWriter.seal()
  } catch {
    outcome = {
      status: 'failed',
      sessionId,
      error: { code: 'OUTPUT_FAILED', message: 'Runner audit output failed.' },
    }
  }
  return finishProcess(writer, outcome, stderr, exitCodeFor(outcome))
}
