import { RunStatusPhase } from '@/api/contract'

type RunStatusLike = {
  phase: RunStatusPhase
  executionStartedAt?: string
  executionCompletedAt?: string
}

const TERMINAL_PHASES: string[] = [RunStatusPhase.Completed, RunStatusPhase.Failed, RunStatusPhase.Cancelled]

/** A run past its last phase: nothing about it moves again. */
export function isTerminalPhase(phase: string): boolean {
  return TERMINAL_PHASES.includes(phase)
}

export type RailStage = { key: RunStatusPhase; label: string; status: 'done' | 'active' | 'todo' }

/** The four marks on the rail of a run in flight. A run past the rail reads
 *  as every mark landed: its outcome, not the rail, says how it ended. */
const RAIL_ORDER: RunStatusPhase[] = [RunStatusPhase.Pending, RunStatusPhase.Preparing, RunStatusPhase.Running, RunStatusPhase.Publishing]

export function phaseStages(phase: string): RailStage[] {
  const current = RAIL_ORDER.indexOf(phase as RunStatusPhase)
  return RAIL_ORDER.map((key, index) => ({
    key,
    label: key,
    status: current === -1 || index < current ? 'done' : index === current ? 'active' : 'todo',
  }))
}

export type RunRailMark = { tone: 'ok' | 'amber' | 'err' | 'muted'; shape: 'solid' | 'ring' | 'spinner' }

const SETTLED_MARK: Partial<Record<string, RunRailMark>> = {
  [RunStatusPhase.Completed]: { tone: 'ok', shape: 'solid' },
  [RunStatusPhase.Failed]: { tone: 'err', shape: 'ring' },
  [RunStatusPhase.Cancelled]: { tone: 'muted', shape: 'ring' },
}

/** A run's mark on the session timeline: solid once it finished, a hollow
 *  ring when it never did, the spinner while it is in flight. */
export function runRailMark(phase: string): RunRailMark {
  return SETTLED_MARK[phase] ?? { tone: 'muted', shape: 'spinner' }
}

/** Where a failed run stopped, read from how far it got: before the agent
 *  started it was still preparing, before the agent finished it was running,
 *  after that it was publishing. */
export function failedDuring(status: RunStatusLike): RunStatusPhase {
  if (!status.executionStartedAt) return RunStatusPhase.Preparing
  if (!status.executionCompletedAt) return RunStatusPhase.Running
  return RunStatusPhase.Publishing
}

/** Whole seconds between two timestamps, or null until both exist. */
export function secondsBetween(from: string | undefined, to: string | undefined): number | null {
  if (!from || !to) return null
  return Math.max(0, Math.round((new Date(to).getTime() - new Date(from).getTime()) / 1000))
}

/** Whole seconds left before a run that started at `startedAt` reaches its
 *  time limit, never negative; null before the agent has started. */
export function secondsLeft(startedAt: string | undefined, timeoutMinutes: number, now: number): number | null {
  if (!startedAt) return null
  return Math.max(0, Math.round((new Date(startedAt).getTime() + timeoutMinutes * 60_000 - now) / 1000))
}

/** mm:ss, or h:mm:ss past an hour. */
export function formatCountdown(totalSeconds: number): string {
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return hours > 0 ? `${hours}:${pad(minutes)}:${pad(seconds)}` : `${pad(minutes)}:${pad(seconds)}`
}
