import type { Writable } from 'node:stream'

import { AUDIT_VERSION, auditRecordSchema, type AuditRecord } from './protocol/audit.js'

type AuditEnvelopeField = 'auditVersion' | 'runId' | 'sequence' | 'timestamp'
type WithoutAuditEnvelope<T> = T extends AuditRecord ? Omit<T, AuditEnvelopeField> : never
export type AuditRecordInput = WithoutAuditEnvelope<AuditRecord>

type AuditWriterOptions = {
  readonly output: Writable
  readonly runId: string
  readonly now: () => Date
}

type WriterState = 'open' | 'writing' | 'sealed' | 'failed'

export class AuditOutputError extends Error {
  readonly code = 'OUTPUT_FAILED' as const

  constructor(cause: Error) {
    super(cause.message, { cause })
    this.name = 'AuditOutputError'
  }
}

function asError(value: unknown): Error {
  return value instanceof Error ? value : new Error(String(value))
}

function auditRecordLine(value: unknown): string {
  const parsed = auditRecordSchema.safeParse(value)
  if (!parsed.success) {
    const issue = parsed.error.issues[0]
    const location = issue?.path.length === 0 ? 'record' : issue?.path.map(String).join('.')
    const detail = issue === undefined ? '' : ` at ${location}: ${issue.message}`
    throw new AuditOutputError(new Error(`Audit record is invalid${detail}`))
  }
  return `${JSON.stringify(parsed.data)}\n`
}

export function createAuditWriter({ output, runId, now }: AuditWriterOptions) {
  let state: WriterState = 'open'
  let sequence = 1
  let failure: AuditOutputError | undefined
  let rejectPendingWrite: ((error: AuditOutputError) => void) | undefined

  const handleOutputError = (error: Error) => {
    failure ??= new AuditOutputError(error)
    state = 'failed'
    rejectPendingWrite?.(failure)
  }
  output.on('error', handleOutputError)

  function assertOpen(): void {
    if (failure !== undefined) throw failure
    if (state === 'sealed') throw new AuditOutputError(new Error('Audit stream is already sealed'))
    if (state === 'writing') throw new AuditOutputError(new Error('An audit write is already pending'))
  }

  function envelope() {
    return {
      auditVersion: AUDIT_VERSION,
      runId,
      sequence,
      timestamp: now().toISOString(),
    }
  }

  async function writeLine(line: string): Promise<void> {
    await new Promise<void>((resolve, reject) => {
      let settled = false
      const rejectThisWrite = (error: AuditOutputError) => settle(error)

      function settle(error?: Error | null): void {
        if (settled) return
        settled = true
        if (rejectPendingWrite === rejectThisWrite) rejectPendingWrite = undefined
        if (error === undefined || error === null) resolve()
        else reject(error instanceof AuditOutputError ? error : new AuditOutputError(error))
      }

      rejectPendingWrite = rejectThisWrite
      try {
        output.write(line, 'utf8', settle)
      } catch (error) {
        settle(asError(error))
      }
    })
  }

  async function emit(record: AuditRecordInput): Promise<void> {
    assertOpen()
    const line = auditRecordLine({ ...record, ...envelope() })
    state = 'writing'
    try {
      await writeLine(line)
    } catch (error) {
      failure ??= error instanceof AuditOutputError ? error : new AuditOutputError(asError(error))
      state = 'failed'
      throw failure
    }
    sequence += 1
    state = 'open'
  }

  function seal(): void {
    assertOpen()
    state = 'sealed'
    output.off('error', handleOutputError)
  }

  return { emit, seal }
}
