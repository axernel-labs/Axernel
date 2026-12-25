import type { Run } from '@/api/runs'
import { formatBytes } from '@/calc/format-bytes'
import { isTerminalPhase } from '@/calc/run-phase'

function checkpointText(run: Run, checkpointEnabled: boolean): string | null {
  if (!checkpointEnabled) return 'Checkpoints are off for this session'
  if (run.status.checkpoint?.deletedAt) return 'Checkpoint deleted'
  if (run.status.checkpoint) {
    const { sizeBytes } = run.status.checkpoint
    return sizeBytes === undefined ? 'Checkpoint saved' : `Checkpoint saved, ${formatBytes(sizeBytes)}`
  }
  return isTerminalPhase(run.status.phase) ? 'No checkpoint saved' : null
}

/** The checkpoint, its own element: never joined to the run phase or the
 *  output in one sentence. A checkpoint that was never asked for is a state,
 *  not a failure, so nothing here is ever red. */
export function CheckpointLine({ run, checkpointEnabled }: { run: Run; checkpointEnabled: boolean }) {
  const text = checkpointText(run, checkpointEnabled)
  return text && <span className="text-meta text-fg-muted">{text}</span>
}
