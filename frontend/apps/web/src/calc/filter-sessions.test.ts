import { expect, it } from 'vitest'
import { RunStatusPhase, SessionSort, SessionState } from '@/api/contract'
import { sessionQuery, sift } from './filter-sessions'
import type { LastRun } from './last-runs'

const ran = (id: string, phase: RunStatusPhase, state = SessionState.SESSION_STATE_IDLE) => ({ session: { id, state }, run: { status: { phase } } }) as LastRun

it('asks the platform for the states behind a view', () => {
  expect(sessionQuery({ view: 'reply', search: '' })).toEqual({
    states: [SessionState.SESSION_STATE_REQUIRES_ACTION],
    agentId: undefined,
    search: undefined,
    sort: SessionSort.SESSION_SORT_NEWEST,
  })
})

it('does not call a run that stopped to ask a question completed', () => {
  const sessions = [ran('done', RunStatusPhase.Completed), ran('asking', RunStatusPhase.Completed, SessionState.SESSION_STATE_REQUIRES_ACTION), ran('broke', RunStatusPhase.Failed)]
  expect(sift('completed', sessions).map(({ session }) => session.id)).toEqual(['done'])
  expect(sift('failed', sessions).map(({ session }) => session.id)).toEqual(['broke'])
})
