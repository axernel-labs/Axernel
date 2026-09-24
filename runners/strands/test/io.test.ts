import { PassThrough, Readable, Writable } from 'node:stream'

import { describe, expect, it } from 'vitest'

import { createEventWriter, decodeRunRequest, readRunRequest, runProcess } from '../src/io.js'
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

  it('rejects a terminal event passed through the progress-only emit function', async () => {
    const captured = capturedOutput()
    const writer = createEventWriter({ output: captured.output, runId: 'run-123', now: fixedTime })

    await expect(
      writer.emit({ type: 'execution.finished', status: 'completed', sessionId: 'session-123' } as never),
    ).rejects.toThrow('Progress output cannot be an execution.finished event')
    await writer.finish({ status: 'completed', sessionId: 'session-123' })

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

describe('runProcess', () => {
  it('streams executor progress followed by its terminal outcome', async () => {
    const stdout = capturedOutput()
    const stderr = capturedOutput()
    const audit = capturedOutput()
    const controller = new AbortController()

    const exitCode = await runProcess(
      {
        stdin: Readable.from([requestText()]),
        stdout: stdout.output,
        stderr: stderr.output,
        audit: audit.output,
      },
      async (request, context) => {
        expect(request.runId).toBe('run-123')
        expect(context.signal).toBe(controller.signal)
        await context.emit({ type: 'session.ready', sessionId: 'session-123', mode: 'fresh' })
        await context.emit({ type: 'execution.started' })
        await context.audit({
          type: 'tool.input',
          toolCallId: 'call-1',
          toolName: 'shell',
          payload: { text: '{"command":"pwd"}', truncated: false },
        })
        await context.emit({ type: 'assistant.message', text: 'Report created.', truncated: false })
        return { status: 'completed', sessionId: 'session-123' }
      },
      controller.signal,
    )

    expect(exitCode).toBe(0)
    expect(stderr.text()).toBe('')
    const events = stdout
      .text()
      .trimEnd()
      .split('\n')
      .map((line) => JSON.parse(line) as Record<string, unknown>)
    expect(events.every((event) => typeof event.timestamp === 'string')).toBe(true)
    const eventsWithoutTimestamps = events.map((event) => {
      const copy = { ...event }
      delete copy.timestamp
      return copy
    })
    expect(eventsWithoutTimestamps).toEqual([
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 1,
        type: 'session.ready',
        sessionId: 'session-123',
        mode: 'fresh',
      },
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 2,
        type: 'execution.started',
      },
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 3,
        type: 'assistant.message',
        text: 'Report created.',
        truncated: false,
      },
      {
        protocolVersion: 2,
        runId: 'run-123',
        sequence: 4,
        type: 'execution.finished',
        status: 'completed',
        sessionId: 'session-123',
      },
    ])
    expect(events.every((event) => parseRunnerEvent(event).success)).toBe(true)
    expect(stdout.output.writableEnded).toBe(false)
    expect(JSON.parse(audit.text()) as unknown).toMatchObject({
      auditVersion: 1,
      runId: 'run-123',
      sequence: 1,
      type: 'tool.input',
      toolCallId: 'call-1',
    })
    expect(audit.output.writableEnded).toBe(false)
  })

  it('fails the run when the audit stream fails', async () => {
    let auditWrites = 0
    const audit = new Writable({
      write(_chunk, _encoding, callback) {
        auditWrites += 1
        callback(new Error('sensitive audit failure'))
      },
    })
    const stdout = capturedOutput()

    const exitCode = await runProcess(
      {
        stdin: Readable.from([requestText()]),
        stdout: stdout.output,
        stderr: capturedOutput().output,
        audit,
      },
      async (_request, context) => {
        await context.audit({
          type: 'tool.input',
          toolCallId: 'call-1',
          toolName: 'shell',
          payload: { text: '{}', truncated: false },
        })
        return { status: 'completed', sessionId: 'session-123' }
      },
      new AbortController().signal,
    )

    expect(exitCode).toBe(1)
    expect(auditWrites).toBe(1)
    expect(JSON.parse(stdout.text()) as unknown).toMatchObject({
      type: 'execution.finished',
      status: 'failed',
      error: { code: 'OUTPUT_FAILED', message: 'Runner audit output failed.' },
    })
    expect(stdout.text()).not.toContain('sensitive audit failure')
  })

  it.each([
    ['with a valid run ID', '{"runId":"run-456"}', 'run-456'],
    ['without a valid run ID', '{"runId":"   "}', null],
  ])('reports invalid input %s without invoking the executor', async (_case, input, runId) => {
    const stdout = capturedOutput()
    const stderr = capturedOutput()

    const exitCode = await runProcess(
      {
        stdin: Readable.from([input]),
        stdout: stdout.output,
        stderr: stderr.output,
        audit: capturedOutput().output,
      },
      () => {
        throw new Error('executor must not be called')
      },
      new AbortController().signal,
    )

    expect(exitCode).toBe(2)
    expect(stderr.text()).toBe('')
    const event = JSON.parse(stdout.text()) as Record<string, unknown>
    expect(event).toMatchObject({
      protocolVersion: 2,
      runId,
      sequence: 1,
      type: 'execution.finished',
      status: 'failed',
      sessionId: null,
      error: { code: 'INVALID_REQUEST' },
    })
    expect(parseRunnerEvent(event).success).toBe(true)
  })

  it.each([
    {
      outcome: { status: 'needs_input' as const, sessionId: 'session-123' },
      expectedExitCode: 0,
    },
    {
      outcome: { status: 'unable_to_complete' as const, sessionId: 'session-123' },
      expectedExitCode: 0,
    },
    {
      outcome: {
        status: 'failed' as const,
        sessionId: 'session-123',
        error: { code: 'MODEL_FAILED' as const, message: 'Model request failed.' },
      },
      expectedExitCode: 1,
    },
    {
      outcome: { status: 'cancelled' as const, sessionId: 'session-123', reason: 'Run cancelled.' },
      expectedExitCode: 130,
    },
  ])(
    'returns $expectedExitCode for an executor $outcome.status outcome',
    async ({ outcome, expectedExitCode }) => {
      const stdout = capturedOutput()

      const exitCode = await runProcess(
        {
          stdin: Readable.from([requestText()]),
          stdout: stdout.output,
          stderr: capturedOutput().output,
          audit: capturedOutput().output,
        },
        () => Promise.resolve(outcome),
        new AbortController().signal,
      )

      expect(exitCode).toBe(expectedExitCode)
      expect(JSON.parse(stdout.text()) as unknown).toMatchObject({
        type: 'execution.finished',
        status: outcome.status,
        sessionId: 'session-123',
      })
    },
  )

  it('turns an unexpected executor exception into a correlated internal failure', async () => {
    const stdout = capturedOutput()
    const stderr = capturedOutput()

    const exitCode = await runProcess(
      {
        stdin: Readable.from([requestText()]),
        stdout: stdout.output,
        stderr: stderr.output,
        audit: capturedOutput().output,
      },
      async (_request, context) => {
        await context.emit({ type: 'session.ready', sessionId: 'session-generated', mode: 'fresh' })
        throw new Error('secret provider response')
      },
      new AbortController().signal,
    )

    expect(exitCode).toBe(1)
    expect(stderr.text()).toBe('')
    const events = stdout
      .text()
      .trimEnd()
      .split('\n')
      .map((line) => JSON.parse(line) as Record<string, unknown>)
    expect(events).toHaveLength(2)
    expect(events[1]).toMatchObject({
      runId: 'run-123',
      sequence: 2,
      type: 'execution.finished',
      status: 'failed',
      sessionId: 'session-generated',
      error: { code: 'INTERNAL_ERROR', message: 'Runner execution failed.' },
    })
    expect(stdout.text()).not.toContain('secret provider response')
  })

  it('reports cancellation before request input is available', async () => {
    const stdout = capturedOutput()
    const controller = new AbortController()
    controller.abort()

    const exitCode = await runProcess(
      {
        stdin: new PassThrough(),
        stdout: stdout.output,
        stderr: capturedOutput().output,
        audit: capturedOutput().output,
      },
      () => {
        throw new Error('executor must not be called')
      },
      controller.signal,
    )

    expect(exitCode).toBe(130)
    expect(JSON.parse(stdout.text()) as unknown).toMatchObject({
      protocolVersion: 2,
      runId: null,
      sequence: 1,
      type: 'execution.finished',
      status: 'cancelled',
      sessionId: null,
      reason: 'Run was cancelled.',
    })
  })

  it('reports cooperative cancellation with the session ID established by the executor', async () => {
    const stdout = capturedOutput()
    const controller = new AbortController()

    const exitCode = await runProcess(
      {
        stdin: Readable.from([requestText()]),
        stdout: stdout.output,
        stderr: capturedOutput().output,
        audit: capturedOutput().output,
      },
      async (_request, context) => {
        await context.emit({ type: 'session.ready', sessionId: 'session-generated', mode: 'fresh' })
        controller.abort()
        throw new Error('operation stopped')
      },
      controller.signal,
    )

    expect(exitCode).toBe(130)
    const events = stdout
      .text()
      .trimEnd()
      .split('\n')
      .map((line) => JSON.parse(line) as Record<string, unknown>)
    expect(events).toHaveLength(2)
    expect(events[1]).toMatchObject({
      runId: 'run-123',
      sequence: 2,
      type: 'execution.finished',
      status: 'cancelled',
      sessionId: 'session-generated',
      reason: 'Run was cancelled.',
    })
  })

  it('reports an input stream failure on stderr without inventing a protocol event', async () => {
    const stdin = new PassThrough()
    const stdout = capturedOutput()
    const stderr = capturedOutput()
    const result = runProcess(
      { stdin, stdout: stdout.output, stderr: stderr.output, audit: capturedOutput().output },
      () => {
        throw new Error('executor must not be called')
      },
      new AbortController().signal,
    )

    stdin.destroy(new Error('sensitive input failure'))

    await expect(result).resolves.toBe(1)
    expect(stdout.text()).toBe('')
    expect(stderr.text()).toBe('Runner input failed.\n')
    expect(stderr.text()).not.toContain('sensitive input failure')
  })

  it('stops after a failed stdout write and reports the transport failure on stderr', async () => {
    let writeCalls = 0
    const stdout = new Writable({
      write(_chunk, _encoding, callback) {
        writeCalls += 1
        callback(new Error('sensitive stdout failure'))
      },
    })
    const stderr = capturedOutput()

    const exitCode = await runProcess(
      {
        stdin: Readable.from([requestText()]),
        stdout,
        stderr: stderr.output,
        audit: capturedOutput().output,
      },
      () => Promise.resolve({ status: 'completed', sessionId: 'session-123' }),
      new AbortController().signal,
    )

    expect(exitCode).toBe(1)
    expect(writeCalls).toBe(1)
    expect(stderr.text()).toBe('Runner output failed.\n')
    expect(stderr.text()).not.toContain('sensitive stdout failure')
  })

  it('does not return until the terminal event write completes', async () => {
    let releaseWrite: ((error?: Error | null) => void) | undefined
    const stdout = new Writable({
      write(_chunk, _encoding, callback) {
        releaseWrite = callback
      },
    })
    let returned = false

    const result = runProcess(
      {
        stdin: Readable.from([requestText()]),
        stdout,
        stderr: capturedOutput().output,
        audit: capturedOutput().output,
      },
      () => Promise.resolve({ status: 'completed', sessionId: 'session-123' }),
      new AbortController().signal,
    ).then((exitCode) => {
      returned = true
      return exitCode
    })

    await new Promise<void>((resolve) => setImmediate(resolve))
    expect(releaseWrite).toBeTypeOf('function')
    expect(returned).toBe(false)

    releaseWrite?.()
    await expect(result).resolves.toBe(0)
    expect(returned).toBe(true)
  })
})
