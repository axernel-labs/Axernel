/**
 * The connection line under the status rail: waiting (the run's sandbox is
 * not streaming yet), connected (drawn as nothing), reconnecting (bounded
 * backoff), activity unavailable (the platform said so, or backoff ran out).
 * Never a run status; the run's own phase lives in `calc/run-phase.ts`.
 */
type ConnectionPhase = 'waiting' | 'connected' | 'reconnecting' | 'unavailable'
/** Only meaningful when `phase` is `unavailable`. */
type UnavailableReason = 'stream-error' | 'exhausted'
export type ConnectionState = { phase: ConnectionPhase; attempt: number; reason?: UnavailableReason }

export const WAITING: ConnectionState = { phase: 'waiting', attempt: 0 }
export const CONNECTED: ConnectionState = { phase: 'connected', attempt: 0 }

// Fixed exponential ladder, capped, no jitter.
// ponytail: good enough for one browser tab talking to one platform; add
// jitter if many tabs reconnecting to the same run at once becomes a real
// thundering-herd problem.
const BACKOFF_STEPS_MS = [1000, 2000, 4000, 8000, 15000]
const MAX_ATTEMPTS = 5

export function backoffDelayMs(attempt: number): number {
  return BACKOFF_STEPS_MS[Math.min(Math.max(attempt, 0), BACKOFF_STEPS_MS.length - 1)]
}

/** The stream closed or errored transport-side. Bounded retries; past the
 *  limit the connection gives up for good. */
export function onStreamDropped(state: ConnectionState): ConnectionState {
  const attempt = state.attempt + 1
  return attempt > MAX_ATTEMPTS ? { phase: 'unavailable', attempt, reason: 'exhausted' } : { phase: 'reconnecting', attempt }
}

/** A reconnect the platform accepted starts the ladder again, even before a
 *  record arrives: a quiet run must not exhaust its attempts across streams
 *  that each opened fine. */
export function onStreamOpened(state: ConnectionState): ConnectionState {
  return state.phase === 'reconnecting' ? CONNECTED : state
}

/** The platform said the run's stream is gone for good (`stream_source_lost`),
 *  or the run settled with no stream left to watch. No further retry,
 *  straight to the banner; the run keeps being read by polling regardless.
 *  A `stream.error` frame with any other code is a drop and climbs the ladder. */
export const STREAM_ERRORED: ConnectionState = { phase: 'unavailable', attempt: 0, reason: 'stream-error' }
