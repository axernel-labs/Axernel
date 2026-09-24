import { EventEmitter } from 'node:events'
import { PassThrough } from 'node:stream'

import { describe, expect, it } from 'vitest'

import { runMain, type ProcessHost } from '../src/main.js'

function output(stream: PassThrough): string {
  const value: unknown = stream.read()
  if (Buffer.isBuffer(value)) return value.toString('utf8')
  if (typeof value === 'string') return value
  return ''
}

describe('process entrypoint', () => {
  it('registers cancellation before waiting for request input and removes its handlers', async () => {
    const signals = new EventEmitter()
    const stdin = new PassThrough()
    const stdout = new PassThrough()
    const stderr = new PassThrough()
    const audit = new PassThrough()
    const host: ProcessHost = {
      stdin,
      stdout,
      stderr,
      audit,
      once: (signal, listener) => signals.once(signal, listener),
      off: (signal, listener) => signals.off(signal, listener),
    }

    const running = runMain(host)
    signals.emit('SIGTERM')
    expect(await running).toBe(130)
    const event = JSON.parse(output(stdout)) as { status: string; runId: string | null }
    expect(event).toMatchObject({ type: 'execution.finished', status: 'cancelled', runId: null })
    expect(signals.listenerCount('SIGINT')).toBe(0)
    expect(signals.listenerCount('SIGTERM')).toBe(0)
    expect(output(stderr)).toBe('')
  })
})
