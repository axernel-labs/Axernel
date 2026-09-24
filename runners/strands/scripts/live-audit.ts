import { createWriteStream } from 'node:fs'
import type { Readable } from 'node:stream'
import { pipeline } from 'node:stream/promises'

import { parseAuditRecord } from '../src/protocol/audit.js'

export type LiveAuditSummary = {
  readonly recordCount: number
  readonly toolCallCount: number
  readonly toolNames: readonly string[]
}

type ToolCall = {
  readonly toolName: string
  input: boolean
  output: boolean
}

export async function saveLiveAudit(source: Readable, destination: string): Promise<void> {
  await pipeline(source, createWriteStream(destination, { flags: 'wx', mode: 0o600 }))
}

function containsKnownSecret(value: string, secretValues: readonly string[]): boolean {
  return secretValues.some(
    (secret) =>
      secret.length > 0 && (value.includes(secret) || value.includes(JSON.stringify(secret).slice(1, -1))),
  )
}

export function validateLiveAudit(
  input: string,
  expectedRunId: string,
  secretValues: readonly string[],
): LiveAuditSummary {
  const lines = input.replace(/\n$/u, '').split('\n')
  if (lines.length === 1 && lines[0] === '') throw new Error('Audit stream is empty')

  const calls = new Map<string, ToolCall>()
  const toolNames = new Set<string>()
  for (const [index, line] of lines.entries()) {
    let decoded: unknown
    try {
      decoded = JSON.parse(line) as unknown
    } catch {
      throw new Error(`Audit record ${index + 1} is invalid JSON`)
    }
    const parsed = parseAuditRecord(decoded)
    if (!parsed.success) throw new Error(`Audit record ${index + 1} is invalid`)
    const record = parsed.data
    if (record.runId !== expectedRunId) throw new Error(`Audit record ${index + 1} has the wrong run ID`)
    if (record.sequence !== index + 1) throw new Error(`Audit record ${index + 1} has the wrong sequence`)
    if (
      [record.runId, record.toolCallId, record.toolName, record.payload.text].some((value) =>
        containsKnownSecret(value, secretValues),
      )
    )
      throw new Error(`Audit record ${index + 1} contains a known secret`)

    const call = calls.get(record.toolCallId) ?? {
      toolName: record.toolName,
      input: false,
      output: false,
    }
    if (call.toolName !== record.toolName)
      throw new Error(`Audit record ${index + 1} has a mismatched tool name`)
    if (record.type === 'tool.input') {
      if (call.input) throw new Error(`Audit record ${index + 1} has a duplicate input`)
      call.input = true
    } else {
      if (!call.input) throw new Error(`Audit record ${index + 1} has no matching input`)
      if (call.output) throw new Error(`Audit record ${index + 1} has a duplicate output`)
      call.output = true
    }
    calls.set(record.toolCallId, call)
    toolNames.add(record.toolName)
  }

  for (const call of calls.values()) {
    if (!call.output) throw new Error(`Audit call for ${call.toolName} is missing output`)
  }
  return { recordCount: lines.length, toolCallCount: calls.size, toolNames: [...toolNames] }
}
