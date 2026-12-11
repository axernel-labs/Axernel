import { describe, expect, it } from 'vitest'
import { submissionFor } from './pending-submission'

const mint = () => 'new-key'

describe('submissionFor', () => {
  it('mints a key for a first send', () => {
    expect(submissionFor(null, '{"a":1}', mint)).toEqual({ key: 'new-key', body: '{"a":1}' })
  })

  it('keeps the key when the same body is sent again', () => {
    const pending = { key: 'first-key', body: '{"a":1}' }
    expect(submissionFor(pending, '{"a":1}', mint)).toBe(pending)
  })

  it('mints a new key once the body changed', () => {
    expect(submissionFor({ key: 'first-key', body: '{"a":1}' }, '{"a":2}', mint).key).toBe('new-key')
  })
})
