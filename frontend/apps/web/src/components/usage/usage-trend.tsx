import { countOf } from '@/calc/count-of'
import { dayLabel, formatCompact, rowTokens, type UsageRow } from '@/calc/usage-totals'
import { BarSeries, EyebrowLabel } from '@/components/branded'

/** Tokens by day, oldest on the left, quiet days included, with the heaviest
 *  day named so the scale reads before any bar is pointed at. */
export function UsageTrend({ days }: { days: UsageRow[] }) {
  const peak = days.reduce((heaviest, day) => (rowTokens(day) > rowTokens(heaviest) ? day : heaviest))
  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <EyebrowLabel tone="muted">Tokens by day</EyebrowLabel>
        {rowTokens(peak) > 0 && (
          <span className="text-meta tabular-nums text-fg-muted">
            Peak {formatCompact(rowTokens(peak))} on {dayLabel(peak.key)}
          </span>
        )}
      </div>
      <BarSeries
        caption="Tokens by day"
        valueHeading="Usage"
        emptyLabel="No tokens in this period"
        bars={days.map((day) => ({
          key: day.key,
          label: dayLabel(day.key),
          value: rowTokens(day),
          detail: `${rowTokens(day).toLocaleString('en-US')} tokens, ${countOf(day.recordedRuns, 'run')}, ${countOf(day.sessions, 'session')}`,
        }))}
      />
      <p className="text-meta text-fg-muted">UTC, by the day a session started. Tokens are input, cached included, plus output, reasoning included.</p>
    </section>
  )
}
