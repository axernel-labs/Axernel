import { PlatformRequestError, platformResponse } from '../client'
import type { components } from '../contract'
import { createSseFrameParser } from './parse'

type APIError = components['schemas']['APIError']

/** The frame types the platform's run streams send besides the records. */
const END_EVENT = 'stream.end'
const ERROR_EVENT = 'stream.error'

/** How a stream stopped: the platform said `stream.end`, or the connection closed without it. */
export type StreamStop = 'ended' | 'closed'

export type StreamOptions<T> = {
  /** Resume cursor: the id of the last applied frame, sent as `Last-Event-ID`. */
  lastEventId?: string
  signal: AbortSignal
  /** Called once per record, with the frame id to resume from. */
  onRecord: (record: T, frameId?: string) => void
  /** Called once the platform accepted the stream, before any record. */
  onOpen?: () => void
}

/**
 * One connection to a run stream (events or audit). Read with `fetch`, not
 * `EventSource`, so `Last-Event-ID` can be sent and a refusal read, and so a
 * 401 refreshes the login session like any other request.
 *
 * Resolves `'ended'` on `stream.end`, and `'closed'` when the connection
 * closes without it or the caller aborts. Rejects with `PlatformRequestError` on a refusal (410
 * `stream_source_lost`, 503 `stream_unavailable`) or a `stream.error` frame.
 * It never retries: reconnect policy stays with the caller
 * (`calc/connection-state.ts`).
 */
export async function streamEvents<T>(path: string, { lastEventId, signal, onRecord, onOpen }: StreamOptions<T>): Promise<StreamStop> {
  let response: Response
  try {
    response = await platformResponse(path, {
      signal,
      headers: { Accept: 'text/event-stream', ...(lastEventId ? { 'Last-Event-ID': lastEventId } : {}) },
    })
  } catch (error) {
    if (signal.aborted) return 'closed'
    throw error
  }
  if (!response.body) throw new PlatformRequestError('The platform sent no stream body')
  onOpen?.()

  const reader = response.body.getReader()
  // `stream: true` keeps a multi-byte character split across two chunks whole.
  const decoder = new TextDecoder()
  const parser = createSseFrameParser()
  try {
    for (;;) {
      const { done, value } = await reader.read()
      if (done) return 'closed'
      for (const frame of parser.push(decoder.decode(value, { stream: true }))) {
        // Closes the connection rather than leave it to the server; not
        // awaited, since the source may never confirm.
        if (frame.event === END_EVENT) {
          void reader.cancel().catch(() => {})
          return 'ended'
        }
        if (frame.event === ERROR_EVENT) {
          void reader.cancel().catch(() => {})
          const error = JSON.parse(frame.data) as APIError
          throw new PlatformRequestError(error.message, undefined, error.code)
        }
        if (frame.data) onRecord(JSON.parse(frame.data) as T, frame.id)
      }
    }
  } catch (error) {
    if (signal.aborted) return 'closed'
    throw error
  } finally {
    reader.releaseLock()
  }
}
