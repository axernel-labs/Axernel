import { SessionSort, type SessionState } from '@/api/contract'
import type { SessionFilter } from '@/api/sessions'

export const ALL = 'all'

export type SessionFilters = {
  query: string
  /** A `SessionState`, or `ALL`. */
  state: string
  agentId: string
}

export const INITIAL_SESSION_FILTERS: SessionFilters = { query: '', state: ALL, agentId: ALL }

/** What to ask the platform for: the toolbar's filters, newest first. */
export function sessionQuery({ state, agentId, query }: SessionFilters): SessionFilter {
  return {
    states: state === ALL ? undefined : [state as SessionState],
    agentId: agentId === ALL ? undefined : agentId,
    search: query.trim() || undefined,
    sort: SessionSort.SESSION_SORT_NEWEST,
  }
}
