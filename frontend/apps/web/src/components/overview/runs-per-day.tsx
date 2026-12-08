import { busiestDay, type ActivityDay } from '@/calc/overview-stats'
import { countOf } from '@/calc/count-of'
import { dayLabel, formatCompact } from '@/calc/usage-totals'
import { BarSeries } from '@/components/branded'
import { ROUTES } from '@/lib/routes'
import { OverviewCard } from './overview-card'

/** The runs of every day of the period, quiet days included. */
export function RunsPerDay({ days }: { days: ActivityDay[] }) {
  const busiest = busiestDay(days)
  return (
    <OverviewCard
      title="Runs per day"
      sub={`UTC, by the day a run started${busiest ? ` · busiest ${dayLabel(busiest.day)}, ${countOf(busiest.runs, 'run')}` : ''}`}
      link={{ label: 'Usage', to: ROUTES.usage }}
    >
      <BarSeries
        className="pt-1"
        caption="Runs per day"
        valueHeading="Activity"
        emptyLabel={`No runs in the last ${days.length} days`}
        bars={days.map((day) => ({
          key: day.day,
          label: dayLabel(day.day),
          value: day.runs,
          detail: `${countOf(day.runs, 'run')}, ${formatCompact(day.tokens)} tokens, ${countOf(day.sessions, 'session')}`,
        }))}
      />
    </OverviewCard>
  )
}
