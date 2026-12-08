import { describe, expect, it } from 'vitest'
import { SessionState } from '@/api/contract'
import type { Session, SessionUsage } from '@/api/sessions'
import { ALL_TIME, costCoverage, formatCost, formatShare, initialUsageFilters, usageGaps, usageView, type SessionUsageSample } from './usage-totals'

const NOW = new Date('2026-12-08T12:00:00Z')

function usage(overrides: Partial<SessionUsage> = {}): SessionUsage {
  return {
    recordedRuns: 1,
    pendingRuns: 0,
    unavailableRuns: 0,
    inputTokens: 100,
    cacheReadInputTokens: 0,
    cacheWriteInputTokens: 0,
    outputTokens: 50,
    reasoningOutputTokens: 0,
    requests: 2,
    failedRequests: 0,
    costUsd: '0.0100',
    ...overrides,
  }
}

function sample(id: string, createdAt: string, agentId = 'agent-a', overrides: Partial<SessionUsage> = {}): SessionUsageSample {
  const session = {
    id,
    name: `Session ${id}`,
    agentId,
    state: SessionState.SESSION_STATE_IDLE,
    createdAt,
  } as Session
  return { session, usage: usage(overrides) }
}

const AGENTS = new Map([
  ['agent-a', 'Release notes'],
  ['agent-b', 'Triage'],
])

describe('usageView', () => {
  it('sums tokens, runs and cost over every session in the period', () => {
    const view = usageView([sample('1', '2026-12-08T09:00:00Z'), sample('2', '2026-12-07T09:00:00Z')], AGENTS, initialUsageFilters(), NOW)

    expect(view.totals).toMatchObject({ sessions: 2, recordedRuns: 2, inputTokens: 200, outputTokens: 100, costUsd: 0.02 })
  })

  it('leaves out a session that started before the period', () => {
    const view = usageView([sample('old', '2026-10-01T09:00:00Z')], AGENTS, { ...initialUsageFilters(), period: '7' }, NOW)

    expect(view.totals.sessions).toBe(0)
  })

  it('groups by agent, heaviest first, under the agent name', () => {
    const view = usageView(
      [sample('1', '2026-12-08T09:00:00Z', 'agent-a'), sample('2', '2026-12-08T09:00:00Z', 'agent-b', { inputTokens: 900 })],
      AGENTS,
      initialUsageFilters(),
      NOW,
    )

    expect(view.byAgent.map((row) => row.label)).toEqual(['Triage', 'Release notes'])
  })

  it('carries every day of the period, oldest first, quiet days as zero', () => {
    const view = usageView([sample('1', '2026-12-08T09:00:00Z')], AGENTS, { ...initialUsageFilters(), period: '7' }, NOW)

    expect(view.byDay).toHaveLength(7)
    expect(view.byDay[0]).toMatchObject({ key: '2026-12-02', sessions: 0 })
    expect(view.byDay[6]).toMatchObject({ key: '2026-12-08', sessions: 1 })
  })

  it('charts all time from the earliest session, at least a week', () => {
    const view = usageView([sample('1', '2026-12-08T09:00:00Z')], AGENTS, { ...initialUsageFilters(), period: ALL_TIME }, NOW)

    expect(view.byDay).toHaveLength(7)
  })

  it('searches the session name and the agent name', () => {
    const samples = [sample('1', '2026-12-08T09:00:00Z', 'agent-a'), sample('2', '2026-12-08T09:00:00Z', 'agent-b')]

    const view = usageView(samples, AGENTS, { ...initialUsageFilters(), query: 'triage' }, NOW)

    expect(view.sessions.map((row) => row.key)).toEqual(['2'])
  })
})

describe('formatCost', () => {
  it.each([
    ['no recorded run', { recordedRuns: 0, costUsd: 0, unpricedSessions: 0, sessions: 1 }, '-'],
    ['every session priced', { recordedRuns: 2, costUsd: 0.5, unpricedSessions: 0, sessions: 2 }, '$0.5000'],
    ['one session unpriced', { recordedRuns: 2, costUsd: 0.5, unpricedSessions: 1, sessions: 2 }, 'at least $0.5000'],
    ['no session priced', { recordedRuns: 2, costUsd: 0, unpricedSessions: 2, sessions: 2 }, '-'],
  ])('reads %s', (_, row, expected) => {
    expect(formatCost(row)).toBe(expected)
  })
})

it('counts a session whose recorded run has no price as unpriced', () => {
  const view = usageView([sample('1', '2026-12-08T09:00:00Z', 'agent-a', { costUsd: undefined })], AGENTS, initialUsageFilters(), NOW)

  expect(costCoverage(view.totals)).toBe('1 session had a run the platform could not price')
})

it('names the runs the totals leave out', () => {
  expect(usageGaps({ pendingRuns: 2, unavailableRuns: 1 })).toEqual(['2 runs still being measured, not counted yet', '1 run could not be measured'])
})

it('never rounds a part down to nothing', () => {
  expect(formatShare(1, 1000)).toBe('<1%')
})
