import type { ProjectUsage } from '@/api/usage'
import { countOf } from '@/calc/count-of'
import { dayLabel, formatCompact, runCount, totalTokens } from '@/calc/usage-totals'
import { BarSeries, EyebrowLabel } from '@/components/branded'

/** Tokens by day, oldest on the left, quiet days included, with the heaviest
 *  day named so the scale reads before any bar is pointed at. */
export function UsageTrend({ days, truncated }: { days: ProjectUsage['byDay']; /** Whether the period reaches further back than the chart. */ truncated: boolean }) {
  const peak = days.reduce((heaviest, day) => (totalTokens(day.usage) > totalTokens(heaviest.usage) ? day : heaviest))
  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <EyebrowLabel tone="muted">Tokens by day{truncated && `, last ${days.length} days`}</EyebrowLabel>
        {totalTokens(peak.usage) > 0 && (
          <span className="text-meta tabular-nums text-fg-muted">
            Peak {formatCompact(totalTokens(peak.usage))} on {dayLabel(peak.day)}
          </span>
        )}
      </div>
      <BarSeries
        caption="Tokens by day"
        valueHeading="Usage"
        emptyLabel={`No tokens in the last ${days.length} days`}
        bars={days.map(({ day, usage }) => ({
          key: day,
          label: dayLabel(day),
          value: totalTokens(usage),
          detail: `${totalTokens(usage).toLocaleString('en-US')} tokens, ${countOf(runCount(usage), 'run')}, ${countOf(usage.sessions, 'session')}`,
        }))}
      />
      <p className="text-meta text-fg-muted">UTC, by the day a run started. Tokens are input, cached included, plus output, reasoning included.</p>
    </section>
  )
}
