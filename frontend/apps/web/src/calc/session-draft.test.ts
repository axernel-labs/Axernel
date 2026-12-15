import { describe, expect, it } from 'vitest'
import { resolveMCPAuthorizations } from './mcp-authorizations'
import { submissionFor } from './pending-submission'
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

describe('resolveMCPAuthorizations', () => {
  const github = () => ({
    connectionId: 'g', connectionName: 'github',
    verifiedAuthorizations: [{ id: 'read', name: 'Read only' }, { id: 'write', name: 'Write' }],
  })
  const linear = () => ({
    connectionId: 'l', connectionName: 'linear',
    verifiedAuthorizations: [{ id: 'engineering', name: 'Engineering' }],
  })

  it('needs no credentials when no connection requires authentication', () => {
    const result = resolveMCPAuthorizations([], [], {})
    expect(result.problems).toEqual([])
    expect(result.request).toEqual({})
  })

  it('requires a selection for each connection without a default', () => {
    const result = resolveMCPAuthorizations([github(), linear()], [], { g: 'read' })
    expect(result.problems).toEqual(['Choose an authorization for linear.'])
    expect(result.fields[1].required).toBe(true)
  })

  it('shows a saved default once and sends only the explicit selection', () => {
    const defaults = [{ connectionId: 'g', authorizationId: 'read' }]
    const result = resolveMCPAuthorizations([linear(), github()], defaults, { l: 'engineering' })
    expect(result.fields[1]).toMatchObject({
      required: false,
      defaultAuthorization: { id: 'read', name: 'Read only' },
      authorizations: [{ id: 'write', name: 'Write' }],
    })
    expect(result.problems).toEqual([])
    expect(result.request).toEqual({ mcpCredentials: [{ connectionName: 'linear', authorizationId: 'engineering' }] })
  })

  it('inherits inline credentials without requiring a saved authorization', () => {
    const connection = { ...github(), verifiedAuthorizations: [] }
    const result = resolveMCPAuthorizations([connection], [{ connectionId: 'g' }], {})
    expect(result.fields[0].hasInlineCredentials).toBe(true)
    expect(result.problems).toEqual([])
    expect(result.request).toEqual({})
  })

  it('requires a replacement when the saved default is unavailable', () => {
    const defaults = [{ connectionId: 'g', authorizationId: 'deleted' }]
    const result = resolveMCPAuthorizations([github()], defaults, {})
    expect(result.fields[0].required).toBe(true)
    expect(result.problems).toEqual(['Choose an authorization for github.'])
  })

  it('blocks a stale override instead of silently reverting to the session default', () => {
    const defaults = [{ connectionId: 'g', authorizationId: 'read' }]
    const result = resolveMCPAuthorizations([github()], defaults, { g: 'revoked' })
    expect(result.fields[0].selectionUnavailable).toBe(true)
    expect(result.problems).toEqual(['Choose another authorization for github.'])
    expect(result.request).toEqual({})
  })

  it('sends an override and returns to the saved default when cleared', () => {
    const defaults = [{ connectionId: 'g', authorizationId: 'read' }]
    const override = resolveMCPAuthorizations([github()], defaults, { g: 'write' })
    expect(override.request).toEqual({ mcpCredentials: [{ connectionName: 'github', authorizationId: 'write' }] })
    const cleared = resolveMCPAuthorizations([github()], defaults, { g: undefined })
    expect(cleared.request).toEqual({})
    expect(cleared.problems).toEqual([])
  })

  it('lists every missing authorization and explains when none can be selected', () => {
    const empty = { ...linear(), verifiedAuthorizations: [] }
    const result = resolveMCPAuthorizations([github(), empty], [], { l: 'revoked' })
    expect(result.problems).toEqual([
      'Choose an authorization for github.',
      'Add or verify an authorization for linear.',
    ])
  })

  it('keeps the retry key when the same authorizations are selected in a different order', () => {
    const connections = [linear(), github()]
    const first = resolveMCPAuthorizations(connections, [], { g: 'write', l: 'engineering' })
    const retry = resolveMCPAuthorizations(connections, [], { l: 'engineering', g: 'write' })
    expect(first.request.mcpCredentials).toEqual([
      { connectionName: 'linear', authorizationId: 'engineering' },
      { connectionName: 'github', authorizationId: 'write' },
    ])
    const pending = submissionFor(null, JSON.stringify(first.request), () => 'original')
    expect(submissionFor(pending, JSON.stringify(retry.request), () => 'new').key).toBe('original')
  })
})
