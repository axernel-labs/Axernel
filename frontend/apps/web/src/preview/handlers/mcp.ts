import { http, HttpResponse, type HttpHandler } from 'msw'
import { MCPAuthenticationType, MCPAuthorizationConditionStatus, MCPTransport, type components } from '@/api/contract'
import { found, newId, notFound, NOW, now, pageOf, PREVIEW_ORG_ID, PREVIEW_PROJECT_ID } from '../respond'

type MCPConnection = components['schemas']['MCPConnection']
type MCPAuthorization = components['schemas']['MCPAuthorization']
type CreateMCPConnectionRequest = components['schemas']['CreateMCPConnectionRequest']
type CreateMCPAuthorizationRequest = components['schemas']['CreateMCPAuthorizationRequest']

const CONNECTION_ID = 'b8c9d0e1-f2a3-4b4c-9d5e-7f8a9b0c1d26'

export const previewMCPConnections = (): MCPConnection[] => [
  {
    id: CONNECTION_ID, orgId: PREVIEW_ORG_ID, name: 'linear', description: 'Issue tracker.', endpointUrl: 'https://mcp.linear.app/mcp',
    transport: MCPTransport.streamable_http, authentication: { type: MCPAuthenticationType.headers, headers: { requiredHeaders: ['Authorization'] } },
    createdAt: NOW, updatedAt: NOW,
  },
]

export const previewMCPAuthorizations = (): MCPAuthorization[] => [
  {
    id: 'c9d0e1f2-a3b4-4c5d-8e6f-8a9b0c1d2e27', projectId: PREVIEW_PROJECT_ID, connectionId: CONNECTION_ID, name: 'release bot',
    status: { lastVerifiedAt: NOW, conditions: [{ type: 'Ready', status: MCPAuthorizationConditionStatus.True, lastTransitionTime: NOW, reason: 'DiscoverySucceeded', message: 'Listed 12 tools.' }] },
    createdAt: NOW, updatedAt: NOW,
  },
]

export function mcpHandlers(connections = previewMCPConnections(), authorizations = previewMCPAuthorizations()): HttpHandler[] {
  const connectionsBase = '/api/v1/organisations/:orgId/mcp-connections'
  const projectBase = '/api/v1/projects/:projectId'
  return [
    http.get(connectionsBase, ({ request }) => pageOf(connections, request)),
    http.post(connectionsBase, async ({ params, request }) => {
      const { oauthClientSecret: _secret, ...input } = (await request.json()) as CreateMCPConnectionRequest
      const connection: MCPConnection = { ...input, id: newId(), orgId: String(params.orgId), createdAt: now(), updatedAt: now() }
      connections.push(connection)
      return HttpResponse.json(connection, { status: 201 })
    }),
    http.get(`${connectionsBase}/:connectionId`, ({ params }) => found(connections, params.connectionId)),
    http.get(`${projectBase}/mcp-connections/:connectionId/authorizations`, ({ params, request }) =>
      pageOf(authorizations.filter((authorization) => authorization.connectionId === params.connectionId), request),
    ),
    http.post(`${projectBase}/mcp-connections/:connectionId/authorizations`, async ({ params, request }) => {
      const input = (await request.json()) as CreateMCPAuthorizationRequest
      const authorization: MCPAuthorization = {
        id: newId(), projectId: String(params.projectId), connectionId: String(params.connectionId), name: input.name, status: {},
        createdAt: now(), updatedAt: now(),
      }
      authorizations.push(authorization)
      return HttpResponse.json(authorization, { status: 201 })
    }),
    http.get(`${projectBase}/mcp-authorizations/:authorizationId`, ({ params }) => found(authorizations, params.authorizationId)),
    http.put(`${projectBase}/mcp-authorizations/:authorizationId`, ({ params }) => found(authorizations, params.authorizationId)),
    http.post(`${projectBase}/mcp-authorizations/:authorizationId/verify`, ({ params }) => found(authorizations, params.authorizationId)),
    http.post(`${projectBase}/mcp-authorizations/:authorizationId/connect`, () =>
      HttpResponse.json({ authorizationUrl: 'https://example.com/oauth/authorize?state=preview', expiresAt: now() }),
    ),
    http.delete(`${projectBase}/mcp-authorizations/:authorizationId`, ({ params }) => {
      const index = authorizations.findIndex((candidate) => candidate.id === params.authorizationId)
      if (index < 0) return notFound()
      authorizations.splice(index, 1)
      return new HttpResponse(null, { status: 204 })
    }),
    http.post(`${projectBase}/mcp-connections/:connectionId/discover-tools`, () =>
      HttpResponse.json({ items: [{ name: 'search_issues', description: 'Search issues.', inputSchema: { type: 'object' } }] }),
    ),
  ]
}
