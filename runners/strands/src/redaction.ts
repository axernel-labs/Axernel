import type { JsonValue } from './protocol/values.js'

export type SecretRedactor = {
  readonly text: (value: string) => string
  readonly json: (value: JsonValue) => JsonValue
}

export function createSecretRedactor(secretValues: readonly string[]): SecretRedactor {
  const secrets = [...new Set(secretValues.filter((value) => value.length > 0))].sort(
    (left, right) => right.length - left.length,
  )

  const text = (value: string): string =>
    secrets.reduce((result, secret) => result.split(secret).join('[REDACTED]'), value)

  const json = (value: JsonValue): JsonValue => {
    if (typeof value === 'string') return text(value)
    if (Array.isArray(value)) return value.map(json)
    if (value !== null && typeof value === 'object')
      return Object.fromEntries(Object.entries(value).map(([key, item]) => [text(key), json(item)]))
    return value
  }

  return { text, json }
}
