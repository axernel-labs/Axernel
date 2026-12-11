import { RunStatusPhase, SessionState } from '@/api/contract'
import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import type { ProjectUsage, UsageTotals } from '@/api/usage'
import { runCount, totalTokens, usageDays } from './usage-totals'

export const ACTIVITY_PERIODS = ['7', '14', '30'] as const
export type ActivityPeriod = (typeof ACTIVITY_PERIODS)[number]
export const DEFAULT_PERIOD: ActivityPeriod = '14'
const TOP_AGENTS = 5
const ATTENTION_ITEMS = 6

/** A run and the session it belongs to: the session names it and its agent. */
export type RunSample = { run: Run; session: Session }

/** `day` is `YYYY-MM-DD`, UTC. */
export type ActivityDay = { day: string; runs: number; tokens: number; sessions: number }

export type AgentShare = { agentId: string; name: string; runs: number; tokens: number; /** Of the period's runs, 0 to 1. */ share: number }

export type OverviewActivity = { runs: number; totals: UsageTotals; days: ActivityDay[]; topAgents: AgentShare[] }

/** What the project's runs did over the period the report covers, today
 *  included. Tokens and cost count a run once its usage is recorded. */
export function overviewActivity(report: ProjectUsage, agentNames: Map<string, string>, now: Date, period: ActivityPeriod): OverviewActivity {
  const runs = runCount(report.totals)
  return {
    runs,
    totals: report.totals,
    days: usageDays(report.byDay, period, now).map(({ day, usage }) => ({ day, runs: runCount(usage), tokens: totalTokens(usage), sessions: usage.sessions })),
    topAgents: report.byAgent
      .map(({ agentId, usage }) => ({ agentId, name: agentNames.get(agentId) ?? agentId, runs: runCount(usage), tokens: totalTokens(usage), share: runCount(usage) / runs }))
      .sort((a, b) => b.runs - a.runs || b.tokens - a.tokens)
      .slice(0, TOP_AGENTS),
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

/** The sessions the page reads run by run, said beside what it found there. */
export function newestSessions(count: number): string {
  return count === 1 ? 'the newest session' : `the newest ${count} sessions`
}

export function percent(ratio: number): string {
  return `${Math.round(ratio * 100)}%`
}

/** The day with the most runs, the earliest of equals. Null when nothing ran. */
export function busiestDay(days: ActivityDay[]): ActivityDay | null {
  const busiest = days.reduce((best, day) => (day.runs > best.runs ? day : best))
  return busiest.runs === 0 ? null : busiest
}
