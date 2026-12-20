import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { getProjectUsage, type ProjectUsage } from '@/api/usage'
import { countOf } from '@/calc/count-of'
import { costCoverage, formatCompact, INITIAL_USAGE_FILTERS, isUnfiltered, runCount, totalTokens, UNFILTERED_USAGE, usageDays, usageGaps, usageMeasure, usageQuery } from '@/calc/usage-totals'
import { DataListSkeleton, EmptyState, PageHeader } from '@/components/branded'
import { UsageByAgent } from '@/components/usage/usage-by-agent'
import { UsageSessions } from '@/components/usage/usage-sessions'
import { UsageToolbar } from '@/components/usage/usage-toolbar'
import { UsageTrend } from '@/components/usage/usage-trend'
import { Button } from '@/components/ui/button'
import { sessionPath } from '@/lib/routes'

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; usage: ProjectUsage; days: ProjectUsage['byDay'] }

function UsageReport({ usage, days, agentNames }: { usage: ProjectUsage; days: ProjectUsage['byDay']; agentNames: Map<string, string> }) {
  const navigate = useNavigate()
  const { totals, byAgent, sessions } = usage
  const tokens = totalTokens(totals)
  const measure = usageMeasure(totals)
  return (
    <div className="flex flex-col gap-9">
      <div>
        <p className="flex flex-wrap items-baseline gap-3">
          <span className="text-[40px] font-semibold leading-none tracking-[-0.03em] tabular-nums">{measure.format(totals)}</span>
          <span className="text-body text-fg-muted">{`across ${countOf(runCount(totals), 'run')} in ${countOf(totals.sessions, 'session')}`}</span>
        </p>
        <p className="mt-3 text-meta text-fg-muted" title={`${tokens.toLocaleString('en-US')} tokens`}>
          {[`${formatCompact(totals.inputTokens)} tokens in, ${formatCompact(totals.outputTokens)} out`, costCoverage(totals), ...usageGaps(totals)].join(' · ')}
        </p>
        <p className="text-meta text-fg-muted">Cost is estimated from each configured model's prices. It is not your bill.</p>
      </div>
      <UsageTrend days={days} measure={measure} truncated={usage.byDay[0]?.day < days[0].day} />
      <UsageByAgent agents={byAgent} agentNames={agentNames} measure={measure} />
      <UsageSessions sessions={sessions} agentNames={agentNames} periodTokens={tokens} onOpen={(id) => navigate(sessionPath(id))} />
    </div>
  )
}

/** `/usage`: what the project's runs have used, by day, by agent and by
 *  session, summed by the platform for the chosen period and agent. */
export function UsagePage() {
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [agents, setAgents] = useState<Agent[]>([])
  const [filters, setFilters] = useState(INITIAL_USAGE_FILTERS)
  // Switching a filter sends a new read before the last one landed; only the
  // newest one sent may land.
  const loadsSent = useRef(0)
  const { period, agentId } = filters

  const load = useCallback(() => {
    const sent = ++loadsSent.current
    const now = new Date()
    setLoaded({ status: 'loading' })
    Promise.all([getProjectUsage(usageQuery({ period, agentId }, now)), listAllAgents()]).then(
      ([usage, allAgents]) => {
        if (sent !== loadsSent.current) return
        setAgents(allAgents)
        setLoaded({ status: 'ready', usage, days: usageDays(usage.byDay, period, now) })
      },
      () => {
        if (sent === loadsSent.current) setLoaded({ status: 'error' })
      },
    )
  }, [period, agentId])

  // `ProjectGate` remounts this page when the project changes, so it loads afresh.
  useEffect(load, [load])

  const agentNames = useMemo(() => new Map(agents.map((agent) => [agent.id, agent.name])), [agents])

  return (
    <div className="flex flex-col gap-6">
      <PageHeader title="Usage" subtitle="What the runs in this project used, and what they cost." />
      <UsageToolbar filters={filters} onFiltersChange={setFilters} agents={agents} />
      {loaded.status === 'loading' && <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />}
      {loaded.status === 'error' && <EmptyState title="Usage could not be loaded" action={<Button variant="outline" onClick={load}>Try again</Button>} />}
      {loaded.status === 'ready' && loaded.usage.totals.sessions > 0 && <UsageReport usage={loaded.usage} days={loaded.days} agentNames={agentNames} />}
      {loaded.status === 'ready' &&
        loaded.usage.totals.sessions === 0 &&
        (isUnfiltered(filters) ? (
          <EmptyState title="No usage yet" description="Usage appears here once a session has run." />
        ) : (
          <EmptyState
            title="Nothing ran in this period"
            description="No run fits these filters."
            action={
              <Button variant="outline" onClick={() => setFilters(UNFILTERED_USAGE)}>
                Show all time, all agents
              </Button>
            }
          />
        ))}
    </div>
  )
}
