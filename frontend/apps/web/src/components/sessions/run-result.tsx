import { useState } from 'react'
import { Link } from 'react-router-dom'
import { cancelRun, type Run } from '@/api/runs'
import type { FirstRun } from '@/hooks/use-first-run'
import { formatDuration } from '@/calc/format-duration'
import { isTerminalPhase } from '@/calc/run-phase'
import { runSeconds } from '@/calc/run-stages'
import { StatusText } from '@/components/branded'
import { RequestErrorCard } from '@/components/shared/request-error-card'
import { Button } from '@/components/ui/button'
import { useRunActivity } from '@/hooks/use-run-activity'
import { sessionPath } from '@/lib/routes'
import { CancelRunAction } from './cancel-run-action'
import { ActivityUnavailableBanner, ConnectionLine } from './connection-line'
import { RunOutcomeView } from './run-outcome-view'
import { RunSteps } from './run-steps'

function OpenSession({ sessionId }: { sessionId: string }) {
  return (
    <Button asChild variant="outline" size="sm">
      <Link to={sessionPath(sessionId)}>Open session</Link>
    </Button>
  )
}

/** How a run started here went, beside the input it was given. */
export function RunResult({ firstRun, outputSchema }: { firstRun: FirstRun; outputSchema: unknown }) {
  if (!firstRun.run) return <RequestErrorCard message={`The session was created, but its first run was refused. ${firstRun.refusal}`} action={<OpenSession sessionId={firstRun.session.id} />} />
  return <WatchedRun key={firstRun.run.id} started={firstRun.run} outputSchema={outputSchema} />
}

function WatchedRun({ started, outputSchema }: { started: Run; outputSchema: unknown }) {
  const { run, activity, connection } = useRunActivity(started.sessionId, started)
  const [cancelRequested, setCancelRequested] = useState(false)
  const live = !isTerminalPhase(run.status.phase)

  async function cancel(): Promise<string | null> {
    try {
      await cancelRun(run.sessionId, run.id)
      setCancelRequested(true)
      return null
    } catch (error) {
      return (error as Error).message
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <div className="flex items-center gap-2.5">
        <StatusText domain="run" state={run.status.phase} />
        <span className="flex-1 font-mono text-meta text-fg-muted">{!live && formatDuration(runSeconds(run, run.updatedAt))}</span>
        {live && <CancelRunAction requested={cancelRequested} onCancel={cancel} />}
        <OpenSession sessionId={run.sessionId} />
      </div>
      {live && <ConnectionLine state={connection} />}
      <ActivityUnavailableBanner state={connection} />
      <RunOutcomeView run={run} outputSchema={outputSchema} />
      <RunSteps run={run} items={activity.items} />
    </div>
  )
}
