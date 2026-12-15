import { APIErrorCode, type components, type SessionSort, type SessionState } from './contract'
import { platformFetch } from './client'
import { MCP_CREDENTIAL_REFUSALS } from './mcp-authorizations'
import { CLOSE_BLOCKED_WHILE_RUNNING } from '@/calc/session-state'
import { MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { withRefusals } from './refusals'
import { getCurrentProjectId, projectPath, seg } from './scope'

export type Session = components['schemas']['Session']
export type SessionUsage = components['schemas']['SessionUsage']
export type CreateSessionRequest = components['schemas']['CreateSessionRequest']

export type SessionFilter = {
  /** Sessions in any of these states. */
  states?: SessionState[]
  /** Every pair must match the session's metadata. */
  metadata?: Record<string, string>
  agentId?: string
  /** Part of the name, ignoring case. */
  search?: string
  /** Oldest first when left out. */
  sort?: SessionSort
}

export function sessionsPath(): string {
  return `${projectPath()}/sessions`
}

function filterQuery({ states, metadata, agentId, search, sort }: SessionFilter): string {
  const params = new URLSearchParams()
  if (states?.length) params.set('state', states.join(','))
  const pairs = Object.entries(metadata ?? {})
  if (pairs.length) params.set('metadataSelector', pairs.map(([key, value]) => `${key}=${value}`).join(','))
  if (agentId) params.set('agentId', agentId)
  if (search) params.set('search', search)
  if (sort) params.set('sort', sort)
  const query = params.toString()
  return query ? `&${query}` : ''
}

export async function listSessions(filter: SessionFilter = {}, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<Session>> {
  return platformFetch<Page<Session>>(`${sessionsPath()}?${pageQuery(page, pageSize)}${filterQuery(filter)}`)
}

export async function createSession(input: CreateSessionRequest): Promise<Session> {
  return withRefusals(
    platformFetch<Session>(sessionsPath(), { method: 'POST', body: JSON.stringify(input) }),
    MCP_CREDENTIAL_REFUSALS,
  )
}

/** Whether this tab still shows the session's project. */
export function isInCurrentProject(session: Session): boolean {
  return session.projectId === getCurrentProjectId()
}

export async function getSession(sessionId: string): Promise<Session> {
  return platformFetch<Session>(`${sessionsPath()}/${seg(sessionId)}`)
}

/** Model usage summed over the session's recorded runs. */
export async function getSessionUsage(sessionId: string): Promise<SessionUsage> {
  return platformFetch<SessionUsage>(`${sessionsPath()}/${seg(sessionId)}/usage`)
}

/** New runs are refused afterwards with 409 `session_closed`. */
export async function closeSession(sessionId: string): Promise<Session> {
  return withRefusals(platformFetch<Session>(`${sessionsPath()}/${seg(sessionId)}/close`, { method: 'POST' }), {
    [APIErrorCode.session_has_unfinished_run]: CLOSE_BLOCKED_WHILE_RUNNING,
  })
}
