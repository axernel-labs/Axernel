import { describe, expect, it } from 'vitest'
import { blankSessionSettings, sessionRequest, sessionSettingsSummary, type SessionDraft } from './session-draft'

const draft = (overrides: Partial<SessionDraft>): SessionDraft => ({
  ...blankSessionSettings(),
  agentVersionId: 'v1',
  ...overrides,
})

describe('sessionRequest', () => {
  it('leaves every blank option out so the platform defaults apply', () => {
    expect(sessionRequest(draft({}))).toEqual({ ok: true, request: { agentVersionId: 'v1', checkpointEnabled: true } })
  })

  it('sends a name, a provider by id, an idle timeout and the files when given', () => {
    const files = [{ fileId: 'f1', description: 'The figures' }]
    expect(sessionRequest(draft({ name: ' Q3 review ', computeProviderId: 'p1', idleTimeout: '0', attachments: files }))).toEqual({
      ok: true,
      request: { agentVersionId: 'v1', checkpointEnabled: true, name: 'Q3 review', computeProviderId: 'p1', computeIdleTimeoutMinutes: 0, attachments: files },
    })
  })

  it.each([
    ['an idle timeout that is not whole minutes', { idleTimeout: '1.5' }, 'idleTimeout'],
    ['a label with no name', { metadata: [{ key: '', value: 'acme' }] }, 'metadata'],
    ['a secret whose name is no variable', { secrets: [{ key: 'my-token', value: 'x' }] }, 'secrets'],
  ])('refuses %s', (_, overrides, field) => {
    const check = sessionRequest(draft(overrides))
    expect(check.ok ? [] : Object.keys(check.errors)).toEqual([field])
  })
})

it('sends labels and secrets, and skips rows left blank', () => {
  const check = sessionRequest(draft({ metadata: [{ key: 'customer', value: 'acme' }, { key: '', value: '' }], secrets: [{ key: 'TOKEN', value: 'x' }] }))
  expect(check).toMatchObject({ ok: true, request: { metadata: { customer: 'acme' }, secrets: { TOKEN: 'x' } } })
})

it('says what a closed settings group holds', () => {
  expect(sessionSettingsSummary(blankSessionSettings())).toBe('Defaults')
  expect(sessionSettingsSummary({ ...blankSessionSettings(), name: 'Q3', secrets: [{ key: 'TOKEN', value: 'x' }] })).toBe('Sets a name and 1 secret')
})
