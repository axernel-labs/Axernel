import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { SessionState } from '@/api/contract'
import { getRun, type Run } from '@/api/runs'
import { listSessions, type Session } from '@/api/sessions'
import { ALL, INITIAL_SESSION_FILTERS, sessionQuery, type SessionFilters } from '@/calc/filter-sessions'
import { PageHeader } from '@/components/branded'
import { SessionList, type SessionListStatus } from '@/components/sessions/session-list'
import { SessionListToolbar } from '@/components/sessions/session-list-toolbar'
import { PaginatedPage } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { useSessionBadge } from '@/contexts/session-badge-context'
import { useDebounced } from '@/hooks/use-debounced'
import { newSessionPath, sessionPath } from '@/lib/routes'

const PAGE_SIZE = 20
const SEARCH_DELAY_MS = 300

/** The last run of each row on the page: the one fact a row cannot read from
 *  its session. A failed read leaves the cell empty. */
async function lastRunsOf(sessions: Session[]): Promise<Map<string, Run>> {
  const read = await Promise.all(sessions.map((session) => (session.latestRunId ? getRun(session.id, session.latestRunId).catch(() => null) : null)))
  return new Map(read.flatMap((run) => (run ? [[run.id, run]] : [])))
}

export function SessionsListPage() {
  const navigate = useNavigate()
  const { setCount } = useSessionBadge()
  // `?agentId=` opens the list on one agent's sessions.
  const [searchParams] = useSearchParams()
  const [filters, setFilters] = useState<SessionFilters>(() => ({ ...INITIAL_SESSION_FILTERS, agentId: searchParams.get('agentId') ?? ALL }))
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState<SessionListStatus>('loading')
  const [sessions, setSessions] = useState<Session[]>([])
  const [agents, setAgents] = useState<Agent[]>([])
  const [lastRuns, setLastRuns] = useState<Map<string, Run>>(new Map())
  const [totalPages, setTotalPages] = useState(1)
  // Changing a filter or the page sends a new read before the last one
  // landed; only the newest one sent may land.
  const loadsSent = useRef(0)
  const { state, agentId } = filters
  const query = useDebounced(filters.query.trim(), SEARCH_DELAY_MS)

  const load = useCallback(() => {
    const sent = ++loadsSent.current
    setStatus('loading')
    // Only the sidebar badge needs the count, so failing to read it leaves the
    // badge as it was and the list alone.
    listSessions({ states: [SessionState.SESSION_STATE_RUNNING] }, 1, 1).then(
      (running) => {
        if (sent === loadsSent.current) setCount(running.total)
      },
      () => {},
    )
    Promise.all([listSessions(sessionQuery({ state, agentId, query }), page, PAGE_SIZE), listAllAgents()]).then(
      ([found, allAgents]) => {
        if (sent !== loadsSent.current) return
        // Sessions left the list since the last read, so this page is past its end.
        if (page > 1 && found.items.length === 0) {
          setPage(Math.max(1, Math.min(found.totalPages, page - 1)))
          return
        }
        setSessions(found.items)
        setTotalPages(found.totalPages)
        setAgents(allAgents)
        setStatus('ready')
      },
      () => {
        if (sent === loadsSent.current) setStatus('error')
      },
    )
  }, [state, agentId, query, page, setCount])

  useEffect(() => {
    load()
    // Leaving, as a change of project does, drops whatever has not landed.
    return () => {
      loadsSent.current += 1
    }
  }, [load])

  useEffect(() => {
    let cancelled = false
    lastRunsOf(sessions).then((read) => {
      if (!cancelled) setLastRuns(read)
    })
    return () => {
      cancelled = true
    }
  }, [sessions])

  const agentNames = new Map(agents.map((agent) => [agent.id, agent.name]))

  return (
    <PaginatedPage>
      <PageHeader
        actions={
          <Button asChild>
            <Link to={newSessionPath(filters.agentId === ALL ? undefined : filters.agentId)}>New session</Link>
          </Button>
        }
      />
      <SessionListToolbar
        filters={filters}
        onFiltersChange={(next) => {
          setFilters(next)
          setPage(1)
        }}
        agents={agents}
      />
      <SessionList
        status={status}
        sessions={sessions}
        agentNames={agentNames}
        lastRuns={lastRuns}
        filtered={state !== ALL || agentId !== ALL || query !== ''}
        page={page}
        totalPages={totalPages}
        hasAgents={agents.length > 0}
        onPageChange={setPage}
        onRowClick={(id) => navigate(sessionPath(id))}
        onReload={load}
      />
    </PaginatedPage>
  )
}
