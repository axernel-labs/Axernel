import { http, HttpResponse, type HttpHandler } from 'msw'
import { OrganisationRole, type components } from '@/api/contract'
import { newId, notFound, NOW, now, pageOf, PREVIEW_ORG_ID, PREVIEW_USER_ID } from '../respond'

type Organisation = components['schemas']['Organisation']
type OrganisationMember = components['schemas']['OrganisationMember']
type AddOrganisationMemberRequest = components['schemas']['AddOrganisationMemberRequest']
type ChangeOrganisationMemberRoleRequest = components['schemas']['ChangeOrganisationMemberRoleRequest']

export const previewOrganisation = (): Organisation => ({ id: PREVIEW_ORG_ID, name: 'Analytical Engines', createdAt: NOW, updatedAt: NOW })

export const previewOrganisationMembers = (): OrganisationMember[] => [
  { userId: PREVIEW_USER_ID, name: 'Ada Lovelace', email: 'ada@example.com', role: OrganisationRole.ORGANISATION_ROLE_ADMIN, joinedAt: NOW },
  { userId: 'c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e07', name: 'Charles Babbage', email: 'charles@example.com', role: OrganisationRole.ORGANISATION_ROLE_MEMBER, joinedAt: NOW },
]

export function organisationHandlers(organisation = previewOrganisation(), members = previewOrganisationMembers()): HttpHandler[] {
  const base = '/api/v1/organisations/:orgId'
  return [
    http.get(base, () => HttpResponse.json(organisation)),
    http.get(`${base}/members`, ({ request }) => pageOf(members, request)),
    http.post(`${base}/members`, async ({ request }) => {
      const input = (await request.json()) as AddOrganisationMemberRequest
      const member: OrganisationMember = { userId: newId(), name: input.email.split('@')[0], email: input.email, role: input.role, joinedAt: now() }
      members.push(member)
      return HttpResponse.json(member, { status: 201 })
    }),
    http.put(`${base}/members/:userId`, async ({ params, request }) => {
      const member = members.find((candidate) => candidate.userId === params.userId)
      if (!member) return notFound()
      member.role = ((await request.json()) as ChangeOrganisationMemberRoleRequest).role
      return HttpResponse.json(member)
    }),
    http.delete(`${base}/members/:userId`, ({ params }) => {
      members.splice(members.findIndex((candidate) => candidate.userId === params.userId), 1)
      return new HttpResponse(null, { status: 204 })
    }),
  ]
}
