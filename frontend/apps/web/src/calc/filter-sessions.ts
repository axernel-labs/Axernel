import { RunStatusPhase, SessionSort, SessionState } from '@/api/contract'
import type { SessionFilter } from '@/api/sessions'
import type { LastRun } from './last-runs'
import { NEEDS_REPLY } from './status-variant'

export const SESSION_VIEWS = ['all', 'reply', 'running', 'idle', 'closed', 'failed', 'completed'] as const
export type SessionView = (typeof SESSION_VIEWS)[number]

export const SESSION_VIEW_LABEL: Record<SessionView, string> = {
  all: 'All',
  reply: NEEDS_REPLY,
  running: 'Running',
  idle: 'Idle',
  closed: 'Closed',
  failed: 'Last run failed',
  completed: 'Last run completed',
}

const STATES: Partial<Record<SessionView, SessionState[]>> = {
  reply: [SessionState.SESSION_STATE_REQUIRES_ACTION],
  running: [SessionState.SESSION_STATE_RUNNING],
  idle: [SessionState.SESSION_STATE_IDLE],
  closed: [SessionState.SESSION_STATE_CLOSED],
}

const PHASES: Partial<Record<SessionView, RunStatusPhase>> = {
  failed: RunStatusPhase.Failed,
  completed: RunStatusPhase.Completed,
}

/** How a run ended is not something the platform filters sessions by, so
 *  these views are sifted here from the newest page. */
export function siftedHere(view: SessionView): boolean {
  return PHASES[view] !== undefined
}

export function sift(view: SessionView, sessions: LastRun[]): LastRun[] {
  return sessions.filter(
    ({ session, run }) => run?.status.phase === PHASES[view] && session.state !== SessionState.SESSION_STATE_REQUIRES_ACTION,
  )
}

/** What to ask the platform for, newest first. */
export function sessionQuery({ view, agentId, search }: { view: SessionView; agentId?: string; search: string }): SessionFilter {
  return { states: STATES[view], agentId, search: search || undefined, sort: SessionSort.SESSION_SORT_NEWEST }
}
