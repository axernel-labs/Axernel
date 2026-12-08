import { describe, expect, it } from 'vitest'
import { backoffDelayMs, CONNECTED, onStreamDropped, onStreamOpened, STREAM_ERRORED, WAITING } from './connection-state'

describe('backoffDelayMs', () => {
  it('grows with each attempt and is capped at a bound', () => {
    const delays = [0, 1, 2, 3, 4, 5, 6].map(backoffDelayMs)
    expect(delays).toEqual([...delays].sort((a, b) => a - b))
    expect(delays[5]).toBe(delays[6]) // capped
  })
})

describe('connection FSM', () => {
  it('starts connected', () => {
    expect(CONNECTED).toEqual({ phase: 'connected', attempt: 0 })
  })

  it('a dropped stream moves to reconnecting with an incremented attempt', () => {
    const next = onStreamDropped(CONNECTED)
    expect(next).toEqual({ phase: 'reconnecting', attempt: 1 })
  })

  it('reconnecting keeps the phase across repeated drops until attempts run out, then gives up', () => {
    let state = CONNECTED
    for (let i = 0; i < 20 && state.phase !== 'unavailable'; i++) state = onStreamDropped(state)
    expect(state.phase).toBe('unavailable')
    expect(state.reason).toBe('exhausted')
  })

  it('a reconnect the platform accepted resets the attempts before any record arrives', () => {
    const reconnecting = onStreamDropped(onStreamDropped(CONNECTED))
    expect(onStreamOpened(reconnecting)).toEqual(CONNECTED)
  })

  it('an accepted stream leaves a run still waiting for its sandbox alone', () => {
    expect(onStreamOpened(WAITING)).toBe(WAITING)
  })

  it('a lost stream source goes straight to unavailable, no retry', () => {
    expect(STREAM_ERRORED).toEqual({ phase: 'unavailable', attempt: 0, reason: 'stream-error' })
  })
})
