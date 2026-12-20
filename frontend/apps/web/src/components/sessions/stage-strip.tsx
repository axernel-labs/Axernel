import type { Run } from '@/api/runs'
import { formatDuration } from '@/calc/format-duration'
import { runStages, STAGE_LABEL, type StageKind } from '@/calc/run-stages'
import { cn } from '@/lib/utils'

const FACE: Record<StageKind, string> = {
  setup: 'bg-fg-ghost',
  work: 'bg-info',
  save: 'bg-success',
  failed: 'bg-danger',
}

/** Where a run's time went, as one bar split by stage. */
export function StageStrip({ run, className }: { run: Run; className?: string }) {
  const stages = runStages(run, new Date().toISOString())
  const said = stages.map(({ kind, seconds }) => `${STAGE_LABEL[kind]} ${formatDuration(seconds)}`).join(', ')
  return (
    <span role="img" aria-label={said} title={said} className={cn('flex h-2 w-full gap-0.5', className)}>
      {stages.map(({ kind, seconds }) => (
        <span key={kind} className={cn('min-w-1 rounded-[2px]', FACE[kind])} style={{ flex: `${Math.max(seconds, 0.1)} 1 0` }} />
      ))}
    </span>
  )
}

export function StageLegend() {
  return (
    <ul className="mt-6 flex flex-wrap gap-5 text-meta text-fg-muted">
      {(Object.keys(FACE) as StageKind[]).map((kind) => (
        <li key={kind} className="flex items-center gap-2">
          <span aria-hidden className={cn('h-2 w-3.5 rounded-[2px]', FACE[kind])} />
          {STAGE_LABEL[kind]}
        </li>
      ))}
    </ul>
  )
}
