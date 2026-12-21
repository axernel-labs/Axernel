import { MCPAuthorizationConditionStatus, RunStatusPhase, SessionState } from '@/api/contract'
import type { Agent } from '@/api/agents'
import type { MCPAuthorization } from '@/api/mcp-authorizations'
import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { NEEDS_REPLY, statusVariant } from './status-variant'
import { mcpAuthorizationReadiness } from './resource-condition'

/** An agent's newest session, and the run it last did. A session that has not
 *  run yet has no run. */
export type LastRun = { session: Session; run: Run | null }

/** Each agent's first session in a newest-first list. */
export function newestSessionByAgent(sessions: Session[]): Map<string, Session> {
  const newest = new Map<string, Session>()
  for (const session of sessions) if (!newest.has(session.agentId)) newest.set(session.agentId, session)
  return newest
}

export type RunTone = 'muted' | 'danger' | 'warn' | 'info'

/** What an agent's row says about its last run. */
export function lastRunSummary(last: LastRun | undefined): { word: string; tone: RunTone; at?: string } {
  if (!last) return { word: 'Never run', tone: 'muted' }
  const at = last.run?.createdAt ?? last.session.createdAt
  if (last.session.state === SessionState.SESSION_STATE_REQUIRES_ACTION) return { word: NEEDS_REPLY, tone: 'warn', at }
  switch (last.run?.status.phase) {
    case RunStatusPhase.Failed:
      return { word: 'Failed', tone: 'danger', at }
    case RunStatusPhase.Cancelled:
      return { word: 'Cancelled', tone: 'muted', at }
    case RunStatusPhase.Completed:
      return { word: 'Completed', tone: 'muted', at }
    case undefined:
      return { word: last.session.latestRunId ? 'Status unavailable' : 'No runs yet', tone: 'muted', at }
    default:
      return { word: 'Running', tone: 'info', at }
  }
}

export type AgentFilter = 'all' | 'failed' | 'never'
export type AgentSort = 'recent' | 'name'

export function arrangeAgents(agents: Agent[], lastRuns: Map<string, LastRun>, filter: AgentFilter, sort: AgentSort): Agent[] {
  const kept = agents.filter((agent) => {
    const last = lastRuns.get(agent.id)
    if (filter === 'failed') return last?.run?.status.phase === RunStatusPhase.Failed
    return filter === 'all' || !last
  })
  const ranAt = (agent: Agent) => lastRunSummary(lastRuns.get(agent.id)).at ?? ''
  return kept.sort((a, b) => (sort === 'recent' && ranAt(b).localeCompare(ranAt(a))) || a.name.localeCompare(b.name))
}

/** An authorization that worked and no longer does, or never will until
 *  someone acts: an expired consent, refused credentials. */
export function authorizationFailed(authorization: MCPAuthorization): boolean {
  const refused = authorization.status.conditions?.some((condition) => condition.status === MCPAuthorizationConditionStatus.False)
  return Boolean(refused) && statusVariant('mcpAuthorization', mcpAuthorizationReadiness(authorization).reason) === 'error'
}
