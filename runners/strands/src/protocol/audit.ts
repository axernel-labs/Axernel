import { z } from 'zod'

import {
  boundedText,
  identifierSchema,
  MAX_DETAIL_BYTES,
  MAX_EVENT_BYTES,
  positiveCountSchema,
} from './values.js'

export const AUDIT_VERSION = 1

const auditPayloadSchema = z
  .strictObject({
    text: boundedText(MAX_DETAIL_BYTES),
    truncated: z.boolean(),
  })
  .readonly()

const envelope = {
  auditVersion: z.literal(AUDIT_VERSION),
  runId: identifierSchema,
  sequence: positiveCountSchema,
  timestamp: z.iso.datetime(),
}

const toolInputSchema = z.strictObject({
  ...envelope,
  type: z.literal('tool.input'),
  toolCallId: identifierSchema,
  toolName: identifierSchema,
  payload: auditPayloadSchema,
})

const toolOutputSchema = z.strictObject({
  ...envelope,
  type: z.literal('tool.output'),
  toolCallId: identifierSchema,
  toolName: identifierSchema,
  status: z.enum(['succeeded', 'failed']),
  payload: auditPayloadSchema,
})

export const auditRecordSchema = z
  .discriminatedUnion('type', [toolInputSchema, toolOutputSchema])
  .refine((record) => Buffer.byteLength(JSON.stringify(record), 'utf8') <= MAX_EVENT_BYTES, {
    message: `Audit record exceeds ${MAX_EVENT_BYTES} serialized UTF-8 bytes`,
  })
  .readonly()

export type AuditRecord = z.output<typeof auditRecordSchema>

export function parseAuditRecord(value: unknown) {
  return auditRecordSchema.safeParse(value)
}
