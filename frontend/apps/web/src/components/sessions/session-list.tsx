import { Link } from 'react-router-dom'
import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { DataListHeader, DataListSkeleton, EmptyState, type SkeletonBar } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { ROUTES } from '@/lib/routes'
import { SESSION_LIST_COLUMNS, SESSION_LIST_LABELS } from './session-list-columns'
import { SessionRow } from './session-row'

export type SessionListStatus = 'loading' | 'ready' | 'error'

const SKELETON_SHAPE: SkeletonBar[] = [{ w: 200, h: 4 }, { w: 70, h: 3 }, { w: 120, h: 3 }, { w: 120, h: 3 }, { w: 64, h: 3 }]

function Pagination({ page, totalPages, onPageChange }: { page: number; totalPages: number; onPageChange: (page: number) => void }) {
  return (
    <div className="flex items-center justify-end gap-3 pt-3 text-meta text-fg-muted">
      <Button type="button" variant="ghost" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>
        Previous
      </Button>
      <span>{`Page ${page} of ${totalPages}`}</span>
      <Button type="button" variant="ghost" size="sm" disabled={page >= totalPages} onClick={() => onPageChange(page + 1)}>
        Next
      </Button>
    </div>
  )
}

/** The `/sessions` list body: the skeleton, the rows with their pages, or the
 *  empty state, which sends a project with no agent to make one first. */
export function SessionList({
  status,
  sessions,
  agentNames,
  lastRuns,
  filtered,
  page,
  totalPages,
  hasAgents,
  onPageChange,
  onRowClick,
  onReload,
}: {
  status: SessionListStatus
  sessions: Session[]
  agentNames: Map<string, string>
  lastRuns: Map<string, Run>
  /** A filter is narrowing the list, so an empty one is a miss, not a start. */
  filtered: boolean
  page: number
  totalPages: number
  hasAgents: boolean
  onPageChange: (page: number) => void
  onRowClick: (sessionId: string) => void
  onReload: () => void
}) {
  if (status === 'error') {
    return <EmptyState title="Sessions could not be loaded" action={<Button variant="outline" onClick={onReload}>Try again</Button>} />
  }

  if (status === 'loading') {
    return (
      <div className="flex flex-col">
        <DataListHeader columns={SESSION_LIST_COLUMNS} labels={SESSION_LIST_LABELS} />
        <DataListSkeleton columns={SESSION_LIST_COLUMNS} shape={SKELETON_SHAPE} rows={5} />
      </div>
    )
  }

  if (sessions.length === 0) {
    if (filtered) return <EmptyState title="No sessions match" description="Try another state, agent or search." />
    return (
      <EmptyState
        title="No sessions yet"
        description={hasAgents ? 'Start a session with one of your agents.' : 'A session runs an agent, so define one first.'}
        action={
          <Button asChild variant="outline">
            <Link to={hasAgents ? ROUTES.newSession : ROUTES.newAgent}>{hasAgents ? 'New session' : 'New agent'}</Link>
          </Button>
        }
      />
    )
  }

  return (
    <div className="flex flex-col">
      <DataListHeader columns={SESSION_LIST_COLUMNS} labels={SESSION_LIST_LABELS} />
      {sessions.map((session) => (
        <SessionRow
          key={session.id}
          session={session}
          agentName={agentNames.get(session.agentId) ?? session.agentId}
          lastRun={session.latestRunId ? lastRuns.get(session.latestRunId) : undefined}
          onActivate={() => onRowClick(session.id)}
        />
      ))}
      {totalPages > 1 && <Pagination page={page} totalPages={totalPages} onPageChange={onPageChange} />}
    </div>
  )
}
