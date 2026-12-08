import { describe, expect, it } from 'vitest'
import { INITIAL_SESSION_FILTERS, visibleSessions } from './filter-sessions'

const session = (id: string, name: string, agentId: string, createdAt: string) => ({ id, name, agentId, createdAt })

const SESSIONS = [
  session('s1', 'Release notes', 'a1', '2026-12-01T09:00:00Z'),
  session('s2', 'Capital cities', 'a2', '2026-12-02T09:00:00Z'),
  session('s3', 'Release checklist', 'a2', '2026-12-03T09:00:00Z'),
]

describe('visibleSessions', () => {
  it('lists the newest first', () => {
    expect(visibleSessions(SESSIONS, INITIAL_SESSION_FILTERS).map((each) => each.id)).toEqual(['s3', 's2', 's1'])
  })

  it('narrows by a name search, ignoring case', () => {
    expect(visibleSessions(SESSIONS, { ...INITIAL_SESSION_FILTERS, query: 'release' }).map((each) => each.id)).toEqual(['s3', 's1'])
  })

  it('narrows to one agent', () => {
    expect(visibleSessions(SESSIONS, { ...INITIAL_SESSION_FILTERS, agentId: 'a2' }).map((each) => each.id)).toEqual(['s3', 's2'])
  })
})
