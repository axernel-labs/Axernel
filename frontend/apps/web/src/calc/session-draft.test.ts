import { describe, expect, it } from 'vitest'
import { DEFAULT_PROVIDER, sessionRequest, type SessionDraft } from './session-draft'

const draft = (overrides: Partial<SessionDraft>): SessionDraft => ({
  name: '',
  agentVersionId: 'v1',
  computeProviderId: DEFAULT_PROVIDER,
  idleTimeout: '',
  checkpointEnabled: true,
  attachments: [],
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
    ['a blank provider id', { computeProviderId: ' ' }, 'computeProviderId'],
  ])('refuses %s', (_, overrides, field) => {
    const check = sessionRequest(draft(overrides))
    expect(check.ok ? [] : Object.keys(check.errors)).toEqual([field])
  })
})
