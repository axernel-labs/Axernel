import { http, HttpResponse, type HttpHandler } from 'msw'
import { AuditRecordStatus, AuditRecordType, RunEventStatus, RunEventType, RunStatusPhase, RunUsageState, type components } from '@/api/contract'
import { found, newId, NOW, now, pageOf, PREVIEW_ARTIFACT_ID, PREVIEW_RUN_ID, PREVIEW_SESSION_ID } from '../respond'

type Run = components['schemas']['Run']
type RunEvent = components['schemas']['RunEvent']
type AuditRecord = components['schemas']['AuditRecord']
type CreateRunRequest = components['schemas']['CreateRunRequest']

export const previewRuns = (): Run[] => [
  {
    id: PREVIEW_RUN_ID, sessionId: PREVIEW_SESSION_ID,
    spec: { input: { data: { task: 'Draft the notes for release 4.2' } }, timeoutMinutes: 15 },
    status: {
      phase: RunStatusPhase.Completed, submission: { result: { value: { summary: 'Release 4.2 adds organisation switching.' } } },
      artifacts: [{ name: 'notes', artifactId: PREVIEW_ARTIFACT_ID, relativePath: 'release-notes.md', sizeBytes: 42, mediaType: 'text/markdown' }],
      checkpoint: { sizeBytes: 4108 },
      executionStartedAt: NOW, executionCompletedAt: NOW, completedAt: NOW,
    },
    usage: {
      state: RunUsageState.RUN_USAGE_STATE_RECORDED, inputTokens: 18200, cacheReadInputTokens: 4000, cacheWriteInputTokens: 0, outputTokens: 2100,
      reasoningOutputTokens: 600, requests: 7, failedRequests: 0, costUsd: '0.0861', recordedAt: NOW,
    },
    createdAt: NOW, updatedAt: NOW,
  },
]

function previewEvents(runId: string): RunEvent[] {
  const base = { runId, runAttempt: 1, timestamp: NOW }
  return [
    { ...base, sequence: 1, type: RunEventType.execution_started },
    { ...base, sequence: 2, type: RunEventType.assistant_message, text: 'Reading the merged pull requests.', truncated: false },
    { ...base, sequence: 3, type: RunEventType.tool_started, toolCallId: 'call-1', toolName: 'write' },
    { ...base, sequence: 4, type: RunEventType.tool_completed, toolCallId: 'call-1', toolName: 'write', status: RunEventStatus.succeeded },
    { ...base, sequence: 5, type: RunEventType.execution_finished, status: RunEventStatus.completed, sessionId: PREVIEW_SESSION_ID },
  ]
}

/** Every recorded event, then `stream.end`, as the platform frames them. */
function eventStream(runId: string): string {
  const frames = previewEvents(runId).map((event) => `id: preview:${event.sequence}\nevent: ${event.type}\ndata: ${JSON.stringify(event)}\n\n`)
  return `${frames.join('')}event: stream.end\ndata: {}\n\n`
}

function auditStream(runId: string): string {
  const base = { runId, runAttempt: 1, timestamp: NOW, toolCallId: 'call-1', toolName: 'write' }
  const records: AuditRecord[] = [
    { ...base, sequence: 1, type: AuditRecordType.tool_input, payload: { text: '{"path":"/workspace/artifacts/notes.md"}', truncated: false } },
    { ...base, sequence: 2, type: AuditRecordType.tool_output, status: AuditRecordStatus.succeeded, payload: { text: 'Wrote 9 lines.', truncated: false } },
  ]
  return `${records.map((record) => `id: preview:${record.sequence}\nevent: ${record.type}\ndata: ${JSON.stringify(record)}\n\n`).join('')}event: stream.end\ndata: {}\n\n`
}

export function runHandlers(runs = previewRuns()): HttpHandler[] {
  const base = '/api/v1/projects/:projectId/sessions/:sessionId/runs'
  return [
    http.get(base, ({ params, request }) => pageOf(runs.filter((run) => run.sessionId === params.sessionId), request)),
    http.post(base, async ({ params, request }) => {
      const input = (await request.json()) as CreateRunRequest
      // Attachments are left out: the platform resolves each file's name and type.
      const runInput = 'reply' in input.input ? { reply: input.input.reply } : { data: input.input.data }
      const run: Run = {
        id: newId(), sessionId: String(params.sessionId), spec: { input: runInput, timeoutMinutes: input.timeoutMinutes ?? 15 },
        status: { phase: RunStatusPhase.Pending }, createdAt: now(), updatedAt: now(),
      }
      runs.push(run)
      return HttpResponse.json(run, { status: 201 })
    }),
    http.get(`${base}/:runId`, ({ params }) => found(runs, params.runId)),
    // The platform accepts a cancel before the run stops; here it stops at once.
    http.post(`${base}/:runId/cancel`, ({ params }) => {
      const run = runs.find((candidate) => candidate.id === params.runId)
      if (!run) return found(runs, params.runId)
      run.cancellationRequestedAt = now()
      run.status = { ...run.status, phase: RunStatusPhase.Cancelled, completedAt: now() }
      return HttpResponse.json(run, { status: 202 })
    }),
    http.get(`${base}/:runId/events`, ({ params }) =>
      new HttpResponse(eventStream(String(params.runId)), { headers: { 'Content-Type': 'text/event-stream' } }),
    ),
    http.get(`${base}/:runId/audit`, ({ params }) => new HttpResponse(auditStream(String(params.runId)), { headers: { 'Content-Type': 'text/event-stream' } })),
  ]
}
