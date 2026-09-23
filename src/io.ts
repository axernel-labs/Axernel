import { type Readable, type Writable } from 'node:stream'
import { TextDecoder } from 'node:util'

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
type ProgressEventInput = WithoutEnvelope<ProgressEvent>
type FinishedEventInput = WithoutEnvelopeOrType<ExecutionFinishedEvent>
type WriterState = 'open' | 'writing' | 'finished' | 'failed'

type EventWriterOptions = {
  readonly output: Writable
  readonly runId: string | null
  readonly now: () => Date
}

function runnerEventLine(value: unknown): string {
  const parsed = runnerEventSchema.safeParse(value)
  if (!parsed.success) {
    const issue = parsed.error.issues[0]
    const location = issue?.path.length === 0 ? 'event' : issue?.path.map(String).join('.')
    const detail = issue === undefined ? '' : ` at ${location}: ${issue.message}`
    throw new Error(`Runner event is invalid${detail}`)
  }
  return `${JSON.stringify(parsed.data)}\n`
}

function asError(value: unknown): Error {
  return value instanceof Error ? value : new Error(String(value))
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
    const line = runnerEventLine({ ...event, ...envelope() })
    await writeEvent(line, false)
  }

  async function finish(event: FinishedEventInput): Promise<void> {
    assertOpen()
    const line = runnerEventLine({ ...event, ...envelope(), type: 'execution.finished' })
    await writeEvent(line, true)
  }

  return { emit, finish }
}
