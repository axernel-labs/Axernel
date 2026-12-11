import { describe, expect, it } from 'vitest'
import { SessionSort, SessionState } from '@/api/contract'
import { INITIAL_SESSION_FILTERS, sessionQuery } from './filter-sessions'

describe('sessionQuery', () => {
  it('asks for every session, newest first, when nothing is filtered', () => {
    expect(sessionQuery(INITIAL_SESSION_FILTERS)).toEqual({ sort: SessionSort.SESSION_SORT_NEWEST })
  })

  it('sends the state, the agent and the search without its outer spaces', () => {
    expect(sessionQuery({ query: ' release ', state: SessionState.SESSION_STATE_RUNNING, agentId: 'a1' })).toEqual({
      states: [SessionState.SESSION_STATE_RUNNING],
      agentId: 'a1',
      search: 'release',
      sort: SessionSort.SESSION_SORT_NEWEST,
    })
  })

  it('does not search for spaces alone', () => {
    expect(sessionQuery({ ...INITIAL_SESSION_FILTERS, query: '  ' }).search).toBeUndefined()
  })
})
