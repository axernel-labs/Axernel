import { useState } from 'react'
import type { AgentArtifactRequirement } from '@/api/agents'
import type { Run, RunEvent, RunQuestion } from '@/api/runs'
import { deriveAnswerPlan } from '@/calc/answer-shape'
import { clockTime } from '@/calc/clock-time'
import type { ConnectionState } from '@/calc/connection-state'
import { formatDuration } from '@/calc/format-duration'
import type { ActivityState } from '@/calc/run-activity'
import { runOutcome } from '@/calc/run-outcome'
import { isTerminalPhase, runRailMark, secondsBetween } from '@/calc/run-phase'
import { RailNode, TimelineNode } from '@/components/branded'
import { Button } from '@/components/ui/button'
import { AnswerCard } from './answer-card'
import { CancelRunAction } from './cancel-run-action'
import { CheckpointLine } from './checkpoint-line'
import { NeedsInputCard } from './needs-input-card'
import { RunActivityView } from './run-activity-view'
import { RunArtifacts } from './run-artifacts'
import { RunDetailsDrawer } from './run-details-drawer'
import { RunFailureCard } from './run-failure-card'
import { RunInputView } from './run-input-view'
import { UsageLine } from './usage-line'

function runTitle(run: Run): string {
  const input = run.spec.input
  if ('reply' in input) return `Answered ${input.reply.answers.length} question${input.reply.answers.length === 1 ? '' : 's'}`
  const plan = deriveAnswerPlan(input.data)
  if (plan.kind === 'json') return 'Structured input'
  const text = plan.kind === 'rows' ? plan.rows[0].value : plan.text
  return text.split('\n', 1)[0] || 'Empty input'
}

function runDetail(run: Run, cancelRequested: boolean): string | undefined {
  if (!isTerminalPhase(run.status.phase)) return cancelRequested || run.cancellationRequestedAt ? 'Cancelling' : undefined
  const seconds = secondsBetween(run.createdAt, run.status.completedAt ?? run.updatedAt)
  return seconds === null ? undefined : `Took ${formatDuration(seconds)}`
}

export type RunEntryProps = {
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
  /** Asks the platform to cancel; a message when it refused. */
  onCancel: () => Promise<string | null>
  defaultOpen?: boolean
  isLast?: boolean
}

/**
 * One run on the session timeline. The row is two lines: which run, what it
 * was given and when; then its phase and how long it took. Open, it shows the
 * input, the outcome (output, questions, failure or cancellation), artifacts,
 * the checkpoint and the live activity, each its own element: the run's
 * phase, the stream's connection and the checkpoint are never merged. A run
 * in flight stays open; it is the thing being watched.
 */
export function RunEntry({
  run,
  number,
  activity,
  connection,
  rawEvents,
  outputSchema,
  artifactRequirements,
  checkpointEnabled,
  repliedQuestions,
  onCancel,
  defaultOpen = true,
  isLast = true,
}: RunEntryProps) {
  const settled = isTerminalPhase(run.status.phase)
  const [opened, setOpened] = useState(defaultOpen)
  const [detailsOpen, setDetailsOpen] = useState(false)
  const [cancelRequested, setCancelRequested] = useState(false)
  const open = opened || !settled
  const mark = runRailMark(run.status.phase)
  const outcome = runOutcome(run.status)

  async function cancel(): Promise<string | null> {
    const refused = await onCancel()
    if (!refused) setCancelRequested(true)
    return refused
  }

  return (
    <RailNode id={`run-${run.id}`} tone={mark.tone} shape={mark.shape} isLast={isLast}>
      <TimelineNode
        identity={`Run ${number}`}
        title={runTitle(run)}
        time={clockTime(run.createdAt)}
        state={{ word: run.status.phase, tone: mark.tone }}
        detail={runDetail(run, cancelRequested)}
        open={open}
        onToggle={() => settled && setOpened(!open)}
      >
        <div className="flex flex-col gap-4 pt-2">
          <RunInputView input={run.spec.input} questions={repliedQuestions} />
          {outcome?.kind === 'result' && <AnswerCard value={outcome.value} outputSchema={outputSchema} />}
          {outcome?.kind === 'needsInput' && <NeedsInputCard questions={outcome.questions} />}
          {(outcome?.kind === 'failed' || outcome?.kind === 'cancelled' || outcome?.kind === 'unableToComplete') && <RunFailureCard outcome={outcome} />}
          <RunArtifacts run={run} requirements={artifactRequirements} />
          <CheckpointLine run={run} checkpointEnabled={checkpointEnabled} />
          <RunActivityView
            run={run}
            activity={activity}
            connection={connection}
            action={!settled && <CancelRunAction requested={cancelRequested || Boolean(run.cancellationRequestedAt)} onCancel={cancel} />}
          />
          <div className="flex items-center gap-4">
            <UsageLine usage={run.usage} />
            <Button variant="ghost" size="sm" className="ml-auto" onClick={() => setDetailsOpen(true)}>
              Details
            </Button>
          </div>
        </div>
      </TimelineNode>
      <RunDetailsDrawer run={run} number={number} rawEvents={rawEvents} open={detailsOpen} onClose={() => setDetailsOpen(false)} />
    </RailNode>
  )
}
