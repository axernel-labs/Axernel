import type { ReactNode } from 'react'
import { CircleCheck, DollarSign, Play } from 'lucide-react'
import { newestSessions, percent, type OverviewActivity, type RunOutcomes } from '@/calc/overview-stats'
import { countOf } from '@/calc/count-of'
import { costCoverage, formatCompact, formatCost, totalTokens, usageGaps } from '@/calc/usage-totals'
import { Card } from '@/components/ui/card'
import { cn } from '@/lib/utils'

function StatCard({ label, value, exact, note, icon, tone }: { label: string; value: string; exact?: string; note: string; icon: ReactNode; tone?: 'success' }) {
  return (
    <Card className="min-w-0 gap-3 bg-secondary p-5">
      <dt className="text-meta text-fg-muted">{label}</dt>
      <dd className="flex items-center justify-between gap-3">
        <span className="text-head font-medium tabular-nums text-foreground" title={exact}>
          {value}
        </span>
        <span aria-hidden className={cn('flex size-8 shrink-0 items-center justify-center rounded-md [&_svg]:size-4', tone === 'success' ? 'bg-success-bg text-success' : 'bg-[var(--well)] text-fg-2')}>
          {icon}
        </span>
      </dd>
      <dd className="text-meta tabular-nums text-fg-muted">{note}</dd>
    </Card>
  )
}

function completedNote({ completed, finished, failed }: RunOutcomes, sessionsCovered: number): string {
  if (finished === 0) return `No run has finished in ${newestSessions(sessionsCovered)}`
  const counted = `${completed.toLocaleString('en-US')} of ${countOf(finished, 'finished run')} in ${newestSessions(sessionsCovered)}`
  return failed === 0 ? counted : `${counted} · ${failed.toLocaleString('en-US')} failed`
}

/**
 * The three figures the page opens on. Runs and cost cover the whole project
 * over the chosen period; the completed rate covers every sampled run,
 * whatever the period, so it names the sessions it read.
 */
export function StatCards({ activity: { runs, totals }, outcomes, sessionsCovered }: { activity: OverviewActivity; outcomes: RunOutcomes; sessionsCovered: number }) {
  return (
    <dl className="grid grid-cols-3 gap-4">
      <StatCard
        label="Runs"
        value={formatCompact(runs)}
        exact={runs.toLocaleString('en-US')}
        note={`in ${countOf(totals.sessions, 'session')} · ${formatCompact(totalTokens(totals))} tokens`}
        icon={<Play />}
      />
      <StatCard label="Completed" value={outcomes.successRate === null ? '-' : percent(outcomes.successRate)} note={completedNote(outcomes, sessionsCovered)} icon={<CircleCheck />} tone="success" />
      <StatCard label="Estimated cost" value={formatCost(totals)} note={[costCoverage(totals), ...usageGaps(totals)].join(' · ')} icon={<DollarSign />} />
    </dl>
  )
}
