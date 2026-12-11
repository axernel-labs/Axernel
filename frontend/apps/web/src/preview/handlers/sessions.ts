import { http, HttpResponse, type HttpHandler } from 'msw'
import { SessionSort, SessionState, type components } from '@/api/contract'
import {
  found, newId, notFound, NOW, now, pageOf, PREVIEW_AGENT_ID, PREVIEW_AGENT_VERSION_ID, PREVIEW_COMPUTE_PROVIDER_ID, PREVIEW_PROJECT_ID,
  PREVIEW_RUN_ID, PREVIEW_SESSION_ID,
} from '../respond'

type Session = components['schemas']['Session']
type SessionUsage = components['schemas']['SessionUsage']
type CreateSessionRequest = components['schemas']['CreateSessionRequest']

export const previewSessions = (): Session[] => [
  {
    id: PREVIEW_SESSION_ID, projectId: PREVIEW_PROJECT_ID, agentId: PREVIEW_AGENT_ID, agentVersionId: PREVIEW_AGENT_VERSION_ID,
    computeProviderId: PREVIEW_COMPUTE_PROVIDER_ID, checkpointEnabled: true, name: 'Release 4.2 notes', metadata: {},
    state: SessionState.SESSION_STATE_IDLE, latestRunId: PREVIEW_RUN_ID, attachments: [], requiredActions: [], createdAt: NOW, updatedAt: NOW,
  },
]

export const previewSessionUsage = (): SessionUsage => ({
  recordedRuns: 1, pendingRuns: 0, unavailableRuns: 0, inputTokens: 18200, cacheReadInputTokens: 4000, cacheWriteInputTokens: 0,
  outputTokens: 2100, reasoningOutputTokens: 600, requests: 7, failedRequests: 0, costUsd: '0.0861',
})

export function sessionHandlers(sessions = previewSessions()): HttpHandler[] {
  const base = '/api/v1/projects/:projectId/sessions'
  return [
    http.get(base, ({ request }) => {
      const params = new URL(request.url).searchParams
      const states = params.get('state')?.split(',')
      const agentId = params.get('agentId')
      const search = params.get('search')?.toLowerCase() ?? ''
      const matching = sessions.filter(
        (session) => (!states || states.includes(session.state)) && (!agentId || session.agentId === agentId) && session.name.toLowerCase().includes(search),
      )
      return pageOf(params.get('sort') === SessionSort.SESSION_SORT_NEWEST ? matching.reverse() : matching, request)
    }),
    http.post(base, async ({ params, request }) => {
      const input = (await request.json()) as CreateSessionRequest
      const session: Session = {
        id: newId(), projectId: String(params.projectId), agentId: PREVIEW_AGENT_ID, agentVersionId: input.agentVersionId,
        computeProviderId: input.computeProviderId ?? PREVIEW_COMPUTE_PROVIDER_ID, checkpointEnabled: input.checkpointEnabled ?? true,
        name: input.name || 'New session', metadata: input.metadata ?? {}, state: SessionState.SESSION_STATE_IDLE, attachments: [],
        requiredActions: [], createdAt: now(), updatedAt: now(),
      }
      sessions.push(session)
      return HttpResponse.json(session, { status: 201 })
    }),
    http.get(`${base}/:sessionId`, ({ params }) => found(sessions, params.sessionId)),
    http.get(`${base}/:sessionId/usage`, () => HttpResponse.json(previewSessionUsage())),
    http.post(`${base}/:sessionId/close`, ({ params }) => {
      const session = sessions.find((candidate) => candidate.id === params.sessionId)
      if (!session) return notFound()
      session.state = SessionState.SESSION_STATE_CLOSED
      session.closedAt ??= now()
      return HttpResponse.json(session)
    }),
  ]
}
