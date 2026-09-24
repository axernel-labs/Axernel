import { Writable } from 'node:stream'

import { describe, expect, it } from 'vitest'

import { createAuditWriter } from '../src/audit.js'
import { parseAuditRecord } from '../src/protocol/audit.js'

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

describe('audit records', () => {
  it('accepts complete tool input and output records', () => {
    const envelope = {
      auditVersion: 1,
      runId: 'run-123',
      sequence: 1,
      timestamp: '2026-09-24T00:00:00.000Z',
    }

    expect(
      parseAuditRecord({
        ...envelope,
        type: 'tool.input',
        toolCallId: 'call-1',
        toolName: 'shell',
        payload: { text: '{"command":"pwd"}', truncated: false },
      }).success,
    ).toBe(true)
    expect(
      parseAuditRecord({
        ...envelope,
        type: 'tool.output',
        toolCallId: 'call-1',
        toolName: 'shell',
        status: 'succeeded',
        payload: { text: '{"output":"/workspace"}', truncated: false },
      }).success,
    ).toBe(true)
  })

  it('rejects incomplete, extended, and oversized records', () => {
    const record = {
      auditVersion: 1,
      runId: 'run-123',
      sequence: 1,
      timestamp: '2026-09-24T00:00:00.000Z',
      type: 'tool.input',
      toolCallId: 'call-1',
      toolName: 'shell',
      payload: { text: '{}', truncated: false },
    }

    expect(parseAuditRecord({ ...record, runId: undefined }).success).toBe(false)
    expect(parseAuditRecord({ ...record, rawSecret: 'must not be accepted' }).success).toBe(false)
    expect(
      parseAuditRecord({
        ...record,
        payload: { text: 'é'.repeat(32_769), truncated: false },
      }).success,
    ).toBe(false)
  })
})

describe('audit writer', () => {
  it('adds independent ordered envelopes and writes one NDJSON record per line', async () => {
    const captured = capturedOutput()
    const writer = createAuditWriter({ output: captured.output, runId: 'run-123', now: fixedTime })

    await writer.emit({
      type: 'tool.input',
      toolCallId: 'call-1',
      toolName: 'shell',
      payload: { text: '{"command":"pwd"}', truncated: false },
    })
    await writer.emit({
      type: 'tool.output',
      toolCallId: 'call-1',
      toolName: 'shell',
      status: 'succeeded',
      payload: { text: '{"output":"/workspace"}', truncated: false },
    })
    writer.seal()

    const records = captured
      .text()
      .trimEnd()
      .split('\n')
      .map((line) => JSON.parse(line) as unknown)
    expect(records).toEqual([
      {
        auditVersion: 1,
        runId: 'run-123',
        sequence: 1,
        timestamp: '2026-09-24T00:00:00.000Z',
        type: 'tool.input',
        toolCallId: 'call-1',
        toolName: 'shell',
        payload: { text: '{"command":"pwd"}', truncated: false },
      },
      {
        auditVersion: 1,
        runId: 'run-123',
        sequence: 2,
        timestamp: '2026-09-24T00:00:00.000Z',
        type: 'tool.output',
        toolCallId: 'call-1',
        toolName: 'shell',
        status: 'succeeded',
        payload: { text: '{"output":"/workspace"}', truncated: false },
      },
    ])
    expect(records.every((record) => parseAuditRecord(record).success)).toBe(true)
    expect(captured.output.writableEnded).toBe(false)
  })

  it('waits for backpressure and seals against later records', async () => {
    let releaseWrite: ((error?: Error | null) => void) | undefined
    const output = new Writable({
      write(_chunk, _encoding, callback) {
        releaseWrite = callback
      },
    })
    const writer = createAuditWriter({ output, runId: 'run-123', now: fixedTime })
    const record = {
      type: 'tool.input' as const,
      toolCallId: 'call-1',
      toolName: 'shell',
      payload: { text: '{}', truncated: false },
    }
    const pending = writer.emit(record)

    await expect(writer.emit(record)).rejects.toThrow('write is already pending')
    releaseWrite?.()
    await pending
    writer.seal()
    await expect(writer.emit(record)).rejects.toThrow('already sealed')
    output.destroy()
  })

  it('permanently fails after an audit write error', async () => {
    const writeError = new Error('audit pipe broke')
    let writes = 0
    const output = new Writable({
      write(_chunk, _encoding, callback) {
        writes += 1
        callback(writeError)
      },
    })
    const writer = createAuditWriter({ output, runId: 'run-123', now: fixedTime })
    const record = {
      type: 'tool.input' as const,
      toolCallId: 'call-1',
      toolName: 'shell',
      payload: { text: '{}', truncated: false },
    }

    await expect(writer.emit(record)).rejects.toMatchObject({ name: 'AuditOutputError' })
    await expect(writer.emit(record)).rejects.toMatchObject({ name: 'AuditOutputError' })
    expect(() => writer.seal()).toThrow('audit pipe broke')
    expect(writes).toBe(1)
  })
})
