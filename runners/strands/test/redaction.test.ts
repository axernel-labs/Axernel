import { describe, expect, it } from 'vitest'

import { createSecretRedactor } from '../src/redaction.js'

describe('secret redaction', () => {
  it('replaces known values literally, including regex syntax and Unicode', () => {
    const redact = createSecretRedactor(['a.*[b]', 'sécret'])

    expect(redact.text('values: a.*[b] and sécret')).toBe('values: [REDACTED] and [REDACTED]')
  })

  it('redacts overlapping values longest-first', () => {
    const redact = createSecretRedactor(['token', 'token-with-suffix'])

    expect(redact.text('token-with-suffix token')).toBe('[REDACTED] [REDACTED]')
  })

  it('redacts every nested JSON string without mutating the input', () => {
    const input = {
      header: 'Bearer secret-value',
      nested: ['safe', { credential: 'secret-value' }],
      count: 2,
      enabled: true,
      absent: null,
    }
    const snapshot = structuredClone(input)
    const redact = createSecretRedactor(['secret-value'])

    expect(redact.json(input)).toEqual({
      header: 'Bearer [REDACTED]',
      nested: ['safe', { credential: '[REDACTED]' }],
      count: 2,
      enabled: true,
      absent: null,
    })
    expect(input).toEqual(snapshot)
  })

  it('redacts known values in JSON property names', () => {
    const redact = createSecretRedactor(['secret-value'])

    expect(redact.json({ 'header-secret-value': { 'secret-value': 'safe' } })).toEqual({
      'header-[REDACTED]': { '[REDACTED]': 'safe' },
    })
  })

  it('deduplicates values and safely ignores an empty direct value', () => {
    const redact = createSecretRedactor(['secret', '', 'secret'])

    expect(redact.text('secret')).toBe('[REDACTED]')
  })
})
