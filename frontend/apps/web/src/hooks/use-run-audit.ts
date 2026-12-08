import { useEffect, useState } from 'react'
import { streamRunAudit, type AuditRecord } from '@/api/runs'

export type AuditStatus = 'loading' | 'streaming' | 'ended' | 'unavailable'

/**
 * The run's audit records (redacted tool inputs and outputs), read only while
 * `enabled`: the details drawer opens it, and closing the drawer closes the
 * stream. A run still working keeps sending records until it ends. One
 * attempt: a refusal (the sandbox is gone, or not streaming yet) is said, not
 * retried.
 */
export function useRunAudit(sessionId: string, runId: string, enabled: boolean) {
  const [records, setRecords] = useState<AuditRecord[]>([])
  const [status, setStatus] = useState<AuditStatus>('loading')
  const [message, setMessage] = useState<string | null>(null)

  useEffect(() => {
    if (!enabled) return
    const controller = new AbortController()
    const seen = new Set<string>()
    setRecords([])
    setStatus('loading')
    setMessage(null)
    streamRunAudit(sessionId, runId, {
      signal: controller.signal,
      onRecord: (record, frameId) => {
        const key = frameId ?? `${record.runAttempt}:${record.sequence}`
        if (seen.has(key)) return
        seen.add(key)
        setStatus('streaming')
        setRecords((before) => [...before, record])
      },
    }).then(
      (stop) => {
        if (controller.signal.aborted) return
        if (stop === 'ended') return setStatus('ended')
        setStatus('unavailable')
        setMessage('The connection closed before the stream finished. Open the tab again to read it again.')
      },
      (error: Error) => {
        if (controller.signal.aborted) return
        setStatus('unavailable')
        setMessage(error.message)
      },
    )
    return () => controller.abort()
  }, [sessionId, runId, enabled])

  return { records, status, message }
}
