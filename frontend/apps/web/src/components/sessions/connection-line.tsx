import type { ConnectionState } from '@/calc/connection-state'
import { AlertBanner } from '@/components/branded'

function QuietSpinnerLine({ children }: { children: string }) {
  return (
    <p className="flex items-center gap-1.5 text-meta text-fg-muted">
      <span aria-hidden="true" className="h-2 w-2 flex-none rounded-full border-[1.5px] border-fg-muted border-t-transparent motion-safe:animate-spin" />
      {children}
    </p>
  )
}

/** The stream's connection, a single quiet line under the rail: never a pill,
 *  never inside the rail, never a run phase. Connected draws nothing. */
export function ConnectionLine({ state }: { state: ConnectionState }) {
  if (state.phase === 'waiting') return <QuietSpinnerLine>Waiting for live activity</QuietSpinnerLine>
  if (state.phase === 'reconnecting') return <QuietSpinnerLine>Reconnecting</QuietSpinnerLine>
  return null
}

/** Watching failed for good: a banner above the feed, inside the run block,
 *  because it is about this run's activity, not the page. */
export function ActivityUnavailableBanner({ state }: { state: ConnectionState }) {
  if (state.phase !== 'unavailable') return null
  return (
    <AlertBanner tone="info" title="Live activity unavailable">
      Watching stopped. The run itself is unaffected, and this page keeps reading it.
    </AlertBanner>
  )
}
