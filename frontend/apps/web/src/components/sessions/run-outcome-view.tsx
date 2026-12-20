import type { Run } from '@/api/runs'
import { runOutcome } from '@/calc/run-outcome'
import { AnswerCard } from './answer-card'
import { NeedsInputCard } from './needs-input-card'
import { RunFailureCard } from './run-failure-card'

/** How the run ended: its answer, its questions, or why there is neither.
 *  Nothing until it has. */
export function RunOutcomeView({ run, outputSchema }: { run: Run; outputSchema: unknown }) {
  const outcome = runOutcome(run.status)
  if (!outcome) return null
  if (outcome.kind === 'result') return <AnswerCard value={outcome.value} outputSchema={outputSchema} />
  if (outcome.kind === 'needsInput') return <NeedsInputCard questions={outcome.questions} />
  return <RunFailureCard outcome={outcome} />
}
