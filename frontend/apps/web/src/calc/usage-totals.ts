import type { SessionState } from '@/api/contract'
import type { Session, SessionUsage } from '@/api/sessions'
import { countOf } from './count-of'
import { formatUsd, NO_RECORDED_USAGE } from './usage-format'

/** One session and what its runs used, as `GET .../sessions/{id}/usage` answers. */
export type SessionUsageSample = { session: Session; usage: SessionUsage }

/** One line of the Usage page: the total, an agent, a day or a session. */
export type UsageRow = {
  key: string
  label: string
  sessions: number
  /** Runs whose usage is final and in the totals. */
  recordedRuns: number
  /** Runs still being measured: not in the totals yet. */
  pendingRuns: number
  /** Runs whose usage cannot be measured at all. */
  unavailableRuns: number
  inputTokens: number
  cacheReadInputTokens: number
  outputTokens: number
  requests: number
  failedRequests: number
  /** Summed over the sessions that carried a cost. */
  costUsd: number
  /** Sessions with a recorded run the platform could not price: the cost is a floor while any exist. */
  unpricedSessions: number
}

export type UsageSessionRow = UsageRow & { agentId: string; agentName: string; state: string; createdAt: string }

export type UsageView = { totals: UsageRow; agents: number; byAgent: UsageRow[]; byDay: UsageRow[]; sessions: UsageSessionRow[] }

export const ALL_TIME = 'all'
export const ALL_AGENTS = 'all-agents'
export const ALL_STATES = 'all-states'

export type UsagePeriod = '7' | '14' | '30' | typeof ALL_TIME

export const USAGE_PERIOD_OPTIONS: { value: UsagePeriod; label: string }[] = [
  { value: '7', label: '7 days' },
  { value: '14', label: '14 days' },
  { value: '30', label: '30 days' },
  { value: ALL_TIME, label: 'All time' },
]

export type UsageFilters = {
  query: string
  period: UsagePeriod
  agentId: string
  state: SessionState | typeof ALL_STATES
}

export function initialUsageFilters(): UsageFilters {
  return { query: '', period: '30', agentId: ALL_AGENTS, state: ALL_STATES }
}

export function hasUsageFilters(filters: UsageFilters): boolean {
  const initial = initialUsageFilters()
  return filters.query.trim() !== '' || filters.period !== initial.period || filters.agentId !== initial.agentId || filters.state !== initial.state
}

const DAY_MS = 24 * 60 * 60 * 1000
const ALL_TIME_MIN_DAYS = 7
const ALL_TIME_MAX_DAYS = 90

function emptyRow(key: string, label: string): UsageRow {
  return {
    key,
    label,
    sessions: 0,
    recordedRuns: 0,
    pendingRuns: 0,
    unavailableRuns: 0,
    inputTokens: 0,
    cacheReadInputTokens: 0,
    outputTokens: 0,
    requests: 0,
    failedRequests: 0,
    costUsd: 0,
    unpricedSessions: 0,
  }
}

// The API leaves `costUsd` out when a recorded run could not be priced, so a
// session with recorded runs and no cost is a gap, not a zero.
function plus(row: UsageRow, { usage }: SessionUsageSample): UsageRow {
  const unpriced = usage.recordedRuns > 0 && usage.costUsd === undefined
  return {
    ...row,
    sessions: row.sessions + 1,
    recordedRuns: row.recordedRuns + usage.recordedRuns,
    pendingRuns: row.pendingRuns + usage.pendingRuns,
    unavailableRuns: row.unavailableRuns + usage.unavailableRuns,
    inputTokens: row.inputTokens + usage.inputTokens,
    cacheReadInputTokens: row.cacheReadInputTokens + usage.cacheReadInputTokens,
    outputTokens: row.outputTokens + usage.outputTokens,
    requests: row.requests + usage.requests,
    failedRequests: row.failedRequests + usage.failedRequests,
    costUsd: row.costUsd + (usage.costUsd === undefined ? 0 : Number(usage.costUsd)),
    unpricedSessions: row.unpricedSessions + (unpriced ? 1 : 0),
  }
}

/** Input (cached included) plus output (reasoning included). */
export function rowTokens(row: Pick<UsageRow, 'inputTokens' | 'outputTokens'>): number {
  return row.inputTokens + row.outputTokens
}

function heaviestFirst(a: UsageRow, b: UsageRow): number {
  return rowTokens(b) - rowTokens(a)
}

function utcDay(time: number): number {
  return Math.floor(time / DAY_MS) * DAY_MS
}

// ponytail: all time charts at most the last 90 days so a bar stays wider
// than a hairline; bucket by week if older history has to show.
function trendDays(period: UsagePeriod, samples: SessionUsageSample[], today: number): number {
  if (period !== ALL_TIME) return Number(period)
  const earliest = samples.reduce((min, { session }) => Math.min(min, utcDay(Date.parse(session.createdAt))), today)
  return Math.min(ALL_TIME_MAX_DAYS, Math.max(ALL_TIME_MIN_DAYS, (today - earliest) / DAY_MS + 1))
}

/**
 * Everything the Usage page shows for one set of filters: totals, by agent,
 * by day and by session. The usage endpoint takes no query, so every filter
 * narrows here. The days run oldest first and carry the whole period, so a
 * quiet day reads as a zero and not as a gap.
 * ponytail: a session counts on the UTC day it started, so runs sent to a
 * session kept open across midnight land on the earlier day.
 */
export function usageView(samples: SessionUsageSample[], agentNames: Map<string, string>, filters: UsageFilters, now: Date): UsageView {
  const today = utcDay(now.getTime())
  const since = filters.period === ALL_TIME ? -Infinity : today - (Number(filters.period) - 1) * DAY_MS
  const query = filters.query.trim().toLowerCase()
  const nameOf = (agentId: string) => agentNames.get(agentId) ?? agentId

  const matching = samples.filter(({ session }) => {
    if (Date.parse(session.createdAt) < since) return false
    if (filters.state !== ALL_STATES && session.state !== filters.state) return false
    if (filters.agentId !== ALL_AGENTS && session.agentId !== filters.agentId) return false
    return !query || session.name.toLowerCase().includes(query) || nameOf(session.agentId).toLowerCase().includes(query)
  })

  const byDay = new Map<string, UsageRow>()
  for (let age = trendDays(filters.period, matching, today) - 1; age >= 0; age--) {
    const day = new Date(today - age * DAY_MS).toISOString().slice(0, 10)
    byDay.set(day, emptyRow(day, day))
  }

  const byAgent = new Map<string, UsageRow>()
  let totals = emptyRow('total', 'Total')
  for (const sample of matching) {
    const { agentId, createdAt } = sample.session
    totals = plus(totals, sample)
    byAgent.set(agentId, plus(byAgent.get(agentId) ?? emptyRow(agentId, nameOf(agentId)), sample))
    const day = new Date(createdAt).toISOString().slice(0, 10)
    const dayRow = byDay.get(day)
    if (dayRow) byDay.set(day, plus(dayRow, sample))
  }

  return {
    totals,
    agents: byAgent.size,
    byAgent: [...byAgent.values()].sort(heaviestFirst),
    byDay: [...byDay.values()],
    sessions: matching
      .map((sample) => ({
        ...plus(emptyRow(sample.session.id, sample.session.name), sample),
        agentId: sample.session.agentId,
        agentName: nameOf(sample.session.agentId),
        state: sample.session.state,
        createdAt: sample.session.createdAt,
      }))
      .sort(heaviestFirst),
  }
}

/** A cost that never reads as a bill: unknown until a recorded run was
 *  priced, and a floor ("at least") while a recorded run was not. */
export function formatCost(row: Pick<UsageRow, 'recordedRuns' | 'costUsd' | 'unpricedSessions' | 'sessions'>): string {
  if (row.recordedRuns === 0 || row.unpricedSessions === row.sessions) return '-'
  const amount = formatUsd(row.costUsd)
  return row.unpricedSessions > 0 ? `at least ${amount}` : amount
}

/** How far the cost figure can be trusted, said plainly beside it. */
export function costCoverage(row: Pick<UsageRow, 'recordedRuns' | 'unpricedSessions'>): string {
  if (row.recordedRuns === 0) return NO_RECORDED_USAGE
  if (row.unpricedSessions === 0) return 'Every recorded run was priced'
  return `${countOf(row.unpricedSessions, 'session')} had a run the platform could not price`
}

/** What the totals leave out: runs still being measured and runs that
 *  cannot be measured. Empty when the totals are complete. */
export function usageGaps(row: Pick<UsageRow, 'pendingRuns' | 'unavailableRuns'>): string[] {
  const gaps: string[] = []
  if (row.pendingRuns > 0) gaps.push(`${countOf(row.pendingRuns, 'run')} still being measured, not counted yet`)
  if (row.unavailableRuns > 0) gaps.push(`${countOf(row.unavailableRuns, 'run')} could not be measured`)
  return gaps
}

const COMPACT = new Intl.NumberFormat('en-US', { notation: 'compact', maximumFractionDigits: 1 })

/** Exact below ten thousand, `12.4K` above. The caller keeps the exact value in a title. */
export function formatCompact(value: number): string {
  return value < 10_000 ? value.toLocaleString('en-US') : COMPACT.format(value)
}

/** A row's part of the whole, never rounding something down to nothing. */
export function formatShare(part: number, whole: number): string {
  if (part === 0 || whole === 0) return '0%'
  const percent = Math.round((part / whole) * 100)
  return percent === 0 ? '<1%' : `${percent}%`
}

/** `Mar 9`, from a UTC `YYYY-MM-DD`. */
export function dayLabel(day: string): string {
  return new Date(`${day}T00:00:00.000Z`).toLocaleDateString('en-US', { month: 'short', day: 'numeric', timeZone: 'UTC' })
}
