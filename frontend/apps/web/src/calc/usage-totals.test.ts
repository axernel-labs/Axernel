import { describe, expect, it } from 'vitest'
import type { ProjectUsage } from '@/api/usage'
import { ALL_TIME, costCoverage, formatCost, formatShare, INITIAL_USAGE_FILTERS, UNFILTERED_USAGE, usageDays, usageGaps, usageMeasure, usageQuery } from './usage-totals'

const NOW = new Date('2026-12-08T12:00:00Z')

function dayOf(day: string, recordedRuns = 1): ProjectUsage['byDay'][number] {
  return {
    day,
    usage: {
      sessions: 1,
      recordedRuns,
      pendingRuns: 0,
      unavailableRuns: 0,
      unpricedRuns: 0,
      inputTokens: 100,
      cacheReadInputTokens: 0,
      cacheWriteInputTokens: 0,
      outputTokens: 50,
      reasoningOutputTokens: 0,
      requests: 2,
      failedRequests: 0,
      costUsd: '0.0100',
    },
  }
}

describe('usageQuery', () => {
  it('starts a period so that today is its last day', () => {
    expect(usageQuery({ ...INITIAL_USAGE_FILTERS, period: '7' }, NOW).from).toBe('2026-12-02')
  })

  it.each([
    ['2026-12-08T23:59:59Z', '2026-12-02'],
    ['2026-12-09T00:00:00Z', '2026-12-03'],
  ])('moves on at midnight UTC, at %s', (now, from) => {
    expect(usageQuery({ ...INITIAL_USAGE_FILTERS, period: '7' }, new Date(now)).from).toBe(from)
  })

  it('asks for everything when nothing is filtered', () => {
    expect(usageQuery(UNFILTERED_USAGE, NOW)).toEqual({ from: undefined, agentId: undefined })
  })

  it('asks for one agent', () => {
    expect(usageQuery({ ...UNFILTERED_USAGE, agentId: 'agent-a' }, NOW).agentId).toBe('agent-a')
  })
})

describe('usageDays', () => {
  it('carries every day of the period, oldest first, quiet days as zero', () => {
    const days = usageDays([dayOf('2026-12-07', 3)], '7', NOW)

    expect(days.map(({ day }) => day)).toEqual(['2026-12-02', '2026-12-03', '2026-12-04', '2026-12-05', '2026-12-06', '2026-12-07', '2026-12-08'])
    expect(days.map(({ usage }) => usage.recordedRuns)).toEqual([0, 0, 0, 0, 0, 3, 0])
  })

  it.each([
    ['at least a week', '2026-12-08', 7, '2026-12-02'],
    ['from the first day with a run', '2026-11-20', 19, '2026-11-20'],
    ['at most 90 days', '2026-01-01', 90, '2026-09-10'],
  ])('charts all time %s', (_, firstRun, count, firstDay) => {
    const days = usageDays([dayOf(firstRun)], ALL_TIME, NOW)

    expect(days).toHaveLength(count)
    expect(days[0].day).toBe(firstDay)
  })
})

it('charts a week when all time has no run', () => {
  expect(usageDays([], ALL_TIME, NOW)).toHaveLength(7)
})

describe('formatCost', () => {
  it.each([
    ['no recorded run', { recordedRuns: 0, unpricedRuns: 0, costUsd: '0' }, '-'],
    ['every run priced', { recordedRuns: 2, unpricedRuns: 0, costUsd: '0.5' }, '$0.5000'],
    ['one run unpriced', { recordedRuns: 2, unpricedRuns: 1, costUsd: '0.5' }, 'at least $0.5000'],
    ['no run priced', { recordedRuns: 2, unpricedRuns: 2, costUsd: '0' }, '-'],
  ])('reads %s', (_, usage, expected) => {
    expect(formatCost(usage)).toBe(expected)
  })
})

it('says how many runs have no price', () => {
  expect(costCoverage({ recordedRuns: 5, unpricedRuns: 1 })).toBe('1 run could not be priced')
})

it('names the runs the totals leave out', () => {
  expect(usageGaps({ pendingRuns: 2, unavailableRuns: 1 })).toEqual(['2 runs still being measured', '1 run could not be measured'])
})

it('never rounds a part down to nothing', () => {
  expect(formatShare(1, 1000)).toBe('<1%')
})

describe('usageMeasure', () => {
  it('measures by cost once a recorded run was priced', () => {
    expect(usageMeasure({ recordedRuns: 2, unpricedRuns: 1 }).heading).toBe('Estimated cost')
  })

  it('falls back to tokens when no run was priced', () => {
    expect(usageMeasure({ recordedRuns: 2, unpricedRuns: 2 }).heading).toBe('Tokens')
  })
})
