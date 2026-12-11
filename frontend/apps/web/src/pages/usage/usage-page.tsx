import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { getProjectUsage, type ProjectUsage } from '@/api/usage'
import { costCoverage, formatCompact, formatCost, INITIAL_USAGE_FILTERS, isUnfiltered, runCount, totalTokens, UNFILTERED_USAGE, usageDays, usageGaps, usageQuery } from '@/calc/usage-totals'
import { DataListSkeleton, EmptyState, PageHeader } from '@/components/branded'
import { UsageByAgent } from '@/components/usage/usage-by-agent'
import { UsageFigures } from '@/components/usage/usage-figures'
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
  const gaps = usageGaps(totals)
  return (
    // Two columns only once the main one keeps the 640px the session list
    // needs. Below that the aside dissolves into the flow.
    <div className="grid gap-x-10 gap-y-10 @[960px]:grid-cols-[minmax(0,1fr)_280px] @[960px]:grid-rows-[auto_auto_1fr]">
      <UsageFigures
        className="grid-cols-[repeat(3,minmax(0,13rem))]"
        figures={[
          {
            label: 'Runs',
            value: runCount(totals),
            note: gaps.length ? gaps.join(' · ') : `${formatCompact(totals.recordedRuns === 0 ? 0 : Math.round(tokens / totals.recordedRuns))} tokens a run`,
          },
          { label: 'Sessions', value: totals.sessions, note: byAgent.length === 1 ? 'with 1 agent' : `across ${byAgent.length} agents` },
          {
            label: 'Tokens',
            value: formatCompact(tokens),
            title: tokens.toLocaleString('en-US'),
            note: `${formatCompact(totals.inputTokens)} in, ${formatCompact(totals.outputTokens)} out`,
          },
        ]}
      />
      <aside className="contents @[960px]:row-span-3 @[960px]:flex @[960px]:flex-col @[960px]:gap-10">
        <div className="flex flex-col gap-3">
          <UsageFigures figures={[{ label: 'Estimated cost', value: formatCost(totals), note: costCoverage(totals) }]} />
          <p className="text-meta text-fg-muted">The platform's estimate from each configured model's prices, not what you are billed. Runs still being measured are not in it yet.</p>
        </div>
        <UsageByAgent agents={byAgent} agentNames={agentNames} periodTokens={tokens} />
      </aside>
      <div className="min-w-0">
        <UsageTrend days={days} truncated={usage.byDay[0]?.day < days[0].day} />
      </div>
      <div className="min-w-0">
        <UsageSessions sessions={sessions} agentNames={agentNames} periodTokens={tokens} onOpen={(id) => navigate(sessionPath(id))} />
      </div>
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
    <div className="@container flex max-w-[1440px] flex-col gap-10 px-2.5 py-2">
      <PageHeader />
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
