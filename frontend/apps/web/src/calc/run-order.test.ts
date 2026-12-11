import { describe, expect, it } from 'vitest'
import { orderRunsOldestFirst } from './run-order'

describe('orderRunsOldestFirst', () => {
  it('reverses the API-order (newest first) list of runs to oldest first', () => {
    const runs = [
      { id: 'run-3', createdAt: '2026-01-03T00:00:00.000Z' },
      { id: 'run-2', createdAt: '2026-01-02T00:00:00.000Z' },
      { id: 'run-1', createdAt: '2026-01-01T00:00:00.000Z' },
    ]
    expect(orderRunsOldestFirst(runs).map((t) => t.id)).toEqual(['run-1', 'run-2', 'run-3'])
  })

  it('breaks a tied createdAt by id, ascending', () => {
    const runs = [
      { id: 'run-2', createdAt: '2026-01-01T00:00:00.000Z' },
      { id: 'run-1', createdAt: '2026-01-01T00:00:00.000Z' },
    ]
    expect(orderRunsOldestFirst(runs).map((t) => t.id)).toEqual(['run-1', 'run-2'])
  })

  it('does not mutate the array it was given', () => {
    const runs = [{ id: 'run-2', createdAt: '2026-01-02T00:00:00.000Z' }, { id: 'run-1', createdAt: '2026-01-01T00:00:00.000Z' }]
    const original = [...runs]
    orderRunsOldestFirst(runs)
    expect(runs).toEqual(original)
  })
})
