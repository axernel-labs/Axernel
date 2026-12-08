export const ALL = 'all'

export type SessionFilters = {
  query: string
  /** A `SessionState`, sent to the platform as its `state` filter. */
  state: string
  agentId: string
}

export const INITIAL_SESSION_FILTERS: SessionFilters = { query: '', state: ALL, agentId: ALL }

type SessionLike = { id: string; name: string; agentId: string; createdAt: string }

/**
 * The narrowing the platform does not do, newest first: the API lists oldest
 * first and filters by state only, so the name search and the agent are
 * applied to the sessions it returned.
 */
export function visibleSessions<T extends SessionLike>(sessions: T[], { query, agentId }: SessionFilters): T[] {
  const needle = query.trim().toLowerCase()
  return sessions
    .filter((session) => (agentId === ALL || session.agentId === agentId) && (!needle || session.name.toLowerCase().includes(needle)))
    .sort((a, b) => b.createdAt.localeCompare(a.createdAt) || b.id.localeCompare(a.id))
}
