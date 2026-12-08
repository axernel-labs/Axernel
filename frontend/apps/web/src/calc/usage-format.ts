import { RunUsageState, RunUsageUnavailableReason, type components } from '@/api/contract'

type RunUsage = components['schemas']['RunUsage']

export function formatTokens(tokens: number): string {
  return tokens.toLocaleString('en-US')
}

/** Dollars to four places. A cost too small to show at four places still
 *  reads as something, never as zero. */
export function formatUsd(cost: number): string {
  if (cost > 0 && cost < 0.0001) return '<$0.0001'
  return `$${cost.toFixed(4)}`
}

/** A decimal dollar string from the platform, or null when it has none. */
export function formatCost(costUsd: string | undefined): string | null {
  return costUsd === undefined ? null : formatUsd(Number(costUsd))
}

/** What a cost figure says when no run in it has recorded usage. */
export const NO_RECORDED_USAGE = 'No run has recorded usage yet'

const UNAVAILABLE_REASON: Record<string, string> = {
  [RunUsageUnavailableReason.RUN_USAGE_UNAVAILABLE_REASON_DIRECT_MODEL_ACCESS]: 'the run called the model directly',
}

export type UsageLine = { kind: 'figures'; input: string; output: string; cost: string | null; settled: boolean } | { kind: 'note'; text: string }

/**
 * A run's usage as one quiet line: tokens in, tokens out and cost once
 * measured; while it is still being measured the figures so far, marked as
 * not final; a sentence when it cannot be measured.
 */
export function runUsageLine(usage: RunUsage | undefined): UsageLine {
  if (!usage) return { kind: 'note', text: 'No usage yet' }
  if (usage.state === RunUsageState.RUN_USAGE_STATE_UNAVAILABLE) {
    const reason = UNAVAILABLE_REASON[usage.unavailableReason ?? '']
    return { kind: 'note', text: reason ? `Usage not measured: ${reason}` : 'Usage not measured' }
  }
  if (usage.state === RunUsageState.RUN_USAGE_STATE_PENDING && usage.inputTokens === 0 && usage.outputTokens === 0) return { kind: 'note', text: 'Measuring usage' }
  return {
    kind: 'figures',
    input: formatTokens(usage.inputTokens),
    output: formatTokens(usage.outputTokens),
    cost: formatCost(usage.costUsd),
    settled: usage.state === RunUsageState.RUN_USAGE_STATE_RECORDED,
  }
}

type SessionUsage = components['schemas']['SessionUsage']

/** Which runs the session's totals cover: only recorded runs are summed, so
 *  the ones still being measured or not measurable are said beside them. */
export function sessionUsageCoverage(usage: SessionUsage): string {
  const parts = [`${usage.recordedRuns} recorded`]
  if (usage.pendingRuns > 0) parts.push(`${usage.pendingRuns} measuring`)
  if (usage.unavailableRuns > 0) parts.push(`${usage.unavailableRuns} not measured`)
  return parts.join(', ')
}
