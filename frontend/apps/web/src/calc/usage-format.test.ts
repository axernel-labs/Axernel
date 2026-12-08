import { describe, expect, it } from 'vitest'
import { RunUsageState, RunUsageUnavailableReason, type components } from '@/api/contract'
import { formatCost, runUsageLine, sessionUsageCoverage } from './usage-format'

type RunUsage = components['schemas']['RunUsage']

const usage = (overrides: Partial<RunUsage>): RunUsage => ({
  state: RunUsageState.RUN_USAGE_STATE_RECORDED,
  inputTokens: 10615,
  cacheReadInputTokens: 0,
  cacheWriteInputTokens: 0,
  outputTokens: 329,
  reasoningOutputTokens: 0,
  requests: 3,
  failedRequests: 0,
  ...overrides,
})

describe('formatCost', () => {
  it.each([
    ['0.0861', '$0.0861'],
    ['0.000605412', '$0.0006'],
    ['0.00000002', '<$0.0001'],
    ['0', '$0.0000'],
  ])('reads %s as %s', (cost, text) => {
    expect(formatCost(cost)).toBe(text)
  })
})

describe('runUsageLine', () => {
  it('shows recorded figures as settled', () => {
    expect(runUsageLine(usage({ costUsd: '0.000605412' }))).toEqual({ kind: 'figures', input: '10,615', output: '329', cost: '$0.0006', settled: true })
  })

  it('shows figures still being measured as not settled', () => {
    expect(runUsageLine(usage({ state: RunUsageState.RUN_USAGE_STATE_PENDING }))).toMatchObject({ kind: 'figures', settled: false, cost: null })
  })

  it('says usage is being measured before any figure came in', () => {
    expect(runUsageLine(usage({ state: RunUsageState.RUN_USAGE_STATE_PENDING, inputTokens: 0, outputTokens: 0 }))).toEqual({ kind: 'note', text: 'Measuring usage' })
  })

  it('says why usage could not be measured', () => {
    expect(
      runUsageLine(usage({ state: RunUsageState.RUN_USAGE_STATE_UNAVAILABLE, unavailableReason: RunUsageUnavailableReason.RUN_USAGE_UNAVAILABLE_REASON_DIRECT_MODEL_ACCESS })),
    ).toEqual({ kind: 'note', text: 'Usage not measured: the run called the model directly' })
  })
})

describe('sessionUsageCoverage', () => {
  const totals = { inputTokens: 0, cacheReadInputTokens: 0, cacheWriteInputTokens: 0, outputTokens: 0, reasoningOutputTokens: 0, requests: 0, failedRequests: 0 }

  it('names only the recorded runs when every run is recorded', () => {
    expect(sessionUsageCoverage({ ...totals, recordedRuns: 2, pendingRuns: 0, unavailableRuns: 0 })).toBe('2 recorded')
  })

  it('says which runs the totals leave out', () => {
    expect(sessionUsageCoverage({ ...totals, recordedRuns: 2, pendingRuns: 1, unavailableRuns: 1 })).toBe('2 recorded, 1 measuring, 1 not measured')
  })
})
