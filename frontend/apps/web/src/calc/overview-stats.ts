import { RunStatusPhase, RunUsageState, SessionState } from '@/api/contract'
import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { countOf } from './count-of'
import { formatUsd, NO_RECORDED_USAGE } from './usage-format'

const DAY_MS = 24 * 60 * 60 * 1000
export const ACTIVITY_PERIODS = [7, 14, 30] as const
export type ActivityPeriod = (typeof ACTIVITY_PERIODS)[number]
export const DEFAULT_PERIOD: ActivityPeriod = 14
const TOP_AGENTS = 5
const ATTENTION_ITEMS = 6

/** A run and the session it belongs to: the session names it and its agent. */
export type RunSample = { run: Run; session: Session }

type PeriodTotals = { runs: number; sessions: number; tokens: number; costUsd: number; recordedRuns: number; pricedRuns: number }

/** `day` is `YYYY-MM-DD`, UTC. */
export type ActivityDay = { day: string; runs: number; tokens: number; sessions: number }

export type AgentShare = { agentId: string; name: string; runs: number; tokens: number; /** Of the period's runs, 0 to 1. */ share: number }

export type OverviewActivity = { days: ActivityDay[]; totals: PeriodTotals; topAgents: AgentShare[] }

function runTokens(run: Run): number {
  return run.usage?.state === RunUsageState.RUN_USAGE_STATE_RECORDED ? run.usage.inputTokens + run.usage.outputTokens : 0
}

function utcDay(time: number): number {
  return Math.floor(time / DAY_MS)
}

/**
 * What the sampled runs did over the last `period` UTC days, today included,
 * each on the day it was created. A run's tokens and cost count once its
 * usage is recorded.
 */
export function overviewActivity(samples: RunSample[], agentNames: Map<string, string>, now: Date, period: number): OverviewActivity {
  const today = utcDay(now.getTime())
  const days = Array.from({ length: period }, (_, index) => ({
    day: new Date((today - period + 1 + index) * DAY_MS).toISOString().slice(0, 10),
    runs: 0,
    tokens: 0,
    sessions: new Set<string>(),
  }))
  const byAgent = new Map<string, { runs: number; tokens: number }>()
  const sessions = new Set<string>()
  const totals = { runs: 0, tokens: 0, costUsd: 0, recordedRuns: 0, pricedRuns: 0 }

  for (const { run, session } of samples) {
    const age = today - utcDay(Date.parse(run.createdAt))
    if (age < 0 || age >= period) continue
    const tokens = runTokens(run)
    const recorded = run.usage?.state === RunUsageState.RUN_USAGE_STATE_RECORDED
    totals.runs += 1
    totals.tokens += tokens
    if (recorded) totals.recordedRuns += 1
    if (recorded && run.usage?.costUsd !== undefined) {
      totals.pricedRuns += 1
      totals.costUsd += Number(run.usage.costUsd)
    }
    sessions.add(session.id)
    const agent = byAgent.get(session.agentId) ?? { runs: 0, tokens: 0 }
    byAgent.set(session.agentId, { runs: agent.runs + 1, tokens: agent.tokens + tokens })
    const day = days[period - 1 - age]
    day.runs += 1
    day.tokens += tokens
    day.sessions.add(session.id)
  }

  const topAgents = [...byAgent.entries()]
    .map(([agentId, agent]) => ({ agentId, name: agentNames.get(agentId) ?? agentId, ...agent, share: agent.runs / totals.runs }))
    .sort((a, b) => b.runs - a.runs || b.tokens - a.tokens)
    .slice(0, TOP_AGENTS)

  return {
    days: days.map((day) => ({ ...day, sessions: day.sessions.size })),
    totals: { ...totals, sessions: sessions.size },
    topAgents,
  }
}

export type RunOutcomes = {
  completed: number
  failed: number
  cancelled: number
  /** Completed, failed or cancelled: a run still going is in none of them. */
  finished: number
  /** Completed over finished, 0 to 1. Null until a run has finished. */
  successRate: number | null
}

export function runOutcomes(samples: RunSample[]): RunOutcomes {
  const count = (phase: RunStatusPhase) => samples.filter(({ run }) => run.status.phase === phase).length
  const completed = count(RunStatusPhase.Completed)
  const failed = count(RunStatusPhase.Failed)
  const cancelled = count(RunStatusPhase.Cancelled)
  const finished = completed + failed + cancelled
  return { completed, failed, cancelled, finished, successRate: finished === 0 ? null : completed / finished }
}

export type AttentionItem =
  | { kind: 'input'; key: string; sessionId: string; sessionName: string; questions: number; at: string }
  | { kind: 'failed'; key: string; sessionId: string; sessionName: string; message: string | null; at: string }

/**
 * What needs a person, newest first: sessions waiting on an answer, then the
 * sampled runs that failed. A failed run whose session has since moved on is
 * still listed; it is the run that failed.
 */
export function attentionItems(waiting: Session[], samples: RunSample[]): AttentionItem[] {
  const inputs: AttentionItem[] = waiting.map((session) => ({
    kind: 'input',
    key: `input-${session.id}`,
    sessionId: session.id,
    sessionName: session.name,
    questions: session.requiredActions.reduce((sum, action) => sum + (action.inputRequest?.questions.length ?? 0), 0),
    at: session.updatedAt,
  }))
  const failures: AttentionItem[] = samples
    .filter(({ run }) => run.status.phase === RunStatusPhase.Failed)
    .map(({ run, session }) => ({
      kind: 'failed',
      key: `failed-${run.id}`,
      sessionId: session.id,
      sessionName: session.name,
      message: run.status.failure?.message ?? null,
      at: run.status.completedAt ?? run.updatedAt,
    }))
  return [...inputs, ...failures].sort((a, b) => b.at.localeCompare(a.at)).slice(0, ATTENTION_ITEMS)
}

export const SESSION_STATE_LABELS: Record<SessionState, string> = {
  [SessionState.SESSION_STATE_IDLE]: 'Idle',
  [SessionState.SESSION_STATE_RUNNING]: 'Running',
  [SessionState.SESSION_STATE_REQUIRES_ACTION]: 'Requires action',
  [SessionState.SESSION_STATE_CLOSED]: 'Closed',
}

export type SessionMixEntry = { state: SessionState; label: string; count: number }

/** How many sessions sit in each state, in the enum's order, empty states left out. */
export function sessionMix(counts: Record<SessionState, number>): SessionMixEntry[] {
  return Object.values(SessionState).flatMap((state) => (counts[state] > 0 ? [{ state, label: SESSION_STATE_LABELS[state], count: counts[state] }] : []))
}

/** The cost as a figure and what it is made of: unknown until a recorded
 *  run was priced, and a floor while some were not. */
export function costFigure(totals: PeriodTotals): { amount: string; note: string } {
  if (totals.pricedRuns === 0) return { amount: '-', note: totals.recordedRuns === 0 ? NO_RECORDED_USAGE : 'No recorded run was priced' }
  const unmeasured = totals.runs - totals.pricedRuns
  const amount = formatUsd(totals.costUsd)
  if (unmeasured === 0) return { amount, note: 'Every run was priced' }
  return { amount, note: `at least · ${countOf(unmeasured, 'run')} not priced or still measuring` }
}

export function percent(ratio: number): string {
  return `${Math.round(ratio * 100)}%`
}

/** The day with the most runs, the earliest of equals. Null when nothing ran. */
export function busiestDay(days: ActivityDay[]): ActivityDay | null {
  const busiest = days.reduce((best, day) => (day.runs > best.runs ? day : best))
  return busiest.runs === 0 ? null : busiest
}
