import { useEffect, useState } from 'react'
import type { Run } from '@/api/runs'
import { formatCountdown, phaseStages, secondsLeft } from '@/calc/run-phase'
import { StageTracker } from '@/components/branded'

/** The four-mark rail of a run in flight, with the time left before its limit
 *  once the agent has started. */
export function StatusRail({ run }: { run: Run }) {
  const startedAt = run.status.executionStartedAt
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    if (!startedAt) return
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [startedAt])

  const left = secondsLeft(startedAt, run.spec.timeoutMinutes, now)
  return (
    <div className="flex items-center justify-between gap-4">
      <StageTracker stages={phaseStages(run.status.phase)} />
      {left !== null && (
        <span className="font-mono text-meta text-fg-muted" title="Time left before the run's time limit">
          {formatCountdown(left)}
        </span>
      )}
    </div>
  )
}
