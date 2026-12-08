import { useState, type ReactNode } from 'react'
import type { Run } from '@/api/runs'
import type { ConnectionState } from '@/calc/connection-state'
import type { ActivityState } from '@/calc/run-activity'
import { isTerminalPhase } from '@/calc/run-phase'
import { Disclosure } from '@/components/branded'
import { ActivityView } from './activity-view'
import { ActivityUnavailableBanner, ConnectionLine } from './connection-line'
import { StatusRail } from './status-rail'

/**
 * A run's live activity block. A run in flight is the thing to watch: a panel
 * with the phase rail, the connection line and the feed, three separate
 * elements. A finished run's output is the thing to read, so its feed folds
 * behind "Activity", open by itself only for someone who watched it finish.
 */
export function RunActivityView({
  run,
  activity,
  connection,
  action,
}: {
  run: Run
  activity: ActivityState
  connection: ConnectionState
  /** What can be done to the run in flight, at the rail's end. */
  action?: ReactNode
}) {
  const terminal = isTerminalPhase(run.status.phase)
  const [wasWatched] = useState(() => !terminal)

  if (terminal) {
    return (
      <div className="flex flex-col items-start gap-3">
        <Disclosure label={activity.items.length > 0 ? `Activity (${activity.items.length})` : 'Activity'} defaultOpen={wasWatched && activity.items.length > 0}>
          {connection.phase === 'unavailable' ? (
            <p className="text-meta text-fg-muted">Live activity is no longer kept for this run: it went with the sandbox. The run itself is unaffected.</p>
          ) : (
            <div className="w-full border-l border-border-subtle pl-4">
              <ActivityView items={activity.items} terminal />
            </div>
          )}
        </Disclosure>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4 rounded-lg border border-border-subtle p-4">
      <div className="flex items-center gap-4">
        <div className="min-w-0 flex-1">
          <StatusRail run={run} />
        </div>
        {action}
      </div>
      <ConnectionLine state={connection} />
      <ActivityUnavailableBanner state={connection} />
      <ActivityView items={activity.items} />
    </div>
  )
}
