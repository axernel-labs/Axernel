import { RunStatusPhase, type components } from '@/api/contract'
import { failedDuring } from './run-phase'

type RunStatus = components['schemas']['RunStatus']
type RunQuestion = components['schemas']['RunQuestion']

export type RunOutcome =
  | { kind: 'result'; value: unknown }
  | { kind: 'needsInput'; questions: RunQuestion[] }
  | { kind: 'unableToComplete'; reason: string }
  | { kind: 'failed'; during: RunStatusPhase; code?: string; message?: string }
  | { kind: 'cancelled' }

/**
 * What the outcome block leads with. A failed or cancelled run says so
 * first; otherwise the submission, which can arrive while the run is still
 * publishing its artifacts and checkpoint. A run still working has none.
 */
export function runOutcome(status: RunStatus): RunOutcome | null {
  if (status.phase === RunStatusPhase.Failed) return { kind: 'failed', during: failedDuring(status), code: status.failure?.code, message: status.failure?.message }
  if (status.phase === RunStatusPhase.Cancelled) return { kind: 'cancelled' }
  const submission = status.submission
  if (!submission) return null
  if ('result' in submission) return { kind: 'result', value: submission.result.value }
  if ('needsInput' in submission) return { kind: 'needsInput', questions: submission.needsInput.questions }
  return { kind: 'unableToComplete', reason: submission.unableToComplete.reason }
}
