import type { Run } from '@/api/runs'
import type { Session } from '@/api/sessions'
import { absoluteAge, DataListCell, DataListName, DataListRow, relativeAge, StatusText } from '@/components/branded'
import { SESSION_LIST_COLUMNS } from './session-list-columns'

/** One session as a list row. The last run is read per row, so it fills in
 *  a moment after the row itself. */
export function SessionRow({ session, agentName, lastRun, onActivate }: { session: Session; agentName: string; lastRun?: Run; onActivate: () => void }) {
  return (
    <DataListRow columns={SESSION_LIST_COLUMNS} onActivate={onActivate} label={session.name}>
      <DataListName name={session.name} />
      <StatusText domain="session" state={session.state} />
      <DataListCell>{agentName}</DataListCell>
      <div className="flex min-w-0 items-center gap-2">
        {lastRun ? (
          <>
            <StatusText domain="run" state={lastRun.status.phase} />
            <span className="truncate text-meta text-fg-muted" title={absoluteAge(lastRun.createdAt) ?? undefined}>
              {relativeAge(lastRun.createdAt)}
            </span>
          </>
        ) : (
          !session.latestRunId && <span className="text-meta text-fg-muted">No runs yet</span>
        )}
      </div>
      <DataListCell title={absoluteAge(session.createdAt) ?? undefined}>{relativeAge(session.createdAt)}</DataListCell>
    </DataListRow>
  )
}
