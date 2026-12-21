import { RunStatusPhase } from '@/api/contract'
import type { Run } from '@/api/runs'
import { secondsBetween } from './run-phase'

export type StageKind = 'setup' | 'work' | 'save' | 'failed'
export type RunStage = { kind: StageKind; seconds: number }

export const STAGE_LABEL: Record<StageKind, string> = {
  setup: 'Setting up',
  work: 'Working',
  save: 'Saving',
  failed: 'Failed',
}

/** When the run ended, or `now` for one still going. */
function runEnd({ status }: Run, now: string): string {
  return status.completedAt ?? now
}

/** Where a run's time went, from the platform's own timestamps. The stage a
 *  failed run stopped in is marked failed. */
export function runStages(run: Run, now: string): RunStage[] {
  const { executionStartedAt: started, executionCompletedAt: finished, phase } = run.status
  const end = runEnd(run, now)
  const bounds: [StageKind, string | undefined, string | undefined][] = [
    ['setup', run.createdAt, started ?? end],
    ['work', started, finished ?? end],
    ['save', finished, end],
  ]
  const stages = bounds.flatMap(([kind, from, to]) => (from && to ? [{ kind, seconds: secondsBetween(from, to) ?? 0 }] : []))
  return phase === RunStatusPhase.Failed ? stages.map((stage, index) => (index === stages.length - 1 ? { ...stage, kind: 'failed' } : stage)) : stages
}

export function runSeconds(run: Run, now: string): number {
  return secondsBetween(run.createdAt, runEnd(run, now)) ?? 0
}

/** The middle run, so one slow run does not describe them all. */
export function typicalSeconds(runs: Run[]): number | null {
  const seconds = runs
    .filter(({ status }) => status.phase === RunStatusPhase.Completed && status.completedAt)
    .map((run) => runSeconds(run, run.status.completedAt!))
    .sort((a, b) => a - b)
  return seconds.length === 0 ? null : seconds[Math.floor(seconds.length / 2)]
}
