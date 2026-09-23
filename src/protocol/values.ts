import { z } from 'zod'

export const PROTOCOL_VERSION = 2
export const MAX_REQUEST_BYTES = 2 * 1024 * 1024
export const MAX_EVENT_BYTES = 1024 * 1024
export const MAX_DETAIL_BYTES = 64 * 1024
export const MAX_ERROR_BYTES = 4 * 1024

export const jsonValueSchema = z.json()
export type JsonValue = z.output<typeof jsonValueSchema>

export function boundedText(maxBytes: number) {
  return z.string().refine((value) => Buffer.byteLength(value, 'utf8') <= maxBytes, {
    message: `Text exceeds ${maxBytes} UTF-8 bytes`,
  })
}

export const nonBlankText = boundedText(MAX_ERROR_BYTES).refine((value) => value.trim().length > 0, {
  message: 'Must not be blank',
})
export const identifierSchema = nonBlankText
export const sessionIdSchema = z
  .string()
  .min(1)
  .max(128)
  .regex(/^[a-z0-9_-]+$/u)
export const countSchema = z.number().int().nonnegative().max(Number.MAX_SAFE_INTEGER)
export const positiveCountSchema = countSchema.min(1)
export const reasonSchema = nonBlankText
