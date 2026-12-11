import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { SessionSort, SessionState } from '@/api/contract'
import { listAllAgents } from '@/api/agents'
import { listConfiguredModels } from '@/api/configured-models'
import { listEnvironments } from '@/api/environments'
import { listFiles } from '@/api/files'
import { MAX_PAGE_SIZE } from '@/api/pagination'
import { listRuns } from '@/api/runs'
import { listSecrets } from '@/api/secrets'
import { listSessions, type Session } from '@/api/sessions'
import { getProjectUsage, type ProjectUsage } from '@/api/usage'
import { gettingStartedSteps, nextStep, type ProjectCounts } from '@/calc/getting-started'
import {
  ACTIVITY_PERIODS,
  DEFAULT_PERIOD,
  attentionItems,
  overviewActivity,
  runOutcomes,
  sessionMix,
  type ActivityPeriod,
  type AttentionItem,
  type RunOutcomes,
  type SessionMixEntry,
} from '@/calc/overview-stats'
import { ALL_AGENTS, usageQuery } from '@/calc/usage-totals'
import { EmptyState, PageHeader } from '@/components/branded'
import { GettingStarted } from '@/components/overview/getting-started'
import { NeedsAttention } from '@/components/overview/needs-attention'
import { OverviewSkeleton } from '@/components/overview/overview-skeleton'
import { ProjectInventory, type InventoryItem } from '@/components/overview/project-inventory'
import { RunsPerDay } from '@/components/overview/runs-per-day'
import { SessionMix } from '@/components/overview/session-mix'
import { StatCards } from '@/components/overview/stat-cards'
import { TopAgents } from '@/components/overview/top-agents'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCurrentProject } from '@/contexts/current-project-context'
import { mapBounded } from '@/lib/map-bounded'
import { ROUTES } from '@/lib/routes'

// ponytail: how runs ended and which ones failed is read from the newest 25
// sessions, one page each; a project-wide runs endpoint would let the page
// read more.
const SAMPLED_SESSIONS = 25

type Ready = {
  status: 'ready'
  counts: ProjectCounts
  inventory: InventoryItem[]
  usage: Record<ActivityPeriod, ProjectUsage>
  agentNames: Map<string, string>
  loadedAt: Date
  mix: SessionMixEntry[]
  outcomes: RunOutcomes
  attention: AttentionItem[]
  sessionsCovered: number
}

type Loaded = { status: 'loading' } | { status: 'error' } | Ready

async function stateCounts(): Promise<{ counts: Record<SessionState, number>; waiting: Session[] }> {
  const [idle, running, waiting, closed] = await Promise.all([
    listSessions({ states: [SessionState.SESSION_STATE_IDLE] }, 1, 1),
    listSessions({ states: [SessionState.SESSION_STATE_RUNNING] }, 1, 1),
    listSessions({ states: [SessionState.SESSION_STATE_REQUIRES_ACTION] }, 1, MAX_PAGE_SIZE),
    listSessions({ states: [SessionState.SESSION_STATE_CLOSED] }, 1, 1),
  ])
  return {
    counts: {
      [SessionState.SESSION_STATE_IDLE]: idle.total,
      [SessionState.SESSION_STATE_RUNNING]: running.total,
      [SessionState.SESSION_STATE_REQUIRES_ACTION]: waiting.total,
      [SessionState.SESSION_STATE_CLOSED]: closed.total,
    },
    waiting: waiting.items,
  }
}

/** One read per period: a session counts once in each, so a shorter period
 *  cannot be worked out from a longer one. */
async function usageByPeriod(now: Date): Promise<Record<ActivityPeriod, ProjectUsage>> {
  const usageOver = (period: ActivityPeriod) => getProjectUsage(usageQuery({ period, agentId: ALL_AGENTS }, now))
  const [week, fortnight, month] = await Promise.all([usageOver('7'), usageOver('14'), usageOver('30')])
  return { '7': week, '14': fortnight, '30': month }
}

// A list answers with its total whatever the page size, so a count costs one row.
async function load(): Promise<Ready> {
  const now = new Date()
  const [agents, models, environments, secrets, files, recent, states, usage] = await Promise.all([
    listAllAgents(),
    listConfiguredModels(1, 1),
    listEnvironments(1, 1),
    listSecrets(1, 1),
    listFiles('project', 1, 1),
    listSessions({ sort: SessionSort.SESSION_SORT_NEWEST }, 1, SAMPLED_SESSIONS),
    stateCounts(),
    usageByPeriod(now),
  ])
  const pages = await mapBounded(recent.items, (session) => listRuns(session.id, 1, MAX_PAGE_SIZE))
  const samples = pages.flatMap((page, index) => page.items.map((run) => ({ run, session: recent.items[index] })))
  return {
    status: 'ready',
    counts: { configuredModels: models.total, environments: environments.total, agents: agents.length, sessions: recent.total },
    inventory: [
      { label: 'Agents', count: agents.length, to: ROUTES.agents },
      { label: 'Environments', count: environments.total, to: ROUTES.environments },
      { label: 'Secrets', count: secrets.total, to: ROUTES.secrets },
      { label: 'Files', count: files.total, to: ROUTES.files },
    ],
    usage,
    agentNames: new Map(agents.map((agent) => [agent.id, agent.name])),
    loadedAt: now,
    mix: sessionMix(states.counts),
    outcomes: runOutcomes(samples),
    attention: attentionItems(states.waiting, samples),
    sessionsCovered: recent.items.length,
  }
}

function Dashboard({ loaded, period }: { loaded: Ready; period: ActivityPeriod }) {
  const activity = overviewActivity(loaded.usage[period], loaded.agentNames, loaded.loadedAt, period)
  return (
    <>
      <StatCards activity={activity} outcomes={loaded.outcomes} sessionsCovered={loaded.sessionsCovered} />
      <div className="grid grid-cols-1 gap-4 @3xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <RunsPerDay days={activity.days} />
        <NeedsAttention items={loaded.attention} sessionsCovered={loaded.sessionsCovered} />
      </div>
      <div className="grid grid-cols-1 gap-4 @3xl:grid-cols-2">
        <TopAgents agents={activity.topAgents} period={period} />
        <SessionMix mix={loaded.mix} inventory={loaded.inventory} />
      </div>
    </>
  )
}

/**
 * `/overview`: where a person lands. A project that has not run anything yet
 * leads with the steps to a first result; one that has leads with what it has
 * been doing over the chosen period, how its latest runs ended and what
 * needs a look.
 */
export function OverviewPage() {
  const { project } = useCurrentProject()
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [period, setPeriod] = useState<ActivityPeriod>(DEFAULT_PERIOD)

  const reload = useCallback(() => {
    setLoaded({ status: 'loading' })
    load().then(setLoaded, () => setLoaded({ status: 'error' }))
  }, [])

  // `ProjectGate` remounts this page when the project changes, so it loads afresh.
  useEffect(reload, [reload])

  if (loaded.status === 'error') {
    return <EmptyState title="The overview could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />
  }

  const steps = loaded.status === 'ready' ? gettingStartedSteps(loaded.counts) : []

  return (
    <div className="@container flex max-w-[1600px] flex-col gap-4 px-2.5 py-2">
      <PageHeader
        actions={
          <Button asChild>
            <Link to={ROUTES.newSession}>New session</Link>
          </Button>
        }
      />
      <div className="flex items-end justify-between gap-4 pb-2">
        <div className="flex min-w-0 flex-col">
          <h2 className="truncate text-title font-medium text-foreground">{project?.name}</h2>
          <span className="text-meta text-fg-muted">Project overview</span>
        </div>
        {loaded.status === 'ready' && loaded.counts.sessions > 0 && (
          <Select value={period} onValueChange={(value) => setPeriod(value as ActivityPeriod)}>
            <SelectTrigger aria-label="Period">
              <SelectValue />
            </SelectTrigger>
            <SelectContent align="end">
              {ACTIVITY_PERIODS.map((days) => (
                <SelectItem key={days} value={days}>{`Last ${days} days`}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        )}
      </div>
      {loaded.status === 'loading' ? (
        <OverviewSkeleton />
      ) : (
        <>
          {nextStep(steps) && (
            <div className="max-w-[640px] pb-4">
              <GettingStarted steps={steps} />
            </div>
          )}
          {loaded.counts.sessions > 0 ? <Dashboard loaded={loaded} period={period} /> : <ProjectInventory items={loaded.inventory} />}
        </>
      )}
    </div>
  )
}
