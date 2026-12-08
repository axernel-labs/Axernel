import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { listRecentSessions, listSessionUsage } from '@/api/sessions'
import { countOf } from '@/calc/count-of'
import { ALL_TIME, costCoverage, formatCompact, formatCost, initialUsageFilters, rowTokens, usageGaps, usageView, type SessionUsageSample } from '@/calc/usage-totals'
import { DataListSkeleton, EmptyState, PageHeader } from '@/components/branded'
import { UsageByAgent } from '@/components/usage/usage-by-agent'
import { UsageFigures } from '@/components/usage/usage-figures'
import { UsageSessions } from '@/components/usage/usage-sessions'
import { UsageToolbar } from '@/components/usage/usage-toolbar'
import { UsageTrend } from '@/components/usage/usage-trend'
import { Button } from '@/components/ui/button'
import { sessionPath } from '@/lib/routes'

// ponytail: usage is read one session at a time, so the page sums the newest
// 200 sessions and says so; a project usage endpoint would lift the cap.
const SESSION_LIMIT = 200

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; samples: SessionUsageSample[]; total: number; agents: Agent[] }

const NOTHING_LOADED: SessionUsageSample[] = []

/** `/usage`: what the project's runs have used, by day, by agent and by
 *  session, summed from each session's usage. */
export function UsagePage() {
  const navigate = useNavigate()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [filters, setFilters] = useState(initialUsageFilters)

  const reload = useCallback(() => {
    setLoaded({ status: 'loading' })
    Promise.all([listRecentSessions(SESSION_LIMIT).then(async ({ sessions, total }) => ({ samples: await listSessionUsage(sessions), total })), listAllAgents()]).then(
      ([{ samples, total }, agents]) => setLoaded({ status: 'ready', samples, total, agents }),
      () => setLoaded({ status: 'error' }),
    )
  }, [])

  // `ProjectGate` remounts this page when the project changes, so it loads afresh.
  useEffect(reload, [reload])

  const samples = loaded.status === 'ready' ? loaded.samples : NOTHING_LOADED
  const agents = loaded.status === 'ready' ? loaded.agents : undefined
  const view = useMemo(() => usageView(samples, new Map(agents?.map((agent) => [agent.id, agent.name])), filters, new Date()), [samples, agents, filters])

  if (loaded.status === 'loading') return <DataListSkeleton columns="minmax(0,1fr)" shape={[{ w: 240, h: 4 }]} rows={6} />
  if (loaded.status === 'error') {
    return <EmptyState title="Usage could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />
  }
  if (!loaded.samples.some(({ usage }) => usage.recordedRuns + usage.pendingRuns + usage.unavailableRuns > 0)) {
    return <EmptyState title="No usage yet" description="Usage appears here once a session has run." />
  }

  const { totals } = view
  const tokens = rowTokens(totals)
  const gaps = usageGaps(totals)

  return (
    <div className="@container flex max-w-[1440px] flex-col gap-10 px-2.5 py-2">
      <PageHeader status={loaded.total > loaded.samples.length ? <span className="text-meta text-fg-muted">{`Newest ${loaded.samples.length} of ${countOf(loaded.total, 'session')}`}</span> : undefined} />
      <UsageToolbar filters={filters} onFiltersChange={setFilters} agents={loaded.agents} />
      {view.sessions.length === 0 ? (
        <EmptyState
          title="No sessions match"
          description="Nothing started in this period fits the search and filters."
          action={
            <Button variant="outline" onClick={() => setFilters({ ...initialUsageFilters(), period: ALL_TIME })}>
              Show all time, unfiltered
            </Button>
          }
        />
      ) : (
        // Two columns only once the main one keeps the 640px the session list
        // needs. Below that the aside dissolves into the flow.
        <div className="grid gap-x-10 gap-y-10 @[960px]:grid-cols-[minmax(0,1fr)_280px] @[960px]:grid-rows-[auto_auto_1fr]">
          <UsageFigures
            className="grid-cols-[repeat(3,minmax(0,13rem))]"
            figures={[
              {
                label: 'Runs',
                value: totals.recordedRuns,
                note: gaps.length ? gaps.join(' · ') : `${formatCompact(totals.recordedRuns === 0 ? 0 : Math.round(tokens / totals.recordedRuns))} tokens a run`,
              },
              { label: 'Sessions', value: totals.sessions, note: view.agents === 1 ? 'with 1 agent' : `across ${view.agents} agents` },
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
            <UsageByAgent rows={view.byAgent} totalTokens={tokens} />
          </aside>
          <div className="min-w-0">
            <UsageTrend days={view.byDay} />
          </div>
          <div className="min-w-0">
            <UsageSessions rows={view.sessions} totalTokens={tokens} onOpen={(id) => navigate(sessionPath(id))} />
          </div>
        </div>
      )}
    </div>
  )
}
