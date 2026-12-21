import { describe, expect, it } from 'vitest'
import { MCPAuthenticationType, MCPAuthorizationConditionStatus } from '@/api/contract'
import type { MCPAuthorization } from '@/api/mcp-authorizations'
import { connectionStanding, resolveMCPAuthorizations } from './mcp-authorizations'
import { submissionFor } from './pending-submission'
import { DISCOVERY_SUCCEEDED, READY } from './resource-condition'

const at = '2026-12-01T09:00:00Z'

function authorization(id: string, name: string, reason = DISCOVERY_SUCCEEDED): MCPAuthorization {
  const status = reason === DISCOVERY_SUCCEEDED ? MCPAuthorizationConditionStatus.True : MCPAuthorizationConditionStatus.False
  return {
    id, name, connectionId: 'g', projectId: 'p', createdAt: at, updatedAt: at,
    status: { conditions: [{ type: READY, status, reason, message: '', lastTransitionTime: at }] },
  }
}

describe('resolveMCPAuthorizations', () => {
  const github = () => ({
    connectionId: 'g', connectionName: 'github',
    authentication: MCPAuthenticationType.headers,
    authorizations: [authorization('read', 'Read only'), authorization('write', 'Write')],
  })
  const linear = () => ({
    connectionId: 'l', connectionName: 'linear',
    authentication: MCPAuthenticationType.headers,
    authorizations: [{ ...authorization('engineering', 'Engineering'), connectionId: 'l' }],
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
    const connection = { ...github(), authorizations: [] }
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
    const empty = { ...linear(), authorizations: [] }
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

describe('availability of session defaults', () => {
  const defaults = [{ connectionId: 'g', authorizationId: 'read' }]
  const github = { connectionId: 'g', connectionName: 'github', authentication: MCPAuthenticationType.headers }

  it.each(['VerificationPending', 'DiscoveryFailed', 'Unknown'])('warns for a %s header default and offers only verified replacements', (reason) => {
    const authorizations = [authorization('read', 'Read', reason), authorization('other', 'Other', reason), authorization('write', 'Write')]
    const connection = { ...github, authorizations }
    const result = resolveMCPAuthorizations([connection], defaults, {})
    expect(result.problems).toEqual([])
    expect(result.request).toEqual({})
    expect(result.fields[0].warning).toContain('github')
    expect(result.fields[0].authorizations.map((item) => item.id)).toEqual(['write'])
    expect(resolveMCPAuthorizations([connection], defaults, { g: 'write' }).fields[0].warning).toBeUndefined()
  })

  it('requires a replacement for unverified OAuth credentials', () => {
    const connection = { ...github, authentication: MCPAuthenticationType.oauth, authorizations: [authorization('read', 'Read', 'DiscoveryFailed')] }
    expect(resolveMCPAuthorizations([connection], defaults, {}).fields[0].required).toBe(true)
  })

  it('rejects a header default pending deletion even if verification is pending', () => {
    const deleting = { ...authorization('read', 'Read', 'VerificationPending'), deletionTimestamp: at }
    const result = resolveMCPAuthorizations([{ ...github, authorizations: [deleting] }], defaults, {})
    expect(result.fields[0].required).toBe(true)
    expect(result.fields[0].warning).toBeUndefined()
  })

  it('allows saved and inline defaults when lookup fails but never drops an override', () => {
    for (const saved of [defaults, [{ connectionId: 'g' }]]) {
      const result = resolveMCPAuthorizations([github], saved, {})
      expect(result.problems).toEqual([])
      expect(result.request).toEqual({})
      expect(resolveMCPAuthorizations([github], saved, { g: 'write' }).problems).toHaveLength(1)
    }
    expect(resolveMCPAuthorizations([github], [], {}).problems).toHaveLength(1)
  })
})

describe('connectionStanding', () => {
  const refused = authorization('old', 'Old', 'CredentialsRejected')

  it.each([
    ['needs nothing without authentication', MCPAuthenticationType.none, [], { label: 'No credentials needed', ok: true }],
    ['asks for a first authorization', MCPAuthenticationType.headers, [], { label: 'No authorization yet', ok: false }],
    ['ignores one that is being deleted', MCPAuthenticationType.headers, [{ ...authorization('a', 'A'), deletionTimestamp: at }], { label: 'No authorization yet', ok: false }],
    ['flags credentials that never worked', MCPAuthenticationType.headers, [refused], { label: 'Needs attention', ok: false }],
    ['counts the ones that work', MCPAuthenticationType.headers, [authorization('a', 'A'), refused], { label: '1 of 2 ready', ok: true }],
    ['says ready when all work', MCPAuthenticationType.headers, [authorization('a', 'A')], { label: '1 ready', ok: true }],
  ])('%s', (_, type, authorizations, expected) => {
    expect(connectionStanding(type, authorizations)).toEqual(expected)
  })
})
