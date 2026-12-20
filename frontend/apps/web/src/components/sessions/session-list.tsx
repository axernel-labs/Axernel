import { useCallback, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { MAX_PAGE_SIZE } from '@/api/pagination'
import { listSessions } from '@/api/sessions'
import { SESSION_VIEW_LABEL, SESSION_VIEWS, sessionQuery, sift, siftedHere, type SessionView } from '@/calc/filter-sessions'
import type { LastRun } from '@/calc/last-runs'
import { DataListSkeleton, EmptyState, SearchField, type SkeletonBar } from '@/components/branded'
import { Pagination } from '@/components/shared/pagination'
import { Button } from '@/components/ui/button'
import { SegmentedControl } from '@/components/ui/segmented-control'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useDebounced } from '@/hooks/use-debounced'
import { readLastRun } from '@/hooks/use-last-runs'
import { mapBounded } from '@/lib/map-bounded'
import { ROUTES, runAgentPath } from '@/lib/routes'
import { SESSION_COLUMNS, SessionRows } from './session-rows'
import { StageLegend } from './stage-strip'

const PAGE_SIZE = 20
const SEARCH_DELAY_MS = 300
const VIEW_OPTIONS = SESSION_VIEWS.map((view) => ({ value: view, label: SESSION_VIEW_LABEL[view] }))
const SKELETON: SkeletonBar[] = [[{ w: 200, h: 4 }, { w: 120, h: 3 }], { w: 120, h: 3 }, { w: 80, h: 3 }, { w: 30, h: 3 }, { w: 50, h: 3 }]

type Loaded = { status: 'loading' } | { status: 'error' } | { status: 'ready'; sessions: LastRun[]; totalPages: number }

async function load(view: SessionView, agentId: string | undefined, search: string, page: number): Promise<Loaded> {
  const query = sessionQuery({ view, agentId, search })
  // ponytail: views by how a run ended look at the newest 100 sessions only;
  // move them to the platform once it can filter by it.
  const found = siftedHere(view) ? await listSessions(query, 1, MAX_PAGE_SIZE) : await listSessions(query, page, PAGE_SIZE)
  const sessions = await mapBounded(found.items, readLastRun)
  return siftedHere(view) ? { status: 'ready', sessions: sift(view, sessions), totalPages: 1 } : { status: 'ready', sessions, totalPages: found.totalPages }
}

const ANY_AGENT = 'any'

type SessionListProps = {
  /** One agent's sessions only. */
  agentId?: string
  /** The project's agents, to name each session's and to filter by. */
  agentNames?: Map<string, string>
  initialView?: SessionView
  initialAgentId?: string
}

/** The project's sessions, or one agent's, with the filters over them. */
export function SessionList({ agentId: onlyAgentId, agentNames, initialView = 'all', initialAgentId }: SessionListProps) {
  const [chosenAgentId, setChosenAgentId] = useState(initialAgentId)
  const agentId = onlyAgentId ?? chosenAgentId
  const [view, setView] = useState<SessionView>(initialView)
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const [loaded, setLoaded] = useState<Loaded>({ status: 'loading' })
  const search = useDebounced(query.trim(), SEARCH_DELAY_MS)
  // Changing a filter sends a new read before the last one landed; only the
  // newest one sent may land.
  const loadsSent = useRef(0)

  const reload = useCallback(() => {
    const sent = ++loadsSent.current
    const land = (next: Loaded) => {
      if (sent === loadsSent.current) setLoaded(next)
    }
    setLoaded({ status: 'loading' })
    load(view, agentId, search, page).then(
      (next) => {
        // Sessions left the list since the last read, so this page is past its end.
        if (sent === loadsSent.current && next.status === 'ready' && page > 1 && next.sessions.length === 0) {
          setPage(Math.max(1, Math.min(next.totalPages, page - 1)))
          return
        }
        land(next)
      },
      () => land({ status: 'error' }),
    )
  }, [view, agentId, search, page])

  useEffect(() => {
    reload()
    return () => {
      loadsSent.current += 1
    }
  }, [reload])

  const filtered = view !== 'all' || search !== '' || chosenAgentId !== undefined

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <SegmentedControl
          options={VIEW_OPTIONS}
          value={view}
          onValueChange={(next) => {
            setView(next)
            setPage(1)
          }}
          aria-label="Show sessions"
        />
        <div className="flex flex-wrap items-center gap-2">
          {agentNames && (
            <Select
              value={chosenAgentId ?? ANY_AGENT}
              onValueChange={(next) => {
                setChosenAgentId(next === ANY_AGENT ? undefined : next)
                setPage(1)
              }}
            >
              <SelectTrigger aria-label="Agent" className="w-[180px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ANY_AGENT}>Any agent</SelectItem>
                {[...agentNames].map(([id, name]) => (
                  <SelectItem key={id} value={id}>
                    {name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          <SearchField
            value={query}
            onChange={(next) => {
              setQuery(next)
              setPage(1)
            }}
            placeholder="Find a session"
            label="Find a session"
            className="w-[220px]"
          />
        </div>
      </div>
      {siftedHere(view) && (
        <p className="mb-3 text-meta text-fg-muted">Based on the latest run in each of the {MAX_PAGE_SIZE} newest matching sessions.</p>
      )}
      {loaded.status === 'loading' && <DataListSkeleton columns={SESSION_COLUMNS} shape={SKELETON} rows={5} />}
      {loaded.status === 'error' && <EmptyState title="Sessions could not be loaded" action={<Button variant="outline" onClick={reload}>Try again</Button>} />}
      {loaded.status === 'ready' && loaded.sessions.length === 0 && (
        filtered ? (
          <EmptyState title="No sessions match" description="Try another search or clear the filters." />
        ) : (
          <EmptyState
            title="No sessions yet"
            description="Run an agent to start a session."
            action={
              <Button asChild variant="outline">
                <Link to={agentId ? runAgentPath(agentId) : ROUTES.runAgent}>New session</Link>
              </Button>
            }
          />
        )
      )}
      {loaded.status === 'ready' && loaded.sessions.length > 0 && (
        <>
          <SessionRows sessions={loaded.sessions} agentNames={agentNames} />
          <Pagination page={page} totalPages={loaded.totalPages} onPageChange={setPage} />
          <StageLegend />
        </>
      )}
    </div>
  )
}
