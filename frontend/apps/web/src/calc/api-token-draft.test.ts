import { describe, expect, it } from 'vitest'
import { apiTokenProblems, groupGrants, initialAPITokenDraft, initialAPITokenScope, NEVER, tokenScopeProblems, tokenState, toCreateAPIToken } from './api-token-draft'

const NOW = new Date('2026-12-08T12:00:00Z')

it('keeps MCP in capitals', () => {
  expect(groupGrants(['mcp_authorizations:read'])[0].label).toBe('MCP authorizations')
})

it('groups grants by resource in the order given', () => {
  expect(groupGrants(['runs:read', 'agents:list', 'runs:create']).map((group) => [group.label, group.grants.map((grant) => grant.action)])).toEqual([
    ['Runs', ['read', 'create']],
    ['Agents', ['list']],
  ])
})

describe('apiTokenProblems', () => {
  it('lists everything missing at once', () => {
    expect(apiTokenProblems(initialAPITokenDraft())).toEqual(['enter a name', 'choose at least one permission'])
  })

  it('asks for a project when a project grant is chosen', () => {
    expect(apiTokenProblems({ ...initialAPITokenDraft(), name: 'CI', projectGrants: ['runs:read'] })).toEqual(['select at least one project for the project permissions'])
  })
})

describe('toCreateAPIToken', () => {
  it('sets the expiry from now', () => {
    expect(toCreateAPIToken({ ...initialAPITokenDraft(), name: 'CI', expiry: '30' }, NOW).expiresAt).toBe('2027-01-07T12:00:00.000Z')
  })

  it('sends no expiry for a token that never expires', () => {
    expect(toCreateAPIToken({ ...initialAPITokenDraft(), name: 'CI', expiry: NEVER }, NOW)).not.toHaveProperty('expiresAt')
  })

  it('keeps the selected projects without project grants, since they limit which projects the token lists', () => {
    expect(toCreateAPIToken({ ...initialAPITokenDraft(), name: 'CI', projectIds: ['evals'], organisationGrants: ['projects:list'] }, NOW).projectIds).toEqual(['evals'])
  })
})

describe('CLI approval scope', () => {
  it('requires a project when a project grant is selected', () => {
    expect(tokenScopeProblems({ ...initialAPITokenScope(), projectGrants: ['agents:create'] }))
      .toEqual(['select at least one project for the project permissions'])
  })

  it('allows an organisation grant with selected projects', () => {
    expect(tokenScopeProblems({ ...initialAPITokenScope(), projectIds: ['evals'], organisationGrants: ['projects:list'] }))
      .toEqual([])
  })
})

it.each([
  ['active', {}, 'active'],
  ['expired', { expiresAt: '2026-12-01T00:00:00Z' }, 'expired'],
  ['revoked, even once expired', { expiresAt: '2026-12-01T00:00:00Z', revokedAt: '2026-11-30T00:00:00Z' }, 'revoked'],
])('reads a token as %s', (_, token, state) => {
  expect(tokenState(token, NOW)).toBe(state)
})
