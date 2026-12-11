import type { RunOutcome } from '@/calc/run-outcome'
import { StageBadge } from '@/components/branded'

type Stopped = Extract<RunOutcome, { kind: 'failed' | 'cancelled' | 'unableToComplete' }>

/**
 * Stands where the output would be when the run did not produce one: a
 * failure with the phase it stopped in, its code and message; a cancellation;
 * or the agent's own reason for not completing.
 */
export function RunFailureCard({ outcome }: { outcome: Stopped }) {
  if (outcome.kind === 'cancelled') {
    return (
      <div className="w-fit max-w-full rounded-md border border-border-subtle bg-[var(--well)] px-4 py-3">
        <p className="text-body font-medium text-foreground">Cancelled</p>
        <p className="mt-1 text-meta text-fg-muted">The run was stopped before it finished. Nothing it had not published is kept.</p>
      </div>
    )
  }

  if (outcome.kind === 'unableToComplete') {
    return (
      <div className="w-fit max-w-full rounded-md border border-warn-border bg-warn-bg px-4 py-3">
        <p className="text-body font-medium text-warn">The agent could not complete the request</p>
        <p className="mt-1 whitespace-pre-wrap text-body text-foreground">{outcome.reason}</p>
      </div>
    )
  }

  return (
    <div className="w-fit min-w-[280px] max-w-full rounded-md border border-danger-border bg-danger-bg p-4">
      <div className="flex flex-wrap items-baseline gap-2.5">
        <StageBadge stage={{ label: outcome.during, tone: 'danger' }} />
        <span className="text-body font-semibold text-danger">Failed</span>
        {outcome.code && <span className="font-mono text-label text-fg-muted">{outcome.code}</span>}
      </div>
      <div className="mt-2.5 rounded-md border border-dashed border-danger-border bg-danger/5 px-3 py-2 font-mono text-meta text-danger">
        {outcome.message ?? 'The platform gave no reason.'}
      </div>
    </div>
  )
}
