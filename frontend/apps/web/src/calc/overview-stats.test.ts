import { describe, expect, it } from 'vitest'
import { RunStatusPhase, RunUsageState, SessionState } from '@/api/contract'
import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { attentionItems, busiestDay, costFigure, overviewActivity, runOutcomes, sessionMix, type RunSample } from './overview-stats'

const NOW = new Date('2026-12-08T12:00:00Z')

function session(id: string, overrides: Partial<Session> = {}): Session {
  return { id, name: `Session ${id}`, agentId: 'agent-a', state: SessionState.SESSION_STATE_IDLE, requiredActions: [], updatedAt: '2026-12-08T10:00:00Z', ...overrides } as Session
}

function sample(id: string, createdAt: string, phase = RunStatusPhase.Completed, usage?: Run['usage'], owner = session('s1')): RunSample {
  const run = { id, sessionId: owner.id, createdAt, updatedAt: createdAt, status: { phase }, usage } as Run
  return { run, session: owner }
}

const recorded = (costUsd?: string): Run['usage'] => ({
  state: RunUsageState.RUN_USAGE_STATE_RECORDED,
  inputTokens: 100,
  outputTokens: 20,
  cacheReadInputTokens: 0,
  cacheWriteInputTokens: 0,
  reasoningOutputTokens: 0,
  requests: 1,
  failedRequests: 0,
  costUsd,
})

describe('overviewActivity', () => {
  it('puts each run on the UTC day it was created and keeps quiet days', () => {
    const activity = overviewActivity([sample('r1', '2026-12-08T01:00:00Z'), sample('r2', '2026-12-06T01:00:00Z')], new Map(), NOW, 7)

    expect(activity.days.map((day) => day.runs)).toEqual([0, 0, 0, 0, 1, 0, 1])
  })

  it('counts tokens only from recorded usage', () => {
    const activity = overviewActivity([sample('r1', '2026-12-08T01:00:00Z', RunStatusPhase.Completed, recorded('0.01')), sample('r2', '2026-12-08T02:00:00Z')], new Map(), NOW, 7)

    expect(activity.totals).toMatchObject({ runs: 2, tokens: 120, recordedRuns: 1, pricedRuns: 1 })
  })

  it('ranks agents by runs, under their names', () => {
    const other = session('s2', { agentId: 'agent-b' })
    const activity = overviewActivity(
      [sample('r1', '2026-12-08T01:00:00Z'), sample('r2', '2026-12-08T01:00:00Z', RunStatusPhase.Completed, undefined, other), sample('r3', '2026-12-08T01:00:00Z', RunStatusPhase.Completed, undefined, other)],
      new Map([['agent-b', 'Triage']]),
      NOW,
      7,
    )

    expect(activity.topAgents[0]).toMatchObject({ name: 'Triage', runs: 2 })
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

it.each([
  ['nothing recorded', { runs: 2, sessions: 1, tokens: 0, costUsd: 0, recordedRuns: 0, pricedRuns: 0 }, '-'],
  ['every run priced', { runs: 2, sessions: 1, tokens: 0, costUsd: 0.5, recordedRuns: 2, pricedRuns: 2 }, '$0.5000'],
])('shows the cost with %s', (_, totals, amount) => {
  expect(costFigure(totals).amount).toBe(amount)
})

it('names no busiest day when nothing ran', () => {
  expect(busiestDay([{ day: '2026-12-08', runs: 0, tokens: 0, sessions: 0 }])).toBeNull()
})
