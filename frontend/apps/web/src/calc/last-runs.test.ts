import { describe, expect, it } from 'vitest'
import type { Agent } from '@/api/agents'
import { RunStatusPhase, SessionState } from '@/api/contract'
import { arrangeAgents, lastRunSummary, newestSessionByAgent, type LastRun } from './last-runs'

const agent = (id: string) => ({ id, name: id }) as Agent

function ran(agentId: string, phase: RunStatusPhase | null, at: string, state = SessionState.SESSION_STATE_IDLE): LastRun {
  return { session: { id: `s-${agentId}`, agentId, state, createdAt: at }, run: phase && { createdAt: at, status: { phase } } } as LastRun
}

const AGENTS = ['alpha', 'beta', 'gamma'].map(agent)
const LAST = new Map([
  ['beta', ran('beta', RunStatusPhase.Completed, '2026-12-01')],
  ['gamma', ran('gamma', RunStatusPhase.Failed, '2026-12-05')],
])

describe('arrangeAgents', () => {
  it.each([
    ['all', 'recent', ['gamma', 'beta', 'alpha']],
    ['all', 'name', ['alpha', 'beta', 'gamma']],
    ['failed', 'recent', ['gamma']],
    ['never', 'recent', ['alpha']],
  ] as const)('shows %s agents by %s', (filter, sort, names) => {
    expect(arrangeAgents(AGENTS, LAST, filter, sort).map(({ name }) => name)).toEqual(names)
  })
})

it('keeps each agent its newest session', () => {
  const sessions = [ran('a', null, '2').session, ran('b', null, '1').session, { ...ran('a', null, '0').session, id: 'older' }]
  expect([...newestSessionByAgent(sessions).values()].map(({ id }) => id)).toEqual(['s-a', 's-b'])
})

it('distinguishes a missing run status from a session that has never run', () => {
  const last = ran('a', null, '1')
  last.session.latestRunId = 'run-1'
  expect(lastRunSummary(last).word).toBe('Status unavailable')
})

it.each([
  [undefined, 'Never run'],
  [ran('a', null, '1'), 'No runs yet'],
  [ran('a', RunStatusPhase.Publishing, '1'), 'Running'],
  [ran('a', RunStatusPhase.Completed, '1', SessionState.SESSION_STATE_REQUIRES_ACTION), 'Needs a reply'],
])('says how the last run went', (last, word) => {
  expect(lastRunSummary(last).word).toBe(word)
})
