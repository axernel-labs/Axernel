import { describe, expect, it } from 'vitest'
import { RunStatusPhase, SessionState } from '@/api/contract'
import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import type { ProjectUsage, UsageTotals } from '@/api/usage'
import { attentionItems, busiestDay, overviewActivity, runOutcomes, sessionMix, type RunSample } from './overview-stats'

const NOW = new Date('2026-12-08T12:00:00Z')

function session(id: string, overrides: Partial<Session> = {}): Session {
  return { id, name: `Session ${id}`, agentId: 'agent-a', state: SessionState.SESSION_STATE_IDLE, requiredActions: [], updatedAt: '2026-12-08T10:00:00Z', ...overrides } as Session
}

function sample(id: string, createdAt: string, phase = RunStatusPhase.Completed): RunSample {
  const owner = session('s1')
  const run = { id, sessionId: owner.id, createdAt, updatedAt: createdAt, status: { phase } } as Run
  return { run, session: owner }
}

function usage(overrides: Partial<UsageTotals> = {}): UsageTotals {
  return {
    sessions: 1, recordedRuns: 1, pendingRuns: 0, unavailableRuns: 0, unpricedRuns: 0, inputTokens: 100, cacheReadInputTokens: 0, cacheWriteInputTokens: 0,
    outputTokens: 20, reasoningOutputTokens: 0, requests: 1, failedRequests: 0, costUsd: '0.01', ...overrides,
  }
}

function report(overrides: Partial<ProjectUsage> = {}): ProjectUsage {
  return { totals: usage(), byDay: [], byAgent: [], sessions: [], ...overrides }
}

describe('overviewActivity', () => {
  it('counts every run of the project, measured or not', () => {
    const activity = overviewActivity(report({ totals: usage({ recordedRuns: 3, pendingRuns: 2, unavailableRuns: 1 }) }), new Map(), NOW, '7')

    expect(activity.runs).toBe(6)
  })

  it('charts every day of the period, quiet days included', () => {
    const byDay = [{ day: '2026-12-06', usage: usage({ recordedRuns: 2 }) }, { day: '2026-12-08', usage: usage({ pendingRuns: 1 }) }]
    const activity = overviewActivity(report({ byDay }), new Map(), NOW, '7')

    expect(activity.days.map((day) => day.runs)).toEqual([0, 0, 0, 0, 2, 0, 2])
  })

  it('ranks agents by runs, not tokens, under their names', () => {
    const byAgent = [{ agentId: 'agent-a', usage: usage({ inputTokens: 9000 }) }, { agentId: 'agent-b', usage: usage({ recordedRuns: 3 }) }]
    const activity = overviewActivity(report({ totals: usage({ recordedRuns: 4 }), byAgent }), new Map([['agent-b', 'Triage']]), NOW, '7')

    expect(activity.topAgents[0]).toMatchObject({ name: 'Triage', runs: 3, share: 0.75 })
  })
})

it('reads the completed rate over finished runs only', () => {
  const outcomes = runOutcomes([sample('r1', NOW.toISOString()), sample('r2', NOW.toISOString(), RunStatusPhase.Failed), sample('r3', NOW.toISOString(), RunStatusPhase.Running)])

  expect(outcomes).toMatchObject({ completed: 1, failed: 1, finished: 2, successRate: 0.5 })
})

it('lists waiting sessions and failed runs, newest first', () => {
  const waiting = session('s9', { state: SessionState.SESSION_STATE_REQUIRES_ACTION, updatedAt: '2026-12-08T11:00:00Z' })
  const items = attentionItems([waiting], [sample('r1', '2026-12-08T09:00:00Z', RunStatusPhase.Failed), sample('r2', '2026-12-08T10:00:00Z')])

  expect(items.map((item) => item.key)).toEqual(['input-s9', 'failed-r1'])
})

it('leaves empty states out of the session mix, in the enum order', () => {
  const mix = sessionMix({
    [SessionState.SESSION_STATE_IDLE]: 2,
    [SessionState.SESSION_STATE_RUNNING]: 0,
    [SessionState.SESSION_STATE_REQUIRES_ACTION]: 1,
    [SessionState.SESSION_STATE_CLOSED]: 0,
  })

  expect(mix.map((entry) => entry.label)).toEqual(['Idle', 'Requires action'])
})

it('names no busiest day when nothing ran', () => {
  expect(busiestDay([{ day: '2026-12-08', runs: 0, tokens: 0, sessions: 0 }])).toBeNull()
})
