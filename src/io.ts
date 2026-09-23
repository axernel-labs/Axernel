import { type Readable } from 'node:stream'
import { TextDecoder } from 'node:util'

import { parseRunRequest, type RunRequest } from './protocol/request.js'
import { identifierSchema, MAX_REQUEST_BYTES } from './protocol/values.js'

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
