import { describe, expect, it } from 'vitest'
import { MCPAuthenticationType, MCPTransport } from '@/api/contract'
import {
  DUPLICATE_HEADER, emptyMCPConnectionDraft, mcpConnectionProblem, SECRET_WITHOUT_CLIENT, toCreateMCPConnection, type MCPConnectionDraft,
} from './mcp-connection-draft'

const draft = (patch: Partial<MCPConnectionDraft>): MCPConnectionDraft => ({
  ...emptyMCPConnectionDraft(), name: 'linear', endpointUrl: 'https://mcp.linear.app/mcp', authentication: MCPAuthenticationType.none, ...patch,
})

describe('mcpConnectionProblem', () => {
  it('names every missing field and the unpicked authentication at once', () => {
    expect(mcpConnectionProblem(emptyMCPConnectionDraft())).toBe('Enter a name and an endpoint URL. Pick how it authenticates')
  })

  it('needs header names for header authentication', () => {
    expect(mcpConnectionProblem(draft({ authentication: MCPAuthenticationType.headers, requiredHeaders: ' , ' }))).toBe('Enter the header names it needs')
  })

  it('refuses the same header twice in any case', () => {
    expect(mcpConnectionProblem(draft({ authentication: MCPAuthenticationType.headers, requiredHeaders: 'Authorization, authorization' }))).toBe(DUPLICATE_HEADER)
  })

  it('refuses an OAuth client secret without its client id', () => {
    expect(mcpConnectionProblem(draft({ authentication: MCPAuthenticationType.oauth, oauthClientSecret: 's' }))).toBe(SECRET_WITHOUT_CLIENT)
  })
})

describe('toCreateMCPConnection', () => {
  it('sends the header names as a list', () => {
    expect(toCreateMCPConnection(draft({ authentication: MCPAuthenticationType.headers, requiredHeaders: 'Authorization, X-Team ' })).authentication).toEqual({
      type: MCPAuthenticationType.headers,
      headers: { requiredHeaders: ['Authorization', 'X-Team'] },
    })
  })

  it('sends only the OAuth settings that were entered, and the secret beside them', () => {
    expect(toCreateMCPConnection(draft({ authentication: MCPAuthenticationType.oauth, oauthClientId: 'c1', oauthClientSecret: 's1', oauthScopes: 'read, write  admin' }))).toEqual({
      name: 'linear', endpointUrl: 'https://mcp.linear.app/mcp', transport: MCPTransport.streamable_http,
      authentication: { type: MCPAuthenticationType.oauth, oauth: { clientId: 'c1', scopes: ['read', 'write', 'admin'] } },
      oauthClientSecret: 's1',
    })
  })
})
