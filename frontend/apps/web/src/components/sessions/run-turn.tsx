import { useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import type { AgentArtifactRequirement } from '@/api/agents'
import type { Run, RunEvent, RunQuestion } from '@/api/runs'
import { clockTime } from '@/calc/clock-time'
import type { ConnectionState } from '@/calc/connection-state'
import { countOf } from '@/calc/count-of'
import { formatDuration } from '@/calc/format-duration'
import type { ActivityState } from '@/calc/run-activity'
import { runOutcome } from '@/calc/run-outcome'
import { isTerminalPhase } from '@/calc/run-phase'
import { runSeconds } from '@/calc/run-stages'
import { StatusText } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { CheckpointLine } from './checkpoint-line'
import { ActivityUnavailableBanner, ConnectionLine } from './connection-line'
import { RunArtifacts } from './run-artifacts'
import { RunDetailsDrawer } from './run-details-drawer'
import { RunInputView } from './run-input-view'
import { RunOutcomeView } from './run-outcome-view'
import { RunSteps } from './run-steps'
import { StatusRail } from './status-rail'
import { UsageLine } from './usage-line'

export type RunTurnProps = {
  run: Run
  /** Its place in the session, counted from one. */
  number: number
  activity: ActivityState
  connection: ConnectionState
  rawEvents: RunEvent[]
  outputSchema: unknown
  artifactRequirements: AgentArtifactRequirement[]
  checkpointEnabled: boolean
  /** The questions a reply run answered. */
  repliedQuestions: RunQuestion[]
  /** The form that answers its questions, in their place while they wait. */
  reply?: ReactNode
  /** Where its steps are drawn, when the panel shows this run. */
  panel: HTMLElement | null
  onShowSteps: () => void
}

/** The last thing a working run said, until its answer takes this place. */
function NowWorking({ activity }: { activity: ActivityState }) {
  const said = [...activity.items].reverse().find((item) => item.kind !== 'tool')
  return (
    <div>
      {said && <p className="line-clamp-2 animate-pulse text-[18px] font-medium leading-7 motion-reduce:animate-none">{said.text}</p>}
      <p className="mt-1 text-body text-fg-muted">The answer appears here when the run finishes.</p>
    </div>
  )
}

/**
 * One run as a turn of the session: what it was given and what it answered.
 * The steps it took are drawn in the page's panel from here, so one stream
 * serves both. The run's phase, the stream's connection and the checkpoint are
 * three separate lines, never one sentence.
 */
export function RunTurn({ run, number, activity, connection, rawEvents, outputSchema, artifactRequirements, checkpointEnabled, repliedQuestions, reply, panel, onShowSteps }: RunTurnProps) {
  const [detailsOpen, setDetailsOpen] = useState(false)
  const live = !isTerminalPhase(run.status.phase)
  const gone = !live && connection.phase === 'unavailable'

  return (
    <article id={`run-${run.id}`} aria-label={`Run ${number}`} className="flex scroll-mt-6 flex-col gap-5">
      <div className="flex flex-col gap-2">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-meta text-fg-muted">
          <span className="font-semibold text-foreground">{`Run ${number}`}</span>
          <StatusText domain="run" state={run.status.phase} />
          <span>{clockTime(run.createdAt)}</span>
          {!live && <span>{formatDuration(runSeconds(run, run.updatedAt))}</span>}
          <UsageLine usage={run.usage} />
          <span className="ml-auto flex">
            {!gone && (
              <Button variant="ghost" size="sm" onClick={onShowSteps}>
                {countOf(activity.items.length, 'step')}
              </Button>
            )}
            <Button variant="ghost" size="sm" onClick={() => setDetailsOpen(true)}>
              Details
            </Button>
          </span>
        </div>
        <RunInputView input={run.spec.input} questions={repliedQuestions} />
      </div>
      {live && <StatusRail run={run} />}
      {live && <ConnectionLine state={connection} />}
      {live && <ActivityUnavailableBanner state={connection} />}
      {live && !runOutcome(run.status) && <NowWorking activity={activity} />}
      {reply || <RunOutcomeView run={run} outputSchema={outputSchema} />}
      <RunArtifacts run={run} requirements={artifactRequirements} />
      <CheckpointLine run={run} checkpointEnabled={checkpointEnabled} />
      <RunDetailsDrawer run={run} number={number} rawEvents={rawEvents} open={detailsOpen} onClose={() => setDetailsOpen(false)} />
      {panel &&
        createPortal(
          gone ? (
            <p className="text-meta text-fg-muted">The steps are no longer kept for this run: they went with the sandbox. The run itself is unaffected.</p>
          ) : (
            <RunSteps run={run} items={activity.items} overview />
          ),
          panel,
        )}
    </article>
  )
}
