import { APIErrorCode, type components, type SessionState } from './contract'
import { platformFetch } from './client'
import { newestPageNumbers } from '@/calc/recent-pages'
import { CLOSE_BLOCKED_WHILE_RUNNING } from '@/calc/session-state'
import { mapBounded } from '@/lib/map-bounded'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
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
}

export function sessionsPath(): string {
  return `${projectPath()}/sessions`
}

function filterQuery({ states, metadata }: SessionFilter): string {
  const params = new URLSearchParams()
  if (states?.length) params.set('state', states.join(','))
  const pairs = Object.entries(metadata ?? {})
  if (pairs.length) params.set('metadataSelector', pairs.map(([key, value]) => `${key}=${value}`).join(','))
  const query = params.toString()
  return query ? `&${query}` : ''
}

/** Oldest first, the API's own order. */
export async function listSessions(filter: SessionFilter = {}, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<Session>> {
  return platformFetch<Page<Session>>(`${sessionsPath()}?${pageQuery(page, pageSize)}${filterQuery(filter)}`)
}

export function listAllSessions(filter: SessionFilter = {}): Promise<Session[]> {
  return fetchAllPages((page, pageSize) => listSessions(filter, page, pageSize))
}

export async function createSession(input: CreateSessionRequest): Promise<Session> {
  return platformFetch<Session>(sessionsPath(), { method: 'POST', body: JSON.stringify(input) })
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

// Overview and Usage both read the newest sessions and then one request per
// session, so both stay bounded however large the project grows.

/** The newest `limit` sessions, newest first, and how many the project has.
 *  The API lists oldest first, so the newest live on the last pages. */
export async function listRecentSessions(limit: number, filter: SessionFilter = {}): Promise<{ sessions: Session[]; total: number }> {
  const first = await listSessions(filter, 1, MAX_PAGE_SIZE)
  const rest = await Promise.all(newestPageNumbers(first.totalPages, MAX_PAGE_SIZE, limit).map((page) => listSessions(filter, page, MAX_PAGE_SIZE)))
  const all = [first, ...rest].flatMap((page) => page.items)
  return { sessions: all.slice(-limit).reverse(), total: first.total }
}

/** Each session with its usage. */
export function listSessionUsage(sessions: Session[]): Promise<{ session: Session; usage: SessionUsage }[]> {
  return mapBounded(sessions, async (session) => ({ session, usage: await getSessionUsage(session.id) }))
}
