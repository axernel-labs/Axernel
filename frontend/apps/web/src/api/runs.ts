import { APIErrorCode, type components } from './contract'
import { platformFetch } from './client'
import { MCP_CREDENTIAL_REFUSALS } from './mcp-authorizations'
import { fetchAllPages, MAX_PAGE_SIZE, pageQuery, type Page } from './pagination'
import { withRefusals, type Refusals } from './refusals'
import { projectPath, seg } from './scope'
import { sessionsPath } from './sessions'
import { streamEvents, type StreamOptions, type StreamStop } from './sse/stream'

export type Run = components['schemas']['Run']
export type RunArtifact = components['schemas']['RunArtifact']
export type RunEvent = components['schemas']['RunEvent']
export type AuditRecord = components['schemas']['AuditRecord']
export type CreateRunRequest = components['schemas']['CreateRunRequest']
export type RunQuestion = components['schemas']['RunQuestion']
export type RunReplyAnswer = components['schemas']['RunReplyAnswer']
export type AttachmentInput = components['schemas']['AttachmentInput']

const RUN_REFUSALS: Refusals = {
  ...MCP_CREDENTIAL_REFUSALS,
  [APIErrorCode.session_closed]: 'This session was closed, so the run was not started.',
  [APIErrorCode.input_required]: 'The agent asked a question in the meantime. Answer it to continue.',
  [APIErrorCode.input_request_superseded]: 'The agent is no longer waiting for these answers, so they were not sent.',
}

function runsPath(sessionId: string): string {
  return `${sessionsPath()}/${seg(sessionId)}/runs`
}

/**
 * Starts a run. `idempotencyKey` is required by the platform: mint one per
 * draft and send the same key again when retrying that draft, so a retry
 * after a dropped answer never starts a second run.
 * Addressed by the session's own project, not the tab's: a project switch
 * while a session is being created must not send its first run elsewhere.
 */
export async function createRun(session: { projectId: string; sessionId: string }, input: CreateRunRequest, idempotencyKey: string): Promise<Run> {
  return withRefusals(
    platformFetch<Run>(`${projectPath(session.projectId)}/sessions/${seg(session.sessionId)}/runs`, {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey },
      body: JSON.stringify(input),
    }),
    RUN_REFUSALS,
  )
}

export async function listRuns(sessionId: string, page = 1, pageSize = MAX_PAGE_SIZE): Promise<Page<Run>> {
  return platformFetch<Page<Run>>(`${runsPath(sessionId)}?${pageQuery(page, pageSize)}`)
}

/** Every run of the session, newest first (the API's own order). */
export function listAllRuns(sessionId: string): Promise<Run[]> {
  return fetchAllPages((page, pageSize) => listRuns(sessionId, page, pageSize))
}

export async function getRun(sessionId: string, runId: string): Promise<Run> {
  return platformFetch<Run>(`${runsPath(sessionId)}/${seg(runId)}`)
}

export function runArtifactsZipPath(sessionId: string, runId: string): string {
  return `${runsPath(sessionId)}/${seg(runId)}/artifacts.zip`
}

/** Accepted (202) before the run has stopped: keep reading the run. */
export async function cancelRun(sessionId: string, runId: string): Promise<Run> {
  return platformFetch<Run>(`${runsPath(sessionId)}/${seg(runId)}/cancel`, { method: 'POST' })
}

export type { StreamOptions }

/** The run's live activity (`RunEvent` frames). Resolves when the stream
 *  ends; see `streamEvents` for the contract. */
export function streamRunEvents(sessionId: string, runId: string, options: StreamOptions<RunEvent>): Promise<StreamStop> {
  return streamEvents(`${runsPath(sessionId)}/${seg(runId)}/events`, options)
}

/** Redacted tool inputs and outputs (`AuditRecord` frames). */
export function streamRunAudit(sessionId: string, runId: string, options: StreamOptions<AuditRecord>): Promise<StreamStop> {
  return streamEvents(`${runsPath(sessionId)}/${seg(runId)}/audit`, options)
}
