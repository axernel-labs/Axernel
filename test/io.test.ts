import { PassThrough, Readable, Writable } from 'node:stream'

import { describe, expect, it } from 'vitest'

import { createEventWriter, decodeRunRequest, readRunRequest } from '../src/io.js'
import { parseRunnerEvent } from '../src/protocol/events.js'
import { MAX_REQUEST_BYTES } from '../src/protocol/values.js'
import { freshRequest } from './fixtures.js'

function requestText(request: object = freshRequest): string {
  return JSON.stringify(request)
}

describe('decodeRunRequest', () => {
  it('decodes valid fresh and resumed requests', () => {
    expect(decodeRunRequest(requestText())).toMatchObject({
      success: true,
      request: freshRequest,
    })

    const resumed = { ...freshRequest, sessionId: 'session-123' }
    expect(decodeRunRequest(requestText(resumed))).toMatchObject({ success: true, request: resumed })
  })

  it('accepts surrounding whitespace and an optional final newline', () => {
    expect(decodeRunRequest(` \t${requestText()}\r\n`)).toMatchObject({ success: true })
  })

  it('enforces the raw byte limit when called without a stream', () => {
    expect(decodeRunRequest(` ${requestText()}${' '.repeat(MAX_REQUEST_BYTES)}`)).toEqual({
      success: false,
      runId: null,
      error: {
        code: 'INVALID_REQUEST',
        message: `Request input exceeds ${MAX_REQUEST_BYTES} UTF-8 bytes`,
      },
    })
  })

  it.each([
    ['', 'Request input is empty'],
    ['   \r\n', 'Request input is empty'],
    ['{"protocolVersion":', 'Request must contain one valid JSON document'],
    [`${requestText()}\n${requestText()}`, 'Request must contain one valid JSON document'],
  ])('rejects invalid JSON input %#', (text, message) => {
    expect(decodeRunRequest(text)).toEqual({
      success: false,
      runId: null,
      error: { code: 'INVALID_REQUEST', message },
    })
  })

  it('retains only a schema-valid run ID when request validation fails', () => {
    expect(decodeRunRequest('{"runId":"run-123"}')).toMatchObject({
      success: false,
      runId: 'run-123',
      error: { code: 'INVALID_REQUEST' },
    })
    expect(decodeRunRequest('{"runId":"   "}')).toMatchObject({
      success: false,
      runId: null,
      error: { code: 'INVALID_REQUEST' },
    })
  })
})

describe('readRunRequest', () => {
  it('reassembles arbitrary chunks, including a split UTF-8 character', async () => {
    const bytes = Buffer.from(requestText({ ...freshRequest, input: { data: 'café' } }), 'utf8')
    const splitAt = bytes.indexOf(Buffer.from('é')) + 1
    const input = Readable.from([bytes.subarray(0, 7), bytes.subarray(7, splitAt), bytes.subarray(splitAt)])

    await expect(readRunRequest(input, new AbortController().signal)).resolves.toMatchObject({
      success: true,
      request: { input: { data: 'café' } },
    })
  })

  it('accepts an input whose raw byte length equals the limit', async () => {
    const json = requestText()
    const padding = Buffer.alloc(MAX_REQUEST_BYTES - Buffer.byteLength(json), 0x20)
    const input = Readable.from([padding, Buffer.from(json)])

    await expect(readRunRequest(input, new AbortController().signal)).resolves.toMatchObject({
      success: true,
    })
  })

  it('rejects input beyond the raw byte limit before parsing', async () => {
    const input = Readable.from([Buffer.alloc(MAX_REQUEST_BYTES + 1, 0x20)])

    await expect(readRunRequest(input, new AbortController().signal)).resolves.toEqual({
      success: false,
      runId: null,
      error: {
        code: 'INVALID_REQUEST',
        message: `Request input exceeds ${MAX_REQUEST_BYTES} UTF-8 bytes`,
      },
    })
  })

  it.each([[0xc3, 0x28], [0xc3]])(
    'rejects invalid UTF-8 bytes %j without parsing replacement characters',
    async (...invalidBytes) => {
      const input = Readable.from([Buffer.from(invalidBytes)])

      await expect(readRunRequest(input, new AbortController().signal)).resolves.toEqual({
        success: false,
        runId: null,
        error: { code: 'INVALID_REQUEST', message: 'Request input is not valid UTF-8' },
      })
    },
  )

  it('stops a pending read when cancelled', async () => {
    const input = new PassThrough()
    const controller = new AbortController()
    const result = readRunRequest(input, controller.signal)

    controller.abort()

    await expect(result).rejects.toMatchObject({ name: 'AbortError' })
    expect(input.destroyed).toBe(true)
  })

  it('does not turn an unexpected stream failure into invalid caller input', async () => {
    const input = new PassThrough()
    const result = readRunRequest(input, new AbortController().signal)

    input.destroy(new Error('read failed'))

    await expect(result).rejects.toThrow('read failed')
  })
})

function capturedOutput() {
  const chunks: Buffer[] = []
  const output = new Writable({
    write(chunk: Buffer, _encoding, callback) {
      chunks.push(Buffer.from(chunk))
      callback()
    },
  })
  return { output, text: () => Buffer.concat(chunks).toString('utf8') }
}

const fixedTime = () => new Date('2026-09-24T00:00:00.000Z')

describe('createEventWriter', () => {
  it('adds ordered envelopes and writes one validated JSON event per line', async () => {
    const captured = capturedOutput()
    const writer = createEventWriter({ output: captured.output, runId: 'run-123', now: fixedTime })

    await writer.emit({ type: 'execution.started' })
    await writer.emit({ type: 'assistant.message', text: 'Report created.', truncated: false })
    await writer.finish({ status: 'completed', sessionId: 'session-123' })

    const lines = captured.text().trimEnd().split('\n')
    expect(lines).toHaveLength(3)
    const events = lines.map((line) => JSON.parse(line) as unknown)
    expect(events).toEqual([
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 1,
        timestamp: '2026-09-24T00:00:00.000Z',
        type: 'execution.started',
      },
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 2,
        timestamp: '2026-09-24T00:00:00.000Z',
        type: 'assistant.message',
        text: 'Report created.',
        truncated: false,
      },
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 3,
        timestamp: '2026-09-24T00:00:00.000Z',
        type: 'execution.finished',
        status: 'completed',
        sessionId: 'session-123',
      },
    ])
    expect(events.every((event) => parseRunnerEvent(event).success)).toBe(true)
    expect(captured.output.writableEnded).toBe(false)
  })

  it('waits for a slow writable callback before accepting another event', async () => {
    let releaseWrite: ((error?: Error | null) => void) | undefined
    const output = new Writable({
      highWaterMark: 1,
      write(_chunk, _encoding, callback) {
        releaseWrite = callback
      },
    })
    const writer = createEventWriter({ output, runId: 'run-123', now: fixedTime })
    const first = writer.emit({ type: 'execution.started' })

    await expect(
      writer.emit({ type: 'assistant.message', text: 'Later.', truncated: false }),
    ).rejects.toThrow('write is already pending')
    releaseWrite?.()
    await first
    output.destroy()
  })

  it('allows exactly one terminal event and rejects subsequent output', async () => {
    const captured = capturedOutput()
    const writer = createEventWriter({ output: captured.output, runId: 'run-123', now: fixedTime })

    await writer.finish({ status: 'needs_input', sessionId: 'session-123' })

    await expect(writer.finish({ status: 'completed', sessionId: 'session-123' })).rejects.toThrow(
      'already finished',
    )
    await expect(writer.emit({ type: 'execution.started' })).rejects.toThrow('already finished')
    expect(captured.text().trimEnd().split('\n')).toHaveLength(1)
  })

  it('rejects an invalid event before writing and does not consume its sequence', async () => {
    const captured = capturedOutput()
    const writer = createEventWriter({ output: captured.output, runId: 'run-123', now: fixedTime })

    await expect(
      writer.emit({ type: 'assistant.message', text: 'é'.repeat(32_769), truncated: false }),
    ).rejects.toThrow('Runner event is invalid')
    await writer.emit({ type: 'execution.started' })

    expect(JSON.parse(captured.text()) as unknown).toMatchObject({ sequence: 1 })
  })

  it('permanently fails after a stdout write error', async () => {
    const writeError = new Error('stdout broke')
    let writeCalls = 0
    const output = new Writable({
      write(_chunk, _encoding, callback) {
        writeCalls += 1
        callback(writeError)
      },
    })
    const writer = createEventWriter({ output, runId: 'run-123', now: fixedTime })

    await expect(writer.emit({ type: 'execution.started' })).rejects.toBe(writeError)
    await expect(writer.finish({ status: 'completed', sessionId: 'session-123' })).rejects.toBe(writeError)
    expect(writeCalls).toBe(1)
  })

  it('allows only a valid pre-request terminal event when run correlation is unavailable', async () => {
    const captured = capturedOutput()
    const writer = createEventWriter({ output: captured.output, runId: null, now: fixedTime })

    await expect(writer.emit({ type: 'execution.started' })).rejects.toThrow('Runner event is invalid')
    await writer.finish({
      status: 'failed',
      sessionId: null,
      error: { code: 'INVALID_REQUEST', message: 'Request was invalid.' },
    })

    expect(JSON.parse(captured.text()) as unknown).toMatchObject({
      runId: null,
      sequence: 1,
      status: 'failed',
    })
  })
})
