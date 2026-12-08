import { http, HttpResponse, type HttpHandler } from 'msw'
import { OrganisationRole, type components } from '@/api/contract'
import { newId, now, NOW, pageOf, PREVIEW_ORG_ID, PREVIEW_PROJECT_ID } from '../respond'

type CurrentUserOrganisation = components['schemas']['CurrentUserOrganisation']
type APIToken = components['schemas']['APIToken']
type APITokenGrants = components['schemas']['APITokenGrants']
type CreateAPITokenRequest = components['schemas']['CreateAPITokenRequest']
type CreatedAPIToken = components['schemas']['CreatedAPIToken']

export const previewMemberships = (): CurrentUserOrganisation[] => [
  { organisation: { id: PREVIEW_ORG_ID, name: 'Analytical Engines', createdAt: NOW, updatedAt: NOW }, role: OrganisationRole.ORGANISATION_ROLE_ADMIN },
]

export const previewAPITokens = (): APIToken[] => [
  {
    id: '3f0c2d1e-8b7a-4c6d-9e5f-1a2b3c4d5e06', name: 'CI pipeline', displayPrefix: 'axr_7Hq2', projectIds: [PREVIEW_PROJECT_ID],
    projectGrants: ['sessions:create', 'runs:read'], organisationGrants: [], createdAt: NOW,
  },
]

const GRANTS: APITokenGrants = {
  projectGrants: ['agents:read', 'sessions:create', 'sessions:read', 'runs:create', 'runs:read'],
  organisationGrants: ['projects:read'],
}

export function userHandlers(memberships = previewMemberships(), tokens = previewAPITokens()): HttpHandler[] {
  return [
    http.get('/api/v1/users/current/organisations', ({ request }) => pageOf(memberships, request)),
    http.get('/api/v1/api-token-grants', () => HttpResponse.json(GRANTS)),
    http.get('/api/v1/users/current/organisations/:orgId/api-tokens', ({ request }) => pageOf(tokens, request)),
    http.post('/api/v1/users/current/organisations/:orgId/api-tokens', async ({ request }) => {
      const input = (await request.json()) as CreateAPITokenRequest
      const token: APIToken = { ...input, id: newId(), displayPrefix: 'axr_prev', createdAt: now() }
      tokens.push(token)
      return HttpResponse.json<CreatedAPIToken>({ token, secret: 'axr_preview_secret_shown_once' }, { status: 201 })
    }),
    http.delete('/api/v1/users/current/organisations/:orgId/api-tokens/:tokenId', ({ params }) => {
      const token = tokens.find((candidate) => candidate.id === params.tokenId)
      if (token) token.revokedAt ??= now()
      return new HttpResponse(null, { status: 204 })
    }),
  ]
}
