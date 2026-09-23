import { PassThrough, Readable } from 'node:stream'

import { describe, expect, it } from 'vitest'

import { decodeRunRequest, readRunRequest } from '../src/io.js'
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
