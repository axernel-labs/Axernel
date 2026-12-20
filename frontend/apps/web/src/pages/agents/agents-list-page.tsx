import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { arrangeAgents, type AgentFilter, type AgentSort } from '@/calc/last-runs'
import { AGENT_COLUMNS, AgentList } from '@/components/agents/agent-list'
import { DataListSkeleton, EmptyState, PageHeader, SearchField } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { SegmentedControl, type SegmentedControlOption } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCurrentProject } from '@/contexts/current-project-context'
import { useLastRuns } from '@/hooks/use-last-runs'
import { ROUTES } from '@/lib/routes'

const PAGE_SIZE = 20
const FILTERS: SegmentedControlOption<AgentFilter>[] = [
  { value: 'all', label: 'All' },
  { value: 'failed', label: 'Last run failed' },
  { value: 'never', label: 'Never run' },
]
const NO_RUNS = new Map()
const NO_AGENTS: Agent[] = []

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; agents: Agent[] }

// ponytail: every agent is loaded into the browser, because the endpoint has
// no search parameter; move the search server side when it does.
export function AgentsListPage() {
  const project = useCurrentProject().project!
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<AgentFilter>('all')
  const [sort, setSort] = useState<AgentSort>('recent')
  const [page, setPage] = useState(1)
  const agents = loaded.status === 'ready' ? loaded.agents : NO_AGENTS
  const { lastRuns, failed: lastRunsFailed, retry } = useLastRuns(agents)

  const load = useCallback(() => {
    setLoaded({ status: 'loading' })
    listAllAgents().then(
      (all) => setLoaded({ status: 'ready', agents: all }),
      () => setLoaded({ status: 'error' }),
    )
  }, [])
  useEffect(load, [load])

  const words = query.trim().toLowerCase()
  const matching = agents.filter(({ name, description }) => `${name} ${description}`.toLowerCase().includes(words))
  // Until the runs are read, "never run" would be every agent.
  const found = lastRuns || filter === 'all' ? arrangeAgents(matching, lastRuns ?? NO_RUNS, filter, sort) : NO_AGENTS
  const totalPages = Math.ceil(found.length / PAGE_SIZE)

  function narrow(change: () => void) {
    change()
    setPage(1)
  }

  return (
    <>
      <PageHeader
        title="Agents"
        subtitle={loaded.status === 'ready' && `${agents.length} in ${project.name}.`}
        actions={
          <Button asChild>
            <Link to={ROUTES.newAgent}>New agent</Link>
          </Button>
        }
      />
      {agents.length > 0 && (
        <div className="mb-3 flex flex-wrap items-center gap-3">
          <SearchField value={query} onChange={(next) => narrow(() => setQuery(next))} placeholder="Find an agent" label="Find an agent" className="max-w-[260px]" />
          <SegmentedControl options={FILTERS} value={filter} onValueChange={(next) => narrow(() => setFilter(next))} aria-label="Show agents" />
          <Select value={sort} onValueChange={(next) => narrow(() => setSort(next as AgentSort))}>
            <SelectTrigger aria-label="Sort by" className="ml-auto w-[160px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="recent">Recently run</SelectItem>
              <SelectItem value="name">Name</SelectItem>
            </SelectContent>
          </Select>
        </div>
      )}
      {loaded.status === 'error' && <EmptyState title="Agents could not be loaded" action={<Button variant="outline" onClick={load}>Try again</Button>} />}
      {filter !== 'all' && !lastRuns && lastRunsFailed ? (
        <EmptyState title="How the agents last ran could not be read" action={<Button variant="outline" onClick={retry}>Try again</Button>} />
      ) : loaded.status === 'loading' || (filter !== 'all' && !lastRuns && agents.length > 0) ? (
        <DataListSkeleton columns={AGENT_COLUMNS} shape={[[{ w: 160, h: 4 }, { w: 220, h: 3 }], { w: 100, h: 3 }, { w: 120, h: 3 }, null]} rows={5} />
      ) : (
        <AgentList agents={found.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE)} lastRuns={lastRuns} />
      )}
      {loaded.status === 'ready' && agents.length === 0 && (
        <EmptyState
          title="No agents yet"
          description="An agent pins a model, an environment and the instructions every session of it follows."
          action={
            <Button asChild variant="outline">
              <Link to={ROUTES.newAgent}>New agent</Link>
            </Button>
          }
        />
      )}
      {agents.length > 0 && found.length === 0 && (filter === 'all' || lastRuns) && <EmptyState title="No agents match" description="Try another name, or clear the filter." />}
      <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
    </>
  )
}
