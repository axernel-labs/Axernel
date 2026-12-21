import type { ProjectUsage } from '@/api/usage'
import { countOf } from '@/calc/count-of'
import { dayLabel, runCount, totalTokens, type UsageMeasure } from '@/calc/usage-totals'
import { BarSeries } from '@/components/branded'

/** One bar a day, oldest on the left, quiet days included. */
export function UsageTrend({ days, measure, truncated }: { days: ProjectUsage['byDay']; measure: UsageMeasure; /** Whether the period reaches further back than the chart. */ truncated: boolean }) {
  return (
    <section>
      <BarSeries
        caption={`${measure.heading} by day`}
        valueHeading="Usage"
        emptyLabel={`No usage in the last ${days.length} days`}
        bars={days.map(({ day, usage }) => ({
          key: day,
          label: dayLabel(day),
          value: measure.valueOf(usage),
          detail: `${measure.format(usage)}, ${totalTokens(usage).toLocaleString('en-US')} tokens, ${countOf(runCount(usage), 'run')}`,
        }))}
      />
      <p className="mt-2 text-meta text-fg-muted">{`Dates use UTC.${truncated ? ` The chart shows the last ${days.length} days. Totals cover the full period.` : ''}`}</p>
    </section>
  )
}
