import { mkdtemp, readFile, rm, stat } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { Readable } from 'node:stream'

import { describe, expect, it } from 'vitest'

import { saveLiveAudit, validateLiveAudit } from '../scripts/live-audit.js'

const runId = 'live-run-1'
const timestamp = '2026-09-24T00:00:00.000Z'

function line(sequence: number, type: 'tool.input' | 'tool.output', payload: string): string {
  return JSON.stringify({
    auditVersion: 1,
    runId,
    sequence,
    timestamp,
    type,
    toolCallId: 'call-1',
    toolName: 'submission_submit_response',
    ...(type === 'tool.output' ? { status: 'succeeded' } : {}),
    payload: { text: payload, truncated: false },
  })
}

describe('live audit validation', () => {
  it('retains the audit stream in a private file', async () => {
    const directory = await mkdtemp(path.join(tmpdir(), 'axernel-live-audit-test-'))
    const destination = path.join(directory, 'audit.ndjson')
    const audit = `${line(1, 'tool.input', '{}')}\n${line(2, 'tool.output', '{}')}\n`
    try {
      await saveLiveAudit(Readable.from([audit]), destination)

      expect(await readFile(destination, 'utf8')).toBe(audit)
      expect((await stat(destination)).mode & 0o777).toBe(0o600)
    } finally {
      await rm(directory, { recursive: true, force: true })
    }
  })

  it('accepts a correlated input and output pair', () => {
    const audit = [
      line(1, 'tool.input', '{"kind":"result"}'),
      line(2, 'tool.output', '{"accepted":true}'),
    ].join('\n')

    expect(validateLiveAudit(audit, runId, ['secret-token'])).toEqual({
      recordCount: 2,
      toolCallCount: 1,
      toolNames: ['submission_submit_response'],
    })
  })

  it('rejects missing or duplicate tool records and incorrect sequence numbers', () => {
    expect(() => validateLiveAudit(line(1, 'tool.input', '{}'), runId, [])).toThrow('missing output')
    expect(() =>
      validateLiveAudit([line(1, 'tool.input', '{}'), line(2, 'tool.input', '{}')].join('\n'), runId, []),
    ).toThrow('duplicate input')
    expect(() =>
      validateLiveAudit([line(1, 'tool.input', '{}'), line(3, 'tool.output', '{}')].join('\n'), runId, []),
    ).toThrow('sequence')
  })

  it('rejects a different run ID and leaked secrets without echoing their values', () => {
    const audit = [line(1, 'tool.input', '{"key":"secret-token"}'), line(2, 'tool.output', '{}')].join('\n')
    expect(() => validateLiveAudit(audit, runId, ['secret-token'])).toThrow('known secret')
    expect(() => validateLiveAudit(audit, 'another-run', [])).toThrow('run ID')

    const escapedSecret = 'quoted"\nkey'
    const escapedAudit = [
      line(1, 'tool.input', JSON.stringify({ key: escapedSecret })),
      line(2, 'tool.output', '{}'),
    ].join('\n')
    expect(() => validateLiveAudit(escapedAudit, runId, [escapedSecret])).toThrow('known secret')
  })

  it('rejects malformed and empty audit streams', () => {
    expect(() => validateLiveAudit('', runId, [])).toThrow('empty')
    expect(() => validateLiveAudit('not-json', runId, [])).toThrow('invalid')
  })
})
