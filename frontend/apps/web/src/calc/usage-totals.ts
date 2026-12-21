import type { ProjectUsage, ProjectUsageFilter, UsageTotals } from '@/api/usage'
import { countOf } from './count-of'
import { formatUsd } from './usage-format'

export const ALL_TIME = 'all'
export const ALL_AGENTS = 'all-agents'

export type UsagePeriod = '7' | '14' | '30' | typeof ALL_TIME

export const USAGE_PERIOD_OPTIONS: { value: UsagePeriod; label: string }[] = [
  { value: '7', label: '7 days' },
  { value: '14', label: '14 days' },
  { value: '30', label: '30 days' },
  { value: ALL_TIME, label: 'All time' },
]

export type UsageFilters = { period: UsagePeriod; agentId: string }

export const INITIAL_USAGE_FILTERS: UsageFilters = { period: '14', agentId: ALL_AGENTS }
export const UNFILTERED_USAGE: UsageFilters = { period: ALL_TIME, agentId: ALL_AGENTS }

function sameFilters(a: UsageFilters, b: UsageFilters): boolean {
  return a.period === b.period && a.agentId === b.agentId
}

export function hasUsageFilters(filters: UsageFilters): boolean {
  return !sameFilters(filters, INITIAL_USAGE_FILTERS)
}

/** Whether the figures cover every run the project ever had. */
export function isUnfiltered(filters: UsageFilters): boolean {
  return sameFilters(filters, UNFILTERED_USAGE)
}

const DAY_MS = 24 * 60 * 60 * 1000
const ALL_TIME_MIN_DAYS = 7
const ALL_TIME_MAX_DAYS = 90

const NO_USAGE: UsageTotals = {
  sessions: 0,
  recordedRuns: 0,
  pendingRuns: 0,
  unavailableRuns: 0,
  unpricedRuns: 0,
  inputTokens: 0,
  cacheReadInputTokens: 0,
  cacheWriteInputTokens: 0,
  outputTokens: 0,
  reasoningOutputTokens: 0,
  requests: 0,
  failedRequests: 0,
  costUsd: '0',
}

function utcDay(time: number): number {
  return Math.floor(time / DAY_MS) * DAY_MS
}

function isoDay(time: number): string {
  return new Date(time).toISOString().slice(0, 10)
}

/** What to ask the platform for: a period counts today as its last day. */
export function usageQuery({ period, agentId }: UsageFilters, now: Date): ProjectUsageFilter {
  return {
    from: period === ALL_TIME ? undefined : isoDay(utcDay(now.getTime()) - (Number(period) - 1) * DAY_MS),
    agentId: agentId === ALL_AGENTS ? undefined : agentId,
  }
}

// ponytail: all time charts at most the last 90 days so a bar stays wider
// than a hairline; bucket by week if older history has to show.
function trendDays(period: UsagePeriod, byDay: ProjectUsage['byDay'], today: number): number {
  if (period !== ALL_TIME) return Number(period)
  const earliest = byDay.length > 0 ? Date.parse(byDay[0].day) : today
  return Math.min(ALL_TIME_MAX_DAYS, Math.max(ALL_TIME_MIN_DAYS, (today - earliest) / DAY_MS + 1))
}

/** Every day of the period, oldest first, so a quiet day reads as a zero and
 *  not as a gap. The platform leaves quiet days out. */
export function usageDays(byDay: ProjectUsage['byDay'], period: UsagePeriod, now: Date): ProjectUsage['byDay'] {
  const today = utcDay(now.getTime())
  const count = trendDays(period, byDay, today)
  const usageOf = new Map(byDay.map(({ day, usage }) => [day, usage]))
  return Array.from({ length: count }, (_, index) => {
    const day = isoDay(today - (count - 1 - index) * DAY_MS)
    return { day, usage: usageOf.get(day) ?? NO_USAGE }
  })
}

/** Every run that got a sandbox, whether or not its usage is measured yet. */
export function runCount({ recordedRuns, pendingRuns, unavailableRuns }: Pick<UsageTotals, 'recordedRuns' | 'pendingRuns' | 'unavailableRuns'>): number {
  return recordedRuns + pendingRuns + unavailableRuns
}

/** Input (cached included) plus output (reasoning included). */
export function totalTokens({ inputTokens, outputTokens }: Pick<UsageTotals, 'inputTokens' | 'outputTokens'>): number {
  return inputTokens + outputTokens
}

/** A cost that never reads as a bill: unknown until a recorded run was
 *  priced, and a floor ("at least") while a recorded run was not. */
export function formatCost({ recordedRuns, unpricedRuns, costUsd }: Pick<UsageTotals, 'recordedRuns' | 'unpricedRuns' | 'costUsd'>): string {
  if (recordedRuns === unpricedRuns) return '-'
  const amount = formatUsd(Number(costUsd))
  return unpricedRuns > 0 ? `at least ${amount}` : amount
}

/** How far the cost figure can be trusted, said plainly beside it. */
export function costCoverage({ recordedRuns, unpricedRuns }: Pick<UsageTotals, 'recordedRuns' | 'unpricedRuns'>): string {
  if (recordedRuns === 0) return 'No usage measured in this period'
  if (unpricedRuns === 0) return 'Every recorded run was priced'
  return `${countOf(unpricedRuns, 'run')} could not be priced`
}

/** Runs whose tokens and cost the totals leave out: still being measured, or
 *  not measurable. Empty when the totals are complete. */
export function usageGaps(row: Pick<UsageTotals, 'pendingRuns' | 'unavailableRuns'>): string[] {
  const gaps: string[] = []
  if (row.pendingRuns > 0) gaps.push(`${countOf(row.pendingRuns, 'run')} still being measured`)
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

/** What the page measures by: money once any run was priced, tokens until
 *  then, so a project on unpriced models still sees where its usage went. */
export function usageMeasure({ recordedRuns, unpricedRuns }: Pick<UsageTotals, 'recordedRuns' | 'unpricedRuns'>) {
  const byCost = recordedRuns > unpricedRuns
  return {
    byCost,
    heading: byCost ? 'Estimated cost' : 'Tokens',
    valueOf: (usage: UsageTotals) => (byCost ? Number(usage.costUsd) : totalTokens(usage)),
    format: (usage: UsageTotals) => (byCost ? formatCost(usage) : `${formatCompact(totalTokens(usage))} tokens`),
  }
}

export type UsageMeasure = ReturnType<typeof usageMeasure>
