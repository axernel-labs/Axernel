import { http, HttpResponse, type HttpHandler } from 'msw'
import { APIErrorCode, ProjectRole, type components } from '@/api/contract'
import {
  found, newId, notFound, NOW, now, pageOf, PREVIEW_AGENT_ID, PREVIEW_ORG_ID, PREVIEW_PROJECT_ID, PREVIEW_SESSION_ID, PREVIEW_USER_ID, refused,
} from '../respond'

type Project = components['schemas']['Project']
type ProjectMember = components['schemas']['ProjectMember']
type OrganisationMember = components['schemas']['OrganisationMember']
type ProjectUsage = components['schemas']['ProjectUsage']
type CreateProjectRequest = components['schemas']['CreateProjectRequest']
type AddProjectMemberRequest = components['schemas']['AddProjectMemberRequest']
type ChangeProjectMemberRoleRequest = components['schemas']['ChangeProjectMemberRoleRequest']

export const previewProjects = (): Project[] => [
  { id: PREVIEW_PROJECT_ID, orgId: PREVIEW_ORG_ID, name: 'Default', checkpointRetentionCount: 3, createdAt: NOW, updatedAt: NOW },
  { id: 'e4f5a6b7-c8d9-4e0f-8a1b-2c3d4e5f6a08', orgId: PREVIEW_ORG_ID, name: 'Support triage', checkpointRetentionCount: 3, createdAt: NOW, updatedAt: NOW },
]

export const previewProjectMembers = (): ProjectMember[] => [
  { userId: PREVIEW_USER_ID, name: 'Ada Lovelace', email: 'ada@example.com', role: ProjectRole.PROJECT_ROLE_ADMIN, joinedAt: NOW },
]

export const previewProjectUsage = (): ProjectUsage => {
  const usage: ProjectUsage['totals'] = {
    sessions: 1, recordedRuns: 1, pendingRuns: 0, unavailableRuns: 0, unpricedRuns: 0, inputTokens: 18200, cacheReadInputTokens: 4000,
    cacheWriteInputTokens: 0, outputTokens: 2100, reasoningOutputTokens: 600, requests: 7, failedRequests: 0, costUsd: '0.0861',
  }
  return {
    totals: usage,
    byDay: [{ day: now().slice(0, 10), usage }],
    byAgent: [{ agentId: PREVIEW_AGENT_ID, usage }],
    sessions: [{ sessionId: PREVIEW_SESSION_ID, name: 'Release 4.2 notes', agentId: PREVIEW_AGENT_ID, createdAt: NOW, usage }],
  }
}

// `projects` grows as the preview creates them; it lives as long as the tab's JS does.
export function projectHandlers(
  organisationMembers: OrganisationMember[],
  projects = previewProjects(),
  members = previewProjectMembers(),
): HttpHandler[] {
  return [
    http.get('/api/v1/organisations/:orgId/projects', ({ request }) => pageOf(projects, request)),
    http.post('/api/v1/organisations/:orgId/projects', async ({ params, request }) => {
      const input = (await request.json()) as CreateProjectRequest
      const project: Project = {
        id: newId(), orgId: String(params.orgId), name: input.name,
        checkpointRetentionCount: input.checkpointRetentionCount ?? 3, createdAt: now(), updatedAt: now(),
      }
      projects.push(project)
      return HttpResponse.json(project, { status: 201 })
    }),
    http.get('/api/v1/projects/:projectId', ({ params }) => found(projects, params.projectId)),
    http.get('/api/v1/projects/:projectId/usage', () => HttpResponse.json(previewProjectUsage())),
    http.put('/api/v1/projects/:projectId', async ({ params, request }) => {
      const project = projects.find((candidate) => candidate.id === params.projectId)
      if (!project) return notFound()
      Object.assign(project, await request.json(), { updatedAt: now() })
      return HttpResponse.json(project)
    }),
    http.get('/api/v1/projects/:projectId/members', ({ request }) => pageOf(members, request)),
    http.post('/api/v1/projects/:projectId/members', async ({ request }) => {
      const input = (await request.json()) as AddProjectMemberRequest
      const email = input.email.trim().toLowerCase()
      const account = organisationMembers.find((candidate) => candidate.email.toLowerCase() === email)
      if (!account) return refused(404, APIErrorCode.not_found, 'No member of this organisation has that email.')
      if (members.some((member) => member.userId === account.userId)) {
        return refused(409, APIErrorCode.already_exists, 'This account already has a role in the project.')
      }
      const member: ProjectMember = { ...account, role: input.role, joinedAt: now() }
      members.push(member)
      return HttpResponse.json(member, { status: 201 })
    }),
    http.put('/api/v1/projects/:projectId/members/:userId', async ({ params, request }) => {
      const member = members.find((candidate) => candidate.userId === params.userId)
      if (!member) return notFound()
      member.role = ((await request.json()) as ChangeProjectMemberRoleRequest).role
      return HttpResponse.json(member)
    }),
    http.delete('/api/v1/projects/:projectId/members/:userId', ({ params }) => {
      members.splice(members.findIndex((candidate) => candidate.userId === params.userId), 1)
      return new HttpResponse(null, { status: 204 })
    }),
  ]
}
