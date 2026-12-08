import { useRef } from 'react'
import { submissionFor, type PendingSubmission } from '@/calc/pending-submission'

/**
 * Sends a request with an idempotency key that survives a retry of the same
 * request and is replaced once the request changes or has gone through.
 * Callers never see the key.
 */
export function useIdempotentSend<T, R>(send: (request: T, idempotencyKey: string) => Promise<R>) {
  const pending = useRef<PendingSubmission | null>(null)
  return async (request: T): Promise<R> => {
    pending.current = submissionFor(pending.current, JSON.stringify(request), () => crypto.randomUUID())
    const result = await send(request, pending.current.key)
    pending.current = null
    return result
  }
}
