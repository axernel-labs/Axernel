import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { listAllAgents, type Agent } from '@/api/agents'
import { SessionState } from '@/api/contract'
import { getRun, type Run } from '@/api/runs'
import { listAllSessions, type Session } from '@/api/sessions'
import { ALL, INITIAL_SESSION_FILTERS, visibleSessions, type SessionFilters } from '@/calc/filter-sessions'
import { PageHeader } from '@/components/branded'
import { SessionList, type SessionListStatus } from '@/components/sessions/session-list'
import { SessionListToolbar } from '@/components/sessions/session-list-toolbar'
import { Button } from '@/components/ui/button'
import { useSessionBadge } from '@/contexts/session-badge-context'
import { newSessionPath, sessionPath } from '@/lib/routes'

const PAGE_SIZE = 20

/** The last run of each row on the page: the one fact a row cannot read from
 *  its session. A failed read leaves the cell empty. */
async function lastRunsOf(sessions: Session[]): Promise<Map<string, Run>> {
  const read = await Promise.all(sessions.map((session) => (session.latestRunId ? getRun(session.id, session.latestRunId).catch(() => null) : null)))
  return new Map(read.flatMap((run) => (run ? [[run.id, run]] : [])))
}

export function SessionsListPage() {
  const navigate = useNavigate()
  const { setCount } = useSessionBadge()
  // `?agentId=` is how an agent's page links to its own sessions.
  const [searchParams] = useSearchParams()
  const [filters, setFilters] = useState<SessionFilters>(() => ({ ...INITIAL_SESSION_FILTERS, agentId: searchParams.get('agentId') ?? ALL }))
  const [page, setPage] = useState(1)
  const [status, setStatus] = useState<SessionListStatus>('loading')
  const [sessions, setSessions] = useState<Session[]>([])
  const [agents, setAgents] = useState<Agent[]>([])
  const [lastRuns, setLastRuns] = useState<Map<string, Run>>(new Map())
  // Switching the state filter sends a new read before the last one landed;
  // only the newest one sent may land.
  const loadsSent = useRef(0)

  const load = useCallback(() => {
    const sent = ++loadsSent.current
    setStatus('loading')
    const states = filters.state === ALL ? undefined : [filters.state as SessionState]
    Promise.all([listAllSessions({ states }), listAllAgents()]).then(
      ([allSessions, allAgents]) => {
        if (sent !== loadsSent.current) return
        setSessions(allSessions)
        setAgents(allAgents)
        if (!states) setCount(allSessions.filter((session) => session.state === SessionState.SESSION_STATE_RUNNING).length)
        setStatus('ready')
      },
      () => {
        if (sent === loadsSent.current) setStatus('error')
      },
    )
  }, [filters.state, setCount])

  useEffect(load, [load])

  const shown = useMemo(() => visibleSessions(sessions, filters), [sessions, filters])
  const totalPages = Math.max(1, Math.ceil(shown.length / PAGE_SIZE))
  const visible = useMemo(() => shown.slice((page - 1) * PAGE_SIZE, page * PAGE_SIZE), [shown, page])

  useEffect(() => {
    let cancelled = false
    lastRunsOf(visible).then((read) => {
      if (!cancelled) setLastRuns(read)
    })
    return () => {
      cancelled = true
    }
  }, [visible])

  const agentNames = new Map(agents.map((agent) => [agent.id, agent.name]))

  return (
    <>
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
        sessions={visible}
        agentNames={agentNames}
        lastRuns={lastRuns}
        filtered={filters.state !== ALL || filters.agentId !== ALL || filters.query.trim() !== ''}
        page={page}
        totalPages={totalPages}
        hasAgents={agents.length > 0}
        onPageChange={setPage}
        onRowClick={(id) => navigate(sessionPath(id))}
        onReload={load}
      />
    </>
  )
}
