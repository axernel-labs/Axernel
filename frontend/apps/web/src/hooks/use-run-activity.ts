import { useEffect, useRef, useState } from 'react'
import { APIErrorCode, RunEventType, RunUsageState } from '@/api/contract'
import { getRun, streamRunEvents, type Run, type RunEvent } from '@/api/runs'
import { backoffDelayMs, CONNECTED, onStreamDropped, onStreamOpened, STREAM_ERRORED, WAITING, type ConnectionState } from '@/calc/connection-state'
import { applyRunEvent, initialActivity, type ActivityState } from '@/calc/run-activity'
import { isTerminalPhase } from '@/calc/run-phase'

const POLL_INTERVAL_MS = 2500
/** How long to wait before asking again for a stream the sandbox has not
 *  opened yet, or reopening one the platform closed while the run went on. */
const STREAM_RETRY_MS = 1500
/** The platform records a milestone on its next look at the sandbox, about once
 *  a second, so a read sent as the event arrives can still find the old phase. */
const MILESTONE_POLL_DELAY_MS = 1200

const MILESTONES: string[] = [RunEventType.session_ready, RunEventType.execution_started, RunEventType.execution_finished]

function isPlatformCode(error: unknown, code: APIErrorCode): boolean {
  return (error as { code?: string }).code === code
}

/**
 * Wires the three states of one run together: the polled run (execution),
 * the folded live activity (`calc/run-activity`) and the stream's connection
 * (`calc/connection-state`). The logic lives in those pure modules; this hook
 * owns only the timers, the reads and the seam between them.
 *
 * A run still working when this mounts is live: poll it and hold the stream
 * open through the reconnect ladder until it settles. A run that had already
 * settled is read until its usage is recorded, and its stored events are
 * replayed once; when those are gone (the sandbox was released) its connection
 * is unavailable, a fact about watching, never about the run. `fallback` is the run as the list read it,
 * shown until the first read of its own lands.
 */
export function useRunActivity(sessionId: string, fallback: Run) {
  const [live] = useState(() => !isTerminalPhase(fallback.status.phase))
  const [run, setRun] = useState<Run>(fallback)
  const [activity, setActivity] = useState<ActivityState>(initialActivity)
  const [connection, setConnection] = useState<ConnectionState>(live ? WAITING : CONNECTED)
  const [rawEvents, setRawEvents] = useState<RunEvent[]>([])

  const activityRef = useRef(activity)
  const runId = fallback.id

  useEffect(() => {
    let cancelled = false
    const controller = new AbortController()
    let pollTimer: ReturnType<typeof setInterval> | undefined
    let retryTimer: ReturnType<typeof setTimeout> | undefined
    let milestoneTimer: ReturnType<typeof setTimeout> | undefined
    // Tracked here rather than read back through `setConnection`'s updater:
    // StrictMode calls an updater twice, which would schedule a retry twice.
    let connection: ConnectionState = live ? WAITING : CONNECTED
    let settled = !live
    let finished = false
    // The interval and the milestone reads overlap; only the newest one sent
    // may land, or an older running read would undo a settled one.
    let pollsSent = 0
    let newestLanded = 0

    function updateConnection(next: ConnectionState) {
      connection = next
      setConnection(next)
    }

    function stopPolling() {
      if (pollTimer) clearInterval(pollTimer)
      pollTimer = undefined
    }

    function poll() {
      const sent = ++pollsSent
      getRun(sessionId, runId)
        .then((next) => {
          if (cancelled || sent < newestLanded) return
          newestLanded = sent
          setRun(next)
          settled = isTerminalPhase(next.status.phase)
          // A settled run is still read until the gateway has recorded its usage.
          if (settled && next.usage?.state !== RunUsageState.RUN_USAGE_STATE_PENDING) stopPolling()
        })
        // A failed read waits for the next tick; the run keeps its last known phase.
        .catch(() => {})
    }

    function apply(event: RunEvent, frameId?: string) {
      if (cancelled) return
      if (connection.phase !== 'connected') updateConnection(CONNECTED)
      const next = applyRunEvent(activityRef.current, event, frameId)
      if (next === activityRef.current) return
      activityRef.current = next
      setActivity(next)
      setRawEvents((before) => [...before, event])
      if (event.type === RunEventType.execution_finished) finished = true
      // A milestone moves the run's phase: read it now, and again once the platform has had time to record it.
      if (live && MILESTONES.includes(event.type)) {
        poll()
        clearTimeout(milestoneTimer)
        milestoneTimer = setTimeout(poll, MILESTONE_POLL_DELAY_MS)
      }
    }

    function retry(delay: number) {
      retryTimer = setTimeout(connect, delay)
    }

    function opened() {
      if (cancelled) return
      const next = onStreamOpened(connection)
      if (next !== connection) updateConnection(next)
    }

    // A run that settled before its stream ever opened has nothing left to watch.
    function giveUpIfNeverConnected() {
      if (connection.phase !== 'connected') updateConnection(STREAM_ERRORED)
    }

    function connect() {
      streamRunEvents(sessionId, runId, { lastEventId: activityRef.current.cursor ?? undefined, signal: controller.signal, onRecord: apply, onOpen: opened }).then(
        () => {
          if (cancelled || finished || !live) return
          if (settled) return giveUpIfNeverConnected()
          retry(STREAM_RETRY_MS)
        },
        (error: unknown) => {
          if (cancelled) return
          if (!live || isPlatformCode(error, APIErrorCode.stream_source_lost)) return updateConnection(STREAM_ERRORED)
          if (settled) return giveUpIfNeverConnected()
          if (isPlatformCode(error, APIErrorCode.stream_not_ready) && connection.phase === 'waiting') return retry(STREAM_RETRY_MS)
          const next = onStreamDropped(connection)
          updateConnection(next)
          if (next.phase === 'reconnecting') retry(backoffDelayMs(next.attempt - 1))
        },
      )
    }

    poll()
    pollTimer = setInterval(poll, POLL_INTERVAL_MS)
    connect()

    return () => {
      cancelled = true
      controller.abort()
      stopPolling()
      if (retryTimer) clearTimeout(retryTimer)
      clearTimeout(milestoneTimer)
    }
  }, [sessionId, runId, live])

  return { run, activity, connection, rawEvents }
}
