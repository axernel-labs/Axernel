import { missingSentence } from './list-in-words'

export type HeaderRow = { key: string; value: string }

export const HALF_A_HEADER = 'Every header needs both a name and a value'
export const DUPLICATE_HEADER_NAME = 'Each header name can appear only once'

/** One row per header the connection requires, names filled in. */
export function headerRows(requiredHeaders: string[] = []): HeaderRow[] {
  return requiredHeaders.length ? requiredHeaders.map((key) => ({ key, value: '' })) : [{ key: '', value: '' }]
}

export const blankHeaderRow = (): HeaderRow => ({ key: '', value: '' })

const filled = (rows: HeaderRow[]) => rows.filter(({ key, value }) => key.trim() || value)

/** What stops these headers being sent. Header names compare without case. */
export function headerRowsProblem(rows: HeaderRow[], requiredHeaders: string[] = []): string | null {
  const used = filled(rows)
  if (used.some(({ key, value }) => !key.trim() || !value)) return HALF_A_HEADER
  const names = used.map(({ key }) => key.trim().toLowerCase())
  if (new Set(names).size !== names.length) return DUPLICATE_HEADER_NAME
  const missing = requiredHeaders.filter((name) => !names.includes(name.toLowerCase()))
  return missingSentence('Enter a value for', missing) ?? (used.length ? null : 'Add at least one header')
}

export function toHeaders(rows: HeaderRow[]): Record<string, string> {
  return Object.fromEntries(filled(rows).map(({ key, value }) => [key.trim(), value]))
}
